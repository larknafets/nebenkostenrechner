package web

import (
	"html"
	"regexp"
	"strings"
	"testing"
)

// hilfe_test.go covers the Fragezeichen with its help text (#632). hilfen is
// the helper for every page that has one.

var reHilfeKnopf = regexp.MustCompile(`<button\b[^>]*class="hilfe-knopf"[^>]*>`)

// hilfen returns the help texts behind the Fragezeichen "Hilfe: <label>" of a
// page, one per occurrence in page order, tags and line breaks collapsed to
// single spaces. It fails if a button is not closed at first or does not point
// to a hidden text of its own. No occurrence gives nil.
func hilfen(t *testing.T, body, label string) []string {
	t.Helper()
	var texte []string
	for _, tag := range reHilfeKnopf.FindAllString(body, -1) {
		a := attribute(tag)
		if a["aria-label"] != "Hilfe: "+label {
			continue
		}
		if a["type"] != "button" || a["aria-expanded"] != "false" {
			t.Errorf("Fragezeichen %q sendet das Formular oder ist nicht zu: %s", label, tag)
		}
		id := a["aria-controls"]
		if n := strings.Count(body, ` id="`+id+`"`); n != 1 {
			t.Errorf("Fragezeichen %q: %d Elemente mit id %q, want 1", label, n, id)
		}
		m := regexp.MustCompile(`(?s)<span class="hilfe-text" id="` + regexp.QuoteMeta(id) + `" hidden>(.*?)</span>`).FindStringSubmatch(body)
		if m == nil {
			t.Errorf("Fragezeichen %q: kein verborgener Text mit id %q", label, id)
			continue
		}
		text := html.UnescapeString(reTags.ReplaceAllString(m[1], " "))
		texte = append(texte, strings.TrimSpace(reLeer.ReplaceAllString(text, " ")))
	}
	return texte
}

// keineHilfeImLabel fails on a Fragezeichen inside a <label>: a tap on it
// would reach the field.
func keineHilfeImLabel(t *testing.T, fall, body string) {
	t.Helper()
	for _, stueck := range strings.Split(body, "</label>") {
		if i := strings.LastIndex(stueck, "<label"); i >= 0 && strings.Contains(stueck[i:], "hilfe-knopf") {
			t.Errorf("%s: Fragezeichen in einem <label>: %s", fall, stueck[i:])
		}
	}
}

func TestFixkostenFormular_HilfeZuDenAuswahlen(t *testing.T) {
	db := openTestDB(t)
	body := getFixkostenForm(t, db, "")
	for label, want := range map[string]string{
		"Zuordnung der Wallbox-Kosten": "Alle zu Wohnung 1: Wohnung 1 zahlt beide Wallboxen, die Einzelzähler ändern daran nichts. " +
			"Je Wohnung eine: Wohnung 2 zahlt Wallbox 2, Wohnung 1 den Rest. Dafür ist der Zählerstand von Wallbox 2 in der Ablesung des Monats und in der davor nötig, sonst zahlt keine Wohnung. " +
			"Keiner Wohnung: Die Kosten stehen nur auf der Karte „Wallboxen“.",
		"Wer bekommt den PV-Strom zuerst?": "Wohnung 1 hat keinen Zähler: Sie bekommt immer den Rest des Netzbezugs. " +
			"Netzstrom bekommt zuerst der letzte Platz, höchstens so viel, wie er verbraucht hat, dann der zweite, dann der erste. " +
			"Je weiter vorn ein Verbraucher steht, desto eher deckt die PV seinen Verbrauch. Jeder Verbraucher kommt genau einmal vor.",
		"Welche Wallbox zuerst?": "Diese Wallbox bekommt den PV-Strom der Wallboxen zuerst. Die andere bekommt den Netzstrom zuerst, höchstens so viel, wie sie verbraucht hat. " +
			"Bei „Je Wohnung eine“ verschiebt das Kosten zwischen den Wohnungen.",
		"Einspeisevergütung an Wohnung 1 gutschreiben": "Die Vergütung für den eingespeisten PV-Strom dieses Monats erhöht das Guthaben von Wohnung 1. " +
			"Ohne Häkchen wird sie keiner Wohnung gutgeschrieben.",
		// Once under the heading "Fixkosten", not once per Kostenposition.
		"Typ (jährlich/monatlich)": "Jährlich: Der Wert gilt für ein ganzes Jahr, jeder Monat zählt ein Zwölftel davon. " +
			"Monatlich: Der Wert ist direkt der Betrag dieses Monats.",
		"Berechnungslogik": "Legt fest, wie eine Position auf die beiden Wohnungen aufgeteilt wird. Je Wohneinheit: je zur Hälfte. " +
			"Je anteiliges Flurstück und Je anteilige Wohnungsgröße: nach den Flächen aus den Stammdaten. " +
			"Je Anzahl Personen: nach den Personen dieser Eingabe. Wohnung 1 oder Wohnung 2: Diese Wohnung trägt alles.",
	} {
		got := hilfen(t, body, label)
		if len(got) != 1 || got[0] != want {
			t.Errorf("Hilfe %q = %q, want %q", label, got, want)
		}
		// The text stands behind the Fragezeichen only, not below the field too.
		if anfang := want[:40]; strings.Count(body, anfang) != 1 {
			t.Errorf("Hilfe %q: der Erklärtext steht mehrfach auf der Seite", label)
		}
	}
	// The short sentence against a wrong order stays visible.
	mustContain(t, body, `<p class="muted">Wohnung 1 steht fest ganz oben.</p>`,
		`<p class="muted">Alle Kostenpositionen sind vorbelegt (letzte erfasste Eingabe bzw. Standardwerte bei der allerersten), aber jeden Monat frei überschreibbar.</p>`)
	mustNotContain(t, body, "Jahresgesamtbetrag")
}

// The help stands where its field stands: who does not get the form gets none.
func TestFixkostenFormular_HilfeNurMitDemFormular(t *testing.T) {
	t.Setenv("VERMIETER_PASSWORD", "geheim")
	t.Setenv("MIETER_WOHNUNG1_PASSWORD", "mieter")
	mux := NewMux(openTestDB(t), openTestDB(t), "", "")
	mieter := getMitCookies(t, mux, "/fixkosten/neu", loginCookies(t, mux, "mieter_wohnung1", "mieter")).Body.String()
	mustNotContain(t, mieter, `class="hilfe-knopf"`, `class="hilfe-text"`)
	vermieter := seite(t, mux, loginCookies(t, mux, "vermieter", "geheim"), "/fixkosten/neu")
	if got := hilfen(t, vermieter, "Berechnungslogik"); len(got) != 1 {
		t.Errorf("Vermieter:in: %d Hilfen zur Berechnungslogik, want 1", len(got))
	}
}
