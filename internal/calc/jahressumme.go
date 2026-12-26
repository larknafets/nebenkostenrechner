package calc

// Monatsbetraege are one month's amounts as the Monatsverlauf shows them
// (already rounded per month).
type Monatsbetraege struct {
	Verbrauch, Fixkosten, PVGutschrift float64
}

// Jahressumme is the year-summary row of the Monatsverlauf: the months'
// amounts summed and rounded to the cent. Gesamt is net of the PV-Gutschrift,
// Brutto is Verbrauch plus Fixkosten without it.
type Jahressumme struct {
	Verbrauch, Fixkosten, PVGutschrift float64
	Gesamt, Brutto                     float64
}

// SummeZeilen is the column total of Verlauf lines, every column rounded to
// the cent. Monat and Saldo are not summed and stay empty.
func SummeZeilen(zeilen []Monatszeile) Monatszeile {
	var s Monatszeile
	for _, z := range zeilen {
		s.Verbrauch += z.Verbrauch
		s.Fixkosten += z.Fixkosten
		s.Abschlag += z.Abschlag
		s.Gutschrift += z.Gutschrift
		s.Einmalzahlung += z.Einmalzahlung
	}
	s.Verbrauch, s.Fixkosten, s.Abschlag, s.Gutschrift, s.Einmalzahlung = Round2(s.Verbrauch), Round2(s.Fixkosten), Round2(s.Abschlag), Round2(s.Gutschrift), Round2(s.Einmalzahlung)
	return s
}

// SummeJahr sums the months of one calendar year.
func SummeJahr(monate []Monatsbetraege) Jahressumme {
	var v, f, g float64
	for _, m := range monate {
		v += m.Verbrauch
		f += m.Fixkosten
		g += m.PVGutschrift
	}
	return Jahressumme{
		Verbrauch: Round2(v), Fixkosten: Round2(f), PVGutschrift: Round2(g),
		Gesamt: Round2(v + f - g), Brutto: Round2(v + f),
	}
}
