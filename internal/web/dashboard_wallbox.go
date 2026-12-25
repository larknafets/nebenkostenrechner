package web

import (
	"strings"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// wallboxSumme is one line of the yearly card's Wallbox blocks. gezaehlt
// says that at least one period counted into it, also with 0.
type wallboxSumme struct {
	eur, kwh, pvKWh float64
	gezaehlt        bool
}

func (s *wallboxSumme) add(eur, kwh, pvKWh float64) {
	s.eur += eur
	s.kwh += kwh
	s.pvKWh += pvKWh
	s.gezaehlt = true
}

// wallboxTeile is what one card shows of the Wallboxen in a year, split by
// charger. offen is the amount that cannot be split because charger 2 has no
// meter value, offenMonate names those months. Together the cards' parts add
// up to the house-wide Wallboxen card.
type wallboxTeile struct {
	eins, zwei, offen wallboxSumme
	offenMonate       [12]bool
}

// add counts one period's charge. Wohnung 2 is charger 2. Wohnung 1 is charger
// 1, and with the switch "Wallboxen vollständig Wohnung 1" it pays both, then
// charger 2 is shown as its meter says and charger 1 is the rest.
func (t *wallboxTeile) add(apartmentID int64, monat string, s *calc.StromErgebnis) {
	if s == nil || !s.WallboxVerteilt {
		return
	}
	// What charger 1 does not get of the PV share went into charger 2.
	pv2 := s.PVAnteilWallboxKWh - s.Wallbox1PVKWh
	switch {
	case apartmentID == 2:
		if !s.WallboxKomplettW1 {
			t.zwei.add(s.KostenWallboxW2, s.WallboxW2KWh, pv2)
		}
	case !s.WallboxKomplettW1:
		t.eins.add(s.KostenWallboxW1, s.WallboxW1KWh, s.Wallbox1PVKWh)
	case s.WallboxW2Gemessen:
		t.zwei.add(s.Wallbox2Kosten, s.Wallbox2KWh, pv2)
		t.eins.add(s.KostenWallboxW1-s.Wallbox2Kosten, s.WallboxW1KWh-s.Wallbox2KWh, s.Wallbox1PVKWh)
	default:
		t.addOffen(monat, s)
	}
}

// addOhneZuordnung counts a period whose Wallbox costs went to nobody (switch
// off and no value of charger 2). The owners bear them.
func (t *wallboxTeile) addOhneZuordnung(monat string, s *calc.StromErgebnis) {
	if s != nil && !s.WallboxVerteilt && s.WallboxAnteilKWh+s.PVAnteilWallboxKWh > 0 {
		t.addOffen(monat, s)
	}
}

func (t *wallboxTeile) addOffen(monat string, s *calc.StromErgebnis) {
	t.offen.add(s.KostenWallbox, s.WallboxAnteilKWh, s.PVAnteilWallboxKWh)
	if d, err := time.Parse("2006-01-02", monat); err == nil && s.WallboxAnteilKWh+s.PVAnteilWallboxKWh > 0 {
		t.offenMonate[d.Month()-1] = true
	}
}

// bloecke returns the card's Wallbox blocks and the hint for an amount that
// could not be split. Without any split the one block is "Wallboxen".
func (t wallboxTeile) bloecke() (bloecke []dashboardSimpleCard, hinweis string) {
	// The bar is the block's kWh: the billed grid draw and the PV share, as in
	// the house-wide Wallboxen card.
	block := func(name string, s wallboxSumme) {
		segs := []dashboardSegment{
			{Farbe: "strom", Label: "Stromkosten", Kosten: calc.Round2(s.eur), Verbrauch: s.kwh, Einheit: "kWh"},
			{Farbe: "pv", Label: "PV-Anteil", Verbrauch: s.pvKWh, Einheit: "kWh"},
		}
		if gesamt := s.kwh + s.pvKWh; gesamt > 0 {
			for i := range segs {
				segs[i].ProzentNeuestesGesamt = segs[i].Verbrauch / gesamt * 100
			}
		}
		bloecke = append(bloecke, dashboardSimpleCard{Name: name, GesamtEUR: segs[0].Kosten, Segmente: segs})
	}
	if t.eins.gezaehlt {
		block("Wallbox 1", t.eins)
	}
	if t.zwei.gezaehlt {
		block("Wallbox 2", t.zwei)
	}
	switch {
	case !t.offen.gezaehlt:
	case len(bloecke) == 0:
		block("Wallboxen", t.offen)
	case t.offen.kwh+t.offen.pvKWh > 0:
		block("Nicht aufgeteilt", t.offen)
		var monate []string
		for i, fehlt := range t.offenMonate {
			if fehlt {
				monate = append(monate, store.Monatsnamen[i])
			}
		}
		hinweis = "Zählerwert Wallbox 2 fehlt: " + strings.Join(monate, ", ")
	}
	return bloecke, hinweis
}
