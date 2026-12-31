package web

import (
	"database/sql"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #542: on the Fixkosten detail page the Wohnung columns of the
// Positionstabelle, the Summenzeile and the Wohnung-1 switches of "Preise und
// Einstellungen" appear only for an apartment the role may see. The match
// runs through the apartment id, not through the column position.

// spaltenEingabe stores an Eingabe whose values tell the apartments apart:
// Summe W1 397,25, Summe W2 386,14, Personen row 5,56 (W1) / 2,78 (W2),
// Wartungskosten PV-Anlage 8,33 (only W1), both switches on.
func spaltenEingabe(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	in := seedFixkostenInput("2026-01-01")
	in.WallboxZuordnung = store.WallboxWohnung1
	in.PVGutschriftW1 = true
	id, err := store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatalf("CreateFixkostenEingabe: %v", err)
	}
	return id
}

func TestFixkostenDetail_SpaltenSummenEinstellungenJeRolle(t *testing.T) {
	// Markers that appear in the HTML only through one apartment.
	w1 := []string{"<th>Wohnung 1</th>", "397,25", "5,56", "8,33", "Einspeisevergütung an Wohnung 1 gutschreiben"}
	w2 := []string{"<th>Wohnung 2</th>", "386,14", "2,78"}

	for _, rolle := range []store.Rolle{store.RolleMieter, RolleVermieter} {
		for _, tt := range []struct {
			name   string
			rechte []store.Recht
			sieht1 bool
			sieht2 bool
		}{
			{"ohne Wohnungsrechte", nil, false, false},
			{"nur Wohnung 1", []store.Recht{store.RechtWohnung1}, true, false},
			{"nur Wohnung 2", []store.Recht{store.RechtWohnung2}, false, true},
			{"beide Wohnungen", []store.Recht{store.RechtWohnung1, store.RechtWohnung2}, true, true},
		} {
			// The Vermieter sees every apartment without a stored right, a Mieter
			// the own one only (#673): each of the two in turn.
			for _, wohnung := range []int64{1, 2} {
				sieht1, sieht2 := tt.sieht1 && wohnung == 1, tt.sieht2 && wohnung == 2
				z := zugangBeziehung(wohnung, tt.rechte)
				if rolle == RolleVermieter {
					sieht1, sieht2 = true, true
					z = zugangMit(rolle, tt.rechte...)
				}
				t.Run(string(rolle)+" Wohnung "+strconv.FormatInt(wohnung, 10)+" "+tt.name, func(t *testing.T) {
					db := openTestDB(t)
					mietet(t, db, wohnung)
					id := spaltenEingabe(t, db)
					body := fixkostenDetailHTML(t, db, z, id)

					for _, m := range w1 {
						if got := strings.Contains(body, m); got != sieht1 {
							t.Errorf("Wohnung 1: %q im HTML = %v, want %v", m, got, sieht1)
						}
					}
					for _, m := range w2 {
						if got := strings.Contains(body, m); got != sieht2 {
							t.Errorf("Wohnung 2: %q im HTML = %v, want %v", m, got, sieht2)
						}
					}
					// The prices are no apartment settings and stay.
					if !strings.Contains(body, "Strompreis") {
						t.Error("Strompreis fehlt")
					}
				})
			}
		}
	}
}
