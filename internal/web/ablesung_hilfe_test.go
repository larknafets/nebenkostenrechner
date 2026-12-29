package web

import (
	"database/sql"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Fragezeichen of the Ablesung detail view (#637).

var ablesungHilfen = []string{"Stromverbrauch und PV-Zuteilung", "Stromkosten", "Heizungskosten", "Wasserkosten", "Einspeisevergütung (PV)"}

var reSummary = regexp.MustCompile(`(?s)<summary>.*?</summary>`)

func ablesungSeite(t *testing.T, z *Zugang, db *sql.DB, id int64) string {
	t.Helper()
	s := strconv.FormatInt(id, 10)
	return ablesungGet(t, z, db, "/ablesungen/"+s, s, handleAblesungDetail)
}

func TestAblesungDetail_Hilfen(t *testing.T) {
	db := openTestDB(t)
	id := sichtbarkeitAblesungen(t, db)
	body := ablesungSeite(t, newZugang("", nil), db, id)
	texte := map[string]string{
		"Stromverbrauch und PV-Zuteilung": "Der Netzbezug wird von oben nach unten verteilt, in umgekehrter PV-Reihenfolge des Monats. " +
			"Jede Stufe nimmt höchstens so viel, wie noch übrig ist. " +
			"Was ein Zähler mehr verbraucht hat, als ihm vom Netzbezug zugeteilt wurde, deckte die PV: Verbrauch = davon aus Netzbezug + davon aus PV. " +
			"Wohnung 1 hat keinen Zähler: Ihr Verbrauch ist nicht gemessen, sie bekommt nur den Rest des Netzbezugs. " +
			"Ist dieser Rest 0, hat die PV ihren ganzen Verbrauch gedeckt, wie viel das war, ist nicht messbar.",
		"Heizungskosten": "Der Netzbezug der Wärmepumpe (Heizung und Warmwasser) mal Strompreis des Monats wird auf die beiden Wohnungen aufgeteilt, Strom aus der PV kostet nichts. " +
			"70 % nach dem Wärmeverbrauch laut Wärmemengenzählern, 30 % nach der Wohnungsgröße. " +
			"Ohne gemessenen Wärmeverbrauch zählt der erste Teil je zur Hälfte.",
		"Wasserkosten": "Der Verbrauch der Warmwasseraufbereitung wird nach den Personen der Fixkosteneingabe des Monats auf die beiden Wohnungen aufgeteilt, ohne Personen je zur Hälfte. " +
			"Frischwasser: bei Wohnung 2 ihr Zähler, bei Wohnung 1 der Gesamtzähler ohne Wohnung 2 und Warmwasseraufbereitung, jeweils plus Warmwasser-Anteil. " +
			"Abwasser ist dieselbe Menge. Kosten: Menge mal Preis des Monats.",
	}
	texte["Stromkosten"] = "Bezahlt wird nur Strom aus dem Netz: Menge mal Strompreis des Monats. Strom aus der PV kostet nichts. " +
		"Wie viel Netzstrom auf wen entfällt, zeigt „Stromverbrauch und PV-Zuteilung“. " +
		"Die Kosten der Wärmepumpe werden über die Heizungskosten auf die Wohnungen verteilt. " +
		"Wer die Wallboxen zahlt, legt die Vermieter:in je Monat fest."
	texte["Einspeisevergütung (PV)"] = "Ertrag: ins Netz eingespeiste kWh seit der letzten Ablesung mal Vergütung je kWh des Monats. " +
		"Er gilt für das ganze Haus. Ob Wohnung 1 ihn als Gutschrift bekommt, legt die Vermieter:in je Monat fest, sonst wird er nur angezeigt."
	for label, want := range texte {
		if got := hilfen(t, body, label); len(got) != 1 || got[0] != want {
			t.Errorf("Hilfe %q = %q, want %q", label, got, want)
		}
		// In the heading, so it opens also with the section closed.
		n := 0
		for _, kopf := range reSummary.FindAllString(body, -1) {
			n += len(hilfen(t, kopf, label))
		}
		if n != 1 {
			t.Errorf("Hilfe %q: %d-mal in einer Überschrift, want 1", label, n)
		}
	}
	// The long texts stand behind the Fragezeichen only.
	if n := strings.Count(body, "Jede Stufe nimmt höchstens"); n != 1 {
		t.Errorf("Erklärung der Kaskade %d-mal, want 1", n)
	}

	// The weighting of the Stammdaten, in heading and help.
	saveStammdaten(t, db, func(s *store.StammdatenSave) { s.HeizungWaermeGewichtung = 0.6 })
	body = ablesungSeite(t, newZugang("", nil), db, id)
	mustContain(t, body, "Heizungskosten (60/40-Split)")
	mustNotContain(t, body, "70/30", "70 %")
	if got := hilfen(t, body, "Heizungskosten"); len(got) != 1 || !strings.Contains(got[0], "60 % nach dem Wärmeverbrauch laut Wärmemengenzählern, 40 % nach der Wohnungsgröße.") {
		t.Errorf("Hilfe Heizungskosten bei 60/40 = %q", got)
	}
}

// The help stands where its numbers stand.
func TestAblesungDetail_HilfeNurZurSichtbarenZahl(t *testing.T) {
	db := openTestDB(t)
	id := sichtbarkeitAblesungen(t, db)
	rechte := func(mehr ...store.Recht) []store.Recht {
		return append([]store.Recht{store.RechtAblesungenAnsehen}, mehr...)
	}
	// Stromkosten and Einspeisung stand on the page for everyone who sees it.
	haus := []string{"Stromkosten", "Einspeisevergütung (PV)"}
	kosten := append([]string{"Heizungskosten", "Wasserkosten"}, haus...)
	for _, f := range []struct {
		fall string
		z    *Zugang
		da   []string
	}{
		{"nicht angemeldet ohne Wohnung", zugangBeziehung(store.RolleNichtAngemeldet, 0, rechte(), nil), haus},
		{"nur eigene Wohnung", zugangBeziehung(store.RolleMieter, 2, rechte(store.RechtWohnung2, store.RechtWallboxen), nil), kosten},
		{"beide Wohnungen ohne Wallboxen", zugangBeziehung(store.RolleMieter, 1, rechte(store.RechtWohnung1), []store.Recht{store.RechtWohnung2}), kosten},
		{"beide Wohnungen mit Wallboxen", zugangBeziehung(store.RolleMieter, 1, rechte(store.RechtWohnung1, store.RechtWallboxen), []store.Recht{store.RechtWohnung2}), ablesungHilfen},
	} {
		pruefeHilfen(t, f.fall, ablesungSeite(t, f.z, db, id), ablesungHilfen, f.da...)
	}

	// Without a Wohnung the page has no Heizungskosten to point to.
	gast := ablesungSeite(t, zugangBeziehung(store.RolleNichtAngemeldet, 0, rechte(), nil), db, id)
	if got := hilfen(t, gast, "Stromkosten"); len(got) != 1 || strings.Contains(got[0], "Heizungskosten") {
		t.Errorf("Hilfe Stromkosten ohne Wohnung = %q", got)
	}

	// The first Ablesung has no result, so no number to explain.
	body := ablesungSeite(t, newZugang("", nil), db, id-1)
	mustNotContain(t, body, `class="hilfe-knopf"`)
}

// The warnings about meter readings are explained where they are typed (#633).
func TestAblesungErfassen_HilfeZuDenWarnungen(t *testing.T) {
	got := hilfen(t, wizardBody(t, openTestDB(t)), "Warnungen bei Zählerständen")
	if len(got) != 1 {
		t.Fatalf("Fragezeichen: %d, want 1", len(got))
	}
	for _, want := range []string{"speichern kannst du trotzdem", "Negativer Verbrauch", "mehr als 50 %", "4 frühere Ablesungen", "Verbrauch über X Monate"} {
		if !strings.Contains(got[0], want) {
			t.Errorf("Hilfe ohne %q: %q", want, got[0])
		}
	}
}
