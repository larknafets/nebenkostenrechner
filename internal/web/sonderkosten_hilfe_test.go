package web

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Fragezeichen of the Sonderkosten (#636), one set per mask.

var reSkMaske = regexp.MustCompile(`(?s)<form [^>]*class="[^"]*sk-maske".*?</form>`)

// divMit returns the content of the first <div> whose tag holds marke, up to
// its own closing tag.
func divMit(s, marke string) string {
	i := strings.Index(s, marke)
	if i < 0 {
		return ""
	}
	s = s[i:]
	tiefe := 1
	for _, m := range regexp.MustCompile(`<div\b|</div>`).FindAllStringIndex(s, -1) {
		if s[m[0]+1] == '/' {
			tiefe--
		} else {
			tiefe++
		}
		if tiefe == 0 {
			return s[:m[0]]
		}
	}
	return ""
}

func TestSonderkosten_Hilfen(t *testing.T) {
	mux, db := sonderkostenMux(t,
		store.Sonderkosten{Monat: "2026-10-01", Betreff: "Pumpe", Art: store.ArtReparatur, Betrag: 100, Objekt: store.ObjektHaus, Umlegbar: true, Logik: store.LogikWohneinheit},
		store.Sonderkosten{Monat: "2026-10-01", Betreff: "Beleg", Art: store.ArtWartung, Betrag: 50, Objekt: store.ObjektHaus, InFixkosten: true})
	for _, z := range store.Zellen {
		setzeZelle(t, db, z, store.RechtSonderkostenAnsehen, true)
		setzeZelle(t, db, z, store.RechtSonderkostenErfassen, true)
	}
	texte := map[string]string{
		"Schon in den Fixkosten enthalten": "Für eine Rechnung, deren Betrag schon als Kostenposition in den Fixkosten steht. " +
			"Nur ein Beleg: zählt nicht in Abrechnung und Steuer. " +
			"Auch im Dashboard zählt er nicht, nur in den Summen dieser Seite.",
		"Umlegbar": "Mit Häkchen wird der Betrag auf die Wohnungen umgelegt: Er zählt wie Fixkosten voll in seinem Abrechnungsmonat, in Dashboard, Saldo und Jahresabrechnung. " +
			"Ohne Häkchen trägt ihn die Vermieter:in.",
		"Berechnungslogik": "Legt fest, wie der Betrag auf die beiden Wohnungen aufgeteilt wird. Je Wohneinheit: je zur Hälfte. " +
			"Je anteiliges Flurstück und Je anteilige Wohnungsgröße: nach den Flächen aus den Stammdaten. " +
			"Je Anzahl Personen: nach den Personen der Fixkosteneingabe des Abrechnungsmonats, ohne diese Eingabe nicht wählbar.",
		"Für die Steuer": "Legt fest, wie der Eintrag in der Steuerübersicht zählt, unabhängig vom Objekt. Die Abrechnung ändert sich nicht. " +
			"Ganzes Haus: mit dem Flächenanteil der vermieteten Wohnungen. " +
			"Wohnung 1 oder Wohnung 2: ganz, wenn die Wohnung in diesem Jahr vermietet ist. " +
			"Nicht abziehbar: zählt nicht.",
		"Bezahlt am": "Wann die Rechnung bezahlt wurde. Das Jahr dieses Datums ist das Steuerjahr des Eintrags, ohne Datum zählt das Jahr des Abrechnungsmonats. " +
			"Abrechnung, Dashboard und Saldo bleiben beim Abrechnungsmonat.",
	}
	nurVermieter := []string{"Schon in den Fixkosten enthalten", "Für die Steuer", "Bezahlt am"}
	// Each help stands in the box the script hides together with its field.
	kaesten := map[string]string{"Umlegbar": "sk-umlegbar-feld", "Berechnungslogik": "sk-logik-feld", "Für die Steuer": `class="sk-steuer"`}

	for rolle, cookies := range map[string][]*http.Cookie{
		"vermieter":        loginCookies(t, mux, "vermieter", "geheim"),
		"mieter":           loginCookies(t, mux, "mieter_wohnung1", "mieter"),
		"nicht angemeldet": nil,
	} {
		body := seite(t, mux, cookies, "/sonderkosten?jahr=2026")
		masken := reSkMaske.FindAllString(body, -1)
		// "Neue Sonderkosten", and for the Vermieter one per entry.
		wantMasken := 1
		if rolle == "vermieter" {
			wantMasken = 3
		}
		if len(masken) != wantMasken {
			t.Fatalf("%s: %d Masken, want %d", rolle, len(masken), wantMasken)
		}
		for label, want := range texte {
			sichtbar := rolle == "vermieter" || !slices.Contains(nurVermieter, label)
			je := 0
			if sichtbar {
				je = 1
			}
			if got := hilfen(t, body, label); len(got) != je*wantMasken {
				t.Errorf("%s: %d Hilfen %q, want %d", rolle, len(got), label, je*wantMasken)
			}
			for i, maske := range masken {
				// hilfen looks up the text in the mask alone: it is the own one.
				got := hilfen(t, maske, label)
				if len(got) != je || (je == 1 && got[0] != want) {
					t.Errorf("%s: Maske %d: Hilfe %q = %q, want %q", rolle, i, label, got, want)
				}
				if marke := kaesten[label]; marke != "" && sichtbar && len(hilfen(t, divMit(maske, marke), label)) != 1 {
					t.Errorf("%s: Maske %d: Hilfe %q bleibt sichtbar, wenn das Feld ausgeblendet ist", rolle, i, label)
				}
			}
		}
		// The text stands behind the Fragezeichen only, not below the field too.
		if n := strings.Count(body, "Nur ein Beleg: zählt nicht"); rolle == "vermieter" && n != wantMasken {
			t.Errorf("%s: Beleg-Text %d-mal, want %d", rolle, n, wantMasken)
		}
		// A tap must not reach a checkbox through its label.
		for _, stueck := range strings.Split(body, "</label>") {
			if i := strings.LastIndex(stueck, "<label"); i >= 0 && strings.Contains(stueck[i:], "hilfe-knopf") {
				t.Errorf("%s: Fragezeichen in einem <label>: %s", rolle, stueck[i:])
			}
		}
		// The warnings about the Art stay visible.
		mustContain(t, body, `<p class="muted sk-hinweis" data-art="reparatur" hidden>Hinweis: Reparaturen sind in der Regel keine umlegbaren Betriebskosten. Bitte vor dem Umlegen prüfen.</p>`)
	}
}
