package web

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// logikOption is one <select> choice for a cost position's allocation logic.
type logikOption struct{ Value, Label string }

// logikOptions is calc.LogikLabels in a stable, display order - the Stammdaten
// Kostenpositionen-Jahre logic dropdown's option list.
var logikOptions = []logikOption{
	{store.LogikWohneinheit, calc.LogikLabels[store.LogikWohneinheit]},
	{store.LogikFlurstueck, calc.LogikLabels[store.LogikFlurstueck]},
	{store.LogikQM, calc.LogikLabels[store.LogikQM]},
	{store.LogikPersonen, calc.LogikLabels[store.LogikPersonen]},
	{store.LogikWohnung1, calc.LogikLabels[store.LogikWohnung1]},
	{store.LogikWohnung2, calc.LogikLabels[store.LogikWohnung2]},
}

// parseFixkostenMonat turns the form's <input type="month"> value ("YYYY-MM")
// into the stored "YYYY-MM-01" convention (same day-1 convention as
// PeriodInput.ReadingDate, minus the day-of-month the user never picks).
func parseFixkostenMonat(raw string) (string, error) {
	t, err := time.Parse("2006-01", raw)
	if err != nil {
		return "", fmt.Errorf("ungültiger Monat %q", raw)
	}
	return t.Format("2006-01") + "-01", nil
}

// monatForInput is parseFixkostenMonat's inverse, for prefilling the
// <input type="month"> value from a stored "YYYY-MM-01" Monat.
func monatForInput(monat string) string {
	t, err := time.Parse("2006-01-02", monat)
	if err != nil {
		return ""
	}
	return t.Format("2006-01")
}

// fixkostenPositionRow is one cost position's row on the fixed-costs form
// - Logik/Typ/Wert are editable for every position (Issue #105/#108), no
// more year-based special handling.
type fixkostenPositionRow struct {
	ID    int64
	Label string
	Logik string
	Typ   string
	Wert  float64
}

// fixkostenFormData is the fixed-costs form's template data - shared by
// "neu" (new, prefilled from the latest entry) and "bearbeiten" (edit,
// prefilled with the entry's own current values), same split as
// wizardData for readings.
type fixkostenFormData struct {
	// Stand is the marker of the entry being corrected (#625).
	Stand string
	navData
	Aktuell       string
	FormAction    string
	IsEdit        bool
	NoEingaben    bool                   // gates the CSV import button (Issue #133), only offered while the DB is empty
	Monat         string                 // "YYYY-MM", <input type="month"> value
	Pflichtfelder []fixkostenPflichtfeld // the required Wohnungsfelder (Personen), one input per apartment
	Vermietet     []fixkostenMieteRow    // Abschlag, Miete and Einmalzahlung fields per apartment
	MieteAktiv    bool                   // the shown month has one of them
	Positionen    []fixkostenPositionRow
	// TrennerAb is the index of the first Position below the divider (#641).
	TrennerAb   int
	Preise      []fixkostenPreisFeld // the four prices of the month
	Wallbox     []wallboxZuordnungOption
	PVPlaetze   []pvPlatz               // the PV order of the month (#619)
	PVWallboxen []pvOption              // the box that gets the PV first (#620)
	Haekchen    []fixkostenHaekchenFeld // the switches of the month
}

// fixkostenMieteRow is the Abschlag, Miete and Einmalzahlung input of one
// apartment. Werte holds the values ready for value= by Wohnungsfeld.Spalte,
// "" means nothing to prefill.
type fixkostenMieteRow struct {
	ID    int64
	Name  string
	Werte map[string]string
	// Felder are the inputs of the row, one per Wohnungsfeld except Personen.
	Felder []fixkostenFeldInput
	// Aktiv: the shown month has the fields, else they are hidden and disabled.
	Aktiv bool
	// Zeiten are the months of the Mietverhaeltnisse for the script, "" without any.
	Zeiten string
}

