package store

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// A database of schema 15 has its tenants on the apartments. The update makes
// each rented one with any value the first Mietverhältnis, once (#655).
func TestOpen_Schema15BekommtMietverhaeltnisse(t *testing.T) {
	alt := jetzt
	jetzt = func() time.Time { return time.Date(2026, time.December, 30, 12, 0, 0, 0, time.UTC) }
	defer func() { jetzt = alt }()

	mitAblesung := `INSERT INTO periods (reading_date, monat) VALUES ('2025-04-02', '2025-03-01'), ('2025-05-01', '2025-05-01')`
	teilstand := `INSERT INTO periods (reading_date, monat) VALUES ('2025-04-02', '')`
	for _, c := range []struct {
		name  string
		stmts []string
		want  []Mietverhaeltnis
		// Name of Wohnung 1, in Eigennutzung.
		bewohner string
	}{
		{"alle Werte", []string{mitAblesung,
			`UPDATE apartments SET mieter_name = 'Erika', mieter_anschrift = 'Weg 1', mieter_seit = '2025-07-01' WHERE id = 2`,
			`UPDATE apartments SET mieter_name = 'Max', mieter_seit = '2024-01-01' WHERE id = 1`},
			[]Mietverhaeltnis{{ApartmentID: 2, Name: "Erika", Anschrift: "Weg 1", Einzug: "2025-07-01"}}, "Max"},
		{"ohne Einzugsmonat: Erfassungsbeginn", []string{mitAblesung,
			`UPDATE apartments SET mieter_name = 'Erika' WHERE id = 2`},
			[]Mietverhaeltnis{{ApartmentID: 2, Name: "Erika", Einzug: "2025-03-01"}}, ""},
		{"Erfassungsbeginn ohne Abrechnungsmonat", []string{teilstand,
			`UPDATE apartments SET mieter_anschrift = 'Weg 1' WHERE id = 2`},
			[]Mietverhaeltnis{{ApartmentID: 2, Anschrift: "Weg 1", Einzug: "2025-04-01"}}, ""},
		{"ohne Ablesung: heutiger Monat", []string{`UPDATE apartments SET mieter_name = 'Erika' WHERE id = 2`},
			[]Mietverhaeltnis{{ApartmentID: 2, Name: "Erika", Einzug: "2026-12-01"}}, ""},
		{"nur Einzugsmonat", []string{`UPDATE apartments SET mieter_seit = '2027-02-01' WHERE id = 2`},
			[]Mietverhaeltnis{{ApartmentID: 2, Einzug: "2027-02-01"}}, ""},
		{"nichts eingetragen", []string{mitAblesung}, nil, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "nk.db")
			db, err := Open(path)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			for _, stmt := range append([]string{`DROP TABLE mietverhaeltnisse`, `PRAGMA user_version = 15`}, c.stmts...) {
				if _, err := db.Exec(stmt); err != nil {
					t.Fatalf("Schema 15 %q: %v", stmt, err)
				}
			}
			db.Close()

			// The second start changes nothing.
			for lauf := 1; lauf <= 2; lauf++ {
				db, err = Open(path)
				if err != nil {
					t.Fatalf("Lauf %d: %v", lauf, err)
				}
				got, err := Mietverhaeltnisse(db)
				if err != nil {
					t.Fatal(err)
				}
				for i := range got {
					got[i].ID = 0
				}
				if !reflect.DeepEqual(got, c.want) {
					t.Errorf("Lauf %d: Mietverhältnisse = %+v, want %+v", lauf, got, c.want)
				}
				apartments, err := Apartments(db)
				if err != nil {
					t.Fatal(err)
				}
				var w1, w2 string
				if err := db.QueryRow(`SELECT (SELECT mieter_name FROM apartments WHERE id = 1), (SELECT mieter_name || mieter_anschrift || mieter_seit FROM apartments WHERE id = 2)`).Scan(&w1, &w2); err != nil {
					t.Fatal(err)
				}
				if w1 != c.bewohner || w2 != "" {
					t.Errorf("Lauf %d: alte Spalten = %q / %q, want %q and empty", lauf, w1, w2, c.bewohner)
				}
				var want Mietverhaeltnis
				if len(c.want) > 0 {
					want = c.want[0]
				}
				if a := apartments[1]; a.MieterName != want.Name || a.MieterAnschrift != want.Anschrift || a.MieterSeit != want.Einzug {
					t.Errorf("Lauf %d: Wohnung 2 = %q %q %q, want the Mietverhältnis", lauf, a.MieterName, a.MieterAnschrift, a.MieterSeit)
				}
				if v := userVersion(t, db); v != schemaVersion {
					t.Errorf("user_version = %d, want %d", v, schemaVersion)
				}
				db.Close()
			}
		})
	}
}
