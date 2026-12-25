package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// datenbankImSchema8 writes a database as the build before #549 left it:
// user_version 8 and the saved rights of the role mieter and Nicht angemeldet.
func datenbankImSchema8(t *testing.T, zeilen [][3]any) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "nk.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	for _, z := range zeilen {
		if _, err := db.Exec(`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES (?, ?, ?)`, z[0], z[1], z[2]); err != nil {
			t.Fatalf("Zeile %v: %v", z, err)
		}
	}
	if _, err := db.Exec(`PRAGMA user_version = 8`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	return path
}

func zeilenAnzahl(t *testing.T, db *sql.DB, rolle string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM berechtigungen WHERE rolle = ?`, rolle).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestOpen_Schema8KopiertMieterRechteInZellen(t *testing.T) {
	path := datenbankImSchema8(t, [][3]any{
		{"wohnung1", "mieter", 0},           // Wohnungs-Recht aus: eigene und fremde aus
		{"wohnung2", "mieter", 1},           // Wohnungs-Recht an
		{"wallboxen", "mieter", 1},          // Haus-Recht in Angemeldet
		{"ablesungen_ansehen", "mieter", 0}, // Haus-Recht aus
		{"wohnung2", "nicht_angemeldet", 0}, // bleibt unberührt
		{"wohnung1", "nicht_angemeldet", 1}, // bleibt unberührt
		{"gibt_es_nicht", "mieter", 1},      // unbekannt, wird nicht kopiert
		{"miete", "angemeldet_eigene", 1},   // schon vorhandene Zelle bleibt
		{"miete", "mieter", 0},              // schreibt nicht über die vorhandene Zelle
	})

	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	if v := userVersion(t, db); v != schemaVersion || schemaVersion < 9 {
		t.Errorf("user_version = %d, want %d (>= 9)", v, schemaVersion)
	}
	b, err := GetBerechtigungen(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		zelle Zelle
		recht Recht
		want  bool
	}{
		{ZelleEigene, RechtWohnung1, false},
		{ZelleFremde, RechtWohnung1, false},
		{ZelleEigene, RechtWohnung2, true},
		{ZelleFremde, RechtWohnung2, true},
		{ZelleEigene, RechtWallboxen, true},
		{ZelleFremde, RechtWallboxen, false},
		{ZelleEigene, RechtAblesungenAnsehen, false},
		{ZelleNichtAngemeldet, RechtWohnung2, false},
		{ZelleNichtAngemeldet, RechtWohnung1, true},
		{ZelleEigene, RechtMiete, true},
		{ZelleFremde, RechtMiete, false}, // Miete der Rolle mieter aus, für fremde kopiert
		// never saved: the new default
		{ZelleEigene, RechtFixkostenAnsehen, true},
		{ZelleFremde, RechtFixkostenAnsehen, false},
	} {
		if got := b.Erlaubt(c.zelle, c.recht); got != c.want {
			t.Errorf("%s %s = %v, want %v", c.zelle, c.recht, got, c.want)
		}
	}
	// The old rows stay (a way back).
	if n := zeilenAnzahl(t, db, "mieter"); n != 6 {
		t.Errorf("%d Zeilen der Rolle mieter, want 6 (unverändert)", n)
	}
	// A Haus-Recht gets no row in fremde.
	if n := zeilenAnzahl(t, db, "angemeldet_fremde"); n != 3 {
		t.Errorf("%d Zeilen in fremde, want 3 (wohnung1, wohnung2, miete)", n)
	}
}

// The copy runs once: a restart after the Vermieter switched fremde off (or
// deleted nothing) changes nothing.
func TestOpen_MatrixMigrationLaeuftNurEinmal(t *testing.T) {
	path := datenbankImSchema8(t, [][3]any{{"wohnung2", "mieter", 1}})

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	b := DefaultBerechtigungen()
	b[ZelleFremde][RechtWohnung2] = false // the Vermieter switches fremde off
	b[ZelleEigene][RechtWohnung2] = true
	if err := SaveStammdaten(db, StammdatenSave{HeizungWaermeGewichtung: 0.7, Berechtigungen: b}); err != nil {
		t.Fatal(err)
	}
	// A row of the old role changes meanwhile (e.g. after a way back and
	// forth), it must not be copied again.
	if _, err := db.Exec(`UPDATE berechtigungen SET erlaubt = 0 WHERE rolle = 'mieter'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM berechtigungen WHERE rolle = 'angemeldet_eigene' AND recht = 'wallboxen'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES ('wallboxen', 'mieter', 1)`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	got, err := GetBerechtigungen(db)
	if err != nil {
		t.Fatal(err)
	}
	if got.Erlaubt(ZelleFremde, RechtWohnung2) {
		t.Error("Neustart hat fremde Wohnung 2 wieder eingeschaltet")
	}
	if !got.Erlaubt(ZelleEigene, RechtWohnung2) {
		t.Error("Neustart hat eigene Wohnung 2 geändert")
	}
	if got.Erlaubt(ZelleEigene, RechtWallboxen) {
		t.Error("Neustart hat die Mieter-Zeile noch einmal kopiert")
	}
}

func TestOpen_FrischeDatenbankHatKeineMatrixZeilen(t *testing.T) {
	db := openTestDB(t)
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM berechtigungen`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d Zeilen, %v, want 0 (Standard-Matrix ohne Zeilen)", n, err)
	}
}
