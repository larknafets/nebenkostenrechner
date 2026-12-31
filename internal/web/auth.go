package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

const (
	// sessionCookieName is the cookie of the Vermieter session (ADR 0003).
	// Each Wohnung has its own Mieter cookie (wohnungCookieName), signed with a
	// key derived from the password of that Wohnung.
	sessionCookieName = "nk_session"
	sessionTTL        = 30 * 24 * time.Hour

	// anzahlWohnungen is the number of Wohnungen with a Mieter login.
	anzahlWohnungen = 2

	// demoSessionCookieName marks a visitor's session as a demo session
	// (Issue #120) - a separate cookie from the real ones, so the real
	// password mechanism stays completely untouched. A demo visitor also
	// counts as Vermieter for UI/routing purposes (see auth.Rolle);
	// this cookie additionally tells withDB which *sql.DB a request should
	// use.
	demoSessionCookieName = "nk_demo_session"

	// demoSessionSecret signs the demo session cookie. Not a real secret -
	// the demo login needs no password - just reuses signSession's HMAC
	// mechanism so a visitor can't forge/tamper the marker.
	demoSessionSecret = "nebenkostenrechner-demo-session"

	// The values of the login form's "rolle" select (ADR 0003). The Mieter
	// values are built by rolleFormWohnung ("mieter_wohnung1", ...).
	rolleFormVermieter = "vermieter"
	rolleFormDemo      = "demo"
)

// rolleFormDemoWohnung is the value of the login form's "rolle" select for
// the demo Mieter of Wohnung n (1-based): "demo_mieter_wohnung1", ...
func rolleFormDemoWohnung(n int) string { return "demo_" + rolleFormWohnung(n) }

// demoWohnungKind is the demo session of the demo Mieter of Wohnung n. Like
// demoKind it has a fixed key (the demo login needs no password), a cookie
// of its own per Wohnung.
func demoWohnungKind(n int) sessionKind {
	return sessionKind{
		cookieName: "nk_demo_session_mieter_wohnung" + strconv.Itoa(n),
		secret:     demoSessionSecret + "-" + rolleFormWohnung(n),
	}
}

// demoWohnungAusForm returns the Wohnung a demo "rolle" form value names.
func demoWohnungAusForm(rolle string) (n int, ok bool) {
	for n := 1; n <= anzahlWohnungen; n++ {
		if rolle == rolleFormDemoWohnung(n) {
			return n, true
		}
	}
	return 0, false
}

// clearDemoWohnungen drops the demo cookies of every Wohnung except keep (0: all).
func clearDemoWohnungen(w http.ResponseWriter, keep int) {
	for n := 1; n <= anzahlWohnungen; n++ {
		if n != keep {
			demoWohnungKind(n).clear(w)
		}
	}
}

// rolleFormWohnung is the value of the login form's "rolle" select for the
// Mieter of Wohnung n (1-based).
func rolleFormWohnung(n int) string { return "mieter_wohnung" + strconv.Itoa(n) }

// wohnungCookieName is the session cookie of the Mieter of Wohnung n.
func wohnungCookieName(n int) string { return "nk_session_mieter_wohnung" + strconv.Itoa(n) }

// wohnungAusForm returns the Wohnung a "rolle" form value names.
func wohnungAusForm(rolle string) (n int, ok bool) {
	for n := 1; n <= anzahlWohnungen; n++ {
		if rolle == rolleFormWohnung(n) {
			return n, true
		}
	}
	return 0, false
}

