package web

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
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
	navData
	Aktuell          string
	FormAction       string
	IsEdit           bool
	NoEingaben       bool   // gates the CSV import button (Issue #133), only offered while the DB is empty
	Monat            string // "YYYY-MM", <input type="month"> value
	Apartments       []store.Apartment
	PreviousPersonen map[int64]float64
	Vermietet        []fixkostenMieteRow // Abschlag and Miete fields, one per apartment with Status Vermietung only
	Positionen       []fixkostenPositionRow
	Preise           []fixkostenPreisFeld    // the four prices of the month
	Haekchen         []fixkostenHaekchenFeld // the two switches of the month
}

// fixkostenMieteRow is the Abschlag and Miete input pair of one rented
// apartment. The values are ready for value=, "" means nothing to prefill.
type fixkostenMieteRow struct {
	ID              int64
	Name            string
	Abschlag, Miete string
	// Einmalzahlung is the stored value of the Eingabe (#557), "" for none.
	// The form "Neu" never prefills it.
	Einmalzahlung string
}

// buildFixkostenMieteRows makes one row per apartment with Status Vermietung
// (an owner-occupied apartment gets no field). abschlag and miete are the
// stored values of the Eingabe to prefill from. A Miete that was never
// recorded stays empty, so the required field asks for it. The Abschlag keeps
// its older prefill: 0 when the Eingabe has no value for the apartment.
func buildFixkostenMieteRows(apartments []store.Apartment, abschlag, miete, einmalzahlung map[int64]float64, hatVorlage bool) []fixkostenMieteRow {
	var rows []fixkostenMieteRow
	for _, a := range apartments {
		if !store.NewWohnungsregelnOhneHaus(a).FixkostenAbschlagMiete() {
			continue
		}
		row := fixkostenMieteRow{ID: a.ID, Name: a.Name}
		if hatVorlage {
			row.Abschlag = inputNumber(abschlag[a.ID])
		}
		if v, ok := miete[a.ID]; ok {
			row.Miete = inputNumber(v)
		}
		if v, ok := einmalzahlung[a.ID]; ok && store.NewWohnungsregelnOhneHaus(a).Einmalzahlung() {
			row.Einmalzahlung = inputNumber(v)
		}
		rows = append(rows, row)
	}
	return rows
}

