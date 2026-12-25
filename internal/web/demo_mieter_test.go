package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

var demoWerte = []string{rolleFormDemo, rolleFormDemoWohnung(1), rolleFormDemoWohnung(2)}

func geloeschteCookies(w *httptest.ResponseRecorder) map[string]bool {
	out := map[string]bool{}
	for _, c := range w.Result().Cookies() {
		if c.MaxAge < 0 {
			out[c.Name] = true
		}
	}
	return out
}

func TestDemoAuswahlwerte(t *testing.T) {
	want := []string{"demo", "demo_mieter_wohnung1", "demo_mieter_wohnung2"}
	for i, w := range want {
		if demoWerte[i] != w {
			t.Errorf("Auswahlwert %d = %q, want %q", i, demoWerte[i], w)
		}
	}
}

func TestSelectDB_DemoMieterCookies(t *testing.T) {
	db, demoDB := openTestDB(t), openTestDB(t)
	for n := 1; n <= anzahlWohnungen; n++ {
		w := httptest.NewRecorder()
		demoWohnungKind(n).set(w)
		r := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
		attachCookies(r, w.Result().Cookies())
		if got := selectDB(r, db, demoDB); got != demoDB {
			t.Errorf("Demo Mieter:in Wohnung %d: selectDB() liefert nicht die Demo-Datenbank", n)
		}
	}
	// A real Mieter cookie never selects the demo database.
	r := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	r.AddCookie(&http.Cookie{Name: wohnungCookieName(1), Value: "x"})
	if selectDB(r, db, demoDB) != db {
		t.Error("echtes Mieter-Cookie wählt die Demo-Datenbank")
	}
}

func TestDemoMieter_LoginSetztNurEigenesCookieUndLoeschtAndere(t *testing.T) {
	a := auth{vermieter: "v", mieter: [2]string{"a", "b"}, demoDB: openTestDB(t)}
	for n := 1; n <= anzahlWohnungen; n++ {
		w := loginPost(a, rolleFormDemoWohnung(n), "")
		if w.Code != http.StatusFound {
			t.Fatalf("Wohnung %d: Status %d", n, w.Code)
		}
		if !hatCookie(w, demoWohnungKind(n).cookieName) {
			t.Errorf("Wohnung %d: kein eigenes Demo-Cookie", n)
		}
		geloescht := geloeschteCookies(w)
		for _, name := range []string{sessionCookieName, wohnungCookieName(1), wohnungCookieName(2), demoSessionCookieName, demoWohnungKind(3 - n).cookieName} {
			if !geloescht[name] {
				t.Errorf("Wohnung %d: Cookie %s nicht gelöscht", n, name)
			}
		}
	}
}

func TestDemoVermieterUndEchteLoginsLoeschenDemoMieterCookies(t *testing.T) {
	a := auth{vermieter: "v", mieter: [2]string{"a", "b"}, demoDB: openTestDB(t)}
	for _, c := range []struct{ rolle, pw string }{{rolleFormDemo, ""}, {rolleFormVermieter, "v"}, {rolleFormWohnung(1), "a"}} {
		geloescht := geloeschteCookies(loginPost(a, c.rolle, c.pw))
		for n := 1; n <= anzahlWohnungen; n++ {
			if !geloescht[demoWohnungKind(n).cookieName] {
				t.Errorf("Login %s: Demo-Cookie Wohnung %d nicht gelöscht", c.rolle, n)
			}
		}
	}
}

