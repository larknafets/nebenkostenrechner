package web

import (
	"database/sql"
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"

	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #558: the Einmalzahlung counts in the Saldo, and the Ergebnis on
// top of the Abrechnung is the Endsaldo of the Monatsverlauf including the
// Übertrag Vorjahre. All run through GET /abrechnung on the test scenario
// (Oktober to Dezember 2026), the Dezember period has an Übertrag from
// Oktober and November.

const dezemberAnfrage = "?jahr=2026&wohnung=2&teil=1&von=12&bis=12"

// einmalzahlungIn stores an Einmalzahlung of Wohnung 2 on the Eingabe of monat.
func einmalzahlungIn(t *testing.T, db *sql.DB, monat string, betrag float64) {
	t.Helper()
	if _, err := db.Exec(
		`INSERT INTO einmalzahlungen (fixkosten_eingabe_id, apartment_id, wert) SELECT id, 2, ? FROM fixkosten_eingaben WHERE monat = ?`,
		betrag, monat); err != nil {
		t.Fatalf("insert einmalzahlung: %v", err)
	}
}

// dezemberOhne is the Übertrag and the Endsaldo of the December period
// before any Einmalzahlung, the reference the cases are measured against.
func dezemberOhne(t *testing.T, db *sql.DB) (uebertrag, endsaldo float64) {
	t.Helper()
	d, err := ladeAbrechnungDaten(db)
	if err != nil {
		t.Fatalf("ladeAbrechnungDaten: %v", err)
	}
	erg, err := abr.Berechne(d, 2026, abr.Monatsbereich{Von: 12, Bis: 12}, 2)
	if err != nil || erg.Abrechnung == nil {
		t.Fatalf("Berechne: err %v", err)
	}
	v := erg.Abrechnung.Monatsverlauf
	if !v.Uebertrag.Vorhanden {
		t.Fatal("the scenario has no Übertrag for December")
	}
	return v.Uebertrag.Betrag, v.Endsaldo
}

func ergebnisOben(body string) string {
	s := between(body, `<div class="abr-ergebnis">`, "</div>")
	s = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(html.UnescapeString(s)), " ")
}

// summenzeileSaldo is the "Saldo kumuliert" cell of the sum row of Anlage 4.
func summenzeileSaldo(t *testing.T, body string) string {
	t.Helper()
	m := regexp.MustCompile(`(?s)<tr class="summe">\s*<td data-l="Monat">Summe</td>.*?data-l="Saldo kumuliert">(.*?)&nbsp;€</td>`).FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no sum row in the Monatsverlauf")
	}
	return m[1]
}

// ergebnisIstEndsaldo checks the Ergebnis on top against the expected
// Endsaldo and against the sum row of the table.
func ergebnisIstEndsaldo(t *testing.T, body string, endsaldo float64) {
	t.Helper()
	s := calc.NewAbschlagSaldo(endsaldo)
	if got, want := ergebnisOben(body), s.Label()+" "+saldoText(s); got != want {
		t.Errorf("Ergebnis oben = %q, want %q", got, want)
	}
	if got, want := summenzeileSaldo(t, body), formatEuroDE(endsaldo); got != want {
		t.Errorf("Summenzeile Saldo kumuliert = %q, want %q", got, want)
	}
}

func abrechnungsSeite(t *testing.T, db *sql.DB, query string) string {
	t.Helper()
	code, body := getAbrechnung(t, vermieterMux(t, db, openTestDB(t), "", ""), query, nil)
	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	return body
}

const einmalzahlungSpalte = `<th class="r">Einmalzahlung</th>`

func TestAbrechnungSeite_ErgebnisKeineEinmalzahlung(t *testing.T) {
	db := teiljahrDB(t, true)
	_, end := dezemberOhne(t, db)
	body := abrechnungsSeite(t, db, dezemberAnfrage)

	mustNotContain(t, body, einmalzahlungSpalte, "davon Jahressaldo", "Jahressaldo", `data-l="Einmalzahlung"`)
	ergebnisIstEndsaldo(t, body, end)
}

func TestAbrechnungSeite_EinmalzahlungAusgleichDesUebertrags(t *testing.T) {
	db := teiljahrDB(t, true)
	u, end := dezemberOhne(t, db)
	// Wohnung 2 pays the carried-over Nachzahlung in December.
	einmalzahlungIn(t, db, "2026-12-01", -u)
	body := abrechnungsSeite(t, db, dezemberAnfrage)

	mustContain(t, body, einmalzahlungSpalte, `data-l="Einmalzahlung">`+formatEuroDE(-u)+"&nbsp;€")
	// Saldo kumuliert after December: the Übertrag is gone.
	ergebnisIstEndsaldo(t, body, calc.Round2(end-u))
	mustContain(t, body, `<td data-l="Einmalzahlungen">Einmalzahlungen</td>`)
}

