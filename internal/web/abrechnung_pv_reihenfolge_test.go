package web

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// abrechnung_pv_reihenfolge_test.go covers the sentence of the
// Jahresabrechnung about the PV order (#622).

func setzePVReihenfolge(t *testing.T, db *sql.DB, monat string, r store.PVReihenfolge, zuerst store.PVWallbox) {
	t.Helper()
	if _, err := db.Exec(`UPDATE fixkosten_eingaben SET pv_reihenfolge = ?, pv_wallbox_zuerst = ? WHERE monat = ?`, string(r), string(zuerst), monat); err != nil {
		t.Fatalf("set PV order %s: %v", monat, err)
	}
}

// The first year of teiljahrDB starts in September, a month without a
// Fixkosteneingabe.
func TestAbrechnungSeite_PVReihenfolge(t *testing.T) {
	db := teiljahrDB(t, false)

	// Printed with the statement, as Anlage 1 and not as a note on page 1.
	body := abrechnungsSeite(t, db, "?jahr=2026&wohnung=2")
	mustContain(t, between(body, `id="anlage-pv"`, "</section>"),
		"<h3>Anlage 1: Verteilung des PV-Stroms</h3>",
		`<p class="muted klein">PV ging zuerst an Wohnung 1, danach an die Wallboxen (Wallbox 1 vor Wallbox 2), die Wärmepumpe und Wohnung 2.</p>`)
	mustNotContain(t, between(body, "<h3>Hinweise</h3>", "<h3>Anlagen</h3>"), "PV ging zuerst")
}

func TestAbrechnungSeite_PVReihenfolgeWechselImJahr(t *testing.T) {
	db := teiljahrDB(t, false)
	// October keeps the default, November changes only the box, December back
	// to October's box with another order of the places.
	setzePVReihenfolge(t, db, "2026-11-01", store.PVReihenfolgeStandard, store.PVWallbox2)
	setzePVReihenfolge(t, db, "2026-12-01", pvUmgekehrt, store.PVWallbox1)

	body := abrechnungsSeite(t, db, "?jahr=2026&wohnung=2")
	mustContain(t, body,
		"Oktober: PV ging zuerst an Wohnung 1, danach an die Wallboxen (Wallbox 1 vor Wallbox 2), die Wärmepumpe und Wohnung 2.",
		"November: PV ging zuerst an Wohnung 1, danach an die Wallboxen (Wallbox 2 vor Wallbox 1), die Wärmepumpe und Wohnung 2.",
		"Dezember: PV ging zuerst an Wohnung 1, danach an Wohnung 2, die Wärmepumpe und die Wallboxen (Wallbox 1 vor Wallbox 2).")

	// Months of one order share a sentence, also with another one in between.
	setzePVReihenfolge(t, db, "2026-12-01", store.PVReihenfolgeStandard, store.PVWallbox1)
	body = abrechnungsSeite(t, db, "?jahr=2026&wohnung=2")
	mustContain(t, body,
		"Oktober und Dezember: PV ging zuerst an Wohnung 1, danach an die Wallboxen (Wallbox 1 vor Wallbox 2), die Wärmepumpe und Wohnung 2.",
		"November: PV ging zuerst an Wohnung 1, danach an die Wallboxen (Wallbox 2 vor Wallbox 1), die Wärmepumpe und Wohnung 2.")

	// A partial Zeitraum names only its own months, so without their names.
	body = abrechnungsSeite(t, db, "?jahr=2026&wohnung=2&teil=1&von=11&bis=11")
	mustContain(t, body, `<p class="muted klein">PV ging zuerst an Wohnung 1, danach an die Wallboxen (Wallbox 2 vor Wallbox 1)`)
	mustNotContain(t, body, "Wallbox 1 vor Wallbox 2")
}

// pvAnlage is the Anlage "Verteilung des PV-Stroms" of the rendered Abrechnung.
func pvAnlage(t *testing.T, db *sql.DB, query string) string {
	t.Helper()
	return between(abrechnungsSeite(t, db, query), `id="anlage-pv"`, "</section>")
}

// A Zeitraum of the Ausgangsstand month alone has no consumption, the
// Jahresabrechnung still names an order (#610: "immer ein Satz").
func TestAbrechnungSeite_PVReihenfolgeNurAusgangsstand(t *testing.T) {
	const standard = `<p class="muted klein">PV ging zuerst an Wohnung 1, danach an die Wallboxen (Wallbox 1 vor Wallbox 2), die Wärmepumpe und Wohnung 2.</p>`

	// September to September of the first year, without a Fixkosteneingabe.
	db := teiljahrDB(t, false)
	for _, wohnung := range []string{"1", "2"} {
		mustContain(t, pvAnlage(t, db, "?jahr=2026&wohnung="+wohnung+"&teil=1&von=9&bis=9"), standard)
	}
	// A range reaching before the Ausgangsstand is the same Zeitraum.
	mustContain(t, pvAnlage(t, db, "?jahr=2026&wohnung=2&teil=1&von=1&bis=9"), standard)

	// With a Fixkosteneingabe of the month its order counts.
	if _, err := store.CreateFixkostenEingabe(db, store.FixkostenInput{
		Monat: "2026-09-01", Personen: map[int64]float64{1: 2, 2: 1},
		PVReihenfolge: pvUmgekehrt, PVWallboxZuerst: store.PVWallbox2,
	}); err != nil {
		t.Fatalf("CreateFixkostenEingabe: %v", err)
	}
	mustContain(t, pvAnlage(t, db, "?jahr=2026&wohnung=2&teil=1&von=9&bis=9"),
		`<p class="muted klein">PV ging zuerst an Wohnung 1, danach an Wohnung 2, die Wärmepumpe und die Wallboxen (Wallbox 2 vor Wallbox 1).</p>`)
	// Next to months with consumption September distributed nothing and
	// stays unnamed.
	mustNotContain(t, pvAnlage(t, db, "?jahr=2026&wohnung=2"), "Wallbox 2 vor Wallbox 1", "September")

	// The first Ablesung in December: the whole first year is that month.
	db = openTestDB(t)
	abrechnungStammdaten(t, db, false)
	legeAblesungAn(t, db, 0, "2026-12-15", "2026-12-01")
	mustContain(t, pvAnlage(t, db, "?jahr=2026&wohnung=2"), standard)
}

// A change of the order within the year warns the Vermieter:in of a rented
// apartment on screen, without a change nothing does.
func TestAbrechnungSeite_PVReihenfolgeWechselHinweis(t *testing.T) {
	const hinweis = "Wechsel der PV-Reihenfolge im Jahr."
	db := teiljahrDB(t, false)
	mustNotContain(t, abrechnungsSeite(t, db, "?jahr=2026&wohnung=2"), hinweis)

	setzePVReihenfolge(t, db, "2026-12-01", pvUmgekehrt, store.PVWallbox1)
	body := abrechnungsSeite(t, db, "?jahr=2026&wohnung=2")
	mustContain(t, between(body, "Hinweise zur Abrechnung", `<div class="panel abrechnung"`), hinweis)
	if n := strings.Count(body, hinweis); n != 1 {
		t.Errorf("%d Hinweise, want 1", n)
	}
	// Wohnung 1 is not rented, there is nothing to announce.
	mustNotContain(t, abrechnungsSeite(t, db, "?jahr=2026&wohnung=1"), hinweis)
}
