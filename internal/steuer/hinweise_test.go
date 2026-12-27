package steuer

import (
	"reflect"
	"strings"
	"testing"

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
	d := abr.BerechnungsDaten{Pruef: abr.Daten{Apartments: apartments, Eingaben: eingaben}}
	d.Kosten = calc.New(calc.Daten{Eingaben: eingaben, Apartments: apartments})
	return d
}

func TestBerechne_Monatshinweise(t *testing.T) {
	// Wohnung 2 is rented since March 2025: January has rent before that,
	// April and June are rented months without rent or Abschlag.
	u := Berechne(hinweisDaten(store.StatusVermietet, "2025-03-01"), 2025)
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
	u = Berechne(hinweisDaten(store.StatusVermietet, ""), 2025)
	wantOhne = []MonatsHinweis{{Wohnung: "Wohnung 2", Monate: []string{"Februar 2025", "April 2025", "Juni 2025"}}}
	if !reflect.DeepEqual(u.OhneMiete, wantOhne) || len(u.VorMieterSeit) != 0 {
		t.Errorf("ohne Einzugsmonat: OhneMiete = %+v, VorMieterSeit = %+v", u.OhneMiete, u.VorMieterSeit)
	}

	// An apartment in Eigennutzung gets no month hints.
	u = Berechne(hinweisDaten(store.StatusEigennutzung, "2025-03-01"), 2025)
	if len(u.OhneMiete) != 0 || len(u.VorMieterSeit) != 0 {
		t.Errorf("Eigennutzung: %+v %+v", u.OhneMiete, u.VorMieterSeit)
	}
}

func TestFesteHinweise(t *testing.T) {
	alle := strings.Join(FesteHinweise, "\n")
	for _, want := range []string{"Zählerständen", "Abschreibung", "Schuldzinsen", "Zuschüsse", "nicht abziehbar", "Steuerberatung"} {
		if !strings.Contains(alle, want) {
			t.Errorf("FesteHinweise enthält %q nicht: %q", want, alle)
		}
	}
}
