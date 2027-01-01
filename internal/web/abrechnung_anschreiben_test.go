package web

import (
	"database/sql"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Anschreiben in front of the Abrechnung of a rented apartment (#705).

// setzeHeute fixes the day of printing.
func setzeHeute(t *testing.T, jahr int, monat time.Month, tag int) {
	t.Helper()
	orig := uhr
	uhr = func() time.Time { return time.Date(jahr, monat, tag, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { uhr = orig })
}

// anschreibenTeil is the HTML of the Anschreiben, "" without one.
func anschreibenTeil(body string) string {
	return between(body, `id="anschreiben">`, `<div class="panel abrechnung"`)
}

// anschreibenText requests the Abrechnung and returns the text of its
// Anschreiben, which has to be there.
func anschreibenText(t *testing.T, mux *http.ServeMux, query string) string {
	t.Helper()
	status, body := getAbrechnung(t, mux, query, nil)
	if status != http.StatusOK {
		t.Fatalf("%s: status = %d: %s", query, status, body)
	}
	teil := anschreibenTeil(body)
	if teil == "" {
		t.Fatalf("%s: no Anschreiben", query)
	}
	return text(teil)
}

func TestAnschreiben_Nachzahlung(t *testing.T) {
	setzeHeute(t, 2027, time.January, 15)
	mux := vermieterMux(t, teiljahrDB(t, true), openTestDB(t), "", "")

	_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
	ergebnis := text(between(body, `<span class="betrag nachzahlung">`, "</span>"))
	betrag := strings.TrimPrefix(ergebnis, "- ")
	if betrag == "" || betrag == ergebnis {
		t.Fatalf("scenario has no Nachzahlung: %q", ergebnis)
	}

	brief := anschreibenText(t, mux, "?jahr=2026&wohnung=2")
	mustContain(t, brief,
		"Max Mustermann · Hauptstraße 5 Erika Beispiel Beispielweg 1",
		"15.01.2027",
		"Nebenkostenabrechnung 2026",
		"Wohnung 2, Beispielweg 1, 15.09.2026 bis 31.12.2026",
		"Guten Tag Erika Beispiel,",
		"anbei erhalten Sie Ihre Nebenkostenabrechnung für 2026.",
		"Nachzahlung "+ergebnis,
		"Die Nachzahlung beträgt "+betrag+". Bitte überweisen Sie den Betrag innerhalb von 30 Tagen.",
		"Mit freundlichen Grüßen Max Mustermann")
	// Without IBAN, Telefon and E-Mail nothing of them stays.
	mustNotContain(t, brief, "auf dieses Konto", "Kontoinhaber", "IBAN", "Verwendungszweck", "Telefon", "E-Mail", "Neuer Nebenkostenabschlag")
}

// mietverhaeltnisDu replaces the tenancy of Wohnung 2 by one addressed with
// "du", through the form of /stammdaten.
func mietverhaeltnisDu(t *testing.T, mux *http.ServeMux, db *sql.DB, vornamen string) {
	t.Helper()
	if _, err := db.Exec(`DELETE FROM mietverhaeltnisse`); err != nil {
		t.Fatal(err)
	}
	form := mvForm("2", "Anna Muster und Ben Beispiel", "2000-01", "")
	form.Set("anrede", "du")
	form.Set("vornamen", vornamen)
	mvAnlegen(t, mux, nil, form)
}

// kontaktForm is a submission of /stammdaten with the data under the letter.
func kontaktForm() url.Values {
	return stammdatenForm(url.Values{
		"status_1": {"eigennutzung"}, "vermieter_name": {"Max Mustermann"}, "vermieter_anschrift": {"Hauptstraße 5"},
		"objekt_anschrift": {"Beispielweg 1"}, "iban": {"DE00 1234"}, "telefon": {" 01234 567890 "}, "email": {"post@example.com"},
	})
}

// pruefeOhneWir: no text of the Anschreiben speaks as "wir", "uns" or "ich".
func pruefeOhneWir(t *testing.T, brief string) {
	t.Helper()
	for _, wort := range strings.FieldsFunc(brief, func(r rune) bool { return !unicode.IsLetter(r) }) {
		if w := strings.ToLower(wort); w == "wir" || w == "uns" || w == "ich" {
			t.Errorf("the Anschreiben says %q: %s", wort, brief)
		}
	}
}

func TestAnschreiben_DuMitKontaktUndKonto(t *testing.T) {
	setzeHeute(t, 2027, time.January, 15)
	db := teiljahrDB(t, true)
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	mietverhaeltnisDu(t, mux, db, "Anna und Ben")
	if w := postPfad(t, mux, nil, "/stammdaten", mitStand(t, db, store.EintragStammdaten, 0, kontaktForm())); w.Code != http.StatusFound {
		t.Fatalf("POST /stammdaten: %d: %s", w.Code, w.Body.String())
	}
	mustContain(t, seite(t, mux, nil, "/stammdaten"),
		`name="telefon" inputmode="tel" value="01234 567890"`, `name="email" inputmode="email" value="post@example.com"`,
		`name="vornamen" value="Anna und Ben"`, `<option value="du" selected>`)

	brief := anschreibenText(t, mux, "?jahr=2026&wohnung=2")
	mustContain(t, brief,
		"Hallo Anna und Ben,",
		"anbei bekommst du deine Nebenkostenabrechnung für 2026.",
		"Deine Kosten", "Deine Vorauszahlungen",
		"Bitte überweise den Betrag innerhalb von 30 Tagen auf dieses Konto. Kontoinhaber: Max Mustermann IBAN: DE00 1234 Verwendungszweck: Nebenkosten 2026 Wohnung 2",
		"Viele Grüße Max Mustermann Telefon: 01234 567890 · E-Mail: post@example.com")
	pruefeOhneWir(t, brief)

	// Without Vornamen the first word of the name.
	mietverhaeltnisDu(t, mux, db, "")
	mustContain(t, anschreibenText(t, mux, "?jahr=2026&wohnung=2"), "Hallo Anna,")

	// Only E-Mail: Telefon is gone with its label.
	if _, err := db.Exec(`UPDATE haus SET telefon = ''`); err != nil {
		t.Fatal(err)
	}
	brief = anschreibenText(t, mux, "?jahr=2026&wohnung=2")
	mustContain(t, brief, "Max Mustermann E-Mail: post@example.com")
	mustNotContain(t, brief, "Telefon", "·  E-Mail")
}

// A save in between makes a form stale, also if it changed only a new field.
func TestAnschreiben_FelderZaehlenFuerVeralteteSeiten(t *testing.T) {
	db := teiljahrDB(t, true)
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	stammdaten := seite(t, mux, nil, "/stammdaten")
	stammdatenStand := between(stammdaten, `name="stand" value="`, `"`)
	id := mvListe(t, db)[0].ID
	pfad := "/stammdaten/mietverhaeltnisse/" + strconv.FormatInt(id, 10)
	mvStand := between(between(stammdaten, `action="`+pfad+`"`, "</form>"), `name="stand" value="`, `"`)

	for _, stmt := range []string{`UPDATE haus SET telefon = '1'`, `UPDATE mietverhaeltnisse SET vornamen = 'Anna'`} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	form := kontaktForm()
	form.Set("stand", stammdatenStand)
	mv := mvForm("2", "Erika Beispiel", "2000-01", "")
	mv.Set("stand", mvStand)
	for ziel, f := range map[string]url.Values{"/stammdaten": form, pfad: mv} {
		if w := postPfad(t, mux, nil, ziel, f); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), veraltetText) {
			t.Errorf("POST %s: %d: %s", ziel, w.Code, w.Body.String())
		}
	}
}

// demoDBMitBeidenMietern is the demo data as seeded, both Wohnungen rented
// since August 2023.
func demoDBMitBeidenMietern(t *testing.T) *sql.DB {
	t.Helper()
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	return db
}

var (
	saldoZeile = regexp.MustCompile(`<td data-l="([^"]+)">[^<]*</td><td[^>]*>([^<]*)</td>`)
	briefZeile = regexp.MustCompile(`<tr[^>]*><td>([^<]+)</td><td>([^<]*)</td></tr>`)
)

// betraege are the label and amount of every row of a table.
func betraege(muster *regexp.Regexp, tabelle string) map[string]string {
	out := map[string]string{}
	for _, m := range muster.FindAllStringSubmatch(tabelle, -1) {
		out[m[1]] = strings.ReplaceAll(m[2], "&nbsp;", " ")
	}
	return out
}

// cent reads "- 1.234,56 €" as -123456.
func cent(t *testing.T, betrag string) int {
	t.Helper()
	n, err := strconv.Atoi(strings.NewReplacer("€", "", " ", "", ".", "", ",", "").Replace(betrag))
	if err != nil {
		t.Fatalf("Betrag %q: %v", betrag, err)
	}
	return n
}

func ergebnisWort(saldo string) string {
	if strings.HasPrefix(saldo, "- ") {
		return "Nachzahlung"
	}
	return "Guthaben"
}

// The overview has the amounts of the Saldoberechnung, Übertrag Vorjahre in a
// row of its own, the costs in one line.
func TestAnschreiben_UebersichtWieSaldoberechnung(t *testing.T) {
	db := demoDBMitBeidenMietern(t)
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	for _, query := range []string{"?jahr=2025&wohnung=1", "?jahr=2025&wohnung=2"} {
		_, body := getAbrechnung(t, mux, query, nil)
		saldo := betraege(saldoZeile, between(body, "<h3>Saldoberechnung</h3>", "</table>"))
		// The demo addresses Wohnung 1 with "du".
		brief := betraege(briefZeile, strings.ReplaceAll(anschreibenTeil(body), "<td>Deine ", "<td>Ihre "))

		kosten := 0
		for label, betrag := range saldo {
			wort, _, _ := strings.Cut(label, " ")
			switch wort {
			case "Betriebskosten", "Strom", "Wallbox":
				kosten += cent(t, betrag)
				continue
			case "Vorauszahlungen":
				label = "Ihre Vorauszahlungen"
			case "Ergebnis": // the letter names it Guthaben or Nachzahlung
				label = ergebnisWort(betrag)
			}
			if got := brief[label]; got != betrag {
				t.Errorf("%s: %s %q, want %q", query, label, got, betrag)
			}
		}
		if got := cent(t, brief["Ihre Kosten"]); got != kosten {
			t.Errorf("%s: Kosten %d Cent, want %d", query, got, kosten)
		}
		if saldo["Übertrag Vorjahre"] == "" || len(brief) < 4 {
			t.Errorf("%s: rows %v, Saldoberechnung %v", query, brief, saldo)
		}
	}
}

func TestAnschreiben_NurImLetztenJahrEineZahlungsaufforderung(t *testing.T) {
	setzeHeute(t, 2026, time.October, 15)
	db := demoDBMitBeidenMietern(t)
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	const bitte = "Bitte überweisen Sie"

	if _, err := db.Exec(`UPDATE nebenkosten_abschlaege SET wert = 0`); err != nil {
		t.Fatal(err)
	}
	mustContain(t, anschreibenText(t, mux, "?jahr=2025&wohnung=2"), "Die Nachzahlung beträgt", bitte, "auf dieses Konto", "IBAN: DE00")
	aelter := anschreibenText(t, mux, "?jahr=2024&wohnung=2")
	mustContain(t, aelter, "Nachzahlung", "Mit freundlichen Grüßen")
	mustNotContain(t, aelter, "Die Nachzahlung beträgt", bitte, "IBAN")

	if _, err := db.Exec(`UPDATE nebenkosten_abschlaege SET wert = 10000`); err != nil {
		t.Fatal(err)
	}
	guthaben := anschreibenText(t, mux, "?jahr=2025&wohnung=2")
	mustContain(t, guthaben, "Guthaben")
	mustNotContain(t, guthaben, "Nachzahlung", bitte, "IBAN")
}

func TestAnschreiben_Ausgeglichen(t *testing.T) {
	db := teiljahrDB(t, true)
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
	offen := cent(t, text(between(body, `<span class="betrag nachzahlung">`, "</span>")))
	if _, err := db.Exec(`INSERT INTO einmalzahlungen (fixkosten_eingabe_id, apartment_id, wert)
		SELECT id, 2, ? FROM fixkosten_eingaben WHERE monat = '2026-12-01'`, float64(-offen)/100); err != nil {
		t.Fatal(err)
	}
	brief := anschreibenText(t, mux, "?jahr=2026&wohnung=2")
	mustContain(t, brief, "Einmalzahlungen", "Ausgeglichen 0,00 €")
	mustNotContain(t, brief, "Die Nachzahlung beträgt", "IBAN")
}

// After a move-out the window has the new address, the subject line the one of
// the house. In the month of the Auszug the tenants still live there.
func TestAnschreiben_NachAuszugDieObjektanschrift(t *testing.T) {
	db := teiljahrDB(t, true)
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET anschrift = 'Neue Straße 1' || char(10) || '99999 Neustadt', auszug = '2026-12-01'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE haus SET objekt_anschrift = 'Objektweg 9'`); err != nil {
		t.Fatal(err)
	}
	for tag, want := range map[time.Month]string{
		time.December: "Wohnung 2, Neue Straße 1, 99999 Neustadt, 15.09.2026",
		time.January:  "Wohnung 2, Objektweg 9, 15.09.2026",
	} {
		jahr := 2026
		if tag == time.January {
			jahr = 2027
		}
		setzeHeute(t, jahr, tag, 20)
		mustContain(t, anschreibenText(t, mux, "?jahr=2026&wohnung=2"), "Erika Beispiel Neue Straße 1 99999 Neustadt", want)
	}
}

func TestAnschreiben_WannEsFehlt(t *testing.T) {
	mux := demoMux(t)
	for name, query := range map[string]string{
		"interne Übersicht": "?jahr=2025&wohnung=1",
		"Monatsbereich":     "?jahr=2025&wohnung=2&teil=1&von=1&bis=6",
		"Steuerübersicht":   "?art=steuer&jahr=2025",
	} {
		_, body := getAbrechnung(t, mux, query, nil)
		if strings.Contains(body, `id="anschreiben"`) {
			t.Errorf("%s shows an Anschreiben", name)
		}
	}

	db := demoDBMitBeidenMietern(t)
	if _, err := db.Exec(`UPDATE fixkosten_eingaben SET strompreis = NULL WHERE monat = '2024-05-01'`); err != nil {
		t.Fatal(err)
	}
	_, body := getAbrechnung(t, vermieterMux(t, db, openTestDB(t), "", ""), "?jahr=2025&wohnung=2", nil)
	if strings.Contains(body, `id="anschreiben"`) {
		t.Error("an Anschreiben without a Ergebnis")
	}
	mustContain(t, body, "<li>Kein Anschreiben, das Ergebnis ist nicht berechenbar. Übertrag nicht berechenbar: ")
}
