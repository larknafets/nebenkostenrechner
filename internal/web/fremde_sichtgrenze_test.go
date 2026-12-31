package web

import (
	"database/sql"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Nothing of the other apartment reaches a logged-in Mieter (#673), on the data
// of wechselDB with every Recht granted. A visitor without login sees no page at
// all (#671).

// fremdVorzeit are the values of Wohnung 2 from before its running
// Mietverhaeltnis. The house values of those months stay (Grundgebuehr,
// Strompreis).
var fremdVorzeit = []string{
	"Viktoria Vorzeit", "Altweg 71",
	"611,13", "613,17", "617,19", "619,23", "627,27",
	"1.311,31", "1.313,33", "1.317,37", "1.319,39", "1.327,27",
	"173,71",
	"33.326",
	"Vorzeit-Schloss", "419,41", "Vorzeit-Dach", "431,43",
}

// fremdLaufend name Wohnung 2 in its running Mietverhaeltnis: its cards, its
// sums and its amounts.
var fremdLaufend = []string{"Nora Neu", "Neuweg 2", `data-wohnung="2"`, "<strong>Wohnung 2</strong>", "Summe Wohnung 2", `value="wohnung2"`, "900,00"}

// fremdZeilen name Wohnung 2 in the tables of an Ablesung and a
// Fixkosteneingabe.
var fremdZeilen = []string{"<td>Wohnung 2</td>", "<th>Wohnung 2</th>", "Strom Wohnung 2", "Wärme Wohnung 2", "Wasser Wohnung 2", "Wallbox Wohnung 2"}

// fremdRollen are the viewers who do not live in Wohnung 2.
var fremdRollen = []string{"mieter1"}

// fremdAlteHaekchen saves every box of the matrix that was dropped, as an
// installation may still hold them: "fremde Wohnung" and "Nicht angemeldet".
func fremdAlteHaekchen(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, zelle := range []string{"angemeldet_fremde", "nicht_angemeldet"} {
		for _, r := range store.Rechte {
			if _, err := db.Exec(`INSERT OR REPLACE INTO berechtigungen (recht, rolle, erlaubt) VALUES (?, ?, 1)`, string(r.Recht), zelle); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// fremdBeende enters the Auszug of the running tenant of Wohnung 2 late, after
// amounts for later months are stored.
func fremdBeende(t *testing.T, db *sql.DB, auszug string) {
	t.Helper()
	for _, m := range mvListe(t, db) {
		if m.Auszug == "" {
			m.Auszug = auszug
			if _, err := store.SaveMietverhaeltnis(db, m); err != nil {
				t.Fatalf("Auszug %s: %v", auszug, err)
			}
		}
	}
}

// fremdSeiten are all pages of sichtRouten, "{id}" filled with every record.
func fremdSeiten(t *testing.T, mux *http.ServeMux, cookies map[string][]*http.Cookie, rolle string, ids func(muster string) []string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for name, klasse := range sichtRouten {
		for _, muster := range klasse.pfade {
			alle := []string{""}
			if strings.Contains(muster, "{id}") {
				alle = ids(muster)
			}
			for _, id := range alle {
				pfad := strings.ReplaceAll(muster, "{id}", id)
				w := getMitCookies(t, mux, pfad, cookies[rolle])
				want := http.StatusOK
				// A complete Ablesung is corrected by the Vermieter alone.
				if klasse.sichtbar != 0 && rolle != "vermieter" {
					want = klasse.sichtbar
				}
				// The start page only leads on.
				if pfad == "/" {
					want = w.Code
				}
				if w.Code != want {
					t.Errorf("%s %s: %s: status %d, want %d", rolle, name, pfad, w.Code, want)
				}
				out[pfad] = w.Body.String()
			}
		}
	}
	return out
}

func fremdIDs(fixkostenAlt, fixkostenNeu, ablesungAlt, ablesungNeu []string) func(string) []string {
	return func(muster string) []string {
		if strings.HasPrefix(muster, "/ablesungen/") {
			return append(slices.Clone(ablesungAlt), ablesungNeu...)
		}
		return append(slices.Clone(fixkostenAlt), fixkostenNeu...)
	}
}

// No page of the route table carries anything of Wohnung 2, neither card nor
// meter nor cost, not even with the boxes saved before, and a route for the
// Vermieter alone stays closed for the visitor. The values of the house stay
// for every month.
func TestFremd_Routentabelle(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	mietet(t, db, 1) // fremdRollen lives there
	fremdAlteHaekchen(t, db)
	alt, neu := sichtIDs(t, db)
	alteAblesungen, neueAblesungen := sichtAblesungIDs(t, db)
	ids := fremdIDs(alt, neu, alteAblesungen, neueAblesungen)
	nie := slices.Concat(fremdVorzeit, fremdLaufend, fremdZeilen)
	for _, rolle := range fremdRollen {
		seiten := fremdSeiten(t, mux, cookies, rolle, ids)
		for pfad, body := range seiten {
			for _, nicht := range nie {
				if strings.Contains(body, nicht) {
					t.Errorf("%s %s: contains %q of Wohnung 2", rolle, pfad, nicht)
				}
			}
		}
		if n := strings.Count(seiten["/dashboard"], `<div class="panel stat-card">`); n != 1 {
			t.Errorf("%s: %d cards of apartments, want Wohnung 1 alone", rolle, n)
		}
		mustContain(t, seiten["/dashboard"], `data-wohnung="1"`)
		// The house: the price and the meters of a former month.
		mustContain(t, seiten["/fixkosten/"+alt[0]], "0,31", "Je Wohneinheit", "<td>Wohnung 1</td>")
		mustContain(t, seiten["/ablesungen/"+alteAblesungen[0]], "Strom Netzbezug", "Wärmepumpe", "Haushalt Wohnung 1")
	}
	// Missing a value proves something only if the Vermieter's pages have it.
	var vermieter strings.Builder
	for _, body := range fremdSeiten(t, mux, cookies, "vermieter", ids) {
		vermieter.WriteString(body)
	}
	vermieter.WriteString(sichtNurVermieterSeiten(t, mux, cookies))
	mustContain(t, vermieter.String(), fremdVorzeit...)
	mustContain(t, vermieter.String(), "Nora Neu", "Neuweg 2", `data-wohnung="2"`, "<strong>Wohnung 2</strong>", "900,00",
		"<td>Wohnung 2</td>", "<th>Wohnung 2</th>", "Strom Wohnung 2")

	for _, r := range testRouten(NewZugang(festeRolle{}, matrixAus{})) {
		if r.Anspruch != NurVermieter {
			continue
		}
		pfad := strings.ReplaceAll(r.Pfad, "{id}", neu[0])
		var code int
		if r.Methode == http.MethodGet {
			code = getMitCookies(t, mux, pfad, nil).Code
		} else {
			code = postPfad(t, mux, nil, pfad, nil).Code
		}
		if code != http.StatusFound {
			t.Errorf("%s %s: visitor gets %d, want the login", r.Methode, r.Pfad, code)
		}
	}
}

// An entry of the other apartment changes nothing on the Dashboard, not even
// the years and months to choose from.
func TestFremd_MonatsauswahlOhneFremdeSonderkosten(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	mietet(t, db, 1)
	dashboard := func(rolle string) string {
		return reSichtHilfeID.ReplaceAllString(seite(t, mux, cookies[rolle], "/dashboard"), "hilfe")
	}
	mieter, vermieter := dashboard("mieter1"), dashboard("vermieter")
	mustContain(t, mieter, `data-wohnung="1"`)
	if _, err := store.CreateSonderkosten(db, store.Sonderkosten{Monat: "2027-06-01", Betreff: "Fremd-Kamin", Art: store.ArtReparatur, Betrag: 77, Objekt: store.ObjektWohnung2, Umlegbar: true}); err != nil {
		t.Fatal(err)
	}
	if dashboard("vermieter") == vermieter {
		t.Error("the entry does not change the Dashboard of the Vermieter, the test proves nothing")
	}
	if dashboard("mieter1") != mieter {
		t.Error("an entry of Wohnung 2 changes the Dashboard of the Mieter of Wohnung 1")
	}
}

// The handover reading counts to the last month of the former tenants, so the
// meters of Wohnung 2 in it stay hidden, with and without an Abrechnungsmonat.
func TestFremd_Uebergabeablesung(t *testing.T) {
	for _, monat := range []string{"2025-02-01", ""} {
		mux, db, cookies := sichtUebergabe(t)
		mietet(t, db, 1)
		id, err := store.CreatePeriod(db, store.PeriodInput{ReadingDate: "2025-03-02", Monat: monat, Readings: map[string]float64{"strom_wohnung2": 88123, "strom_gesamt": 99123}})
		if err != nil {
			t.Fatal(err)
		}
		pfad := "/ablesungen/" + strconv.FormatInt(id, 10)
		for _, rolle := range fremdRollen {
			body := seite(t, mux, cookies[rolle], pfad)
			mustContain(t, body, "99.123")
			mustNotContain(t, body, "88.123", "Strom Wohnung 2")
		}
		mustNotContain(t, seite(t, mux, cookies["mieter1"], pfad+"/bearbeiten"), "88123", "88.123")
		mustContain(t, seite(t, mux, cookies["vermieter"], pfad), "88.123")
	}
}

// The split into Wallbox 1 and Wallbox 2 is a value of the apartments: a viewer
// of one apartment sees none, on the card of Wohnung 1 and on the house card.
func TestFremd_Wallbox(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	mietet(t, db, 1)
	// wechselDB reads no optional meter, the split needs the one of Wallbox 2.
	if _, err := db.Exec(`INSERT INTO meter_readings (period_id, meter_id, zaehlerstand)
		SELECT p.id, m.id, 40 * p.id FROM periods p, meters m WHERE m.key = ?`, store.MeterKeyWallboxWohnung2); err != nil {
		t.Fatal(err)
	}
	zuordnung := func(z store.WallboxZuordnung) {
		t.Helper()
		if _, err := db.Exec(`UPDATE fixkosten_eingaben SET wallbox_zuordnung = ?`, z); err != nil {
			t.Fatal(err)
		}
	}

	zuordnung(store.WallboxWohnung1)
	for _, rolle := range fremdRollen {
		body := seite(t, mux, cookies[rolle], "/dashboard?bis=2025-01-01")
		mustContain(t, body, `<div class="muted">Wallboxen</div>`)
		mustNotContain(t, body, "Wallbox 2")
	}
	mustContain(t, seite(t, mux, cookies["vermieter"], "/dashboard?bis=2025-01-01"), "Wallbox 2")

	zuordnung(store.WallboxGetrennt)
	for _, rolle := range fremdRollen {
		for _, pfad := range []string{"/dashboard", "/dashboard?jahr=2024"} {
			body := seite(t, mux, cookies[rolle], pfad)
			mustContain(t, body, "<strong>Wallboxen</strong>")
			mustNotContain(t, body, "Wallbox 1", "Wallbox 2")
		}
	}
	mustContain(t, seite(t, mux, cookies["vermieter"], "/dashboard"), "Wallbox 1", "Wallbox 2")
}

// The rule is the same for Wohnung 1, with its Rest rows of the Ablesung.
func TestFremd_WohnungEins(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	fremdAlteHaekchen(t, db)
	setStatus(t, db, 1, store.StatusVermietet)
	if _, err := store.SaveMietverhaeltnis(db, store.Mietverhaeltnis{ApartmentID: 1, Name: "Erik Eins", Einzug: "2025-04-01"}); err != nil {
		t.Fatal(err)
	}
	pfade := func(monat string) []string {
		t.Helper()
		var ablesung, fixkosten int64
		if err := db.QueryRow(`SELECT (SELECT id FROM periods WHERE monat = ?1), (SELECT id FROM fixkosten_eingaben WHERE monat = ?1)`, monat).Scan(&ablesung, &fixkosten); err != nil {
			t.Fatal(err)
		}
		return []string{"/ablesungen/" + strconv.FormatInt(ablesung, 10), "/fixkosten/" + strconv.FormatInt(fixkosten, 10)}
	}
	eins := []string{"<td>Wohnung 1</td>", "<th>Wohnung 1</th>", "Strom Wohnung 1", "Wasser Wohnung 1", "Wärme Wohnung 1", "Haushalt Wohnung 1"}
	for _, monat := range []string{"2025-03-01", "2025-04-01"} {
		for _, pfad := range pfade(monat) {
			mustNotContain(t, seite(t, mux, cookies["mieter2"], pfad), eins...)
		}
	}
	mustContain(t, seite(t, mux, cookies["mieter2"], pfade("2025-04-01")[1]), "<td>Wohnung 2</td>")
	mustContain(t, seite(t, mux, cookies["vermieter"], pfade("2025-03-01")[0]), "Haushalt Wohnung 1", "Wasser Wohnung 1")
}
