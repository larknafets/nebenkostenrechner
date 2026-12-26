package store

import "testing"

// A database without saved rights answers with the Standard-Matrix (#549).
func TestGetBerechtigungen_Defaults(t *testing.T) {
	db := openTestDB(t)
	b, err := GetBerechtigungen(db)
	if err != nil {
		t.Fatalf("GetBerechtigungen: %v", err)
	}
	// Written out from the decision, not from Rechte.
	// {nicht angemeldet, eigene Wohnung (Haus-Recht: angemeldet), fremde Wohnung}
	want := map[Recht][3]bool{
		RechtWohnung1:                {false, true, false},
		RechtWohnung2:                {true, true, false},
		RechtMiete:                   {false, true, false},
		RechtEinmalzahlung:           {false, true, false},
		RechtSonderkostenJahreskarte: {false, false, false},
		RechtWaermepumpe:             {true, true, false},
		RechtWallboxen:               {false, false, false},
		RechtPVAnlage:                {false, false, false},
		RechtAblesungenAnsehen:       {true, true, false},
		RechtAblesungAnlegen:         {true, true, false},
		RechtStammdatenAnsehen:       {true, true, false},
		RechtFixkostenAnsehen:        {true, true, false},
		RechtSonderkostenAnsehen:     {false, false, false},
		RechtSonderkostenErfassen:    {false, false, false},
	}
	if len(Rechte) != len(want) {
		t.Fatalf("%d Rechte, want %d", len(Rechte), len(want))
	}
	for recht, w := range want {
		for i, zelle := range Zellen {
			if got := b.Erlaubt(zelle, recht); got != w[i] {
				t.Errorf("%s %s = %v, want %v", zelle, recht, got, w[i])
			}
		}
	}
}

func TestRechte_SortenWohnungUndHaus(t *testing.T) {
	for _, recht := range []Recht{RechtWohnung1, RechtWohnung2, RechtMiete, RechtEinmalzahlung} {
		if !IstWohnungsRecht(recht) {
			t.Errorf("%s ist kein Wohnungs-Recht", recht)
		}
	}
	n := 0
	for _, info := range Rechte {
		if !info.Wohnung {
			n++
			if info.Hat(ZelleFremde) || info.Default(ZelleFremde) {
				t.Errorf("Haus-Recht %s hat eine Zelle fremde", info.Recht)
			}
		}
	}
	if n != 9 {
		t.Errorf("%d Haus-Rechte, want 9", n)
	}
}

func TestSaveStammdaten_BerechtigungenRoundtrip(t *testing.T) {
	db := openTestDB(t)
	b := DefaultBerechtigungen()
	b[ZelleEigene][RechtWallboxen] = true
	b[ZelleFremde][RechtWohnung1] = true
	b[ZelleNichtAngemeldet][RechtWohnung2] = false
	b[ZelleFremde][RechtWallboxen] = true // a Haus-Recht has no cell "fremde"
	if err := SaveStammdaten(db, StammdatenSave{HeizungWaermeGewichtung: 0.7, Berechtigungen: b}); err != nil {
		t.Fatalf("SaveStammdaten: %v", err)
	}
	got, err := GetBerechtigungen(db)
	if err != nil {
		t.Fatalf("GetBerechtigungen: %v", err)
	}
	if !got.Erlaubt(ZelleEigene, RechtWallboxen) || !got.Erlaubt(ZelleFremde, RechtWohnung1) || got.Erlaubt(ZelleNichtAngemeldet, RechtWohnung2) {
		t.Errorf("gespeicherte Rechte kommen nicht zurück: %+v", got)
	}
	if got.Erlaubt(ZelleFremde, RechtWallboxen) {
		t.Error("ein Haus-Recht hat ein Häkchen in fremde")
	}
	if !got.Erlaubt(ZelleEigene, RechtWohnung2) {
		t.Error("ungeänderter Wert Angemeldet eigene Wohnung 2 hat sich geändert")
	}

	// Saving again overwrites instead of failing on the primary key.
	b[ZelleEigene][RechtWallboxen] = false
	if err := SaveStammdaten(db, StammdatenSave{HeizungWaermeGewichtung: 0.7, Berechtigungen: b}); err != nil {
		t.Fatalf("zweites SaveStammdaten: %v", err)
	}
	if got, _ := GetBerechtigungen(db); got.Erlaubt(ZelleEigene, RechtWallboxen) {
		t.Error("zweites Speichern hat Wallboxen nicht überschrieben")
	}
}

