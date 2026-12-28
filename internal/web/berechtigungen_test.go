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

// Tests for the Berechtigungen table on /stammdaten (#310): the Vermieter sets
// the rights of Nicht angemeldet and Mieter with checkboxes.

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
	// Kopfzeilen: Nicht angemeldet, Angemeldet mit eigene und fremde Wohnung.
	for _, kopf := range []string{"Nicht angemeldet", "Angemeldet", "eigene Wohnung", "fremde Wohnung"} {
		if !strings.Contains(voll, "<th>"+kopf+"</th>") && !strings.Contains(voll, ">"+kopf+"</th>") {
			t.Errorf("Kopfzeile %q fehlt", kopf)
		}
	}
	// A checkbox per right for Nicht angemeldet and for eigene, one for
	// fremde only for the two apartments (the dash otherwise).
	if n := strings.Count(voll, `name="recht_nicht_angemeldet_`); n != len(store.Rechte) {
		t.Errorf("%d Zeilen Nicht angemeldet, want %d", n, len(store.Rechte))
	}
	if n := strings.Count(voll, `name="recht_angemeldet_eigene_`); n != len(store.Rechte) {
		t.Errorf("%d Zeilen Angemeldet eigene, want %d", n, len(store.Rechte))
	}
	if n := strings.Count(voll, `name="recht_angemeldet_fremde_`); n != 2 {
		t.Errorf("%d Zeilen Angemeldet fremde, want 2 (nur die Wohnungen)", n)
	}
	for _, haus := range []string{"wallboxen", "waermepumpe", "stammdaten_ansehen"} {
		if strings.Contains(voll, `name="recht_angemeldet_fremde_`+haus+`"`) {
			t.Errorf("Haus-Recht %s hat eine Zelle fremde", haus)
		}
	}
	for _, c := range []struct {
		name string
		an   bool
	}{
		{"recht_nicht_angemeldet_wohnung1", false}, {"recht_angemeldet_eigene_wohnung1", true}, {"recht_angemeldet_fremde_wohnung1", false},
		{"recht_nicht_angemeldet_wohnung2", true}, {"recht_angemeldet_eigene_wohnung2", true}, {"recht_angemeldet_fremde_wohnung2", false},
		{"recht_angemeldet_eigene_wallboxen", false}, {"recht_angemeldet_eigene_waermepumpe", true},
	} {
		if got := strings.Contains(voll, `name="`+c.name+`" value="1" checked`); got != c.an {
			t.Errorf("Standardwert %s = %v, want %v", c.name, got, c.an)
		}
	}

	for name, cookies := range map[string][]*http.Cookie{"Mieter": mieter, "nicht angemeldet": nil} {
		if strings.Contains(stammdatenSeite(t, mux, cookies), `id="berechtigungen"`) {
			t.Errorf("%s sieht die Berechtigungen", name)
		}
	}
}