// buildFixkostenPositionRows assembles one row per cost position, using
// values (Logik/Typ/Wert per position, from the latest entry in "neu"
// mode, or the entry's own values in "bearbeiten" mode) for prefilling. A
// position with no entry in values (the very first fixed-costs entry ever
// created) falls back to KostenpositionDefaults - the same starting
// values a freshly created Kostenpositionen-Jahre row used to get.
func buildFixkostenPositionRows(kostenpositionen []store.Kostenposition, values map[int64]store.FixkostenPositionWert) []fixkostenPositionRow {
	defaultByID := map[int64]store.KostenpositionDefault{}
	for _, kd := range store.KostenpositionDefaults {
		defaultByID[kd.ID] = kd
	}

	rows := make([]fixkostenPositionRow, 0, len(kostenpositionen))
	for _, kp := range kostenpositionen {
		row := fixkostenPositionRow{ID: kp.ID, Label: kp.Label}
		if w, ok := values[kp.ID]; ok {
			row.Logik, row.Typ, row.Wert = w.Logik, w.Typ, w.Wert
		} else if kd, ok := defaultByID[kp.ID]; ok {
			row.Logik, row.Typ = kd.Logik, kd.Typ
		}
		rows = append(rows, row)
	}
	return rows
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

		monat := time.Now().Format("2006-01")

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
			Apartments: apartments,
		}
		var werte map[int64]store.FixkostenPositionWert
		if latest != nil {
			data.PreviousPersonen = latest.Personen
			data.Vermietet = buildFixkostenMieteRows(apartments, latest.Abschlag, latest.Miete, nil, true)
			werte = latest.Werte
		} else {
			data.Vermietet = buildFixkostenMieteRows(apartments, nil, nil, nil, false)
		}
		data.Positionen = buildFixkostenPositionRows(kostenpositionen, werte)
		data.Preise, data.Haekchen = buildFixkostenPreisFelder(latest)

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

		positionen := buildFixkostenPositionRows(kostenpositionen, target.Werte)

		data := fixkostenFormData{
			navData:          z.NavData(r),
			Aktuell:          "fixkosten",
			FormAction:       fmt.Sprintf("%s/fixkosten/%d", requestBase(r), target.ID),
			IsEdit:           true,
			Monat:            monatForInput(target.Monat),
			Apartments:       apartments,
			PreviousPersonen: target.Personen,
			Vermietet:        buildFixkostenMieteRows(apartments, target.Abschlag, target.Miete, target.Einmalzahlung, true),
			Positionen:       positionen,
		}
		data.Preise, data.Haekchen = buildFixkostenPreisFelder(target)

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

	werte := make(map[int64]store.FixkostenPositionWert, len(kostenpositionen))
	labels := make(map[int64]string, len(kostenpositionen))
	for _, kp := range kostenpositionen {
		idStr := strconv.FormatInt(kp.ID, 10)
		labels[kp.ID] = kp.Label

		v, err := strconv.ParseFloat(r.FormValue("wert_"+idStr), 64)
		if err != nil {
			return store.FixkostenInput{}, fmt.Errorf("ungültiger Wert für %s", kp.Label)
		}
		// Logik and Typ are checked by FixkostenInput.Validate below.
		werte[kp.ID] = store.FixkostenPositionWert{Logik: r.FormValue("logik_" + idStr), Typ: r.FormValue("typ_" + idStr), Wert: v}
	}

	personen := make(map[int64]float64, len(apartments))
	abschlag := make(map[int64]float64, len(apartments))
	miete := make(map[int64]float64, len(apartments))
	einmalzahlung := make(map[int64]float64, len(apartments))
	names := make(map[int64]string, len(apartments))
	for _, a := range apartments {
		idStr := strconv.FormatInt(a.ID, 10)
		names[a.ID] = a.Name
		p, err := strconv.ParseFloat(r.FormValue("personen_"+idStr), 64)
		if err != nil {
			return store.FixkostenInput{}, personenKeineZahl(a.Name)
		}
		personen[a.ID] = p

		// Only a rented apartment has the fields. For an owner-occupied one
		// nothing is read: an Abschlag stored earlier stays as it is (the
		// store leaves an apartment without an entry alone on update).
		if !store.NewWohnungsregelnOhneHaus(a).FixkostenAbschlagMiete() {
			continue
		}
		v, err := strconv.ParseFloat(r.FormValue("abschlag_"+idStr), 64)
		if err != nil {
			return store.FixkostenInput{}, fmt.Errorf("ungültiger Abschlag für %s", a.Name)
		}
		abschlag[a.ID] = v

		m, err := strconv.ParseFloat(r.FormValue("miete_"+idStr), 64)
		if err != nil {
			return store.FixkostenInput{}, fmt.Errorf("ungültige Miete für %s", a.Name)
		}
		miete[a.ID] = m

		// Einmalzahlung: a field that is not in the form leaves the stored
		// value alone, an empty one means 0 and deletes it (#557).
		if _, ok := r.Form["einmalzahlung_"+idStr]; ok {
			ez := 0.0
			if text := strings.TrimSpace(r.FormValue("einmalzahlung_" + idStr)); text != "" {
				ez, err = strconv.ParseFloat(text, 64)
				if err != nil {
					return store.FixkostenInput{}, fmt.Errorf("ungültige Einmalzahlung für %s", a.Name)
				}
			}
			einmalzahlung[a.ID] = ez
		}
	}

	in := store.FixkostenInput{Monat: monat, Personen: personen, Werte: werte, Abschlag: abschlag, Miete: miete, Einmalzahlung: einmalzahlung}
	if err := parseFixkostenPreise(r.FormValue, &in); err != nil {
		return store.FixkostenInput{}, err
	}
	if err := in.Validate(); err != nil {
		return store.FixkostenInput{}, fixkostenFormularFehler(err, labels, names)
	}
	return in, nil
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
	case store.FeldPersonen:
		return fmt.Errorf("ungültige Personenzahl für %s: %w", names[ef.ID], ef.Err)
	case store.FeldWert:
		return fmt.Errorf("ungültiger Wert für %s: %w", labels[ef.ID], ef.Err)
	case store.FeldAbschlag:
		return fmt.Errorf("ungültiger Abschlag für %s: %w", names[ef.ID], ef.Err)
	case store.FeldMiete:
		return fmt.Errorf("ungültige Miete für %s: %w", names[ef.ID], ef.Err)
	case store.FeldEinmalzahlung:
		return fmt.Errorf("ungültige Einmalzahlung für %s: %w", names[ef.ID], ef.Err)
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
			http.Error(w, err.Error(), http.StatusBadRequest)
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

		existing, err := store.GetFixkostenEingabeDetails(db, eingabeID)
		if err != nil {
			http.Error(w, "fixkosten eingabe: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if existing == nil {
			http.NotFound(w, r)
			return
		}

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
			http.Error(w, err.Error(), http.StatusBadRequest)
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

		// The banner on the target page derives the affected Ablesungen from
		// the data, the redirect only names the Monat.
		var query string
		if eingabe, err := store.GetFixkostenEingabeDetails(db, eingabeID); err == nil && eingabe != nil {
			query = "?" + url.Values{paramGeloescht: {eingabe.Monat}}.Encode()
		}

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
	// Summen holds the Summe of each visible apartment, in the order of
	// handleFixkostenListe (list only; the detail dropdown leaves it empty).
	Summen []float64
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
		// Only the apartments the role may see get a column (#543); the sums of
		// the others never reach the template.
		zugriff := z.Zugriff(r)
		var spalten []string
		var spaltenIDs []int64
		for _, a := range sichtbareWohnungen(zugriff, apartments) {
			spalten = append(spalten, a.Name)
			spaltenIDs = append(spaltenIDs, a.ID)
		}

		neueste := reihe.Neueste()
		items := make([]fixkostenListItem, 0, len(neueste))
		for _, m := range neueste {
			item := fixkostenListItem{ID: m.Eingabe.ID, Label: store.MonatLabel(m.Eingabe.Monat)}
			for _, id := range spaltenIDs {
				item.Summen = append(item.Summen, m.Ergebnis.KostenFor(id))
			}
			items = append(items, item)
		}

		importedCount, _ := strconv.Atoi(r.URL.Query().Get("imported"))

		var hinweise []fixkostenHinweis
		if geloescht {
			if h := fehlenHinweisAusQuery(calc.KostenAus(ds), r.URL.Query(), paramGeloescht); h != nil {
				hinweise = append(hinweise, *h)
			}
		}

		data := struct {
			navData
			Aktuell       string
			Eingaben      []fixkostenListItem
			Spalten       []string
			ImportedCount int
			Hinweise      []fixkostenHinweis
		}{
			navData:       z.NavData(r),
			Aktuell:       "fixkosten",
			Eingaben:      items,
			Spalten:       spalten,
			ImportedCount: importedCount,
			Hinweise:      hinweise,
		}

		if err := fixkostenListeTemplate.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// fixkostenDetailApartment is one apartment row of the detail view's top
// table. Miete is shown only for Status Vermietung (an empty cell otherwise);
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

		ds, err := store.LadeDatenstand(db)
		if err != nil {
			http.Error(w, "datenstand: "+err.Error(), http.StatusInternalServerError)
			return
		}
		reihe := calc.FixkostenreiheAus(ds)
		fixkosten, ok := reihe.Eingabe(eingabeID)
		if !ok {
			http.NotFound(w, r)
			return
		}
		eingabe, erg := fixkosten.Eingabe, fixkosten.Ergebnis

		apartments := ds.Apartments

		neueste := reihe.Neueste()
		allItems := make([]fixkostenListItem, len(neueste))
		for i, m := range neueste {
			allItems[i] = fixkostenListItem{ID: m.Eingabe.ID, Label: store.MonatLabel(m.Eingabe.Monat)}
		}

		wohnungen := make([]fixkostenDetailApartment, 0, len(apartments))
		zugriff := z.Zugriff(r)
		// Columns, Summenzeile and switches follow the visible apartments,
		// matched by id (#542).
		var spalten []string
		var summen []float64
		positionen := make([]fixkostenDetailPosition, len(erg.Positionen))
		for i, p := range erg.Positionen {
			positionen[i] = fixkostenDetailPosition{Label: p.Label, LogikLabel: calc.LogikLabels[p.Logik]}
		}
		wirksam := store.WirksameEinmalzahlung(eingabe, apartments)
		var einmalzahlungSpalte bool
		for _, ap := range sichtbareWohnungen(zugriff, apartments) {
			// Only the row of a visible apartment, matched by id (#541).
			w := fixkostenDetailApartment{
				Name:      ap.Name,
				Personen:  eingabe.Personen[ap.ID],
				Abschlag:  eingabe.Abschlag[ap.ID],
				Vermietet: store.NewWohnungsregelnOhneHaus(ap).FixkostenDetailMiete() && zugriff.Darf(store.RechtMiete, ap.ID),
			}
			if w.Vermietet {
				w.Miete, w.MieteErfasst = eingabe.Miete[ap.ID]
			}
			// The Einmalzahlung is decided here: the Vermieter sees it always,
			// anybody else with the right Einmalzahlung for this apartment
			// (the Wohnungsrecht is given by the visible row).
			if v, ok := wirksam[ap.ID]; ok && zugriff.Darf(store.RechtEinmalzahlung, ap.ID) {
				w.Einmalzahlung, w.HatEinmalzahlung = v, true
				einmalzahlungSpalte = true
			}
			wohnungen = append(wohnungen, w)
			spalten = append(spalten, ap.Name)
			summen = append(summen, erg.KostenFor(ap.ID))
			for i, p := range erg.Positionen {
				positionen[i].Kosten = append(positionen[i].Kosten, p.KostenFor(ap.ID))
			}
		}

		v := calc.KostenAus(ds)
		hinweise := fixkostenHinweiseNachAenderung(v, r.URL.Query(), eingabe.Monat)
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
			Eingabe       *store.FixkostenEingabeDetails
			MonatLabel    string
			AllEingaben   []fixkostenListItem
			Wohnungen     []fixkostenDetailApartment
			Positionen    []fixkostenDetailPosition
			Preise        []fixkostenDetailPreis
			Haekchen      []fixkostenDetailHaekchen
			Spalten       []string
			Summen        []float64
			// EinmalzahlungSpalte is true if a visible row has one.
			EinmalzahlungSpalte bool
		}{
			navData:       z.NavData(r),
			Aktuell:       "fixkosten-detail",
			Hinweise:      hinweise,
			LoeschenFrage: strings.TrimSpace(fixkostenLoeschenFrage(eingabe.Monat, betroffene) + " " + sonderkostenLoeschenText(wirkung.Sonderkosten, eingabe.Monat)),
			Eingabe:       eingabe,
			MonatLabel:    store.MonatLabel(eingabe.Monat),
			AllEingaben:   allItems,
			Wohnungen:     wohnungen,
			Positionen:    positionen,
			Spalten:       spalten,
			Summen:        summen,

			EinmalzahlungSpalte: einmalzahlungSpalte,
		}
		data.Preise, data.Haekchen = buildFixkostenDetailPreise(eingabe, func(id int64) bool {
			_, ok := sichtbareWohnungPerID(zugriff, apartments, id)
			return ok
		})

		if err := fixkostenDetailTemplate.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
