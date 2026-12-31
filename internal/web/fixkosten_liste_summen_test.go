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
	// A Mieter gets the sum of the own apartment only (#673).
	cases := []struct {
		name    string
		wohnung int64
		w1, w2  bool
	}{
		{"Wohnung 1", 1, true, false},
		{"Wohnung 2", 2, false, true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			db := openTestDB(t)
			mietet(t, db, tt.wohnung)
			if _, err := store.CreateFixkostenEingabe(db, seedFixkostenInput("2026-01-01")); err != nil {
				t.Fatal(err)
			}
			body := fixkostenListeHTML(t, db, zugangBeziehung(tt.wohnung, nil), "")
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
