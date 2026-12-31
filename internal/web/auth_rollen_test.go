package web

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// Tests for the roles Nicht angemeldet, Mieter and Vermieter and their two
// logins (ADR 0003).

// rollenMux builds the mux with a Vermieter password and the password of
// Wohnung 1 (the Mieter of Wohnung 1 logs in as "mieter_wohnung1").
func rollenMux(t *testing.T, vermieter, mieter string) *http.ServeMux {
	t.Helper()
	return wohnungenMux(t, vermieter, mieter, "")
}

// wohnungenMux builds the mux with one password per Wohnung.
func wohnungenMux(t *testing.T, vermieter, wohnung1, wohnung2 string) *http.ServeMux {
	t.Helper()
	t.Setenv("VERMIETER_PASSWORD", vermieter)
	t.Setenv("MIETER_WOHNUNG1_PASSWORD", wohnung1)
	t.Setenv("MIETER_WOHNUNG2_PASSWORD", wohnung2)
	t.Setenv("MIETER_PASSWORD", "")
	return NewMux(openTestDB(t), openTestDB(t), "", "")
}

func getMitCookies(t *testing.T, mux *http.ServeMux, path string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	attachCookies(req, cookies)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

// Every role is offered, the ones with a password are marked and the first of
// them is preselected, without any password the Vermieter.
func TestLoginOptionen(t *testing.T) {
	for _, c := range []struct {
		name      string
		vermieter string
		mieter    [anzahlWohnungen]string
		echt      []string
		gewaehlt  string
	}{
		{"ohne Kennwörter und ohne Anmeldung ohne Kennwort: nur Demo", "", [2]string{}, nil, "vermieter"},
		{"nur Vermieter", "v", [2]string{}, []string{"vermieter"}, "vermieter"},
		{"beide Wohnungen", "v", [2]string{"a", "b"}, []string{"mieter_wohnung1", "mieter_wohnung2", "vermieter"}, "mieter_wohnung1"},
		{"nur Wohnung 2", "v", [2]string{"", "b"}, []string{"mieter_wohnung2", "vermieter"}, "mieter_wohnung2"},
		{"Wohnungen ohne Vermieter gelten auch", "", [2]string{"a", "b"}, []string{"mieter_wohnung1", "mieter_wohnung2"}, "mieter_wohnung1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var alle, echt []string
			var gewaehlt string
			for _, o := range (auth{vermieter: c.vermieter, mieter: c.mieter}).loginOptionen() {
				alle = append(alle, o.Wert)
				if o.Echt {
					echt = append(echt, o.Wert)
				}
				if o.Gewaehlt {
					gewaehlt += o.Wert
				}
			}
			if want := "mieter_wohnung1,mieter_wohnung2,vermieter"; strings.Join(alle, ",") != want {
				t.Errorf("Optionen = %v, want %v", alle, want)
			}
			if strings.Join(echt, ",") != strings.Join(c.echt, ",") || gewaehlt != c.gewaehlt {
				t.Errorf("mit Kennwort = %v, gewählt %q, want %v, %q", echt, gewaehlt, c.echt, c.gewaehlt)
			}
		})
	}
}

func TestKennwoerterLaden(t *testing.T) {
	for _, c := range []struct {
		name          string
		env           map[string]string
		wantVermieter string
		wantMieter    [anzahlWohnungen]string
	}{
		{"alle", map[string]string{"VERMIETER_PASSWORD": "v", "MIETER_WOHNUNG1_PASSWORD": "a", "MIETER_WOHNUNG2_PASSWORD": "b"}, "v", [2]string{"a", "b"}},
		{"nur Wohnung 2", map[string]string{"VERMIETER_PASSWORD": "v", "MIETER_WOHNUNG2_PASSWORD": "b"}, "v", [2]string{"", "b"}},
		{"nur Vermieter", map[string]string{"VERMIETER_PASSWORD": "v"}, "v", [2]string{}},
		{"Wohnungen ohne Vermieter gelten auch", map[string]string{"MIETER_WOHNUNG1_PASSWORD": "a", "MIETER_WOHNUNG2_PASSWORD": "b"}, "", [2]string{"a", "b"}},
		{"altes MIETER_PASSWORD wird nicht gelesen", map[string]string{"VERMIETER_PASSWORD": "v", "MIETER_PASSWORD": "m"}, "v", [2]string{}},
		{"altes LOGIN_PASSWORD wird nicht gelesen", map[string]string{"LOGIN_PASSWORD": "alt"}, "", [2]string{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, k := range kennwortVariablen {
				t.Setenv(k, c.env[k])
			}
			a := ladeKennwoerter()
			v, m := a.vermieter, a.mieter
			if v != c.wantVermieter || m != c.wantMieter {
				t.Errorf("ladeKennwoerter() = %q, %q, want %q, %q", v, m, c.wantVermieter, c.wantMieter)
			}
		})
	}
}

