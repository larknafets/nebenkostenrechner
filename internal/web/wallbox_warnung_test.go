package web

import (
	"database/sql"
	"strconv"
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
		"Mieter Wohnung 1": zugangBeziehung(1, rechte),
		"Mieter Wohnung 2": zugangBeziehung(2, rechte),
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
	mietet(t, db, 1, 2) // the apartments of andereZugaenge
	if body := detailBody(t, db, id); !strings.Contains(body, warnungNovember) {
		t.Errorf("Vermieter: Detail ohne %q", warnungNovember)
	}
	for wer, z := range andereZugaenge() {
		body := detailBodyMit(t, z, db, id, "")
		if strings.Contains(body, "Wallbox 2 fehlt") {
			t.Errorf("%s: Warnung sichtbar", wer)
		}
		// The note on the unassigned costs stays, it names the Zuordnung as the
		// line above it does.
		if want := "keiner Wohnung zugeordnet (Zuordnung der Wallbox-Kosten: Je Wohnung eine, dafür ist der Wert für Wallbox 2 nötig), sie bleiben informativ."; !strings.Contains(body, want) {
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

// warnungImFormular is the text of the warning of a form, "" when it is empty.
func warnungImFormular(t *testing.T, body string) string {
	t.Helper()
	const start = `id="wallbox-warnung">`
	i := strings.Index(body, start)
	if i < 0 {
		t.Fatal("keine Wallbox-Warnung im Formular")
	}
	rest := body[i+len(start):]
	return rest[:strings.Index(rest, "</div>")]
}

// novemberDaten is what the script gets to show the warning for November.
const novemberDaten = `&#34;2026-11&#34;:&#34;` + warnungNovember + `&#34;`

func TestWizard_WarnungWallbox2Korrigieren(t *testing.T) {
	db, id := warnungDB(t, store.WallboxJeWohnung, nil)
	body := editWizardBody(t, db, id)
	if got := warnungImFormular(t, body); got != warnungNovember {
		t.Errorf("Warnung = %q, want %q", got, warnungNovember)
	}
	// The script decides while the reader types: the months and whether the
	// Ablesung before has the value.
	for _, want := range []string{novemberDaten, `&#34;vorwert&#34;:true`} {
		if !strings.Contains(body, want) {
			t.Errorf("Formular ohne %q", want)
		}
	}
	w2 := 15.0
	db, id = warnungDB(t, store.WallboxJeWohnung, &w2)
	if got := warnungImFormular(t, editWizardBody(t, db, id)); got != "" {
		t.Errorf("mit Wert: Warnung = %q", got)
	}
}

// A new Ablesung has no value of Wallbox 2 yet.
func TestWizard_WarnungWallbox2Erfassen(t *testing.T) {
	mitUhr(t, "2026-11-28")
	db, _ := warnungDB(t, store.WallboxJeWohnung, nil)
	if got := warnungImFormular(t, wizardBody(t, db)); got != warnungNovember {
		t.Errorf("Warnung = %q, want %q", got, warnungNovember)
	}
}

func TestWizard_KeineWarnungWallbox2(t *testing.T) {
	db, id := warnungDB(t, store.WallboxJeWohnung, nil)
	pfad := strconv.FormatInt(id, 10)
	for wer, z := range andereZugaenge() {
		// Completing is open to them for a Teilstand, the form is the same.
		body := ablesungGet(t, z, db, "/ablesungen/"+pfad+"/bearbeiten", pfad, handleEditWizardForm)
		for _, weg := range []string{`id="wallbox-warnung"`, "Wallbox 2 fehlt", "warnungen&#34;"} {
			if strings.Contains(body, weg) {
				t.Errorf("%s: %q im Formular", wer, weg)
			}
		}
	}
	db, id = warnungDB(t, store.WallboxGetrennt, nil)
	body := editWizardBody(t, db, id)
	if got := warnungImFormular(t, body); got != "" || strings.Contains(body, warnungNovember) {
		t.Errorf("getrennt warnt: %q", got)
	}
}

// The first Ablesung has no consumption to calculate yet.
func TestWizard_KeineWarnungWallbox2OhneVorperiode(t *testing.T) {
	db := openTestDB(t)
	id, err := createPeriod(db, seedPeriodInputAt("2026-11-01"))
	if err != nil {
		t.Fatal(err)
	}
	if body := editWizardBody(t, db, id); strings.Contains(body, "Wallbox 2 fehlt") {
		t.Error("Warnung ohne Vorperiode")
	}
}

// The warning is for the screen only, never in a print (#609).
func TestWallboxWarnung_NichtImAusdruck(t *testing.T) {
	db, id := warnungDB(t, store.WallboxJeWohnung, nil)
	for seite, c := range map[string]struct{ body, warnung string }{
		"Detail":      {detailBody(t, db, id), `<p class="text-warning no-print">` + warnungNovember + `</p>`},
		"Korrigieren": {editWizardBody(t, db, id), `<div class="warning no-print" id="wallbox-warnung">`},
	} {
		mustContain(t, c.body, c.warnung, "@media print { .no-print { display: none !important; } }")
		if t.Failed() {
			t.Fatalf("%s: Warnung im Ausdruck", seite)
		}
	}
}

// Once a month of the Zeitraum has the value of Wallbox 2, the months without
// it are named with every Zuordnung: the order within the Wallboxen has no
// effect there.
func TestAbrechnung_WarnungWallbox2TeilweiseErfasst(t *testing.T) {
	w2 := 15.0
	db := openTestDB(t)
	abrechnungStammdaten(t, db, false)
	wallboxAblesungen(t, db, &w2, &w2, false)
	dezember := seedPeriodInputAt("2026-12-01")
	dezember.Readings["strom_gesamt"] = 200
	dezember.Readings["strom_wohnung2"] = 60
	dezember.Readings["strom_waermepumpe"] = 100
	dezember.Readings["strom_wallbox"] = 80
	if _, err := createPeriod(db, dezember); err != nil {
		t.Fatal(err)
	}
	// Each Ablesung of the test helpers comes with its Fixkosteneingabe.
	setzeZuordnung(t, db, "2026-11-01", store.WallboxGetrennt)
	setzeZuordnung(t, db, "2026-12-01", store.WallboxGetrennt)
	mustContain(t, abrechnungsSeite(t, db, "?jahr=2026&wohnung=2"),
		">Zählerwert Wallbox 2 fehlt: Dezember. Die Wallbox-Reihenfolge wirkt in diesen Monaten nicht.<")
	// November alone has its value.
	mustNotContain(t, abrechnungsSeite(t, db, "?jahr=2026&wohnung=2&teil=1&von=11&bis=11"), "Wallbox 2 fehlt")
}
