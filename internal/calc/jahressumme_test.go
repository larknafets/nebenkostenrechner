package calc

import "testing"

func TestSummeJahr(t *testing.T) {
	got := SummeJahr([]Monatsbetraege{
		{Verbrauch: 100.10, Fixkosten: 50.005, PVGutschrift: 3.333},
		{Verbrauch: 20.20, Fixkosten: 50.005, PVGutschrift: 1.111},
	})
	want := Jahressumme{Verbrauch: 120.30, Fixkosten: 100.01, PVGutschrift: 4.44, Gesamt: 215.87, Brutto: 220.31}
	if got != want {
		t.Errorf("SummeJahr = %+v, want %+v", got, want)
	}
	if got2 := SummeZeilen([]Monatszeile{
		{Verbrauch: 10.10, Fixkosten: 1.10, Abschlag: 5, Gutschrift: 0.10},
		{Verbrauch: 20.20, Fixkosten: 2.20, Abschlag: 5, Gutschrift: 0.20, Einmalzahlung: 7.07},
	}); got2 != (Monatszeile{Verbrauch: 30.30, Fixkosten: 3.30, Abschlag: 10, Gutschrift: 0.30, Einmalzahlung: 7.07}) {
		t.Errorf("SummeZeilen = %+v", got2)
	}
	if z := SummeJahr(nil); z != (Jahressumme{}) {
		t.Errorf("SummeJahr(nil) = %+v, want zero", z)
	}
}
