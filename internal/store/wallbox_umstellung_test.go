package store

import (
	"path/filepath"
	"testing"
)

// wallbox_umstellung_test.go covers the removal of the house flag "Wallbox
// weiterberechnen" (#567): a database that had it off keeps the Wallbox out of
// the rented Wohnung 2 by the monthly switch.

func TestOpen_WallboxFlagUmstellung(t *testing.T) {
	eigen, miete := StatusEigennutzung, StatusVermietet
	for _, tc := range []struct {
		name               string
		flag               int
		statusW1, statusW2 string
		wantSchalter       bool
	}{
		{"Flag aus, Wohnung 2 vermietet", 0, eigen, miete, true},
		{"Flag an", 1, eigen, miete, false},
		{"Flag aus, beide selbst genutzt", 0, eigen, eigen, false},
		{"Flag aus, Wohnung 1 vermietet", 0, miete, miete, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "alt.db")
			db, err := Open(path)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			for _, monat := range []string{"2026-01-01", "2026-02-01"} {
				if _, err := CreateFixkostenEingabe(db, FixkostenInput{Monat: monat}); err != nil {
					t.Fatalf("CreateFixkostenEingabe: %v", err)
				}
			}
			// Back to the shape before #567.
			for _, stmt := range []struct {
				sql  string
				args []any
			}{
				{`ALTER TABLE fixkosten_eingaben DROP COLUMN wallbox_zuordnung`, nil},
				{`ALTER TABLE fixkosten_eingaben ADD COLUMN wallbox_komplett_w1 INTEGER NOT NULL DEFAULT 0`, nil},
				{`ALTER TABLE haus ADD COLUMN wallbox_weiterberechnen INTEGER NOT NULL DEFAULT 1`, nil},
				{`UPDATE haus SET wallbox_weiterberechnen = ?`, []any{tc.flag}},
				{`UPDATE apartments SET status = ? WHERE id = 1`, []any{tc.statusW1}},
				{`UPDATE apartments SET status = ? WHERE id = 2`, []any{tc.statusW2}},
				{`PRAGMA user_version = 10`, nil},
			} {
				if _, err := db.Exec(stmt.sql, stmt.args...); err != nil {
					t.Fatalf("%s: %v", stmt.sql, err)
				}
			}
			db.Close()

			db, err = Open(path)
			if err != nil {
				t.Fatalf("Open (existing database): %v", err)
			}
			schalter := func(want int) {
				t.Helper()
				var n int
				if err := db.QueryRow(`SELECT COUNT(*) FROM fixkosten_eingaben WHERE wallbox_zuordnung = 'wohnung1'`).Scan(&n); err != nil {
					t.Fatalf("count: %v", err)
				}
				if n != want {
					t.Errorf("Eingaben mit Schalter = %d, want %d", n, want)
				}
			}
			want := 0
			if tc.wantSchalter {
				want = 2
			}
			schalter(want)
			if has, err := hasColumn(db, "haus", "wallbox_weiterberechnen"); err != nil || has {
				t.Errorf("Spalte noch da = %v, %v", has, err)
			}

			// Once only: a switch taken back by hand stays off at the next start.
			if _, err := db.Exec(`UPDATE fixkosten_eingaben SET wallbox_zuordnung = 'je_wohnung'`); err != nil {
				t.Fatalf("reset: %v", err)
			}
			db.Close()
			db, err = Open(path)
			if err != nil {
				t.Fatalf("Open (second start): %v", err)
			}
			t.Cleanup(func() { db.Close() })
			schalter(0)
		})
	}
}

// Two processes opening the same old database both pass the column check, the
// second one then finds the column gone: the work is done, not an error.
func TestWandleWallboxFlagUm_ZweiterStart(t *testing.T) {
	if err := wandleWallboxFlagUm(openTestDB(t)); err != nil {
		t.Errorf("conversion after another process did it: %v", err)
	}
}
