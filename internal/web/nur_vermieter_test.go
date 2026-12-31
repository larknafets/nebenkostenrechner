package web

import (
	"database/sql"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #672: Sonderkosten and Stammdaten are for the Vermieter alone.

// alteRechte are the rights that are gone. Their rows stay in the database.
var alteRechte = []store.Recht{"sonderkosten_ansehen", "sonderkosten_erfassen", "stammdaten_ansehen"}

// alteZellen are the values of the column rolle such rows may carry.
var alteZellen = []string{"nicht_angemeldet", "angemeldet_eigene", "angemeldet_fremde"}

func alteHaekchen(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, recht := range alteRechte {
		for _, zelle := range alteZellen {
			if _, err := db.Exec(`INSERT OR REPLACE INTO berechtigungen (recht, rolle, erlaubt) VALUES (?, ?, 1)`, recht, zelle); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestNurVermieter_SonderkostenUndStammdaten(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	alteHaekchen(t, db)
	anzahl := func() int {
		t.Helper()
		alle, err := store.AllSonderkosten(db)
		if err != nil {
			t.Fatal(err)
		}
		return len(alle)
	}
	vorher := anzahl()
	for _, rolle := range []string{"mieter1", "mieter2"} {
		for _, pfad := range []string{"/sonderkosten", "/sonderkosten?jahr=alle", "/stammdaten"} {
			w := getMitCookies(t, mux, pfad, cookies[rolle])
			if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "Nur für Vermieter:innen") {
				t.Errorf("%s GET %s: status %d, want 403 Nur für Vermieter:innen", rolle, pfad, w.Code)
			}
		}
		// Valid forms: nothing but the role may refuse them.
		if w := postSonderkosten(t, mux, cookies[rolle], gueltigesSonderkostenForm()); w.Code != http.StatusForbidden {
			t.Errorf("%s POST /sonderkosten: status %d, want 403", rolle, w.Code)
		}
		if w := postPfad(t, mux, cookies[rolle], "/stammdaten", url.Values{}); w.Code != http.StatusForbidden {
			t.Errorf("%s POST /stammdaten: status %d, want 403", rolle, w.Code)
		}
		menu := seite(t, mux, cookies[rolle], "/dashboard")
		mustContain(t, menu, `>Dashboard</a>`, `>Fixkosten</a>`, `>Wie wird gerechnet?</a>`)
		mustNotContain(t, menu, `href="/sonderkosten"`, `href="/stammdaten"`)
	}
	if n := anzahl(); n != vorher {
		t.Errorf("%d entries, want %d", n, vorher)
	}
	menu := seite(t, mux, cookies["vermieter"], "/dashboard")
	mustContain(t, menu, `href="/sonderkosten"`, `href="/stammdaten"`)
	mustContain(t, seite(t, mux, cookies["vermieter"], "/sonderkosten?jahr=alle"), "Vorzeit-Turm", "Neue Sonderkosten")

	// Saving the Berechtigungen leaves the old rows alone.
	sichtAlleRechte(t, db)
	var zeilen int
	if err := db.QueryRow(`SELECT count(*) FROM berechtigungen WHERE erlaubt AND recht IN (?, ?, ?)`, alteRechte[0], alteRechte[1], alteRechte[2]).Scan(&zeilen); err != nil {
		t.Fatal(err)
	}
	if want := len(alteRechte) * len(alteZellen); zeilen != want {
		t.Errorf("%d old rows, want %d", zeilen, want)
	}
}

var reZiel = regexp.MustCompile(`(href|action|formaction)="([^"]*)"`)

// Whatever a page of a Mieter:in links or posts to, the role may call it. The
// crawl starts at the Dashboard, once with every Recht and once with none.
func TestNurVermieter_KeinLinkOhneZugriff(t *testing.T) {
	for _, alle := range []bool{true, false} {
		mux, db, cookies := sichtMux(t)
		if !alle {
			saveStammdaten(t, db, func(s *store.StammdatenSave) { s.Berechtigungen = store.Berechtigungen{} })
			if _, err := db.Exec(`UPDATE berechtigungen SET erlaubt = 0`); err != nil {
				t.Fatal(err)
			}
		}
		start := &url.URL{Path: "/dashboard"}
		offen, gesehen := []*url.URL{start}, map[string]bool{"GET /dashboard": true}
		for len(offen) > 0 {
			seitenURL := offen[0]
			offen = offen[1:]
			w := getMitCookies(t, mux, seitenURL.String(), cookies["mieter2"])
			if w.Code == http.StatusForbidden {
				t.Errorf("alle=%v: GET %s: 403", alle, seitenURL)
			}
			for _, m := range reZiel.FindAllStringSubmatch(w.Body.String(), -1) {
				ziel, err := url.Parse(html.UnescapeString(m[2]))
				if err != nil || ziel.Scheme != "" || ziel.Host != "" || (ziel.Path == "" && ziel.RawQuery == "") {
					continue
				}
				ziel = seitenURL.ResolveReference(ziel)
				switch {
				case m[1] == "href" && !gesehen["GET "+ziel.String()]:
					gesehen["GET "+ziel.String()] = true
					offen = append(offen, ziel)
				case m[1] != "href" && ziel.Path != "/logout" && !gesehen["POST "+ziel.Path]:
					gesehen["POST "+ziel.Path] = true
					if w := postPfad(t, mux, cookies["mieter2"], ziel.String(), url.Values{}); w.Code == http.StatusForbidden {
						t.Errorf("alle=%v: POST %s from %s: 403", alle, ziel, seitenURL)
					}
				}
			}
		}
		// Without these the crawl would prove nothing.
		want := []string{"GET /dashboard", "GET /berechnungslogik"}
		if alle {
			want = append(want, "GET /fixkosten", "GET /ablesungen", "GET /ablesungen/neu", "POST /ablesungen")
		}
		for _, ziel := range want {
			if !gesehen[ziel] {
				t.Errorf("alle=%v: the crawl never reached %s", alle, ziel)
			}
		}
	}
}
