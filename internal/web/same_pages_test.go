package web

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// TestSamePages is the renderer of scripts/same-pages: it writes every GET page
// of the route table, over a few states of the demo data and every role, to
// SAME_PAGES_DIR: one line per request in "requests", each body in "pages" under
// its hash. Without the variable it is skipped. The script runs this file
// against an older commit too, so it uses only long-lived test helpers.
func TestSamePages(t *testing.T) {
	dir := os.Getenv("SAME_PAGES_DIR")
	if dir == "" {
		t.Skip("run by scripts/same-pages")
	}
	t.Setenv("MIETER_WOHNUNG2_PASSWORD", "mieter2")
	if err := os.MkdirAll(filepath.Join(dir, "pages"), 0o700); err != nil {
		t.Fatal(err)
	}
	// What differs from run to run: the marker of a form and the ids of the help.
	wechselnd := regexp.MustCompile(`hilfe-\d+|name="stand" value="[0-9a-f]*"`)
	rollen := []struct{ rolle, kennwort string }{{"vermieter", "geheim"}, {"mieter_wohnung1", "mieter"}, {"mieter_wohnung2", "mieter2"}}
	var requests strings.Builder
	for _, zustand := range seitenZustaende {
		mux, db := rechteMux(t)
		zustand.aendern(t, db)
		pfade := seitenPfade(t, db)
		for _, r := range rollen {
			cookies := loginCookies(t, mux, r.rolle, r.kennwort)
			// A failed login redirects too: without this the pages prove nothing.
			if w := getMitCookies(t, mux, "/berechnungslogik", cookies); w.Code != http.StatusOK {
				t.Fatalf("%s is not logged in: %d", r.rolle, w.Code)
			}
			for _, p := range pfade {
				w := getMitCookies(t, mux, p, cookies)
				if w.Code >= http.StatusInternalServerError {
					t.Errorf("%s %s %s: %d %s", zustand.name, r.rolle, p, w.Code, w.Body.String())
				}
				body := wechselnd.ReplaceAllString(w.Body.String(), "")
				hash := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))[:16]
				if err := os.WriteFile(filepath.Join(dir, "pages", hash), []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
				fmt.Fprintf(&requests, "%s %s %s %d %s\n", zustand.name, r.rolle, p, w.Code, hash)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "requests"), []byte(requests.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

// seitenZustaende are the states of the demo data the pages are rendered for.
// Each one fails if it changes nothing.
var seitenZustaende = []struct {
	name    string
	aendern func(t *testing.T, db *sql.DB)
}{
	{"demo", func(*testing.T, *sql.DB) {}},
	{"eigennutzung1", seitenSQL(`UPDATE apartments SET status = 'eigennutzung' WHERE id = 1`)},
	{"eigennutzung2", seitenSQL(`UPDATE apartments SET status = 'eigennutzung' WHERE id = 2`)},
	{"ohne-mietverhaeltnisse", seitenSQL(`DELETE FROM mietverhaeltnisse`)},
	{"luecken", func(t *testing.T, db *sql.DB) {
		seitenOhneFixkosten(t, db, func(monat string) bool { return monat[5:7] == "03" || monat >= "2026-09-01" })
	}},
	{"ohne-fixkosten", func(t *testing.T, db *sql.DB) {
		seitenOhneFixkosten(t, db, func(string) bool { return true })
	}},
	{"nur-sonderkosten", func(t *testing.T, db *sql.DB) {
		seitenOhneFixkosten(t, db, func(string) bool { return true })
		perioden, err := store.AllPeriods(db)
		if err != nil || len(perioden) == 0 {
			t.Fatal("no Ablesungen to delete", err)
		}
		for _, p := range perioden {
			if err := store.DeletePeriod(db, p.ID); err != nil {
				t.Fatal(err)
			}
		}
	}},
}

func seitenSQL(anweisung string) func(*testing.T, *sql.DB) {
	return func(t *testing.T, db *sql.DB) {
		res, err := db.Exec(anweisung)
		if err != nil {
			t.Fatal(anweisung, err)
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			t.Fatal("changes nothing: ", anweisung, err)
		}
	}
}

func seitenOhneFixkosten(t *testing.T, db *sql.DB, weg func(monat string) bool) {
	t.Helper()
	eingaben, err := store.AllFixkostenEingaben(db)
	if err != nil {
		t.Fatal(err)
	}
	var geloescht int
	for _, e := range eingaben {
		if weg(e.Monat) {
			if err := store.DeleteFixkostenEingabe(db, e.ID); err != nil {
				t.Fatal(err)
			}
			geloescht++
		}
	}
	if geloescht == 0 {
		t.Fatal("no Fixkosteneingabe to delete")
	}
}

// seitenPfade are the requests of one state: every GET route of the table, with
// every entry for "{id}" and the parameters that change what a page shows.
func seitenPfade(t *testing.T, db *sql.DB) []string {
	t.Helper()
	perioden, err := store.AllPeriods(db)
	if err != nil {
		t.Fatal(err)
	}
	eingaben, err := store.AllFixkostenEingaben(db)
	if err != nil {
		t.Fatal(err)
	}
	mietverhaeltnisse, err := store.Mietverhaeltnisse(db)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string][]int64{}
	for _, p := range perioden {
		ids["/ablesungen/"] = append(ids["/ablesungen/"], p.ID)
	}
	for _, e := range eingaben {
		ids["/fixkosten/"] = append(ids["/fixkosten/"], e.ID)
	}
	wahl := map[int64][]string{1: {"", "alles"}, 2: {"", "alles"}}
	for _, m := range mietverhaeltnisse {
		wahl[m.ApartmentID] = append(wahl[m.ApartmentID], strconv.FormatInt(m.ID, 10))
	}

	parameter := map[string][]string{
		"/ablesungen": {"?gespeichert=1"},
		"/fixkosten":  {"?imported=2", "?geloescht=2025-01-01"},
	}
	for jahr := 2023; jahr <= 2026; jahr++ {
		j := strconv.Itoa(jahr)
		parameter["/sonderkosten"] = append(parameter["/sonderkosten"], "?jahr="+j)
		parameter["/abrechnung"] = append(parameter["/abrechnung"], "?art=steuer&jahr="+j)
		for _, w := range []int64{1, 2} {
			q := fmt.Sprintf("?wohnung=%d&jahr=%s", w, j)
			parameter["/abrechnung"] = append(parameter["/abrechnung"], q, q+"&teil=1&von=1&bis=6")
			for _, m := range wahl[w][2:] {
				parameter["/abrechnung"] = append(parameter["/abrechnung"], q+"&mietverhaeltnis="+m)
			}
		}
		for monat := 0; monat <= 12; monat++ {
			q := "?jahr=" + j
			if monat > 0 {
				q += fmt.Sprintf("&bis=%s-%02d-01", j, monat)
			}
			for i := range max(len(wahl[1]), len(wahl[2])) {
				parameter["/dashboard"] = append(parameter["/dashboard"], q+"&kartenwahl1="+wahl[1][i%len(wahl[1])]+"&kartenwahl2="+wahl[2][i%len(wahl[2])])
			}
		}
	}
	parameter["/sonderkosten"] = append(parameter["/sonderkosten"], "?jahr=alle")

	var pfade []string
	for _, r := range testRouten(NewZugang(festeRolle{}, matrixAus{})) {
		// The update check asks GitHub.
		if r.Methode != http.MethodGet || r.Pfad == "/update-check" {
			continue
		}
		sammlung, rest, mitID := strings.Cut(r.Pfad, "{id}")
		if !mitID {
			pfade = append(pfade, r.Pfad)
			for _, q := range parameter[r.Pfad] {
				pfade = append(pfade, r.Pfad+q)
			}
			continue
		}
		if sammlung != "/ablesungen/" && sammlung != "/fixkosten/" {
			t.Fatalf("%s: seitenPfade knows no entries for it", r.Pfad)
		}
		for _, id := range ids[sammlung] {
			pfade = append(pfade, sammlung+strconv.FormatInt(id, 10)+rest)
		}
	}
	return pfade
}
