package web

import (
	"slices"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Fragezeichen of the Stammdaten (#635).

func TestStammdaten_Hilfen(t *testing.T) {
	mux, _, cookies := vermieterDemo(t)
	body := seite(t, mux, cookies, "/stammdaten")
	for label, want := range map[string]string{
		"Wohnungsstatus": "Vermietung: Die Fixkosteneingabe fragt Nebenkostenabschlag und Miete ab, Einmalzahlungen zählen, und die Jahreskarte zeigt Guthaben oder Nachzahlung. " +
			"Eigennutzung: Diese Felder entfallen, und statt der Nebenkostenabrechnung gibt es eine interne Übersicht. " +
			"Der Strom der Wohnung steht bei Eigennutzung immer in der Abrechnung, bei Vermietung nur mit „Stromverbrauch weiterberechnen“. " +
			"Wie die Kosten aufgeteilt werden, ändert sich nicht.",
		"Heizung/Warmwasser-Gewichtung": "Teilt die Stromkosten der Wärmepumpe (Heizung und Warmwasser) auf die beiden Wohnungen auf. " +
			"Die erste Zahl ist der Anteil, der nach den Wärmemengenzählern verteilt wird, die zweite der Anteil nach der Wohnungsgröße.",
		"Stromverbrauch weiterberechnen": "Gilt für eine vermietete Wohnung: ohne Häkchen steht ihr Strom nicht in der Abrechnung. " +
			"Bei Eigennutzung steht der Strom immer in der Abrechnung.",
		"In der Abrechnung": "Nur angehakte Kostenpositionen stehen in der Jahresabrechnung und zählen in ihrem Ergebnis.",
		"Für die Steuer": "Legt fest, wie eine Kostenposition in der Steuerübersicht zählt, die Abrechnung ändert sich nicht. " +
			"Nach Wohnfläche: mit dem Flächenanteil der vermieteten Wohnungen. " +
			"Wie in der Abrechnung: mit dem, was nach der Berechnungslogik auf die vermieteten Wohnungen entfällt. " +
			"Nicht abziehbar: zählt nicht.",
		"Berechtigungen": "Was Nicht angemeldete und die Mieter:innen sehen und tun dürfen. " +
			"Bei den Wohnungen entscheidet, ob eine Mieter:in ihre eigene oder eine fremde Wohnung betrachtet. " +
			"Miete, Sonderkosten und Einmalzahlung sehen Mieter:innen höchstens für die eigene Wohnung. " +
			"Die Vermieter:innen dürfen immer alles. " +
			"Nur die Vermieter:innen dürfen: Fixkosten erfassen und ändern, Abrechnung, personenbezogene Stammdaten, Stammdaten und Berechtigungen ändern, vollständige Ablesungen korrigieren, Ablesungen löschen, CSV-Export und -Import.",
	} {
		got := hilfen(t, body, label)
		if len(got) != 1 || got[0] != want {
			t.Errorf("Hilfe %q = %q, want %q", label, got, want)
		}
		// The text stands behind the Fragezeichen only, not below the field too.
		if anfang := []rune(want)[:30]; strings.Count(body, string(anfang)) != 1 {
			t.Errorf("Hilfe %q: der Erklärtext steht mehrfach auf der Seite", label)
		}
	}
	// A tap must not reach a checkbox through its label.
	for _, stueck := range strings.Split(body, "</label>") {
		if i := strings.LastIndex(stueck, "<label"); i >= 0 && strings.Contains(stueck[i:], "hilfe-knopf") {
			t.Errorf("Fragezeichen in einem <label>: %s", stueck[i:])
		}
	}
	// Warnings that prevent a mistake stay visible.
	mustContain(t, body,
		`<p class="muted">Der Mietvertrag legt die Verteilung für das ganze Jahr fest. Der Wert gilt für alle Monate, auch rückwirkend, und wirkt auf Dashboard, Verlauf und Abrechnung.</p>`,
		`<p class="muted">Gilt für alle Monate und Jahre. Dashboard und Verlauf zeigen weiterhin alle Positionen.</p>`)
}

// The help stands where its field or column stands, also at disabled fields.
func TestStammdaten_HilfeJeRolle(t *testing.T) {
	mux, db := rechteMux(t)
	for _, rolle := range []store.Rolle{store.RolleNichtAngemeldet, store.RolleMieter} {
		setzeRecht(t, db, rolle, store.RechtStammdatenAnsehen, true)
	}
	alle := []string{"Wohnungsstatus", "Heizung/Warmwasser-Gewichtung", "Stromverbrauch weiterberechnen", "In der Abrechnung", "Für die Steuer", "Berechtigungen"}
	nurVermieter := []string{"Für die Steuer", "Berechtigungen"}
	for rolle, cookies := range rollenCookies(t, mux) {
		body := seite(t, mux, cookies, "/stammdaten")
		for _, label := range alle {
			want := 1
			if rolle != "vermieter" && slices.Contains(nurVermieter, label) {
				want = 0
			}
			if got := hilfen(t, body, label); len(got) != want {
				t.Errorf("%s: %d Hilfen %q, want %d", rolle, len(got), label, want)
			}
		}
		for _, tag := range reHilfeKnopf.FindAllString(body, -1) {
			if strings.Contains(tag, "disabled") {
				t.Errorf("%s: Fragezeichen ist gesperrt: %s", rolle, tag)
			}
		}
	}
}
