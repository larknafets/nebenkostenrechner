package store

import (
	"path/filepath"
	"strings"
	"testing"
)

// datenbankImSchema6 writes a database as the build before #453 left it:
// user_version 6 and sonderkosten with the column umsetzung and data.
func datenbankImSchema6(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "nk.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	for _, stmt := range []string{
		`DROP TABLE sonderkosten`,
		`CREATE TABLE sonderkosten (
			id INTEGER PRIMARY KEY, monat TEXT NOT NULL, betreff TEXT NOT NULL,
			beschreibung TEXT NOT NULL DEFAULT '', art TEXT NOT NULL, firma TEXT NOT NULL,
			rechnungsnummer TEXT NOT NULL DEFAULT '', betrag REAL NOT NULL CHECK (betrag > 0),
			umsetzung TEXT NOT NULL CHECK (umsetzung IN ('haus', 'wohnung1', 'wohnung2')),
			umlegbar INTEGER NOT NULL CHECK (umlegbar IN (0, 1)), logik TEXT NOT NULL DEFAULT ''
		)`,
		`INSERT INTO sonderkosten (monat, betreff, art, firma, betrag, umsetzung, umlegbar, logik) VALUES
			('2026-10-01', 'Pumpe', 'reparatur', 'Meier', 100, 'haus', 1, 'qm'),
			('2026-09-01', 'Spüle', 'neuanschaffung', 'Schmitt', 40, 'wohnung2', 0, '')`,
		`PRAGMA user_version = 6`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("Schema 6 %q: %v", stmt, err)
		}
	}
	db.Close()
	return path
}

func TestOpen_Schema6BenenntUmsetzungInObjektUm(t *testing.T) {
	path := datenbankImSchema6(t)

	for lauf := 1; lauf <= 2; lauf++ { // the second start changes nothing
		db, err := Open(path)
		if err != nil {
			t.Fatalf("Open %d: %v", lauf, err)
		}
		if v := userVersion(t, db); v != schemaVersion || schemaVersion < 7 {
			t.Errorf("Lauf %d: user_version = %d, want %d (>= 7)", lauf, v, schemaVersion)
		}
		if has, err := hasColumn(db, "sonderkosten", "umsetzung"); err != nil || has {
			t.Errorf("Lauf %d: umsetzung vorhanden = %v, %v, want umbenannt", lauf, has, err)
		}
		alle, err := AllSonderkosten(db)
		if err != nil || len(alle) != 2 {
			t.Fatalf("Lauf %d: %d Einträge, %v, want 2", lauf, len(alle), err)
		}
		if alle[0].Betreff != "Spüle" || alle[0].Objekt != ObjektWohnung2 || alle[1].Betreff != "Pumpe" || alle[1].Objekt != ObjektHaus {
			t.Errorf("Lauf %d: Einträge = %+v", lauf, alle)
		}
		// The CHECK constraint came along with the column.
		if _, err := db.Exec(`INSERT INTO sonderkosten (monat, betreff, art, firma, betrag, objekt, umlegbar) VALUES ('2026-10-01', 'X', 'reparatur', '', 1, 'garage', 0)`); err == nil {
			t.Errorf("Lauf %d: objekt 'garage' wurde angenommen, want CHECK-Fehler", lauf)
		}
		db.Close()
	}

	alle := sicherungsDateien(t, path)
	if len(alle) != 1 || !strings.Contains(alle[0], ".vor-schema-6-") {
		t.Errorf("Sicherungen = %v, want genau eine mit der alten Version 6", alle)
	}
}

func TestOpen_FrischeDatenbankHatObjektSpalte(t *testing.T) {
	db := openTestDB(t)
	for spalte, want := range map[string]bool{"objekt": true, "umsetzung": false} {
		if has, err := hasColumn(db, "sonderkosten", spalte); err != nil || has != want {
			t.Errorf("sonderkosten.%s vorhanden = %v, %v, want %v", spalte, has, err, want)
		}
	}
}

// A second process that opens the same version 6 database at the same time
// passes its "umsetzung exists" check, and its RENAME then runs after the other
// process renamed: objekt is there, umsetzung is gone. That is no failed start.
func TestMigration_UmbenennenToleriertDenParallelenStart(t *testing.T) {
	db := openTestDB(t) // has objekt and no umsetzung, like the database after the other process's rename
	err := alterSonderkosten(db, `ALTER TABLE sonderkosten RENAME COLUMN umsetzung TO objekt`, "objekt", "umsetzung")
	if err != nil {
		t.Errorf("alterSonderkosten = %v, want nil: the other process was first", err)
	}
}

