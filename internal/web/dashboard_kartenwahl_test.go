package web

import (
	"html"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The choice of a Mietverhaeltnis on the Jahreskarte (#676), on the pages over
// the mux.

// kartenwahlKarte is the Jahreskarte of the apartment, without the running
// number of its help texts.
func kartenwahlKarte(t *testing.T, body, wohnung string) string {
	t.Helper()
	for _, teil := range strings.Split(body, `<div class="panel stat-card">`)[1:] {
		karte, _, _ := strings.Cut(teil, `<div class="wohnung-auswahl">`)
		karte, _, _ = strings.Cut(karte, `<div class="grid dash-haus">`)
		if strings.Contains(karte, "<strong>"+wohnung+"</strong>") {
			return reSichtHilfeID.ReplaceAllString(karte, "hilfe")
		}
	}
	t.Fatalf("keine Jahreskarte von %s", wohnung)
	return ""
}

// kartenwahlRest is what a choice must leave alone below the cards: the house
// cards and the Monatsübersicht.
func kartenwahlRest(body string) string {
	rest := between(body, `<div class="grid dash-haus">`, "<script>")
	return reSichtHilfeID.ReplaceAllString(rest, "hilfe")
}

// kartenwahlSumme are the combined costs of the months of the Monatsübersicht,
// as the card writes them.
func kartenwahlSumme(verlauf map[string]wechselZeile, monate ...string) string {
	var summe float64
	for _, m := range monate {
		summe += verlauf[m].kosten
	}
	return `<div class="stat-value">` + formatEuroDE(calc.Round2(summe)) + `&nbsp;€`
}

var reKartenwahlSaldo = regexp.MustCompile(`(?s)<span class="label">(Guthaben|Nachzahlung)</span>.*?<div class="amount">([^<]*)&nbsp;€`)

// kartenwahlSaldo is the Guthaben (positive) or Nachzahlung of a card.
func kartenwahlSaldo(t *testing.T, karte string) float64 {
	t.Helper()
	m := reKartenwahlSaldo.FindStringSubmatch(karte)
	if m == nil {
		t.Fatalf("Karte ohne Saldo:\n%s", karte)
	}
	betrag := math.Abs(deZahl(t, m[2]))
	if m[1] == "Nachzahlung" {
		return -betrag
	}
	return betrag
}

var (
	reKartenwahlKosten   = regexp.MustCompile(`<div class="stat-value">([^<]*)&nbsp;€`)
	reKartenwahlUmgelegt = regexp.MustCompile(`<span class="amount">([^<]*)&nbsp;€</span> bereits umgelegt`)
	reAbrechnungPosten   = regexp.MustCompile(`<td class="r">(- )?([0-9.,]+)&nbsp;€`)
	reAbrechnungSonder   = regexp.MustCompile(`(?s)<td data-l="Position">Sonderkosten<br>.*?data-l="Betrag">([^<]*)&nbsp;€`)
)

// kartenwahlKosten compares the costs of a card with those of the
// Jahresabrechnung: its sum with Betriebskosten plus Strom (the lines above the
// Vorauszahlungen), the umgelegte Sonderkosten with their row.
func kartenwahlKosten(t *testing.T, karte, abrechnung string) {
	t.Helper()
	posten := reAbrechnungPosten.FindAllStringSubmatch(between(abrechnung, "<h3>Saldoberechnung</h3>", `data-l="Vorauszahlungen"`), -1)
	summe := reKartenwahlKosten.FindStringSubmatch(karte)
	if len(posten) < 2 || summe == nil {
		t.Fatalf("Kosten fehlen: Abrechnung %q, Karte %q", posten, summe)
	}
	var want float64
	for _, p := range posten {
		betrag := deZahl(t, p[2])
		if p[1] != "" {
			betrag = -betrag
		}
		want += betrag
	}
	if got := deZahl(t, summe[1]); got != calc.Round2(want) {
		t.Errorf("Kosten %.2f, want %.2f wie in der Abrechnung", got, calc.Round2(want))
	}
	betrag := func(re *regexp.Regexp, s string) float64 {
		if m := re.FindStringSubmatch(s); m != nil {
			return deZahl(t, m[1])
		}
		return 0
	}
	if got, want := betrag(reKartenwahlUmgelegt, karte), betrag(reAbrechnungSonder, abrechnung); got != want {
		t.Errorf("Sonderkosten %.2f, want %.2f wie in der Abrechnung", got, want)
	}
}

func TestKartenwahl_Eintraege(t *testing.T) {
	mux, db := wechselDB(t)
	vorzeit, neu := abrechnungMvID(t, db, "Viktoria Vorzeit"), abrechnungMvID(t, db, "Nora Neu")
	body := seite(t, mux, nil, "/dashboard")
	mustContain(t, kartenwahlKarte(t, body, "Wohnung 2"),
		`name="kartenwahl2"`,
		`<option value="">Mieter:in im gewählten Monat</option>`,
		`<option value="alles">Alle Monate zusammen</option>`,
		`<option value="`+vorzeit+`">Viktoria Vorzeit, Oktober 2024 bis Januar 2025</option>`,
		`<option value="`+neu+`">Nora Neu, ab März 2025</option>`)
	// Wohnung 1 has no Mietverhältnis, so there is nothing to choose.
	mustNotContain(t, body, "kartenwahl1")
}

// Every entry starts with a capital letter, also one without a name.
func TestKartenwahl_EintragOhneName(t *testing.T) {
	mux, db := wechselDB(t)
	m := mvListe(t, db)[0]
	m.Name = ""
	if _, err := store.SaveMietverhaeltnis(db, m); err != nil {
		t.Fatal(err)
	}
	mustContain(t, kartenwahlKarte(t, seite(t, mux, nil, "/dashboard"), "Wohnung 2"), ">Ohne Name, Oktober 2024 bis Januar 2025</option>")
}

// The figures of a chosen Mietverhaeltnis are those of its Jahresabrechnung and
// of its months, and nothing else changes.
func TestKartenwahl_WieAbrechnung(t *testing.T) {
	mux, db := abrechnungWechselDB(t)
	ids := map[string]string{"vorzeit": abrechnungMvID(t, db, "Viktoria Vorzeit"), "neu": abrechnungMvID(t, db, "Nora Neu")}
	ohne := seite(t, mux, nil, "/dashboard")
	verlauf := wechselVerlauf(t, ohne, 2)

	for _, c := range []struct {
		jahr, mv, abrechnung string
		monate               []string
		want                 []string
	}{
		{"", "vorzeit", "jahr=2025", []string{"Jan 2025"},
			[]string{`<div class="amount">1.319,39&nbsp;€`, `<span class="amount">431,43&nbsp;€</span> trägt`}},
		{"2024", "vorzeit", "jahr=2024", []string{"Okt 2024", "Nov 2024", "Dez 2024"},
			[]string{`<div class="amount">3.942,01&nbsp;€`, `<span class="amount">419,41&nbsp;€</span> bereits umgelegt`}},
		{"", "neu", "jahr=2025&teil=1&von=3&bis=4", []string{"Mär 2025", "Apr 2025"},
			[]string{`<div class="amount">1.800,00&nbsp;€`}},
	} {
		query := "?kartenwahl2=" + ids[c.mv]
		if c.jahr != "" {
			query += "&jahr=" + c.jahr
		}
		body := seite(t, mux, nil, "/dashboard"+query)
		karte := kartenwahlKarte(t, body, "Wohnung 2")
		mustContain(t, karte, append(c.want, kartenwahlSumme(verlauf, c.monate...), `<option value="`+ids[c.mv]+`" selected>`)...)
		mustNotContain(t, karte, "Zeigt ")

		_, abrechnung := getAbrechnung(t, mux, "?wohnung=2&"+c.abrechnung+"&mietverhaeltnis="+ids[c.mv], nil)
		if got, want := kartenwahlSaldo(t, karte), abrechnungErgebnis(t, abrechnung); got != want {
			t.Errorf("%s: Saldo %.2f, want %.2f wie in der Abrechnung", query, got, want)
		}
		kartenwahlKosten(t, karte, abrechnung)

		vorher := seite(t, mux, nil, "/dashboard?jahr="+c.jahr)
		if got, want := kartenwahlKarte(t, body, "Wohnung 1"), kartenwahlKarte(t, vorher, "Wohnung 1"); got != want {
			t.Errorf("%s: Karte Wohnung 1 changed:\n%s", query, got)
		}
		if got, want := kartenwahlRest(body), kartenwahlRest(vorher); got != want || got == "" {
			t.Errorf("%s: below the cards changed", query)
		}
	}
}

// A former Mietverhaeltnis of an apartment in Eigennutzung counts with the rules
// of Vermietung, and the card still says what the apartment is today.
func TestKartenwahl_Eigennutzung(t *testing.T) {
	mux, db := abrechnungWechselDB(t)
	saveStammdaten(t, db, func(s *store.StammdatenSave) { s.Flags.StromWeiterberechnen = false })
	fremdBeende(t, db, "2025-04-01")
	setStatus(t, db, 2, store.StatusEigennutzung)
	vorzeit := abrechnungMvID(t, db, "Viktoria Vorzeit")

	ohne := seite(t, mux, nil, "/dashboard")
	body := seite(t, mux, nil, "/dashboard?kartenwahl2="+vorzeit)
	karte := kartenwahlKarte(t, body, "Wohnung 2")
	mustContain(t, karte, "Eigennutzung</span>",
		`<div class="amount">1.319,39&nbsp;€`,
		kartenwahlSumme(wechselVerlauf(t, ohne, 2), "Jan 2025"))
	_, abrechnung := getAbrechnung(t, mux, "?wohnung=2&jahr=2025&mietverhaeltnis="+vorzeit, nil)
	if got, want := kartenwahlSaldo(t, karte), abrechnungErgebnis(t, abrechnung); got != want {
		t.Errorf("Saldo %.2f, want %.2f wie in der Abrechnung", got, want)
	}
	// The help of the view "Abschlag" stays, although the card has a Saldo now.
	if kartenwahlRest(body) != kartenwahlRest(ohne) {
		t.Error("below the cards changed")
	}
}

// Without a month in the shown range the card shows the last year of the
// Mietverhaeltnis and names it, without any month it says so.
func TestKartenwahl_AusserhalbDesZeitraums(t *testing.T) {
	mux, db := wechselDB(t)
	neu := abrechnungMvID(t, db, "Nora Neu")
	verlauf := wechselVerlauf(t, seite(t, mux, nil, "/dashboard"), 2)

	for _, query := range []string{"jahr=2024", "bis=2025-01-01", "jahr=2024&bis=2024-11-01"} {
		body := seite(t, mux, nil, "/dashboard?"+query+"&kartenwahl2="+neu)
		mustContain(t, kartenwahlKarte(t, body, "Wohnung 2"), "Zeigt März 2025 bis April 2025.",
			kartenwahlSumme(verlauf, "Mär 2025", "Apr 2025"), `<div class="amount">1.800,00&nbsp;€`)
		// The header and the other apartment stay.
		vorher := seite(t, mux, nil, "/dashboard?"+query)
		if got, want := between(body, "<h2>", "</h2>"), between(vorher, "<h2>", "</h2>"); got != want {
			t.Errorf("%s: heading %q, want %q", query, got, want)
		}
		if got, want := kartenwahlKarte(t, body, "Wohnung 1"), kartenwahlKarte(t, vorher, "Wohnung 1"); got != want {
			t.Errorf("%s: Karte Wohnung 1 changed:\n%s", query, got)
		}
	}
	// A month in the range: the chosen one limits as usual.
	karte := kartenwahlKarte(t, seite(t, mux, nil, "/dashboard?bis=2025-03-01&kartenwahl2="+neu), "Wohnung 2")
	mustContain(t, karte, kartenwahlSumme(verlauf, "Mär 2025"))
	mustNotContain(t, karte, "Zeigt ")

	// Its last month ends the year shown.
	fremdBeende(t, db, "2025-03-01")
	karte = kartenwahlKarte(t, seite(t, mux, nil, "/dashboard?jahr=2024&kartenwahl2="+neu), "Wohnung 2")
	mustContain(t, karte, "Zeigt März 2025.", kartenwahlSumme(verlauf, "Mär 2025"))

	paul, err := store.SaveMietverhaeltnis(db, store.Mietverhaeltnis{ApartmentID: 2, Name: "Paul Danach", Einzug: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	karte = kartenwahlKarte(t, seite(t, mux, nil, "/dashboard?kartenwahl2="+strconv.FormatInt(paul, 10)), "Wohnung 2")
	mustContain(t, karte, "Noch keine Daten für dieses Mietverhältnis.", `name="kartenwahl2"`)
	mustNotContain(t, karte, "stat-value", "Guthaben", "Nachzahlung", "Miete</div>", "Sonderkosten</span>", "Zeigt ")
}

var (
	reKartenwahlLink = regexp.MustCompile(`<a (?:class="zeit-p[^"]*" )?href="(\?[^"]*)"`)
	reKartenwahlFeld = regexp.MustCompile(`<input type="hidden" name="([^"]*)" value="([^"]*)">`)
)

// The choice is in the address, per apartment: the year arrows, the timeline and
// the selection of the other apartment keep it.
func TestKartenwahl_BleibtInDerAdresse(t *testing.T) {
	mux, db := wechselDB(t)
	eins, err := store.SaveMietverhaeltnis(db, store.Mietverhaeltnis{ApartmentID: 1, Name: "Emil Eins", Einzug: "2024-10-01", Auszug: "2025-04-01"})
	if err != nil {
		t.Fatal(err)
	}
	w1, w2 := strconv.FormatInt(eins, 10), abrechnungMvID(t, db, "Viktoria Vorzeit")

	body := seite(t, mux, nil, "/dashboard?jahr=2024&bis=2024-11-01&kartenwahl1="+w1+"&kartenwahl2="+w2)
	links := reKartenwahlLink.FindAllStringSubmatch(body, -1)
	// One year arrow and three months.
	if len(links) != 4 {
		t.Fatalf("links %q", links)
	}
	for _, l := range links {
		ziel := seite(t, mux, nil, "/dashboard"+html.UnescapeString(l[1]))
		mustContain(t, ziel, `<option value="`+w1+`" selected>`, `<option value="`+w2+`" selected>`)
	}
	for wohnung, want := range map[string]string{
		"Wohnung 1": "bis=2024-11-01 jahr=2024 kartenwahl2=" + w2,
		"Wohnung 2": "bis=2024-11-01 jahr=2024 kartenwahl1=" + w1,
	} {
		var felder []string
		for _, f := range reKartenwahlFeld.FindAllStringSubmatch(kartenwahlKarte(t, body, wohnung), -1) {
			felder = append(felder, f[1]+"="+f[2])
		}
		if got := strings.Join(felder, " "); got != want {
			t.Errorf("%s: hidden fields %q, want %q", wohnung, got, want)
		}
	}
	// Nothing is stored: the plain page has no choice again.
	mustNotContain(t, seite(t, mux, nil, "/dashboard"), `" selected>Emil`, `" selected>Viktoria`, `type="hidden" name="kartenwahl`)
}

// An unknown value and the Mietverhaeltnis of the other apartment pick nothing.
func TestKartenwahl_UnbekannteAngabe(t *testing.T) {
	mux, db := wechselDB(t)
	vorzeit := abrechnungMvID(t, db, "Viktoria Vorzeit")
	lies := func(query string) string {
		return reSichtHilfeID.ReplaceAllString(seite(t, mux, nil, "/dashboard"+query), "hilfe")
	}
	ohne := lies("?jahr=2024")
	for _, wahl := range []string{"kartenwahl2=999", "kartenwahl2=quatsch", "kartenwahl2=", "kartenwahl1=" + vorzeit, "kartenwahl1=alles"} {
		if lies("?jahr=2024&"+wahl) != ohne {
			t.Errorf("%s changes the page", wahl)
		}
	}
}

// Mieter and logged out get no selection and nothing more, whatever the address
// says.
func TestKartenwahl_NurVermieter(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	vorzeit, neu := abrechnungMvID(t, db, "Viktoria Vorzeit"), abrechnungMvID(t, db, "Nora Neu")
	queries := []string{"?kartenwahl2=" + vorzeit, "?kartenwahl2=" + neu + "&jahr=2024", "?kartenwahl1=" + vorzeit, "?kartenwahl2=alles"}
	for _, rolle := range []string{"mieter2", "mieter1", "ausgeloggt"} {
		for _, query := range queries {
			lies := func(q string) string {
				w := getMitCookies(t, mux, "/dashboard"+q, cookies[rolle])
				if w.Code != http.StatusOK {
					t.Fatalf("%s %s: %d", rolle, q, w.Code)
				}
				return reSichtHilfeID.ReplaceAllString(w.Body.String(), "hilfe")
			}
			// The year stays in the address, only the choice goes.
			jahr := ""
			if strings.Contains(query, "jahr=2024") {
				jahr = "?jahr=2024"
			}
			body := lies(query)
			if body != lies(jahr) {
				t.Errorf("%s: %s changes the page", rolle, query)
			}
			mustNotContain(t, body, `class="kartenwahl"`, "kartenwahl1", "kartenwahl2", "Viktoria Vorzeit")
		}
	}
	// The pages are not empty, and the Vermieter:in gets the selection there.
	mustContain(t, seite(t, mux, cookies["mieter2"], "/dashboard"+queries[0]), `class="panel stat-card"`)
	mustContain(t, seite(t, mux, cookies["vermieter"], "/dashboard"+queries[0]), `name="kartenwahl2"`, `selected>Viktoria Vorzeit`)
}

func TestKartenwahl_Demo(t *testing.T) {
	mux := vermieterMux(t, openTestDB(t), openTestDB(t), "", "")
	demo := demoLoginCookies(t, mux)
	mustContain(t, seite(t, mux, demo, "/dashboard"), `name="kartenwahl1"`, `name="kartenwahl2"`, "Erika Beispiel")
}
