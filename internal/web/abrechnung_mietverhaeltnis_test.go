package web

import (
	"database/sql"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// abrechnungWechselDB is wechselDB with the Stammdaten an Abrechnung needs.
func abrechnungWechselDB(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()
	mux, db := wechselDB(t)
	saveStammdaten(t, db, func(s *store.StammdatenSave) {
		s.Haus = store.HausDetails{VermieterName: "Max Mustermann", VermieterAnschrift: "Hauptstraße 5", ObjektAnschrift: "Beispielweg 1"}
	})
	return mux, db
}

// abrechnungMvID is the id of the Mietverhältnis of name.
func abrechnungMvID(t *testing.T, db *sql.DB, name string) string {
	t.Helper()
	var id int64
	if err := db.QueryRow(`SELECT id FROM mietverhaeltnisse WHERE name = ?`, name).Scan(&id); err != nil {
		t.Fatalf("Mietverhältnis %s: %v", name, err)
	}
	return strconv.FormatInt(id, 10)
}

// abrechnungBlatt is the printed Abrechnung of the page, "" without one.
func abrechnungBlatt(body string) string {
	_, blatt, _ := strings.Cut(body, `<div class="panel abrechnung"`)
	return blatt
}

var reAbrechnungErgebnis = regexp.MustCompile(`<span class="betrag [a-z]*">([^<]*) €</span>`)

// abrechnungErgebnis is the Ergebnis at the top of the Abrechnung.
func abrechnungErgebnis(t *testing.T, body string) float64 {
	t.Helper()
	m := reAbrechnungErgebnis.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("kein Ergebnis:\n%s", between(body, "<main", "</main>"))
	}
	return deZahl(t, strings.ReplaceAll(m[1], " ", ""))
}

// Each Mietverhältnis of a year has its own Abrechnung with its name, address,
// period and balance, the same as on the Dashboard (#657).
func TestAbrechnungJeMietverhaeltnis(t *testing.T) {
	mux, db := abrechnungWechselDB(t)
	dashboard := wechselVerlauf(t, seite(t, mux, nil, "/dashboard"), 2)
	vorzeit, neu := abrechnungMvID(t, db, "Viktoria Vorzeit"), abrechnungMvID(t, db, "Nora Neu")

	for _, c := range []struct {
		query, name, anschrift, zeitraum, saldoMonat, fremd string
	}{
		{"jahr=2024&mietverhaeltnis=" + vorzeit, "Viktoria Vorzeit", "Altweg 71", "01.10.2024 bis 31.12.2024", "Dez 2024", "Nora Neu"},
		{"jahr=2025&mietverhaeltnis=" + vorzeit, "Viktoria Vorzeit", "Altweg 71", "01.01.2025 bis 31.01.2025", "Jan 2025", "Nora Neu"},
		// "Abweichender Zeitraum" stays inside the Mietverhältnis.
		{"jahr=2025&teil=1&von=1&bis=4&mietverhaeltnis=" + neu, "Nora Neu", "Neuweg 2", "01.03.2025 bis 30.04.2025", "Apr 2025", "Viktoria Vorzeit"},
	} {
		_, body := getAbrechnung(t, mux, "?wohnung=2&"+c.query, nil)
		blatt := abrechnungBlatt(body)
		mustContain(t, blatt, c.name, c.anschrift, "Zeitraum: "+c.zeitraum)
		mustNotContain(t, blatt, c.fremd)
		if got, want := abrechnungErgebnis(t, body), deZahl(t, dashboard[c.saldoMonat].saldo); got != want {
			t.Errorf("%s: Ergebnis %.2f, want %.2f wie auf dem Dashboard", c.query, got, want)
		}
	}
}