// buildFixkostenMieteRows makes one row per apartment that has the fields in
// some month: with Mietverhaeltnisse each one, active in their months only
// (store.FixkostenMietfelder), else a rented one. monat is the shown one
// ("YYYY-MM-01"). The form "bearbeiten" gives its entry, the form "Neu" all
// eingaben (oldest first) to prefill from.
func buildFixkostenMieteRows(apartments []store.Apartment, mietverhaeltnisse []store.Mietverhaeltnis, monat string, eintrag *store.FixkostenEingabeDetails, eingaben []*store.FixkostenEingabeDetails) []fixkostenMieteRow {
	var rows []fixkostenMieteRow
	for _, a := range apartments {
		var werte map[string]string
		if eintrag != nil {
			werte = fixkostenFeldWerte(eintrag, a.ID, false)
		} else {
			var neueste *store.FixkostenEingabeDetails
			if len(eingaben) > 0 {
				neueste = eingaben[len(eingaben)-1]
			}
			werte = fixkostenFeldWerte(neueste, a.ID, true)
		}
		row := fixkostenMieteRow{ID: a.ID, Name: a.Name, Aktiv: store.FixkostenMietfelder(mietverhaeltnisse, a, monat)}
		row.Zeiten, row.Werte = fixkostenMietzeiten(mietverhaeltnisse, a.ID, monatForInput(monat), eingaben, werte)
		if !row.Aktiv && row.Zeiten == "" {
			continue
		}
		for _, f := range store.Wohnungsfelder {
			if f.Leer == store.LeerPflicht {
				continue
			}
			label := cmp.Or(f.Label, f.Spalte)
			row.Felder = append(row.Felder, fixkostenFeldInput{
				Spalte: f.Spalte, Label: label, Badge: f.Badge, Hinweis: f.Hinweis,
				Pflicht: f.Leer == store.LeerNichtErfasst, Wert: row.Werte[f.Spalte],
			})
		}
		rows = append(rows, row)
	}
	return rows
}

// fixkostenMieteAktiv reports whether the shown month has a row.
func fixkostenMieteAktiv(rows []fixkostenMieteRow) bool {
	return slices.ContainsFunc(rows, func(r fixkostenMieteRow) bool { return r.Aktiv })
}

// fixkostenPflichtfeld is a required Wohnungsfeld of the form: its own heading
// and an input for every apartment.
type fixkostenPflichtfeld struct {
	Spalte, Label string
	Wohnungen     []fixkostenPflichtWert
}

// fixkostenPflichtWert is one apartment of a fixkostenPflichtfeld; Wert is ""
// without a stored value.
type fixkostenPflichtWert struct {
	ID         int64
	Name, Wert string
}

func buildFixkostenPflichtfelder(apartments []store.Apartment, vorlage map[string]map[int64]float64) []fixkostenPflichtfeld {
	var felder []fixkostenPflichtfeld
	for _, f := range store.Wohnungsfelder {
		if f.Leer != store.LeerPflicht {
			continue
		}
		feld := fixkostenPflichtfeld{Spalte: f.Spalte, Label: cmp.Or(f.Label, f.Spalte)}
		for _, a := range apartments {
			w := fixkostenPflichtWert{ID: a.ID, Name: a.Name}
			if v, ok := vorlage[f.Spalte][a.ID]; ok {
				w.Wert = inputNumber(v)
			}
			feld.Wohnungen = append(feld.Wohnungen, w)
		}
		felder = append(felder, feld)
	}
	return felder
}

// fixkostenFeldInput is one per-Wohnung input of the form.
type fixkostenFeldInput struct {
	Spalte, Label, Badge, Hinweis, Wert string
	Pflicht                             bool
}

// wohnungsfeldVorlage collects the field maps of an Eingabe by Spalte. get
// returns the map of one field.
func wohnungsfeldVorlage(get func(store.Wohnungsfeld) map[int64]float64) map[string]map[int64]float64 {
	m := map[string]map[int64]float64{}
	for _, f := range store.Wohnungsfelder {
		m[f.Spalte] = get(f)
	}
	return m
}

