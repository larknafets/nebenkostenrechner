package web

import (
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The page is written for tenants and is the same for everyone (#633).
func TestBerechnungslogik_FuerMieter(t *testing.T) {
	mux, c := skSichtbarMux(t)
	for _, wer := range []string{"mieter1", "vermieter"} {
		body := getMitCookies(t, mux, "/berechnungslogik", c[wer]).Body.String()
		for _, thema := range []string{"Strom und PV", "Wallboxen", "Heizung und Warmwasser", "Wasser",
			"Einspeisevergütung", "Fixkosten", "Sonderkosten", "Guthaben und Nachzahlung", "Preise und Personenzahl", "Rundung"} {
			_, abschnitt, ok := strings.Cut(body, "<h2>"+thema+"</h2>")
			abschnitt, _, _ = strings.Cut(abschnitt, "<h2>")
			if !ok || !strings.Contains(abschnitt, "<strong>Beispiel:</strong>") {
				t.Errorf("%s: Thema %q oder sein Beispiel fehlt", wer, thema)
			}
		}
		if n := strings.Count(body, "<summary>Rechenweg</summary>"); n != 7 {
			t.Errorf("%s: %d-mal Rechenweg, want 7", wer, n)
		}
		if !strings.Contains(body, "Wohnung 2 = Betrag - Wohnung 1") {
			t.Errorf("%s: Formel der Sonderkosten fehlt", wer)
		}
		// Printing opens the Rechenweg sections like every other block.
		if n := strings.Count(body, "<details class=\"klapp\">"); n != 7 || !strings.Contains(body, "details.klapp:not([open])") {
			t.Errorf("%s: Rechenwege klappen beim Drucken nicht auf", wer)
		}
		if !strings.Contains(body, "<h1>Wie wird gerechnet?</h1>") {
			t.Errorf("%s: Überschrift passt nicht zum Menüpunkt", wer)
		}
		for _, nicht := range []string{"Steuerübersicht", "ist nur ein Beleg", "Ausreißer", "Recht \"",
			"strom_", "waerme_", "wasser_", "Round2", "Ratio_"} {
			if strings.Contains(body, nicht) {
				t.Errorf("%s: %q steht auf der Seite", wer, nicht)
			}
		}
	}
}

// The link to the Ablesungen only for who may see them.
func TestBerechnungslogik_LinkZuDenAblesungen(t *testing.T) {
	t.Setenv("MIETER_WOHNUNG2_PASSWORD", "mieter2")
	mux, db := sonderkostenMux(t)
	mieter := loginCookies(t, mux, "mieter_wohnung2", "mieter2")
	const link = `bei den <a href="/ablesungen">Ablesungen</a>`
	for _, darf := range []bool{false, true} {
		for _, z := range store.Zellen {
			setzeZelle(t, db, z, store.RechtAblesungenAnsehen, darf)
		}
		body := getMitCookies(t, mux, "/berechnungslogik", mieter).Body.String()
		if got := strings.Contains(body, link); got != darf {
			t.Errorf("Recht %v: Link zu den Ablesungen = %v", darf, got)
		}
	}
}