// The selection offers the Mietverhältnisse of the year, preselected is the
// newest one.
func TestAbrechnungMietverhaeltnisAuswahl(t *testing.T) {
	mux, db := abrechnungWechselDB(t)
	vorzeit, neu := abrechnungMvID(t, db, "Viktoria Vorzeit"), abrechnungMvID(t, db, "Nora Neu")
	auswahl := func(query string) string {
		t.Helper()
		_, body := getAbrechnung(t, mux, "?wohnung=2&"+query, nil)
		return between(body, `name="mietverhaeltnis" onchange="this.form.submit()">`, "</select>")
	}

	a := auswahl("jahr=2025")
	mustContain(t, a, `<option value="`+vorzeit+`" >Viktoria Vorzeit, Oktober 2024 bis Januar 2025`, `<option value="`+neu+`" selected>Nora Neu, ab März 2025`)
	mustNotContain(t, a, "Interne Übersicht")
	a = auswahl("jahr=2024")
	mustContain(t, a, "Viktoria Vorzeit")
	mustNotContain(t, a, "Nora Neu")

	// The preselected one of 2025 starts in March: only its months are asked for.
	_, body := getAbrechnung(t, mux, "?wohnung=2&jahr=2025", nil)
	mustContain(t, body, "Ablesung fehlt: Mai 2025")
	mustNotContain(t, body, "Ablesung fehlt: Januar 2025")

	_, body = getAbrechnung(t, mux, "?wohnung=2&jahr=2025&teil=1&von=3&bis=4&mietverhaeltnis="+vorzeit, nil)
	mustContain(t, body, "er liegt außerhalb des Mietverhältnisses (Oktober 2024 bis Januar 2025)")

	// Wohnung 1 has no Mietverhältnis, so there is nothing to choose.
	_, body = getAbrechnung(t, mux, "?wohnung=1&jahr=2024", nil)
	mustNotContain(t, body, `name="mietverhaeltnis"`, "kein Mietverhältnis")

	if _, err := db.Exec(`DELETE FROM mietverhaeltnisse WHERE id = ?`, vorzeit); err != nil {
		t.Fatal(err)
	}
	_, body = getAbrechnung(t, mux, "?wohnung=2&jahr=2024", nil)
	mustContain(t, body, "Wohnung 2 hat in diesem Jahr kein Mietverhältnis")
	if abrechnungBlatt(body) != "" {
		t.Error("Abrechnung ohne Mietverhältnis im Jahr")
	}
}

// A former Mietverhältnis is settled with the rules of Vermietung also in
// Eigennutzung, and the internal overview stays selectable: it has the months
// outside the Mietverhältnisse.
func TestAbrechnungMietverhaeltnisBeiEigennutzung(t *testing.T) {
	mux, db := abrechnungWechselDB(t)
	vorzeit := abrechnungMvID(t, db, "Viktoria Vorzeit")
	_, body := getAbrechnung(t, mux, "?wohnung=2&jahr=2025&mietverhaeltnis="+vorzeit, nil)
	vermietet := abrechnungErgebnis(t, body)

	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET auszug = ? WHERE auszug = ''`, wechselEinzug); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE apartments SET status = ? WHERE id = 2`, store.StatusEigennutzung); err != nil {
		t.Fatal(err)
	}

	_, body = getAbrechnung(t, mux, "?wohnung=2&jahr=2025&mietverhaeltnis="+vorzeit, nil)
	mustContain(t, abrechnungBlatt(body), "<strong>Mieter:innen</strong>", "Viktoria Vorzeit")
	mustNotContain(t, abrechnungBlatt(body), "Interne Übersicht")
	if got := abrechnungErgebnis(t, body); got != vermietet {
		t.Errorf("Ergebnis in Eigennutzung %.2f, want %.2f wie vermietet", got, vermietet)
	}

	// February and April belong to no Mietverhältnis.
	_, body = getAbrechnung(t, mux, "?wohnung=2&jahr=2025&teil=1&von=1&bis=4", nil)
	mustContain(t, body, `<option value="0" selected>Interne Übersicht (Eigennutzung)`)
	mustContain(t, abrechnungBlatt(body), "Interne Übersicht, keine Nebenkostenabrechnung")
	dashboard := wechselVerlauf(t, seite(t, mux, nil, "/dashboard"), 2)
	if got, want := abrechnungErgebnis(t, body), deZahl(t, dashboard["Apr 2025"].saldo); got != want {
		t.Errorf("interne Übersicht %.2f, want %.2f wie auf dem Dashboard", got, want)
	}

	// Every month of 2024 belongs to a Mietverhältnis: no internal overview.
	_, body = getAbrechnung(t, mux, "?wohnung=2&jahr=2024&mietverhaeltnis=0", nil)
	mustNotContain(t, body, "Interne Übersicht")
	mustContain(t, abrechnungBlatt(body), "Viktoria Vorzeit")

	// A year without any says so.
	if _, err := db.Exec(`DELETE FROM mietverhaeltnisse WHERE id = ?`, vorzeit); err != nil {
		t.Fatal(err)
	}
	_, body = getAbrechnung(t, mux, "?wohnung=2&jahr=2024", nil)
	mustContain(t, body, "Wohnung 2 hat in diesem Jahr kein Mietverhältnis")
}

