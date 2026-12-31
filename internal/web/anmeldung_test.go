package web

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

// Tests for the login of roles with and without a password (#670), through the
// addresses of the server.

// anmeldeRollen are the values of the "rolle" select with a real login, and the
// name the header shows for each.
var anmeldeRollen = []struct{ wert, name, cookie string }{
	{"mieter_wohnung1", "Mieter:in Wohnung 1", "nk_session_mieter_wohnung1"},
	{"mieter_wohnung2", "Mieter:in Wohnung 2", "nk_session_mieter_wohnung2"},
	{"vermieter", "Vermieter:in", "nk_session"},
}

// angemeldetAls reports the role the header of the Dashboard names, "" without
// a session.
func angemeldetAls(t *testing.T, mux *http.ServeMux, cookies []*http.Cookie) string {
	t.Helper()
	body := getMitCookies(t, mux, "/dashboard", cookies).Body.String()
	_, rest, ok := strings.Cut(body, `<small class="rolle muted">`)
	if !ok {
		return ""
	}
	name, _, _ := strings.Cut(rest, "</small>")
	return name
}

func TestAnmeldung_OhneKennwortMitDemKnopf(t *testing.T) {
	mux := wohnungenMux(t, "", "", "")
	for _, r := range anmeldeRollen {
		cookies := loginCookies(t, mux, r.wert, "")
		if got := angemeldetAls(t, mux, cookies); got != r.name {
			t.Errorf("Anmelden als %s ohne Kennwort: angemeldet als %q, want %q", r.wert, got, r.name)
		}
	}
}

