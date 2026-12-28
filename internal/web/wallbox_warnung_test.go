package web

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// wallbox_warnung_test.go: "je Wohnung eine" without a calculable consumption
// of Wallbox 2 warns the Vermieter, and nobody else (#614).

const warnungNovember = "Zählerwert Wallbox 2 fehlt: November 2026"

// andereZugaenge are the viewers who never get the warning, with every right
// that shows the Wallbox data.
func andereZugaenge() map[string]*Zugang {
	rechte := []store.Recht{store.RechtWohnung1, store.RechtWohnung2, store.RechtWallboxen, store.RechtAblesungAnlegen}
	return map[string]*Zugang{
		"Mieter": zugangBeziehung(store.RolleMieter, 1, rechte, rechte),
		"Gast":   zugangBeziehung(store.RolleNichtAngemeldet, 0, rechte, rechte),
	}
}

// warnungDB is wallboxAblesungen (October and November 2026) with the
// Zuordnung z in November and returns the id of the November Ablesung.
func warnungDB(t *testing.T, z store.WallboxZuordnung, einzelW2 *float64) (*sql.DB, int64) {
	t.Helper()
	db := openTestDB(t)
	id := wallboxAblesungen(t, db, nil, einzelW2, false)
	setzeZuordnung(t, db, "2026-11-01", z)
	return db, id
}

func setzeZuordnung(t *testing.T, db *sql.DB, monat string, z store.WallboxZuordnung) {
	t.Helper()
	in := fixkostenMitPreisen(monat)
	in.WallboxZuordnung = z
	eingaben, err := store.AllFixkostenEingabenDetails(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range eingaben {
		if e.Monat == monat {
			if err := store.UpdateFixkostenEingabe(db, e.ID, in); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestAblesungDetail_WarnungWallbox2Fehlt(t *testing.T) {
	db, id := warnungDB(t, store.WallboxJeWohnung, nil)
	if body := detailBody(t, db, id); !strings.Contains(body, warnungNovember) {
		t.Errorf("Vermieter: Detail ohne %q", warnungNovember)
	}
	for wer, z := range andereZugaenge() {
		body := detailBodyMit(t, z, db, id, "")
		if strings.Contains(body, "Wallbox 2 fehlt") {
			t.Errorf("%s: Warnung sichtbar", wer)
		}
		// The note on the unassigned costs stays, without the missing value.
		if want := "keiner Wohnung zugeordnet, sie bleiben informativ."; !strings.Contains(body, want) {
			t.Errorf("%s: Detail ohne %q", wer, want)
		}
	}
}

// The warning does not depend on the consumption of the Wallboxen.
func TestAblesungDetail_WarnungWallbox2OhneVerbrauch(t *testing.T) {
	db := openTestDB(t)
	if _, err := createPeriod(db, seedPeriodInputAt("2026-10-01")); err != nil {
		t.Fatal(err)
	}
	id, err := createPeriod(db, seedPeriodInputAt("2026-11-01"))
	if err != nil {
		t.Fatal(err)
	}
	if body := detailBody(t, db, id); !strings.Contains(body, warnungNovember) {
		t.Errorf("Detail ohne %q", warnungNovember)
	}
}

func TestAblesungDetail_KeineWarnungWallbox2(t *testing.T) {
	// Wallbox 2 is 0 in the first Ablesung, so a value makes it calculable.
	w2 := 15.0
	for name, c := range map[string]struct {
		z  store.WallboxZuordnung
		w2 *float64
	}{
		"mit Wert":          {store.WallboxJeWohnung, &w2},
		"getrennt":          {store.WallboxGetrennt, nil},
		"alle zu Wohnung 1": {store.WallboxWohnung1, nil},
	} {
		db, id := warnungDB(t, c.z, c.w2)
		if body := detailBody(t, db, id); strings.Contains(body, "Wallbox 2 fehlt") {
			t.Errorf("%s: Warnung sichtbar", name)
		}
	}
}

func TestAblesungDetail_KeineWarnungOhneFixkosten(t *testing.T) {
	db := openTestDB(t)
	if _, err := store.CreatePeriod(db, seedPeriodInputAt("2026-10-01")); err != nil {
		t.Fatal(err)
	}
	id, err := store.CreatePeriod(db, seedPeriodInputAt("2026-11-01"))
	if err != nil {
		t.Fatal(err)
	}
	if body := detailBody(t, db, id); strings.Contains(body, "Wallbox 2 fehlt") {
		t.Error("Warnung ohne Fixkosten")
	}
}

func TestAbrechnung_WarnungWallbox2NenntMonate(t *testing.T) {
	db := teiljahrDB(t, true)
	setzeZuordnung(t, db, "2026-11-01", store.WallboxGetrennt)
	const want = "Zählerwert Wallbox 2 fehlt: Oktober, Dezember"
	for _, wohnung := range []string{"1", "2"} {
		body := abrechnungsSeite(t, db, "?jahr=2026&wohnung="+wohnung)
		// Screen only, above the Abrechnung.
		warnung := `<div class="panel no-print" style="margin-top:1rem"><p class="text-warning">` + want + `</p></div>`
		if i := strings.Index(body, warnung); i < 0 || i > strings.Index(body, `<div class="panel abrechnung"`) {
			t.Errorf("Wohnung %s: Abrechnung ohne %q über der Abrechnung", wohnung, warnung)
		}
		if n := strings.Count(body, "Wallbox 2 fehlt"); n != 1 {
			t.Errorf("Wohnung %s: %d Warnungen, want 1", wohnung, n)
		}
	}
	// Only the months of the chosen Zeitraum.
	body := abrechnungsSeite(t, db, "?jahr=2026&wohnung=2&teil=1&von=12&bis=12")
	if !strings.Contains(body, ">Zählerwert Wallbox 2 fehlt: Dezember<") {
		t.Error("Teilzeitraum Dezember: falsche Monate")
	}
}

func TestAbrechnung_KeineWarnungWallbox2(t *testing.T) {
	db := teiljahrDB(t, true)
	for _, monat := range []string{"2026-10-01", "2026-11-01", "2026-12-01"} {
		setzeZuordnung(t, db, monat, store.WallboxGetrennt)
	}
	if body := abrechnungsSeite(t, db, "?jahr=2026&wohnung=2"); strings.Contains(body, "Wallbox 2 fehlt") {
		t.Error("getrennt warnt")
	}
}
