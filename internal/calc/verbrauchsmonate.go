package calc

import "sort"

// The Verbrauchskosten of one apartment per Abrechnungsmonat, split by Posten
// (Strom, Wallbox, Heizung/Warmwasser, Wasser, PV-Gutschrift). The Dashboard
// picks the months and Posten it shows from here and sums nothing itself.

// Verbrauchsmonat is one apartment's Verbrauchskosten of an Abrechnungsmonat,
// summed over the month's Ablesungen. The amounts are not rounded. The
// quantities are the raw consumption shown beside the amounts.
type Verbrauchsmonat struct {
	Monat string
	// HatStrom says that the apartment carries a Strom position
	// (Wohnungsanteil.HatStrom), whatever its value.
	HatStrom bool

	Strom, Wallbox, Heizung, Wasser float64
	// PVGutschrift is a credit, no Verbrauchskosten: Verbrauch leaves it out.
	PVGutschrift float64

	StromKWh, WallboxKWh, HeizungWPKWh, HeizungMWh, WasserM3, PVAnteilKWh float64
	WallboxPVKWh                                                          float64
}

// Verbrauch is the month's Verbrauchskosten: the four Posten summed unrounded,
// rounded to the cent. The PV-Gutschrift is left out.
func (m Verbrauchsmonat) Verbrauch() float64 {
	return Round2(m.Strom + m.Wallbox + m.Heizung + m.Wasser)
}

// Verbrauchsmonate folds the Ablesungen into one Verbrauchsmonat per
// Abrechnungsmonat for apartmentID, oldest month first. Ablesungen of one
// month are summed in the order given.
func Verbrauchsmonate(apartmentID int64, kosten []MonatsKosten) []Verbrauchsmonat {
	byMonat := map[string]*Verbrauchsmonat{}
	for _, k := range kosten {
		m, ok := byMonat[k.Monat]
		if !ok {
			m = &Verbrauchsmonat{Monat: k.Monat}
			byMonat[k.Monat] = m
		}
		a := k.Kosten.Anteil(apartmentID)
		m.HatStrom = a.HatStrom
		m.Strom += a.StromKosten
		m.Wallbox += a.WallboxKosten
		m.Heizung += a.HeizungKosten
		m.Wasser += a.WasserKosten
		m.PVGutschrift += a.PVGutschrift
		m.StromKWh += a.StromKWh
		m.WallboxKWh += a.WallboxKWh
		m.WallboxPVKWh += a.WallboxPVKWh
		m.HeizungWPKWh += a.HeizungWPKWh
		m.HeizungMWh += a.HeizungMWh
		m.WasserM3 += a.WasserM3
		m.PVAnteilKWh += a.PVAnteilKWh
	}
	out := make([]Verbrauchsmonat, 0, len(byMonat))
	for _, m := range byMonat {
		out = append(out, *m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Monat < out[j].Monat })
	return out
}

// Verbrauchssumme is the sum of Verbrauchsmonate over a period, every Posten
// rounded to the cent. Verbrauch is the sum of the four rounded Posten
// (without the PV-Gutschrift), rounded again.
type Verbrauchssumme struct {
	Strom, Wallbox, Heizung, Wasser float64
	Verbrauch                       float64
	PVGutschrift                    float64
	// HatPVGutschrift says that the unrounded PV-Gutschrift is not 0.
	HatPVGutschrift bool
	PVAnteilKWh     float64
}

// SummeVerbrauch sums the months for which imZeitraum is true.
func SummeVerbrauch(monate []Verbrauchsmonat, imZeitraum func(monat string) bool) Verbrauchssumme {
	var s Verbrauchssumme
	for _, m := range monate {
		if !imZeitraum(m.Monat) {
			continue
		}
		s.Strom += m.Strom
		s.Wallbox += m.Wallbox
		s.Heizung += m.Heizung
		s.Wasser += m.Wasser
		s.PVGutschrift += m.PVGutschrift
		s.PVAnteilKWh += m.PVAnteilKWh
	}
	s.Strom, s.Wallbox, s.Heizung, s.Wasser = Round2(s.Strom), Round2(s.Wallbox), Round2(s.Heizung), Round2(s.Wasser)
	s.HatPVGutschrift = s.PVGutschrift != 0
	s.PVGutschrift = Round2(s.PVGutschrift)
	s.Verbrauch = Round2(s.Strom + s.Wallbox + s.Heizung + s.Wasser)
	return s
}
