package web

import (
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #550: the Fixkosten list and detail page decide per relation to
// the apartment (Gast, eigene Wohnung, fremde Wohnung, Vermieter:in), not per
// role. An apartment the relation may not see shows nothing: no row, no
// column, no Summe, no Miete.

func TestFixkosten_UnsichtbareWohnungJeBeziehung(t *testing.T) {
	alle := []store.Recht{store.RechtWohnung1, store.RechtWohnung2, store.RechtMiete}
	// Markers that appear in the detail HTML only through one apartment.
	w1 := []string{"397,25", "5,56", "<th>Wohnung 1</th>", "<tr><td>Wohnung 1</td>"}
	w2 := []string{"386,14", "2,78", "<th>Wohnung 2</th>", "<tr><td>Wohnung 2</td>"}

	cases := []struct {
		name           string
		zugang         *Zugang
		sieht1, sieht2 bool
		miete2         bool
		// wohnt is the apartment the Mieter rents, 0 for none.
		wohnt int64
	}{
		{"Mieter Wohnung 1 sieht nur Wohnung 1", zugangBeziehung(1, alle), true, false, false, 1},
		{"Mieter Wohnung 2 sieht nur Wohnung 2", zugangBeziehung(2, alle), false, true, true, 2},
		{"Vermieter:in sieht alles",
			zugangMit(RolleVermieter),
			true, true, true, 0},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			db := openTestDB(t)
			if tt.wohnt != 0 {
				mietet(t, db, tt.wohnt)
			}
			id := mieteDetailEingabe(t, db, "2026-01-01", map[int64]float64{1: 555.55, 2: 712.34})
			body := fixkostenDetailHTML(t, db, tt.zugang, id)
			for _, m := range w1 {
				if got := strings.Contains(body, m); got != tt.sieht1 {
					t.Errorf("Detail Wohnung 1: %q = %v, want %v", m, got, tt.sieht1)
				}
			}
			for _, m := range w2 {
				if got := strings.Contains(body, m); got != tt.sieht2 {
					t.Errorf("Detail Wohnung 2: %q = %v, want %v", m, got, tt.sieht2)
				}
			}
			// Without a Mietverhaeltnis Wohnung 1 is Eigennutzung, its stored
			// Miete never shows.
			if got := strings.Contains(body, "555,55"); got != (tt.wohnt == 1) {
				t.Errorf("Miete Wohnung 1 = %v, want %v", got, tt.wohnt == 1)
			}
			if got := strings.Contains(body, "712,34"); got != (tt.sieht2 && tt.miete2) {
				t.Errorf("Miete Wohnung 2 = %v, want %v", got, tt.sieht2 && tt.miete2)
			}

			liste := fixkostenListeHTML(t, db, tt.zugang, "")
			if got := strings.Contains(liste, listeSummeW1); got != tt.sieht1 {
				t.Errorf("Liste Summe Wohnung 1 = %v, want %v", got, tt.sieht1)
			}
			if got := strings.Contains(liste, listeSummeW2); got != tt.sieht2 {
				t.Errorf("Liste Summe Wohnung 2 = %v, want %v", got, tt.sieht2)
			}
		})
	}
}
