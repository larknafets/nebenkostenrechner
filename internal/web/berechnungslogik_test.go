package web

import (
	"strings"
	"testing"
)

// Sonderkosten are explained to everyone, the Steuerübersicht to the Vermieter only.
func TestBerechnungslogik_SonderkostenUndSteuer(t *testing.T) {
	mux, c := skSichtbarMux(t)
	for wer, vermieter := range map[string]bool{"gast": false, "mieter1": false, "vermieter": true} {
		body := getMitCookies(t, mux, "/berechnungslogik", c[wer]).Body.String()
		if !strings.Contains(body, "<h2>Sonderkosten</h2>") {
			t.Errorf("%s: Abschnitt Sonderkosten fehlt", wer)
		}
		if got := strings.Contains(body, "<h2>Steuerübersicht</h2>"); got != vermieter {
			t.Errorf("%s: Abschnitt Steuerübersicht = %v, want %v", wer, got, vermieter)
		}
	}
}
