package web

import (
	"html"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The entry "alles" of the selection (#677), on the pages over the mux.

// "alles" sums every month of the shown range, its Saldo those of the
// Mietverhaeltnisse there, and nothing else changes.
func TestKartenwahlAlles(t *testing.T) {
	mux, db := abrechnungWechselDB(t)
	ergebnis := func(query, name string) float64 {
		_, body := getAbrechnung(t, mux, "?wohnung=2&"+query+"&mietverhaeltnis="+abrechnungMvID(t, db, name), nil)
		return abrechnungErgebnis(t, body)
	}
	verlauf := wechselVerlauf(t, seite(t, mux, nil, "/dashboard"), 2)
	vorzeit2025 := ergebnis("jahr=2025", "Viktoria Vorzeit")

	for _, c := range []struct {
		query  string
		monate []string
		saldo  float64
		want   []string
	}{
		// February stands empty, its Miete counts nowhere.
		{"", []string{"Jan 2025", "Feb 2025", "Mär 2025", "Apr 2025"},
			vorzeit2025 + ergebnis("jahr=2025&teil=1&von=3&bis=4", "Nora Neu"),
			[]string{`<div class="amount">3.119,39&nbsp;€`, `<span class="amount">431,43&nbsp;€</span> trägt`}},
		{"jahr=2024", []string{"Okt 2024", "Nov 2024", "Dez 2024"},
			ergebnis("jahr=2024", "Viktoria Vorzeit"),
			[]string{`<div class="amount">3.942,01&nbsp;€`, `<span class="amount">419,41&nbsp;€</span> bereits umgelegt`}},
		{"bis=2025-02-01", []string{"Jan 2025", "Feb 2025"}, vorzeit2025,
			[]string{`<div class="amount">1.319,39&nbsp;€`}},
	} {
		body := seite(t, mux, nil, "/dashboard?kartenwahl2=alles&"+c.query)
		karte := kartenwahlKarte(t, body, "Wohnung 2")
		mustContain(t, karte, append(c.want, kartenwahlSumme(verlauf, c.monate...), `<option value="alles" selected>Alle Monate zusammen</option>`)...)
		mustNotContain(t, karte, "Zeigt ", "Kein Mietverhältnis")
		if got := kartenwahlSaldo(t, karte); got != calc.Round2(c.saldo) {
			t.Errorf("%q: Saldo %.2f, want %.2f", c.query, got, calc.Round2(c.saldo))
		}

		vorher := seite(t, mux, nil, "/dashboard?"+c.query)
		if got, want := kartenwahlKarte(t, body, "Wohnung 1"), kartenwahlKarte(t, vorher, "Wohnung 1"); got != want {
			t.Errorf("%q: Karte Wohnung 1 changed:\n%s", c.query, got)
		}
		if got, want := kartenwahlRest(body), kartenwahlRest(vorher); got != want || got == "" {
			t.Errorf("%q: below the cards changed", c.query)
		}
	}
}

// In Eigennutzung the months of the Mietverhaeltnisse keep their Miete and
// Saldo, the others count with the rules of Eigennutzung.
func TestKartenwahlAlles_Eigennutzung(t *testing.T) {
	mux, db := abrechnungWechselDB(t)
	saveStammdaten(t, db, func(s *store.StammdatenSave) { s.Flags.StromWeiterberechnen = false })
	fremdBeende(t, db, "2025-04-01")
	setStatus(t, db, 2, store.StatusEigennutzung)
	var saldo float64
	for _, name := range []string{"Viktoria Vorzeit", "Nora Neu"} {
		_, body := getAbrechnung(t, mux, "?wohnung=2&jahr=2025&mietverhaeltnis="+abrechnungMvID(t, db, name), nil)
		saldo += abrechnungErgebnis(t, body)
	}
	verlauf := wechselVerlauf(t, seite(t, mux, nil, "/dashboard"), 2)

	karte := kartenwahlKarte(t, seite(t, mux, nil, "/dashboard?kartenwahl2=alles"), "Wohnung 2")
	mustContain(t, karte, "Eigennutzung</span>", `<option value="">Eigennutzung, bis zum gewählten Monat</option>`,
		kartenwahlSumme(verlauf, "Jan 2025", "Feb 2025", "Mär 2025", "Apr 2025"),
		`<div class="amount">3.119,39&nbsp;€`)
	if got := kartenwahlSaldo(t, karte); got != calc.Round2(saldo) {
		t.Errorf("Saldo %.2f, want %.2f", got, calc.Round2(saldo))
	}
}

// Without a Mietverhaeltnis in the shown range there is no Saldo, the costs
// stay, and no Miete without one in Eigennutzung.
func TestKartenwahlAlles_OhneMietverhaeltnisImZeitraum(t *testing.T) {
	mux, db := wechselDB(t)
	verlauf := wechselVerlauf(t, seite(t, mux, nil, "/dashboard"), 2)
	// Nora Neu moved in later than the Bis-Monat, Viktoria Vorzeit left in 2024.
	vorzeit := mvListe(t, db)[0]
	vorzeit.Auszug = "2024-12-01"
	if _, err := store.SaveMietverhaeltnis(db, vorzeit); err != nil {
		t.Fatal(err)
	}
	lies := func() string {
		return kartenwahlKarte(t, seite(t, mux, nil, "/dashboard?bis=2025-02-01&kartenwahl2=alles"), "Wohnung 2")
	}

	karte := lies()
	mustContain(t, karte, kartenwahlSumme(verlauf, "Jan 2025", "Feb 2025"))
	mustNotContain(t, karte, "Guthaben", "Nachzahlung")

	setStatus(t, db, 2, store.StatusEigennutzung)
	mustNotContain(t, lies(), "Guthaben", "Nachzahlung", "Miete</")
}

// "alles" stays in the address like a picked Mietverhaeltnis, and the help of the
// card says how it counts.
func TestKartenwahlAlles_AdresseUndHilfe(t *testing.T) {
	mux, _ := wechselDB(t)
	body := seite(t, mux, nil, "/dashboard?jahr=2024&bis=2024-11-01&kartenwahl2=alles")
	links := reKartenwahlLink.FindAllStringSubmatch(body, -1)
	if len(links) != 4 {
		t.Fatalf("links %q", links)
	}
	for _, l := range links {
		mustContain(t, seite(t, mux, nil, "/dashboard"+html.UnescapeString(l[1])), `<option value="alles" selected>`)
	}

	mustContain(t, html.UnescapeString(kartenwahlKarte(t, body, "Wohnung 2")),
		`Mit "Alle Monate zusammen" zählt jeder Monat der Wohnung`,
		`Mit "Alle Monate zusammen" ist es die Summe der Salden aller Mietverhältnisse mit Monaten im gezeigten Zeitraum, ohne Leerstand und Eigennutzung.`)
	// Without a selection the help stays as it was.
	mustNotContain(t, html.UnescapeString(kartenwahlKarte(t, body, "Wohnung 1")), `"Alle Monate zusammen"`)
}

// The note under the Saldo of "alles" names no open month outside a
// Mietverhaeltnis, the one under the sum names every open month.
func TestKartenwahlAlles_Vorlaeufig(t *testing.T) {
	mux, db := wechselDB(t)
	// February stands empty, March belongs to Nora Neu.
	for _, monat := range []string{"2025-02-01", "2025-03-01"} {
		var id int64
		if err := db.QueryRow(`SELECT id FROM fixkosten_eingaben WHERE monat = ?`, monat).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if err := store.DeleteFixkostenEingabe(db, id); err != nil {
			t.Fatal(err)
		}
	}
	karte := kartenwahlKarte(t, seite(t, mux, nil, "/dashboard?kartenwahl2=alles"), "Wohnung 2")
	summe, saldo, _ := strings.Cut(karte, `<div class="abschlag-value `)
	mustContain(t, summe, ">vorläufig, ohne Februar 2025 und März 2025</div>")
	mustContain(t, saldo, ">vorläufig, ohne März 2025</div>")
	mustNotContain(t, saldo, "Februar 2025")
}
