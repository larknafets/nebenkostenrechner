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

// steuerMietzeit is a Mietverhaeltnis of Wohnung 2, bis "" = no end.
func steuerMietzeit(von, bis string) store.Mietverhaeltnis {
	return store.Mietverhaeltnis{ApartmentID: 2, Einzug: von, Auszug: bis}
}

func hinweisDaten(w2Status string, mietzeiten ...store.Mietverhaeltnis) abr.BerechnungsDaten {
	apartments := []store.Apartment{
		{ID: 1, Name: "Wohnung 1", QM: 120, Status: store.StatusEigennutzung},
		{ID: 2, Name: "Wohnung 2", QM: 80, Status: w2Status},
	}
	e := func(monat string, miete, abschlag float64) *store.FixkostenEingabeDetails {
		return &store.FixkostenEingabeDetails{
			Monat:    monat,
			Miete:    map[int64]float64{1: 0, 2: miete},
			Abschlag: map[int64]float64{1: 0, 2: abschlag},
		}
	}
	eingaben := []*store.FixkostenEingabeDetails{
		e("2025-01-01", 500, 0),  // before the Einzug, but rent
		e("2025-02-01", 0, 0),    // before the Einzug, nothing
		e("2025-03-01", 500, 90), // rented
		e("2025-04-01", 0, 0),    // should be rented, nothing paid
		e("2025-05-01", 0, 90),   // Abschlag only: rented
		e("2025-06-01", 0, 0),    // should be rented, nothing paid
		e("2024-12-01", 0, 0),    // other year
	}
	// The first Ablesung ever: Eingaben are needed from October 2024 on.
	erste := []*store.LatestPeriod{{ReadingDate: "2024-09-28", Monat: "2024-09-01"}}
	d := abr.BerechnungsDaten{Pruef: abr.Daten{Apartments: apartments, Eingaben: eingaben, Periods: erste, Mietverhaeltnisse: mietzeiten}}
	d.Kosten = calc.New(calc.Daten{Eingaben: eingaben, Apartments: apartments})
	return d
}

