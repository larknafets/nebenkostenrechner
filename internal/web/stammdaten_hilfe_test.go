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
		"Berechtigungen": "Was die Mieter:innen sehen und tun dürfen. " +
			"Die Spalte „Nicht angemeldet“ wirkt nicht mehr: Ohne Anmeldung sieht und ändert niemand etwas. " +
			"Bei den Wohnungen entscheidet, ob eine Mieter:in ihre eigene oder eine fremde Wohnung betrachtet. " +
			"Miete, Einmalzahlung und die Zeile Sonderkosten der Jahreskarte sehen Mieter:innen höchstens für die eigene Wohnung. " +
			"Auf der Seite Sonderkosten zählt für die Einträge einer Wohnung dagegen ihr Recht „Wohnung 1“ oder „Wohnung 2“, auch als fremde Wohnung. " +
			"Die Vermieter:innen dürfen immer alles. " +
			"Nur die Vermieter:innen dürfen: Fixkosten erfassen, ändern und löschen, Sonderkosten korrigieren und löschen, Abrechnung, personenbezogene Stammdaten, Stammdaten und Berechtigungen ändern, vollständige Ablesungen korrigieren, Ablesungen löschen, CSV-Export und -Import.",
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

// The help stands where its field or column stands, also at disabled fields.
func TestStammdaten_HilfeJeRolle(t *testing.T) {
	mux, db := rechteMux(t)
	setzeRecht(t, db, store.RolleMieter, store.RechtStammdatenAnsehen, true)
	alle := []string{"Wohnungsstatus", "Heizung/Warmwasser-Gewichtung", "Stromverbrauch weiterberechnen", "In der Abrechnung", "Für die Steuer", "Berechtigungen"}
	nurVermieter := []string{"Für die Steuer", "Berechtigungen"}
	cookiesJeRolle := rollenCookies(t, mux)
	delete(cookiesJeRolle, "nicht angemeldet") // sees no page at all (#671)
	for rolle, cookies := range cookiesJeRolle {
		body := seite(t, mux, cookies, "/stammdaten")
		for _, label := range alle {
			want := 1
			if label == "Wohnungsstatus" {
				want = 2 // one per Wohnung, at its field (#649)
			}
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
