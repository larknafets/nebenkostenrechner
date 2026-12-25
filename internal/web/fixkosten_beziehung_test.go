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

// beziehungsZugang is a Zugang whose cells of the matrix hold exactly the
// given rights, so "eigene" and "fremde Wohnung" can differ. wohnung is the
// apartment of the Mieter login.
func beziehungsZugang(rolle store.Rolle, wohnung int64, zellen map[store.Zelle][]store.Recht) *Zugang {
	b := store.Berechtigungen{}
	for z, rechte := range zellen {
		b[z] = map[store.Recht]bool{}
		for _, r := range rechte {
			b[z][r] = true
		}
	}
	return NewZugang(festeRolle{rolle: rolle, sitz: rolle != store.RolleNichtAngemeldet, wohnung: wohnung}, matrixAus{b: b})
}

func TestFixkosten_UnsichtbareWohnungJeBeziehung(t *testing.T) {
	// Markers that appear in the detail HTML only through one apartment.
	w1 := []string{"397,25", "5,56", "<th>Wohnung 1</th>", "<tr><td>Wohnung 1</td>"}
	w2 := []string{"386,14", "2,78", "<th>Wohnung 2</th>", "<tr><td>Wohnung 2</td>"}

	cases := []struct {
		name           string
		zugang         *Zugang
		sieht1, sieht2 bool
		miete2         bool
	}{
		{"Gast sieht nur Wohnung 2",
			beziehungsZugang(store.RolleNichtAngemeldet, 0, map[store.Zelle][]store.Recht{
				store.ZelleNichtAngemeldet: {store.RechtWohnung2},
			}),
			false, true, false},
		{"eigene Wohnung sichtbar, fremde nicht",
			beziehungsZugang(store.RolleMieter, 1, map[store.Zelle][]store.Recht{
				store.ZelleEigene: {store.RechtWohnung1, store.RechtWohnung2, store.RechtMiete},
			}),
			true, false, false},
		{"fremde Wohnung sichtbar, eigene nicht",
			beziehungsZugang(store.RolleMieter, 1, map[store.Zelle][]store.Recht{
				store.ZelleFremde: {store.RechtWohnung1, store.RechtWohnung2, store.RechtMiete},
			}),
			false, true, true},
		{"fremde Wohnung ohne Miete in der Zelle fremde",
			beziehungsZugang(store.RolleMieter, 1, map[store.Zelle][]store.Recht{
				store.ZelleEigene: {store.RechtWohnung1, store.RechtWohnung2, store.RechtMiete},
				store.ZelleFremde: {store.RechtWohnung2},
			}),
			true, true, false},
		{"Vermieter:in sieht alles",
			zugangMit(RolleVermieter),
			true, true, true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			db := openTestDB(t)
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
			// Wohnung 1 is Eigennutzung, its stored Miete never shows.
			if strings.Contains(body, "555,55") {
				t.Error("Miete der Eigennutzung sichtbar")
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
