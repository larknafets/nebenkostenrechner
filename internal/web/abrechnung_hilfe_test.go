package web

import (
	"slices"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Fragezeichen of Abrechnung and Steuerübersicht (#638).

const hilfeZeitraum = "Grenzt die Abrechnung auf volle Monate des Jahres ein. " +
	"Auch bei einem Wechsel mitten im Monat wird kein Monat geteilt. Bei Vermietung bleibt die Abrechnung innerhalb des gewählten Mietverhältnisses."

func TestAbrechnung_HilfeZumAbweichendenZeitraum(t *testing.T) {
	const label = "Abweichender Zeitraum"
	_, body := getAbrechnung(t, demoMux(t), "", nil)
	if got := hilfen(t, body, label); len(got) != 1 || got[0] != hilfeZeitraum {
		t.Errorf("Hilfe %q = %q, want %q", label, got, hilfeZeitraum)
	}
	// A tap must not reach the checkbox through its label, and the text prints
	// neither open nor closed.
	mustContain(t, body, "Abweichender Zeitraum</label>\n        <button type=\"button\" class=\"hilfe-knopf\"",
		"@media print { .hilfe-knopf, .hilfe-text { display: none !important; } }")

	// The Steuerübersicht has no Zeitraum, so no help for it.
	if got := hilfen(t, steuerSeite(t, steuerDB2025(t), "2025"), label); got != nil {
		t.Errorf("Steuerübersicht: Hilfe %q = %q, want none", label, got)
	}
}

// One per block: what counts in it, checked against package steuer.
var steuerHilfen = map[string]string{
	"Einnahmen": "Kaltmiete und Nebenkostenabschläge der vermieteten Monate, also der Monate mit Miete oder Abschlag größer 0. " +
		"Dazu jede Einmalzahlung des Jahres, eine Rückzahlung mit Minus.",
	"Reparaturen und Instandhaltung": "Die abziehbaren, nicht umlegbaren Sonderkosten dieses Steuerjahrs. Jede Sonderkosten-Rechnung zählt im Jahr von „Bezahlt am“, ohne Datum im Jahr ihres Abrechnungsmonats. " +
		"Ob und wie sie zählt, bestimmt die Auswahl „Für die Steuer“ am Eintrag, nicht die Berechnungslogik. " +
		"„Ganzes Haus“ zählt mit dem Flächenanteil der im Jahr vermieteten Wohnungen, „Wohnung 1“ oder „Wohnung 2“ ganz, wenn die Wohnung in diesem Jahr vermietet ist. Gibt es im Steuerjahr keinen vermieteten Monat, zählen die heute vermieteten Wohnungen.",
	"Umgelegte Kosten": "Direkt zugeordnet: Heizung und Warmwasser, Wasser und Abwasser, Wallbox und weiterberechneter Strom der vermieteten Wohnungen. " +
		"Anteilig: Kostenpositionen mit „In der Abrechnung“ und einem Betrag für die vermieteten Wohnungen, dazu die umlegbaren Sonderkosten. Wie viel davon zählt, bestimmt „Für die Steuer“. " +
		"Verbrauch und Kostenpositionen zählen nur in vermieteten Monaten.",
	"Nicht umgelegte Kosten": "Die übrigen Kostenpositionen der vermieteten Monate: ohne „In der Abrechnung“ oder ohne Betrag für die vermieteten Wohnungen. " +
		"Wie viel davon zählt, bestimmt „Für die Steuer“ in den Stammdaten.",
	"Nicht berücksichtigt": "Zählt in keiner Summe, der Grund steht in jeder Zeile. " +
		"Wallbox-Kosten ohne Zuordnung stammen aus Monaten mit mindestens einer vermieteten Wohnung.",
	"Hinweise": "Monate, die du prüfen solltest: ohne Miete und Abschlag, ohne Fixkosteneingabe oder mit Miete oder Abschlag außerhalb eines Mietverhältnisses. Leerstand zählt nicht als fehlende Miete.",
}

// steuerHilfenNur checks that the page has exactly the help of the blocks in
// sichtbar, each with its text.
func steuerHilfenNur(t *testing.T, body string, sichtbar ...string) {
	t.Helper()
	for label, want := range steuerHilfen {
		got := hilfen(t, body, label)
		if !slices.Contains(sichtbar, label) {
			if got != nil {
				t.Errorf("Hilfe %q = %q, want none", label, got)
			}
		} else if len(got) != 1 || got[0] != want {
			t.Errorf("Hilfe %q = %q, want %q", label, got, want)
		}
	}
}

func TestSteuerUebersicht_HilfeJeBlock(t *testing.T) {
	body := steuerSeite(t, steuerDB2025(t), "2025")
	steuerHilfenNur(t, body, "Einnahmen", "Reparaturen und Instandhaltung", "Umgelegte Kosten",
		"Nicht umgelegte Kosten", "Nicht berücksichtigt", "Hinweise")
}

// No block, no help for it.
func TestSteuerUebersicht_HilfeNurMitDemBlock(t *testing.T) {
	// A month without any cost leaves "Nicht berücksichtigt" out.
	ohne := steuerDB(t)
	steuerMonat(t, ohne, "2025-03-01", 500, 100, 0)
	if _, err := ohne.Exec(`UPDATE kostenpositionen SET steuer = ?`, store.SteuerWohnflaeche); err != nil {
		t.Fatalf("steuer: %v", err)
	}
	body := steuerSeite(t, ohne, "2025")
	mustNotContain(t, body, "<h3>Nicht berücksichtigt")
	steuerHilfenNur(t, body, "Einnahmen", "Reparaturen und Instandhaltung", "Umgelegte Kosten", "Nicht umgelegte Kosten", "Hinweise")

	// A Hinweis in place of the numbers leaves the Hinweise only.
	leer := steuerDB2025(t)
	if _, err := leer.Exec(`UPDATE apartments SET qm = 0 WHERE id = 1`); err != nil {
		t.Fatalf("qm: %v", err)
	}
	steuerHilfenNur(t, steuerSeite(t, leer, "2025"), "Hinweise")

	// The Nebenkostenabrechnung has none of the blocks.
	_, abrechnung := getAbrechnung(t, demoMux(t), "", nil)
	steuerHilfenNur(t, abrechnung)

	// A Mieter:in does not see the Steuerübersicht, so no help either.
	db := steuerDB2025(t)
	t.Setenv("VERMIETER_PASSWORD", "geheim")
	t.Setenv("MIETER_WOHNUNG2_PASSWORD", "mieter")
	mux := NewMux(db, openTestDB(t), "", "")
	w := getMitCookies(t, mux, "/abrechnung"+steuerAnfrage+"2025", loginCookies(t, mux, "mieter_wohnung2", "mieter"))
	steuerHilfenNur(t, w.Body.String())
}

// The help of the Anschreiben only stands where there is one.
func TestAbrechnung_HilfeZumAnschreiben(t *testing.T) {
	const label, want = "Mit Anschreiben", "Die erste Seite ist das Anschreiben für ein DIN-lang-Kuvert mit Fenster. Bei 100 % drucken, sonst liegt die Anschrift nicht im Fenster. " +
		"Anrede und Vornamen stehen in den Stammdaten beim Mietverhältnis, Telefon und E-Mail bei den Vermieter:innen. " +
		"Ein Guthaben wird mit ganzen Monaten des Abschlags verrechnet, der Zahlungsplan steht dann im Anhang. " +
		"Die Bitte um Überweisung, die Verrechnung und ein neuer Abschlag stehen nur im zuletzt abgeschlossenen Jahr."
	mux := demoMux(t)
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
	if got := hilfen(t, body, label); len(got) != 1 || got[0] != want {
		t.Errorf("Hilfe %q = %q, want %q", label, got, want)
	}
	_, intern := getAbrechnung(t, mux, "?jahr=2025&wohnung=1", nil)
	if got := hilfen(t, intern, label); got != nil {
		t.Errorf("interne Übersicht: Hilfe %q = %q, want none", label, got)
	}
}
