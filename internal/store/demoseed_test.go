package store

import (
	"testing"
	"time"
)

func TestSeedDemoData(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC)

	if err := SeedDemoData(db, now); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}

	periods, err := AllPeriods(db)
	if err != nil {
		t.Fatalf("AllPeriods: %v", err)
	}
	if len(periods) != 39 {
		t.Fatalf("got %d periods, want 39", len(periods))
	}

	eingaben, err := AllFixkostenEingaben(db)
	if err != nil {
		t.Fatalf("AllFixkostenEingaben: %v", err)
	}
	if len(eingaben) != 39 {
		t.Fatalf("got %d fixkosten eingaben, want 39", len(eingaben))
	}

	// Newest Monat = now's Monat, oldest = 38 months earlier.
	newest, oldest := periods[0], periods[len(periods)-1]
	if want := "2026-03-01"; newest.Monat != want {
		t.Errorf("newest period Monat = %q, want %q", newest.Monat, want)
	}
	if want := "2023-01-01"; oldest.Monat != want {
		t.Errorf("oldest period Monat = %q, want %q", oldest.Monat, want)
	}

	// Stammdaten was set (not the 0 default of a fresh install).
	apartments, err := Apartments(db)
	if err != nil {
		t.Fatalf("Apartments: %v", err)
	}
	for _, a := range apartments {
		if a.QM == 0 || a.FlurstueckGroesse == 0 {
			t.Errorf("apartment %d QM/FlurstueckGroesse still 0", a.ID)
		}
	}

	// Seasonality: waerme_wohnung1 growth in summer (June) is effectively 0,
	// in winter (January) clearly greater than 0.
	var summerDelta, winterDelta float64
	for i := 1; i < len(periods); i++ {
		older, err := GetPeriodDetails(db, periods[i].ID)
		if err != nil {
			t.Fatalf("GetPeriodDetails: %v", err)
		}
		newer, err := GetPeriodDetails(db, periods[i-1].ID)
		if err != nil {
			t.Fatalf("GetPeriodDetails: %v", err)
		}
		delta := newer.Readings["waerme_wohnung1"] - older.Readings["waerme_wohnung1"]
		month, err := time.Parse("2006-01-02", newer.Monat)
		if err != nil {
			t.Fatalf("parse Monat %q: %v", newer.Monat, err)
		}
		switch month.Month() {
		case time.June, time.July, time.August:
			summerDelta = delta
		case time.January:
			winterDelta = delta
		}
	}
	if summerDelta != 0 {
		t.Errorf("waerme_wohnung1 Sommer-Delta = %v, want 0 (keine Heizung im Sommer)", summerDelta)
	}
	if winterDelta <= 1.0 {
		t.Errorf("waerme_wohnung1 Winter-Delta = %v, want > 1.0 (Heizsaison)", winterDelta)
	}
}

// The reset of the demo includes the rows of the Berechtigungsmatrix: a
// matrix changed in the demo is the Standard-Matrix again (#549).
func TestResetDemoData_SetztDieMatrixZurueck(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC)
	if err := SeedDemoData(db, now); err != nil {
		t.Fatal(err)
	}
	b := DefaultBerechtigungen()
	b[ZelleFremde][RechtWohnung2] = true
	b[ZelleEigene][RechtWohnung1] = false
	if err := SaveStammdaten(db, StammdatenSave{HeizungWaermeGewichtung: 0.7, Berechtigungen: b}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES ('wohnung2', 'mieter', 0)`); err != nil {
		t.Fatal(err)
	}
	if err := ResetDemoData(db, now); err != nil {
		t.Fatalf("ResetDemoData: %v", err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM berechtigungen`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d Matrix-Zeilen nach dem Zurücksetzen (%v), want 0", n, err)
	}
	got, err := GetBerechtigungen(db)
	if err != nil {
		t.Fatal(err)
	}
	if got.Erlaubt(ZelleFremde, RechtWohnung2) || !got.Erlaubt(ZelleEigene, RechtWohnung1) {
		t.Error("die Matrix ist nach dem Zurücksetzen nicht die Standard-Matrix")
	}
}

