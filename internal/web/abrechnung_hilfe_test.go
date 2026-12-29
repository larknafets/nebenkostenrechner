package web

import (
	"slices"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Fragezeichen of Abrechnung and Steuerübersicht (#638).

const hilfeZeitraum = "Grenzt die Abrechnung auf volle Monate des Jahres ein. " +
	"Ein Monat gehört ganz in den Zeitraum, in den die Ablesung seines Abrechnungsmonats fällt, auch bei einem Wechsel mitten im Monat."

func TestAbrechnung_HilfeZumAbweichendenZeitraum(t *testing.T) {
	const label = "Abweichender Zeitraum"
	_, body := getAbrechnung(t, demoMux(t), "", nil)
	if got := hilfen(t, body, label); len(got) != 1 || got[0] != hilfeZeitraum {
		t.Errorf("Hilfe %q = %q, want %q", label, got, hilfeZeitraum)
	}
	// A tap must not reach the checkbox through its label, and the text prints
	// neither open nor closed.
	mustContain(t, body, "(z. B. Wechsel der Mietpartei)</label>\n        <button type=\"button\" class=\"hilfe-knopf\"",
		"@media print { .hilfe-knopf, .hilfe-text { display: none !important; } }")

	// The Steuerübersicht has no Zeitraum, so no help for it.
	if got := hilfen(t, steuerSeite(t, steuerDB2025(t), "2025"), label); got != nil {
		t.Errorf("Steuerübersicht: Hilfe %q = %q, want none", label, got)
	}
}

// One per block: what counts in it, checked against package steuer.
var steuerHilfen = map[string]string{
	"Einnahmen": "Kaltmiete und Nebenkostenabschläge der vermieteten Monate, also der Monate mit Miete oder Abschlag größer 0. " +
		"Dazu jede Einmalzahlung des Jahres, eine Rückzahlung mit Minus. Die Übersicht ändert nichts an Abrechnung und Saldo.",
	"Reparaturen und Instandhaltung": "Die nicht umlegbaren Sonderkosten dieses Steuerjahrs. Jede Sonderkosten-Rechnung zählt im Jahr von „Bezahlt am“, ohne Datum im Jahr ihres Abrechnungsmonats. " +
		"Ob und wie sie zählt, bestimmt die Auswahl „Für die Steuer“ am Eintrag, nicht die Berechnungslogik. Vorgabe ist „Nicht abziehbar“. Was nicht abziehbar ist oder schon in den Fixkosten steht, fehlt in diesem Block. " +
		"Flächenanteil = Wohnfläche der vermieteten Wohnungen / gesamte Wohnfläche. " +
		"„Ganzes Haus“ zählt mit dem Flächenanteil der im Jahr vermieteten Wohnungen, „Wohnung 1“ oder „Wohnung 2“ ganz, wenn die Wohnung in diesem Jahr vermietet ist. Gibt es im Steuerjahr keinen vermieteten Monat, zählen die heute vermieteten Wohnungen.",
	"Umgelegte Kosten": "Direkt zugeordnet: Heizung und Warmwasser, Wasser und Abwasser, Wallbox und weiterberechneter Strom der vermieteten Wohnungen. " +
		"Anteilig: Kostenpositionen mit „In der Abrechnung“ und einem Betrag für die vermieteten Wohnungen, dazu die umlegbaren Sonderkosten. Wie viel davon zählt, bestimmt „Für die Steuer“. " +
		"Verbrauch und Kostenpositionen zählen nur in vermieteten Monaten. " +
		"„Für die Steuer“ bei Kostenpositionen: „Nach Wohnfläche“ ist Monatswert mal Flächenanteil der in diesem Monat vermieteten Wohnungen, „Wie in der Abrechnung“ das, was die vermieteten Wohnungen in der Abrechnung tragen, „Nicht abziehbar“ zählt nicht.",
	"Nicht umgelegte Kosten": "Die übrigen Kostenpositionen der vermieteten Monate: ohne „In der Abrechnung“ oder ohne Betrag für die vermieteten Wohnungen. " +
		"Wie viel davon zählt, bestimmt „Für die Steuer“ in den Stammdaten.",
	"Nicht berücksichtigt": "Zählt in keiner Summe: Kostenpositionen mit „Nicht abziehbar“, Wallbox-Kosten, die keiner Wohnung zugeordnet sind, " +
		"und Sonderkosten, die nicht abziehbar sind, eine nicht vermietete Wohnung betreffen oder schon in den Fixkosten enthalten sind. " +
		"„Schon in den Fixkosten enthalten“ gilt, was auch immer bei „Für die Steuer“ gewählt ist. Wallbox-Kosten ohne Zuordnung stehen hier für die Monate mit mindestens einer vermieteten Wohnung.",
	"Hinweise": "Monate, die du prüfen solltest: ohne Miete und Abschlag, mit Zahlung vor „Mieter:innen seit“ oder ohne Fixkosteneingabe. " +
		"Ein vergangener Monat ohne Fixkosteneingabe steht hier, wenn in ihm eine Mietwohnung vermietet sein müsste: Seine Miete und Kosten fehlen in den Summen. " +
		"Darunter steht, was die Übersicht nicht enthält.",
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
