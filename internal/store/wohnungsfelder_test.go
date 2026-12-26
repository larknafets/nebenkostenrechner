package store

import (
	"errors"
	"slices"
	"testing"
)

func TestWohnungsfelderBeschreibung(t *testing.T) {
	var spalten []string
	for _, w := range Wohnungsfelder {
		spalten = append(spalten, w.Spalte)
	}
	if want := []string{"personen", "abschlag", "miete", "einmalzahlung"}; !slices.Equal(spalten, want) {
		t.Fatalf("Spalten = %v, want %v", spalten, want)
	}
	leer := map[string]Leerregel{
		"personen": LeerPflicht, "abschlag": LeerNichtErfasst, "miete": LeerNichtErfasst,
		"einmalzahlung": LeerFehltBehaeltLeerLoescht,
	}
	for _, w := range Wohnungsfelder {
		if w.Leer != leer[w.Spalte] {
			t.Errorf("%s: Leer = %v, want %v", w.Spalte, w.Leer, leer[w.Spalte])
		}
	}
}

func TestValidateErsteVerletzungReihenfolge(t *testing.T) {
	// Personen come before the prices, then Abschlag, Miete, Einmalzahlung.
	bad := -1.0
	in := FixkostenInput{
		Monat:         "2026-01-01",
		Personen:      map[int64]float64{1: 2, 2: bad},
		Abschlag:      map[int64]float64{1: MaxBetrag + 1},
		Miete:         map[int64]float64{1: MaxBetrag + 1},
		Einmalzahlung: map[int64]float64{1: MaxBetrag + 1},
		Strompreis:    &bad,
	}
	for _, step := range []struct {
		feld Feldart
		id   int64
		fix  func()
	}{
		{FeldPersonen, 2, func() { in.Personen[2] = 1 }},
		{FeldStrompreis, 0, func() { in.Strompreis = nil }},
		{FeldAbschlag, 1, func() { in.Abschlag[1] = 0 }},
		{FeldMiete, 1, func() { in.Miete[1] = 0 }},
		{FeldEinmalzahlung, 1, func() { in.Einmalzahlung[1] = 0 }},
	} {
		var ef *EingabeFehler
		if err := in.Validate(); !errors.As(err, &ef) || ef.Feld != step.feld || ef.ID != step.id {
			t.Fatalf("Validate = %v, want Feld %d ID %d", err, step.feld, step.id)
		}
		step.fix()
	}
	if err := in.Validate(); err != nil {
		t.Fatalf("Validate = %v, want nil", err)
	}
}
