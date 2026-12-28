package calc_test

import (
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// pv_wallbox_zuerst_test.go covers the split inside the block "Wallboxen" by
// the box that gets the PV first (#620).

// wallboxStrom is the electricity result of one Ablesung with "je Wohnung
// eine" and a price of 1: submeters Wohnung 2 30 and heat pump 20, the
// Wallboxen block zwischen, charger 2 box2 (nil: no reading). With a grid draw
// of 80 the block gets 30 of it.
func wallboxStrom(t *testing.T, zuerst store.PVWallbox, zwischen float64, box2 *float64) *calc.StromErgebnis {
	t.Helper()
	stand := func(netz, w2, wp, block float64) map[string]float64 {
		m := map[string]float64{}
		for _, key := range store.MeterKeys {
			m[key] = 1000
		}
		m["strom_gesamt"] += netz
		m["strom_wohnung2"] += w2
		m["strom_waermepumpe"] += wp
		m["strom_wallbox"] += block
		return m
	}
	vorher, nachher := stand(0, 0, 0, 0), stand(80, 30, 20, zwischen)
	if box2 != nil {
		vorher[store.MeterKeyWallboxWohnung2], nachher[store.MeterKeyWallboxWohnung2] = 1000, 1000+*box2
	}
	preis := 1.0
	v := calc.KostenAus(&store.Datenstand{
		Periods: []*store.LatestPeriod{
			{ID: 1, Monat: "2026-01-01", Readings: vorher},
			{ID: 2, Monat: "2026-02-01", Readings: nachher},
		},
		Eingaben: []*store.FixkostenEingabeDetails{{
			Monat: "2026-02-01", WallboxZuordnung: store.WallboxJeWohnung, PVWallboxZuerst: zuerst,
			Strompreis: &preis, FrischwasserPreis: &preis, AbwasserPreis: &preis, EinspeisungPreis: &preis,
		}},
	})
	a, ok := v.Ablesung(2)
	if !ok || a.Kosten.Strom == nil {
		t.Fatal("keine Stromkosten")
	}
	return a.Kosten.Strom
}

// jeBox is kWh from the grid, PV kWh and costs of charger 1 and 2.
type jeBox struct{ kwh1, kwh2, pv1, pv2, eur1, eur2 float64 }

func boxen(s *calc.StromErgebnis) jeBox {
	return jeBox{s.WallboxW1KWh, s.WallboxW2KWh, s.Wallbox1PVKWh, s.Wallbox2PVKWh(), s.KostenWallboxW1, s.KostenWallboxW2}
}

func TestKostenAus_WallboxZuerst(t *testing.T) {
	kwh := func(n float64) *float64 { return &n }
	for _, c := range []struct {
		name     string
		zwischen float64
		box2     *float64
		eins     jeBox // Wallbox 1 zuerst
		zwei     jeBox // Wallbox 2 zuerst
	}{
		{"beide Boxen laden", 40, kwh(15), jeBox{15, 15, 10, 0, 15, 15}, jeBox{25, 5, 0, 10, 25, 5}},
		{"Wallbox 2 zeigt mehr als den Zwischenzähler", 40, kwh(99), jeBox{0, 30, 0, 10, 0, 30}, jeBox{0, 30, 0, 10, 0, 30}},
		{"fallender Zähler von Wallbox 2", 40, kwh(-5), jeBox{30, 0, 10, 0, 30, 0}, jeBox{30, 0, 10, 0, 30, 0}},
		// The box served with grid draw first gets the negative share.
		{"fallender Zwischenzähler", -10, kwh(15), jeBox{0, -10, 0, 0, 0, -10}, jeBox{-10, 0, 0, 0, -10, 0}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for zuerst, want := range map[store.PVWallbox]jeBox{store.PVWallbox1: c.eins, store.PVWallbox2: c.zwei} {
				if got := boxen(wallboxStrom(t, zuerst, c.zwischen, c.box2)); got != want {
					t.Errorf("%s zuerst = %+v, want %+v", zuerst, got, want)
				}
			}
		})
	}
}

// Without a value of charger 2 nothing is split, whatever the choice.
func TestKostenAus_WallboxZuerstOhneWallbox2(t *testing.T) {
	for _, zuerst := range []store.PVWallbox{store.PVWallbox1, store.PVWallbox2} {
		s := wallboxStrom(t, zuerst, 40, nil)
		if s.WallboxVerteilt || s.WallboxW2Gemessen || s.KostenWallboxW1 != 0 || s.KostenWallboxW2 != 0 || s.KostenWallbox != 30 {
			t.Errorf("%s zuerst: %+v", zuerst, s)
		}
	}
}

// Charger 2's meter never moves the costs of the heat pump or Wohnung 2.
func TestKostenAus_WallboxZuerstAendertAndereNicht(t *testing.T) {
	kwh := func(n float64) *float64 { return &n }
	for _, zuerst := range []store.PVWallbox{store.PVWallbox1, store.PVWallbox2} {
		for name, box2 := range map[string]*float64{"fehlt": nil, "0": kwh(0), "15": kwh(15), "99": kwh(99)} {
			s := wallboxStrom(t, zuerst, 40, box2)
			if s.KostenW2 != 30 || s.KostenWPGesamtUnrounded != 20 || s.KostenWallbox != 30 {
				t.Errorf("%s zuerst, Wallbox 2 %s: W2 %v, WP %v, Wallboxen %v", zuerst, name, s.KostenW2, s.KostenWPGesamtUnrounded, s.KostenWallbox)
			}
		}
	}
}