func TestBerechne_Monatshinweise(t *testing.T) {
	hinweis := func(monate ...string) []MonatsHinweis {
		return []MonatsHinweis{{Wohnung: "Wohnung 2", Monate: monate}}
	}
	ungewiss := []MonatsHinweis{{Wohnung: "Wohnung 2", Monate: []string{"Februar 2025", "April 2025", "Juni 2025"}, Ungewiss: true}}
	// Paid are January, March and May, unpaid February, April and June.
	for name, tc := range map[string]struct {
		status           string
		mietzeiten       []store.Mietverhaeltnis
		jahr             int
		ohne, ausserhalb []MonatsHinweis
	}{
		"Einzug im März": {store.StatusVermietet, []store.Mietverhaeltnis{steuerMietzeit("2025-03-01", "")}, 2025,
			hinweis("April 2025", "Juni 2025"), hinweis("Januar 2025")},
		"ohne Mietverhältnisse": {store.StatusVermietet, nil, 2025,
			hinweis("Februar 2025", "April 2025", "Juni 2025"), nil},
		"ohne Mietverhältnisse, heute Eigennutzung": {store.StatusEigennutzung, nil, 2025, ungewiss, nil},
		// A month of a Mietverhaeltnis should be rented, whatever the status today.
		"ausgezogen, heute Eigennutzung": {store.StatusEigennutzung, []store.Mietverhaeltnis{steuerMietzeit("2025-03-01", "2025-06-01")}, 2025,
			hinweis("April 2025", "Juni 2025"), hinweis("Januar 2025")},
		"Leerstand zwischen zwei": {store.StatusVermietet, []store.Mietverhaeltnis{steuerMietzeit("2025-01-01", "2025-01-01"), steuerMietzeit("2025-05-01", "")}, 2025,
			hinweis("Juni 2025"), hinweis("März 2025")},
		"Einzug erst im Jahr danach": {store.StatusVermietet, []store.Mietverhaeltnis{steuerMietzeit("2026-03-01", "")}, 2025,
			nil, hinweis("Januar 2025", "März 2025", "Mai 2025")},
		"nie vermietet": {store.StatusEigennutzung, nil, 2024, nil, nil},
	} {
		u := Berechne(hinweisDaten(tc.status, tc.mietzeiten...), tc.jahr, stichtag)
		if !reflect.DeepEqual(u.OhneMiete, tc.ohne) {
			t.Errorf("%s: OhneMiete = %+v, want %+v", name, u.OhneMiete, tc.ohne)
		}
		if !reflect.DeepEqual(u.Ausserhalb, tc.ausserhalb) {
			t.Errorf("%s: Ausserhalb = %+v, want %+v", name, u.Ausserhalb, tc.ausserhalb)
		}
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
// Ablesung. With Mietverhaeltnisse only their months count.
func TestBerechne_FehlendeMonate(t *testing.T) {
	am := func(tag string) time.Time {
		d, err := time.Parse("2006-01-02", tag)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	rest := []string{"Juli 2025", "August 2025", "September 2025", "Oktober 2025", "November 2025", "Dezember 2025"}
	seit := func(von string) []store.Mietverhaeltnis { return []store.Mietverhaeltnis{steuerMietzeit(von, "")} }
	for name, tc := range map[string]struct {
		status     string
		mietzeiten []store.Mietverhaeltnis
		heute      string
		jahr       int
		want       []string
	}{
		"Jahr vorbei":           {store.StatusVermietet, seit("2025-03-01"), "2026-03-15", 2025, rest},
		"laufendes Jahr":        {store.StatusVermietet, seit("2025-03-01"), "2025-09-10", 2025, rest[:2]},
		"ohne Mietverhältnisse": {store.StatusVermietet, nil, "2025-09-01", 2025, rest[:2]},
		"erstes Jahr":           {store.StatusVermietet, nil, "2025-09-01", 2024, []string{"Oktober 2024", "November 2024"}},
		"Einzug vor Erfassung":  {store.StatusVermietet, seit("2024-08-01"), "2025-09-01", 2024, []string{"Oktober 2024", "November 2024"}},
		"Einzug im ersten Monat": {store.StatusVermietet, seit("2024-09-01"), "2025-09-01", 2024,
			[]string{"September 2024", "Oktober 2024", "November 2024"}},
		"vor der Erfassung":     {store.StatusVermietet, nil, "2025-09-01", 2023, nil},
		"Status seither anders": {store.StatusEigennutzung, nil, "2026-03-15", 2025, rest},
		"neue Mieter:innen":     {store.StatusVermietet, seit("2026-03-01"), "2026-04-01", 2025, nil},
		"Leerstand": {store.StatusVermietet,
			[]store.Mietverhaeltnis{steuerMietzeit("2025-03-01", "2025-08-01"), steuerMietzeit("2025-11-01", "")},
			"2026-03-15", 2025, []string{"Juli 2025", "August 2025", "November 2025", "Dezember 2025"}},
		"ausgezogen, heute Eigennutzung": {store.StatusEigennutzung,
			[]store.Mietverhaeltnis{steuerMietzeit("2025-03-01", "2025-08-01")}, "2026-03-15", 2025, rest[:2]},
		"nie vermietet": {store.StatusEigennutzung, nil, "2026-03-15", 2024, nil},
	} {
		u := Berechne(hinweisDaten(tc.status, tc.mietzeiten...), tc.jahr, am(tc.heute))
		if !reflect.DeepEqual(u.OhneEingabe, tc.want) {
			t.Errorf("%s: OhneEingabe = %v, want %v", name, u.OhneEingabe, tc.want)
		}
	}
}

// Wohnung 1 is rented today without a Mietverhaeltnis and no rent was ever
// recorded for it: it still asks for the Eingaben of January and February.
func TestBerechne_FehlendeMonate_HeuteVermietetOhneMiete(t *testing.T) {
	d := hinweisDaten(store.StatusVermietet, steuerMietzeit("2025-03-01", ""))
	d.Pruef.Apartments[0].Status = store.StatusVermietet
	d.Pruef.Eingaben = d.Pruef.Eingaben[2:] // without January and February

	got := Berechne(d, 2025, time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)).OhneEingabe
	want := []string{"Januar 2025", "Februar 2025", "Juli 2025", "August 2025"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("OhneEingabe = %v, want %v", got, want)
	}
}
