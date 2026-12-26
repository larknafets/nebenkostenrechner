package calc_test

import (
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
)

func TestReihensumme_SummiertUngerundetUndRundetEinmal(t *testing.T) {
	var r calc.Reihensumme
	if r.Hat {
		t.Fatal("empty sum must not be Hat")
	}
	seg := func(k, v float64) []calc.Segmentsumme {
		return []calc.Segmentsumme{{Farbe: "strom", Label: "Stromkosten", Einheit: "kWh", Kosten: k, Verbrauch: v}}
	}
	r.Add(0.004, seg(0.004, 1.004))
	r.Add(0.004, seg(0.004, 1.004))
	g := r.Gerundet()
	if !g.Hat || g.EUR != 0.01 || g.Segmente[0].Kosten != 0.01 || g.Segmente[0].Verbrauch != 2.01 {
		t.Fatalf("got %+v", g)
	}
	if g.Segmente[0].Label != "Stromkosten" || g.Segmente[0].Einheit != "kWh" {
		t.Fatalf("labels lost: %+v", g)
	}
}

func TestSummeGerundet(t *testing.T) {
	if got := calc.SummeGerundet(1.11, 2.22); got != 3.33 {
		t.Fatalf("got %v", got)
	}
	if got := calc.SummeGerundet(); got != 0 {
		t.Fatalf("got %v", got)
	}
}
