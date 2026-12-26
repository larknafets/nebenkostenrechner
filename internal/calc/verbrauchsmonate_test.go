package calc

import "testing"

func TestVerbrauchsmonate(t *testing.T) {
	kosten := []MonatsKosten{
		{Monat: "2026-02-01", Kosten: kostenW1(10, 3, 2, 4, 6)},
		{Monat: "2026-01-01", Kosten: kostenW1(20, 4, 1, 0, 0)},
		{Monat: "2026-02-01", Kosten: kostenW1(5, 1, 1, 0, 0)}, // second Ablesung of the month
		{Monat: "2025-12-01", Kosten: kostenW1(1.004, 0, 0, 0, 0)},
	}

	t.Run("je Monat die Posten, ältester Monat zuerst, Ablesungen eines Monats summiert", func(t *testing.T) {
		m := Verbrauchsmonate(1, kosten)
		if len(m) != 3 || m[0].Monat != "2025-12-01" || m[1].Monat != "2026-01-01" || m[2].Monat != "2026-02-01" {
			t.Fatalf("Monate = %+v", m)
		}
		feb := m[2]
		if feb.Heizung != 15 || feb.Wasser != 7 || feb.Wallbox != 4 || feb.PVGutschrift != 6 || !feb.HatStrom {
			t.Errorf("Februar = %+v, want Heizung 15, Wasser 7, Wallbox 4, PV-Gutschrift 6", feb)
		}
	})

	t.Run("Verbrauch des Monats: Posten ungerundet summiert, dann auf den Cent gerundet", func(t *testing.T) {
		m := Verbrauchsmonate(1, []MonatsKosten{{Monat: "2026-01-01", Kosten: kostenW1(0.004, 0.004, 0, 0.003, 9)}})
		if got := m[0].Verbrauch(); got != 0.01 {
			t.Errorf("Verbrauch = %v, want 0,01 (die Gutschrift zählt nicht)", got)
		}
	})

	t.Run("Summe über einen Zeitraum, je Posten auf den Cent gerundet", func(t *testing.T) {
		m := Verbrauchsmonate(1, kosten)
		s := SummeVerbrauch(m, func(monat string) bool { return monat >= "2026-01-01" })
		if s.Heizung != 35 || s.Wasser != 12 || s.Wallbox != 4 || s.Strom != 0 || s.PVGutschrift != 6 {
			t.Errorf("Summe 2026 = %+v", s)
		}
		if s.Verbrauch != 51 {
			t.Errorf("Verbrauch = %v, want 51", s.Verbrauch)
		}
		alle := SummeVerbrauch(m, func(string) bool { return true })
		if alle.Heizung != 36 {
			t.Errorf("Heizung gesamt = %v, want 36 (36,004 auf den Cent gerundet)", alle.Heizung)
		}
	})

	t.Run("PV-Gutschrift vorhanden, auch wenn sie auf 0 rundet", func(t *testing.T) {
		alle := func(string) bool { return true }
		s := SummeVerbrauch(Verbrauchsmonate(1, []MonatsKosten{{Monat: "2026-01-01", Kosten: kostenW1(0, 0, 0, 0, 0.004)}}), alle)
		if !s.HatPVGutschrift || s.PVGutschrift != 0 {
			t.Errorf("Summe = %+v, want HatPVGutschrift bei 0,004 (gerundet 0)", s)
		}
		s = SummeVerbrauch(Verbrauchsmonate(1, []MonatsKosten{{Monat: "2026-01-01", Kosten: kostenW1(5, 0, 0, 0, 0)}}), alle)
		if s.HatPVGutschrift {
			t.Errorf("Summe = %+v, want keine PV-Gutschrift", s)
		}
	})
}
