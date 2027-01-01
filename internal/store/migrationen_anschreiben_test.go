package store

import (
	"path/filepath"
	"testing"
)

// A database of schema 16 has no fields of the Anschreiben; the update adds
// them empty, existing tenancies say "Sie" (#705).
func TestOpen_Schema16BekommtFelderDesAnschreibens(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nk.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	for _, stmt := range []string{
		`ALTER TABLE haus DROP COLUMN telefon`,
		`ALTER TABLE haus DROP COLUMN email`,
		`ALTER TABLE mietverhaeltnisse DROP COLUMN du`,
		`ALTER TABLE mietverhaeltnisse DROP COLUMN vornamen`,
		`UPDATE haus SET vermieter_name = 'Vera'`,
		`INSERT INTO mietverhaeltnisse (apartment_id, name, einzug) VALUES (2, 'Erika', '2025-01-01')`,
		`PRAGMA user_version = 16`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("Schema 16 %q: %v", stmt, err)
		}
	}
	db.Close()

	for lauf := 1; lauf <= 2; lauf++ {
		db, err := Open(path)
		if err != nil {
			t.Fatalf("Open %d: %v", lauf, err)
		}
		h, err := GetHaus(db)
		if err != nil || h.VermieterName != "Vera" || h.Telefon != "" || h.Email != "" {
			t.Errorf("Lauf %d: haus = %+v, %v", lauf, h, err)
		}
		mv, err := Mietverhaeltnisse(db)
		if err != nil || len(mv) != 1 || mv[0].Name != "Erika" || mv[0].Du || mv[0].Vornamen != "" {
			t.Errorf("Lauf %d: mietverhaeltnisse = %+v, %v", lauf, mv, err)
		}
		if v := userVersion(t, db); v != schemaVersion || schemaVersion < 17 {
			t.Errorf("Lauf %d: user_version = %d, want %d (>= 17)", lauf, v, schemaVersion)
		}
		db.Close()
	}
}