var kennwortVariablen = []string{"VERMIETER_PASSWORD", "MIETER_WOHNUNG1_PASSWORD", "MIETER_WOHNUNG2_PASSWORD", "MIETER_PASSWORD", "LOGIN_PASSWORD", "SUPERVISOR_TOKEN"}

// logVon runs ladeKennwoerter with env and returns what it logged.
func logVon(t *testing.T, env map[string]string) string {
	t.Helper()
	for _, k := range kennwortVariablen {
		t.Setenv(k, env[k])
	}
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	ladeKennwoerter()
	return buf.String()
}

// The old MIETER_PASSWORD is not read any more; the log names the new
// variables.
func TestKennwoerterLaden_WarntBeiAltemMieterPasswort(t *testing.T) {
	got := logVon(t, map[string]string{"VERMIETER_PASSWORD": "v", "MIETER_PASSWORD": "alt"})
	for _, s := range []string{"MIETER_PASSWORD und mieter_password werden nicht mehr gelesen", "MIETER_WOHNUNG1_PASSWORD", "MIETER_WOHNUNG2_PASSWORD", "mieter_wohnung1_password", "mieter_wohnung2_password"} {
		if !strings.Contains(got, s) {
			t.Errorf("Log ohne %q: %q", s, got)
		}
	}
	if got := logVon(t, map[string]string{"VERMIETER_PASSWORD": "v"}); strings.Contains(got, "nicht mehr gelesen") {
		t.Errorf("Warnung ohne altes Kennwort: %q", got)
	}
}

func TestKennwoerterLaden_WarntBeiWohnungOhneVermieter(t *testing.T) {
	got := logVon(t, map[string]string{"MIETER_WOHNUNG2_PASSWORD": "b"})
	if !strings.Contains(got, "MIETER_WOHNUNG2_PASSWORD schützt nichts, solange kein VERMIETER_PASSWORD gesetzt ist") {
		t.Errorf("Log ohne Warnung: %q", got)
	}
}

// Equal passwords only warn, and the log never holds a password.
func TestKennwoerterLaden_WarntBeiGleichenKennwoertern(t *testing.T) {
	for _, c := range []struct {
		name string
		env  map[string]string
		want string
	}{
		{"Wohnung gegen Wohnung", map[string]string{"VERMIETER_PASSWORD": "v", "MIETER_WOHNUNG1_PASSWORD": "geheimA", "MIETER_WOHNUNG2_PASSWORD": "geheimA"}, "Wohnungen 1 und 2 sind gleich"},
		{"Wohnung gegen Vermieter", map[string]string{"VERMIETER_PASSWORD": "geheimA", "MIETER_WOHNUNG2_PASSWORD": "geheimA"}, "Wohnung 2 ist gleich dem der Vermieter:innen"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := logVon(t, c.env)
			if !strings.Contains(got, c.want) {
				t.Errorf("Log ohne %q: %q", c.want, got)
			}
			if strings.Contains(got, "geheimA") {
				t.Errorf("Log enthält das Kennwort: %q", got)
			}
		})
	}
}

// The old LOGIN_PASSWORD is not read any more; a log line tells the operator
// why the app is open, but only while no Vermieter password is set.
func TestKennwoerterLaden_WarntBeiAltemLoginPassword(t *testing.T) {
	for _, c := range []struct {
		name     string
		env      map[string]string
		wantWarn bool
	}{
		{"altes Kennwort ohne neues", map[string]string{"LOGIN_PASSWORD": "alt"}, true},
		{"altes und neues Kennwort", map[string]string{"LOGIN_PASSWORD": "alt", "VERMIETER_PASSWORD": "v"}, false},
		{"kein altes Kennwort", map[string]string{}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := logVon(t, c.env)
			if has := strings.Contains(got, "LOGIN_PASSWORD wird nicht mehr gelesen"); has != c.wantWarn {
				t.Errorf("Warnung = %v, want %v (Log: %q)", has, c.wantWarn, got)
			}
		})
	}
}

