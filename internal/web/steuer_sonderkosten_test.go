package web

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #597: Sonderkosten in the Steuerübersicht, through the HTTP seam.
// Wohnung 2 (80 of 200 m2) is the only Mietwohnung of 2025, Anteil 40 %.

func steuerSonderkosten(t *testing.T, eintraege ...store.Sonderkosten) string {
	t.Helper()
	db := steuerDB2025(t)
	for _, s := range eintraege {
		if _, err := store.CreateSonderkosten(db, s); err != nil {
			t.Fatalf("CreateSonderkosten %s: %v", s.Betreff, err)
		}
	}
	return text(between(steuerSeite(t, db, "2025"), `<div class="panel abrechnung"`, "</html>"))
}

func TestSteuerSonderkosten_AuswahlwerteUndJahr(t *testing.T) {
	seite := steuerSonderkosten(t,
		// Ganzes Haus 40 %, Wohnung 2 (rented) 100 %, Wohnung 1 (not rented) not deductible.
		store.Sonderkosten{Monat: "2025-09-01", Betreff: "Pumpe", Art: store.ArtReparatur, Betrag: 1000, Objekt: store.ObjektHaus, BezahltAm: "2025-09-10", Steuer: store.ObjektHaus},
		store.Sonderkosten{Monat: "2025-10-01", Betreff: "Hahn", Art: store.ArtReparatur, Betrag: 600, Objekt: store.ObjektWohnung2, Steuer: store.ObjektWohnung2},
		store.Sonderkosten{Monat: "2025-10-01", Betreff: "Fenster", Art: store.ArtWartung, Betrag: 300, Objekt: store.ObjektWohnung1, Steuer: store.ObjektWohnung1},
		// The tax choice counts, not the Objekt: Ganzes Haus with Objekt Wohnung 1.
		store.Sonderkosten{Monat: "2025-11-01", Betreff: "Dach", Art: store.ArtReparatur, Betrag: 500, Objekt: store.ObjektWohnung1, Steuer: store.ObjektHaus},
		// Rented Wohnung: 100 % also with Objekt Ganzes Haus.
		store.Sonderkosten{Monat: "2025-11-01", Betreff: "Tür", Art: store.ArtSonstiges, Betrag: 250, Objekt: store.ObjektHaus, Steuer: store.ObjektWohnung2},
		// Not deductible, so stored for an entry of a Mieter:in.
		store.Sonderkosten{Monat: "2025-11-01", Betreff: "Zaun Mieter", Art: store.ArtSonstiges, Betrag: 77, Objekt: store.ObjektHaus, Steuer: store.SonderkostenSteuerNichtAbziehbar},
		// Without a choice the Vorgabe "Nicht abziehbar" applies.
		store.Sonderkosten{Monat: "2025-11-01", Betreff: "Ohne Auswahl", Art: store.ArtReparatur, Betrag: 33, Objekt: store.ObjektHaus},
		// Before the first rented month (July): counts with the Anteil of the year.
		store.Sonderkosten{Monat: "2025-03-01", Betreff: "Vorab", Art: store.ArtReparatur, Betrag: 100, Objekt: store.ObjektHaus, Steuer: store.ObjektHaus},
		// The payment date decides the year: month 2026, paid 2025.
		store.Sonderkosten{Monat: "2026-01-01", Betreff: "Spät abgerechnet", Art: store.ArtReparatur, Betrag: 90, Objekt: store.ObjektHaus, BezahltAm: "2025-12-28", Steuer: store.ObjektWohnung2},
		// And the other way round: month 2025, paid 2026, not in 2025.
		store.Sonderkosten{Monat: "2025-12-01", Betreff: "Erst 2026 bezahlt", Art: store.ArtReparatur, Betrag: 55, Objekt: store.ObjektHaus, BezahltAm: "2026-01-05", Steuer: store.ObjektHaus},
		// Umlegbar: on its own under Umgelegte Kosten, 40 % of 300.
		store.Sonderkosten{Monat: "2025-10-01", Betreff: "Umlage Rohr", Art: store.ArtReparatur, Betrag: 300, Objekt: store.ObjektHaus, Umlegbar: true, Logik: store.LogikWohneinheit, Steuer: store.ObjektHaus},
	)
	rep := between(seite, "Reparaturen und Instandhaltung", "Umgelegte Kosten")
	for _, want := range []string{
		"10.09.2025 Reparatur: Pumpe 1.000,00 € 40 % 400,00 €",
		"Reparatur: Hahn 600,00 € 100 % 600,00 €",
		"Reparatur: Dach 500,00 € 40 % 200,00 €",
		"Sonstiges: Tür 250,00 € 100 % 250,00 €",
		"Reparatur: Vorab 100,00 € 40 % 40,00 €",
		"28.12.2025 Reparatur: Spät abgerechnet 90,00 € 100 % 90,00 €",
		// 400 + 600 + 200 + 250 + 40 + 90
		"Summe Reparaturen und Instandhaltung 1.580,00 €",
	} {
		if !strings.Contains(rep, want) {
			t.Errorf("Reparaturen enthält nicht %q\n%s", want, rep)
		}
	}
	for _, not := range []string{"Fenster", "Zaun Mieter", "Ohne Auswahl", "Erst 2026 bezahlt", "Umlage Rohr"} {
		if strings.Contains(rep, not) {
			t.Errorf("Reparaturen enthält %q", not)
		}
	}
	umg := between(seite, "Umgelegte Kosten", "Nicht umgelegte Kosten")
	if !strings.Contains(umg, "Umlage Rohr") || !strings.Contains(umg, "120,00 €") {
		t.Errorf("Umgelegte Kosten ohne Umlage Rohr zu 120,00 €\n%s", umg)
	}
	nb := between(seite[strings.LastIndex(seite, "Nicht berücksichtigt"):], "Nicht berücksichtigt", "(function")
	if !strings.Contains(nb, "Fenster") {
		t.Errorf("Nicht berücksichtigt ohne Fenster (Wohnung 1 keine Mietwohnung)\n%s", nb)
	}
	if !strings.Contains(nb, "Ohne Auswahl") {
		t.Errorf("Nicht berücksichtigt ohne Ohne Auswahl\n%s", nb)
	}
	if !strings.Contains(nb, "Zaun Mieter") || !strings.Contains(nb, "Nicht abziehbar") {
		t.Errorf("Nicht berücksichtigt ohne Zaun Mieter\n%s", nb)
	}

	// Reihenfolge und Gesamtzeile: Summe der Blöcke, ohne Einnahmen minus Kosten.
	sum := func(titel string) float64 {
		m := regexp.MustCompile(`Summe ` + titel + ` (-?[\d.]+,\d\d) €`).FindStringSubmatch(seite)
		if m == nil {
			t.Fatalf("Summe %s fehlt", titel)
		}
		v, _ := strconv.ParseFloat(strings.ReplaceAll(strings.ReplaceAll(m[1], ".", ""), ",", "."), 64)
		return v
	}
	gesamt := sum("Reparaturen und Instandhaltung") + sum("Umgelegte Kosten") + sum("Nicht umgelegte Kosten")
	m := regexp.MustCompile(`abziehbare Kosten gesamt (-?[\d.]+,\d\d) €`).FindStringSubmatch(seite)
	if m == nil {
		t.Fatalf("Zeile abziehbare Kosten gesamt fehlt\n%s", seite)
	}
	got, _ := strconv.ParseFloat(strings.ReplaceAll(strings.ReplaceAll(m[1], ".", ""), ",", "."), 64)
	if d := got - gesamt; d > 0.001 || d < -0.001 {
		t.Errorf("abziehbare Kosten gesamt = %v, want %v", got, gesamt)
	}
	last := -1
	for _, h := range []string{"Summe Einnahmen", "Reparaturen und Instandhaltung", "Umgelegte Kosten", "Nicht umgelegte Kosten", "abziehbare Kosten gesamt", "Nicht berücksichtigt"} {
		i := strings.Index(seite, h)
		if i < last {
			t.Errorf("%q steht an falscher Stelle", h)
		}
		last = i
	}
}

func TestSteuerSonderkosten_JahresauswahlNachBezahltAm(t *testing.T) {
	db := steuerDB2025(t)
	if _, err := store.CreateSonderkosten(db, store.Sonderkosten{Monat: "2025-12-01", Betreff: "Erst 2026 bezahlt", Art: store.ArtReparatur, Betrag: 55, Objekt: store.ObjektHaus, BezahltAm: "2026-01-05"}); err != nil {
		t.Fatal(err)
	}
	body := steuerSeite(t, db, "2026")
	if !strings.Contains(text(body), "Steuerübersicht 2026") {
		t.Errorf("Jahr 2026 fehlt in der Auswahl")
	}
}