// buildFixkostenPositionRows assembles one row per cost position, using
// values (Logik/Typ/Wert per position, from the latest entry in "neu"
// mode, or the entry's own values in "bearbeiten" mode) for prefilling. A
// position with no entry in values (the very first fixed-costs entry ever
// created) falls back to KostenpositionDefaults - the same starting
// values a freshly created Kostenpositionen-Jahre row used to get.
func buildFixkostenPositionRows(kostenpositionen []store.Kostenposition, values map[int64]store.FixkostenPositionWert) (rows []fixkostenPositionRow, trennerAb int) {
	defaultByID := map[int64]store.KostenpositionDefault{}
	for _, kd := range store.KostenpositionDefaults {
		defaultByID[kd.ID] = kd
	}

	rows = make([]fixkostenPositionRow, 0, len(kostenpositionen))
	sortiert, trennerAb := vereinbartZuerst(kostenpositionen, inAbrechnung)
	for _, kp := range sortiert {
		row := fixkostenPositionRow{ID: kp.ID, Label: kp.Label}
		if w, ok := values[kp.ID]; ok {
			row.Logik, row.Typ, row.Wert = w.Logik, w.Typ, w.Wert
		} else if kd, ok := defaultByID[kp.ID]; ok {
			row.Logik, row.Typ = kd.Logik, kd.Typ
		}
		rows = append(rows, row)
	}
	return rows, trennerAb
}

// handleFixkostenForm serves the "neu" (new) fixed-costs form, prefilled
// from the latest entry (Issue #60 Story 2/9) - today's month as the
// default Monat, same convention as the reading wizard's ReadingDate
// default.
func handleFixkostenForm(z *Zugang) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		apartments, err := store.Apartments(db)
		if err != nil {
			http.Error(w, "apartments: "+err.Error(), http.StatusInternalServerError)
			return
		}

		latest, err := store.GetLatestFixkostenEingabe(db)
		if err != nil {
			http.Error(w, "latest fixkosten eingabe: "+err.Error(), http.StatusInternalServerError)
			return
		}

		vorbelegt := string(store.VorbelegterMonat(uhr(), ""))
		monat := string(monatInputFromStored(vorbelegt))

		mietverhaeltnisse, err := store.Mietverhaeltnisse(db)
		if err != nil {
			http.Error(w, "mietverhaeltnisse: "+err.Error(), http.StatusInternalServerError)
			return
		}
		eingaben, err := store.AllFixkostenEingabenDetails(db)
		if err != nil {
			http.Error(w, "fixkosten eingaben: "+err.Error(), http.StatusInternalServerError)
			return
		}

		kostenpositionen, err := store.Kostenpositionen(db)
		if err != nil {
			http.Error(w, "kostenpositionen: "+err.Error(), http.StatusInternalServerError)
			return
		}

		data := fixkostenFormData{
			navData:    z.NavData(r),
			Aktuell:    "fixkosten",
			FormAction: requestBase(r) + "/fixkosten",
			NoEingaben: latest == nil,
			Monat:      monat,
		}
		var werte map[int64]store.FixkostenPositionWert
		if latest != nil {
			vorlage := wohnungsfeldVorlage(func(f store.Wohnungsfeld) map[int64]float64 { return f.FixkostenDetail(latest) })
			data.Pflichtfelder = buildFixkostenPflichtfelder(apartments, vorlage)
			werte = latest.Werte
		} else {
			data.Pflichtfelder = buildFixkostenPflichtfelder(apartments, nil)
		}
		data.Vermietet = buildFixkostenMieteRows(apartments, mietverhaeltnisse, vorbelegt, nil, eingaben)
		data.MieteAktiv = fixkostenMieteAktiv(data.Vermietet)
		data.Positionen, data.TrennerAb = buildFixkostenPositionRows(kostenpositionen, werte)
		data.Preise, data.Haekchen = buildFixkostenPreisFelder(latest)
		data.Wallbox = buildWallboxZuordnungOptionen(latest)
		data.PVPlaetze = buildPVPlaetze(latest)
		data.PVWallboxen = buildPVWallboxOptionen(latest)

		if err := fixkostenFormTemplate.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// handleFixkostenEditForm serves the "bearbeiten" (edit) fixed-costs form