// ladeKennwoerter reads the optional passwords (ADR 0003): VERMIETER_PASSWORD
// and one MIETER_WOHNUNG<n>_PASSWORD per Wohnung from the environment
// (Docker/.env), falling back per password to the Home Assistant Supervisor
// API when unset - Supervisor does not map addon options onto container env
// vars itself, and this app's distroless image has no shell for the usual
// bashio/run.sh workaround (see larknafets/ha-addons#3). The Supervisor call
// needs no filesystem access (an earlier read of /data/options.json failed
// with "permission denied" for the nonroot container user). Read once at
// startup, like DB_PATH/LISTEN_ADDR.
//
// The returned auth holds the passwords and whether a role without one may log
// in (#670): not when the Supervisor could not be asked, and no Mieter while
// the old house-wide MIETER_PASSWORD / mieter_password is set. That one is not
// read any more, a log line names the new variables. Without a Vermieter
// password everyone who is not logged in is Vermieter.
func ladeKennwoerter() auth {
	vermieter := os.Getenv("VERMIETER_PASSWORD")
	var mieter [anzahlWohnungen]string
	for i := range mieter {
		mieter[i] = os.Getenv("MIETER_WOHNUNG" + strconv.Itoa(i+1) + "_PASSWORD")
	}
	gelesen := true
	altMieter := os.Getenv("MIETER_PASSWORD") != ""
	if os.Getenv("LOGIN_PASSWORD") != "" && vermieter == "" {
		log.Print("login: LOGIN_PASSWORD wird nicht mehr gelesen, das Kennwort der Vermieter:innen heisst jetzt VERMIETER_PASSWORD - die App ist ohne dieses Kennwort offen")
	}
	if token := os.Getenv("SUPERVISOR_TOKEN"); token != "" {
		o, err := fetchSupervisorKennwoerter(token)
		if err != nil {
			gelesen = false
			log.Printf("login: die Kennwörter liessen sich nicht vom Supervisor lesen (%v): bis zum Neustart keine Anmeldung ohne Kennwort, nur die Demo und Rollen mit bekanntem Kennwort", err)
		} else {
			if vermieter == "" {
				vermieter = o.Vermieter
			}
			for i := range mieter {
				if mieter[i] == "" {
					mieter[i] = o.Wohnung[i]
				}
			}
			altMieter = altMieter || o.AltMieter != ""
		}
	}
	if altMieter {
		log.Print("login: MIETER_PASSWORD und mieter_password werden nicht mehr gelesen, jede Wohnung hat ein eigenes Kennwort: MIETER_WOHNUNG1_PASSWORD und MIETER_WOHNUNG2_PASSWORD (Add-on: mieter_wohnung1_password, mieter_wohnung2_password). Solange das alte Kennwort gesetzt ist, gibt es keine Mieter-Anmeldung ohne Kennwort")
	}
	for i := range mieter {
		if vermieter == "" && mieter[i] != "" {
			log.Printf("login: MIETER_WOHNUNG%d_PASSWORD schützt nichts, solange kein VERMIETER_PASSWORD gesetzt ist", i+1)
		}
	}
	// Equal passwords are allowed, the password is only checked against the
	// selected role. The log names the roles, never the password.
	for i := range mieter {
		if mieter[i] == "" {
			continue
		}
		if mieter[i] == vermieter {
			log.Printf("login: das Kennwort der Wohnung %d ist gleich dem der Vermieter:innen, empfohlen ist ein eigenes Kennwort je Rolle", i+1)
		}
		for k := i + 1; k < len(mieter); k++ {
			if mieter[k] == mieter[i] {
				log.Printf("login: die Kennwörter der Wohnungen %d und %d sind gleich, empfohlen ist ein eigenes Kennwort je Rolle", i+1, k+1)
			}
		}
	}
	log.Printf("login: Kennwort der Vermieter:innen (Laenge %d), Kennwort Wohnung 1 (Laenge %d), Kennwort Wohnung 2 (Laenge %d)", len(vermieter), len(mieter[0]), len(mieter[1]))
	return auth{vermieter: vermieter, mieter: mieter, vermieterOhne: gelesen, mieterOhne: gelesen && !altMieter}
}

// supervisorOptionen are the password options of the add-on as the
// Supervisor reports them.
type supervisorOptionen struct {
	Vermieter string
	Wohnung   [anzahlWohnungen]string
	// AltMieter is the removed house-wide option "mieter_password", only read
	// to warn about it.
	AltMieter string
}

