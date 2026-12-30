package web

import (
	"strings"
	"testing"
)

// The Vorschlag Nebenkostenabschlag on GET /abrechnung (#651). demoMux has
// data from 2023-08 to 2026-10, so 2025 is the last closed year. The route
// itself is Vermieter only, checked with the other routes.
func TestAbrechnungAbschlagsvorschlag(t *testing.T) {
	mux := demoMux(t)

	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
	kasten := between(body, `id="abschlagsvorschlag"`, "</details>")
	if kasten == "" {
		t.Fatal("no Vorschlag for the rented apartment in the last closed year")
	}
	mustContain(t, kasten, "im Monat", "Herkunft der zwölf Monate", ">Januar</td>", "Fixkosteneingabe für")
	if n := strings.Count(kasten, `data-l="Monat"`); n != 12 {
		t.Errorf("%d months in the table, want 12", n)
	}
	mustContain(t, body, `class="panel vorschlag no-print"`)

	for name, query := range map[string]string{
		"older year":   "?jahr=2024&wohnung=2",
		"running year": "?jahr=2026&wohnung=2",
		"Eigennutzung": "?jahr=2025&wohnung=1",
		"Steuer":       "?art=steuer&jahr=2025",
	} {
		_, body := getAbrechnung(t, mux, query, nil)
		if strings.Contains(body, `id="abschlagsvorschlag"`) {
			t.Errorf("%s shows the Vorschlag", name)
		}
	}
}
