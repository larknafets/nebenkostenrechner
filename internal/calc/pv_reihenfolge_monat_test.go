package calc_test

import (
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// A changed order moves the allocation in the Ablesungen of its month only.
func TestKostenAus_PVReihenfolgeJeMonat(t *testing.T) {
	stand := func(n float64) map[string]float64 {
		m := map[string]float64{}
		for _, key := range store.MeterKeys {
			m[key] = n
		}
		m["strom_gesamt"], m["strom_wohnung2"], m["strom_waermepumpe"], m["strom_wallbox"] = 100*n, 30*n, 50*n, 40*n
		return m
	}
	preis := 0.5
	eingabe := func(monat string, r store.PVReihenfolge) *store.FixkostenEingabeDetails {
		return &store.FixkostenEingabeDetails{
			Monat: monat, PVReihenfolge: r, Strompreis: &preis,
			FrischwasserPreis: &preis, AbwasserPreis: &preis, EinspeisungPreis: &preis,
		}
	}
	v := calc.KostenAus(&store.Datenstand{
		Periods: []*store.LatestPeriod{
			{ID: 1, Monat: "2026-01-01", Readings: stand(1)},
			{ID: 2, Monat: "2026-02-01", Readings: stand(2)},
			{ID: 3, Monat: "2026-03-01", Readings: stand(3)},
		},
		Eingaben: []*store.FixkostenEingabeDetails{
			eingabe("2026-02-01", store.NeuePVReihenfolge(store.PVWohnung2, store.PVWaermepumpe, store.PVWallboxen)),
			eingabe("2026-03-01", store.PVReihenfolgeStandard),
		},
	})
	for id, want := range map[int64][3]float64{2: {10, 50, 40}, 3: {30, 50, 20}} {
		a, _ := v.Ablesung(id)
		s := a.Kosten.Strom
		if got := [3]float64{s.W2AnteilKWh, s.WPAnteilKWh, s.WallboxAnteilKWh}; got != want {
			t.Errorf("Ablesung %d: Anteile W2/WP/Wallboxen = %v, want %v", id, got, want)
		}
	}
}