// for an existing entry, prefilled with its own current values.
func handleFixkostenEditForm(z *Zugang) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		eingabeID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "invalid fixkosten eingabe id", http.StatusBadRequest)
			return
		}

		marke, err := stand(db, store.EintragFixkosten, eingabeID)
		if err != nil {
			http.Error(w, "stand: "+err.Error(), http.StatusInternalServerError)
			return
		}

		target, err := store.GetFixkostenEingabeDetails(db, eingabeID)
		if err != nil {
			http.Error(w, "fixkosten eingabe: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if target == nil {
			http.NotFound(w, r)
			return
		}

		apartments, err := store.Apartments(db)
		if err != nil {
			http.Error(w, "apartments: "+err.Error(), http.StatusInternalServerError)
			return
		}

		kostenpositionen, err := store.Kostenpositionen(db)
		if err != nil {
			http.Error(w, "kostenpositionen: "+err.Error(), http.StatusInternalServerError)
			return
		}

		mietverhaeltnisse, err := store.Mietverhaeltnisse(db)
		if err != nil {
			http.Error(w, "mietverhaeltnisse: "+err.Error(), http.StatusInternalServerError)
			return
		}

		positionen, trennerAb := buildFixkostenPositionRows(kostenpositionen, target.Werte)
		vorlage := wohnungsfeldVorlage(func(f store.Wohnungsfeld) map[int64]float64 { return f.FixkostenDetail(target) })

		data := fixkostenFormData{
			navData:       z.NavData(r),
			Aktuell:       "fixkosten",
			FormAction:    fmt.Sprintf("%s/fixkosten/%d", requestBase(r), target.ID),
			IsEdit:        true,
			Stand:         marke,
			Monat:         monatForInput(target.Monat),
			Pflichtfelder: buildFixkostenPflichtfelder(apartments, vorlage),
			Vermietet:     buildFixkostenMieteRows(apartments, mietverhaeltnisse, target.Monat, target, nil),
			Positionen:    positionen,
			TrennerAb:     trennerAb,
		}
		data.MieteAktiv = fixkostenMieteAktiv(data.Vermietet)
		data.Preise, data.Haekchen = buildFixkostenPreisFelder(target)
		data.Wallbox = buildWallboxZuordnungOptionen(target)
		data.PVPlaetze = buildPVPlaetze(target)
		data.PVWallboxen = buildPVWallboxOptionen(target)

		if err := fixkostenFormTemplate.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// parseFixkostenInput parses a fixed-costs form submission (shared by
// handleCreateFixkosten and handleUpdateFixkosten) - Logik/Typ/Wert are
// read for all 14 cost positions (Issue #105/#108), each entry carries
// its own independent state.
func parseFixkostenInput(r *http.Request, apartments []store.Apartment) (store.FixkostenInput, error) {
	db := dbFromContext(r.Context())
	monat, err := parseFixkostenMonat(r.FormValue("monat"))
	if err != nil {
		return store.FixkostenInput{}, err
	}

	kostenpositionen, err := store.Kostenpositionen(db)
	if err != nil {
		return store.FixkostenInput{}, fmt.Errorf("kostenpositionen: %w", err)
	}

	mietverhaeltnisse, err := store.Mietverhaeltnisse(db)
	if err != nil {
		return store.FixkostenInput{}, fmt.Errorf("mietverhaeltnisse: %w", err)
	}

	werte := make(map[int64]store.FixkostenPositionWert, len(kostenpositionen))
	labels := make(map[int64]string, len(kostenpositionen))
	for _, kp := range kostenpositionen {
		idStr := strconv.FormatInt(kp.ID, 10)
		labels[kp.ID] = kp.Label

		v, err := parseZahlDE(r.FormValue("wert_"+idStr), false)
		if err != nil {
			return store.FixkostenInput{}, imFeld("wert_"+idStr, "ungültiger Wert für %s", kp.Label)
		}
		// Logik and Typ are checked by FixkostenInput.Validate below.
		werte[kp.ID] = store.FixkostenPositionWert{Logik: r.FormValue("logik_" + idStr), Typ: r.FormValue("typ_" + idStr), Wert: v}
	}

	in := store.FixkostenInput{
		Monat: monat, Werte: werte,
		Personen:      make(map[int64]float64, len(apartments)),
		Abschlag:      make(map[int64]float64, len(apartments)),
		Miete:         make(map[int64]float64, len(apartments)),
		Einmalzahlung: make(map[int64]float64, len(apartments)),
	}
	names := make(map[int64]string, len(apartments))
	for _, a := range apartments {
		idStr := strconv.FormatInt(a.ID, 10)
		names[a.ID] = a.Name
		mietfelder := store.FixkostenMietfelder(mietverhaeltnisse, a, monat)
		for _, f := range store.Wohnungsfelder {
			// Only a month with a Mietverhaeltnis, or a rented apartment without
			// any, has the Abschlag, Miete and Einmalzahlung fields (Personen is
			// the required one). Otherwise nothing is read: a value stored earlier
			// stays as it is (the store leaves an apartment without an entry alone
			// on update).
			if f.Leer != store.LeerPflicht && !mietfelder {
				continue
			}
			name := f.Spalte + "_" + idStr
			var v float64
			switch f.Leer {
			case store.LeerFehltBehaeltLeerLoescht:
				// A field that is not in the form leaves the stored value alone,
				// an empty one means 0 and deletes it (#557).
				if _, ok := r.Form[name]; !ok {
					continue
				}
				if text := strings.TrimSpace(r.FormValue(name)); text != "" {
					var err error
					if v, err = parseZahlDE(text, false); err != nil {
						return store.FixkostenInput{}, fmt.Errorf("%s für %s", f.Ungueltig, a.Name)
					}
				}
			default:
				var err error
				if v, err = parseZahlDE(r.FormValue(name), f.Feld == store.FeldPersonen); err != nil {
					if f.Feld == store.FeldPersonen {
						return store.FixkostenInput{}, personenKeineZahl(a.Name)
					}
					return store.FixkostenInput{}, fmt.Errorf("%s für %s", f.Ungueltig, a.Name)
				}
			}
			f.FixkostenInput(&in)[a.ID] = v
		}
	}
	if err := parseFixkostenPreise(r.FormValue, &in); err != nil {
		return store.FixkostenInput{}, err
	}
	if err := in.Validate(); err != nil {
		return store.FixkostenInput{}, mitPositionsFeld(err, fixkostenFormularFehler(err, labels, names))
	}
	return in, nil
}

// mitPositionsFeld names the form field if err is about a Kostenposition: the
// form keeps the positions collapsed and opens the one with the error (#604).
func mitPositionsFeld(err, formular error) error {
	var ef *store.EingabeFehler
	if !errors.As(err, &ef) {
		return formular
	}
	praefix := map[store.Feldart]string{store.FeldLogik: "logik_", store.FeldTyp: "typ_", store.FeldWert: "wert_"}[ef.Feld]
	if praefix == "" {
		return formular
	}
	return &formularFehler{err: formular, feld: praefix + strconv.FormatInt(ef.ID, 10)}
}

// personenKeineZahl is the form error for a Personenzahl field that does not
// parse as a number (shared by the Ablesung and Fixkosten forms).
func personenKeineZahl(wohnung string) error {
	return fmt.Errorf("ungültige Personenzahl für %s: Personenzahl muss eine Zahl sein", wohnung)
}

// fixkostenFormularFehler words a store.EingabeFehler for the form. labels
// are the Kostenposition names by id, names the Wohnung names by id. Any
// other error passes through.
func fixkostenFormularFehler(err error, labels, names map[int64]string) error {
	var ef *store.EingabeFehler
	if !errors.As(err, &ef) {
		return err
	}
	switch ef.Feld {
	case store.FeldMonat:
		return fmt.Errorf("ungültiger Monat %q", ef.Wert)
	case store.FeldLogik:
		return fmt.Errorf("ungültige Berechnungslogik für %s", labels[ef.ID])
	case store.FeldTyp:
		return fmt.Errorf("ungültiger Typ für %s", labels[ef.ID])
	case store.FeldWert:
		return fmt.Errorf("ungültiger Wert für %s: %w", labels[ef.ID], ef.Err)
	}
	if w, ok := store.WohnungsfeldFuerFeld(ef.Feld); ok {
		return fmt.Errorf("%s für %s: %w", w.Ungueltig, names[ef.ID], ef.Err)
	}
	if p, ok := store.PreisFuerFeld(ef.Feld); ok {
		return preisFormularFehler(p, ef.Err)
	}
	return err
}

// fixkostenStoreFehler words a *store.EingabeFehler that CreateFixkostenEingabe
// or UpdateFixkostenEingabe returned (a caller that skipped parseFixkostenInput).
// It returns nil for every other error.
func fixkostenStoreFehler(db *sql.DB, err error, apartments []store.Apartment) error {
	var ef *store.EingabeFehler
	if !errors.As(err, &ef) {
		return nil
	}
	labels := map[int64]string{}
	if kostenpositionen, kerr := store.Kostenpositionen(db); kerr == nil {
		for _, kp := range kostenpositionen {
			labels[kp.ID] = kp.Label
		}
	}
	names := make(map[int64]string, len(apartments))
	for _, a := range apartments {
		names[a.ID] = a.Name
	}
	return fixkostenFormularFehler(ef, labels, names)
}

func handleCreateFixkosten() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form: "+err.Error(), http.StatusBadRequest)
			return
		}

		apartments, err := store.Apartments(db)
		if err != nil {
			http.Error(w, "apartments: "+err.Error(), http.StatusInternalServerError)
			return
		}

		in, err := parseFixkostenInput(r, apartments)
		if err != nil {
			badRequestParse(w, err)
			return
		}

		eingabeID, err := store.CreateFixkostenEingabe(db, in)
		if err != nil {
			if errors.Is(err, store.ErrFixkostenMonatBelegt) {
				badRequestFeld(w, monatBelegtMessage(in.Monat), "monat")
				return
			}
			if mapped := fixkostenStoreFehler(db, err, apartments); mapped != nil {
				http.Error(w, mapped.Error(), http.StatusBadRequest)
				return
			}
			http.Error(w, "save: "+err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, fmt.Sprintf("%s/fixkosten/%d", requestBase(r), eingabeID), http.StatusFound)
	}
}

