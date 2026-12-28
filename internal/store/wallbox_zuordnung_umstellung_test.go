package store

import (
	"path/filepath"
	"reflect"
	"testing"
)

// wallbox_zuordnung_umstellung_test.go covers the conversion of the switch
// "Wallboxen vollständig Wohnung 1" into the Wallbox-Zuordnung (#611).

// zuordnungen reads the Wallbox-Zuordnung of every Fixkosteneingabe by month.
func zuordnungen(t *testing.T, path string) map[string]WallboxZuordnung {
	t.Helper()
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open (existing database): %v", err)
	}
	defer db.Close()
	for tabelle, spalte := range map[string]string{"fixkosten_eingaben": "wallbox_komplett_w1", "haus": "wallbox_weiterberechnen"} {
		if has, err := hasColumn(db, tabelle, spalte); err != nil || has {
			t.Errorf("%s.%s noch da = %v, %v", tabelle, spalte, has, err)
		}
	}
	eingaben, err := AllFixkostenEingabenDetails(db)
	if err != nil {
		t.Fatalf("AllFixkostenEingabenDetails: %v", err)
	}
	out := map[string]WallboxZuordnung{}
	for _, e := range eingaben {
		out[e.Monat] = e.WallboxZuordnung
	}
	return out
}

func altDatenbank(t *testing.T, stmts ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "alt.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	return path
}

func TestOpen_WallboxZuordnungUmstellung(t *testing.T) {
	path := altDatenbank(t,
		`ALTER TABLE fixkosten_eingaben DROP COLUMN wallbox_zuordnung`,
		`ALTER TABLE fixkosten_eingaben ADD COLUMN wallbox_komplett_w1 INTEGER NOT NULL DEFAULT 0`,
		// No Ablesung at all: the conversion does not depend on one.
		`INSERT INTO fixkosten_eingaben (monat, wallbox_komplett_w1) VALUES ('2026-01-01', 1), ('2026-02-01', 0)`,
		`PRAGMA user_version = 12`,
	)
	want := map[string]WallboxZuordnung{"2026-01-01": WallboxWohnung1, "2026-02-01": WallboxJeWohnung}
	if got := zuordnungen(t, path); !reflect.DeepEqual(got, want) {
		t.Errorf("Zuordnung = %v, want %v", got, want)
	}
	alle := sicherungsDateien(t, path)
	if len(alle) != 1 {
		t.Fatalf("Sicherungen = %v, want eine vor der Umstellung", alle)
	}

	// Once only: a later choice stays at the next start.
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE fixkosten_eingaben SET wallbox_zuordnung = 'getrennt' WHERE monat = '2026-01-01'`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	want["2026-01-01"] = WallboxGetrennt
	if got := zuordnungen(t, path); !reflect.DeepEqual(got, want) {
		t.Errorf("Zuordnung nach Neustart = %v, want %v", got, want)
	}
}

// A database from before #359 that still has the house flag "Wallbox
// weiterberechnen": no switch and no price columns on the Eingabe yet, the
// switch still sits on the Ablesung.
func TestOpen_WallboxZuordnungSehrAlteDatenbank(t *testing.T) {
	for _, c := range []struct {
		name string
		flag string
		want map[string]WallboxZuordnung
	}{
		{"Flag aus, nur Wohnung 2 vermietet", "0", map[string]WallboxZuordnung{"2026-01-01": WallboxWohnung1, "2026-02-01": WallboxWohnung1}},
		{"Flag an, Häkchen der Ablesung", "1", map[string]WallboxZuordnung{"2026-01-01": WallboxWohnung1, "2026-02-01": WallboxJeWohnung}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var stmts []string
			for _, col := range []string{"strompreis", "frischwasser_preis", "abwasser_preis", "einspeisung_preis", "wallbox_zuordnung", "pv_gutschrift_w1"} {
				stmts = append(stmts, `ALTER TABLE fixkosten_eingaben DROP COLUMN `+col)
			}
			for _, col := range []string{"strompreis REAL", "frischwasser_preis REAL", "abwasser_preis REAL", "einspeisung_preis REAL",
				"wallbox_komplett_w1 INTEGER NOT NULL DEFAULT 0", "pv_gutschrift_w1 INTEGER NOT NULL DEFAULT 0"} {
				stmts = append(stmts, `ALTER TABLE periods ADD COLUMN `+col)
			}
			stmts = append(stmts,
				`INSERT INTO periods (reading_date, monat, wallbox_komplett_w1) VALUES ('2026-01-31', '2026-01-01', 1)`,
				`INSERT INTO fixkosten_eingaben (monat) VALUES ('2026-01-01'), ('2026-02-01')`,
				`ALTER TABLE haus ADD COLUMN wallbox_weiterberechnen INTEGER NOT NULL DEFAULT 1`,
				`UPDATE haus SET wallbox_weiterberechnen = `+c.flag,
				`UPDATE apartments SET status = '`+StatusEigennutzung+`' WHERE id = 1`,
				`UPDATE apartments SET status = '`+StatusVermietet+`' WHERE id = 2`,
				`PRAGMA user_version = 2`,
			)
			if got := zuordnungen(t, altDatenbank(t, stmts...)); !reflect.DeepEqual(got, c.want) {
				t.Errorf("Zuordnung = %v, want %v", got, c.want)
			}
		})
	}
}
