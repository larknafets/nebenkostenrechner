package web

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #671: without a session nobody sees or changes anything, through
// the addresses of the server.

// ohneSitzungOffen are the only rows of the route table that answer a visitor
// without a session. A new row is not in it, so it has to demand a session or
// be added here on purpose.
var ohneSitzungOffen = map[string]bool{
	"GET /":             true,
	"GET " + picoPath:   true,
	"POST /login":       true,
	"POST /logout":      true,
	"GET /dashboard":    true,
	"GET /update-check": true,
}

// kennwortStaende are the states of the passwords the route test runs through.
var kennwortStaende = []struct {
	name                          string
	vermieter, wohnung1, wohnung2 string
}{
	{"ohne Kennwörter", "", "", ""},
	{"nur Vermieter-Kennwort", "geheim", "", ""},
	{"alle Kennwörter", "geheim", "eins", "zwei"},
}

func TestAusgeloggt_JedeRoute(t *testing.T) {
	for _, k := range kennwortStaende {
		t.Run(k.name, func(t *testing.T) {
			t.Setenv("VERMIETER_PASSWORD", k.vermieter)
			t.Setenv("MIETER_WOHNUNG1_PASSWORD", k.wohnung1)
			t.Setenv("MIETER_WOHNUNG2_PASSWORD", k.wohnung2)
			t.Setenv("MIETER_PASSWORD", "")
			db := openTestDB(t)
			vollstaendig, err := store.CreatePeriod(db, seedPeriodInputAt("2026-11-01"))
			if err != nil {
				t.Fatal(err)
			}
			teilstand, err := store.CreatePeriod(db, store.PeriodInput{ReadingDate: "2026-12-01"})
			if err != nil {
				t.Fatal(err)
			}
			mux := NewMux(db, openTestDB(t), "", "")
			anfrage := func(method, path string) *httptest.ResponseRecorder {
				req := httptest.NewRequest(method, path, nil)
				if method == http.MethodPost {
					req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				}
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, req)
				return w
			}
			// Existing entries, a missing one and no number at all.
			ids := []string{strconv.FormatInt(vollstaendig, 10), strconv.FormatInt(teilstand, 10), "999999", "abc"}
			for _, r := range testRouten(NewZugang(festeRolle{}, matrixAus{})) {
				key := r.Methode + " " + r.Pfad
				if ohneSitzungOffen[key] {
					if got := antwortVon(anfrage(r.Methode, r.Pfad)); got != durchlass {
						t.Errorf("%s: antwort %s, want %s", key, got, durchlass)
					}
					continue
				}
				faelle := ids
				if !strings.Contains(r.Pfad, "{id}") {
					faelle = ids[:1]
				}
				var erste string
				for _, id := range faelle {
					w := anfrage(r.Methode, strings.ReplaceAll(r.Pfad, "{id}", id))
					ziel := w.Header().Get("Location")
					if got := antwortVon(w); got != anmeldeRedirect || !strings.HasPrefix(ziel, "/dashboard?login=1") {
						t.Errorf("%s (id %s): antwort %s (status %d, %q), want the login", key, id, got, w.Code, ziel)
						continue
					}
					// Apart from the id in "next" the answer is the same.
					gleich := strings.Replace(ziel, "%2F"+id, "%2Fx", 1)
					if erste == "" {
						erste = gleich
					} else if gleich != erste {
						t.Errorf("%s (id %s): %q, other ids got %q", key, id, gleich, erste)
					}
				}
			}
			perioden, err := store.AllPeriods(db)
			if err != nil {
				t.Fatal(err)
			}
			if len(perioden) != 2 {
				t.Errorf("%d periods after the requests without a session, want 2", len(perioden))
			}
		})
	}
}

// Without any password one click makes the visitor the Vermieter, who passes
// every route.
func TestAusgeloggt_EinKlickOhneKennwortOeffnetAllesWieder(t *testing.T) {
	mux := wohnungenMux(t, "", "", "")
	cookies := loginCookies(t, mux, "vermieter", "")
	for _, r := range testRouten(NewZugang(festeRolle{}, matrixAus{})) {
		if r.Methode != http.MethodGet || strings.Contains(r.Pfad, "{id}") {
			continue
		}
		if got := antwortVon(getMitCookies(t, mux, r.Pfad, cookies)); got != durchlass {
			t.Errorf("GET %s as Vermieter:in: antwort %s, want %s", r.Pfad, got, durchlass)
		}
	}
}

// After the logout "Back" must not show a page the browser kept: nothing a
// login sees may be stored, the stylesheet excepted.
func TestAngemeldet_SeitenNichtImBrowserCache(t *testing.T) {
	mux := wohnungenMux(t, "", "", "")
	for _, rolle := range []string{"vermieter", "mieter_wohnung1"} {
		cookies := loginCookies(t, mux, rolle, "")
		for _, r := range testRouten(NewZugang(festeRolle{}, matrixAus{})) {
			if r.Methode != http.MethodGet || strings.Contains(r.Pfad, "{id}") {
				continue
			}
			got := getMitCookies(t, mux, r.Pfad, cookies).Header().Get("Cache-Control")
			if r.Pfad == picoPath {
				if !strings.Contains(got, "immutable") {
					t.Errorf("%s: GET %s: Cache-Control %q, want the long cache", rolle, r.Pfad, got)
				}
			} else if got != "no-store" {
				t.Errorf("%s: GET %s: Cache-Control %q, want no-store", rolle, r.Pfad, got)
			}
		}
	}
}

// Without a session the Dashboard is the header with "Anmelden", one green
// button and the footer, with data or without.
func TestAusgeloggt_Dashboard(t *testing.T) {
	setReleaseCache(t, "v9.9.9")
	leer := openTestDB(t)
	mitDaten := openTestDB(t)
	if err := store.SeedDemoData(mitDaten, time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	for name, db := range map[string]*sql.DB{"ohne Daten": leer, "mit Daten": mitDaten} {
		t.Run(name, func(t *testing.T) {
			mux := NewMux(db, openTestDB(t), "v9.9.9", "")
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dashboard?jahr=2026", nil))
			if w.Code != http.StatusOK {
				t.Fatalf("status %d", w.Code)
			}
			body := w.Body.String()
			for _, want := range []string{
				`<button type="button" class="success login-open">Anmelden</button>`,
				`id="login-open">Anmelden</a>`,
				`<footer class="footer-version`,
				`>v9.9.9</span>`,
				`</html>`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("Dashboard without %q", want)
				}
			}
			for _, unwanted := range []string{
				"<h1", "<h2", `class="panel`, "Jahressummen", "Monatsübersicht", "Noch keine Ablesung", "Neue Ablesung", `class="zeit"`,
				`class="dashboard-hinweis"`, "freigegeben",
				`>Dashboard</a>`, `>Ablesungen</a>`, `>Fixkosten</a>`, `>Sonderkosten</a>`, `>Stammdaten</a>`, `>Abrechnung</a>`, `>Wie wird gerechnet?</a>`, `class="logout-link"`,
			} {
				if strings.Contains(body, unwanted) {
					t.Errorf("Dashboard without a session shows %q", unwanted)
				}
			}
		})
	}
}
