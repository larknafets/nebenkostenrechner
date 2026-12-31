package web

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #559: the Dashboard balance counts the Einmalzahlung of the
// months like the Abrechnung. The Dashboard has no Übertrag Vorjahre of its
// own, it starts at the first Fixkosteneingabe, so the comparison with the
// Abrechnung is the change over the period (the Jahressaldo).

// dashboardSaldo is the latest balance of the apartment on the Dashboard.
func dashboardSaldo(t *testing.T, db *sql.DB, apartmentID int64) float64 {
	t.Helper()
	dd, _, offen, err := loadDashboardData(db, wunsch{}, 2026)
	if err != nil {
		t.Fatalf("loadDashboardData: %v", err)
	}
	_, verlauf := buildEntityView(dd, offen, apartmentID)
	if verlauf.LatestSaldo == nil {
		t.Fatal("the Dashboard has no balance")
	}
	return verlauf.LatestSaldo.Wert()
}

func TestDashboardSaldo_EinmalzahlungZaehltWieAbschlag(t *testing.T) {
	db := teiljahrDB(t, true)
	ohne := dashboardSaldo(t, db, 2)
	einmalzahlungIn(t, db, "2026-11-01", 100)
	einmalzahlungIn(t, db, "2026-12-01", -30.5)
	if got, want := dashboardSaldo(t, db, 2), calc.Round2(ohne+69.5); got != want {
		t.Errorf("Dashboard-Saldo = %.2f, want %.2f (ohne Einmalzahlung %.2f)", got, want, ohne)
	}
}

// With Einmalzahlungen in the demo data the Jahressaldo of the Abrechnung is
// still the Dashboard change over the year, to the cent.
func TestDashboardSaldo_MitEinmalzahlungGleichAbrechnung(t *testing.T) {
	db := demoDBFuerSaldoVergleich(t)
	ohne := dashboardSaldo(t, db, 2)
	einmalzahlungIn(t, db, "2024-03-01", 120.37)
	einmalzahlungIn(t, db, "2025-01-01", -45.01)
	if got, want := dashboardSaldo(t, db, 2), calc.Round2(ohne+75.36); got != want {
		t.Fatalf("Dashboard-Saldo = %.2f, want %.2f: the Einmalzahlung does not count", got, want)
	}
	if diffs := jahressaldoGegenDashboard(t, db); len(diffs) > 0 {
		t.Errorf("Jahressaldo differs from the Dashboard change:\n%s", strings.Join(diffs, "\n"))
	}
}

func TestDashboardSaldo_EinmalzahlungEigennutzungZaehltNicht(t *testing.T) {
	db := teiljahrDB(t, true)
	setStatus(t, db, 2, store.StatusEigennutzung)
	// Its Mietverhältnis goes too: its months would not be Eigennutzung.
	if _, err := db.Exec(`DELETE FROM mietverhaeltnisse WHERE apartment_id = 2`); err != nil {
		t.Fatal(err)
	}
	ohne := dashboardSaldo(t, db, 2)
	einmalzahlungIn(t, db, "2026-11-01", 700)
	einmalzahlungIn(t, db, "2026-12-01", 500)
	if got := dashboardSaldo(t, db, 2); got != ohne {
		t.Errorf("Dashboard-Saldo = %.2f, want %.2f: a stored value counts for Eigennutzung", got, ohne)
	}
}

// The bar of the Einmalzahlung and its amount need the right Einmalzahlung,
// the Vermieter sees them always.
func TestDashboard_EinmalzahlungBalkenNurMitRecht(t *testing.T) {
	db := teiljahrDB(t, true)
	einmalzahlungIn(t, db, "2026-11-01", 333.21)
	einmalzahlungIn(t, db, "2026-12-01", -44.56)
	for _, tt := range []struct {
		name  string
		a     *Zugang
		sicht bool
	}{
		{"Vermieter", zugangMit(RolleVermieter), true},
		{"eigene Wohnung ohne Recht", mieterVon(2, store.RechtWohnung2), false},
		{"eigene Wohnung mit Recht", mieterVon(2, store.RechtWohnung2, store.RechtEinmalzahlung), true},
		{"fremde Wohnung mit Recht", mieterVon(1, store.RechtWohnung2, store.RechtEinmalzahlung), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := dashboardHTMLMitAuth(t, db, tt.a)
			for _, teil := range []string{"+333,21", "-44,56", "fill einmal plus", "fill einmal minus", "</i>Einmalzahlung"} {
				if got := strings.Contains(body, teil); got != tt.sicht {
					t.Errorf("%q sichtbar = %v, want %v", teil, got, tt.sicht)
				}
			}
		})
	}
}

// mieterVon is the Zugang of the Mieter of the given apartment.
func mieterVon(wohnung int64, rechte ...store.Recht) *Zugang {
	return NewZugang(festeRolle{rolle: store.RolleMieter, sitz: true, wohnung: wohnung}, matrixAus{b: berechtigtMit(store.RolleMieter, rechte...)})
}