// monatBelegtMessage is the user-facing text when a month already has its
// one Fixkosteneingabe (Issue #161).
func monatBelegtMessage(monat string) string {
	return "Für " + store.MonatLabel(monat) + " gibt es bereits eine Fixkosteneingabe. Je Monat ist nur eine erlaubt, bitte die bestehende Eingabe korrigieren."
}

func handleUpdateFixkosten() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		eingabeID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "invalid fixkosten eingabe id", http.StatusBadRequest)
			return
		}

		// Read before the lock: a slow upload must not block other saves.
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form: "+err.Error(), http.StatusBadRequest)
			return
		}
		speicherSperre.Lock()
		defer speicherSperre.Unlock()

		existing, err := store.GetFixkostenEingabeDetails(db, eingabeID)
		if err != nil {
			http.Error(w, "fixkosten eingabe: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if existing == nil {
			http.NotFound(w, r)
			return
		}
		aktuell, err := stand(db, store.EintragFixkosten, eingabeID)
		if !passtStand(w, r, aktuell, err) {
			return
		}

		apartments, err := store.Apartments(db)
		if err != nil {
			http.Error(w, "apartments: "+err.Error(), http.StatusInternalServerError)
			return
		}

		in, err := parseFixkostenInput(r, apartments)
		if err != nil {
			badRequestParse(w, err)
			return
		}

		// A move to another Monat takes the Eingabe away from the old Monat:
		// the target page words the note from the data.
		var query string
		if in.Monat != existing.Monat {
			query = "?" + url.Values{paramAlterMonat: {existing.Monat}}.Encode()
		}

		if err := store.UpdateFixkostenEingabe(db, eingabeID, in); err != nil {
			if errors.Is(err, store.ErrFixkostenMonatBelegt) {
				badRequestFeld(w, monatBelegtMessage(in.Monat), "monat")
				return
			}
			if mapped := fixkostenStoreFehler(db, err, apartments); mapped != nil {
				http.Error(w, mapped.Error(), http.StatusBadRequest)
				return
			}
			http.Error(w, "save: "+err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, fmt.Sprintf("%s/fixkosten/%d%s", requestBase(r), eingabeID, query), http.StatusFound)
	}
}

