package steuer

import (
	"testing"

	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// wallboxDaten is kostenDaten with the Wallbox-Zuordnung in every month. The
// Zwischenzähler "Wallboxen" counts 40 kWh a month, all from the grid: 40 x
// 0,22 = 8,80 EUR, over the rented months August to December 44,00 EUR.
// mitWallbox2 also gives charger 2 a meter value (10 kWh a month).
func wallboxDaten(z store.WallboxZuordnung, mitWallbox2 bool) abr.BerechnungsDaten {
	d := kostenDaten()
	for _, e := range d.Pruef.Eingaben {
		e.WallboxZuordnung = z
	}
	if mitWallbox2 {
		for i, p := range d.Pruef.Periods {
			p.Readings[store.MeterKeyWallboxWohnung2] = float64(i * 10)
		}
	}
	d.Kosten = calc.New(calc.Daten{Periods: d.Pruef.Periods, Eingaben: d.Pruef.Eingaben, Apartments: d.Pruef.Apartments, Haus: d.Pruef.Haus})
	return d
}

func wallboxEintraege(u Uebersicht) []NichtBeruecksichtigt {
	var out []NichtBeruecksichtigt
	for _, n := range u.NichtBeruecksichtigt {
		if n.Grund == GrundKeinerWohnungZugeordnet {
			out = append(out, n)
		}
	}
	return out
}

// #615: Wallbox costs without a Wohnung are listed, from "getrennt" months and
// from months without the value of charger 2.
func TestBerechne_WallboxOhneZuordnung(t *testing.T) {
	for name, d := range map[string]abr.BerechnungsDaten{
		"getrennt":                  wallboxDaten(store.WallboxGetrennt, true),
		"je Wohnung eine ohne Wert": wallboxDaten(store.WallboxJeWohnung, false),
	} {
		u := Berechne(d, 2025, stichtag)
		got := wallboxEintraege(u)
		if len(got) != 1 || got[0].Bezeichnung != "Wallboxen" || got[0].Betrag != 44 {
			t.Errorf("%s: Eintraege = %+v, want Wallboxen 44", name, got)
		}
		for _, b := range []KostenBlock{u.Umgelegt, u.NichtUmgelegt} {
			for _, z := range b.Direkt {
				if z.Bezeichnung == "Wallbox Wohnung 2" {
					t.Errorf("%s: Wallbox in einem Kostenblock: %+v", name, z)
				}
			}
		}
	}
	for name, d := range map[string]abr.BerechnungsDaten{
		"alle zu Wohnung 1":        wallboxDaten(store.WallboxWohnung1, false),
		"je Wohnung eine mit Wert": wallboxDaten(store.WallboxJeWohnung, true),
	} {
		if got := wallboxEintraege(Berechne(d, 2025, stichtag)); len(got) != 0 {
			t.Errorf("%s: Eintraege = %+v, want none", name, got)
		}
	}
}

// The deductible sum is the same as if the Wallboxen had used nothing.
func TestBerechne_WallboxOhneZuordnung_SummeUnveraendert(t *testing.T) {
	ohne := wallboxDaten(store.WallboxGetrennt, false)
	for _, p := range ohne.Pruef.Periods {
		p.Readings["strom_wallbox"] = 0
	}
	ohne.Kosten = calc.New(calc.Daten{Periods: ohne.Pruef.Periods, Eingaben: ohne.Pruef.Eingaben, Apartments: ohne.Pruef.Apartments, Haus: ohne.Pruef.Haus})
	want := Berechne(ohne, 2025, stichtag)
	got := Berechne(wallboxDaten(store.WallboxGetrennt, false), 2025, stichtag)
	if len(wallboxEintraege(want)) != 0 || len(wallboxEintraege(got)) != 1 {
		t.Fatalf("Testdaten: %+v / %+v", want.NichtBeruecksichtigt, got.NichtBeruecksichtigt)
	}
	if want.AbziehbarGesamt == 0 || got.AbziehbarGesamt != want.AbziehbarGesamt {
		t.Errorf("AbziehbarGesamt = %v, want %v", got.AbziehbarGesamt, want.AbziehbarGesamt)
	}
}