func TestDemoMieter_SetztDemoNichtZurueck(t *testing.T) {
	demoDB := openTestDB(t)
	a := auth{demoDB: demoDB}
	// Demo Vermieter:in resets (seeds) the demo data.
	if w := loginPost(a, rolleFormDemo, ""); w.Code != http.StatusFound {
		t.Fatalf("Demo-Login: %d", w.Code)
	}
	vorher, err := store.AllPeriods(demoDB)
	if err != nil || len(vorher) == 0 {
		t.Fatalf("Demo-Daten fehlen: %v", err)
	}
	for _, stmt := range []string{`DELETE FROM meter_readings`, `DELETE FROM periods`} {
		if _, err := demoDB.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	for n := 1; n <= anzahlWohnungen; n++ {
		loginPost(a, rolleFormDemoWohnung(n), "")
	}
	nachher, _ := store.AllPeriods(demoDB)
	if len(nachher) != 0 {
		t.Errorf("Demo Mieter:in hat die Demo-Datenbank zurückgesetzt (%d Perioden)", len(nachher))
	}
}

func TestDemoMieter_VonDrosselungAusgenommen(t *testing.T) {
	jetzt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	a := auth{vermieter: "v", demoDB: openTestDB(t), limit: newLoginLimit(func() time.Time { return jetzt })}
	for i := 0; i < maxLoginFehler; i++ {
		loginPost(a, rolleFormVermieter, "falsch")
	}
	if w := loginPost(a, rolleFormVermieter, "v"); !strings.Contains(w.Header().Get("Location"), "gesperrt=1") {
		t.Fatal("Sperre nicht aktiv")
	}
	cookieNamen := map[string]string{
		rolleFormDemo:           demoSessionCookieName,
		rolleFormDemoWohnung(1): demoWohnungKind(1).cookieName,
		rolleFormDemoWohnung(2): demoWohnungKind(2).cookieName,
	}
	for _, rolle := range demoWerte {
		if !hatCookie(loginPost(a, rolle, ""), cookieNamen[rolle]) {
			t.Errorf("%s: trotz Sperre kein Cookie", rolle)
		}
	}
}

func demoMieterRequest(n int) *http.Request {
	w := httptest.NewRecorder()
	demoWohnungKind(n).set(w)
	r := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	attachCookies(r, w.Result().Cookies())
	return r
}

func TestDemoMieter_TraegtWohnungImZugriff(t *testing.T) {
	for _, a := range []auth{{vermieter: "v", mieter: [2]string{"a", "b"}}, {}} {
		for n := 1; n <= anzahlWohnungen; n++ {
			r := demoMieterRequest(n)
			rolle, demo, sitz := a.Rolle(r)
			if rolle != store.RolleMieter || !demo || !sitz {
				t.Errorf("Wohnung %d: Rolle %v demo %v Sitzung %v", n, rolle, demo, sitz)
			}
			if got := a.Wohnung(r); got != int64(n) {
				t.Errorf("Wohnung = %d, want %d", got, n)
			}
		}
	}
}

func TestDemoRangfolge(t *testing.T) {
	a := auth{}
	cookies := func(ns ...int) *http.Request {
		w := httptest.NewRecorder()
		for _, n := range ns {
			if n == 0 {
				demoKind.set(w)
			} else {
				demoWohnungKind(n).set(w)
			}
		}
		r := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
		attachCookies(r, w.Result().Cookies())
		return r
	}
	if k, _ := a.resolveSession(cookies(2, 1, 0)); k != sitzungDemo {
		t.Errorf("alle drei: %s, want demo", k)
	}
	if k, n := a.resolveSession(cookies(2, 1)); k != sitzungDemoMieter || n != 1 {
		t.Errorf("Wohnung 1 und 2: %s/%d, want Wohnung 1", k, n)
	}
	if k, n := a.resolveSession(cookies(2)); k != sitzungDemoMieter || n != 2 {
		t.Errorf("nur Wohnung 2: %s/%d", k, n)
	}
}

func TestDemoMieter_SiehtNurDemodaten(t *testing.T) {
	realDB, demoDB := openTestDB(t), openTestDB(t)
	t.Setenv("VERMIETER_PASSWORD", "")
	t.Setenv("MIETER_WOHNUNG1_PASSWORD", "")
	t.Setenv("MIETER_WOHNUNG2_PASSWORD", "")
	mux := NewMux(realDB, demoDB, "", "")
	if err := store.SeedDemoData(demoDB, time.Now()); err != nil {
		t.Fatal(err)
	}
	cookies := loginCookies(t, mux, rolleFormDemoWohnung(2), "")
	w := getMitCookies(t, mux, "/dashboard", cookies)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Demo-Modus") {
		t.Errorf("Dashboard: Status %d, ohne Demo-Banner", w.Code)
	}
	if p, err := store.AllPeriods(realDB); err != nil || len(p) != 0 {
		t.Errorf("echte Datenbank berührt: %d Perioden, %v", len(p), err)
	}
}

