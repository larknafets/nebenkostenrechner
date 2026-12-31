package web

import (
	"slices"
	"strings"
	"testing"
)

// The Fragezeichen of the Stammdaten (#635).

func TestStammdaten_Hilfen(t *testing.T) {
	mux, _, cookies := vermieterDemo(t)
	body := seite(t, mux, cookies, "/stammdaten")
	for label, want := range map[string]string{
		"Wohnungsstatus": "Vermietung: mit Nebenkostenabschlag, Miete, Einmalzahlung und Guthaben oder Nachzahlung auf der Jahreskarte. " +
			"Eigennutzung: ohne diese, statt der Abrechnung eine interne Übersicht. " +
			"Die Monate eines Mietverhältnisses zählen auch bei Eigennutzung als vermietet. " +
			"Die Aufteilung der Kosten bleibt gleich.",
		"Heizung/Warmwasser-Gewichtung": "Teilt die Stromkosten der Wärmepumpe (Heizung und Warmwasser) auf die beiden Wohnungen auf. " +
			"Die erste Zahl ist der Anteil, der nach den Wärmemengenzählern verteilt wird, die zweite der Anteil nach der Wohnungsgröße.",
		"Stromverbrauch weiterberechnen": "Gilt für eine vermietete Wohnung: ohne Häkchen steht ihr Strom nicht in der Abrechnung und zählt auch auf dem Dashboard nicht. " +
			"Bei Eigennutzung steht der Strom immer in der Abrechnung.",
		"In der Abrechnung": "Nur angehakte Kostenpositionen stehen in der Jahresabrechnung und zählen in ihrem Ergebnis und auf dem Dashboard.",
		"Für die Steuer": "Legt fest, wie eine Kostenposition in der Steuerübersicht zählt, die Abrechnung ändert sich nicht. " +
			"Nach Wohnfläche: mit dem Flächenanteil der vermieteten Wohnungen. " +
			"Wie in der Abrechnung: mit dem, was nach der Berechnungslogik auf die vermieteten Wohnungen entfällt. " +
			"Nicht abziehbar: zählt nicht.",
		"Berechtigungen": "Wohnung anzeigen: Jahreskarte, Monatsübersicht, Zähler in den Ablesungen und Anteile in den Fixkosten der eigenen Wohnung. Ohne das Häkchen erfassen Mieter:innen auch ihre Zähler nicht. " +
			"Miete: Jahreskarte und Fixkosten. Einmalzahlung: Monatsübersicht und Fixkosten. Summe der Sonderkosten: Zeile auf der Jahreskarte. " +
			"Wärmepumpe und PV-Anlage: Jahreskarte und Monatsübersicht. Wallboxen: dazu auch Zähler und Kosten in den Ablesungen. " +
			"Ablesungen erfassen: neue Ablesung anlegen und eine angefangene vervollständigen. " +
			"Von der anderen Wohnung sehen Mieter:innen nichts. " +
			"Von ihrer eigenen sehen sie nur das laufende Mietverhältnis, ohne eines keine Werte. Ablesungen erfassen geht auch dann. " +
			"Die Vermieter:innen dürfen immer alles. " +
			"Nur die Vermieter:innen sehen die Seiten Sonderkosten, Stammdaten und Abrechnung. " +
			"Nur sie dürfen: Fixkosten erfassen, ändern und löschen, vollständige Ablesungen korrigieren, Ablesungen löschen, CSV-Export und -Import.",
	} {
		mal := 1
		if label == "Wohnungsstatus" {
			mal = 2 // one per Wohnung, at its field (#649)
		}
		got := hilfen(t, body, label)
		if !slices.Equal(got, slices.Repeat([]string{want}, mal)) {
			t.Errorf("Hilfe %q = %q, want %d times %q", label, got, mal, want)
		}
		// The text stands behind the Fragezeichen only, not below the field too.
		if anfang := []rune(want)[:30]; strings.Count(body, string(anfang)) != mal {
			t.Errorf("Hilfe %q: der Erklärtext steht mehrfach auf der Seite", label)
		}
	}
	keineHilfeImLabel(t, "Stammdaten", body)
	// Warnings that prevent a mistake stay visible.
	mustContain(t, body,
		`<p class="muted">Der Mietvertrag legt die Verteilung für das ganze Jahr fest. Der Wert gilt für alle Monate, auch rückwirkend, und wirkt auf Dashboard, Verlauf und Abrechnung.</p>`,
		`<p class="muted">Gilt für alle Monate und Jahre, in der Jahresabrechnung und auf dem Dashboard.</p>`)
}

// The help stands where its field or column stands.
func TestStammdaten_HilfeAmFeld(t *testing.T) {
	mux, _ := rechteMux(t)
	body := seite(t, mux, loginCookies(t, mux, "vermieter", "geheim"), "/stammdaten")
	for _, label := range []string{"Wohnungsstatus", "Heizung/Warmwasser-Gewichtung", "Stromverbrauch weiterberechnen", "In der Abrechnung", "Für die Steuer", "Berechtigungen"} {
		want := 1
		if label == "Wohnungsstatus" {
			want = 2 // one per Wohnung, at its field (#649)
		}
		if got := hilfen(t, body, label); len(got) != want {
			t.Errorf("%d Hilfen %q, want %d", len(got), label, want)
		}
	}
	for _, tag := range reHilfeKnopf.FindAllString(body, -1) {
		if strings.Contains(tag, "disabled") {
			t.Errorf("Fragezeichen ist gesperrt: %s", tag)
		}
	}
}
