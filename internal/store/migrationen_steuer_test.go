package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// Starting values of the Steuerauswahl per Kostenposition key (#593).
func steuerVorgabe(key string) string {
	switch key {
	case "abfall_haushalt", "abfall_personen", "abfall_biomuell", "abfall_restmuell":
		return "abrechnung"
	case "pv_wartung", "streaming":
		return "nicht_abziehbar"
	}
	return "wohnflaeche"
}

func pruefeSteuerVorgaben(t *testing.T, db *sql.DB) {
	t.Helper()
	kps, err := Kostenpositionen(db)
	if err != nil || len(kps) == 0 {
		t.Fatalf("Kostenpositionen: %d, %v", len(kps), err)
	}
	for _, kp := range kps {
		if want := steuerVorgabe(kp.Key); kp.Steuer != want {
			t.Errorf("%s: Steuer = %q, want %q", kp.Key, kp.Steuer, want)
		}
	}
}

func TestOpen_FrischeDatenbankHatSteuerVorgaben(t *testing.T) {
	db := openTestDB(t)
	pruefeSteuerVorgaben(t, db)
	if v := userVersion(t, db); v != schemaVersion || schemaVersion < 12 {
		t.Errorf("user_version = %d, want %d (>= 12)", v, schemaVersion)
	}
}

// A database of schema 11 has none of the three columns; the update fills the
// starting values and a second start changes nothing (#593).
func TestOpen_Schema11BekommtSteuerVorgaben(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nk.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	for _, stmt := range []string{
		`ALTER TABLE kostenpositionen DROP COLUMN steuer`,
		`ALTER TABLE sonderkosten DROP COLUMN steuer`,
		`ALTER TABLE sonderkosten DROP COLUMN bezahlt_am`,
		`INSERT INTO sonderkosten (monat, betreff, art, firma, betrag, objekt, umlegbar) VALUES ('2026-10-01', 'Pumpe', 'reparatur', 'Meier', 100, 'haus', 0)`,
		`PRAGMA user_version = 11`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("Schema 11 %q: %v", stmt, err)
		}
	}
	db.Close()

	for lauf := 1; lauf <= 2; lauf++ {
		db, err := Open(path)
		if err != nil {
			t.Fatalf("Open %d: %v", lauf, err)
		}
		pruefeSteuerVorgaben(t, db)
		var steuer, bezahlt string
		if err := db.QueryRow(`SELECT steuer, bezahlt_am FROM sonderkosten`).Scan(&steuer, &bezahlt); err != nil {
			t.Fatalf("Lauf %d: sonderkosten: %v", lauf, err)
		}
		if steuer != "nicht_abziehbar" || bezahlt != "" {
			t.Errorf("Lauf %d: sonderkosten steuer=%q bezahlt_am=%q, want nicht_abziehbar und leer", lauf, steuer, bezahlt)
		}
		if v := userVersion(t, db); v != schemaVersion {
			t.Errorf("Lauf %d: user_version = %d, want %d", lauf, v, schemaVersion)
		}
		db.Close()
	}
}