func TestLoginFormular_ZeigtAuswahlJeNachKennwoertern(t *testing.T) {
	mux := wohnungenMux(t, "geheim", "eins", "zwei")
	body := getMitCookies(t, mux, "/dashboard", nil).Body.String()
	for _, s := range []string{
		`<select name="rolle" id="login-rolle">`,
		`<option value="mieter_wohnung1" data-echt data-kennwort selected>Mieter:in Wohnung 1</option>`, `<option value="mieter_wohnung2" data-echt data-kennwort>Mieter:in Wohnung 2</option>`,
		`<option value="vermieter" data-echt data-kennwort>Vermieter:in</option>`,
	} {
		if !strings.Contains(body, s) {
			t.Errorf("Login-Formular ohne %q", s)
		}
	}

	nurWohnung2 := wohnungenMux(t, "geheim", "", "zwei")
	body = getMitCookies(t, nurWohnung2, "/dashboard", nil).Body.String()
	// Wohnung 1 has no password: a login with the button, without a password field.
	for _, s := range []string{`<option value="mieter_wohnung1" data-echt>`, `<option value="mieter_wohnung2" data-echt data-kennwort selected>`} {
		if !strings.Contains(body, s) {
			t.Errorf("nur Wohnung 2 mit Kennwort: %q fehlt", s)
		}
	}
	if strings.Contains(body, `<option value="mieter">`) {
		t.Error("Haus-Login in der Auswahl")
	}
}

func TestLogin_MieterUndVermieter(t *testing.T) {
	mux := wohnungenMux(t, "geheim", "eins", "zwei")

	for n, pw := range map[int]string{1: "eins", 2: "zwei"} {
		mieter := loginCookies(t, mux, rolleFormWohnung(n), pw)
		if c := findCookie(mieter, wohnungCookieName(n)); c == nil || c.Value == "" {
			t.Fatalf("Wohnung %d: %s nicht gesetzt", n, wohnungCookieName(n))
		}
		// One browser has exactly one role: every other cookie is cleared.
		for _, name := range []string{sessionCookieName, demoSessionCookieName, wohnungCookieName(3 - n)} {
			if c := findCookie(mieter, name); c == nil || c.Value != "" {
				t.Errorf("Wohnung %d: %s nicht geräumt", n, name)
			}
		}
	}

	vermieter := loginCookies(t, mux, "vermieter", "geheim")
	if c := findCookie(vermieter, sessionCookieName); c == nil || c.Value == "" {
		t.Fatalf("Vermieter-Login: %s nicht gesetzt", sessionCookieName)
	}
	for n := 1; n <= anzahlWohnungen; n++ {
		if c := findCookie(vermieter, wohnungCookieName(n)); c == nil || c.Value != "" {
			t.Errorf("Vermieter-Login: %s nicht geräumt", wohnungCookieName(n))
		}
	}

	demo := demoLoginCookies(t, mux)
	for n := 1; n <= anzahlWohnungen; n++ {
		if c := findCookie(demo, wohnungCookieName(n)); c == nil || c.Value != "" {
			t.Errorf("Demo-Login: %s nicht geräumt", wohnungCookieName(n))
		}
	}
}

// A wrong password and an unknown value give the same answer and no cookie.
func TestLogin_FalschesKennwortOderRolle(t *testing.T) {
	mux := wohnungenMux(t, "geheim", "eins", "zwei")
	for _, c := range []struct{ name, rolle, password string }{
		{"Wohnung mit Vermieter-Kennwort", "mieter_wohnung1", "geheim"},
		{"Wohnung mit Kennwort der anderen Wohnung", "mieter_wohnung2", "eins"},
		{"Wohnung mit leerem Kennwort", "mieter_wohnung2", ""},
		{"Vermieter mit Wohnungskennwort", "vermieter", "eins"},
		{"falsches Kennwort", "vermieter", "falsch"},
		{"altes Haus-Login", "mieter", "eins"},
		{"ohne Rolle", "", "geheim"},
		{"unbekannte Rolle", "admin", "geheim"},
		{"Wohnung 3", "mieter_wohnung3", "eins"},
	} {
		t.Run(c.name, func(t *testing.T) {
			form := strings.NewReader("rolle=" + c.rolle + "&password=" + c.password)
			req := httptest.NewRequest(http.MethodPost, "/login", form)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)
			loc := w.Header().Get("Location")
			if w.Code != http.StatusFound || !strings.Contains(loc, "login=1") || !strings.Contains(loc, "fehler=1") {
				t.Errorf("status %d, Location %q, want Weiterleitung zum Overlay mit fehler=1", w.Code, loc)
			}
			if len(w.Result().Cookies()) != 0 {
				t.Errorf("Cookies bei falschem Login: %v", w.Result().Cookies())
			}
		})
	}
}

