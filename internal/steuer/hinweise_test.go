package steuer

import (
	"reflect"
	"strings"
	"testing"
	"time"

	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

func hinweisDaten(w2Status, mieterSeit string) abr.BerechnungsDaten {
	apartments := []store.Apartment{
		{ID: 1, Name: "Wohnung 1", QM: 120, Status: store.StatusEigennutzung},
		{ID: 2, Name: "Wohnung 2", QM: 80, Status: w2Status, MieterSeit: mieterSeit},
	}
	e := func(monat string, miete, abschlag float64) *store.FixkostenEingabeDetails {
		return &store.FixkostenEingabeDetails{
			Monat:    monat,
			Miete:    map[int64]float64{1: 0, 2: miete},
			Abschlag: map[int64]float64{1: 0, 2: abschlag},
		}
	}
	eingaben := []*store.FixkostenEingabeDetails{
		e("2025-01-01", 500, 0),  // before Mieter seit, but rent
		e("2025-02-01", 0, 0),    // before Mieter seit, nothing: no hint
		e("2025-03-01", 500, 90), // rented
		e("2025-04-01", 0, 0),    // should be rented, nothing paid
		e("2025-05-01", 0, 90),   // Abschlag only: rented
		e("2025-06-01", 0, 0),    // should be rented, nothing paid
		e("2024-12-01", 0, 0),    // other year
	}
	// The first Ablesung ever: Eingaben are needed from October 2024 on.
	erste := []*store.LatestPeriod{{ReadingDate: "2024-09-28", Monat: "2024-09-01"}}
	d := abr.BerechnungsDaten{Pruef: abr.Daten{Apartments: apartments, Eingaben: eingaben, Periods: erste}}
	d.Kosten = calc.New(calc.Daten{Eingaben: eingaben, Apartments: apartments})
	return d
}

func TestBerechne_Monatshinweise(t *testing.T) {
	// Wohnung 2 is rented since March 2025: January has rent before that,
	// April and June are rented months without rent or Abschlag.
	u := Berechne(hinweisDaten(store.StatusVermietet, "2025-03-01"), 2025, stichtag)
	wantOhne := []MonatsHinweis{{Wohnung: "Wohnung 2", Monate: []string{"April 2025", "Juni 2025"}}}
	wantVor := []MonatsHinweis{{Wohnung: "Wohnung 2", Monate: []string{"Januar 2025"}, Seit: "März 2025"}}
	if !reflect.DeepEqual(u.OhneMiete, wantOhne) {
		t.Errorf("OhneMiete = %+v, want %+v", u.OhneMiete, wantOhne)
	}
	if !reflect.DeepEqual(u.VorMieterSeit, wantVor) {
		t.Errorf("VorMieterSeit = %+v, want %+v", u.VorMieterSeit, wantVor)
	}

	// Without "Mieter:innen seit" every recorded month counts: January,
	// March and May are paid, February, April and June are not, nothing is
	// "before".
	u = Berechne(hinweisDaten(store.StatusVermietet, ""), 2025, stichtag)
	wantOhne = []MonatsHinweis{{Wohnung: "Wohnung 2", Monate: []string{"Februar 2025", "April 2025", "Juni 2025"}}}
	if !reflect.DeepEqual(u.OhneMiete, wantOhne) || len(u.VorMieterSeit) != 0 {
		t.Errorf("ohne Einzugsmonat: OhneMiete = %+v, VorMieterSeit = %+v", u.OhneMiete, u.VorMieterSeit)
	}

	// Let in 2025, no longer today: the year's hints stay, without the claim
	// that the apartment should be let.
	u = Berechne(hinweisDaten(store.StatusEigennutzung, "2025-03-01"), 2025, stichtag)
	wantOhne = []MonatsHinweis{{Wohnung: "Wohnung 2", Monate: []string{"April 2025", "Juni 2025"}, Ungewiss: true}}
	if !reflect.DeepEqual(u.OhneMiete, wantOhne) || !reflect.DeepEqual(u.VorMieterSeit, wantVor) {
		t.Errorf("Auszug: OhneMiete = %+v, VorMieterSeit = %+v", u.OhneMiete, u.VorMieterSeit)
	}

	// A later tenancy ("seit" after the year) says nothing about this one.
	u = Berechne(hinweisDaten(store.StatusVermietet, "2026-03-01"), 2025, stichtag)
	wantOhne = []MonatsHinweis{{Wohnung: "Wohnung 2", Monate: []string{"Februar 2025", "April 2025", "Juni 2025"}, Ungewiss: true}}
	if !reflect.DeepEqual(u.OhneMiete, wantOhne) || len(u.VorMieterSeit) != 0 {
		t.Errorf("Mieterwechsel: OhneMiete = %+v, VorMieterSeit = %+v", u.OhneMiete, u.VorMieterSeit)
	}

	// Never let in the year and not today: no hints.
	u = Berechne(hinweisDaten(store.StatusEigennutzung, ""), 2024, stichtag)
	if len(u.OhneMiete) != 0 || len(u.VorMieterSeit) != 0 {
		t.Errorf("nie vermietet: %+v %+v", u.OhneMiete, u.VorMieterSeit)
	}
}

func TestFesteHinweise(t *testing.T) {
	alle := strings.Join(FesteHinweise, "\n")
	for _, want := range []string{"Zählerständen", "Abschreibung", "Schuldzinsen", "Zuschüsse", "Nicht abziehbar", "Steuerberatung"} {
		if !strings.Contains(alle, want) {
			t.Errorf("FesteHinweise enthält %q nicht: %q", want, alle)
		}
	}
}

// A past month without a Fixkosteneingabe is named, the current and later
// months are not. Nothing before October 2024, the month after the first
// Ablesung, also with an earlier "Mieter:innen seit" or without one.
func TestBerechne_FehlendeMonate(t *testing.T) {
	am := func(tag string) time.Time {
		d, err := time.Parse("2006-01-02", tag)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	for name, tc := range map[string]struct {
		status, mieterSeit, heute string
		jahr                      int
		want                      []string
	}{
		"Jahr vorbei":           {store.StatusVermietet, "2025-03-01", "2026-03-15", 2025, []string{"Juli 2025", "August 2025", "September 2025", "Oktober 2025", "November 2025", "Dezember 2025"}},
		"laufendes Jahr":        {store.StatusVermietet, "2025-03-01", "2025-09-10", 2025, []string{"Juli 2025", "August 2025"}},
		"ohne Einzugsmonat":     {store.StatusVermietet, "", "2025-09-01", 2025, []string{"Juli 2025", "August 2025"}},
		"erstes Jahr":           {store.StatusVermietet, "", "2025-09-01", 2024, []string{"Oktober 2024", "November 2024"}},
		"Einzug vor Erfassung":  {store.StatusVermietet, "2024-08-01", "2025-09-01", 2024, []string{"Oktober 2024", "November 2024"}},
		"vor der Erfassung":     {store.StatusVermietet, "", "2025-09-01", 2023, nil},
		"Status seither anders": {store.StatusEigennutzung, "", "2026-03-15", 2025, []string{"Juli 2025", "August 2025", "September 2025", "Oktober 2025", "November 2025", "Dezember 2025"}},
		"neue Mieter:innen":     {store.StatusVermietet, "2026-03-01", "2026-04-01", 2025, []string{"Juli 2025", "August 2025", "September 2025", "Oktober 2025", "November 2025", "Dezember 2025"}},
		"nie vermietet":         {store.StatusEigennutzung, "", "2026-03-15", 2024, nil},
	} {
		u := Berechne(hinweisDaten(tc.status, tc.mieterSeit), tc.jahr, am(tc.heute))
		if !reflect.DeepEqual(u.OhneEingabe, tc.want) {
			t.Errorf("%s: OhneEingabe = %v, want %v", name, u.OhneEingabe, tc.want)
		}
	}
}

// Wohnung 1 is rented today since January 2025 but no rent was ever recorded
// for it: it still asks for the Eingaben of January and February.
func TestBerechne_FehlendeMonate_HeuteVermietetOhneMiete(t *testing.T) {
	d := hinweisDaten(store.StatusVermietet, "2025-03-01")
	d.Pruef.Apartments[0].Status = store.StatusVermietet
	d.Pruef.Apartments[0].MieterSeit = "2025-01-01"
	d.Pruef.Eingaben = d.Pruef.Eingaben[2:] // without January and February

	got := Berechne(d, 2025, time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)).OhneEingabe
	want := []string{"Januar 2025", "Februar 2025", "Juli 2025", "August 2025"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("OhneEingabe = %v, want %v", got, want)
	}
}
