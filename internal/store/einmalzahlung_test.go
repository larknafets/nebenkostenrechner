package store

import (
	"errors"
	"math"
	"testing"
	"time"
)

func einmalzahlungInput(monat string, ez map[int64]float64) FixkostenInput {
	return FixkostenInput{Monat: monat, Personen: map[int64]float64{1: 1, 2: 1}, Werte: mieteTestWerte(),
		Abschlag: map[int64]float64{2: 100}, Miete: map[int64]float64{2: 750}, Einmalzahlung: ez}
}

// TestEinmalzahlung_SpeichernLadenLoeschen: the amount is stored rounded to
// cents, a missing entry leaves the stored value alone, an entry that rounds
// to 0 deletes it (and creates no row), a negative amount is stored.
func TestEinmalzahlung_SpeichernLadenLoeschen(t *testing.T) {
	db := openTestDB(t)
	id, err := CreateFixkostenEingabe(db, einmalzahlungInput("2027-01-01", map[int64]float64{2: 240.126}))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	laden := func() map[int64]float64 {
		d, err := GetFixkostenEingabeDetails(db, id)
		if err != nil || d == nil {
			t.Fatalf("Details: %v %v", d, err)
		}
		return d.Einmalzahlung
	}
	if got := laden(); len(got) != 1 || got[2] != 240.13 {
		t.Fatalf("nach Create = %v, want 2:240.13", got)
	}

	// No entry in the input: the stored value stays.
	if err := UpdateFixkostenEingabe(db, id, einmalzahlungInput("2027-01-01", nil)); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got := laden(); got[2] != 240.13 {
		t.Errorf("ohne Eintrag = %v, want unverändert 240.13", got)
	}

	// Negative amount (Auszahlung) is stored.
	if err := UpdateFixkostenEingabe(db, id, einmalzahlungInput("2027-01-01", map[int64]float64{2: -50})); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got := laden(); got[2] != -50 {
		t.Errorf("negativ = %v, want -50", got)
	}

	// 0.004 rounds to 0: deletes the stored value, no row stays.
	if err := UpdateFixkostenEingabe(db, id, einmalzahlungInput("2027-01-01", map[int64]float64{2: 0.004})); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got := laden(); len(got) != 0 {
		t.Errorf("nach 0,004 = %v, want leer", got)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM einmalzahlungen`).Scan(&n); err != nil || n != 0 {
		t.Errorf("Zeilen = %d (%v), want 0", n, err)
	}
}

func TestEinmalzahlung_NeueEingabeMitNullLegtKeineZeileAn(t *testing.T) {
	db := openTestDB(t)
	if _, err := CreateFixkostenEingabe(db, einmalzahlungInput("2027-01-01", map[int64]float64{2: 0})); err != nil {
		t.Fatalf("Create: %v", err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM einmalzahlungen`).Scan(&n); err != nil || n != 0 {
		t.Errorf("Zeilen = %d (%v), want 0", n, err)
	}
}

func TestEinmalzahlung_UngueltigerBetragWirdAbgelehnt(t *testing.T) {
	db := openTestDB(t)
	for _, v := range []float64{math.NaN(), math.Inf(1), 1e308, 1000000.01, -1000000.01} {
		_, err := CreateFixkostenEingabe(db, einmalzahlungInput("2027-01-01", map[int64]float64{2: v}))
		var ef *EingabeFehler
		if !errors.As(err, &ef) || ef.Feld != FeldEinmalzahlung || ef.ID != 2 {
			t.Errorf("Betrag %v: err = %v, want EingabeFehler FeldEinmalzahlung für Wohnung 2", v, err)
		}
	}
	if all, _ := AllFixkostenEingabenDetails(db); len(all) != 0 {
		t.Errorf("Eingaben = %d, want 0", len(all))
	}
	// 1.000.000 exactly and a negative amount are fine.
	if _, err := CreateFixkostenEingabe(db, einmalzahlungInput("2027-01-01", map[int64]float64{2: 1000000})); err != nil {
		t.Errorf("1.000.000: %v", err)
	}
}

func TestEinmalzahlung_LoeschenDerEingabeLoeschtMit(t *testing.T) {
	db := openTestDB(t)
	id, err := CreateFixkostenEingabe(db, einmalzahlungInput("2027-01-01", map[int64]float64{2: 10}))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := DeleteFixkostenEingabe(db, id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM einmalzahlungen`).Scan(&n); err != nil || n != 0 {
		t.Errorf("Zeilen = %d (%v), want 0", n, err)
	}
}

// TestWirksameEinmalzahlung is the one rule: a stored Einmalzahlung counts
// only for a rented apartment, the stored value itself stays untouched.
func TestWirksameEinmalzahlung(t *testing.T) {
	db := openTestDB(t)
	id, err := CreateFixkostenEingabe(db, einmalzahlungInput("2027-01-01", map[int64]float64{2: 240}))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	d, _ := GetFixkostenEingabeDetails(db, id)
	apts, _ := Apartments(db)

	if got := WirksameEinmalzahlung(d, apts, nil); got[2] != 240 || len(got) != 1 {
		t.Errorf("vermietet = %v, want 2:240", got)
	}
	if _, err := db.Exec(`UPDATE apartments SET status = ? WHERE id = 2`, StatusEigennutzung); err != nil {
		t.Fatal(err)
	}
	apts, _ = Apartments(db)
	if got := WirksameEinmalzahlung(d, apts, nil); len(got) != 0 {
		t.Errorf("Eigennutzung = %v, want leer", got)
	}
	if d2, _ := GetFixkostenEingabeDetails(db, id); d2.Einmalzahlung[2] != 240 {
		t.Errorf("gespeicherter Wert = %v, want unverändert 240", d2.Einmalzahlung)
	}
}

func TestResetDemoData_SchliesstEinmalzahlungEin(t *testing.T) {
	db := openTestDB(t)
	if _, err := CreateFixkostenEingabe(db, einmalzahlungInput("2027-01-01", map[int64]float64{2: 10})); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := ResetDemoData(db, time.Now()); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM einmalzahlungen`).Scan(&n); err != nil || n != 0 {
		t.Errorf("Zeilen = %d (%v), want 0", n, err)
	}
}
