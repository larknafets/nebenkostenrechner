package web

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// wizardData is the reading form's template data - shared by "erfassen"
// (recording a fresh reading) and "korrigieren" (correcting, Ticket #34:
// editing a reading in place, prefilled with its own current values).
// HasPrevious/PreviousReadings/PreviousReadingDate/OutlierAvg always
// describe the genuine previous period - the negative-consumption/
// outlier-warning baseline the new values are checked against - never
// the reading being edited itself.
type wizardData struct {
	// Stand is the marker of the Ablesung being corrected (#625).
	Stand string
	navData
	Aktuell    string
	FormAction string
	IsEdit     bool
	// Vervollstaendigen: the edit form completes a Teilstand, the reader is at
	// the meter as for a new reading.
	Vervollstaendigen bool
	ReadingDate       string
	// Monat is the billing month (Abrechnungsmonat) field's value
	// ("YYYY-MM", <input type="month">'s format), separate from
	// ReadingDate - preassigned by store.VorbelegterMonat in create mode,
	// from the reading's own value in edit mode (Issue #86).
	Monat string
	// Fruehestens is the month of the last reading ("YYYY-MM", "" without
	// one), the lower bound of the preassigned Monat. Only in create mode.
	Fruehestens      string
	Apartments       []store.Apartment
	HasPrevious      bool
	PreviousReadings map[string]float64
	// LetzteStaende is the newest value of each meter in the Ablesungen before
	// this one, so a meter left blank last time still has one (#604).
	LetzteStaende       map[string]float64
	PreviousReadingDate string
	HasOutlierBaseline  bool
	OutlierAvg          map[string]float64

	// EditReadings prefills the meter inputs' value= in edit mode with the
	// reading's own current meter readings (Zählerstände) - distinct from
	// PreviousReadings above, which stays the actual previous period for
	// the warning comparison.
	EditReadings map[string]float64

	// EinzelzaehlerFelder are the optional Wallbox-Einzelzähler inputs
	// (#224), shown below the Wallboxen field.
	EinzelzaehlerFelder []store.Meter

	// WallboxHinweis is the note below the Wallbox-Einzelzähler: the
	// Wallbox-Zuordnung in the Fixkosteneingabe of the Abrechnungsmonat (#359),
	// or that the Fixkosten are missing. It is no field of the Ablesung.
	// WallboxHinweisJSON lets the script update the note when the month changes.
	WallboxHinweis     string
	WallboxHinweisJSON string

	// NoPeriods gates the CSV import button (Ticket #54) - only offered
	// as a bootstrap path into a genuinely empty database, never set in
	// edit mode (handleEditWizardForm leaves it at its zero value,
	// false).
	NoPeriods bool

	// Schreibbar holds the meter keys the viewer may write (own apartment and
	// house, #552). The form offers no other meter.
	Schreibbar map[string]bool
	// WallboxHinweisSichtbar is false without the right "Wallboxen" (#612).
	WallboxHinweisSichtbar bool
	// WarntWallbox2 is true for a Vermieter whose Ablesung has one before it
	// (#614). WallboxWarnung is the warning of the form as it opens, "" without
	// one, the script keeps it up to date.
	WarntWallbox2  bool
	WallboxWarnung string
}

// AmZaehler is true where values are read off the meters: a new reading and the
// completion of a Teilstand (#604).
func (d wizardData) AmZaehler() bool { return !d.IsEdit || d.Vervollstaendigen }

// Zuletzt is the last value of meter key, shown below its field while at the
// meter (#604), "" without one. LetzteStaende holds only the meters the viewer
// may write.
func (d wizardData) Zuletzt(key string) string {
	v, ok := d.LetzteStaende[key]
	if !d.AmZaehler() || !ok {
		return ""
	}
	return formatDecimalDE3(v)
}

// ohneGrenze loads every Ablesung: "zuletzt:" reaches back as far as needed,
// the warnings look at the newest four only. SQLite reads LIMIT -1 as none.
// shortcut: one query per Ablesung, fine for the monthly readings of one house.
const ohneGrenze = -1

