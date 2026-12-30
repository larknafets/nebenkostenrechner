package web

import (
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
)

// TestAbrechnung_PostenWieDashboard: for the demo data, the Dashboard's
// Jahreskarte and the Jahresabrechnung show the same yearly amount per Posten
// (Strom, Wallbox, Heizung, Wasser, PV-Gutschrift). Both read it from calc.
// The Verbrauch total is compared too, it is equal for the demo data. It can
// differ by a cent elsewhere: the card rounds per Posten and year, the
// Abrechnung's Monatsverlauf per month (the two roundings stay as they are).
func TestAbrechnung_PostenWieDashboard(t *testing.T) {
	db := demoDBFuerSaldoVergleich(t) // every Posten counts in the Abrechnung
	dd, _, _, err := loadDashboardData(db, wunsch{}, 2026)
	if err != nil {
		t.Fatalf("loadDashboardData: %v", err)
	}
	for _, apt := range dd.Apartments {
		for _, jahr := range []int{2023, 2024, 2025} {
			erg, err := berechneAbrechnungDB(db, jahr, apt.ID)
			if err != nil || erg.Abrechnung == nil {
				t.Fatalf("%s %d: err %v", apt.Name, jahr, err)
			}
			ab := erg.Abrechnung
			card := buildJahresCard(apt.ID, apt.Name, apt.QM, apt.FlurstueckGroesse, jahr, dd.PeriodenKosten, dd.FixkostenListe, dashboardPosten(dd, apt))

			var strom, wallbox, gutschrift float64
			if ab.Strom != nil {
				strom = ab.Strom.Kosten
			}
			if ab.Wallbox != nil {
				wallbox = ab.Wallbox.Kosten
			}
			if ab.PVGutschrift != nil {
				gutschrift = ab.PVGutschrift.Betrag
			}
			for _, c := range []struct {
				posten    string
				abr, card float64
			}{
				{"Strom", strom, card.StromEUR},
				{"Wallbox", wallbox, card.WallboxEUR},
				{"Heizung", ab.Heizung.Betrag, card.HeizungEUR},
				{"Wasser", ab.Wasser.Betrag, card.WasserEUR},
				{"PV-Gutschrift", gutschrift, card.PVGutschriftEUR},
				{"Verbrauch", ab.Monatsverlauf.Verbrauch, card.VerbrauchEUR},
			} {
				if calc.Round2(c.abr) != calc.Round2(c.card) {
					t.Errorf("%s %d %s: Abrechnung %.2f, Dashboard %.2f", apt.Name, jahr, c.posten, c.abr, c.card)
				}
			}
		}
	}
}
