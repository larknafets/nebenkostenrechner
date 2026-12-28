package calc_test

import (
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// One case per Wallbox-Zuordnung (#611). Netzbezug-Anteil Wallboxen: 20 kWh,
// 6 EUR; the meter of Wallbox 2 shows 12 kWh where it has both values.
func TestWallbox_Zuordnung(t *testing.T) {
	null := map[string]float64{store.MeterKeyWallboxWohnung2: 0}
	zwoelf := map[string]float64{store.MeterKeyWallboxWohnung2: 12}
	for _, c := range []struct {
		name      string
		zuordnung store.WallboxZuordnung
		prev, cur map[string]float64
		w1, w2    float64 // EUR
		verteilt  bool
		gemessen  bool // Wallbox 2 has a consumption
	}{
		{"alle zu Wohnung 1", store.WallboxWohnung1, null, zwoelf, 6, 0, true, true},
		{"je Wohnung eine", store.WallboxJeWohnung, null, zwoelf, 2.4, 3.6, true, true},
		{"getrennt, auch mit Einzelwerten", store.WallboxGetrennt, null, zwoelf, 0, 0, false, true},
		{"je Wohnung eine ohne Wert", store.WallboxJeWohnung, null, nil, 0, 0, false, false},
		{"je Wohnung eine ohne Vorwert", store.WallboxJeWohnung, nil, zwoelf, 0, 0, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := wallboxKosten(t, 0.30, c.zuordnung, c.prev, c.cur)
			s := a.Kosten.Strom
			if got1, got2 := a.Kosten.Anteil(1).WallboxKosten, a.Kosten.Anteil(2).WallboxKosten; !gleich(got1, c.w1) || !gleich(got2, c.w2) {
				t.Errorf("Wohnung 1 %v, Wohnung 2 %v, want %v / %v", got1, got2, c.w1, c.w2)
			}
			if !gleich(s.KostenWallbox, 6) || s.WallboxVerteilt != c.verteilt || s.WallboxW2Gemessen != c.gemessen || s.WallboxZuordnung != c.zuordnung {
				t.Errorf("Kosten %v verteilt %v gemessen %v Zuordnung %q", s.KostenWallbox, s.WallboxVerteilt, s.WallboxW2Gemessen, s.WallboxZuordnung)
			}
		})
	}
}
