package web

import (
	"net/http"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Stammdaten is a Haus-Recht without personal data (#549): Fläche and Status
// of both apartments stay visible although the Wohnungs-Rechte hide the cards
// of the apartments on the Dashboard.
func TestStammdaten_FlaecheUndStatusBleibenBeiVerborgenerWohnung(t *testing.T) {
	mux, db := rechteMux(t)
	for _, z := range store.Zellen {
		setzeZelle(t, db, z, store.RechtWohnung1, false)
		setzeZelle(t, db, z, store.RechtWohnung2, false)
	}
	mieter := loginCookies(t, mux, "mieter_wohnung1", "mieter")

	for name, cookies := range map[string][]*http.Cookie{"Mieter": mieter, "nicht angemeldet": nil} {
		if strings.Contains(getMitCookies(t, mux, "/dashboard", cookies).Body.String(), "<strong>Wohnung 1</strong>") {
			t.Fatalf("%s: Wohnung 1 auf dem Dashboard trotz aus", name)
		}
		body := stammdatenSeite(t, mux, cookies)
		for _, feld := range []string{`name="qm_1"`, `name="qm_2"`, `name="status_1"`, `name="status_2"`} {
			if !strings.Contains(body, feld) {
				t.Errorf("%s: %s fehlt auf den Stammdaten", name, feld)
			}
		}
		if strings.Contains(body, "Max Mustermann") || strings.Contains(body, "Erika Beispiel") {
			t.Errorf("%s: Personenbezug auf den Stammdaten", name)
		}
	}
}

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