func handleDeleteFixkosten() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		eingabeID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "invalid fixkosten eingabe id", http.StatusBadRequest)
			return
		}

		// Read before the lock: a slow upload must not block other saves.
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form: "+err.Error(), http.StatusBadRequest)
			return
		}
		speicherSperre.Lock()
		defer speicherSperre.Unlock()

		eingabe, err := store.GetFixkostenEingabeDetails(db, eingabeID)
		if err != nil {
			http.Error(w, "fixkosten eingabe: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if eingabe == nil {
			http.NotFound(w, r)
			return
		}
		aktuell, err := stand(db, store.EintragFixkosten, eingabeID)
		if !passtStand(w, r, aktuell, err) {
			return
		}
		// The banner on the target page derives the affected Ablesungen from
		// the data, the redirect only names the Monat.
		query := "?" + url.Values{paramGeloescht: {eingabe.Monat}}.Encode()

		if err := store.DeleteFixkostenEingabe(db, eingabeID); err != nil {
			if errors.Is(err, store.ErrFixkostenEingabeNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "delete: "+err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, requestBase(r)+"/fixkosten"+query, http.StatusFound)
	}
}

// fixkostenListItem is one fixed-costs entry row in the /fixkosten
// overview and the detail view's "show other entry" dropdown.
type fixkostenListItem struct {
	ID    int64
	Label string
	Jahr  int // year of the Monat, for the collapsible years of the list
	// Summen holds the Summe of each visible apartment, in the order of
	// handleFixkostenListe (list only; the detail dropdown leaves it empty).
	Summen []float64
	// Verborgen are the indexes of Summen the viewer does not see for this
	// month (#662), the list shows a dash there.
	Verborgen map[int]bool
}