// letzteStaende takes the newest value of each meter from recent, newest first.
func letzteStaende(recent []store.PeriodReadings) map[string]float64 {
	werte := map[string]float64{}
	for _, p := range recent {
		for key, v := range p.Readings {
			if _, ok := werte[key]; !ok {
				werte[key] = v
			}
		}
	}
	return werte
}

// einzelzaehlerFelder lists the optional Einzelzähler in form order, taken
// from the store's meter descriptor.
var einzelzaehlerFelder = func() []store.Meter {
	var out []store.Meter
	for _, m := range store.MeterDefs() {
		if m.Optional {
			out = append(out, m)
		}
	}
	return out
}()

// redirectIfOpenTeilstand redirects to the open Teilstand's completion
// (Vervollständigung) and reports whether it did - so the "New reading" form
// leads to completing instead of offering a form the store would refuse
// (store.PeriodOpenTeilstandError). Callers must return immediately when this
// reports true (or a non-nil err, which it has already turned into a 500).
func redirectIfOpenTeilstand(w http.ResponseWriter, r *http.Request, db *sql.DB) (redirected bool) {
	teilstandID, hasOpenTeilstand, err := store.OffenerTeilstand(db)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return true
	}
	if !hasOpenTeilstand {
		return false
	}
	http.Redirect(w, r, fmt.Sprintf("%s/ablesungen/%d/bearbeiten", requestBase(r), teilstandID), http.StatusFound)
	return true
}

