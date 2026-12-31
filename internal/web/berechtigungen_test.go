package web

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for the Berechtigungen list on /stammdaten (#310, #673): the Vermieter
// sets the rights of the Mieter with checkboxes.

func stammdatenSeite(t *testing.T, mux *http.ServeMux, cookies []*http.Cookie) string {
	t.Helper()
	w := getMitCookies(t, mux, "/stammdaten", cookies)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /stammdaten: status %d", w.Code)
	}
	return w.Body.String()
}

func TestStammdaten_BerechtigungenNurFuerDenVermieter(t *testing.T) {
	mux := rollenMux(t, "geheim", "mieter")
	vermieter := loginCookies(t, mux, "vermieter", "geheim")
	mieter := loginCookies(t, mux, "mieter_wohnung1", "mieter")

	voll := stammdatenSeite(t, mux, vermieter)
	if !strings.Contains(voll, `id="berechtigungen"`) {
		t.Fatal("Vermieter sieht die Berechtigungen nicht")
	}
	// One checkbox per right, no columns.
	for _, i := range store.Rechte {
		if n := strings.Count(voll, `name="recht_`+string(i.Recht)+`"`); n != 1 {
			t.Errorf("%s: %d Häkchen, want 1", i.Recht, n)
		}
	}
	if n := strings.Count(voll, `name="recht_`); n != len(store.Rechte) {
		t.Errorf("%d Häkchen, want %d", n, len(store.Rechte))
	}
	for _, weg := range []string{"Nicht angemeldet</th>", "fremde Wohnung", "eigene Wohnung</th>", `<table class="berechtigungen"`} {
		if strings.Contains(voll, weg) {
			t.Errorf("%q steht noch auf der Seite", weg)
		}
	}
	for _, c := range []struct {
		recht store.Recht
		an    bool
	}{
		{store.RechtWohnung1, true}, {store.RechtWohnung2, true}, {store.RechtMiete, true},
		{store.RechtSonderkostenJahreskarte, false}, {store.RechtWaermepumpe, true}, {store.RechtWallboxen, false}, {store.RechtPVAnlage, false},
		{store.RechtAblesungenAnsehen, true}, {store.RechtAblesungAnlegen, true}, {store.RechtFixkostenAnsehen, true},
	} {
		if got := strings.Contains(voll, `name="recht_`+string(c.recht)+`" value="1" checked`); got != c.an {
			t.Errorf("Standardwert %s = %v, want %v", c.recht, got, c.an)
		}
	}

	w := getMitCookies(t, mux, "/stammdaten", mieter)
	if w.Code != http.StatusForbidden || strings.Contains(w.Body.String(), `id="berechtigungen"`) {
		t.Errorf("Mieter: status %d, want 403 ohne die Berechtigungen", w.Code)
	}
}

// The list is always shown, also when no Mieter password is set.
func TestStammdaten_ListeImmerSichtbar(t *testing.T) {
	mux := rollenMux(t, "geheim", "")
	vermieter := loginCookies(t, mux, "vermieter", "geheim")
	mustContain(t, stammdatenSeite(t, mux, vermieter), `name="recht_wohnung1"`, `name="recht_wohnung2"`, `name="recht_fixkosten_ansehen"`)
}

func stammdatenForm(extra url.Values) url.Values {
	form := url.Values{
		"qm_1": {"100"}, "flurstueck_groesse_1": {"600"}, "qm_2": {"50"}, "flurstueck_groesse_2": {"400"},
		"status_1": {"eigennutzung"}, "status_2": {"vermietet"}, "heizung_gewichtung": {"0.7"},
	}
	for k, v := range extra {
		form[k] = v
	}
	return form
}