// handleFixkostenListe lists every recorded Fixkosteneingabe. ImportedCount
// surfaces the CSV import's result (Issue #133) - passed via query param
// since the app has no session/flash mechanism, same convention as
// handleAblesungenListe.
func handleFixkostenListe(z *Zugang) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		// The full Datenstand only for the Hinweis after a delete.
		geloescht := len(r.URL.Query()[paramGeloescht]) > 0
		var ds *store.Datenstand
		var reihe *calc.Fixkostenreihe
		var err error
		if geloescht {
			if ds, err = store.LadeDatenstand(db); err == nil {
				reihe = calc.FixkostenreiheAus(ds)
			}
		} else {
			reihe, err = calc.LoadFixkostenreihe(db)
		}
		if err != nil {
			http.Error(w, "datenstand: "+err.Error(), http.StatusInternalServerError)
			return
		}

		apartments, err := store.Apartments(db)
		if err != nil {
			http.Error(w, "apartments: "+err.Error(), http.StatusInternalServerError)
			return
		}
		mietverhaeltnisse, err := store.Mietverhaeltnisse(db)
		if err != nil {
			http.Error(w, "mietverhaeltnisse: "+err.Error(), http.StatusInternalServerError)
			return
		}
		sicht := sichtFuer(z.Zugriff(r), apartments, mietverhaeltnisse)
		liste := sicht.FixkostenListe(reihe)

		importedCount, _ := strconv.Atoi(r.URL.Query().Get("imported"))

		var hinweise []fixkostenHinweis
		// The note names the Monat of the address.
		if geloescht {
			if h := sicht.GeloeschtHinweis(ds, r.URL.Query()); h != nil {
				hinweise = append(hinweise, *h)
			}
		}

		data := struct {
			navData
			Aktuell       string
			Jahre         []jahresGruppe[fixkostenListItem]
			Spalten       []string
			ImportedCount int
			Hinweise      []fixkostenHinweis
		}{
			navData:       z.NavData(r),
			Aktuell:       "fixkosten",
			Jahre:         gruppiereNachJahr(liste.Eingaben, func(i fixkostenListItem) int { return i.Jahr }),
			Spalten:       liste.Spalten,
			ImportedCount: importedCount,
			Hinweise:      hinweise,
		}

		if err := fixkostenListeTemplate.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// fixkostenDetailApartment is one apartment row of the detail view's top
