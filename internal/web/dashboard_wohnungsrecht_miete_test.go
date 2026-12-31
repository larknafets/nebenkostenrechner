package web

import (
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Audit of #543: the Dashboard shows the card, the Verlauf and the Miete of the
// own apartment only with its Wohnungsrecht, the Miete only with the right
// Miete. Nothing of the other apartment (#673).
func TestDashboard_WohnungUndMieteJeRolle(t *testing.T) {
	for _, tt := range []struct {
		name    string
		wohnung int64
		rechte  []store.Recht
		w1, w2  bool
		miete   bool
	}{
		{"ohne Rechte", 2, nil, false, false, false},
		{"Wohnung 2 ohne Miete", 2, []store.Recht{store.RechtWohnung2}, false, true, false},
		{"Miete ohne Wohnungsrecht", 2, []store.Recht{store.RechtMiete}, false, false, false},
		{"Wohnung 2 mit Miete", 2, []store.Recht{store.RechtWohnung2, store.RechtMiete}, false, true, true},
		{"Häkchen nur für die andere Wohnung 1", 2, []store.Recht{store.RechtWohnung1}, false, false, false},
		{"Wohnung 1", 1, []store.Recht{store.RechtWohnung1, store.RechtWohnung2, store.RechtMiete}, true, false, false},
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