// Equal passwords do not lock anybody out: each role is checked on its own.
func TestLogin_GleicheKennwoerterGeltenBeide(t *testing.T) {
	mux := wohnungenMux(t, "gleich", "gleich", "gleich")
	for _, rolle := range []string{"mieter_wohnung1", "mieter_wohnung2", "vermieter"} {
		loginCookies(t, mux, rolle, "gleich")
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("rolle="+rolle+"&password=gleich"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if strings.Contains(w.Header().Get("Location"), "fehler=1") {
			t.Errorf("%s mit gleichem Kennwort abgelehnt", rolle)
		}
	}
}

// A Mieter reaches a page reserved for the Vermieter as a 403 without a way to
// log in, as logged-in users only log out; a visitor who is not logged in is bounced to the login
// overlay, the Vermieter gets the page.
func TestGate_JeRolle(t *testing.T) {
	mux := rollenMux(t, "geheim", "mieter")
	mieter := loginCookies(t, mux, "mieter_wohnung1", "mieter")
	vermieter := loginCookies(t, mux, "vermieter", "geheim")

	w := getMitCookies(t, mux, "/abrechnung", mieter)
	if w.Code != http.StatusForbidden {
		t.Fatalf("Mieter auf /abrechnung: status %d, want 403", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Nur für Vermieter:innen") {
		t.Error("403-Seite ohne Überschrift")
	}
	if strings.Contains(w.Body.String(), "login=1") {
		t.Error("403-Seite bietet Angemeldeten die Anmeldung an")
	}

	w = getMitCookies(t, mux, "/abrechnung", nil)
	if w.Code != http.StatusFound || !strings.Contains(w.Header().Get("Location"), "login=1") {
		t.Errorf("nicht angemeldet auf /abrechnung: status %d, Location %q, want Weiterleitung zum Overlay", w.Code, w.Header().Get("Location"))
	}

	if w := getMitCookies(t, mux, "/abrechnung", vermieter); w.Code != http.StatusOK {
		t.Errorf("Vermieter auf /abrechnung: status %d, want 200", w.Code)
	}
}

// The Mieter sees the same as a visitor who is not logged in until the
// Berechtigungen exist, but is logged in: Abmelden in the nav, no "Anmelden"
// next to it and no login overlay, no Abrechnung link.
func TestMieter_SichtUndNavigation(t *testing.T) {
	mux := rollenMux(t, "geheim", "mieter")
	mieter := loginCookies(t, mux, "mieter_wohnung1", "mieter")
	body := getMitCookies(t, mux, "/dashboard", mieter).Body.String()

	if !strings.Contains(body, `id="logout-link"`) || strings.Contains(body, `class="login-open"`) {
		t.Error("Mieter sieht nicht allein Abmelden")
	}
	if strings.Contains(body, `id="login-overlay"`) {
		t.Error("Anmeldefenster für Angemeldete, das nichts mehr öffnet")
	}
	if strings.Contains(body, `>Abrechnung</a>`) || strings.Contains(body, labelMiete) || strings.Contains(body, "<strong>Wohnung 1</strong>") {
		t.Error("Mieter sieht Vermieter-Inhalte")
	}
}

func TestLogout_RaeumtAlleSitzungen(t *testing.T) {
	mux := rollenMux(t, "geheim", "mieter")
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	for _, name := range []string{sessionCookieName, wohnungCookieName(1), wohnungCookieName(2), demoSessionCookieName, demoWohnungKind(1).cookieName, demoWohnungKind(2).cookieName} {
		if c := findCookie(w.Result().Cookies(), name); c == nil || c.Value != "" {
			t.Errorf("Abmelden räumt %s nicht", name)
		}
	}
}

// Changing a password logs out only the Wohnung it belongs to; the Vermieter
// cookie stays valid.
func TestSitzung_KennwortwechselMeldetNurDieseWohnungAb(t *testing.T) {
	alt := auth{vermieter: "geheim", mieter: [2]string{"eins", "zwei"}}
	neu := auth{vermieter: "geheim", mieter: [2]string{"anders", "zwei"}}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for n := 1; n <= anzahlWohnungen; n++ {
		req.AddCookie(&http.Cookie{Name: wohnungCookieName(n), Value: signSession(alt.wohnungKind(n).secret, farFuture())})
	}
	if n := neu.Wohnung(req); n != 2 {
		t.Errorf("nach Kennwortwechsel von Wohnung 1: Wohnung %d, want 2", n)
	}
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: wohnungCookieName(1), Value: signSession(alt.wohnungKind(1).secret, farFuture())})
	if kind, _ := neu.resolveSession(req); kind != sitzungKeine {
		t.Errorf("altes Cookie von Wohnung 1 gilt nach dem Kennwortwechsel noch: %s", kind)
	}
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: signSession("geheim", farFuture())})
	if kind, _ := neu.resolveSession(req); kind != sitzungVermieter {
		t.Errorf("Vermieter-Cookie nach Kennwortwechsel einer Wohnung: %s, want Vermieter", kind)
	}
}

