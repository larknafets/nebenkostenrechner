package web

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// ablesung_schreibrecht.go decides which meters a Zugriff may write when it
// creates a reading or completes a Teilstand (#552). Writing does not follow
// seeing: a Mieter who sees the other apartment ("fremde Wohnung") still
// writes only the meters of the own apartment and of the house.

// kannZaehlerSchreiben reports whether z may write the reading of meter key.
// A house meter (no apartment) is always allowed once the gate let the
// request through. An apartment meter needs that apartment to be visible and,
// for anyone but the Vermieter, to be the own one (the Gast has none).
func (z Zugriff) kannZaehlerSchreiben(key string) bool {
	m, ok := store.MeterByKey(key)
	if !ok {
		return false
	}
	if m.ApartmentID == 0 {
		return true
	}
	if !z.Sichtbar(wohnungEntitaet(m.ApartmentID)) {
		return false
	}
	return z.Vermieter || z.Wohnung == m.ApartmentID
}

// schreibbareZaehler lists the meter keys z may write.
func (z Zugriff) schreibbareZaehler() map[string]bool {
	out := make(map[string]bool, len(warnedMeterKeys))
	for _, k := range warnedMeterKeys {
		if z.kannZaehlerSchreiben(k) {
			out[k] = true
		}
	}
	return out
}

// zaehlerErlaubt answers 403 and reports false when the submitted form fills
// a meter z may not write. It reads only the form fields, so it runs before
// any parsing or validation of the values.
func (z Zugriff) zaehlerErlaubt(w http.ResponseWriter, r *http.Request) bool {
	for _, k := range warnedMeterKeys {
		if r.FormValue(k) != "" && !z.kannZaehlerSchreiben(k) {
			http.Error(w, "Kein Zugriff auf diesen Zähler", http.StatusForbidden)
			return false
		}
	}
	return true
}

// behalteFremdeStaende keeps the stored readings of the meters z may not
// write: the form carries none of them, saving must not drop them.
func (z Zugriff) behalteFremdeStaende(in *store.PeriodInput, gespeichert map[string]float64) {
	for k, v := range gespeichert {
		if !z.kannZaehlerSchreiben(k) {
			in.Readings[k] = v
		}
	}
}

// beschraenkeAuf limits the form to what z may write: the apartments, the
// previous values and outlier baselines of the writable meters, and the
// Wallbox note only with the right "Wallboxen" (#612).
func (d *wizardData) beschraenkeAuf(z Zugriff, db *sql.DB, apartments []store.Apartment) error {
	d.Schreibbar = z.schreibbareZaehler()
	for _, a := range apartments {
		if d.Schreibbar[fmt.Sprintf("waerme_wohnung%d", a.ID)] {
			d.Apartments = append(d.Apartments, a)
		}
	}
	d.PreviousReadings = nurSchreibbare(d.PreviousReadings, d.Schreibbar)
	d.LetzteStaende = nurSchreibbare(d.LetzteStaende, d.Schreibbar)
	d.OutlierAvg = nurSchreibbare(d.OutlierAvg, d.Schreibbar)
	d.EditReadings = nurSchreibbare(d.EditReadings, d.Schreibbar)
	mietverhaeltnisse, err := store.Mietverhaeltnisse(db)
	if err != nil {
		return err
	}
	grenze := z.sichtgrenze(mietverhaeltnisse)
	d.WallboxHinweisSichtbar = z.Sichtbar(entitaet{Art: entitaetWallbox}) && !grenze.nichts
	if !d.WallboxHinweisSichtbar {
		return nil
	}
	// The warning needs a consumption to calculate: none without an Ablesung
	// before this one.
	d.WarntWallbox2 = z.Vermieter && d.HasPrevious
	return d.setzeWallboxHinweis(db, d.Monat, grenze)
}

func nurSchreibbare(m map[string]float64, schreibbar map[string]bool) map[string]float64 {
	if m == nil {
		return nil
	}
	out := make(map[string]float64, len(m))
	for k, v := range m {
		if schreibbar[k] {
			out[k] = v
		}
	}
	return out
}
