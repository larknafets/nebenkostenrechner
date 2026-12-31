package store

import "testing"

// A database without saved rights answers with the defaults (#549).
func TestGetBerechtigungen_Defaults(t *testing.T) {
	db := openTestDB(t)
	b, err := GetBerechtigungen(db)
	if err != nil {
		t.Fatalf("GetBerechtigungen: %v", err)
	}
	// Written out from the decision, not from Rechte.
	want := map[Recht]bool{
		RechtWohnung1:                true,
		RechtWohnung2:                true,
		RechtMiete:                   true,
		RechtSonderkostenJahreskarte: false,
		RechtWaermepumpe:             true,
		RechtWallboxen:               false,
		RechtPVAnlage:                false,
		RechtAblesungenAnsehen:       true,
		RechtAblesungAnlegen:         true,
		RechtFixkostenAnsehen:        true,
	}
	if len(Rechte) != len(want) {
		t.Fatalf("%d Rechte, want %d", len(Rechte), len(want))
	}
	for recht, w := range want {
		if got := b.Erlaubt(recht); got != w {
			t.Errorf("%s = %v, want %v", recht, got, w)
		}
	}
}

func TestRechte_SortenWohnungUndHaus(t *testing.T) {
	for _, recht := range []Recht{RechtWohnung1, RechtWohnung2, RechtMiete, RechtSonderkostenJahreskarte} {
		if !IstWohnungsRecht(recht) {
			t.Errorf("%s ist kein Wohnungs-Recht", recht)
		}
	}
	n := 0
	for _, info := range Rechte {
		if !info.Wohnung {
			n++
		}
	}
	if n != 6 {
		t.Errorf("%d Haus-Rechte, want 6", n)
	}
}

func TestSaveStammdaten_BerechtigungenRoundtrip(t *testing.T) {
	db := openTestDB(t)
	b := DefaultBerechtigungen()
	b[RechtWallboxen] = true
	b[RechtWohnung2] = false
	if err := SaveStammdaten(db, StammdatenSave{HeizungWaermeGewichtung: 0.7, Berechtigungen: b}); err != nil {
		t.Fatalf("SaveStammdaten: %v", err)
	}
	got, err := GetBerechtigungen(db)
	if err != nil {
		t.Fatalf("GetBerechtigungen: %v", err)
	}
	if !got.Erlaubt(RechtWallboxen) || got.Erlaubt(RechtWohnung2) {
		t.Errorf("gespeicherte Rechte kommen nicht zurück: %+v", got)
	}
	if !got.Erlaubt(RechtWohnung1) {
		t.Error("ungeänderter Wert Wohnung 1 hat sich geändert")
	}

	// Saving again overwrites instead of failing on the primary key.
	b[RechtWallboxen] = false
	if err := SaveStammdaten(db, StammdatenSave{HeizungWaermeGewichtung: 0.7, Berechtigungen: b}); err != nil {
		t.Fatalf("zweites SaveStammdaten: %v", err)
	}
	if got, _ := GetBerechtigungen(db); got.Erlaubt(RechtWallboxen) {
		t.Error("zweites Speichern hat Wallboxen nicht überschrieben")
	}
}

// Without Berechtigungen in the save (nil) the saved rights stay as they are.
func TestSaveStammdaten_OhneBerechtigungenLaesstSieUnberuehrt(t *testing.T) {
	db := openTestDB(t)
	b := DefaultBerechtigungen()
	b[RechtPVAnlage] = true
	if err := SaveStammdaten(db, StammdatenSave{HeizungWaermeGewichtung: 0.7, Berechtigungen: b}); err != nil {
		t.Fatalf("SaveStammdaten: %v", err)
	}
	if err := SaveStammdaten(db, StammdatenSave{HeizungWaermeGewichtung: 0.7}); err != nil {
		t.Fatalf("SaveStammdaten ohne Berechtigungen: %v", err)
	}
	if got, _ := GetBerechtigungen(db); !got.Erlaubt(RechtPVAnlage) {
		t.Error("Speichern ohne Berechtigungen hat PV-Anlage zurückgesetzt")
	}
}

// A saved right that no longer exists is ignored when reading, and so are the
// rows of the columns that are gone (#673). Saving leaves those rows alone.
func TestGetBerechtigungen_IgnoriertUnbekanntes(t *testing.T) {
	db := openTestDB(t)
	for _, q := range []string{
		`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES ('gibt_es_nicht', 'angemeldet_eigene', 1)`,
		`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES ('wallboxen', 'angemeldet_fremde', 1)`,
		`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES ('wallboxen', 'nicht_angemeldet', 1)`,
		`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES ('wallboxen', 'mieter', 1)`,
		// The right is gone (#679).
		`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES ('einmalzahlung', 'angemeldet_eigene', 0)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	b, err := GetBerechtigungen(db)
	if err != nil {
		t.Fatalf("GetBerechtigungen: %v", err)
	}
	if _, ok := b[Recht("gibt_es_nicht")]; ok {
		t.Error("unbekanntes Recht taucht in der Liste auf")
	}
	if b.Erlaubt(RechtWallboxen) {
		t.Error("eine Zeile einer entfallenen Spalte wurde gelesen")
	}
	if err := SaveStammdaten(db, StammdatenSave{HeizungWaermeGewichtung: 0.7, Berechtigungen: b}); err != nil {
		t.Fatalf("SaveStammdaten: %v", err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM berechtigungen WHERE recht = 'wallboxen' AND rolle <> 'angemeldet_eigene' AND erlaubt = 1`).Scan(&n); err != nil || n != 3 {
		t.Errorf("%d alte Zeilen (%v), want 3 unverändert", n, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM berechtigungen WHERE recht = 'einmalzahlung' AND erlaubt = 0`).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d Zeilen des entfallenen Rechts (%v), want 1 unverändert", n, err)
	}
}

// The right Summe der Sonderkosten is a right on an apartment and off at the
// start (#590).
func TestRechte_SonderkostenJahreskarte(t *testing.T) {
	var info RechtInfo
	for _, i := range Rechte {
		if i.Recht == RechtSonderkostenJahreskarte {
			info = i
		}
	}
	if string(info.Recht) != "sonderkosten_jahreskarte" {
		t.Fatal("Recht Sonderkosten (Jahreskarte) fehlt")
	}
	if !info.Wohnung || info.Default {
		t.Errorf("Wohnung=%v Default=%v, want true false", info.Wohnung, info.Default)
	}
}

// Ticks saved before the regrouping stay as they are: the stored keys did not
// change (#590). The keys are written out literally.
func TestGetBerechtigungen_GespeicherteHaekchenBleiben(t *testing.T) {
	db := openTestDB(t)
	keys := []string{"wohnung1", "wohnung2", "waermepumpe", "wallboxen", "pv_anlage",
		"ablesungen_ansehen", "ablesung_anlegen", "fixkosten_ansehen",
		"miete"}
	for _, k := range keys {
		// The opposite of the default.
		if _, err := db.Exec(`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES (?, 'angemeldet_eigene', ?)`,
			k, k == "wallboxen" || k == "pv_anlage"); err != nil {
			t.Fatal(err)
		}
	}
	b, err := GetBerechtigungen(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range keys {
		want := k == "wallboxen" || k == "pv_anlage"
		if got := b.Erlaubt(Recht(k)); got != want {
			t.Errorf("%s = %v, want %v", k, got, want)
		}
	}
}
