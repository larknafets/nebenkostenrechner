package web

import (
	"database/sql"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Trennzeilen of the Monatsübersicht (#678), read from the dashboard page.

// A Trennzeile carries no data-modus, so it shows in every tab: the pattern
// matches the bare element only.
var reTrennzeilenFolge = regexp.MustCompile(`<summary class="verlauf-year-row"><span>(Jahr \d+)|<span class="month-label">([^<]+)</span>|<div class="verlauf-trennzeile">([^<]*)</div>`)

const trennzeileTag = `<div class="verlauf-trennzeile">`

// trennzeilenFolge are the years, months and Trennzeilen of one apartment's
// Monatsübersicht in the order of the page.
func trennzeilenFolge(t *testing.T, body, wohnung string) []string {
	t.Helper()
	_, teil, ok := strings.Cut(body, `<div class="wohnung-panel" data-wohnung="`+wohnung+`">`)
	if !ok {
		t.Fatalf("keine Monatsübersicht für Wohnung %s", wohnung)
	}
	teil, _, _ = strings.Cut(teil, `<div class="wohnung-panel"`)
	var out []string
	for _, m := range reTrennzeilenFolge.FindAllStringSubmatch(teil, -1) {
		out = append(out, m[1]+m[2]+m[3])
	}
	return out
}

func trennzeilenPruefen(t *testing.T, body, wohnung string, want ...string) {
	t.Helper()
	if got := trennzeilenFolge(t, body, wohnung); !slices.Equal(got, want) {
		t.Errorf("Wohnung %s:\n got %q\nwant %q", wohnung, got, want)
	}
}

// trennzeilenVormieter gives Wohnung 1 two former tenancies, one after the
// other.
func trennzeilenVormieter(t *testing.T, db *sql.DB, wechsel, auszug string) {
	t.Helper()
	for _, m := range []store.Mietverhaeltnis{
		{ApartmentID: 1, Name: "Anton Alt", Einzug: "2024-10-01", Auszug: trennzeileMonatDavor(t, wechsel)},
		{ApartmentID: 1, Name: "Berta Bald", Einzug: wechsel, Auszug: auszug},
	} {
		if _, err := store.SaveMietverhaeltnis(db, m); err != nil {
			t.Fatalf("SaveMietverhaeltnis %s: %v", m.Name, err)
		}
	}
}

func trennzeileMonatDavor(t *testing.T, monat string) string {
	t.Helper()
	m, err := time.Parse("2006-01-02", monat)
	if err != nil {
		t.Fatal(err)
	}
	return m.AddDate(0, -1, 0).Format("2006-01-02")
}

func TestTrennzeile_AuszugEinzugUndMieterwechsel(t *testing.T) {
	mux, db := wechselDB(t)
	// Without a Mietverhaeltnis Wohnung 1 has no Trennzeile.
	trennzeilenPruefen(t, seite(t, mux, nil, "/dashboard"), "1",
		"Jahr 2025", "Apr 2025", "Mär 2025", "Feb 2025", "Jan 2025",
		"Jahr 2024", "Dez 2024", "Nov 2024", "Okt 2024")

	trennzeilenVormieter(t, db, "2025-01-01", "2025-02-01")
	body := seite(t, mux, nil, "/dashboard")
	// The change at the turn of the year is in the block of the newer year.
	trennzeilenPruefen(t, body, "1",
		"Jahr 2025", "Apr 2025", "Mär 2025", "Auszug Berta Bald", "Feb 2025", "Jan 2025",
		"Mieterwechsel: Anton Alt → Berta Bald",
		"Jahr 2024", "Dez 2024", "Nov 2024", "Okt 2024")
	trennzeilenPruefen(t, body, "2",
		"Jahr 2025", "Apr 2025", "Mär 2025", "Einzug Nora Neu", "Feb 2025", "Auszug Viktoria Vorzeit", "Jan 2025",
		"Jahr 2024", "Dez 2024", "Nov 2024", "Okt 2024")

	// None in the house-wide overviews: all four are in the two apartments.
	if n := strings.Count(body, `<div class="wohnung-panel"`); n <= 2 {
		t.Fatalf("%d Monatsübersichten, keine hausweite", n)
	}
	if n := strings.Count(body, trennzeileTag); n != 4 {
		t.Errorf("%d Trennzeilen on the page, want 4", n)
	}
}

// A month without data is not listed: what happened in it stands between its
// listed neighbours, a Mietverhaeltnis of that month only included.
func TestTrennzeile_UeberNichtGelisteteMonate(t *testing.T) {
	mux, db := wechselDB(t)
	trennzeilenVormieter(t, db, wechselLeerstand, wechselLeerstand)
	var eingabe, ablesung int64
	if err := db.QueryRow(`SELECT id FROM fixkosten_eingaben WHERE monat = ?`, wechselLeerstand).Scan(&eingabe); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteFixkostenEingabe(db, eingabe); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT id FROM periods WHERE monat = ?`, wechselLeerstand).Scan(&ablesung); err != nil {
		t.Fatal(err)
	}
	if err := store.DeletePeriod(db, ablesung); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET name = '' WHERE name = 'Viktoria Vorzeit'`); err != nil {
		t.Fatal(err)
	}
	body := seite(t, mux, nil, "/dashboard")
	trennzeilenPruefen(t, body, "1",
		"Jahr 2025", "Apr 2025", "Mär 2025", "Auszug Berta Bald", "Mieterwechsel: Anton Alt → Berta Bald", "Jan 2025",
		"Jahr 2024", "Dez 2024", "Nov 2024", "Okt 2024")
	trennzeilenPruefen(t, body, "2",
		"Jahr 2025", "Apr 2025", "Mär 2025", "Einzug Nora Neu", "Auszug ohne Name", "Jan 2025",
		"Jahr 2024", "Dez 2024", "Nov 2024", "Okt 2024")
}

func TestTrennzeile_NurFuerVermieter(t *testing.T) {
	mux, db, cookies := sichtMux(t)
	trennzeilenVormieter(t, db, "2025-01-01", "2025-02-01")
	namen := []string{"Anton Alt", "Berta Bald", "Viktoria Vorzeit"}
	for _, pfad := range []string{"/dashboard", "/dashboard?jahr=2024", "/dashboard?bis=2025-03-01"} {
		mustContain(t, seite(t, mux, cookies["vermieter"], pfad), append([]string{trennzeileTag}, namen...)...)

		mieter := seite(t, mux, cookies["mieter2"], pfad)
		mustContain(t, mieter, `<span class="month-label">Apr 2025</span>`)
		mustNotContain(t, mieter, append([]string{trennzeileTag}, namen...)...)

		w := getMitCookies(t, mux, pfad, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("%s logged out: %d", pfad, w.Code)
		}
		mustContain(t, w.Body.String(), "Anmelden")
		mustNotContain(t, w.Body.String(), append([]string{trennzeileTag}, namen...)...)
	}
}