// With both columns the rename is not done: the old values in umsetzung would
// be left behind, so the error stays.
func TestMigration_UmbenennenMitBeidenSpaltenBleibtFehler(t *testing.T) {
	db := openTestDB(t)
	if _, err := db.Exec(`ALTER TABLE sonderkosten ADD COLUMN umsetzung TEXT`); err != nil {
		t.Fatal(err)
	}
	err := alterSonderkosten(db, `ALTER TABLE sonderkosten RENAME COLUMN umsetzung TO objekt`, "objekt", "umsetzung")
	if err == nil {
		t.Error("alterSonderkosten = nil, want the RENAME error: umsetzung still holds values")
	}
}

func TestOpen_Schema7LegtRechnungsdatumAn(t *testing.T) {
	path := datenbankImSchema6(t)
	db, err := Open(path) // 6 -> 8 in one start
	if err != nil {
		t.Fatal(err)
	}
	// Back to the state of version 7: objekt exists, rechnungsdatum does not.
	for _, stmt := range []string{`ALTER TABLE sonderkosten DROP COLUMN rechnungsdatum`, `PRAGMA user_version = 7`} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	db.Close()

	for lauf := 1; lauf <= 2; lauf++ { // the second start changes nothing
		db, err := Open(path)
		if err != nil {
			t.Fatalf("Open %d: %v", lauf, err)
		}
		if v := userVersion(t, db); v != schemaVersion || schemaVersion < 8 {
			t.Errorf("Lauf %d: user_version = %d, want %d (>= 8)", lauf, v, schemaVersion)
		}
		alle, err := AllSonderkosten(db)
		if err != nil || len(alle) != 2 {
			t.Fatalf("Lauf %d: %d Einträge, %v, want 2", lauf, len(alle), err)
		}
		for _, s := range alle {
			if s.Rechnungsdatum != "" {
				t.Errorf("Lauf %d: %s hat Rechnungsdatum %q, want leer", lauf, s.Betreff, s.Rechnungsdatum)
			}
		}
		db.Close()
	}
}

func TestOpen_FrischeDatenbankHatRechnungsdatumSpalte(t *testing.T) {
	db := openTestDB(t)
	if has, err := hasColumn(db, "sonderkosten", "rechnungsdatum"); err != nil || !has {
		t.Errorf("sonderkosten.rechnungsdatum vorhanden = %v, %v, want true", has, err)
	}
}

// A database of schema 14 has no in_fixkosten: the update keeps every entry,
// none is "schon in den Fixkosten" (#630).
func TestOpen_Schema14BekommtInFixkostenOhneDatenverlust(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nk.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	vorher := Sonderkosten{Monat: "2026-10-01", Betreff: "Pumpe", Art: ArtReparatur, Firma: "Meier", Betrag: 100, Objekt: ObjektHaus, Umlegbar: true, Logik: LogikQM, BezahltAm: "2026-10-02", Steuer: ObjektHaus}
	if vorher.ID, err = CreateSonderkosten(db, vorher); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{`ALTER TABLE sonderkosten DROP COLUMN in_fixkosten`, `PRAGMA user_version = 14`} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("Schema 14 %q: %v", stmt, err)
		}
	}
	db.Close()

	for lauf := 1; lauf <= 2; lauf++ {
		db, err := Open(path)
		if err != nil {
			t.Fatalf("Open %d: %v", lauf, err)
		}
		alle, err := AllSonderkosten(db)
		if err != nil || len(alle) != 1 || alle[0] != vorher {
			t.Errorf("Lauf %d: %+v, %v, want %+v", lauf, alle, err, vorher)
		}
		if v := userVersion(t, db); v != schemaVersion || schemaVersion < 15 {
			t.Errorf("Lauf %d: user_version = %d, want %d (>= 15)", lauf, v, schemaVersion)
		}
		db.Close()
	}
}

// A version before #630 can tick "Umlegbar" on a receipt after a rollback: it
// keeps in_fixkosten. The entry stays a receipt and is billed nowhere.
func TestAllSonderkosten_BelegBleibtNichtUmlegbar(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "nk.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	if _, err := CreateSonderkosten(db, Sonderkosten{Monat: "2026-10-01", Betreff: "Beleg", Art: ArtWartung, Betrag: 50, Objekt: ObjektHaus, InFixkosten: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE sonderkosten SET umlegbar = 1, logik = ?`, LogikQM); err != nil {
		t.Fatal(err)
	}
	alle, err := AllSonderkosten(db)
	if err != nil || len(alle) != 1 || !alle[0].InFixkosten || alle[0].Umlegbar || alle[0].Logik != "" {
		t.Errorf("%+v, %v, want InFixkosten, not umlegbar, no Logik", alle, err)
	}
}
