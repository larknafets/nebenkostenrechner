package web

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #561: the Fixkosten detail page shows the Einmalzahlung of a
// rented apartment only with the right Einmalzahlung and the Wohnungsrecht of
// that apartment. The Vermieter always sees it.

const einmalzahlungKopf = "<th>Einmalzahlung</th>"

func einmalzahlungDetailEingabe(t *testing.T, db *sql.DB, ez map[int64]float64) int64 {
	t.Helper()
	in := seedFixkostenInput("2026-01-01")
	in.Einmalzahlung = ez
	id, err := store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatalf("CreateFixkostenEingabe: %v", err)
	}
	return id
}

func TestFixkostenDetail_EinmalzahlungJeRolle(t *testing.T) {
	for _, rolle := range []store.Rolle{store.RolleNichtAngemeldet, store.RolleMieter} {
		for _, tt := range []struct {
			name   string
			rechte []store.Recht
			sicht  bool
		}{
			{"ohne Rechte", nil, false},
			{"nur Wohnungsrecht 2", []store.Recht{store.RechtWohnung2}, false},
			{"nur Recht Einmalzahlung, Wohnungsrecht aus", []store.Recht{store.RechtEinmalzahlung}, false},
			{"Wohnungsrecht 2 und Einmalzahlung", []store.Recht{store.RechtWohnung2, store.RechtEinmalzahlung}, true},
		} {
			t.Run(string(rolle)+" "+tt.name, func(t *testing.T) {
				db := openTestDB(t)
				id := einmalzahlungDetailEingabe(t, db, map[int64]float64{2: 333.21})
				body := fixkostenDetailHTML(t, db, zugangMit(rolle, tt.rechte...), id)
				if got := strings.Contains(body, "333,21"); got != tt.sicht {
					t.Errorf("Einmalzahlung sichtbar = %v, want %v", got, tt.sicht)
				}
				if got := strings.Contains(body, einmalzahlungKopf); got != tt.sicht {
					t.Errorf("Spalte sichtbar = %v, want %v", got, tt.sicht)
				}
			})
		}
	}
}

// The Vermieter sees it without any stored right, a negative amount as such.
func TestFixkostenDetail_EinmalzahlungVermieterImmer(t *testing.T) {
	db := openTestDB(t)
	id := einmalzahlungDetailEingabe(t, db, map[int64]float64{2: -333.21})
	body := fixkostenDetailHTML(t, db, zugangMit(RolleVermieter), id)
	if row := apartmentRow(t, body, "Wohnung 2"); !strings.Contains(row, "-333,21") {
		t.Errorf("Vermieter ohne Einmalzahlung: %s", row)
	}
}

// An owner-occupied apartment shows none, also for the Vermieter.
func TestFixkostenDetail_EinmalzahlungNichtBeiEigennutzung(t *testing.T) {
	db := openTestDB(t)
	id := einmalzahlungDetailEingabe(t, db, map[int64]float64{1: 444.44})
	body := fixkostenDetailHTML(t, db, zugangMit(RolleVermieter), id)
	if strings.Contains(body, "444,44") {
		t.Error("Einmalzahlung der Eigennutzung sichtbar")
	}
}

// Without any Einmalzahlung the table stays as it was.
func TestFixkostenDetail_OhneEinmalzahlungKeineSpalte(t *testing.T) {
	db := openTestDB(t)
	id := einmalzahlungDetailEingabe(t, db, nil)
	if body := fixkostenDetailHTML(t, db, zugangMit(RolleVermieter), id); strings.Contains(body, einmalzahlungKopf) {
		t.Error("Spalte ohne Einmalzahlung")
	}
}

// The cell follows the relation to the apartment: for Wohnung 2 the Mieter of
// Wohnung 2 needs "eigene", the Mieter of Wohnung 1 "fremde", the Gast the
// column Nicht angemeldet.
func TestFixkostenDetail_EinmalzahlungJeBeziehung(t *testing.T) {
	wohnungsrechte := []store.Recht{store.RechtWohnung2, store.RechtEinmalzahlung}
	for _, tt := range []struct {
		name  string
		rolle store.Rolle
		own   int64
		zelle store.Zelle
		sicht bool
	}{
		{"Gast mit Zelle Nicht angemeldet", store.RolleNichtAngemeldet, 0, store.ZelleNichtAngemeldet, true},
		{"Gast mit Zelle eigene", store.RolleNichtAngemeldet, 0, store.ZelleEigene, false},
		{"eigene Wohnung mit Zelle eigene", store.RolleMieter, 2, store.ZelleEigene, true},
		{"eigene Wohnung mit Zelle fremde", store.RolleMieter, 2, store.ZelleFremde, false},
		{"fremde Wohnung mit Zelle fremde", store.RolleMieter, 1, store.ZelleFremde, true},
		{"fremde Wohnung mit Zelle eigene", store.RolleMieter, 1, store.ZelleEigene, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := openTestDB(t)
			id := einmalzahlungDetailEingabe(t, db, map[int64]float64{2: 333.21})
			zellen := map[store.Zelle][]store.Recht{}
			for _, z := range store.Zellen {
				zellen[z] = []store.Recht{store.RechtWohnung2}
			}
			zellen[tt.zelle] = wohnungsrechte
			body := fixkostenDetailHTML(t, db, beziehungsZugang(tt.rolle, tt.own, zellen), id)
			if got := strings.Contains(body, "333,21"); got != tt.sicht {
				t.Errorf("Einmalzahlung sichtbar = %v, want %v", got, tt.sicht)
			}
		})
	}
}