// With the Standard-Matrix a Demo Mieter:in sees only the own apartment (#549),
// the Demo Vermieter:in resetting the demo restores that matrix.
func TestDemoMieter_SiehtMitStandardMatrixNurDieEigeneWohnung(t *testing.T) {
	realDB, demoDB := openTestDB(t), openTestDB(t)
	t.Setenv("VERMIETER_PASSWORD", "")
	t.Setenv("MIETER_WOHNUNG1_PASSWORD", "")
	t.Setenv("MIETER_WOHNUNG2_PASSWORD", "")
	mux := NewMux(realDB, demoDB, "", "")
	if err := store.SeedDemoData(demoDB, time.Now()); err != nil {
		t.Fatal(err)
	}
	for n, c := range map[int]struct{ da, weg string }{
		1: {"<strong>Wohnung 1</strong>", "<strong>Wohnung 2</strong>"},
		2: {"<strong>Wohnung 2</strong>", "<strong>Wohnung 1</strong>"},
	} {
		body := getMitCookies(t, mux, "/dashboard", loginCookies(t, mux, rolleFormDemoWohnung(n), "")).Body.String()
		if !strings.Contains(body, c.da) || strings.Contains(body, c.weg) {
			t.Errorf("Demo Mieter:in Wohnung %d: eigene Karte %v, fremde Karte %v, want nur die eigene", n, strings.Contains(body, c.da), strings.Contains(body, c.weg))
		}
		if !strings.Contains(body, "<strong>Wärmepumpe</strong>") {
			t.Errorf("Demo Mieter:in Wohnung %d sieht die Wärmepumpe nicht", n)
		}
	}
}

// The demo is a button next to the roles, not an entry of its own. It comes
// after "Anmelden", so Enter in the password field logs in.
func TestLoginFormular_DemoButton(t *testing.T) {
	body := getMitCookies(t, wohnungenMux(t, "v", "a", "b"), "/dashboard", nil).Body.String()
	anmelden := strings.Index(body, `id="login-submit"`)
	demo := strings.Index(body, `name="demo" value="1" id="login-demo"`)
	if anmelden < 0 || demo < anmelden {
		t.Errorf("Anmelden bei %d, Demo-Button bei %d, want Anmelden zuerst", anmelden, demo)
	}
	if strings.Contains(body, `<option value="demo`) {
		t.Error("die Auswahl hat noch Demo-Einträge")
	}
}

// The button opens the demo of the chosen role without a password.
func TestLogin_DemoButtonNimmtDieGewaehlteRolle(t *testing.T) {
	mux := wohnungenMux(t, "v", "a", "b")
	for rolle, cookie := range map[string]string{
		rolleFormVermieter:  demoSessionCookieName,
		rolleFormWohnung(1): demoWohnungKind(1).cookieName,
		rolleFormWohnung(2): demoWohnungKind(2).cookieName,
	} {
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(url.Values{"rolle": {rolle}, "demo": {"1"}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		var gesetzt []string
		for _, c := range w.Result().Cookies() {
			if c.Value != "" && c.MaxAge >= 0 {
				gesetzt = append(gesetzt, c.Name)
			}
		}
		if w.Code != http.StatusFound || strings.Join(gesetzt, ",") != cookie {
			t.Errorf("Demo als %s: status %d, Cookies %v, want %s", rolle, w.Code, gesetzt, cookie)
		}
	}
}
