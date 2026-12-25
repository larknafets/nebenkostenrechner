package web

import (
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #543: the Fixkosten list shows the Summe of an apartment only
// for a role that may see that apartment (by apartment id, not position).
// Sums of seedFixkostenInput: Wohnung 1 (2 Personen) and Wohnung 2 (1 Person).
const (
	listeSummeW1 = "397,25"
	listeSummeW2 = "386,14"
)

func TestFixkostenListe_SummenJeRolle(t *testing.T) {
	cases := []struct {
		name   string
		rechte []store.Recht
		w1, w2 bool
	}{
		{"ohne Wohnungsrecht", nil, false, false},
		{"nur Wohnung 1", []store.Recht{store.RechtWohnung1}, true, false},
		{"nur Wohnung 2", []store.Recht{store.RechtWohnung2}, false, true},
		{"beide Wohnungen", []store.Recht{store.RechtWohnung1, store.RechtWohnung2}, true, true},
	}
	for _, rolle := range []store.Rolle{store.RolleNichtAngemeldet, store.RolleMieter} {
		for _, tt := range cases {
			t.Run(string(rolle)+" "+tt.name, func(t *testing.T) {
				db := openTestDB(t)
				if _, err := store.CreateFixkostenEingabe(db, seedFixkostenInput("2026-01-01")); err != nil {
					t.Fatal(err)
				}
				body := fixkostenListeHTML(t, db, zugangMit(rolle, tt.rechte...), "")
				if !strings.Contains(body, "<td>Januar 2026</td>") {
					t.Fatal("Zeile des Monats fehlt")
				}
				if got := strings.Contains(body, listeSummeW1); got != tt.w1 {
					t.Errorf("Summe Wohnung 1 sichtbar = %v, want %v", got, tt.w1)
				}
				if got := strings.Contains(body, listeSummeW2); got != tt.w2 {
					t.Errorf("Summe Wohnung 2 sichtbar = %v, want %v", got, tt.w2)
				}
				if got := strings.Contains(body, "<th>Summe Wohnung 1</th>"); got != tt.w1 {
					t.Errorf("Spaltenkopf Wohnung 1 = %v, want %v", got, tt.w1)
				}
				if got := strings.Contains(body, "<th>Summe Wohnung 2</th>"); got != tt.w2 {
					t.Errorf("Spaltenkopf Wohnung 2 = %v, want %v", got, tt.w2)
				}
				if !strings.Contains(body, `href="/fixkosten/1"`) {
					t.Error("Link zu den Details fehlt")
				}
			})
		}
	}
}

func TestFixkostenListe_VermieterSiehtBeideSummen(t *testing.T) {
	db := openTestDB(t)
	if _, err := store.CreateFixkostenEingabe(db, seedFixkostenInput("2026-01-01")); err != nil {
		t.Fatal(err)
	}
	body := fixkostenListeHTML(t, db, zugangMit(RolleVermieter), "")
	if !strings.Contains(body, listeSummeW1) || !strings.Contains(body, listeSummeW2) {
		t.Error("Vermieter sieht nicht beide Summen")
	}
}