// All columns are always shown, also when no Mieter password is set.
func TestStammdaten_AlleSpaltenImmerSichtbar(t *testing.T) {
	mux := rollenMux(t, "geheim", "")
	vermieter := loginCookies(t, mux, "vermieter", "geheim")
	body := stammdatenSeite(t, mux, vermieter)
	for _, name := range []string{"recht_nicht_angemeldet_wohnung2", "recht_angemeldet_eigene_wohnung2", "recht_angemeldet_fremde_wohnung2"} {
		if !strings.Contains(body, `name="`+name+`"`) {
			t.Errorf("Spalte %s fehlt ohne Mieter-Kennwort", name)
		}
	}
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
		req := httptest.NewRequest(http.MethodPost, "/stammdaten", strings.NewReader(stammdatenForm(extra).Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		handleUpdateStammdaten()(w, requestWithDB(req, db))
		if w.Code != http.StatusFound {
			t.Fatalf("POST status = %d (body: %s)", w.Code, w.Body.String())
		}
	}

	// A form without the table leaves the rights alone (and writes none).
	post(nil)
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM berechtigungen`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("Formular ohne Berechtigungen schrieb %d Zeilen (err %v), want 0", n, err)
	}

	// All cells shown: unchecked boxes are absent and mean "No".
	post(url.Values{
		"berechtigung_zelle":                {"nicht_angemeldet", "angemeldet_eigene", "angemeldet_fremde"},
		"recht_nicht_angemeldet_wohnung2":   {"1"},
		"recht_angemeldet_eigene_wohnung2":  {"1"},
		"recht_angemeldet_fremde_wohnung1":  {"1"},
		"recht_angemeldet_eigene_wallboxen": {"1"},
		"recht_angemeldet_fremde_wallboxen": {"1"}, // a Haus-Recht has no such cell
		"recht_angemeldet_eigene_miete":     {"1"},
	})
	b, err := store.GetBerechtigungen(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		zelle store.Zelle
		recht store.Recht
		want  bool
	}{
		{store.ZelleNichtAngemeldet, store.RechtWohnung2, true},
		{store.ZelleNichtAngemeldet, store.RechtWaermepumpe, false}, // default an, abgehakt entfernt
		{store.ZelleEigene, store.RechtWohnung2, true},
		{store.ZelleEigene, store.RechtWohnung1, false}, // default an, abgehakt entfernt
		{store.ZelleFremde, store.RechtWohnung1, true},
		{store.ZelleFremde, store.RechtWohnung2, false},
		{store.ZelleEigene, store.RechtWallboxen, true},
		{store.ZelleFremde, store.RechtWallboxen, false},
		{store.ZelleEigene, store.RechtMiete, true},
		{store.ZelleEigene, store.RechtWaermepumpe, false},
	} {
		if got := b.Erlaubt(c.zelle, c.recht); got != c.want {
			t.Errorf("%s/%s = %v, want %v", c.zelle, c.recht, got, c.want)
		}
	}

	// Only the Nicht-angemeldet column in the form: the other cells stay as
	// saved.
	post(url.Values{
		"berechtigung_zelle":              {"nicht_angemeldet"},
		"recht_nicht_angemeldet_wohnung1": {"1"},
	})
	b, _ = store.GetBerechtigungen(db)
	if !b.Erlaubt(store.ZelleNichtAngemeldet, store.RechtWohnung1) || b.Erlaubt(store.ZelleNichtAngemeldet, store.RechtWohnung2) {
		t.Errorf("Spalte Nicht angemeldet nicht übernommen: %+v", b[store.ZelleNichtAngemeldet])
	}
	if !b.Erlaubt(store.ZelleEigene, store.RechtWallboxen) || !b.Erlaubt(store.ZelleEigene, store.RechtMiete) || !b.Erlaubt(store.ZelleFremde, store.RechtWohnung1) {
		t.Errorf("nicht genannte Zellen wurden verändert: %+v", b)
	}
}

// A form without the Berechtigungen table must not read them: saving the
// Stammdaten works even when they cannot be loaded, and only a form that
// carries the table fails then.
func TestStammdaten_OhneTabelleLiestKeineBerechtigungen(t *testing.T) {
	db := openTestDB(t)
	if _, err := db.Exec(`DROP TABLE berechtigungen`); err != nil {
		t.Fatal(err)
	}
	post := func(extra url.Values) int {
		req := httptest.NewRequest(http.MethodPost, "/stammdaten", strings.NewReader(stammdatenForm(extra).Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		handleUpdateStammdaten()(w, requestWithDB(req, db))
		return w.Code
	}
	if got := post(nil); got != http.StatusFound {
		t.Errorf("Formular ohne Tabelle: status = %d, want %d", got, http.StatusFound)
	}
	if got := post(url.Values{"berechtigung_zelle": {"angemeldet_eigene"}}); got != http.StatusInternalServerError {
		t.Errorf("Formular mit Tabelle: status = %d, want %d", got, http.StatusInternalServerError)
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

// setzeZelle saves one right in one cell of the matrix.
func setzeZelle(t *testing.T, db *sql.DB, zelle store.Zelle, recht store.Recht, erlaubt bool) {
	t.Helper()
	b, err := store.GetBerechtigungen(db)
	if err != nil {
		t.Fatal(err)
	}
	b[zelle][recht] = erlaubt
	saveStammdaten(t, db, func(s *store.StammdatenSave) { s.Berechtigungen = b })
}

// setzeRecht saves one right for one role (a Mieter: in eigene and fremde).
func setzeRecht(t *testing.T, db *sql.DB, rolle store.Rolle, recht store.Recht, erlaubt bool) {
	t.Helper()
	b, err := store.GetBerechtigungen(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, z := range zellenVon(rolle) {
		b[z][recht] = erlaubt
	}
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

// With a right off, a visitor who is not logged in is bounced to the login
// and a Mieter gets the page "Nicht freigegeben"; with the right on both pass.
// The Vermieter always passes.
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
		{store.RechtStammdatenAnsehen, []string{"/stammdaten"}},
		{store.RechtFixkostenAnsehen, []string{"/fixkosten", "/fixkosten/" + fid}},
	} {
		for _, rolle := range []store.Rolle{store.RolleNichtAngemeldet, store.RolleMieter} {
			name := "nicht angemeldet"
			if rolle == store.RolleMieter {
				name = "mieter"
			}
			for _, pfad := range c.pfade {
				t.Run(string(c.recht)+" "+name+" "+pfad, func(t *testing.T) {
					setzeRecht(t, db, rolle, c.recht, false)
					w := getMitCookies(t, mux, pfad, cookies[name])
					switch rolle {
					case store.RolleMieter:
						if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "Nicht freigegeben") {
							t.Errorf("ohne Recht: status %d, want 403 Nicht freigegeben", w.Code)
						}
					default:
						if w.Code != http.StatusFound || !strings.Contains(w.Header().Get("Location"), "login=1") {
							t.Errorf("ohne Recht: status %d, Location %q, want Weiterleitung zum Login", w.Code, w.Header().Get("Location"))
						}
					}
					if w := getMitCookies(t, mux, pfad, cookies["vermieter"]); w.Code != http.StatusOK {
						t.Errorf("Vermieter ohne Haken: status %d, want 200", w.Code)
					}
					setzeRecht(t, db, rolle, c.recht, true)
					if w := getMitCookies(t, mux, pfad, cookies[name]); w.Code != http.StatusOK {
						t.Errorf("mit Recht: status %d, want 200", w.Code)
					}
				})
			}
		}
	}
}

// What the Dashboard shows follows the rights of the role.
func TestRechte_DashboardJeRolle(t *testing.T) {
	mux, db := rechteMux(t)
	cookies := rollenCookies(t, mux)
	zeige := func(name string) string {
		return getMitCookies(t, mux, "/dashboard", cookies[name]).Body.String()
	}

	// The Mieter has its own test (TestRechte_DashboardMieterJeBeziehung): its
	// cell depends on the apartment of the card.
	for _, rolle := range []store.Rolle{store.RolleNichtAngemeldet} {
		name := "nicht angemeldet"
		t.Run(name, func(t *testing.T) {
			body := zeige(name)
			// Defaults: Wohnung 2 and Wärmepumpe only.
			if !strings.Contains(body, "<strong>Wohnung 2</strong>") || !strings.Contains(body, "<strong>Wärmepumpe</strong>") {
				t.Error("Default: Wohnung 2 und Wärmepumpe fehlen")
			}
			for _, s := range []string{"<strong>Wohnung 1</strong>", "<strong>Wallboxen</strong>", "<strong>PV-Anlage</strong>", labelMiete, "712,34"} {
				if strings.Contains(body, s) {
					t.Errorf("Default: %q sichtbar", s)
				}
			}

			for _, c := range []struct {
				recht store.Recht
				want  string
			}{
				{store.RechtWohnung1, "<strong>Wohnung 1</strong>"},
				{store.RechtWallboxen, "<strong>Wallboxen</strong>"},
				{store.RechtPVAnlage, "<strong>PV-Anlage</strong>"},
				{store.RechtMiete, labelMiete},
			} {
				setzeRecht(t, db, rolle, c.recht, true)
				if !strings.Contains(zeige(name), c.want) {
					t.Errorf("Recht %s an: %q fehlt", c.recht, c.want)
				}
				setzeRecht(t, db, rolle, c.recht, false)
			}

			// Nothing granted: the hint instead of empty space.
			setzeRecht(t, db, rolle, store.RechtAblesungAnlegen, false)
			setzeRecht(t, db, rolle, store.RechtWohnung2, false)
			setzeRecht(t, db, rolle, store.RechtWaermepumpe, false)
			if !strings.Contains(zeige(name), "noch nichts freigegeben") {
				t.Error("ohne Rechte fehlt der Hinweis")
			}
			setzeRecht(t, db, rolle, store.RechtWohnung2, true)
			setzeRecht(t, db, rolle, store.RechtWaermepumpe, true)
			setzeRecht(t, db, rolle, store.RechtAblesungAnlegen, true)
		})
	}

	// The Vermieter ignores the checkboxes.
	body := zeige("vermieter")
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
	for _, recht := range []store.Recht{store.RechtAblesungenAnsehen, store.RechtFixkostenAnsehen, store.RechtStammdatenAnsehen, store.RechtAblesungAnlegen} {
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

	if w := getMitCookies(t, mux, pfad, cookies["nicht angemeldet"]); w.Code != http.StatusOK {
		t.Errorf("Default: status %d, want 200", w.Code)
	}
	setzeRecht(t, db, store.RolleNichtAngemeldet, store.RechtAblesungAnlegen, false)
	if w := getMitCookies(t, mux, pfad, cookies["nicht angemeldet"]); w.Code != http.StatusFound {
		t.Errorf("ohne Recht: status %d, want Weiterleitung zum Login", w.Code)
	}
	setzeRecht(t, db, store.RolleMieter, store.RechtAblesungAnlegen, false)
	if w := getMitCookies(t, mux, pfad, cookies["mieter"]); w.Code != http.StatusForbidden {
		t.Errorf("Mieter ohne Recht: status %d, want 403", w.Code)
	}
}

// The Mieter of Wohnung 1 sees the cards by relation: Wohnung 1 is its own
// (cell "eigene"), Wohnung 2 a foreign one (cell "fremde"). Defaults: the own
// apartment on, the foreign one off, Wärmepumpe as Haus-Recht on.
func TestRechte_DashboardMieterJeBeziehung(t *testing.T) {
	mux, db := rechteMux(t)
	setStatus(t, db, 1, store.StatusEigennutzung) // the demo rents out both Wohnungen
	mieter := loginCookies(t, mux, "mieter_wohnung1", "mieter")
	zeige := func() string { return getMitCookies(t, mux, "/dashboard", mieter).Body.String() }

	body := zeige()
	if !strings.Contains(body, "<strong>Wohnung 1</strong>") || !strings.Contains(body, "<strong>Wärmepumpe</strong>") {
		t.Error("Default: eigene Wohnung 1 und Wärmepumpe fehlen")
	}
	for _, s := range []string{"<strong>Wohnung 2</strong>", "<strong>Wallboxen</strong>", "<strong>PV-Anlage</strong>", labelMiete, "712,34"} {
		if strings.Contains(body, s) {
			t.Errorf("Default: %q sichtbar", s)
		}
	}

	// "fremde Wohnung" on shows Wohnung 2, "eigene" off hides Wohnung 1.
	setzeZelle(t, db, store.ZelleFremde, store.RechtWohnung2, true)
	if body := zeige(); !strings.Contains(body, "<strong>Wohnung 2</strong>") || !strings.Contains(body, "<strong>Wohnung 1</strong>") {
		t.Error("fremde Wohnung 2 an: beide Karten erwartet")
	}
	setzeZelle(t, db, store.ZelleEigene, store.RechtWohnung1, false)
	if body := zeige(); strings.Contains(body, "<strong>Wohnung 1</strong>") || !strings.Contains(body, "<strong>Wohnung 2</strong>") {
		t.Error("eigene Wohnung 1 aus, fremde Wohnung 2 an: nur Wohnung 2 erwartet")
	}
	setzeZelle(t, db, store.ZelleEigene, store.RechtWohnung1, true)
	setzeZelle(t, db, store.ZelleFremde, store.RechtWohnung2, false)

	// Haus-Rechte: one checkbox for every logged in.
	for _, c := range []struct {
		recht store.Recht
		want  string
	}{
		{store.RechtWallboxen, "<strong>Wallboxen</strong>"},
		{store.RechtPVAnlage, "<strong>PV-Anlage</strong>"},
	} {
		setzeZelle(t, db, store.ZelleEigene, c.recht, true)
		if !strings.Contains(zeige(), c.want) {
			t.Errorf("Recht %s an: %q fehlt", c.recht, c.want)
		}
		setzeZelle(t, db, store.ZelleEigene, c.recht, false)
	}

	// Miete is for the own apartment only: Wohnung 2 (rented) is foreign.
	setzeZelle(t, db, store.ZelleFremde, store.RechtWohnung2, true)
	setzeZelle(t, db, store.ZelleEigene, store.RechtMiete, true)
	if strings.Contains(zeige(), labelMiete) {
		t.Error("Miete eigene an, aber nur die fremde Karte ist vermietet: Miete sichtbar")
	}
	setzeZelle(t, db, store.ZelleFremde, store.RechtMiete, true)
	// A stored "fremde" cell from before is not read.
	for _, recht := range []store.Recht{store.RechtMiete, store.RechtEinmalzahlung} {
		if _, err := db.Exec(`INSERT OR REPLACE INTO berechtigungen (recht, rolle, erlaubt) VALUES (?, ?, 1)`, string(recht), string(store.ZelleFremde)); err != nil {
			t.Fatal(err)
		}
		b, err := store.GetBerechtigungen(db)
		if err != nil {
			t.Fatal(err)
		}
		if b.Erlaubt(store.ZelleFremde, recht) {
			t.Errorf("%s: die gespeicherte Zelle fremde wird gelesen", recht)
		}
	}
	if strings.Contains(zeige(), labelMiete) {
		t.Error("Miete der fremden Wohnung 2 sichtbar, obwohl es keine Zelle fremde gibt")
	}
}

// The rights stand in three groups with a subheading, in the order and with
// the names of the spec (#590).
func TestStammdaten_BerechtigungenInDreiGruppen(t *testing.T) {
	mux := rollenMux(t, "geheim", "mieter")
	body := stammdatenSeite(t, mux, loginCookies(t, mux, "vermieter", "geheim"))
	rest := body[strings.Index(body, `id="berechtigungen"`):]
	for _, want := range []string{
		"Dashboard",
		"Wohnung 1 (Jahreskarte, Monatsübersicht)",
		"Wohnung 2 (Jahreskarte, Monatsübersicht)",
		"Wärmepumpe (Jahreskarte, Monatsübersicht)",
		"Wallboxen (Jahreskarte, Monatsübersicht)",
		"PV-Anlage (Jahreskarte, Monatsübersicht)",
		"Beträge je Wohnung",
		"Miete (Jahreskarte, Fixkosten-Detail)",
		"Sonderkosten (Jahreskarte)",
		"Einmalzahlung (Monatsübersicht, Fixkosten-Detail)",
		"Seiten",
		"Ablesungen ansehen (Liste, Detail)",
		"Ablesungen erfassen (neu, Teilstand vervollständigen)",
		"Fixkosten ansehen (Liste, Detail)",
		"Sonderkosten ansehen (Liste, Summen)",
		"Sonderkosten erfassen (neuer Eintrag)",
		"Stammdaten ansehen (ohne Personenbezug)",
	} {
		i := strings.Index(rest, ">"+want+"<")
		if i < 0 {
			t.Fatalf("%q fehlt oder steht nicht in der Reihenfolge", want)
		}
		rest = rest[i+1:]
	}
	if n := strings.Count(body, `class="gruppe"`); n != 3 {
		t.Errorf("%d Zwischenüberschriften, want 3", n)
	}
	if !strings.Contains(body, "Miete, Sonderkosten und Einmalzahlung") {
		t.Error("Erklärtext nennt Sonderkosten nicht neben Miete und Einmalzahlung")
	}
	// Sonderkosten (Jahreskarte): own apartment only, off at the start.
	if !strings.Contains(body, `name="recht_nicht_angemeldet_sonderkosten_jahreskarte"`) ||
		!strings.Contains(body, `name="recht_angemeldet_eigene_sonderkosten_jahreskarte"`) ||
		strings.Contains(body, `name="recht_angemeldet_fremde_sonderkosten_jahreskarte"`) {
		t.Error("Zellen des Rechts Sonderkosten (Jahreskarte) falsch")
	}
	if strings.Contains(body, `name="recht_angemeldet_eigene_sonderkosten_jahreskarte" value="1" checked`) {
		t.Error("Sonderkosten (Jahreskarte) ist zu Beginn nicht aus")
	}
}
