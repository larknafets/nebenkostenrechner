package web

import (
	"database/sql"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Verrechnung of a Guthaben and the Zahlungsplan (#706).

const (
	zahlungsplanTitel = "Zahlungsplan Nebenkostenabschlag"
	kontoBitte        = "Bitte teilen Sie Ihre Kontoverbindung mit. Das Guthaben wird innerhalb von 30 Tagen überwiesen."
)

// guthabenDB is teiljahrDB, printed on 15 January 2027: the last Abschlag of
// 2026 above 0 is 300 (November, December has none), January 2027 has another
// one. The returned func makes the Ergebnis of 2026 a Guthaben of euro.
func guthabenDB(t *testing.T) (*sql.DB, *http.ServeMux, func(euro float64)) {
	t.Helper()
	setzeHeute(t, 2027, time.January, 15)
	db := teiljahrDB(t, true)
	for _, stmt := range []string{
		`UPDATE nebenkosten_abschlaege SET wert = 250 WHERE apartment_id = 2 AND fixkosten_eingabe_id IN (SELECT id FROM fixkosten_eingaben WHERE monat = '2026-10-01')`,
		`UPDATE nebenkosten_abschlaege SET wert = 300 WHERE apartment_id = 2 AND fixkosten_eingabe_id IN (SELECT id FROM fixkosten_eingaben WHERE monat = '2026-11-01')`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.CreateFixkostenEingabe(db, store.FixkostenInput{
		Monat: "2027-01-01", Personen: map[int64]float64{1: 2, 2: 1}, Abschlag: map[int64]float64{1: 200, 2: 999},
	}); err != nil {
		t.Fatal(err)
	}
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	return db, mux, func(euro float64) {
		t.Helper()
		setzeGuthaben(t, db, mux, euro)
	}
}

// setzeGuthaben makes the Ergebnis of 2026 of Wohnung 2 a balance of euro, by
// the Einmalzahlung of December.
func setzeGuthaben(t *testing.T, db *sql.DB, mux *http.ServeMux, euro float64) {
	t.Helper()
	if _, err := db.Exec(`DELETE FROM einmalzahlungen`); err != nil {
		t.Fatal(err)
	}
	_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
	if _, err := db.Exec(`INSERT INTO einmalzahlungen (fixkosten_eingabe_id, apartment_id, wert)
		SELECT id, 2, ? FROM fixkosten_eingaben WHERE monat = '2026-12-01'`, calc.Round2(euro-abrechnungErgebnis(t, body))); err != nil {
		t.Fatal(err)
	}
}

// planTeil is the text of the Anlage of the Zahlungsplan, "" without one.
func planTeil(body string) string {
	return text(between(body, `id="anlage-zahlungsplan">`, "</section>"))
}

func TestZahlungsplan_GuthabenWirdVerrechnet(t *testing.T) {
	db, mux, guthaben := guthabenDB(t)
	guthaben(450)

	_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
	mustContain(t, text(anschreibenTeil(body)),
		"Ihr Guthaben von 450,00 € wird mit Ihren nächsten Abschlägen verrechnet: Für Januar 2027 zahlen Sie 0 €, ab Februar 2027 300 € im Monat wie bisher. Die übrigen 150,00 € werden in die nächste Abrechnung übernommen.")
	mustContain(t, planTeil(body),
		"Anlage 8: "+zahlungsplanTitel,
		"Monat Zu zahlen Januar 2027 0 € Februar 2027 300 € März 2027 300 €",
		"Dezember 2027 300 € Guthaben 450,00 €, davon verrechnet 300,00 €, Rest 150,00 €. Der Betrag gilt bis zur nächsten Abrechnung.")
	// The list on page 1 names it, the Zählerstände stay last.
	mustContain(t, body, `<li value="8">`+zahlungsplanTitel+`</li>`, `<li value="9">Zählerstände</li>`, "Anlage 9: Zählerstände")
	if strings.Index(body, `id="anlage-zahlungsplan"`) > strings.Index(body, `id="anlage-zaehlerstaende"`) {
		t.Error("the Zahlungsplan stands behind the Zählerstände")
	}

	// Printed after January the plan starts in the month after.
	setzeHeute(t, 2027, time.March, 1)
	_, body = getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
	mustContain(t, text(anschreibenTeil(body)), "Für April 2027 zahlen Sie 0 €, ab Mai 2027 300 € im Monat wie bisher.")
	mustContain(t, planTeil(body), "April 2027 0 € Mai 2027 300 €", "März 2028 300 €")

	// "du", and months of 0 € across the turn of the year.
	setzeHeute(t, 2027, time.November, 15)
	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET du = 1`); err != nil {
		t.Fatal(err)
	}
	guthaben(950)
	brief := anschreibenText(t, mux, "?jahr=2026&wohnung=2")
	mustContain(t, brief, "Dein Guthaben von 950,00 € wird mit deinen nächsten Abschlägen verrechnet: Für Dezember 2027 bis Februar 2028 zahlst du 0 €, ab März 2028 300 € im Monat wie bisher.")
	pruefeOhneWir(t, brief)
}

func TestZahlungsplan_Zeitspannen(t *testing.T) {
	db, mux, guthaben := guthabenDB(t)
	for euro, want := range map[float64]string{
		600:  "Für Januar und Februar 2027 zahlen Sie 0 €, ab März 2027 300 € im Monat wie bisher. Mit freundlichen",
		950:  "Für Januar bis März 2027 zahlen Sie 0 €, ab April 2027 300 € im Monat wie bisher. Die übrigen 50,00 €",
		5000: "Für Januar bis Dezember 2027 zahlen Sie 0 €. Die übrigen 1.400,00 € werden in die nächste Abrechnung übernommen.",
	} {
		guthaben(euro)
		mustContain(t, anschreibenText(t, mux, "?jahr=2026&wohnung=2"), want)
	}
	guthaben(5000) // the map above has no order
	_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
	if n := strings.Count(planTeil(body), " 2027 0 €"); n != 12 {
		t.Errorf("%d months of 0 €, want 12", n)
	}
	// With nothing to pay in any month no amount applies afterwards.
	mustNotContain(t, planTeil(body), "Der Betrag gilt")

	// An Abschlag with Cent keeps them.
	if _, err := db.Exec(`UPDATE nebenkosten_abschlaege SET wert = 300.5 WHERE wert = 300`); err != nil {
		t.Fatal(err)
	}
	guthaben(450)
	mustContain(t, anschreibenText(t, mux, "?jahr=2026&wohnung=2"), "ab Februar 2027 300,50 € im Monat")
}

func TestZahlungsplan_OhnePlan(t *testing.T) {
	db, mux, guthaben := guthabenDB(t)
	ohnePlan := func(query string) string {
		t.Helper()
		_, body := getAbrechnung(t, mux, query, nil)
		if strings.Contains(body, zahlungsplanTitel) {
			t.Errorf("%s shows a Zahlungsplan", query)
		}
		mustContain(t, body, `<li value="8">Zählerstände</li>`)
		return text(anschreibenTeil(body))
	}

	// The Guthaben covers no whole month.
	guthaben(299)
	mustContain(t, ohnePlan("?jahr=2026&wohnung=2"), "Ihr Guthaben von 299,00 € wird in die nächste Abrechnung übernommen.")

	// Only the whole Zeitraum settles a Guthaben.
	guthaben(450)
	ohnePlan("?jahr=2026&wohnung=2&teil=1&von=10&bis=12")

	// Moved out before the first month: paid out.
	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET auszug = '2026-12-01'`); err != nil {
		t.Fatal(err)
	}
	brief := ohnePlan("?jahr=2026&wohnung=2")
	mustContain(t, brief, kontoBitte)
	mustNotContain(t, brief, "verrechnet", "nächste Abrechnung")

	// A later Auszug ends the plan with its month.
	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET auszug = '2027-02-01'`); err != nil {
		t.Fatal(err)
	}
	_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
	mustContain(t, planTeil(body), "Januar 2027 0 € Februar 2027 300 € Guthaben 450,00 €")
	mustNotContain(t, planTeil(body), "März", "bis zur nächsten Abrechnung")
	mustNotContain(t, text(anschreibenTeil(body)), "Kontoverbindung")
}

// Older years name the Ergebnis only.
func TestZahlungsplan_NurImLetztenJahr(t *testing.T) {
	setzeHeute(t, 2026, time.October, 15)
	db := demoDBMitBeidenMietern(t)
	if _, err := db.Exec(`UPDATE nebenkosten_abschlaege SET wert = 10000`); err != nil {
		t.Fatal(err)
	}
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
	mustContain(t, body, zahlungsplanTitel)

	_, aelter := getAbrechnung(t, mux, "?jahr=2024&wohnung=2", nil)
	mustContain(t, text(anschreibenTeil(aelter)), "Guthaben")
	mustNotContain(t, aelter, zahlungsplanTitel, "Kontoverbindung")
	mustNotContain(t, text(anschreibenTeil(aelter)), "verrechnet", "nächste Abrechnung")
}
