package web

import (
	"strings"
	"testing"
)

// Every right is one checkbox, "Wohnung anzeigen" has one per apartment (#673).
func TestStammdaten_EinHaekchenJeRecht(t *testing.T) {
	mux, _ := rechteMux(t)
	body := stammdatenSeite(t, mux, loginCookies(t, mux, "vermieter", "geheim"))
	for _, recht := range []string{"wohnung1", "wohnung2", "miete", "waermepumpe", "ablesung_anlegen"} {
		if n := strings.Count(body, `name="recht_`+recht+`"`); n != 1 {
			t.Errorf("%s: %d Häkchen, want 1", recht, n)
		}
	}
	_, wohnungen, _ := strings.Cut(body, `aria-label="Wohnung anzeigen"`)
	wohnungen, _, _ = strings.Cut(wohnungen, "</div>")
	mustContain(t, wohnungen, `name="recht_wohnung1"`, `name="recht_wohnung2"`)
	mustNotContain(t, wohnungen, `name="recht_miete"`)
}