// Without Berechtigungen in the save (nil) the saved rights stay as they are.
func TestSaveStammdaten_OhneBerechtigungenLaesstSieUnberuehrt(t *testing.T) {
	db := openTestDB(t)
	b := DefaultBerechtigungen()
	b[ZelleEigene][RechtPVAnlage] = true
	if err := SaveStammdaten(db, StammdatenSave{HeizungWaermeGewichtung: 0.7, Berechtigungen: b}); err != nil {
		t.Fatalf("SaveStammdaten: %v", err)
	}
	if err := SaveStammdaten(db, StammdatenSave{HeizungWaermeGewichtung: 0.7}); err != nil {
		t.Fatalf("SaveStammdaten ohne Berechtigungen: %v", err)
	}
	if got, _ := GetBerechtigungen(db); !got.Erlaubt(ZelleEigene, RechtPVAnlage) {
		t.Error("Speichern ohne Berechtigungen hat Angemeldet/PV-Anlage zurückgesetzt")
	}
}

// A saved right the matrix no longer knows is ignored when reading, and so
// are the rows of the old role mieter and a Haus-Recht in the cell fremde.
func TestGetBerechtigungen_IgnoriertUnbekanntes(t *testing.T) {
	db := openTestDB(t)
	for _, q := range []string{
		`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES ('gibt_es_nicht', 'angemeldet_eigene', 1)`,
		`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES ('wallboxen', 'angemeldet_fremde', 1)`,
		`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES ('wallboxen', 'mieter', 1)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	b, err := GetBerechtigungen(db)
	if err != nil {
		t.Fatalf("GetBerechtigungen: %v", err)
	}
	if _, ok := b[ZelleEigene][Recht("gibt_es_nicht")]; ok {
		t.Error("unbekanntes Recht taucht in der Matrix auf")
	}
	if b.Erlaubt(ZelleFremde, RechtWallboxen) || b.Erlaubt(ZelleEigene, RechtWallboxen) {
		t.Error("Haus-Recht in fremde oder Zeile der Rolle mieter wurde gelesen")
	}
}

// The new right Sonderkosten (Jahreskarte) is a Wohnungs-Recht for the own
// apartment only, with the column Nicht angemeldet, and off at the start (#590).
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
	if !info.Wohnung || !info.NurEigene || info.Hat(ZelleFremde) {
		t.Errorf("Wohnung=%v NurEigene=%v Hat(fremde)=%v, want true true false", info.Wohnung, info.NurEigene, info.Hat(ZelleFremde))
	}
	if !info.Hat(ZelleNichtAngemeldet) || info.Default(ZelleNichtAngemeldet) || info.Default(ZelleEigene) {
		t.Error("Standard muss aus sein, mit Spalte Nicht angemeldet")
	}
}

// Ticks saved before the regrouping stay as they are: the stored keys did not
// change (#590). The keys are written out literally.
func TestGetBerechtigungen_GespeicherteHaekchenBleiben(t *testing.T) {
	db := openTestDB(t)
	keys := []string{"wohnung1", "wohnung2", "waermepumpe", "wallboxen", "pv_anlage",
		"ablesungen_ansehen", "ablesung_anlegen", "stammdaten_ansehen", "fixkosten_ansehen",
		"miete", "einmalzahlung", "sonderkosten_ansehen", "sonderkosten_erfassen"}
	for _, k := range keys {
		// The opposite of the default in the cell eigene.
		if _, err := db.Exec(`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES (?, 'angemeldet_eigene', ?)`,
			k, k == "wallboxen" || k == "pv_anlage" || k == "sonderkosten_ansehen" || k == "sonderkosten_erfassen"); err != nil {
			t.Fatal(err)
		}
	}
	b, err := GetBerechtigungen(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range keys {
		want := k == "wallboxen" || k == "pv_anlage" || k == "sonderkosten_ansehen" || k == "sonderkosten_erfassen"
		if got := b.Erlaubt(ZelleEigene, Recht(k)); got != want {
			t.Errorf("%s = %v, want %v", k, got, want)
		}
	}
}
