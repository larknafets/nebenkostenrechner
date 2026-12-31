package web

import (
	"regexp"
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
	mux, _ := sonderkostenMux(t,
		store.Sonderkosten{Monat: "2026-10-01", Betreff: "Pumpe", Art: store.ArtReparatur, Betrag: 100, Objekt: store.ObjektHaus, Umlegbar: true, Logik: store.LogikWohneinheit},
		store.Sonderkosten{Monat: "2026-10-01", Betreff: "Beleg", Art: store.ArtWartung, Betrag: 50, Objekt: store.ObjektHaus, InFixkosten: true})
	texte := map[string]string{
		"Schon in den Fixkosten enthalten": "Für eine Rechnung, deren Betrag schon als Kostenposition in den Fixkosten steht. " +
			"Der Eintrag ist nur ein Beleg: Er zählt in den Summen dieser Seite, nicht in Dashboard, Abrechnung und Steuer.",
		"Umlegbar": "Mit Häkchen wird der Betrag auf die Wohnungen umgelegt: Er zählt wie Fixkosten voll in seinem Abrechnungsmonat, in Dashboard, Saldo und Jahresabrechnung. " +
			"Ohne Häkchen trägt ihn die Vermieter:in.",
		"Berechnungslogik": "Legt fest, wie der Betrag auf die beiden Wohnungen aufgeteilt wird. Je Wohneinheit: je zur Hälfte. " +
			"Je anteiliges Flurstück und Je anteilige Wohnungsgröße: nach den Flächen aus den Stammdaten. " +
			"Je Anzahl Personen: nach den Personen der Fixkosteneingabe des Abrechnungsmonats, ohne diese Eingabe nicht wählbar.",
		"Für die Steuer": "Legt fest, wie der Eintrag in der Steuerübersicht zählt, unabhängig vom Objekt. Die Abrechnung ändert sich nicht. " +
			"Ganzes Haus: mit dem Flächenanteil der vermieteten Wohnungen. " +
			"Wohnung 1 oder Wohnung 2: ganz, wenn die Wohnung in diesem Jahr vermietet ist. " +
			"Gibt es im Steuerjahr keinen vermieteten Monat, zählen die heute vermieteten Wohnungen. " +
			"Nicht abziehbar: zählt nicht.",
		"Bezahlt am": "Wann die Rechnung bezahlt wurde. Das Jahr dieses Datums ist das Steuerjahr des Eintrags, ohne Datum zählt das Jahr des Abrechnungsmonats. " +
			"Abrechnung, Dashboard und Saldo bleiben beim Abrechnungsmonat.",
	}
	// Each help stands in the box the script hides together with its field.
	kaesten := map[string]string{"Umlegbar": "sk-umlegbar-feld", "Berechnungslogik": "sk-logik-feld", "Für die Steuer": `class="sk-steuer"`}

	body := seite(t, mux, loginCookies(t, mux, "vermieter", "geheim"), "/sonderkosten?jahr=2026")
	masken := reSkMaske.FindAllString(body, -1)
	// "Neue Sonderkosten" and one per entry.
	const wantMasken = 3
	if len(masken) != wantMasken {
		t.Fatalf("%d Masken, want %d", len(masken), wantMasken)
	}
	for label, want := range texte {
		if got := hilfen(t, body, label); len(got) != wantMasken {
			t.Errorf("%d Hilfen %q, want %d", len(got), label, wantMasken)
		}
		for i, maske := range masken {
			// hilfen looks up the text in the mask alone: it is the own one.
			got := hilfen(t, maske, label)
			if len(got) != 1 || got[0] != want {
				t.Errorf("Maske %d: Hilfe %q = %q, want %q", i, label, got, want)
			}
			if marke := kaesten[label]; marke != "" && len(hilfen(t, divMit(maske, marke), label)) != 1 {
				t.Errorf("Maske %d: Hilfe %q bleibt sichtbar, wenn das Feld ausgeblendet ist", i, label)
			}
		}
	}
	// The text stands behind the Fragezeichen only, not below the field too.
	if n := strings.Count(body, "Der Eintrag ist nur ein Beleg"); n != wantMasken {
		t.Errorf("Beleg-Text %d-mal, want %d", n, wantMasken)
	}
	keineHilfeImLabel(t, "vermieter", body)
	// The warnings about the Art stay visible.
	mustContain(t, body, `<p class="muted sk-hinweis" data-art="reparatur" hidden>Hinweis: Reparaturen sind in der Regel keine umlegbaren Betriebskosten. Bitte vor dem Umlegen prüfen.</p>`)
}