// TestResetDemoData covers Issue #121: a repeated demo login must fully
// discard changes from a previous demo session and show exactly the fresh
// 39-month starting state again, with the newest month at the current
// calendar month, not at a frozen historical date.
func TestResetDemoData(t *testing.T) {
	db := openTestDB(t)
	firstRun := time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC)
	if err := SeedDemoData(db, firstRun); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}

	// Simulates a change made in demo mode that the reset must discard.
	readings := make(map[string]float64, len(MeterKeys))
	for _, key := range MeterKeys {
		readings[key] = 0
	}
	if _, err := CreatePeriod(db, PeriodInput{
		ReadingDate: "2099-01-01",
		Monat:       "2099-01-01",
		Readings:    readings,
	}); err != nil {
		t.Fatalf("CreatePeriod (simulierte Demo-Änderung): %v", err)
	}
	if _, err := CreateFixkostenEingabe(db, FixkostenInput{
		Monat:    "2099-01-01",
		Personen: map[int64]float64{1: 2, 2: 2},
		Werte:    map[int64]FixkostenPositionWert{},
		Abschlag: map[int64]float64{1: 0, 2: 0},
	}); err != nil {
		t.Fatalf("CreateFixkostenEingabe (simulierte Demo-Änderung): %v", err)
	}

	secondRun := time.Date(2026, time.April, 20, 0, 0, 0, 0, time.UTC)
	if err := ResetDemoData(db, secondRun); err != nil {
		t.Fatalf("ResetDemoData: %v", err)
	}

	periods, err := AllPeriods(db)
	if err != nil {
		t.Fatalf("AllPeriods: %v", err)
	}
	if len(periods) != 39 {
		t.Fatalf("got %d periods after reset, want 39", len(periods))
	}
	for _, p := range periods {
		if p.Monat == "2099-01-01" {
			t.Error("Reset hat die simulierte Demo-Änderung nicht verworfen (2099-01-01 noch vorhanden)")
		}
	}
	if want := "2026-04-01"; periods[0].Monat != want {
		t.Errorf("neuester Monat nach Reset = %q, want %q (aktueller Kalendermonat von secondRun)", periods[0].Monat, want)
	}

	eingaben, err := AllFixkostenEingaben(db)
	if err != nil {
		t.Fatalf("AllFixkostenEingaben: %v", err)
	}
	if len(eingaben) != 39 {
		t.Fatalf("got %d fixkosten eingaben after reset, want 39", len(eingaben))
	}
	for _, e := range eingaben {
		if e.Monat == "2099-01-01" {
			t.Error("Reset hat die simulierte Fixkosten-Demo-Änderung nicht verworfen (2099-01-01 noch vorhanden)")
		}
	}
}

// The demo shows two Wallbox-Zuordnungen (#616): the month of now is
// "getrennt", so the current year has a cost without assignment, every month
// before it "je Wohnung eine".
func TestSeedDemoData_WallboxZuordnung(t *testing.T) {
	db := openTestDB(t)
	if err := SeedDemoData(db, time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	eingaben, err := AllFixkostenEingabenDetails(db)
	if err != nil {
		t.Fatalf("AllFixkostenEingabenDetails: %v", err)
	}
	for _, e := range eingaben {
		want := WallboxJeWohnung
		if e.Monat == "2026-01-01" {
			want = WallboxGetrennt
		}
		if e.WallboxZuordnung != want {
			t.Errorf("Monat %s: Zuordnung = %q, want %q", e.Monat, e.WallboxZuordnung, want)
		}
	}
}

// The demo shows a change of the PV order within a year (#623): from July of
// the previous year on the heat pump comes first, whatever month now is.
func TestSeedDemoData_PVReihenfolgeWechsel(t *testing.T) {
	for _, now := range []time.Time{
		time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC),
		time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC),
	} {
		db := openTestDB(t)
		if err := SeedDemoData(db, now); err != nil {
			t.Fatalf("SeedDemoData: %v", err)
		}
		eingaben, err := AllFixkostenEingabenDetails(db)
		if err != nil {
			t.Fatalf("AllFixkostenEingabenDetails: %v", err)
		}
		for _, e := range eingaben {
			want := PVReihenfolgeStandard
			if e.Monat >= "2025-07-01" {
				want = "waermepumpe|wohnung2|wallboxen"
			}
			if e.PVReihenfolge != want {
				t.Errorf("now %s, Monat %s: PVReihenfolge = %q, want %q", now.Format("2006-01"), e.Monat, e.PVReihenfolge, want)
			}
		}
	}
}
