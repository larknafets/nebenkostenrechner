package web

import (
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Audit of #543: the Dashboard shows the card and the Verlauf of the own
// apartment without a right (#680), the Miete only with the right Miete.
// Nothing of the other apartment (#673).
func TestDashboard_WohnungUndMieteJeRolle(t *testing.T) {
	for _, tt := range []struct {
		name    string
		wohnung int64
		rechte  []store.Recht
		w1, w2  bool
		miete   bool
	}{
		{"Wohnung 2 ohne Miete", 2, nil, false, true, false},
		{"Wohnung 2 mit Miete", 2, []store.Recht{store.RechtMiete}, false, true, true},
		{"Wohnung 1", 1, []store.Recht{store.RechtMiete}, true, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := openTestDB(t)
			mietet(t, db, tt.wohnung)
			mieteEingabe(t, db, "2026-11-01", map[int64]float64{2: 712.34})
			body := dashboardHTMLMitAuth(t, db, zugangBeziehung(tt.wohnung, tt.rechte))
			if got := strings.Contains(body, `data-wohnung="2"`); got != tt.w2 {
				t.Errorf("Wohnung 2 = %v, want %v", got, tt.w2)
			}
			if got := strings.Contains(body, `data-wohnung="1"`); got != tt.w1 {
				t.Errorf("Wohnung 1 = %v, want %v", got, tt.w1)
			}
			if got := strings.Contains(body, "712,34"); got != tt.miete {
				t.Errorf("Miete 712,34 = %v, want %v", got, tt.miete)
			}
		})
	}
}
