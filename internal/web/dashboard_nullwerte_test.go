package web

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// dashboard_nullwerte_test.go covers the display rules of the Jahreskarten
// (#276, #304): zero values of PV-Gutschrift and PV-Anteil stay visible, the
// Wallbox block of an apartment shows only what it pays. Everything goes through
// the HTTP seam (Dashboard).

const (
	titelWallbox      = `title="Wallbox"`
	blockWallbox      = `class="stat-wallbox"`
	titelPVGutschrift = `title="PV-Gutschrift"`
	titelPVAnteil     = `title="Nicht dem Netzbezug zugeordnet (PV)"`
)

func TestJahreskarte_PVZeilenAuchMitNull(t *testing.T) {
	db := openTestDB(t)
	// No PV switch, no feed-in: both PV values are 0.
	wallboxAblesungen(t, db, nil, nil, false)

	body := dashboardHTML(t, db)
	if !strings.Contains(body, titelPVGutschrift) || !strings.Contains(body, titelPVAnteil) {
		t.Error("Dashboard: PV-Gutschrift oder PV-Anteil mit 0 fehlt")
	}
	// A zero credit is no deduction: no minus sign in front of it.
	if strings.Contains(body, "&minus;0,00") || strings.Contains(body, "−0,00") {
		t.Error("PV-Gutschrift 0 steht mit Minuszeichen")
	}
}

// The Wallbox blocks of a Jahreskarte (#304) show what the Wohnung pays,
// rented or not (#567). Costs assigned to nobody are on the card "Wallboxen"
// only, which does not exist without them (#613).
func TestJahreskarte_WallboxBlockJeStatusUndZuordnung(t *testing.T) {
	einzelW2 := 15.0
	for _, c := range []struct {
		name       string
		einzelW2   *float64
		w2Status   string
		wantBloeke int
	}{
		{"nicht zugeordnet: auf keiner Wohnungskarte", nil, store.StatusEigennutzung, 0},
		{"vermietet: beide", &einzelW2, store.StatusVermietet, 2},
		{"Eigennutzung: beide", &einzelW2, store.StatusEigennutzung, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := openTestDB(t)
			wallboxAblesungen(t, db, nil, c.einzelW2, false)
			saveStammdaten(t, db, func(s *store.StammdatenSave) {
				s.Wohnungen = map[int64]store.WohnungDetails{2: {Status: c.w2Status, MieterSeit: "2000-01-01"}}
			})

			body := dashboardHTML(t, db)
			if n := strings.Count(body, blockWallbox); n != c.wantBloeke {
				t.Errorf("Dashboard: %d Wallbox-Blöcke, want %d", n, c.wantBloeke)
			}
			// Wallbox is no chip and no segment of the main bar any more.
			if strings.Contains(body, titelWallbox) || strings.Contains(body, "stat-bar-seg cat-wallbox") {
				t.Error("Wallbox steht noch im Hauptbalken oder bei den Chips der Jahreskarte")
			}
			if got, want := strings.Contains(body, "<strong>Wallboxen</strong>"), c.einzelW2 == nil; got != want {
				t.Errorf("Karte Wallboxen vorhanden = %v, want %v", got, want)
			}
		})
	}
}

func mustLoadDashboard(t *testing.T, db *sql.DB) dashboardData {
	t.Helper()
	dd, _, _, err := loadDashboardData(db, wunsch{}, 2026)
	if err != nil {
		t.Fatalf("loadDashboardData: %v", err)
	}
	return dd
}
