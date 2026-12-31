package web

import (
	"strings"
	"testing"
)

// Every right is one checkbox (#673), "Wohnung anzeigen" is none (#680).
func TestStammdaten_EinHaekchenJeRecht(t *testing.T) {
	mux, _ := rechteMux(t)
	body := stammdatenSeite(t, mux, loginCookies(t, mux, "vermieter", "geheim"))
	for _, recht := range []string{"miete", "waermepumpe", "ablesung_anlegen"} {
		if n := strings.Count(body, `name="recht_`+recht+`"`); n != 1 {
			t.Errorf("%s: %d Häkchen, want 1", recht, n)
		}
	}
	mustNotContain(t, body, `name="recht_wohnung1"`, `name="recht_wohnung2"`, "Wohnung anzeigen")
}