// table. Miete is shown for Status Vermietung and in the months of a
// Mietverhaeltnis (an empty cell otherwise);
// MieteErfasst is false for entries from before the Miete existed.
type fixkostenDetailApartment struct {
	Name         string
	Personen     float64
	Abschlag     float64
	Vermietet    bool
	MieteErfasst bool
	Miete        float64
	// Einmalzahlung is set only when the handler decided the viewer may see
	// it (#561); otherwise it stays zero and the template never gets it.
	Einmalzahlung float64
	// HatEinmalzahlung is true for a visible Einmalzahlung of the row.
	HatEinmalzahlung bool
}

// fixkostenDetailPosition is one cost position's row on the detail view.
type fixkostenDetailPosition struct {
	Label      string
	LogikLabel string
	// Kosten holds one amount per visible apartment, in the order of
	// Spalten of the page.
	Kosten []float64
}

func handleFixkostenDetail(z *Zugang) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		eingabeID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "invalid fixkosten eingabe id", http.StatusBadRequest)
			return
		}

		// For the delete form, read before the values (stand).
		marke, err := stand(db, store.EintragFixkosten, eingabeID)
		if err != nil {
			http.Error(w, "stand: "+err.Error(), http.StatusInternalServerError)
			return
		}
		ds, err := store.LadeDatenstand(db)
		if err != nil {
			http.Error(w, "datenstand: "+err.Error(), http.StatusInternalServerError)
			return
		}
		reihe := calc.FixkostenreiheAus(ds)
		apartments := ds.Apartments
		sicht := sichtFuer(z.Zugriff(r), apartments, ds.Mietverhaeltnisse)
		fixkosten, ok := sicht.Fixkosten(reihe, eingabeID)
		// A hidden one answers like a missing one.
		if !ok {
			http.NotFound(w, r)
			return
		}
		eingabe := fixkosten.Eingabe

		// The two blocks of the divider (#641), on a copy of the result.
		vereinbart := map[string]bool{}
		for _, kp := range ds.Kostenpositionen {
			vereinbart[kp.Key] = kp.Umlagefaehig
		}
		erg := *fixkosten.Ergebnis
		var trennerAb int
		erg.Positionen, trennerAb = vereinbartZuerst(erg.Positionen, func(p calc.FixkostenPosition) bool { return vereinbart[p.Key] })
		fixkosten.Ergebnis = &erg
		detail := sicht.FixkostenDetail(fixkosten, ds.Mietverhaeltnisse)

		v := calc.KostenAus(ds)
		hinweise := sicht.AenderungHinweise(v, r.URL.Query(), eingabe.Monat)
		wirkung := fixkostenWirkungVon(ds, v, eingabe.Monat)
		var betroffene []calc.Ablesung // only a complete Eingabe makes them berechenbar
		if wirkung.Vollstaendig {
			betroffene = wirkung.Ablesungen
		}

		data := struct {
			navData
			Aktuell       string
			Hinweise      []fixkostenHinweis
			LoeschenFrage string // extra confirmation, "" without affected Ablesungen
			Stand         string // marker of the delete form (#685)
			Eingabe       *store.FixkostenEingabeDetails
			MonatLabel    string
			AllEingaben   []fixkostenListItem
			// The visible part of the Eingabe, already trimmed (sicht).
			fixkostenDetailSicht
			// TrennerAb is the index of the first Position below the divider (#641).
			TrennerAb int
		}{
			navData:       z.NavData(r),
			Aktuell:       "fixkosten-detail",
			Stand:         marke,
			Hinweise:      hinweise,
			LoeschenFrage: strings.TrimSpace(fixkostenLoeschenFrage(eingabe.Monat, betroffene) + " " + sonderkostenLoeschenText(wirkung.Sonderkosten, eingabe.Monat)),
			Eingabe:       eingabe,
			MonatLabel:    store.MonatLabel(eingabe.Monat),
			AllEingaben:   sicht.FixkostenAuswahl(reihe),

			fixkostenDetailSicht: detail,
			TrennerAb:            trennerAb,
		}

		if err := fixkostenDetailTemplate.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
