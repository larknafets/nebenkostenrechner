package web

import (
	"database/sql"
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

	// Printed with the statement, so it must not be a screen-only block.
	body := abrechnungsSeite(t, db, "?jahr=2026&wohnung=2")
	mustContain(t, between(body, "<h3>Hinweise</h3>", "<h3>Anlagen</h3>"),
		`<p class="klein">PV ging zuerst an Wohnung 1, danach an die Wallboxen (Wallbox 1 vor Wallbox 2), die Wärmepumpe und Wohnung 2.</p>`)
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
	mustContain(t, body, "Oktober und Dezember: PV ging zuerst", "November: PV ging zuerst")

	// A partial Zeitraum names only its own months, so without their names.
	body = abrechnungsSeite(t, db, "?jahr=2026&wohnung=2&teil=1&von=11&bis=11")
	mustContain(t, body, `<p class="klein">PV ging zuerst an Wohnung 1, danach an die Wallboxen (Wallbox 2 vor Wallbox 1)`)
	mustNotContain(t, body, "Wallbox 1 vor Wallbox 2")
}
