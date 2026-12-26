package web

import (
	"strings"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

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
		hinweis = "Zählerwert Wallbox 2 fehlt: " + strings.Join(monate, ", ")
	}
	return bloecke, hinweis
}
