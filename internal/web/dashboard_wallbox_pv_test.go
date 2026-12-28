package web

import "testing"

// Assigned months: the PV share of the Wallbox is a Verbrauchswert of the
// Wohnung in kWh.
func TestMonatsverlauf_WallboxPVAnteilVerbrauchswert(t *testing.T) {
	w2, viel := 15.0, 30.0
	for _, c := range []struct {
		name     string
		w2       *float64
		alle     bool
		pv1, pv2 float64
	}{
		{"je Wohnung", &w2, false, 20, 0},
		{"Wallbox 2 über dem Netzbezug", &viel, false, 10, 10},
		{"alle zu Wohnung 1", &viel, true, 20, 0},
		{"ohne Zuordnung", nil, false, 0, 0},
	} {
		db := openTestDB(t)
		wallboxAblesungen(t, db, nil, c.w2, c.alle)
		v := ansichtFuer(t, db, vermieterZugriff)
		for apt, want := range map[int64]float64{1: c.pv1, 2: c.pv2} {
			w, _ := v.Wohnung(apt)
			seg := segmentByLabel(w.Verlauf.Eintraege[0].Monat.VerbrauchSegmente, "Wallbox")
			if seg.Verbrauch2 != want || (want > 0) != (seg.Einheit2 == "kWh PV-Anteil") {
				t.Errorf("%s, Wohnung %d: PV = %v %q, want %v", c.name, apt, seg.Verbrauch2, seg.Einheit2, want)
			}
		}
	}
}
