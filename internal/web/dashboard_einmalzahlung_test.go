package web

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strconv"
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

// The Einmalzahlung needs no right of its own (#679): the Vermieter sees its
// bar and amount always, a Mieter:in with the own apartment.
func TestDashboard_EinmalzahlungBalkenMitDerEigenenWohnung(t *testing.T) {
	db := teiljahrDB(t, true)
	einmalzahlungIn(t, db, "2026-11-01", 333.21)
	einmalzahlungIn(t, db, "2026-12-01", -44.56)
	for _, tt := range []struct {
		name  string
		a     *Zugang
		sicht bool
		// kontrolle is on the page in any case, so a refused one cannot pass.
		kontrolle string
	}{
		{"Vermieter", zugangMit(RolleVermieter), true, "Wohnung 2"},
		{"eigene Wohnung", mieterVon(2, store.RechtWohnung2), true, "Wohnung 2"},
		{"eigene Wohnung nicht freigegeben", mieterVon(2, store.RechtWaermepumpe), false, "Wärmepumpe"},
		{"andere Wohnung", mieterVon(1, store.RechtWohnung1, store.RechtWohnung2), false, "Wohnung 1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := dashboardHTMLMitAuth(t, db, tt.a)
			mustContain(t, body, tt.kontrolle)
			for _, teil := range []string{"+333,21", "-44,56", "fill einmal plus", "fill einmal minus", "</i>Einmalzahlung"} {
				if got := strings.Contains(body, teil); got != tt.sicht {
					t.Errorf("%q sichtbar = %v, want %v", teil, got, tt.sicht)
				}
			}
		})
	}
}

// A box unticked before the right was gone hides nothing any more, on the
// Dashboard and in the Fixkosten detail (#679).
func TestEinmalzahlung_MieterSiehtSieTrotzAbgewaehltemHaekchen(t *testing.T) {
	db := teiljahrDB(t, true)
	einmalzahlungIn(t, db, "2026-11-01", 333.21)
	if _, err := db.Exec(`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES ('einmalzahlung', 'angemeldet_eigene', 0)`); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := db.QueryRow(`SELECT id FROM fixkosten_eingaben WHERE monat = '2026-11-01'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	mieter := NewZugang(festeRolle{rolle: store.RolleMieter, sitz: true, wohnung: 2}, storeMatrix{})
	mustContain(t, dashboardHTMLMitAuth(t, db, mieter), "+333,21", "fill einmal plus", "</i>Einmalzahlung")
	mustContain(t, fixkostenDetailHTML(t, db, mieter, id), einmalzahlungKopf, "333,21")
}

// Without a right of its own the Einmalzahlung still stops at the running
// Mietverhältnis: the one of the Mieter:in before stays hidden (#679).
func TestEinmalzahlung_NichtAusDemVorigenMietverhaeltnis(t *testing.T) {
	db := teiljahrDB(t, true)
	einmalzahlungIn(t, db, "2026-10-01", 777.11)
	einmalzahlungIn(t, db, "2026-11-01", 333.21)
	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET einzug = '2026-11-01' WHERE apartment_id = 2`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SaveMietverhaeltnis(db, store.Mietverhaeltnis{ApartmentID: 2, Einzug: "2000-01-01", Auszug: "2026-10-01"}); err != nil {
		t.Fatalf("SaveMietverhaeltnis: %v", err)
	}
	var id int64
	if err := db.QueryRow(`SELECT id FROM fixkosten_eingaben WHERE monat = '2026-10-01'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	mieter, vermieter := mieterVon(2, store.RechtWohnung2, store.RechtFixkostenAnsehen), zugangMit(RolleVermieter)
	body := dashboardHTMLMitAuth(t, db, mieter)
	mustContain(t, body, "+333,21")
	mustNotContain(t, body, "777,11")
	mustContain(t, dashboardHTMLMitAuth(t, db, vermieter), "+777,11")
	mustContain(t, fixkostenDetailHTML(t, db, vermieter, id), "777,11")
	// The month before the Einzug is not there at all for the Mieter:in.
	req := httptest.NewRequest(http.MethodGet, "/fixkosten/"+strconv.FormatInt(id, 10), nil)
	req.SetPathValue("id", strconv.FormatInt(id, 10))
	w := httptest.NewRecorder()
	handleFixkostenDetail(mieter)(w, requestWithDB(req, db))
	if w.Code != http.StatusNotFound || strings.Contains(w.Body.String(), "777,11") {
		t.Errorf("Mieter: status %d, want 404 ohne den Betrag", w.Code)
	}
}

// mieterVon is the Zugang of the Mieter of the given apartment.
func mieterVon(wohnung int64, rechte ...store.Recht) *Zugang {
	return NewZugang(festeRolle{rolle: store.RolleMieter, sitz: true, wohnung: wohnung}, matrixAus{b: berechtigtMit(store.RolleMieter, rechte...)})
}
