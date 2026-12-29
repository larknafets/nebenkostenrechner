package web

import (
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The page is written for tenants and is the same for everyone (#633).
func TestBerechnungslogik_FuerMieter(t *testing.T) {
	mux, c := skSichtbarMux(t)
	for _, wer := range []string{"gast", "mieter1", "vermieter"} {
		body := getMitCookies(t, mux, "/berechnungslogik", c[wer]).Body.String()
		for _, thema := range []string{"Strom und PV", "Wallboxen", "Heizung und Warmwasser", "Wasser",
			"Einspeisevergütung", "Fixkosten", "Sonderkosten", "Preise und Personenzahl", "Rundung"} {
			_, abschnitt, ok := strings.Cut(body, "<h2>"+thema+"</h2>")
			abschnitt, _, _ = strings.Cut(abschnitt, "<h2>")
			if !ok || !strings.Contains(abschnitt, "<strong>Beispiel:</strong>") {
				t.Errorf("%s: Thema %q oder sein Beispiel fehlt", wer, thema)
			}
		}
		if n := strings.Count(body, "<summary>Rechenweg</summary>"); n != 7 {
			t.Errorf("%s: %d-mal Rechenweg, want 7", wer, n)
		}
		if !strings.Contains(body, "W1 = Round2(Betrag * Ratio_W1)") {
			t.Errorf("%s: Formel der Sonderkosten fehlt", wer)
		}
		// Printing opens the Rechenweg sections, they carry no class "klapp".
		if !strings.Contains(body, "details:has(> pre.formula):not([open])") {
			t.Errorf("%s: Rechenwege klappen beim Drucken nicht auf", wer)
		}
		for _, nicht := range []string{"Steuerübersicht", "ist nur ein Beleg", "Ausreißer", "Recht \"",
			"strom_", "waerme_", "wasser_"} {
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
	const link = `bei den <a href="/ablesungen">Ablesungen</a>`
	for _, darf := range []bool{false, true} {
		for _, z := range store.Zellen {
			setzeZelle(t, db, z, store.RechtAblesungenAnsehen, darf)
		}
		body := getMitCookies(t, mux, "/berechnungslogik", nil).Body.String()
		if got := strings.Contains(body, link); got != darf {
			t.Errorf("Recht %v: Link zu den Ablesungen = %v", darf, got)
		}
	}
}
