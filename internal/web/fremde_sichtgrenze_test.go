package web

import (
	"database/sql"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The tests of the Sichtgrenze for those who do not live in the apartment
// (#662): the Mieter of the other one, on the data of wechselDB with every Recht
// granted. A visitor without login sees no page at all (#671).

// fremdVorzeit are the values of Wohnung 2 from before its running
// Mietverhaeltnis. The house values of those months stay (Grundgebuehr,
// Strompreis, Vorzeit-Turm).
var fremdVorzeit = []string{
	"Viktoria Vorzeit", "Altweg 71",
	"611,13", "613,17", "617,19", "619,23", "627,27",
	"1.311,31", "1.313,33", "1.317,37", "1.319,39", "1.327,27",
	"173,71",
	"33.326",
	"Vorzeit-Schloss", "419,41", "Vorzeit-Dach", "431,43",
}

// fremdZeilen name Wohnung 2 in the tables of an Ablesung and a
// Fixkosteneingabe.
var fremdZeilen = []string{"<td>Wohnung 2</td>", "<th>Wohnung 2</th>", "Strom Wohnung 2", "Wärme Wohnung 2", "Wasser Wohnung 2", "Wallbox Wohnung 2"}

// fremdRollen are the viewers who do not live in Wohnung 2.
var fremdRollen = []string{"mieter1"}

// reFremdMiete is the Miete block of a card.
var reFremdMiete = regexp.MustCompile(`<div class="abschlag-value">\s*<div class="label">Miete</div>\s*<div class="amount">[^<]*</div>\s*</div>`)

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

// No page of the route table carries a value of Wohnung 2 from before its
// running Mietverhaeltnis, and a route for the Vermieter alone stays closed for
// the visitor.
func TestFremd_Routentabelle(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	alt, neu := sichtIDs(t, db)
	alteAblesungen, neueAblesungen := sichtAblesungIDs(t, db)
	ids := fremdIDs(alt, neu, alteAblesungen, neueAblesungen)
	for _, rolle := range fremdRollen {
		for pfad, body := range fremdSeiten(t, mux, cookies, rolle, ids) {
			for _, nicht := range fremdVorzeit {
				if strings.Contains(body, nicht) {
					t.Errorf("%s %s: contains %q of Wohnung 2", rolle, pfad, nicht)
				}
			}
			id, ablesung := strings.CutPrefix(pfad, "/ablesungen/")
			if !ablesung {
				id, _ = strings.CutPrefix(pfad, "/fixkosten/")
			}
			id, _, _ = strings.Cut(id, "?")
			if (ablesung && slices.Contains(alteAblesungen, id)) || (strings.HasPrefix(pfad, "/fixkosten/") && slices.Contains(alt, id)) {
				for _, nicht := range fremdZeilen {
					if strings.Contains(body, nicht) {
						t.Errorf("%s %s: contains %q", rolle, pfad, nicht)
					}
				}
			}
		}
	}
	// Missing a value proves something only if the Vermieter's pages have it.
	var vermieter strings.Builder
	for _, body := range fremdSeiten(t, mux, cookies, "vermieter", ids) {
		vermieter.WriteString(body)
	}
	mustContain(t, vermieter.String(), fremdVorzeit...)
	mustContain(t, vermieter.String(), "<td>Wohnung 2</td>", "<th>Wohnung 2</th>", "Strom Wohnung 2")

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

// Of the running Mietverhaeltnis the other apartment sees what the Vermieter
// sees, the values of the house stay for every month.
func TestFremd_LaufendesMietverhaeltnis(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	alt, _ := sichtIDs(t, db)
	alteAblesungen, _ := sichtAblesungIDs(t, db)
	karte := func(rolle, pfad string) string {
		return reSichtHilfeID.ReplaceAllString(wechselKarte(t, seite(t, mux, cookies[rolle], pfad)), "hilfe")
	}
	for _, rolle := range fremdRollen {
		body := seite(t, mux, cookies[rolle], "/dashboard")
		if m := wechselVerlauf(t, body, 2); len(m) != 2 || m["Mär 2025"].saldo == "" {
			t.Errorf("%s: months of Wohnung 2 %v, want März and April", rolle, m)
		}
		if m := wechselVerlauf(t, body, 1); len(m) != len(wechselMonate) {
			t.Errorf("%s: months of Wohnung 1 %v, want all", rolle, m)
		}

		// A month of the former tenants and the vacant one: no amounts, and no
		// claim that there was no Mietverhaeltnis.
		for _, pfad := range []string{"/dashboard?bis=2025-01-01", "/dashboard?bis=2025-02-01", "/dashboard?jahr=2024"} {
			k := karte(rolle, pfad)
			mustContain(t, k, "Keine Werte für ")
			mustNotContain(t, k, "stat-value", "Guthaben", "Nachzahlung", `class="amount"`, "Kein Mietverhältnis")
		}

		// The house: an entry, the price and the meters of a former month.
		mustContain(t, seite(t, mux, cookies[rolle], "/sonderkosten?jahr=alle"), "Vorzeit-Turm")
		mustContain(t, seite(t, mux, cookies[rolle], "/fixkosten/"+alt[0]), "0,31", "Je Wohneinheit")
		mustContain(t, seite(t, mux, cookies[rolle], "/ablesungen/"+alteAblesungen[0]), "Strom Netzbezug", "Wärmepumpe")
	}
	// Every Recht is granted, so the card of the running tenancy is the same as
	// the Vermieter's, but for the Miete, which the other apartment never gets.
	for _, pfad := range []string{"/dashboard", "/dashboard?bis=2025-03-01"} {
		g, v := karte("mieter1", pfad), karte("vermieter", pfad)
		if !reFremdMiete.MatchString(v) {
			t.Fatalf("%s: card of the Vermieter without the Miete", pfad)
		}
		v = reFremdMiete.ReplaceAllString(v, "")
		if strings.Join(strings.Fields(g), " ") != strings.Join(strings.Fields(v), " ") {
			t.Errorf("%s: card of mieter1 differs from the Vermieter's:\n%s\n%s", pfad, g, v)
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

// In a Leerstand those who do not live there see nothing of the apartment, also
// after an Auszug entered late.
func TestFremd_Leerstand(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	fremdBeende(t, db, "2025-03-01")
	alt, neu := sichtIDs(t, db)
	alteAblesungen, neueAblesungen := sichtAblesungIDs(t, db)
	ids := fremdIDs(alt, neu, alteAblesungen, neueAblesungen)
	for _, rolle := range fremdRollen {
		seiten := fremdSeiten(t, mux, cookies, rolle, ids)
		for pfad, body := range seiten {
			for _, nicht := range append(append([]string{`data-wohnung="2"`, "Summe Wohnung 2", `value="wohnung2"`, "900,00"}, fremdVorzeit...), fremdZeilen...) {
				if strings.Contains(body, nicht) {
					t.Errorf("%s %s: contains %q", rolle, pfad, nicht)
				}
			}
		}
		if n := strings.Count(seiten["/dashboard"], `<div class="panel stat-card">`); n != 1 {
			t.Errorf("%s: %d cards of apartments, want Wohnung 1 alone", rolle, n)
		}
		mustContain(t, seiten["/dashboard"], `data-wohnung="1"`)
		mustContain(t, seiten["/sonderkosten?jahr=alle"], "Vorzeit-Turm")
	}
	mustContain(t, seite(t, mux, cookies["vermieter"], "/dashboard"), `data-wohnung="2"`)

	// With the right for Wohnung 2 alone: the page does not claim that nothing
	// is granted.
	recht, _ := store.WohnungRecht(2)
	saveStammdaten(t, db, func(s *store.StammdatenSave) {
		s.Berechtigungen = store.DefaultBerechtigungen()
		s.Berechtigungen[store.ZelleEigene] = map[store.Recht]bool{}
		s.Berechtigungen[store.ZelleFremde] = map[store.Recht]bool{recht: true}
	})
	body := seite(t, mux, cookies["mieter1"], "/dashboard")
	mustContain(t, body, "Zurzeit gibt es hier keine Werte zu sehen.")
	mustNotContain(t, body, "nichts freigegeben")
}

// In Eigennutzung only the months after the last Auszug show.
func TestFremd_Eigennutzung(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	fremdBeende(t, db, "2025-03-01")
	setStatus(t, db, 2, store.StatusEigennutzung)
	_, neu := sichtIDs(t, db)
	april, maerz := "/fixkosten/"+neu[0], "/fixkosten/"+neu[1]
	for _, rolle := range fremdRollen {
		body := seite(t, mux, cookies[rolle], "/dashboard")
		if m := wechselVerlauf(t, body, 2); len(m) != 1 || m["Apr 2025"].kosten == 0 {
			t.Errorf("%s: months of Wohnung 2 %v, want April alone", rolle, m)
		}
		mustContain(t, wechselKarte(t, seite(t, mux, cookies[rolle], "/dashboard?bis=2025-03-01")), "Keine Werte für März 2025.")
		mustNotContain(t, seite(t, mux, cookies[rolle], maerz), fremdZeilen...)
		mustContain(t, seite(t, mux, cookies[rolle], april), "<td>Wohnung 2</td>")
		mustNotContain(t, seite(t, mux, cookies[rolle], "/sonderkosten?jahr=alle"), "Vorzeit-Schloss", "Vorzeit-Dach")
		// The not umlegbar amount of January 2025 stays off the card too.
		mustNotContain(t, body, "431,43")
		mustNotContain(t, seite(t, mux, cookies[rolle], "/dashboard?bis=2025-04-01"), "431,43")
	}
}

// Deleting the last Mietverhaeltnis lifts the boundary (the confirmation says
// so), one that is left and not running keeps the Leerstand.
func TestFremd_LetztesMietverhaeltnisGeloescht(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	alt, _ := sichtIDs(t, db)
	loesche := func() {
		t.Helper()
		l := mvListe(t, db)
		if err := store.DeleteMietverhaeltnis(db, l[len(l)-1].ID); err != nil {
			t.Fatal(err)
		}
	}
	loesche()
	oktober := "/fixkosten/" + alt[len(alt)-1]
	mustNotContain(t, seite(t, mux, cookies["mieter1"], oktober), "611,13", "<td>Wohnung 2</td>")
	loesche()
	body := seite(t, mux, cookies["mieter1"], oktober)
	mustContain(t, body, "611,13", "<td>Wohnung 2</td>")
	mustNotContain(t, body, "1.311,31") // the Miete stays with the apartment
	mustContain(t, seite(t, mux, cookies["mieter1"], "/sonderkosten?jahr=alle"), "Vorzeit-Schloss")
}

// The handover reading counts to the last month of the former tenants, so the
// meters of Wohnung 2 in it stay hidden, with and without an Abrechnungsmonat.
func TestFremd_Uebergabeablesung(t *testing.T) {
	for _, monat := range []string{"2025-02-01", ""} {
		mux, db, cookies := sichtUebergabe(t)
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

// The split into Wallbox 1 and Wallbox 2 is a value of the apartments: a month
// Wohnung 2 hides shows none, on the card of Wohnung 1 and on the house card.
func TestFremd_Wallbox(t *testing.T) {
	mux, db, cookies := sichtMux(t)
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

// The other apartment records no Sonderkosten for Wohnung 2.
func TestFremd_SonderkostenErfassen(t *testing.T) {
	mux, _, cookies := sichtMux(t)
	for _, monat := range []string{"2025-01", "2025-03"} {
		form := gueltigesSonderkostenForm()
		form.Set("monat", monat)
		form.Set("objekt", store.ObjektWohnung2)
		if w := postSonderkosten(t, mux, cookies["mieter1"], form); w.Code != http.StatusForbidden {
			t.Errorf("mieter1, %s: %d, want 403", monat, w.Code)
		}
	}
}

// The rule is the same for Wohnung 1, with its Rest rows of the Ablesung.
func TestFremd_WohnungEins(t *testing.T) {
	mux, db, cookies := sichtMux(t)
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
	for _, rolle := range []string{"mieter2"} {
		for _, pfad := range pfade("2025-03-01") {
			mustNotContain(t, seite(t, mux, cookies[rolle], pfad), eins...)
		}
		april := pfade("2025-04-01")
		mustContain(t, seite(t, mux, cookies[rolle], april[0]), "Haushalt Wohnung 1")
		mustContain(t, seite(t, mux, cookies[rolle], april[1]), "<td>Wohnung 1</td>")
	}
	mustContain(t, seite(t, mux, cookies["vermieter"], pfade("2025-03-01")[0]), "Haushalt Wohnung 1", "Wasser Wohnung 1")
}