// fetchSupervisorKennwoerter calls the Supervisor's internal
// "/addons/self/info" API (only reachable from inside the addon container,
// requires "hassio_api: true" in config.yaml) and extracts the currently
// configured password options. The options object in this response is the
// addon's own, unredacted configuration - unlike the equivalent
// "/addons/<slug>/info" call from outside, which redacts it.
func fetchSupervisorKennwoerter(token string) (supervisorOptionen, error) {
	var out supervisorOptionen
	req, err := http.NewRequest(http.MethodGet, "http://supervisor/addons/self/info", nil)
	if err != nil {
		return out, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	var body struct {
		Data struct {
			Options *struct {
				VermieterPassword string `json:"vermieter_password"`
				Wohnung1Password  string `json:"mieter_wohnung1_password"`
				Wohnung2Password  string `json:"mieter_wohnung2_password"`
				MieterPassword    string `json:"mieter_password"`
			} `json:"options"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return out, err
	}
	o := body.Data.Options
	// Without options no password was read, which must not pass for "none set".
	if o == nil {
		return out, errors.New("no options in the response")
	}
	return supervisorOptionen{
		Vermieter: o.VermieterPassword,
		Wohnung:   [anzahlWohnungen]string{o.Wohnung1Password, o.Wohnung2Password},
		AltMieter: o.MieterPassword,
	}, nil
}

// signSession returns a session cookie value valid until expiry:
// "<unix-expiry>.<hex-hmac>". Stateless (no server-side session store, so it
// survives restarts) and keyed by secret itself - changing the configured
// password invalidates every outstanding session automatically, since the
// HMAC key changes with it.
func signSession(secret string, expiry time.Time) string {
	exp := strconv.FormatInt(expiry.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(exp))
	return exp + "." + hex.EncodeToString(mac.Sum(nil))
}

// verifySession checks a session cookie value against secret: well-formed,
// not expired, and HMAC-valid (constant-time comparison).
func verifySession(secret, value string) bool {
	exp, sig, ok := strings.Cut(value, ".")
	if !ok {
		return false
	}
	expUnix, err := strconv.ParseInt(exp, 10, 64)
	if err != nil || time.Now().Unix() > expUnix {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(exp))
	wantSig := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(sig), []byte(wantSig))
}

// sessionKind is one of the 3 cookie-based session mechanisms this app
// knows (Vermieter, Mieter, demo login) - same shape (stateless HMAC-signed
// cookie, sessionTTL), differing only in cookie name and signing secret.
// Extracting this (architecture review after demo mode #118, candidate 3)
// replaces what used to be 4 hand-written, near-identical set/clear
// functions with one set of methods.
type sessionKind struct {
	cookieName string
	secret     string
}

// demoKind is the demo session's cookie/secret pair - fixed regardless of
// the passwords, since the demo login always works (Issue #118
// implementation decision).
var demoKind = sessionKind{cookieName: demoSessionCookieName, secret: demoSessionSecret}

// vermieterKind and wohnungKind are the real logins' cookie/secret pairs for
// this auth instance - the secret derives from the password of the role, so
// an empty password's "login disabled" meaning is still entirely the
// caller's concern, not sessionKind's.
func (a auth) vermieterKind() sessionKind {
	return sessionKind{cookieName: sessionCookieName, secret: a.vermieter}
}

// wohnungKind is the pair of the Mieter of Wohnung n (1-based). The signing
// key is an HMAC of the password over the Kennung of the Wohnung, so a
// cookie of one Wohnung never verifies for the other, even with equal
// passwords.
func (a auth) wohnungKind(n int) sessionKind {
	mac := hmac.New(sha256.New, []byte(a.mieter[n-1]))
	mac.Write([]byte(rolleFormWohnung(n)))
	return sessionKind{cookieName: wohnungCookieName(n), secret: hex.EncodeToString(mac.Sum(nil))}
}

// clearWohnungen logs the visitor out of every Wohnung except keep (0: all).
func (a auth) clearWohnungen(w http.ResponseWriter, keep int) {
	for n := 1; n <= anzahlWohnungen; n++ {
		if n != keep {
			a.wohnungKind(n).clear(w)
		}
	}
}

// active reports whether r carries a valid, unexpired cookie for this kind.
func (k sessionKind) active(r *http.Request) bool {
	c, err := r.Cookie(k.cookieName)
	if err != nil {
		return false
	}
	return verifySession(k.secret, c.Value)
}

// set logs the visitor into this kind for sessionTTL. HttpOnly (never
// readable from JS) and SameSite=Lax (the app only ever runs same-origin,
// whether direct or behind HA-Ingress - no cross-site posting scenario to
// guard against, see Ticket #112). No Secure attribute: the app has no
// notion of its own whether it's reached over TLS (HA-Ingress may terminate
// TLS in front of it), and Secure isn't required for the Same-Origin-Proxy
// setup Ingress uses.
func (k sessionKind) set(w http.ResponseWriter) {
	expiry := time.Now().Add(sessionTTL)
	http.SetCookie(w, &http.Cookie{
		Name:     k.cookieName,
		Value:    signSession(k.secret, expiry),
		Path:     "/",
		Expires:  expiry,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// clear logs the visitor out of this kind.
func (k sessionKind) clear(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     k.cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// isDemoSession reports whether r carries a valid demo session cookie (Demo
// Vermieter:in or a demo Mieter:in) - independent of the passwords. Kept as its own entry point (rather than
// folded into resolveSession) since selectDB (dbcontext.go) needs exactly
// this, with no passwords in scope and no interest in real-session precedence.
func isDemoSession(r *http.Request) bool {
	if demoKind.active(r) {
		return true
	}
	for n := 1; n <= anzahlWohnungen; n++ {
		if demoWohnungKind(n).active(r) {
			return true
		}
	}
	return false
}

// Session kinds as resolveSession reports them.
const (
	sitzungDemo       = "demo"
	sitzungDemoMieter = "demo_mieter"
	sitzungVermieter  = "vermieter"
	sitzungMieter     = "mieter"
	sitzungKeine      = "none"
)

// vermieterAktiv and wohnungAktiv report whether the real login of the role
// exists: with its password or, where allowed, without one. A session of a
// role that is not active never counts.
func (a auth) vermieterAktiv() bool {
	return a.vermieter != "" || a.vermieterOhne
}

func (a auth) wohnungAktiv(n int) bool {
	return a.mieter[n-1] != "" || a.mieterOhne
}

// wohnungOhneKennwort reports whether anybody may log in as the Mieter of
// Wohnung n.
func (a auth) wohnungOhneKennwort(n int) bool {
	return a.mieterOhne && a.mieter[n-1] == ""
}

// mieterAktiv reports whether any Mieter login exists.
func (a auth) mieterAktiv() bool {
	for n := 1; n <= anzahlWohnungen; n++ {
		if a.wohnungAktiv(n) {
			return true
		}
	}
	return false
}

// resolveSession is the one place session precedence is decided: demo wins
// when several cookies happen to be valid at once (Demo Vermieter:in, then the
// demo Mieter:in of the lower Wohnung), then Vermieter, then Mieter (the lower
// Wohnung first). For a Mieter or demo Mieter session it also returns the
// Wohnung (1-based), otherwise 0.
func (a auth) resolveSession(r *http.Request) (kind string, wohnung int) {
	switch {
	case demoKind.active(r):
		return sitzungDemo, 0
	}
	for n := 1; n <= anzahlWohnungen; n++ {
		if demoWohnungKind(n).active(r) {
			return sitzungDemoMieter, n
		}
	}
	switch {
	case a.vermieterAktiv() && a.vermieterKind().active(r):
		return sitzungVermieter, 0
	}
	for n := 1; n <= anzahlWohnungen; n++ {
		if a.wohnungAktiv(n) && a.wohnungKind(n).active(r) {
			return sitzungMieter, n
		}
	}
	return sitzungKeine, 0
}

// loginOption is one entry of the login form's "Anmelden als" select.
type loginOption struct {
	Wert  string
	Label string
	// Echt: "Anmelden" works for the role. Without it only the Demo button does.
	Echt bool
	// Kennwort: the role has a password, the form asks for it.
	Kennwort bool
	// Gewaehlt is the preselected entry: the first one with a password, without
	// any password the Vermieter (its demo shows everything).
	Gewaehlt bool
}

// loginOptionen lists the roles to choose from, always all of them: the button
// "Demo" opens each one on the demo data.
func (a auth) loginOptionen() []loginOption {
	var out []loginOption
	for n := 1; n <= anzahlWohnungen; n++ {
		out = append(out, loginOption{Wert: rolleFormWohnung(n), Label: "Mieter:in Wohnung " + strconv.Itoa(n), Echt: a.wohnungAktiv(n), Kennwort: a.mieter[n-1] != ""})
	}
	out = append(out, loginOption{Wert: rolleFormVermieter, Label: "Vermieter:in", Echt: a.vermieterAktiv(), Kennwort: a.vermieter != ""})
	gewaehlt := len(out) - 1 // the Vermieter
	for i := range out {
		if out[i].Kennwort {
			gewaehlt = i
			break
		}
	}
	out[gewaehlt].Gewaehlt = true
	return out
}

// demoRolle is the demo value of a role of the select, for the button "Demo".
// Any other value stays as it is.
func demoRolle(rolle string) string {
	if rolle == rolleFormVermieter {
		return rolleFormDemo
	}
	if n, ok := wohnungAusForm(rolle); ok {
		return rolleFormDemoWohnung(n)
	}
	return rolle
}

// auth bundles what logging in and out needs: the configured passwords (mieter
// by Wohnung, index n-1) and the demo database (needed to reset it on a successful demo login). It
// is also the cookie adapter of Sitzungen (see Rolle), Zugang answers every
// question about access.
type auth struct {
	vermieter string
	mieter    [anzahlWohnungen]string
	// A role without password may log in; false (the zero value) refuses it.
	vermieterOhne bool
	mieterOhne    bool
	demoDB        *sql.DB
	limit         *loginLimit // nil: no throttling (tests)
}

// refererPath extracts just the path(+query) off the Referer header - never
// its scheme/host, so an unexpected cross-origin Referer can't smuggle
// anything past loginRedirectTarget's same-origin-only check downstream.
func refererPath(r *http.Request) string {
	u, err := url.Parse(r.Referer())
	if err != nil || u.Path == "" {
		return ""
	}
	if u.RawQuery != "" {
		return u.Path + "?" + u.RawQuery
	}
	return u.Path
}

// lokalerPfad reports whether p stays on this server in a browser too: it
// reads "\" like "/" and drops tabs and line breaks, so "/\host" and
// "/<tab>/host" would lead away.
func lokalerPfad(p string) bool {
	return strings.HasPrefix(p, "/") && !strings.HasPrefix(p, "//") &&
		!strings.ContainsFunc(p, func(c rune) bool { return c == '\\' || unicode.IsControl(c) })
}

// redirectToLoginOverlay bounces to the Dashboard with the Login-Overlay
// flagged open (?login=1[&fehler=1|&gesperrt=1]) and next carrying where a successful
// login should actually land - see requireLogin for why it's always the
// Dashboard, never the originally attempted URL.
func redirectToLoginOverlay(w http.ResponseWriter, r *http.Request, next, rolle, hinweis string) {
	if !lokalerPfad(next) {
		next = "/dashboard"
	}
	target := requestBase(r) + "/dashboard?login=1&next=" + url.QueryEscape(next)
	if rolle != "" {
		target += "&rolle=" + url.QueryEscape(rolle)
	}
	if hinweis != "" {
		target += "&" + hinweis + "=1"
	}
	http.Redirect(w, r, target, http.StatusFound)
}

// loginRedirectTarget resolves where to send the browser after a
// *successful* login (or a logout): the "next" hidden field the Overlay
// fills in (Ticket #113), falling back to the Dashboard when absent
// (logout - see nav's Logout-Formular) or malformed. Only ever a
// same-origin path, never a full URL, to rule out open-redirect abuse via a
// crafted "next" value.
func loginRedirectTarget(r *http.Request) string {
	next := r.FormValue("next")
	if !lokalerPfad(next) {
		return requestBase(r) + "/dashboard"
	}
	return requestBase(r) + next
}

// anmeldung returns the password of the role a "rolle" form value names and
// whether its real login exists; false for any other value.
func (a auth) anmeldung(rolle string) (kennwort string, aktiv bool) {
	if rolle == rolleFormVermieter {
		return a.vermieter, a.vermieterAktiv()
	}
	if n, ok := wohnungAusForm(rolle); ok {
		return a.mieter[n-1], a.wohnungAktiv(n)
	}
	return "", false
}

// HandleLogin logs in as the role the form's "rolle" select names (ADR 0003):
// the Mieter of a Wohnung and the Vermieter check the password of that role, if
// it has one, Demo needs none.
func (a auth) HandleLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form: "+err.Error(), http.StatusBadRequest)
			return
		}
		rolle := r.FormValue("rolle")
		if r.FormValue("demo") != "" {
			rolle = demoRolle(rolle)
		}
		kennwort, aktiv := a.anmeldung(rolle)
		// Every password attempt is counted before the password is checked
		// (parallel safe); a success takes back exactly its own attempt. A role
		// without password has nothing to guess and stays out of the lock.
		erfolg := func() {}
		_, demoMieter := demoWohnungAusForm(rolle)
		ohneKennwort := aktiv && kennwort == ""
		if rolle != rolleFormDemo && !demoMieter && !ohneKennwort {
			gesperrt, _, zurueck := a.limit.versuch()
			if gesperrt {
				redirectToLoginOverlay(w, r, r.FormValue("next"), rolle, "gesperrt")
				return
			}
			erfolg = zurueck
		}
		fehler := func() {
			redirectToLoginOverlay(w, r, r.FormValue("next"), rolle, "fehler")
		}
		// A role without password checks nothing, whatever was sent along.
		passt := aktiv && (kennwort == "" || subtle.ConstantTimeCompare([]byte(r.FormValue("password")), []byte(kennwort)) == 1)
		switch rolle {
		case rolleFormDemo:
			// The demo login needs no password and always works, even when
			// no password is configured (Issue #118). It resets a.demoDB to
			// its fresh 39-month initial state on every login (Issue #121) -
			// before setting the session cookie, so a granted demo session
			// always sees the fresh state, never that of a previous session.
			// Throttled to one reset per demoResetAbstand: within it the
			// session is granted without resetting again.
			if err := a.limit.demoReset(func() error { return store.ResetDemoData(a.demoDB, time.Now()) }); err != nil {
				http.Error(w, "demo reset: "+err.Error(), http.StatusInternalServerError)
				return
			}
			// A still-valid real session cookie must not be left lying
			// around: a clean login switch cleans up all sides instead of
			// relying solely on the precedence in resolveSession.
			a.vermieterKind().clear(w)
			a.clearWohnungen(w, 0)
			clearDemoWohnungen(w, 0)
			demoKind.set(w)
		case rolleFormVermieter:
			if !passt {
				fehler()
				return
			}
			// Symmetric to the demo branch: no other session may override a
			// fresh login.
			demoKind.clear(w)
			clearDemoWohnungen(w, 0)
			a.clearWohnungen(w, 0)
			a.vermieterKind().set(w)
		case rolleFormDemoWohnung(1), rolleFormDemoWohnung(2):
			// A demo Mieter:in needs no password and does not reset the demo
			// data, so a Matrix just changed in the demo stays in effect.
			// One browser has exactly one role: every other cookie goes.
			n, _ := demoWohnungAusForm(rolle)
			a.vermieterKind().clear(w)
			a.clearWohnungen(w, 0)
			demoKind.clear(w)
			clearDemoWohnungen(w, n)
			demoWohnungKind(n).set(w)
		default:
			// A role without login and an unknown value answer like a wrong
			// password.
			n, ok := wohnungAusForm(rolle)
			if !ok || !passt {
				fehler()
				return
			}
			// One browser has exactly one role: every other cookie goes.
			demoKind.clear(w)
			clearDemoWohnungen(w, 0)
			a.vermieterKind().clear(w)
			a.clearWohnungen(w, n)
			a.wohnungKind(n).set(w)
		}
		erfolg()
		http.Redirect(w, r, loginRedirectTarget(r), http.StatusFound)
	}
}

func (a auth) HandleLogout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a.vermieterKind().clear(w)
		a.clearWohnungen(w, 0)
		demoKind.clear(w)
		clearDemoWohnungen(w, 0)
		http.Redirect(w, r, loginRedirectTarget(r), http.StatusFound)
	}
}
