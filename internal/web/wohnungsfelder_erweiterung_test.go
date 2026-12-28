package web

import (
	"database/sql"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

func neuesBeispielFeld(t *testing.T, dbs ...*sql.DB) store.Wohnungsfeld {
	t.Helper()
	for _, db := range dbs {
		if _, err := db.Exec(`CREATE TABLE beispielwerte (
			fixkosten_eingabe_id INTEGER NOT NULL REFERENCES fixkosten_eingaben(id),
			apartment_id INTEGER NOT NULL REFERENCES apartments(id),
			wert REAL NOT NULL,
			UNIQUE(fixkosten_eingabe_id, apartment_id))`); err != nil {
			t.Fatal(err)
		}
	}
	orig := store.Wohnungsfelder
	t.Cleanup(func() { store.Wohnungsfelder = orig })
	w := store.Wohnungsfeld{
		Spalte: "beispiel", Label: "Beispiel", Ungueltig: "ungültiges Beispiel", Feld: store.Feldart(1000), Leer: store.LeerNichtErfasst,
		Tabelle: "beispielwerte", WertSpalte: "wert",
	}
	store.Wohnungsfelder = append(slices.Clone(orig), w)
	return w
}

// A field that exists only as a description entry and a table reaches the
// form, the store and the CSV (export and import) without further change.
func TestNeuesWohnungsfeld_ErreichtFormularSpeicherUndCSV(t *testing.T) {
	db, db2 := openTestDB(t), openTestDB(t)
	w := neuesBeispielFeld(t, db, db2)
	setStatus(t, db, 1, store.StatusVermietet)
	setStatus(t, db2, 1, store.StatusVermietet)

	// The form has an input per Vermietet apartment for the new field.
	if body := getFixkostenForm(t, db, ""); !strings.Contains(body, `name="beispiel_1"`) || !strings.Contains(body, `<label for="f-beispiel_1">Beispiel</label>`) {
		t.Fatalf("Formular ohne Beispielfeld:\n%s", body)
	}

	form := fixkostenForm("2026-06")
	form.Set("abschlag_1", "0")
	form.Set("miete_1", "700")
	form.Set("beispiel_1", "12.5")
	form.Set("beispiel_2", "7")
	if r := postFixkostenForm(t, db, "/fixkosten", form, ""); r.Code != http.StatusFound {
		t.Fatalf("Formular: status %d (%s)", r.Code, r.Body.String())
	}
	d, err := store.GetLatestFixkostenEingabe(db)
	if err != nil || d == nil {
		t.Fatalf("Eingabe: %v %v", d, err)
	}
	if got := w.FixkostenDetail(d); got[1] != 12.5 || got[2] != 7 {
		t.Fatalf("gespeichert: %v", got)
	}

	// A wrong value is refused with the field's own error text.
	form.Set("monat", "2026-07")
	form.Set("beispiel_2", "abc")
	if r := postFixkostenForm(t, db, "/fixkosten", form, ""); r.Code != http.StatusBadRequest || !strings.Contains(r.Body.String(), "ungültiges Beispiel für") {
		t.Fatalf("falscher Wert: status %d (%s)", r.Code, r.Body.String())
	}

	csvText := exportFixkostenCSV(db)
	if !strings.Contains(csvText, "beispiel_1;beispiel_2") || !strings.Contains(csvText, ";12,5;7") {
		t.Fatalf("Export ohne Beispielfeld:\n%s", csvText)
	}
	if r := importFixkostenCSV(t, db2, csvText); r.Code != http.StatusFound {
		t.Fatalf("Import: status %d (%s)", r.Code, r.Body.String())
	}
	d2, err := store.GetLatestFixkostenEingabe(db2)
	if err != nil || d2 == nil {
		t.Fatalf("Eingabe nach Import: %v %v", d2, err)
	}
	if got := w.FixkostenDetail(d2); got[1] != 12.5 || got[2] != 7 {
		t.Fatalf("nach Import: %v", got)
	}
}

// A required field (like Personen) needs no template of its own: the form has
// an input for every apartment, and an empty one is refused with its text.
func TestNeuesPflichtfeld_ErscheintImFormular(t *testing.T) {
	db := openTestDB(t)
	neuesBeispielFeld(t, db)
	store.Wohnungsfelder[len(store.Wohnungsfelder)-1].Leer = store.LeerPflicht

	body := getFixkostenForm(t, db, "")
	for _, want := range []string{"<h3>Beispiel</h3>", `name="beispiel_1"`, `name="beispiel_2"`, `<label for="f-beispiel_2">Beispiel Wohnung 2</label>`, "<h3>Personen</h3>", `<label for="f-personen_1">Personen Wohnung 1</label>`} {
		if !strings.Contains(body, want) {
			t.Errorf("Formular ohne %q:\n%s", want, body)
		}
	}

	form := fixkostenForm("2026-06")
	form.Set("beispiel_1", "1")
	if r := postFixkostenForm(t, db, "/fixkosten", form, ""); r.Code != http.StatusBadRequest || !strings.Contains(r.Body.String(), "ungültiges Beispiel für Wohnung 2") {
		t.Fatalf("leeres Pflichtfeld: status %d (%s)", r.Code, r.Body.String())
	}
}
