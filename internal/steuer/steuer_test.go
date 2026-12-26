package steuer

import (
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

func TestMonatsAnteil(t *testing.T) {
	apartments := []store.Apartment{{ID: 1, QM: 120}, {ID: 2, QM: 80}}
	e := func(miete, abschlag map[int64]float64) *store.FixkostenEingabeDetails {
		return &store.FixkostenEingabeDetails{Miete: miete, Abschlag: abschlag}
	}
	for name, tc := range map[string]struct {
		eingabe *store.FixkostenEingabeDetails
		want    float64
	}{
		"nur Wohnung 2 (Miete)":  {e(map[int64]float64{2: 500}, nil), 0.4},
		"nur Abschlag, mietfrei": {e(map[int64]float64{2: 0}, map[int64]float64{2: 90}), 0.4},
		"beide Wohnungen":        {e(map[int64]float64{1: 700, 2: 500}, nil), 1},
		"Miete und Abschlag 0":   {e(map[int64]float64{2: 0}, map[int64]float64{2: 0}), 0},
		"nur Wohnung 1":          {e(nil, map[int64]float64{1: 10}), 0.6},
		"nichts gespeichert":     {e(nil, nil), 0},
	} {
		if got := MonatsAnteil(tc.eingabe, apartments); got < tc.want-1e-9 || got > tc.want+1e-9 {
			t.Errorf("%s: MonatsAnteil = %v, want %v", name, got, tc.want)
		}
	}
	if got := Anteil([]store.Apartment{{ID: 1}, {ID: 2}}, map[int64]bool{1: true}); got != 0 {
		t.Errorf("Anteil ohne Wohnfläche = %v, want 0", got)
	}
}
