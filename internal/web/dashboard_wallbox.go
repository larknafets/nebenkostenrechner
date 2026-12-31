package web

import (
	"strings"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// wohnungsLadepunkte sums what the card of the Wohnung shows of the Wallboxen
// in the chosen year. A viewer of Wohnung 1 alone gets no split by charger for
// the months "alle zu Wohnung 1".
func wohnungsLadepunkte(dd dashboardData, apartmentID int64) calc.Ladepunkte {
	var l calc.Ladepunkte
	l.OhneRechtWohnung2 = apartmentID == 1 && !dd.zugriff.Sichtbar(wohnungEntitaet(2))
	for _, pk := range periodenImJahr(dd) {
		l.Add(apartmentID, pk.Monat, pk.K.Strom)
	}
	return l
}

// wallboxenBloecke are the blocks per charger of the card "Wallboxen". Without
// any single value the card's total says it all, there is no block.
func wallboxenBloecke(dd dashboardData) []dashboardSimpleCard {
	var l calc.Ladepunkte
	for _, pk := range periodenImJahr(dd) {
		l.AddOhneZuordnung(pk.Monat, pk.K.Strom)
	}
	if !l.Eins.Gezaehlt {
		return nil
	}
	bloecke, _ := wallboxBloecke(l)
	return bloecke
}

// periodenImJahr are the periods of the chosen year up to the chosen month.
func periodenImJahr(dd dashboardData) []periodKosten {
	var out []periodKosten
	for _, pk := range bisMonat(dd.PeriodenKosten, dd.Grenze(), pkMonat) {
		if y, ok := store.Abrechnungsmonat(pk.Monat).Jahr(); ok && y == dd.Jahr {
			out = append(out, pk)
		}
	}
	return out
}

// wallboxWarnung is the text of a missing value of Wallbox 2 for monate.
func wallboxWarnung(monate ...string) string {
	return "Zählerwert Wallbox 2 fehlt: " + strings.Join(monate, ", ")
}

// wallboxBloecke turns the Ladepunkt amounts from calc into the card's
// Wallbox blocks and the hint for an amount that could not be split.
func wallboxBloecke(l calc.Ladepunkte) (bloecke []dashboardSimpleCard, hinweis string) {
	calcBloecke, fehlend := l.Aufteilung()
	for _, b := range calcBloecke {
		// The bar is the block's kWh: the billed grid draw and the PV share, as in
		// the house-wide Wallboxen card.
		s := b.Summe
		segs := []dashboardSegment{
			{Farbe: "strom", Label: "Stromkosten", Kosten: calc.Round2(s.EUR), Verbrauch: s.KWh, Einheit: "kWh"},
			{Farbe: "pv", Label: "PV-Anteil", Verbrauch: s.PVKWh, Einheit: "kWh"},
		}
		if gesamt := s.KWh + s.PVKWh; gesamt > 0 {
			for i := range segs {
				segs[i].ProzentNeuestesGesamt = segs[i].Verbrauch / gesamt * 100
			}
		}
		bloecke = append(bloecke, dashboardSimpleCard{Name: b.Name, GesamtEUR: segs[0].Kosten, Segmente: segs})
	}
	if len(fehlend) > 0 {
		monate := make([]string, len(fehlend))
		for i, m := range fehlend {
			monate[i] = store.Monatsnamen[m]
		}
		hinweis = wallboxWarnung(monate...)
	}
	return bloecke, hinweis
}
