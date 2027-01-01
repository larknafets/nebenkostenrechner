package web

import (
	"database/sql"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The choice of a new Nebenkostenabschlag on GET /abrechnung (#707).

const (
	abschlagHaekchen = "Neuen Abschlag mitschicken"
	hochrechnung     = "Hochrechnung der zwölf Monate"
	neuerAbschlag    = "Neuer Nebenkostenabschlag"
	abschlagQuery    = "?jahr=2026&wohnung=2"
)

// abschlagDB is the demo data up to January 2027, printed on 15 January 2027:
// the tenants of Wohnung 2 pay 300, the Ergebnis of 2026 is a Guthaben of 450.
func abschlagDB(t *testing.T) (*sql.DB, *http.ServeMux) {
	t.Helper()
	setzeHeute(t, 2027, time.January, 15)
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	if _, err := db.Exec(`UPDATE nebenkosten_abschlaege SET wert = 300 WHERE apartment_id = 2`); err != nil {
		t.Fatal(err)
	}
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	setzeGuthaben(t, db, mux, 450)
	return db, mux
}

// wahlTeil is the text of the choice in the Vorschlag panel, "" without one.
func wahlTeil(body string) string {
	return between(body, `id="abschlagswahl">`, "</form>")
}

var (
	reBetragFeld = regexp.MustCompile(`name="betrag"[^>]*value="(\d+)"`)
	reStartWahl  = regexp.MustCompile(`<option value="([^"]*)"( selected)?>([^<]*)</option>`)
)

// wahlRechnung is the text under the choice.
func wahlRechnung(body string) string {
	return text(between(wahlTeil(body), `<p class="rechnung">`, "</p>"))
}

// startWahl are the months one can choose as start, and the chosen one.
func startWahl(body string) (monate []string, gewaehlt string) {
	for _, m := range reStartWahl.FindAllStringSubmatch(wahlTeil(body), -1) {
		monate = append(monate, m[3])
		if m[2] != "" {
			gewaehlt = m[3]
		}
	}
	return monate, gewaehlt
}

func TestAbschlagswahl_Vorbelegt(t *testing.T) {
	_, mux := abschlagDB(t)
	_, body := getAbrechnung(t, mux, abschlagQuery, nil)
	wahl := wahlTeil(body)
	mustContain(t, wahl, abschlagHaekchen, `name="neu" value="1" checked`)
	vorschlag := between(body, `<strong class="betrag">`, "&nbsp;€")
	feld := reBetragFeld.FindStringSubmatch(wahl)
	if feld == nil || feld[1] != vorschlag {
		t.Errorf("Betrag field %v, want the Vorschlag %q", feld, vorschlag)
	}
	monate, gewaehlt := startWahl(body)
	if len(monate) == 0 || monate[0] != gewaehlt {
		t.Errorf("Startmonat %q of %v, want the earliest", gewaehlt, monate)
	}
	mustContain(t, text(wahl), "450 € Guthaben ÷ "+vorschlag+" € = ")
	mustContain(t, text(anschreibenTeil(body)), neuerAbschlag, "beträgt Ihr Abschlag "+vorschlag+" € im Monat, bisher waren es 300 €.")
}

func TestAbschlagswahl_FruehesterStart(t *testing.T) {
	_, mux := abschlagDB(t)
	_, body := getAbrechnung(t, mux, abschlagQuery+"&neu=1&neu=0&betrag=200", nil)

	rechnung := "450 € Guthaben ÷ 200 € = 2 volle Monate (400 €). Januar und Februar 0 €, ab März 200 €. Rest 50 € geht in die nächste Abrechnung."
	mustContain(t, text(wahlTeil(body)), rechnung)
	monate, gewaehlt := startWahl(body)
	if len(monate) != 10 || monate[0] != "März 2027" || gewaehlt != "März 2027" {
		t.Errorf("Startmonat %q of %v, want März to Dezember 2027, März chosen", gewaehlt, monate)
	}

	summe := between(body, "aus dem Verbrauch 2026: ", "&nbsp;€")
	brief := text(anschreibenTeil(body))
	mustContain(t, brief,
		"Ihr Guthaben von 450,00 € wird mit Ihren nächsten Abschlägen verrechnet: Für Januar und Februar 2027 zahlen Sie 0 €, ab März 2027 200 € im Monat. Die übrigen 50,00 € werden in die nächste Abrechnung übernommen.",
		neuerAbschlag+" Ab März 2027 beträgt Ihr Abschlag 200 € im Monat, bisher waren es 300 €. Grundlage sind die erwarteten Kosten eines Jahres von "+summe+" € (Anlage 9). Wann wie viel zu zahlen ist, steht in Anlage 10. Bitte passen Sie Ihren Dauerauftrag an. Mit freundlichen Grüßen")
	pruefeOhneWir(t, brief)

	seite := between(body, `<aside class="abr-seite">`, "</aside>")
	mustContain(t, text(seite), neuerAbschlag+" 200 € im Monat ab März 2027. Zahlungsplan: Anlage 10.")
	if i, j, k := strings.Index(seite, "Saldoberechnung"), strings.Index(seite, neuerAbschlag), strings.Index(seite, "<h3>Hinweise"); i > j || j > k {
		t.Errorf("the paragraph stands not between Saldoberechnung and Hinweise: %d %d %d", i, j, k)
	}
	mustContain(t, seite, `<li value="9">`+hochrechnung+`</li>`, `<li value="10">`+zahlungsplanTitel+`</li>`, `<li value="11">Zählerstände</li>`)

	anlage := text(between(body, `id="anlage-hochrechnung">`, "</section>"))
	mustContain(t, anlage, "Anlage 9: "+hochrechnung, "Monat Verbrauch aus Erwartete Kosten Januar Januar 2026", "Summe "+summe+" €",
		"Ohne Sonderkosten. Preise, Fixkosten und Personenzahl aus der Fixkosteneingabe für Januar 2027. Vorgeschlagener Abschlag: "+summe+" € geteilt durch 12, aufgerundet ")
	mustNotContain(t, anlage, "Vorschlag fällt", "trag sie")
	mustContain(t, planTeil(body), "Januar 2027 0 € Februar 2027 0 € März 2027 200 €", "Guthaben 450,00 €, davon verrechnet 400,00 €, Rest 50,00 €.")
}

func TestAbschlagswahl_SpaetererStart(t *testing.T) {
	db, mux := abschlagDB(t)
	const query = abschlagQuery + "&neu=1&betrag=200&ab=2027-04-01"
	_, body := getAbrechnung(t, mux, query, nil)

	mustContain(t, text(wahlTeil(body)), "Bis März gilt noch 300 €, davon deckt das Guthaben 1 Monat (300 €). Januar 0 €, Februar und März 300 €, ab April 200 €. Rest 150 € geht in die nächste Abrechnung.")
	if _, gewaehlt := startWahl(body); gewaehlt != "April 2027" {
		t.Errorf("Startmonat %q, want April 2027", gewaehlt)
	}
	mustContain(t, text(anschreibenTeil(body)),
		"Für Januar 2027 zahlen Sie 0 €, für Februar und März 2027 300 €, ab April 2027 200 € im Monat. Die übrigen 150,00 €",
		"Ab April 2027 beträgt Ihr Abschlag 200 € im Monat")
	mustContain(t, planTeil(body), "Januar 2027 0 € Februar 2027 300 € März 2027 300 € April 2027 200 €")

	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET du = 1`); err != nil {
		t.Fatal(err)
	}
	brief := anschreibenText(t, mux, query)
	mustContain(t, brief, "zahlst du 0 €", "beträgt dein Abschlag 200 € im Monat", "Bitte pass deinen Dauerauftrag an. Viele Grüße")
	pruefeOhneWir(t, brief)
}

// A later start with a Guthaben that also covers months from the start on: each
// part names its own months.
func TestAbschlagswahl_SpaetererStartGuthabenUeberDenStart(t *testing.T) {
	db, mux := abschlagDB(t)
	setzeGuthaben(t, db, mux, 2700)
	_, body := getAbrechnung(t, mux, abschlagQuery+"&betrag=500&ab=2027-07-01", nil)

	want := "Bis Juni gilt noch 300 €, davon deckt das Guthaben 6 Monate (1.800 €), ab Juli mit 500 € noch 1 Monat (500 €). Januar bis Juli 0 €, ab August 500 €. Rest 400 € geht in die nächste Abrechnung."
	if got := wahlRechnung(body); got != want {
		t.Errorf("Rechnung = %q, want %q", got, want)
	}
}

// A Guthaben above all months of the plan is no division with their number.
func TestAbschlagswahl_GuthabenUeberAlleMonate(t *testing.T) {
	db, mux := abschlagDB(t)
	setzeGuthaben(t, db, mux, 5000)
	_, body := getAbrechnung(t, mux, abschlagQuery+"&betrag=200", nil)

	want := "5.000 € Guthaben decken alle Monate des Plans (12 × 200 € = 2.400 €). Januar bis Dezember 0 €. Rest 2.600 € geht in die nächste Abrechnung."
	if got := wahlRechnung(body); got != want {
		t.Errorf("Rechnung = %q, want %q", got, want)
	}
}

func TestAbschlagswahl_OhneHaekchen(t *testing.T) {
	_, mux := abschlagDB(t)
	_, body := getAbrechnung(t, mux, abschlagQuery+"&neu=0&betrag=200&ab=2027-04-01", nil)

	wahl := wahlTeil(body)
	mustContain(t, wahl, abschlagHaekchen)
	mustNotContain(t, wahl, "checked", `name="betrag"`, `name="ab"`)
	mustContain(t, text(wahl), "450 € Guthaben ÷ 300 € = 1 voller Monat (300 €). Januar 0 €, ab Februar 300 €. Rest 150 € geht in die nächste Abrechnung.")
	mustContain(t, text(anschreibenTeil(body)), "Für Januar 2027 zahlen Sie 0 €, ab Februar 2027 300 € im Monat wie bisher. Die übrigen 150,00 €")
	mustContain(t, planTeil(body), "Januar 2027 0 € Februar 2027 300 €")
	mustNotContain(t, body, hochrechnung, `id="anlage-hochrechnung"`, "Dauerauftrag")
	mustNotContain(t, between(body, `<aside class="abr-seite">`, "</aside>"), neuerAbschlag)
}

// A Betrag that is none counts as the suggested one.
func TestAbschlagswahl_UngueltigerBetrag(t *testing.T) {
	_, mux := abschlagDB(t)
	_, body := getAbrechnung(t, mux, abschlagQuery, nil)
	vorschlag := between(body, `<strong class="betrag">`, "&nbsp;€")
	for _, betrag := range []string{"0", "-5", "12,5", "abc"} {
		_, body := getAbrechnung(t, mux, abschlagQuery+"&betrag="+betrag, nil)
		mustContain(t, text(anschreibenTeil(body)), "beträgt Ihr Abschlag "+vorschlag+" € im Monat")
	}
}

// Without a Guthaben the choice stays, nothing is set off.
func TestAbschlagswahl_Nachzahlung(t *testing.T) {
	db, mux := abschlagDB(t)
	setzeGuthaben(t, db, mux, -50)
	_, body := getAbrechnung(t, mux, abschlagQuery+"&betrag=200&ab=2027-03-01", nil)

	if got := wahlRechnung(body); got != "Januar und Februar 300 €, ab März 200 €." {
		t.Errorf("Rechnung = %q", got)
	}
	mustContain(t, text(anschreibenTeil(body)), "Die Nachzahlung beträgt 50,00 €.", "Ab März 2027 beträgt Ihr Abschlag 200 €")
	mustContain(t, planTeil(body), "Januar 2027 300 € Februar 2027 300 € März 2027 200 €", "Der Betrag gilt bis zur nächsten Abrechnung.")
	mustNotContain(t, planTeil(body), "Guthaben")
}

// The choice needs a Vorschlag and a running tenancy that still has a month to
// pay.
func TestAbschlagswahl_NichtAngeboten(t *testing.T) {
	db, mux := abschlagDB(t)
	ohne := func(name, query string) string {
		t.Helper()
		status, body := getAbrechnung(t, mux, query, nil)
		if status != http.StatusOK {
			t.Fatalf("%s: status = %d", name, status)
		}
		if strings.Contains(body, abschlagHaekchen) || strings.Contains(body, `id="anlage-hochrechnung"`) || strings.Contains(text(anschreibenTeil(body)), neuerAbschlag) {
			t.Errorf("%s offers a new Abschlag", name)
		}
		return body
	}
	ohne("older year", "?jahr=2025&wohnung=2")
	ohne("part of the year", abschlagQuery+"&teil=1&von=10&bis=12")

	// Printed in the last month of the tenancy there is no month left to pay.
	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET auszug = '2027-03-01' WHERE apartment_id = 2`); err != nil {
		t.Fatal(err)
	}
	setzeHeute(t, 2027, time.March, 10)
	mustContain(t, text(anschreibenTeil(ohne("moving out", abschlagQuery))), kontoBitte)

	// The tenancy is over.
	setzeHeute(t, 2027, time.April, 10)
	ohne("moved out", abschlagQuery)
}

// Without a bisheriger Abschlag a later start still says what the Guthaben
// covers from it on.
func TestAbschlagswahl_SpaetererStartOhneBisherigenAbschlag(t *testing.T) {
	db, mux := abschlagDB(t)
	if _, err := db.Exec(`UPDATE nebenkosten_abschlaege SET wert = 0 WHERE apartment_id = 2`); err != nil {
		t.Fatal(err)
	}
	setzeGuthaben(t, db, mux, 450)
	_, body := getAbrechnung(t, mux, abschlagQuery+"&betrag=200&ab=2027-05-01", nil)

	want := "Ab Mai deckt das Guthaben 2 Monate mit 200 € (400 €). Januar bis Juni 0 €, ab Juli 200 €. Rest 50 € geht in die nächste Abrechnung."
	if got := wahlRechnung(body); got != want {
		t.Errorf("Rechnung = %q, want %q", got, want)
	}
}