func TestStammdaten_BerechtigungenSpeichern(t *testing.T) {
	db := openTestDB(t)
	post := func(extra url.Values) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/stammdaten", strings.NewReader(mitStand(t, db, store.EintragStammdaten, 0, stammdatenForm(extra)).Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		handleUpdateStammdaten()(w, requestWithDB(req, db))
		if w.Code != http.StatusFound {
			t.Fatalf("POST status = %d (body: %s)", w.Code, w.Body.String())
		}
	}

	// A form without the list leaves the rights alone (and writes none).
	post(url.Values{"recht_wohnung1": {"1"}})
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM berechtigungen`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("Formular ohne Berechtigungen schrieb %d Zeilen (err %v), want 0", n, err)
	}

	// With the list, unchecked boxes are absent and mean "No".
	post(url.Values{
		"berechtigungen":  {"1"},
		"recht_wohnung2":  {"1"},
		"recht_wallboxen": {"1"},
		"recht_miete":     {"1"},
	})
	b, err := store.GetBerechtigungen(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		recht store.Recht
		want  bool
	}{
		{store.RechtWohnung2, true},
		{store.RechtWohnung1, false}, // default an, abgehakt entfernt
		{store.RechtWallboxen, true},
		{store.RechtMiete, true},
		{store.RechtWaermepumpe, false},
	} {
		if got := b.Erlaubt(c.recht); got != c.want {
			t.Errorf("%s = %v, want %v", c.recht, got, c.want)
		}
	}
}

// --- Berechtigungen apply (#311) ---

// rechteMux builds a mux over a database with demo data and both passwords and
// returns it with the database, so a test can save rights.
func rechteMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()
	t.Setenv("VERMIETER_PASSWORD", "geheim")
	t.Setenv("MIETER_WOHNUNG1_PASSWORD", "mieter")
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	return NewMux(db, openTestDB(t), "", ""), db
}

// setzeRecht saves one right of the Mieter.
func setzeRecht(t *testing.T, db *sql.DB, _ store.Rolle, recht store.Recht, erlaubt bool) {
	t.Helper()
	b, err := store.GetBerechtigungen(db)
	if err != nil {
		t.Fatal(err)
	}
	b[recht] = erlaubt
	saveStammdaten(t, db, func(s *store.StammdatenSave) { s.Berechtigungen = b })
}

func rollenCookies(t *testing.T, mux *http.ServeMux) map[string][]*http.Cookie {
	t.Helper()
	return map[string][]*http.Cookie{
		"nicht angemeldet": nil,
		"mieter":           loginCookies(t, mux, "mieter_wohnung1", "mieter"),
		"vermieter":        loginCookies(t, mux, "vermieter", "geheim"),
	}
}

// With a right off a Mieter gets the page "Nicht freigegeben", with the right
// on the page passes. The Vermieter always passes.
func TestRechte_RoutenJeRolleUndRecht(t *testing.T) {
	mux, db := rechteMux(t)
	cookies := rollenCookies(t, mux)
	periods, err := store.AllPeriods(db)
	if err != nil || len(periods) == 0 {
		t.Fatalf("AllPeriods: %v (%d)", err, len(periods))
	}
	eingaben, err := store.AllFixkostenEingaben(db)
	if err != nil || len(eingaben) == 0 {
		t.Fatalf("AllFixkostenEingaben: %v (%d)", err, len(eingaben))
	}
	pid, fid := strconv.FormatInt(periods[0].ID, 10), strconv.FormatInt(eingaben[0].ID, 10)

	for _, c := range []struct {
		recht store.Recht
		pfade []string
	}{
		{store.RechtAblesungenAnsehen, []string{"/ablesungen", "/ablesungen/" + pid}},
		{store.RechtAblesungAnlegen, []string{"/ablesungen/neu"}},
		{store.RechtFixkostenAnsehen, []string{"/fixkosten", "/fixkosten/" + fid}},
	} {
		for _, pfad := range c.pfade {
			t.Run(string(c.recht)+" "+pfad, func(t *testing.T) {
				setzeRecht(t, db, store.RolleMieter, c.recht, false)
				w := getMitCookies(t, mux, pfad, cookies["mieter"])
				if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "Nicht freigegeben") {
					t.Errorf("ohne Recht: status %d, want 403 Nicht freigegeben", w.Code)
				}
				if w := getMitCookies(t, mux, pfad, cookies["vermieter"]); w.Code != http.StatusOK {
					t.Errorf("Vermieter ohne Haken: status %d, want 200", w.Code)
				}
				setzeRecht(t, db, store.RolleMieter, c.recht, true)
				if w := getMitCookies(t, mux, pfad, cookies["mieter"]); w.Code != http.StatusOK {
					t.Errorf("mit Recht: status %d, want 200", w.Code)
				}
			})
		}
	}
}

// The Vermieter ignores the checkboxes. What the Mieter sees follows them:
// TestRechte_DashboardMieterJeBeziehung.
func TestRechte_DashboardVermieter(t *testing.T) {
	mux, _ := rechteMux(t)
	body := getMitCookies(t, mux, "/dashboard", rollenCookies(t, mux)["vermieter"]).Body.String()
	for _, s := range []string{"<strong>Wohnung 1</strong>", "<strong>Wallboxen</strong>", "<strong>PV-Anlage</strong>", labelMiete} {
		if !strings.Contains(body, s) {
			t.Errorf("Vermieter sieht %q nicht", s)
		}
	}
}

// The nav shows only the pages the role may open, and the buttons to create
// follow the right to create.
func TestRechte_NavigationUndButtons(t *testing.T) {
	mux, db := rechteMux(t)
	cookies := rollenCookies(t, mux)
	for _, recht := range []store.Recht{store.RechtAblesungenAnsehen, store.RechtFixkostenAnsehen, store.RechtAblesungAnlegen} {
		setzeRecht(t, db, store.RolleMieter, recht, false)
	}
	body := getMitCookies(t, mux, "/dashboard", cookies["mieter"]).Body.String()
	for _, s := range []string{`href="/ablesungen"`, `href="/fixkosten"`, `href="/stammdaten"`, "Neue Ablesung"} {
		if strings.Contains(body, s) {
			t.Errorf("Mieter ohne Rechte sieht %q", s)
		}
	}
	if !strings.Contains(body, `href="/berechnungslogik"`) {
		t.Error("Wie wird gerechnet? fehlt, sie sehen alle")
	}

	voll := getMitCookies(t, mux, "/dashboard", cookies["vermieter"]).Body.String()
	for _, s := range []string{`href="/ablesungen"`, `href="/fixkosten"`, `href="/stammdaten"`, "Neue Ablesung", `href="/abrechnung"`} {
		if !strings.Contains(voll, s) {
			t.Errorf("Vermieter sieht %q nicht", s)
		}
	}
}

// Completing a Teilstand needs the right to create, nothing else.
func TestRechte_TeilstandVervollstaendigenBrauchtAnlegen(t *testing.T) {
	mux, db := rechteMux(t)
	cookies := rollenCookies(t, mux)
	id, err := store.CreatePeriod(db, store.PeriodInput{ReadingDate: "2026-12-01"})
	if err != nil {
		t.Fatalf("CreatePeriod (Teilstand): %v", err)
	}
	pfad := "/ablesungen/" + strconv.FormatInt(id, 10) + "/bearbeiten"

	if w := getMitCookies(t, mux, pfad, cookies["mieter"]); w.Code != http.StatusOK {
		t.Errorf("Default: status %d, want 200", w.Code)
	}
	if w := getMitCookies(t, mux, pfad, cookies["nicht angemeldet"]); w.Code != http.StatusFound {
		t.Errorf("ohne Anmeldung: status %d, want Weiterleitung zum Login", w.Code)
	}
	setzeRecht(t, db, store.RolleMieter, store.RechtAblesungAnlegen, false)
	if w := getMitCookies(t, mux, pfad, cookies["mieter"]); w.Code != http.StatusForbidden {
		t.Errorf("Mieter ohne Recht: status %d, want 403", w.Code)
	}
}

// The Mieter of Wohnung 1 sees the card of Wohnung 1 only, whatever is ticked
// (#673). Haus-Rechte count for every Mieter.
func TestRechte_DashboardMieterJeBeziehung(t *testing.T) {
	mux, db := rechteMux(t)
	setStatus(t, db, 1, store.StatusEigennutzung) // the demo rents out both Wohnungen
	mieter := loginCookies(t, mux, "mieter_wohnung1", "mieter")
	zeige := func() string {
		w := getMitCookies(t, mux, "/dashboard", mieter)
		if w.Code != http.StatusOK {
			t.Fatalf("GET /dashboard: status %d", w.Code)
		}
		return w.Body.String()
	}

	body := zeige()
	if !strings.Contains(body, "<strong>Wohnung 1</strong>") || !strings.Contains(body, "<strong>Wärmepumpe</strong>") {
		t.Error("Default: eigene Wohnung 1 und Wärmepumpe fehlen")
	}
	for _, s := range []string{"<strong>Wohnung 2</strong>", "<strong>Wallboxen</strong>", "<strong>PV-Anlage</strong>", labelMiete, "712,34"} {
		if strings.Contains(body, s) {
			t.Errorf("Default: %q sichtbar", s)
		}
	}

	setzeRecht(t, db, store.RolleMieter, store.RechtWohnung1, false)
	if body := zeige(); strings.Contains(body, "<strong>Wohnung 1</strong>") || strings.Contains(body, "<strong>Wohnung 2</strong>") {
		t.Error("eigene Wohnung 1 aus: keine Wohnungskarte erwartet")
	}
	setzeRecht(t, db, store.RolleMieter, store.RechtWohnung1, true)

	// Haus-Rechte: one checkbox for every logged in.
	for _, c := range []struct {
		recht store.Recht
		want  string
	}{
		{store.RechtWallboxen, "<strong>Wallboxen</strong>"},
		{store.RechtPVAnlage, "<strong>PV-Anlage</strong>"},
	} {
		setzeRecht(t, db, store.RolleMieter, c.recht, true)
		if !strings.Contains(zeige(), c.want) {
			t.Errorf("Recht %s an: %q fehlt", c.recht, c.want)
		}
		setzeRecht(t, db, store.RolleMieter, c.recht, false)
	}

	// Miete is for the own apartment only: Wohnung 2 (rented) stays out.
	setzeRecht(t, db, store.RolleMieter, store.RechtMiete, true)
	if strings.Contains(zeige(), labelMiete) {
		t.Error("Miete sichtbar, obwohl nur die andere Wohnung vermietet ist")
	}
	setStatus(t, db, 1, store.StatusVermietet)
	if !strings.Contains(zeige(), labelMiete) {
		t.Error("eigene Wohnung 1 vermietet: Miete fehlt")
	}
	setzeRecht(t, db, store.RolleMieter, store.RechtMiete, false)
	if strings.Contains(zeige(), labelMiete) {
		t.Error("Miete ohne Recht sichtbar")
	}
}

// The rights stand in three groups, in the order and with the names of the
// spec (#673).
func TestStammdaten_BerechtigungenInDreiGruppen(t *testing.T) {
	mux := rollenMux(t, "geheim", "mieter")
	body := stammdatenSeite(t, mux, loginCookies(t, mux, "vermieter", "geheim"))
	rest := body[strings.Index(body, `id="berechtigungen"`):]
	for _, want := range []string{
		">Was angemeldete Mieter:innen sehen und tun dürfen.<",
		">Eigene Wohnung</legend>",
		">Wohnung anzeigen<",
		"> Wohnung 1<",
		"> Wohnung 2<",
		"> Miete<",
		"> Summe der Sonderkosten<",
		">Ganzes Haus</legend>",
		"> Wärmepumpe<",
		"> Wallboxen<",
		"> PV-Anlage<",
		">Seiten</legend>",
		"> Ablesungen ansehen<",
		"> Ablesungen erfassen<",
		"> Fixkosten ansehen<",
	} {
		i := strings.Index(rest, want)
		if i < 0 {
			t.Fatalf("%q fehlt oder steht nicht in der Reihenfolge", want)
		}
		rest = rest[i+len(want)-1:]
	}
	if n := strings.Count(body, `<fieldset class="rechte">`); n != 3 {
		t.Errorf("%d Gruppen, want 3", n)
	}
	// Gone with #672 (both pages are for the Vermieter:innen alone) and #679
	// (Mieter:innen always see the Einmalzahlung).
	for _, weg := range []string{"Sonderkosten ansehen", "Sonderkosten erfassen", "Stammdaten ansehen", "sonderkosten_ansehen", "sonderkosten_erfassen", "stammdaten_ansehen", "> Einmalzahlung<", "recht_einmalzahlung"} {
		if strings.Contains(body, weg) {
			t.Errorf("%q steht noch auf der Seite", weg)
		}
	}
	// Where a right takes effect stands in the help, not in its name.
	mustContain(t, body, "Summe der Sonderkosten: Zeile auf der Jahreskarte.", "Von der anderen Wohnung sehen Mieter:innen nichts.")
}