// The choice of a new Abschlag belongs to the running Mietverhältnis and sets
// off the Ergebnis of its Abrechnung, without one there is none (#657, #707).
func TestAbrechnungVorschlagLaufendesMietverhaeltnis(t *testing.T) {
	setzeHeute(t, 2027, time.January, 15)
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	mux := vermieterMux(t, db, openTestDB(t), "", "")

	einzugAm(t, db, 2, "2025-07-01")
	res, err := db.Exec(`INSERT INTO mietverhaeltnisse (apartment_id, einzug, auszug) VALUES (2, '2023-08-01', '2025-06-01')`)
	if err != nil {
		t.Fatal(err)
	}
	frueher, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO einmalzahlungen (fixkosten_eingabe_id, apartment_id, wert)
		SELECT id, 2, 3000 FROM fixkosten_eingaben WHERE monat = '2025-10-01'`); err != nil {
		t.Fatal(err)
	}
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
	mustContain(t, text(wahlTeil(body)), formatKurzDE(abrechnungErgebnis(t, body))+" € Guthaben decken alle Monate des Plans")

	_, body = getAbrechnung(t, mux, fmt.Sprintf("?jahr=2025&wohnung=2&mietverhaeltnis=%d", frueher), nil)
	mustNotContain(t, body, abschlagHaekchen)

	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET auszug = '2026-10-01' WHERE apartment_id = 2 AND auszug = ''`); err != nil {
		t.Fatal(err)
	}
	_, body = getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
	mustContain(t, between(body, `id="abschlagsvorschlag"`, "\n</div>"), "im Monat")
	mustNotContain(t, body, abschlagHaekchen)
}

// A former Mietverhältnis of an apartment in Eigennutzung has the same balance
// on the Dashboard as in its Abrechnung: both with the rules of Vermietung, the
// Einmalzahlung counted and no Strom without its flag (#658).
func TestAbrechnungFruehesMietverhaeltnisWieDashboard(t *testing.T) {
	mux, db := abrechnungWechselDB(t)
	saveStammdaten(t, db, func(s *store.StammdatenSave) { s.Flags.StromWeiterberechnen = false })
	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET auszug = '2025-04-01' WHERE auszug = ''`); err != nil {
		t.Fatal(err)
	}
	setStatus(t, db, 2, store.StatusEigennutzung)
	vorzeit := abrechnungMvID(t, db, "Viktoria Vorzeit")

	body := seite(t, mux, nil, "/dashboard")
	dashboard := wechselVerlauf(t, body, 2)
	for _, c := range []struct{ jahr, monat string }{{"2024", "Dez 2024"}, {"2025", "Jan 2025"}} {
		_, abrechnung := getAbrechnung(t, mux, "?wohnung=2&jahr="+c.jahr+"&mietverhaeltnis="+vorzeit, nil)
		if got, want := deZahl(t, dashboard[c.monat].saldo), abrechnungErgebnis(t, abrechnung); got != want {
			t.Errorf("%s: Saldo %.2f auf dem Dashboard, %.2f in der Abrechnung", c.monat, got, want)
		}
	}
	mustContain(t, body, "173,71")

	// The card of the apartment counts the same Strom as its months.
	karte := wechselKarte(t, seite(t, mux, nil, "/dashboard?jahr=2024"))
	summe := calc.Round2(dashboard["Okt 2024"].kosten + dashboard["Nov 2024"].kosten + dashboard["Dez 2024"].kosten)
	mustContain(t, karte, `<div class="stat-value">`+formatEuroDE(summe)+`&nbsp;€`)
}
