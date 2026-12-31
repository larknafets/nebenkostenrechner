package web

import (
	"database/sql"
	"strconv"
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
	for _, rolle := range []store.Rolle{store.RolleMieter} {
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
				mietet(t, db, 2)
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

// The Einmalzahlung of Wohnung 2 is for the Mieter of Wohnung 2 alone, also
// with every box set.
func TestFixkostenDetail_EinmalzahlungJeBeziehung(t *testing.T) {
	rechte := []store.Recht{store.RechtWohnung1, store.RechtWohnung2, store.RechtEinmalzahlung}
	for _, tt := range []struct {
		name  string
		own   int64
		sicht bool
	}{
		{"eigene Wohnung", 2, true},
		{"andere Wohnung", 1, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := openTestDB(t)
			mietet(t, db, 1, 2)
			id := einmalzahlungDetailEingabe(t, db, map[int64]float64{2: 333.21})
			body := fixkostenDetailHTML(t, db, zugangBeziehung(tt.own, rechte), id)
			mustContain(t, body, "<tr><td>Wohnung "+strconv.FormatInt(tt.own, 10)+"</td>")
			if got := strings.Contains(body, "333,21"); got != tt.sicht {
				t.Errorf("Einmalzahlung sichtbar = %v, want %v", got, tt.sicht)
			}
		})
	}
}
