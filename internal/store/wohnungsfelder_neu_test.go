package store

import (
	"database/sql"
	"errors"
	"maps"
	"slices"
	"testing"
)

// BeispielWohnungsfeld is a fifth per-Wohnung field that exists only in tests:
// a description entry and a table, nothing else in the production code.
func beispielWohnungsfeld() Wohnungsfeld {
	return Wohnungsfeld{
		Spalte: "beispiel", Ungueltig: "ungültiges Beispiel", Feld: Feldart(1000), Leer: LeerNichtErfasst,
		Tabelle: "beispielwerte", WertSpalte: "wert",
	}
}

func registriereBeispielWohnungsfeld(t *testing.T, db *sql.DB) Wohnungsfeld {
	t.Helper()
	if _, err := db.Exec(`CREATE TABLE beispielwerte (
		fixkosten_eingabe_id INTEGER NOT NULL REFERENCES fixkosten_eingaben(id),
		apartment_id INTEGER NOT NULL REFERENCES apartments(id),
		wert REAL NOT NULL,
		UNIQUE(fixkosten_eingabe_id, apartment_id))`); err != nil {
		t.Fatal(err)
	}
	orig := Wohnungsfelder
	t.Cleanup(func() { Wohnungsfelder = orig })
	w := beispielWohnungsfeld()
	Wohnungsfelder = append(slices.Clone(orig), w)
	return w
}

// A new per-Wohnung field needs a description entry and the database column:
// create, correct, read, validate and delete reach it without further code.
func TestNeuesWohnungsfeldNurPerBeschreibung(t *testing.T) {
	db := openTestDB(t)
	w := registriereBeispielWohnungsfeld(t, db)

	in := FixkostenInput{Monat: "2026-03-01", Personen: map[int64]float64{1: 2, 2: 1}}
	w.FixkostenInput(&in)[1] = 12.5
	id, err := CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatal(err)
	}
	d, err := GetFixkostenEingabeDetails(db, id)
	if err != nil {
		t.Fatal(err)
	}
	if got := w.FixkostenDetail(d); !maps.Equal(got, map[int64]float64{1: 12.5}) {
		t.Fatalf("nach Anlegen: %v", got)
	}

	// Correct: a second apartment is added, a missing entry keeps its value.
	upd := FixkostenInput{Monat: "2026-03-01", Personen: map[int64]float64{1: 2, 2: 1}}
	w.FixkostenInput(&upd)[2] = 7
	if err := UpdateFixkostenEingabe(db, id, upd); err != nil {
		t.Fatal(err)
	}
	d, _ = GetFixkostenEingabeDetails(db, id)
	if got := w.FixkostenDetail(d); !maps.Equal(got, map[int64]float64{1: 12.5, 2: 7}) {
		t.Fatalf("nach Korrigieren: %v", got)
	}

	// The field rule applies: a value over MaxBetrag is refused.
	bad := FixkostenInput{Monat: "2026-04-01", Personen: map[int64]float64{1: 1, 2: 1}}
	w.FixkostenInput(&bad)[1] = MaxBetrag + 1
	var ef *EingabeFehler
	if _, err := CreateFixkostenEingabe(db, bad); !errors.As(err, &ef) || ef.Feld != w.Feld || ef.ID != 1 {
		t.Fatalf("Create = %v, want EingabeFehler for %v", err, w.Feld)
	}

	if err := DeleteFixkostenEingabe(db, id); err != nil {
		t.Fatalf("Löschen mit Beispielwerten: %v", err)
	}
}