func TestAbrechnungSeite_EinmalzahlungAuszahlung(t *testing.T) {
	db := teiljahrDB(t, true)
	_, end := dezemberOhne(t, db)
	einmalzahlungIn(t, db, "2026-12-01", -50)
	body := abrechnungsSeite(t, db, dezemberAnfrage)

	mustContain(t, body, einmalzahlungSpalte, `data-l="Einmalzahlung">-50,00&nbsp;€`)
	ergebnisIstEndsaldo(t, body, calc.Round2(end-50))
}

func TestAbrechnungSeite_EinmalzahlungVorDemZeitraum(t *testing.T) {
	db := teiljahrDB(t, true)
	u, end := dezemberOhne(t, db)
	einmalzahlungIn(t, db, "2026-11-01", 100)
	body := abrechnungsSeite(t, db, dezemberAnfrage)

	// The column shows because the Übertrag holds an Einmalzahlung; the
	// period itself has none, so the Saldoberechnung has no such line.
	mustContain(t, body, einmalzahlungSpalte)
	mustNotContain(t, body, `<td data-l="Einmalzahlungen">`)
	ergebnisIstEndsaldo(t, body, calc.Round2(end+100))
	mustContain(t, body, `<em>Übertrag Vorjahre</em>`, `data-l="Saldo kumuliert">`+formatEuroDE(calc.Round2(u+100))+"&nbsp;€")
}

func TestAbrechnungSeite_UebertragOhneEinmalzahlungMitHinweis(t *testing.T) {
	db := teiljahrDB(t, true)
	u, end := dezemberOhne(t, db)
	body := abrechnungsSeite(t, db, dezemberAnfrage)

	mustContain(t, body, "Enthält alle Monate ab Oktober 2026.</span>")
	mustContain(t, body, `<td data-l="Übertrag Vorjahre">Übertrag Vorjahre</td><td class="r">`+formatEuroDE(-u)+"&nbsp;€")
	if u >= 0 {
		t.Fatalf("scenario Übertrag %v, want a Nachzahlung", u)
	}
	ergebnisIstEndsaldo(t, body, end)
}

func TestAbrechnungSeite_EinmalzahlungEigennutzungZaehltNicht(t *testing.T) {
	db := teiljahrDB(t, true)
	setStatus(t, db, 2, store.StatusEigennutzung)
	// The months of a Mietverhältnis would not be Eigennutzung.
	if _, err := db.Exec(`DELETE FROM mietverhaeltnisse`); err != nil {
		t.Fatal(err)
	}
	_, end := dezemberOhne(t, db)
	einmalzahlungIn(t, db, "2026-12-01", 500)
	einmalzahlungIn(t, db, "2026-11-01", 700)
	body := abrechnungsSeite(t, db, dezemberAnfrage)

	mustNotContain(t, body, einmalzahlungSpalte, `data-l="Einmalzahlung`)
	ergebnisIstEndsaldo(t, body, end)
}

func TestAbrechnungSeite_UebertragNichtBerechenbarKeinErgebnis(t *testing.T) {
	db := teiljahrDB(t, true)
	if _, err := db.Exec(`UPDATE haus SET iban = 'DE00 1234 5678'`); err != nil {
		t.Fatal(err)
	}
	id, err := store.AllFixkostenEingabenDetails(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range id {
		if e.Monat == "2026-11-01" {
			if err := store.DeleteFixkostenEingabe(db, e.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	body := abrechnungsSeite(t, db, dezemberAnfrage)

	if got := ergebnisOben(body); !strings.Contains(got, "nicht berechenbar") || !strings.Contains(got, "Fixkosteneingabe fehlt: November 2026") {
		t.Errorf("Ergebnis oben = %q, want nicht berechenbar with the reason", got)
	}
	mustNotContain(t, body, "Bankverbindung", "Frist: Die Abrechnung muss", `betrag nachzahlung`, `betrag guthaben`)
	// No cumulative balance is shown from the zero Übertrag (#562).
	if !strings.Contains(body, `data-l="Saldo kumuliert">nicht berechenbar`) {
		t.Error("Saldo kumuliert zeigt Zahlen trotz nicht berechenbarem Übertrag")
	}
}

// Einmalzahlungen of the period that add up to 0 still stand as an item in
// the Saldoberechnung, the Monatsverlauf shows them too (#562).
func TestAbrechnungSeite_EinmalzahlungenSummeNullBleibtPosten(t *testing.T) {
	db := teiljahrDB(t, true)
	einmalzahlungIn(t, db, "2026-11-01", 100)
	einmalzahlungIn(t, db, "2026-12-01", -100)
	body := abrechnungsSeite(t, db, "?jahr=2026&wohnung=2&teil=1&von=11&bis=12")

	mustContain(t, body, einmalzahlungSpalte, `<td data-l="Einmalzahlungen">Einmalzahlungen</td>`)
}