// A cookie of one Wohnung never counts for the other, even with equal
// passwords, and a cookie for a Wohnung without login is invalid. The old
// house cookie makes nobody a Mieter.
func TestSitzung_CookieGiltNurFuerSeineWohnung(t *testing.T) {
	gleich := auth{vermieter: "v", mieter: [2]string{"gleich", "gleich"}}
	get := func(a auth, cookies ...*http.Cookie) (string, int64) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		for _, c := range cookies {
			req.AddCookie(c)
		}
		kind, _ := a.resolveSession(req)
		return kind, a.Wohnung(req)
	}
	wert := signSession(gleich.wohnungKind(1).secret, farFuture())
	if kind, n := get(gleich, &http.Cookie{Name: wohnungCookieName(1), Value: wert}); kind != sitzungMieter || n != 1 {
		t.Errorf("Cookie Wohnung 1: %s %d, want Mieter 1", kind, n)
	}
	if kind, _ := get(gleich, &http.Cookie{Name: wohnungCookieName(2), Value: wert}); kind != sitzungKeine {
		t.Errorf("Cookie von Wohnung 1 unter dem Namen von Wohnung 2 gilt: %s", kind)
	}

	// Self-signed with the plain password or the secret of an empty password.
	for _, a := range []auth{
		{vermieter: "v", mieter: [2]string{"eins", ""}},
		{vermieter: "", mieter: [2]string{"eins", "zwei"}},
	} {
		for n := 1; n <= anzahlWohnungen; n++ {
			for _, secret := range []string{"", "eins", "zwei", (auth{vermieter: "v", mieter: [2]string{"eins", "zwei"}}).wohnungKind(n).secret} {
				c := &http.Cookie{Name: wohnungCookieName(n), Value: signSession(secret, farFuture())}
				if a.mieter[n-1] != "" && secret == a.wohnungKind(n).secret {
					continue // the one valid cookie
				}
				if kind, _ := get(a, c); kind != sitzungKeine {
					t.Errorf("Cookie für Wohnung %d (Kennwort %q, Vermieter %q, Schlüssel %q) gilt: %s", n, a.mieter[n-1], a.vermieter, secret, kind)
				}
			}
		}
	}

	// The key is no appended password: the plain password does not sign.
	if kind, _ := get(gleich, &http.Cookie{Name: wohnungCookieName(1), Value: signSession("gleich", farFuture())}); kind != sitzungKeine {
		t.Errorf("mit dem Kennwort selbst signiertes Cookie gilt: %s", kind)
	}
	// The old house cookie is ignored, whatever it was signed with.
	for _, secret := range []string{"gleich", "v", ""} {
		if kind, _ := get(gleich, &http.Cookie{Name: "nk_session_mieter", Value: signSession(secret, farFuture())}); kind != sitzungKeine {
			t.Errorf("altes Cookie nk_session_mieter (%q) gilt: %s", secret, kind)
		}
	}
}