func handleWizardForm(z *Zugang) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		zg := z.Zugriff(r)

		// Teilstand/partial reading (Ticket #129): as long as the newest
		// reading is still open, "New reading" leads to completing it
		// instead - no second open reading in parallel.
		if redirectIfOpenTeilstand(w, r, db) {
			return
		}

		apartments, err := store.Apartments(db)
		if err != nil {
			http.Error(w, "apartments: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// 4 periods give the 3 consumption diffs the outlier-warning
		// baseline averages over (Ticket #13); the newest of them also
		// doubles as "previous" for the negative-consumption/gap checks
		// (Ticket #12).
		alle, err := store.RecentPeriodReadings(db, ohneGrenze)
		if err != nil {
			http.Error(w, "recent periods: "+err.Error(), http.StatusInternalServerError)
			return
		}
		recent := alle[:min(4, len(alle))]

		heute := uhr()
		var letzter store.Abrechnungsmonat
		if len(alle) > 0 {
			letzter = store.Abrechnungsmonat(alle[0].Monat)
		}

		data := wizardData{
			navData:     z.NavData(r),
			Aktuell:     "ablesungen",
			FormAction:  requestBase(r) + "/ablesungen",
			ReadingDate: heute.Format("2006-01-02"),
			Monat:       string(monatInputFromStored(string(store.VorbelegterMonat(heute, letzter)))),
			Fruehestens: string(monatInputFromStored(string(letzter))),
			NoPeriods:   len(alle) == 0,

			EinzelzaehlerFelder: einzelzaehlerFelder,
		}
		if len(recent) > 0 {
			data.HasPrevious = true
			data.PreviousReadings = recent[0].Readings
			data.LetzteStaende = letzteStaende(alle)
			data.PreviousReadingDate = recent[0].ReadingDate
		}
		data.OutlierAvg, data.HasOutlierBaseline = outlierAvg(recent)
		if err := data.beschraenkeAuf(zg, db, apartments); err != nil {
			http.Error(w, "fixkosten: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if err := wizardTemplate.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// setzeWallboxHinweis fills the Wallbox note for monat ("YYYY-MM") from the
// Fixkosteneingaben grenze shows.
func (d *wizardData) setzeWallboxHinweis(db *sql.DB, monat string, grenze sichtgrenze) error {
	eingaben, err := store.AllFixkostenEingabenDetails(db)
	if err != nil {
		return err
	}
	eingaben = nurMonate(eingaben, grenze.zeigt, func(e *store.FixkostenEingabeDetails) string { return e.Monat })
	hinweise := neueWallboxHinweisDaten(eingaben)
	hinweise.Ab = string(monatInputFromStored(grenze.ab))
	d.WallboxHinweis = hinweise.text(monat)
	if d.WarntWallbox2 {
		_, vorwert := d.PreviousReadings[store.MeterKeyWallboxWohnung2]
		_, wert := d.EditReadings[store.MeterKeyWallboxWohnung2]
		hinweise.mitWarnungen(eingaben, vorwert)
		if !vorwert || !wert {
			d.WallboxWarnung = hinweise.Warnungen[monat]
		}
	}
	d.WallboxHinweisJSON = hinweise.json()
	return nil
}

// teilstandAnspruch resolves AnlegenOderVermieter for the request (called by
// Gate): the Anspruch of the routes that correct a reading. Completing a Teilstand (partial reading, Ticket #130)
// needs only the right to create a reading, just as creating it in the first
// place (Ticket #129). An already complete reading stays reserved for the
// Vermieter. An id that doesn't (or no longer) exist returns 404 directly
// instead of a login redirect - its existence isn't information worth
// protecting here. Only intended for routes with a numeric {id} path
// parameter that are also already behind withDB (dbFromContext needs its DB in
// the context).
//
// A reading before the Sichtgrenze of zg answers 404 too (#647), unless it is
// the open Teilstand and zg may complete it.
func teilstandAnspruch(w http.ResponseWriter, r *http.Request, zg Zugriff) (Anspruch, bool) {
	db := dbFromContext(r.Context())
	periodID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid period id", http.StatusBadRequest)
		return Anspruch{}, false
	}
	complete, err := store.PeriodComplete(db, periodID)
	if err != nil {
		if errors.Is(err, store.ErrPeriodNotFound) {
			http.NotFound(w, r)
			return Anspruch{}, false
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return Anspruch{}, false
	}
	verborgen, err := ablesungVerborgen(db, zg, periodID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return Anspruch{}, false
	}
	if verborgen {
		// Only the open Teilstand, the one "Neue Ablesung" leads to: an older
		// reading with a gap stays hidden.
		offen, ok, err := store.OffenerTeilstand(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return Anspruch{}, false
		}
		if !ok || offen != periodID || !zg.Darf(store.RechtAblesungAnlegen, 0) {
			http.NotFound(w, r)
			return Anspruch{}, false
		}
	}
	if !complete {
		return Braucht(store.RechtAblesungAnlegen), true
	}
	return NurVermieter, true
}

// handleEditWizardForm serves the "korrigieren" (correcting) form for an
// arbitrary reading (Ticket #44 - generalized from Ticket #34's
// latest-only version), prefilled with its own current values. The
// negative-consumption/outlier-warning baseline always compares against
// the genuine previous period - the one chronologically before the
// reading being edited, regardless of whether newer readings exist after
// it.
func handleEditWizardForm(z *Zugang) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		periodID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "invalid period id", http.StatusBadRequest)
			return
		}

		apartments, err := store.Apartments(db)
		if err != nil {
			http.Error(w, "apartments: "+err.Error(), http.StatusInternalServerError)
			return
		}

		marke, err := stand(db, store.EintragAblesung, periodID)
		if err != nil {
			http.Error(w, "stand: "+err.Error(), http.StatusInternalServerError)
			return
		}

		target, err := store.GetPeriodDetails(db, periodID)
		if err != nil {
			http.Error(w, "period: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if target == nil {
			http.NotFound(w, r)
			return
		}

		alle, err := store.PeriodReadingsBefore(db, periodID, ohneGrenze)
		if err != nil {
			http.Error(w, "recent periods: "+err.Error(), http.StatusInternalServerError)
			return
		}
		recent := alle[:min(4, len(alle))]

		data := wizardData{
			navData:             z.NavData(r),
			Aktuell:             "ablesungen",
			FormAction:          fmt.Sprintf("%s/ablesungen/%d", requestBase(r), target.ID),
			IsEdit:              true,
			Stand:               marke,
			Vervollstaendigen:   target.Teilstand().IstTeilstand,
			ReadingDate:         target.ReadingDate,
			Monat:               string(monatInputFromStored(target.Monat)),
			EditReadings:        target.Readings,
			EinzelzaehlerFelder: einzelzaehlerFelder,
		}
		if len(recent) > 0 {
			data.HasPrevious = true
			data.PreviousReadings = recent[0].Readings
			data.LetzteStaende = letzteStaende(alle)
			data.PreviousReadingDate = recent[0].ReadingDate
		}
		data.OutlierAvg, data.HasOutlierBaseline = outlierAvg(recent)
		if err := data.beschraenkeAuf(z.Zugriff(r), db, apartments); err != nil {
			http.Error(w, "fixkosten: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if err := wizardTemplate.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// parsePeriodInput parses a reading form (shared by handleCreateAblesung
// and handleUpdateAblesung - Ticket #34, same fields either way, only what
// happens with the result differs).
// monatInput is an <input type="month">'s value ("YYYY-MM") - the wizard-
// facing billing-month (Abrechnungsmonat) format, distinct from
// periods.monat's persisted "YYYY-MM-01" (Issue #86 code review: this was
// scattered as ad-hoc string slicing/concatenation across parsePeriodInput
// and the edit form).
type monatInput string

// monatInputFromStored converts periods.monat ("YYYY-MM-01") to its
// <input type="month"> value ("YYYY-MM"). Returns "" if stored is too
// short to safely take the first 7 characters from - the store checks the
// order of Monat values (see store/reihe.go), not their format, so a
// malformed value can in principle reach the edit form; a blank field beats
// a panic.
func monatInputFromStored(stored string) monatInput {
	if len(stored) < 7 {
		return ""
	}
	return monatInput(stored[:7])
}

// toStored converts the wizard field's value back to periods.monat's
// format, appending "-01" to a bare "YYYY-MM" if needed. Already-
// normalized input passes through unchanged.
func (m monatInput) toStored() string {
	if len(m) == 7 {
		return string(m) + "-01"
	}
	return string(m)
}

func parsePeriodInput(r *http.Request) (store.PeriodInput, error) {
	readings := make(map[string]float64, len(warnedMeterKeys))
	for _, key := range warnedMeterKeys {
		raw := r.FormValue(key)
		if raw == "" {
			// Teilstand (Ticket #129): deliberately left blank. For an
			// optional Einzelzähler (#224) it simply means "nicht erfasst".
			continue
		}
		v, err := parseZahlDE(raw, true)
		// "Inf" and "NaN" (#625) are no numbers to parseZahlDE. Checked here, not in
		// PeriodInput.Validate: a stored one on a meter the person may not
		// write must not block their save.
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return store.PeriodInput{}, fmt.Errorf("ungültiger Zählerstand für %s", key)
		}
		readings[key] = v
	}

	in := store.PeriodInput{
		ReadingDate: r.FormValue("reading_date"),
		Monat:       monatInput(r.FormValue("monat")).toStored(),
		Readings:    readings,
	}
	if err := in.Validate(); err != nil {
		return store.PeriodInput{}, ablesungFormularFehler(err)
	}
	return in, nil
}

// ablesungFormularFehler turns the *store.EingabeFehler of PeriodInput.Validate
// into the German form message.
func ablesungFormularFehler(err error) error {
	var ef *store.EingabeFehler
	if !errors.As(err, &ef) {
		return err
	}
	switch ef.Feld {
	case store.FeldReadingDate:
		return imFeld("reading_date", "ungültiges Ablesedatum %q (Format JJJJ-MM-TT)", ef.Wert)
	case store.FeldMonat:
		return imFeld("monat", "ungültiger Abrechnungsmonat %q (Format JJJJ-MM)", ef.Wert)
	}
	return err
}

// ablesungStoreFehler words a *store.EingabeFehler that CreatePeriod or
// UpdatePeriod returned (a caller that skipped parsePeriodInput). It returns
// nil for every other error.
func ablesungStoreFehler(err error) error {
	var ef *store.EingabeFehler
	if !errors.As(err, &ef) {
		return nil
	}
	return ablesungFormularFehler(ef)
}

func handleCreateAblesung(z *Zugang) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form: "+err.Error(), http.StatusBadRequest)
			return
		}
		// Visibility first, before any other check and before saving (#552).
		if !z.Zugriff(r).zaehlerErlaubt(w, r) {
			return
		}

		in, err := parsePeriodInput(r)
		if err != nil {
			badRequestParse(w, err)
			return
		}

		periodID, err := store.CreatePeriod(db, in)
		if err != nil {
			// Teilstand/partial reading (Ticket #129): a second open
			// reading is refused by the store, even for a direct POST
			// (e.g. a stale form). Lead to completing the open one, like
			// the GET form does.
			var open *store.PeriodOpenTeilstandError
			if errors.As(err, &open) {
				http.Redirect(w, r, fmt.Sprintf("%s/ablesungen/%d/bearbeiten", requestBase(r), open.ID), http.StatusFound)
				return
			}
			if msg, feld, ok := reiheFehler(err); ok {
				badRequestFeld(w, msg, feld)
				return
			}
			if mapped := ablesungStoreFehler(err); mapped != nil {
				badRequestParse(w, mapped)
				return
			}
			http.Error(w, "save: "+err.Error(), http.StatusInternalServerError)
			return
		}

		ziel, err := ablesungGespeichertURL(r, db, z.Zugriff(r), periodID)
		if err != nil {
			http.Error(w, "fixkosten: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, ziel, http.StatusFound)
	}
}

// handleUpdateAblesung corrects an existing reading in place (Ticket #34,
// generalized to any period by Ticket #44 - no restriction to the latest
// one anymore, see store.UpdatePeriod). The neighbor-date reorder guard
// lives in store.UpdatePeriod itself; this handler only translates its
// typed errors into the German user-facing messages.
func handleUpdateAblesung(z *Zugang) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		periodID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "invalid period id", http.StatusBadRequest)
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form: "+err.Error(), http.StatusBadRequest)
			return
		}
		// Visibility first, before any other check and before saving (#552).
		zg := z.Zugriff(r)
		if !zg.zaehlerErlaubt(w, r) {
			return
		}
		speicherSperre.Lock()
		defer speicherSperre.Unlock()

		existing, err := store.GetPeriodDetails(db, periodID)
		if err != nil {
			http.Error(w, "period: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if existing == nil {
			http.NotFound(w, r)
			return
		}
		aktuell, err := stand(db, store.EintragAblesung, periodID)
		if !passtStand(w, r, aktuell, err) {
			return
		}

		in, err := parsePeriodInput(r)
		if err != nil {
			badRequestParse(w, err)
			return
		}
		zg.behalteFremdeStaende(&in, existing.Readings)

		if err := store.UpdatePeriod(db, periodID, in); err != nil {
			if msg, feld, ok := reiheFehler(err); ok {
				badRequestFeld(w, msg, feld)
			} else if mapped := ablesungStoreFehler(err); mapped != nil {
				badRequestParse(w, mapped)
			} else {
				http.Error(w, "save: "+err.Error(), http.StatusInternalServerError)
			}
			return
		}

		ziel, err := ablesungGespeichertURL(r, db, zg, periodID)
		if err != nil {
			http.Error(w, "fixkosten: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, ziel, http.StatusFound)
	}
}

// handleDeleteAblesung deletes a period (Ticket #45). Any period is
// deletable, including the last remaining one - no "closed" (abgeschlossen)
// status exists in this app; the confirmation overlay (data-bestaetigen in
// ablesung.html) is the only safety net.
func handleDeleteAblesung() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		periodID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "invalid period id", http.StatusBadRequest)
			return
		}

		// Read before the lock: a slow upload must not block other saves.
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form: "+err.Error(), http.StatusBadRequest)
			return
		}
		speicherSperre.Lock()
		defer speicherSperre.Unlock()
		existing, err := store.GetPeriodDetails(db, periodID)
		if err != nil {
			http.Error(w, "period: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if existing == nil {
			http.NotFound(w, r)
			return
		}
		aktuell, err := stand(db, store.EintragAblesung, periodID)
		if !passtStand(w, r, aktuell, err) {
			return
		}

		if err := store.DeletePeriod(db, periodID); err != nil {
			if errors.Is(err, store.ErrPeriodNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "delete: "+err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, requestBase(r)+"/ablesungen", http.StatusFound)
	}
}
