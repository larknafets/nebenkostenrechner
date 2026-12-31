package web

import (
	"strings"
	"testing"
)

// A Haus-Recht has one checkbox for all Angemeldeten and a dash in the
// "fremde Wohnung" sub-column, a Wohnungs-Recht has two checkboxes (#549).
func TestStammdaten_HausRechtEinHaekchenUndStrich(t *testing.T) {
	mux, _ := rechteMux(t)
	body := stammdatenSeite(t, mux, loginCookies(t, mux, "vermieter", "geheim"))
	if !strings.Contains(body, `name="recht_angemeldet_eigene_waermepumpe"`) || strings.Contains(body, `name="recht_angemeldet_fremde_waermepumpe"`) {
		t.Error("Haus-Recht Wärmepumpe: genau ein Häkchen für Angemeldete erwartet")
	}
	if !strings.Contains(body, `name="recht_angemeldet_fremde_wohnung1"`) {
		t.Error("Wohnungs-Recht Wohnung 1: Häkchen für fremde Wohnung fehlt")
	}
	i := strings.Index(body, `name="recht_angemeldet_eigene_waermepumpe"`)
	zeile := body[i : i+strings.Index(body[i:], "</tr>")]
	if !strings.Contains(zeile, "&ndash;") {
		t.Error("Haus-Recht Wärmepumpe: Strich in der Unterspalte fremde Wohnung fehlt")
	}
}