// anmelden posts the login form and reports whether it opened a real session
// of rolle; a refusal is the redirect with fehler=1 or gesperrt=1.
func anmelden(t *testing.T, mux *http.ServeMux, rolle, kennwort string) bool {
	t.Helper()
	form := url.Values{"rolle": {rolle}, "password": {kennwort}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	loc := w.Header().Get("Location")
	abgelehnt := strings.Contains(loc, "fehler=1") || strings.Contains(loc, "gesperrt=1")
	gesetzt := false
	for _, c := range w.Result().Cookies() {
		gesetzt = gesetzt || c.Value != ""
	}
	if abgelehnt == gesetzt {
		t.Fatalf("Anmelden als %s: Location %q, Cookies %v", rolle, loc, w.Result().Cookies())
	}
	return gesetzt
}

func TestAnmeldung_OhneKennwortZaehltNichtFuerDieSperre(t *testing.T) {
	mux := wohnungenMux(t, "geheim", "", "")
	// A password sent along is not checked and counts for nothing.
	for i := 0; i < 2*maxLoginFehler; i++ {
		if !anmelden(t, mux, "mieter_wohnung1", "irgendwas") {
			t.Fatalf("Anmeldung %d ohne Kennwort abgelehnt", i+1)
		}
	}
	if !anmelden(t, mux, "vermieter", "geheim") {
		t.Fatal("Anmeldungen ohne Kennwort haben die Sperre ausgelöst")
	}
	for i := 0; i < maxLoginFehler; i++ {
		anmelden(t, mux, "vermieter", "falsch")
	}
	if anmelden(t, mux, "vermieter", "geheim") {
		t.Fatal("Sperre nach Fehlversuchen greift nicht")
	}
	if !anmelden(t, mux, "mieter_wohnung2", "") {
		t.Error("die Sperre hält eine Rolle ohne Kennwort auf")
	}
}

// A session holds only while the password of its role is the same, and never
// for another role.
func TestAnmeldung_SitzungGiltNurFuerIhreRolleUndIhrKennwort(t *testing.T) {
	offen := wohnungenMux(t, "", "", "")
	sitzungen := map[string]*http.Cookie{}
	for _, r := range anmeldeRollen {
		c := findCookie(loginCookies(t, offen, r.wert, ""), r.cookie)
		if d := time.Until(c.Expires); d < 29*24*time.Hour || d > 30*24*time.Hour {
			t.Errorf("%s: Sitzung läuft in %v ab, want 30 Tage", r.wert, d)
		}
		sitzungen[r.wert] = c
	}
	for _, kennwoerter := range [][3]string{{"", "", ""}, {"v", "", ""}, {"", "a", "b"}, {"v", "a", "b"}} {
		mux := wohnungenMux(t, kennwoerter[0], kennwoerter[1], kennwoerter[2])
		hat := map[string]string{"vermieter": kennwoerter[0], "mieter_wohnung1": kennwoerter[1], "mieter_wohnung2": kennwoerter[2]}
		for _, von := range anmeldeRollen {
			for _, als := range anmeldeRollen {
				c := &http.Cookie{Name: als.cookie, Value: sitzungen[von.wert].Value}
				want := ""
				if von == als && hat[als.wert] == "" {
					want = als.name
				}
				if got := angemeldetAls(t, mux, []*http.Cookie{c}); got != want {
					t.Errorf("Kennwörter %q: Sitzung ohne Kennwort von %s unter %s gilt als %q, want %q", kennwoerter, von.wert, als.cookie, got, want)
				}
			}
		}
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// supervisorAntwortet lets the Supervisor answer the query for the passwords.
func supervisorAntwortet(t *testing.T, status int, body string) {
	t.Helper()
	alt := http.DefaultTransport
	http.DefaultTransport = roundTrip(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = alt })
	t.Setenv("SUPERVISOR_TOKEN", "token")
}

func TestAnmeldung_SupervisorNichtLesbar(t *testing.T) {
	for _, c := range []struct {
		name   string
		status int
		body   string
	}{
		{"Fehlerstatus", http.StatusForbidden, `{}`},
		{"keine Antwort in JSON", http.StatusOK, `kaputt`},
		{"Antwort ohne Optionen", http.StatusOK, `{"result":"error"}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			vorher := findCookie(loginCookies(t, wohnungenMux(t, "", "", ""), "vermieter", ""), sessionCookieName)
			supervisorAntwortet(t, c.status, c.body)
			var protokoll bytes.Buffer
			log.SetOutput(&protokoll)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })
			mux := wohnungenMux(t, "", "eins", "")
			if !strings.Contains(protokoll.String(), "bis zum Neustart keine Anmeldung ohne Kennwort") {
				t.Errorf("Startmeldung fehlt: %q", protokoll.String())
			}
			for _, rolle := range []string{"vermieter", "mieter_wohnung2"} {
				if anmelden(t, mux, rolle, "") {
					t.Errorf("Anmeldung als %s ohne Kennwort", rolle)
				}
			}
			if !anmelden(t, mux, "mieter_wohnung1", "eins") {
				t.Error("Rolle mit bekanntem Kennwort abgelehnt")
			}
			if !anmelden(t, mux, rolleFormDemo, "") {
				t.Error("Demo abgelehnt")
			}
			if got := angemeldetAls(t, mux, []*http.Cookie{vorher}); got != "" {
				t.Errorf("frühere Anmeldung ohne Kennwort gilt noch: %q", got)
			}
			body := getMitCookies(t, mux, "/dashboard", nil).Body.String()
			if !strings.Contains(body, `<option value="vermieter">`) {
				t.Error("Vermieter:in ohne Kennwort bietet Anmelden an")
			}
		})
	}
}

func TestAnmeldung_SupervisorOhneKennwoerter(t *testing.T) {
	supervisorAntwortet(t, http.StatusOK, `{"data":{"options":{"mieter_wohnung1_password":"eins"}}}`)
	mux := wohnungenMux(t, "", "", "")
	if !anmelden(t, mux, "vermieter", "") || !anmelden(t, mux, "mieter_wohnung2", "") {
		t.Error("Rolle ohne Kennwort abgelehnt, obwohl der Supervisor geantwortet hat")
	}
	if anmelden(t, mux, "mieter_wohnung1", "") || !anmelden(t, mux, "mieter_wohnung1", "eins") {
		t.Error("Kennwort vom Supervisor wirkt nicht")
	}
}

// While the old house-wide Mieter password is still set, no Mieter logs in
// without a password.
func TestAnmeldung_AltesMieterKennwort(t *testing.T) {
	for _, c := range []struct {
		name  string
		setze func(t *testing.T)
	}{
		{"Umgebungsvariable", func(t *testing.T) { t.Setenv("MIETER_PASSWORD", "alt") }},
		{"Add-on-Option", func(t *testing.T) {
			supervisorAntwortet(t, http.StatusOK, `{"data":{"options":{"mieter_password":"alt"}}}`)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("VERMIETER_PASSWORD", "")
			t.Setenv("MIETER_WOHNUNG1_PASSWORD", "eins")
			t.Setenv("MIETER_WOHNUNG2_PASSWORD", "")
			c.setze(t)
			mux := NewMux(openTestDB(t), openTestDB(t), "", "")
			if anmelden(t, mux, "mieter_wohnung2", "") || anmelden(t, mux, "mieter_wohnung2", "alt") {
				t.Error("Mieter-Anmeldung ohne Kennwort trotz altem Kennwort")
			}
			if !anmelden(t, mux, "mieter_wohnung1", "eins") || !anmelden(t, mux, "vermieter", "") {
				t.Error("Rolle mit Kennwort oder Vermieter:in ohne Kennwort abgelehnt")
			}
		})
	}
}

// The notice after creating a Mietverhältnis says who can log in as a Mieter
// without password.
func TestAnmeldung_HinweisNachNeuemMietverhaeltnis(t *testing.T) {
	const warnung = "Ohne Kennwort kann sich jede Person, die die App erreicht, als diese Mieter:in anmelden."
	nach := func(kennwort string) string {
		mux := wohnungenMux(t, "geheim", "", kennwort)
		vermieter := loginCookies(t, mux, "vermieter", "geheim")
		ziel := mvAnlegen(t, mux, vermieter, mvForm("2", "Neu", "2025-07", ""))
		return seite(t, mux, vermieter, strings.TrimSuffix(ziel, "#mietverhaeltnisse"))
	}
	mustContain(t, nach(""), warnung, "Mieter:innen von Wohnung 2", "erst ab Juli 2025 weiter")
	mustNotContain(t, nach("zwei"), warnung)
}

func TestAnmeldung_FuehrtNieAufEineFremdeSeite(t *testing.T) {
	mux := wohnungenMux(t, "", "", "")
	fremd := []string{
		"https://example.org", "//example.org", `/\example.org`, `\/example.org`, `\\example.org`,
		"/\t/example.org", "/\n/example.org", "/\r/example.org", "/\t\\example.org",
		`/..//\example.org`, `/./\example.org`, "javascript:alert(1)", " //example.org",
	}
	ziel := func(pfad string, form url.Values, ingress string) string {
		req := httptest.NewRequest(http.MethodPost, pfad, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if ingress != "" {
			req.Header.Set("X-Ingress-Path", ingress)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w.Header().Get("Location")
	}
	for _, next := range fremd {
		form := url.Values{"rolle": {"vermieter"}, "next": {next}}
		for _, pfad := range []string{"/login", "/logout"} {
			if got := ziel(pfad, form, ""); got != "/dashboard" {
				t.Errorf("%s mit next=%q führt nach %q", pfad, next, got)
			}
			if got := ziel(pfad+"?next="+url.QueryEscape(next), url.Values{"rolle": {"vermieter"}}, ""); got != "/dashboard" {
				t.Errorf("%s mit next=%q in der Adresse führt nach %q", pfad, next, got)
			}
		}
		// The refused login carries next on to the next attempt.
		u, err := url.Parse(ziel("/login", url.Values{"rolle": {"admin"}, "next": {next}}, ""))
		if err != nil || u.Query().Get("next") != "/dashboard" {
			t.Errorf("abgelehnte Anmeldung trägt next=%q weiter: %v %v", next, u, err)
		}
		if got := ziel("/logout", nil, next); got != "/dashboard" {
			t.Errorf("X-Ingress-Path %q führt nach %q", next, got)
		}
	}
	form := url.Values{"rolle": {"vermieter"}, "next": {"/fixkosten?jahr=2026"}}
	if got := ziel("/login", form, "/api/hassio_ingress/x"); got != "/api/hassio_ingress/x/fixkosten?jahr=2026" {
		t.Errorf("eigene Seite hinter Ingress: %q", got)
	}
}
