package web

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The tests of the Sichtgrenze (#647): the pages over the mux, per role, with
// every Recht granted that can be granted.

// sichtMux is wechselDB behind logins, with every Recht granted and the
// cookies of the roles.
func sichtMux(t *testing.T) (*http.ServeMux, *sql.DB, map[string][]*http.Cookie) {
	t.Helper()
	t.Setenv("VERMIETER_PASSWORD", "geheim")
	t.Setenv("MIETER_WOHNUNG1_PASSWORD", "eins")
	t.Setenv("MIETER_WOHNUNG2_PASSWORD", "zwei")
	mux, db := wechselDB(t)
	sichtAlleRechte(t, db)
	// A house entry from before the move-in: not tied to Wohnung 2.
	sichtSonderkosten(t, db, "2024-11-01", "Vorzeit-Turm", 439.43)
	return mux, db, map[string][]*http.Cookie{
		"vermieter": loginCookies(t, mux, "vermieter", "geheim"),
		"mieter1":   loginCookies(t, mux, "mieter_wohnung1", "eins"),
		"mieter2":   loginCookies(t, mux, "mieter_wohnung2", "zwei"),
	}
}

func sichtAlleRechte(t *testing.T, db *sql.DB) {
	t.Helper()
	b := store.DefaultBerechtigungen()
	for _, zelle := range store.Zellen {
		for _, r := range store.Rechte {
			b[zelle][r.Recht] = r.Hat(zelle)
		}
	}
	saveStammdaten(t, db, func(s *store.StammdatenSave) { s.Berechtigungen = b })
}

func sichtSonderkosten(t *testing.T, db *sql.DB, monat, betreff string, betrag float64) {
	t.Helper()
	if _, err := store.CreateSonderkosten(db, store.Sonderkosten{Monat: monat, Betreff: betreff, Art: store.ArtReparatur, Betrag: betrag, Objekt: store.ObjektHaus, Umlegbar: true, Logik: store.LogikWohneinheit}); err != nil {
		t.Fatalf("CreateSonderkosten %s: %v", betreff, err)
	}
}

// sichtVorzeit is what no page may carry for the Mieter of Wohnung 2: the
// entries of the former tenants and every way of naming a month before the
// move-in. The readings of wechselDB are dated the first of their month.
func sichtVorzeit() []string {
	out := append([]string{"Vorzeit-Turm", "439,43"}, wechselVorzeit...)
	for _, m := range wechselMonate[:5] {
		out = append(out, store.MonatLabel(m.monat), germanPeriodLabelShort(m.monat), m.monat[:7], formatDatumDE(m.monat))
	}
	return append(out, "jahr=2024", ">2024<", "Jahr 2024")
}

// sichtIDs are the ids of the Fixkosteneingaben before and from the move-in.
func sichtIDs(t *testing.T, db *sql.DB) (verborgen, sichtbar []string) {
	t.Helper()
	eingaben, err := store.AllFixkostenEingaben(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range eingaben {
		if e.Monat < wechselEinzug {
			verborgen = append(verborgen, strconv.FormatInt(e.ID, 10))
		} else {
			sichtbar = append(sichtbar, strconv.FormatInt(e.ID, 10))
		}
	}
	return verborgen, sichtbar
}

// sichtAblesungIDs are the ids of the Ablesungen before and from the move-in.
func sichtAblesungIDs(t *testing.T, db *sql.DB) (verborgen, sichtbar []string) {
	t.Helper()
	perioden, err := store.AllPeriods(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range perioden {
		if p.Monat < wechselEinzug {
			verborgen = append(verborgen, strconv.FormatInt(p.ID, 10))
		} else {
			sichtbar = append(sichtbar, strconv.FormatInt(p.ID, 10))
		}
	}
	return verborgen, sichtbar
}

// sichtRoute says how TestSichtgrenze_Routentabelle treats a route that is not
// for the Vermieter alone.
type sichtRoute struct {
	// pfade are requested by the Mieter, "{id}" with the Fixkosteneingaben,
	// under /ablesungen with the Ablesungen.
	pfade []string
	// sichtbar is the status of a visible "{id}", 0 for a page.
	sichtbar int
	// sonst is why the route has no pfade.
	sonst string
}

// sichtRouten classifies the routes. A route that is missing here fails the
// test: decide what it may show before adding it.
var sichtRouten = map[string]sichtRoute{
	"GET /":                 {pfade: []string{"/"}},
	"GET " + picoPath:       {sonst: "stylesheet"},
	"POST /login":           {sonst: "no data"},
	"POST /logout":          {sonst: "no data"},
	"GET /update-check":     {sonst: "asks GitHub, no data of the house"},
	"GET /berechnungslogik": {pfade: []string{"/berechnungslogik"}},
	"GET /dashboard": {pfade: []string{
		"/dashboard", "/dashboard?jahr=2024", "/dashboard?jahr=2025", "/dashboard?bis=2025-01-01",
		"/dashboard?bis=2025-02-01", "/dashboard?jahr=2024&bis=2024-11-01", "/dashboard?bis=2025-03-01",
	}},
	"GET /stammdaten": {pfade: []string{
		"/stammdaten", "/stammdaten?angelegt=1", "/stammdaten?geaendert=1&vorher_einzug=2024-10-01&vorher_auszug=2024-10-01",
	}},
	"GET /fixkosten": {pfade: []string{
		"/fixkosten", "/fixkosten?imported=2", "/fixkosten?geloescht=2024-12-01", "/fixkosten?geloescht=2025-01-01",
	}},
	"GET /fixkosten/{id}": {pfade: []string{"/fixkosten/{id}", "/fixkosten/{id}?alt=2024-12-01", "/fixkosten/{id}?alt=2025-01-01"}},
	"GET /sonderkosten": {pfade: []string{
		"/sonderkosten", "/sonderkosten?jahr=2024", "/sonderkosten?jahr=2025", "/sonderkosten?jahr=alle",
		"/sonderkosten?jahr=2025&art=reparatur&objekt=wohnung2", "/sonderkosten?jahr=alle&objekt=haus",
	}},
	"POST /sonderkosten": {sonst: "TestSichtgrenze_SonderkostenErfassen"},

	"GET /ablesungen":      {pfade: []string{"/ablesungen", "/ablesungen?gespeichert=1", "/ablesungen?imported=2"}},
	"GET /ablesungen/neu":  {pfade: []string{"/ablesungen/neu"}},
	"POST /ablesungen":     {sonst: "TestSichtgrenze_AblesungVorDemEinzugErfassen"},
	"GET /ablesungen/{id}": {pfade: []string{"/ablesungen/{id}", "/ablesungen/{id}?fixkosten_fehlen=1"}},
	// A visible complete Ablesung is for the Vermieter alone.
	"GET /ablesungen/{id}/bearbeiten": {pfade: []string{"/ablesungen/{id}/bearbeiten"}, sichtbar: http.StatusForbidden},
	"POST /ablesungen/{id}":           {sonst: "TestSichtgrenze_AblesungTeilstandAbschliessen"},
}

// Every route of the table is either for the Vermieter alone or classified,
// and none of the classified pages carries anything from before the move-in.
func TestSichtgrenze_Routentabelle(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	// An open month before the move-in, for the hints about missing Fixkosten.
	var dezember int64
	if err := db.QueryRow(`SELECT id FROM fixkosten_eingaben WHERE monat = '2024-12-01'`).Scan(&dezember); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteFixkostenEingabe(db, dezember); err != nil {
		t.Fatal(err)
	}
	verborgen, sichtbar := sichtIDs(t, db)
	alteAblesungen, neueAblesungen := sichtAblesungIDs(t, db)

	var vermieter strings.Builder
	benutzt := map[string]bool{}
	for _, r := range testRouten(NewZugang(festeRolle{}, matrixAus{})) {
		name := r.Methode + " " + r.Pfad
		if r.Anspruch == NurVermieter {
			pfad := strings.ReplaceAll(r.Pfad, "{id}", sichtbar[0])
			var w int
			if r.Methode == http.MethodGet {
				w = getMitCookies(t, mux, pfad, cookies["mieter2"]).Code
			} else {
				w = postPfad(t, mux, cookies["mieter2"], pfad, url.Values{}).Code
			}
			if w != http.StatusForbidden {
				t.Errorf("%s: Mieter gets %d, want 403", name, w)
			}
			continue
		}
		klasse, ok := sichtRouten[name]
		if !ok || (len(klasse.pfade) == 0) == (klasse.sonst == "") {
			t.Errorf("route %s is not classified in sichtRouten", name)
			continue
		}
		benutzt[name] = true
		for _, muster := range klasse.pfade {
			alt, neu := verborgen, sichtbar
			if strings.HasPrefix(muster, "/ablesungen/") {
				alt, neu = alteAblesungen, neueAblesungen
			}
			ids := []string{""}
			if strings.Contains(muster, "{id}") {
				ids = append(append([]string{}, alt...), neu...)
			}
			for _, id := range ids {
				pfad := strings.ReplaceAll(muster, "{id}", id)
				w := getMitCookies(t, mux, pfad, cookies["mieter2"])
				body := w.Body.String()
				if id != "" && slices.Contains(alt, id) {
					fehlt := getMitCookies(t, mux, strings.ReplaceAll(muster, "{id}", "999999"), cookies["mieter2"])
					if w.Code != http.StatusNotFound || w.Code != fehlt.Code || body != fehlt.Body.String() {
						t.Errorf("%s: %d %q, want the answer of a missing one (%d)", pfad, w.Code, body, fehlt.Code)
					}
				} else if id != "" && klasse.sichtbar != 0 {
					if w.Code != klasse.sichtbar {
						t.Errorf("%s: status %d, want %d", pfad, w.Code, klasse.sichtbar)
					}
				} else if w.Code >= http.StatusBadRequest {
					t.Errorf("%s: status %d: %s", pfad, w.Code, body)
				}
				for _, nicht := range sichtVorzeit() {
					if strings.Contains(body, nicht) {
						t.Errorf("%s: contains %q from before the move-in", pfad, nicht)
					}
				}
				vermieter.WriteString(getMitCookies(t, mux, pfad, cookies["vermieter"]).Body.String())
			}
		}
	}
	for name := range sichtRouten {
		if !benutzt[name] {
			t.Errorf("sichtRouten names %s, which the route table has not", name)
		}
	}
	// What is missed above is on a page of the Vermieter, or missing it proves
	// nothing. December has no Fixkosteneingabe here.
	for _, want := range sichtVorzeit() {
		switch want {
		case "617,19", "1.317,37", "45,45", "0,3139", "2024-12", ">2024<":
			continue
		}
		if !strings.Contains(vermieter.String(), want) {
			t.Errorf("no page of the Vermieter contains %q", want)
		}
	}
}

var reSichtHilfeID = regexp.MustCompile(`hilfe-\d+`)

// A page of the Mieter is the same whether the months before the move-in exist
// or not: nothing of them shapes a sum, a balance, a bar or a scale.
func TestSichtgrenze_WieOhneVorzeit(t *testing.T) {
	seiten := []string{"/dashboard", "/dashboard?bis=2025-03-01", "/fixkosten", "/sonderkosten?jahr=alle"}
	mux, db, cookies := sichtMux(t)
	sichtSonderkosten(t, db, "2025-03-01", "Neu-Zaun", 30)
	lies := func() []string {
		var out []string
		for _, p := range seiten {
			out = append(out, reSichtHilfeID.ReplaceAllString(seite(t, mux, cookies["mieter2"], p), "hilfe"))
		}
		return out
	}
	mit := lies()

	verborgen, _ := sichtIDs(t, db)
	for _, id := range verborgen {
		n, _ := strconv.ParseInt(id, 10, 64)
		if err := store.DeleteFixkostenEingabe(db, n); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`DELETE FROM sonderkosten WHERE monat < ?`, wechselEinzug); err != nil {
		t.Fatal(err)
	}
	// February stays: the consumption of March is the difference to it.
	periods, err := store.AllPeriods(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range periods {
		if p.Monat < wechselLeerstand {
			if err := store.DeletePeriod(db, p.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	for i, ohne := range lies() {
		if mit[i] != ohne {
			a, b := strings.Split(mit[i], "\n"), strings.Split(ohne, "\n")
			for j := range a {
				if j >= len(b) || a[j] != b[j] {
					t.Errorf("%s: differs from the page without the months before, line %d: %q", seiten[i], j, a[j])
					break
				}
			}
		}
	}

	// The balances of both apartments start at the move-in.
	body := seite(t, mux, cookies["mieter2"], "/dashboard")
	for wohnung, gezahlt := range map[int]float64{1: 0, 2: 250} {
		zeilen := wechselVerlauf(t, body, wohnung)
		if len(zeilen) != 2 {
			t.Fatalf("Wohnung %d: months %v, want März and April", wohnung, zeilen)
		}
		maerz := deZahl(t, zeilen["Mär 2025"].saldo)
		if want := gezahlt - zeilen["Mär 2025"].kosten; maerz-want > 0.005 || want-maerz > 0.005 {
			t.Errorf("Wohnung %d: Saldo März %.2f, want %.2f", wohnung, maerz, want)
		}
	}
}

// Without a Mietverhaeltnis of the own apartment the Mieter of Wohnung 1 has no
// boundary of its own: the months before show. Of Wohnung 2 it shows the
// running Mietverhaeltnis only (#662).
func TestSichtgrenze_OhneEigenesMietverhaeltnis(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	var alles strings.Builder
	verborgen, sichtbar := sichtIDs(t, db)
	pfade := []string{"/dashboard?jahr=2024", "/dashboard", "/fixkosten", "/sonderkosten?jahr=alle"}
	for _, id := range append(verborgen, sichtbar...) {
		pfade = append(pfade, "/fixkosten/"+id)
	}
	for _, p := range pfade {
		alles.WriteString(seite(t, mux, cookies["mieter1"], p))
	}
	mustContain(t, alles.String(), "Okt 2024", "Vorzeit-Turm", "43,43")
	mustNotContain(t, alles.String(), "Vorzeit-Schloss", "611,13")
}

// The last Mietverhaeltnis deleted lifts the boundary (the confirmation says
// so, TestMietverhaeltnis_Anlegen). One that is left, but not running, hides
// every month.
func TestSichtgrenze_LoeschenUndKeinLaufendes(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	loesche := func(name string) {
		t.Helper()
		for _, m := range mvListe(t, db) {
			if m.Name == name {
				w := postPfad(t, mux, cookies["vermieter"], "/stammdaten/mietverhaeltnisse/"+strconv.FormatInt(m.ID, 10)+"/loeschen", url.Values{"stand": {mietverhaeltnisStand(m)}})
				if w.Code != http.StatusFound {
					t.Fatalf("delete %s: %d %s", name, w.Code, w.Body.String())
				}
				return
			}
		}
		t.Fatalf("no Mietverhältnis %s", name)
	}

	loesche("Nora Neu")
	verborgen, sichtbar := sichtIDs(t, db)
	for _, p := range []string{"/dashboard", "/dashboard?jahr=2024", "/fixkosten", "/sonderkosten?jahr=alle"} {
		body := seite(t, mux, cookies["mieter2"], p)
		for _, m := range wechselMonate {
			for _, nicht := range []string{store.MonatLabel(m.monat), germanPeriodLabelShort(m.monat), m.monat[:7]} {
				if strings.Contains(body, nicht) {
					t.Errorf("%s: contains %q", p, nicht)
				}
			}
		}
		for _, nicht := range sichtVorzeit() {
			if nicht != "jahr=2024" && strings.Contains(body, nicht) {
				t.Errorf("%s: contains %q", p, nicht)
			}
		}
	}
	for _, id := range append(verborgen, sichtbar...) {
		if w := getMitCookies(t, mux, "/fixkosten/"+id, cookies["mieter2"]); w.Code != http.StatusNotFound {
			t.Errorf("/fixkosten/%s: %d, want 404", id, w.Code)
		}
	}
	mustNotContain(t, seite(t, mux, cookies["mieter2"], "/sonderkosten"), "Neue Sonderkosten")
	form := gueltigesSonderkostenForm()
	form.Set("monat", monatAb(0))
	if w := postSonderkosten(t, mux, cookies["mieter2"], form); w.Code != http.StatusForbidden {
		t.Errorf("Erfassen without a running Mietverhältnis: %d, want 403", w.Code)
	}

	loesche("Viktoria Vorzeit")
	mustContain(t, seite(t, mux, cookies["mieter2"], "/dashboard?jahr=2024"), "Okt 2024")
	for _, id := range verborgen {
		seite(t, mux, cookies["mieter2"], "/fixkosten/"+id)
	}
	mustContain(t, seite(t, mux, cookies["mieter2"], "/sonderkosten?jahr=2024"), "Vorzeit-Schloss", "Neue Sonderkosten")
}

// A Mieter records no Sonderkosten in a month before the move-in.
func TestSichtgrenze_SonderkostenErfassen(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	mustContain(t, seite(t, mux, cookies["mieter2"], "/sonderkosten"), "Neue Sonderkosten")
	erfasse := func(rolle, monat string) int {
		t.Helper()
		form := gueltigesSonderkostenForm()
		form.Set("monat", monat)
		return postSonderkosten(t, mux, cookies[rolle], form).Code
	}
	anzahl := func() int {
		t.Helper()
		alle, err := store.AllSonderkosten(db)
		if err != nil {
			t.Fatal(err)
		}
		return len(alle)
	}
	vorher := anzahl()
	for _, monat := range []string{"2024-11", "2025-02"} {
		if code := erfasse("mieter2", monat); code != http.StatusForbidden {
			t.Errorf("Mieter, %s: %d, want 403", monat, code)
		}
	}
	if n := anzahl(); n != vorher {
		t.Errorf("%d entries created before the move-in", n-vorher)
	}
	for _, c := range []struct{ rolle, monat string }{{"mieter2", "2025-03"}, {"mieter1", "2024-11"}, {"vermieter", "2024-11"}} {
		if code := erfasse(c.rolle, c.monat); code != http.StatusFound {
			t.Errorf("%s, %s: %d, want saved", c.rolle, c.monat, code)
		}
	}
}

// sichtUebergabe is sichtMux with the Ablesungen up to February 2025 only, the
// handover reading is still to come.
func sichtUebergabe(t *testing.T) (*http.ServeMux, *sql.DB, map[string][]*http.Cookie) {
	t.Helper()
	mux, db, cookies := sichtMux(t)
	perioden, err := store.AllPeriods(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range perioden {
		if p.Monat >= wechselEinzug {
			if err := store.DeletePeriod(db, p.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	return mux, db, cookies
}

// sichtAblesungForm fills every meter the Mieter of Wohnung 2 reads.
func sichtAblesungForm(datum, monat string) url.Values {
	form := url.Values{"reading_date": {datum}, "monat": {monat}}
	for i, key := range []string{
		"strom_gesamt", "strom_einspeisung", "strom_wohnung2", "strom_waermepumpe", "strom_wallbox",
		"waerme_wohnung2", "wasser_gesamt", "wasser_wohnung2", "wasser_warmwasseraufbereitung",
	} {
		form.Set(key, strconv.Itoa(70001+i))
	}
	return form
}

var reSichtHinweis = regexp.MustCompile(`id="wallbox-hinweis"[^>]*>([^<]*)</div>`)

var reSichtStand = regexp.MustCompile(`name="stand" value="([^"]*)"`)

// The handover reading counts to the last month of the former tenants, with
// and without an Abrechnungsmonat entered. The new tenant completes it, sees
// its readings and date there and nowhere else, and lands on the list.
func TestSichtgrenze_AblesungTeilstandAbschliessen(t *testing.T) {
	for _, monat := range []string{"2025-02-01", ""} {
		t.Run("monat="+monat, func(t *testing.T) {
			mux, db, cookies := sichtUebergabe(t)
			id, err := store.CreatePeriod(db, store.PeriodInput{ReadingDate: "2025-03-02", Monat: monat, Readings: map[string]float64{"strom_wohnung2": 88123, "waerme_wohnung1": 88456}})
			if err != nil {
				t.Fatal(err)
			}
			detail := "/ablesungen/" + strconv.FormatInt(id, 10)
			fehlt := getMitCookies(t, mux, "/ablesungen/999999", cookies["mieter2"])
			wieFehlend := func(w *httptest.ResponseRecorder, was string) {
				t.Helper()
				if w.Code != http.StatusNotFound || w.Body.String() != fehlt.Body.String() {
					t.Errorf("%s: %d %q, want the answer of a missing one", was, w.Code, w.Body.String())
				}
			}
			wieFehlend(getMitCookies(t, mux, detail, cookies["mieter2"]), "detail")
			mustNotContain(t, seite(t, mux, cookies["mieter2"], "/ablesungen"), "02.03.2025", detail+`"`)

			neu := getMitCookies(t, mux, "/ablesungen/neu", cookies["mieter2"])
			if loc := neu.Header().Get("Location"); !strings.HasSuffix(loc, detail+"/bearbeiten") {
				t.Fatalf("new reading: %d %q, want the completion of the Teilstand", neu.Code, loc)
			}
			body := seite(t, mux, cookies["mieter2"], detail+"/bearbeiten")
			// Its date and readings, and the comparison values of February.
			mustContain(t, body, `value="2025-03-02"`, `value="88123"`, `data-prev-date="2025-02-01"`, "zuletzt:")
			// Not the meter of the other apartment, no amount or price.
			mustNotContain(t, body, "88456", "Viktoria", "611,13", "0,3151", "Vorzeit-")
			// No Wallbox note of a month before, neither shown nor in its data.
			mustContain(t, body, `data-hinweise=`, `&#34;ab&#34;:&#34;2025-03&#34;`)
			if m := reSichtHinweis.FindStringSubmatch(body); m == nil || m[1] != "" {
				t.Errorf("Wallbox note %q, want none", m)
			}
			for _, m := range wechselMonate[:4] {
				mustNotContain(t, body, `&#34;`+m.monat[:7]+`&#34;`)
			}

			form := sichtAblesungForm("2025-03-02", "2025-02")
			form.Set("stand", reSichtStand.FindStringSubmatch(body)[1])
			w := postPfad(t, mux, cookies["mieter2"], detail, form)
			if loc := w.Header().Get("Location"); w.Code != http.StatusFound || !strings.HasSuffix(loc, "/ablesungen?gespeichert=1") {
				t.Fatalf("save: %d %q %s, want the list", w.Code, loc, w.Body.String())
			}
			liste := seite(t, mux, cookies["mieter2"], "/ablesungen?gespeichert=1")
			mustContain(t, liste, "Ablesung gespeichert")
			mustNotContain(t, liste, "02.03.2025")

			// Complete now: hidden like a missing one, on every way.
			wieFehlend(getMitCookies(t, mux, detail, cookies["mieter2"]), "detail, complete")
			wieFehlend(getMitCookies(t, mux, detail+"/bearbeiten", cookies["mieter2"]), "form, complete")
			wieFehlend(postPfad(t, mux, cookies["mieter2"], detail, form), "save, complete")
			seite(t, mux, cookies["vermieter"], detail)
		})
	}
}

// Without the Recht to create a reading a hidden Teilstand answers like a
// missing one.
func TestSichtgrenze_AblesungTeilstandOhneRecht(t *testing.T) {
	mux, db, cookies := sichtUebergabe(t)
	id, err := store.CreatePeriod(db, store.PeriodInput{ReadingDate: "2025-03-02", Monat: "2025-02-01", Readings: map[string]float64{"strom_wohnung2": 88123}})
	if err != nil {
		t.Fatal(err)
	}
	b := store.DefaultBerechtigungen()
	b[store.ZelleEigene][store.RechtAblesungAnlegen] = false
	saveStammdaten(t, db, func(s *store.StammdatenSave) { s.Berechtigungen = b })
	pfad := "/ablesungen/" + strconv.FormatInt(id, 10)
	for _, p := range []string{pfad + "/bearbeiten", "/ablesungen/999999/bearbeiten"} {
		if w := getMitCookies(t, mux, p, cookies["mieter2"]); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", p, w.Code)
		}
	}
	if w := postPfad(t, mux, cookies["mieter2"], pfad, sichtAblesungForm("2025-03-02", "2025-02")); w.Code != http.StatusNotFound {
		t.Errorf("save: %d, want 404", w.Code)
	}
}

// Readings are recorded for every month, also before the move-in. Where the
// saved one is hidden, the list says that it was saved.
func TestSichtgrenze_AblesungVorDemEinzugErfassen(t *testing.T) {
	for _, c := range []struct {
		rolle, datum, monat string
		liste               bool
	}{
		{"mieter2", "2025-03-02", "2025-02", true},
		{"mieter2", "2025-03-02", "", true},
		{"mieter2", "2025-03-31", "2025-03", false},
		{"mieter2", "2025-03-31", "", false},
		{"mieter1", "2025-03-02", "2025-02", false},
		{"vermieter", "2025-03-02", "2025-02", false},
	} {
		mux, _, cookies := sichtUebergabe(t)
		form := sichtAblesungForm(c.datum, c.monat)
		if c.rolle == "mieter1" {
			for _, k := range []string{"strom_wohnung2", "waerme_wohnung2", "wasser_wohnung2"} {
				form.Del(k)
			}
		}
		w := postPfad(t, mux, cookies[c.rolle], "/ablesungen", form)
		loc := w.Header().Get("Location")
		if w.Code != http.StatusFound || strings.Contains(loc, "/ablesungen?gespeichert=1") != c.liste {
			t.Errorf("%v: %d %q %s", c, w.Code, loc, w.Body.String())
			continue
		}
		seite(t, mux, cookies[c.rolle], loc)
	}
}

// The oldest visible Ablesung names neither the date of the hidden one before
// it nor says that there is none.
func TestSichtgrenze_AblesungErsteSichtbare(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	_, sichtbar := sichtAblesungIDs(t, db)
	maerz := "/ablesungen/" + sichtbar[len(sichtbar)-1]
	for _, p := range []string{maerz, "/ablesungen"} {
		body := seite(t, mux, cookies["mieter2"], p)
		mustContain(t, body, "bis 01.03.2025")
		mustNotContain(t, body, "01.02.2025", "keine Vorperiode")
		mustContain(t, seite(t, mux, cookies["vermieter"], p), "01.02.2025")
	}
}

// With Mietverhältnisse of the own apartment but none running, no Ablesung
// shows and the form carries no Wallbox note. Recording stays possible.
func TestSichtgrenze_AblesungOhneLaufendes(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	if _, err := db.Exec(`DELETE FROM mietverhaeltnisse WHERE name = 'Nora Neu'`); err != nil {
		t.Fatal(err)
	}
	liste := seite(t, mux, cookies["mieter2"], "/ablesungen")
	mustContain(t, liste, "Noch keine Ablesung erfasst")
	alt, neu := sichtAblesungIDs(t, db)
	for _, id := range append(alt, neu...) {
		if w := getMitCookies(t, mux, "/ablesungen/"+id, cookies["mieter2"]); w.Code != http.StatusNotFound {
			t.Errorf("/ablesungen/%s: %d, want 404", id, w.Code)
		}
	}
	mustNotContain(t, seite(t, mux, cookies["mieter2"], "/ablesungen/neu"), "data-hinweise", "Zuordnung der Wallbox-Kosten:")
}

// The exception is for the open Teilstand only. An older Ablesung with a gap,
// which a correction can leave behind, stays hidden.
func TestSichtgrenze_AblesungAlteLueckeBleibtVerborgen(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	alt, _ := sichtAblesungIDs(t, db)
	if _, err := db.Exec(`DELETE FROM meter_readings WHERE period_id = ? AND meter_id = (SELECT id FROM meters WHERE key = 'waerme_wohnung1')`, alt[0]); err != nil {
		t.Fatal(err)
	}
	pfad := "/ablesungen/" + alt[0]
	for name, w := range map[string]*httptest.ResponseRecorder{
		"form": getMitCookies(t, mux, pfad+"/bearbeiten", cookies["mieter2"]),
		"save": postPfad(t, mux, cookies["mieter2"], pfad, sichtAblesungForm("2025-02-01", "2025-02")),
	} {
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", name, w.Code)
		}
	}
}

// sichtNachfolge ends the running Mietverhaeltnis of Wohnung 2 with the current
// month and records the next one for the successor: tenancy, Fixkosten,
// Ablesung and Sonderkosten. It returns their Fixkosteneingabe and Ablesung.
func sichtNachfolge(t *testing.T, db *sql.DB) (fixkosten, ablesung string) {
	t.Helper()
	fremdBeende(t, db, monatAb(0)+"-01")
	naechster := monatAb(1) + "-01"
	if _, err := store.SaveMietverhaeltnis(db, store.Mietverhaeltnis{ApartmentID: 2, Name: "Paul Danach", Einzug: naechster}); err != nil {
		t.Fatalf("SaveMietverhaeltnis: %v", err)
	}
	werte := map[int64]store.FixkostenPositionWert{}
	for _, kd := range store.KostenpositionDefaults {
		werte[kd.ID] = store.FixkostenPositionWert{Logik: kd.Logik, Typ: kd.Typ}
	}
	eingabe, err := store.CreateFixkostenEingabe(db, store.FixkostenInput{
		Monat:             naechster,
		Personen:          map[int64]float64{1: 2, 2: 2},
		Werte:             werte,
		Abschlag:          map[int64]float64{2: 777.17},
		Miete:             map[int64]float64{2: 1888.81},
		Einmalzahlung:     map[int64]float64{2: 299.29},
		Strompreis:        store.Float64(0.3333),
		FrischwasserPreis: store.Float64(2),
		AbwasserPreis:     store.Float64(3),
		EinspeisungPreis:  store.Float64(0.08),
	})
	if err != nil {
		t.Fatalf("CreateFixkostenEingabe: %v", err)
	}
	staende := map[string]float64{}
	for i, key := range store.MeterKeys {
		staende[key] = float64(77077 + 2000*i)
	}
	id, err := store.CreatePeriod(db, store.PeriodInput{ReadingDate: naechster, Monat: naechster, Readings: staende})
	if err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	if _, err := store.CreateSonderkosten(db, store.Sonderkosten{Monat: naechster, Betreff: "Nachfolge-Dach", Art: store.ArtReparatur, Betrag: 353.53, Objekt: store.ObjektWohnung2, Umlegbar: true}); err != nil {
		t.Fatalf("CreateSonderkosten: %v", err)
	}
	return strconv.FormatInt(eingabe, 10), strconv.FormatInt(id, 10)
}

// The own apartment ends with the running Mietverhaeltnis: after an announced
// Auszug no page of the route table carries anything of the successor's month.
// The values of the whole house stay.
func TestSichtgrenze_RoutentabelleNachAuszug(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	_, fixkostenNeu := sichtIDs(t, db)
	_, ablesungenNeu := sichtAblesungIDs(t, db)
	fixkosten, ablesung := sichtNachfolge(t, db)
	ids := fremdIDs(nil, append(fixkostenNeu, fixkosten), nil, append(ablesungenNeu, ablesung))
	nachfolge := []string{"777,17", "1.888,81", "299,29", "353,53", "Nachfolge-Dach", "Paul Danach"}

	for pfad, body := range fremdSeiten(t, mux, cookies, "mieter2", ids) {
		for _, nicht := range nachfolge {
			if strings.Contains(body, nicht) {
				t.Errorf("%s: contains %q of the successor", pfad, nicht)
			}
		}
		if strings.HasPrefix(pfad, "/fixkosten/"+fixkosten) || strings.HasPrefix(pfad, "/ablesungen/"+ablesung) {
			for _, nicht := range fremdZeilen {
				if strings.Contains(body, nicht) {
					t.Errorf("%s: contains %q in the successor's month", pfad, nicht)
				}
			}
		}
	}
	label := store.MonatLabel(monatAb(1) + "-01")
	body := seite(t, mux, cookies["mieter2"], "/dashboard")
	if _, ok := wechselVerlauf(t, body, 2)[germanPeriodLabelShort(monatAb(1)+"-01")]; ok {
		t.Errorf("Monatsübersicht of Wohnung 2 has %s", label)
	}
	mustContain(t, wechselKarte(t, body), "Keine Werte für "+label+".")
	mustNotContain(t, wechselKarte(t, body), "stat-value", "Guthaben", "Nachzahlung")
	// The house values and the own month still running.
	mustContain(t, seite(t, mux, cookies["mieter2"], "/fixkosten/"+fixkosten), "0,3333")
	mustContain(t, seite(t, mux, cookies["mieter2"], "/fixkosten/"+fixkostenNeu[0]), "<td>Wohnung 2</td>")
	// Missing a value proves something only if the Vermieter's pages have it.
	var vermieter strings.Builder
	for _, body := range fremdSeiten(t, mux, cookies, "vermieter", ids) {
		vermieter.WriteString(body)
	}
	mustContain(t, vermieter.String(), nachfolge...)

	// No entry of the own apartment in the successor's month, one of the house.
	for _, c := range []struct {
		objekt, monat string
		want          int
	}{
		{store.ObjektWohnung2, monatAb(1), http.StatusForbidden},
		{store.ObjektWohnung2, monatAb(0), http.StatusFound},
		{store.ObjektHaus, monatAb(1), http.StatusFound},
	} {
		form := gueltigesSonderkostenForm()
		form.Set("objekt", c.objekt)
		form.Set("monat", c.monat)
		if code := postSonderkosten(t, mux, cookies["mieter2"], form).Code; code != c.want {
			t.Errorf("Erfassen %s %s: %d, want %d", c.objekt, c.monat, code, c.want)
		}
	}
}
