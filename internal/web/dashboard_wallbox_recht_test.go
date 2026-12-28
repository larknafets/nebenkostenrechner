package web

import (
	"database/sql"
	"net/http"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// dashboard_wallbox_recht_test.go covers what a viewer with only the right
// "Wallboxen" reads on the Dashboard (#609).

const (
	nichtsFreigegeben         = "noch nichts freigegeben"
	hinweisKeineOhneZuordnung = "Keine Wallbox-Kosten ohne Zuordnung."
	karteWallboxen            = "<strong>Wallboxen</strong>"
	monateWallboxen           = `data-wohnung="wallbox"`
)

// dashboardNurMit returns a function that opens the Dashboard over db as rolle
// with exactly these rights saved, query such as "?jahr=2026".
func dashboardNurMit(t *testing.T, db *sql.DB, rolle store.Rolle, rechte ...store.Recht) func(query string) string {
	t.Helper()
	t.Setenv("VERMIETER_PASSWORD", "geheim")
	t.Setenv("MIETER_WOHNUNG1_PASSWORD", "mieter")
	mux := NewMux(db, openTestDB(t), "", "")
	for _, info := range store.Rechte {
		setzeRecht(t, db, rolle, info.Recht, false)
	}
	for _, r := range rechte {
		setzeRecht(t, db, rolle, r, true)
	}
	var cookies []*http.Cookie
	if rolle == store.RolleMieter {
		cookies = loginCookies(t, mux, "mieter_wohnung1", "mieter")
	}
	return func(query string) string {
		t.Helper()
		w := getMitCookies(t, mux, "/dashboard"+query, cookies)
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", w.Code)
		}
		return w.Body.String()
	}
}

var wallboxRollen = []struct {
	name  string
	rolle store.Rolle
}{
	{"nicht angemeldet", store.RolleNichtAngemeldet},
	{"mieter", store.RolleMieter},
}

func TestDashboard_NurRechtWallboxenOhneKostenOhneZuordnung(t *testing.T) {
	for _, r := range wallboxRollen {
		t.Run(r.name, func(t *testing.T) {
			db := openTestDB(t)
			w2 := 15.0
			wallboxAblesungen(t, db, nil, &w2, false)
			body := dashboardNurMit(t, db, r.rolle, store.RechtWallboxen)("")
			mustContain(t, body, hinweisKeineOhneZuordnung)
			mustNotContain(t, body, nichtsFreigegeben, karteWallboxen, monateWallboxen)
		})
	}
}

// Without any right that shows something on the Dashboard the hint stays, also
// with rights that have no card there.
func TestDashboard_OhneDashboardRechtBleibtHinweis(t *testing.T) {
	ohneKarte := []store.Recht{
		store.RechtMiete, store.RechtSonderkostenJahreskarte, store.RechtEinmalzahlung,
		store.RechtAblesungenAnsehen, store.RechtFixkostenAnsehen,
		store.RechtSonderkostenAnsehen, store.RechtSonderkostenErfassen, store.RechtStammdatenAnsehen,
	}
	for _, r := range wallboxRollen {
		for _, c := range []struct {
			name   string
			rechte []store.Recht
		}{{"kein Recht", nil}, {"nur Rechte ohne Karte", ohneKarte}} {
			t.Run(r.name+" "+c.name, func(t *testing.T) {
				db := openTestDB(t)
				w2 := 15.0
				wallboxAblesungen(t, db, nil, &w2, false)
				body := dashboardNurMit(t, db, r.rolle, c.rechte...)("")
				mustContain(t, body, nichtsFreigegeben)
				mustNotContain(t, body, hinweisKeineOhneZuordnung)
			})
		}
	}
}

// An empty database has its own text, neither of the two hints.
func TestDashboard_NurRechtWallboxenLeereDatenbank(t *testing.T) {
	for _, r := range wallboxRollen {
		t.Run(r.name, func(t *testing.T) {
			body := dashboardNurMit(t, openTestDB(t), r.rolle, store.RechtWallboxen)("")
			mustContain(t, body, "Noch keine Ablesung oder Fixkosteneingabe erfasst.")
			mustNotContain(t, body, nichtsFreigegeben, hinweisKeineOhneZuordnung)
		})
	}
}

// Costs without a Zuordnung only in another year than the selected one: no
// card, but the Monatsübersicht has them, so no hint.
func TestDashboard_NurRechtWallboxenKostenInAnderemJahr(t *testing.T) {
	for _, r := range wallboxRollen {
		t.Run(r.name, func(t *testing.T) {
			db := openTestDB(t)
			w2 := 15.0
			wallboxAblesungen(t, db, nil, &w2, false)
			wallboxMonat(t, db, 2, &w2, store.WallboxJeWohnung)
			wallboxMonat(t, db, 3, &w2, store.WallboxGetrennt) // January 2027
			zeige := dashboardNurMit(t, db, r.rolle, store.RechtWallboxen)

			body := zeige("?jahr=2026")
			mustContain(t, body, "Jahressummen 2026", monateWallboxen)
			mustNotContain(t, body, karteWallboxen, nichtsFreigegeben, hinweisKeineOhneZuordnung)

			body = zeige("?jahr=2027")
			mustContain(t, body, "Jahressummen 2027", karteWallboxen, monateWallboxen)
			mustNotContain(t, body, nichtsFreigegeben, hinweisKeineOhneZuordnung)
		})
	}
}

func TestDashboard_NurRechtWallboxenZurueckZugeordnet(t *testing.T) {
	db := openTestDB(t)
	w2 := 15.0
	wallboxAblesungen(t, db, nil, &w2, false)
	wallboxMonat(t, db, 2, &w2, store.WallboxGetrennt)
	zeige := dashboardNurMit(t, db, store.RolleNichtAngemeldet, store.RechtWallboxen)
	mustContain(t, zeige(""), karteWallboxen, monateWallboxen)

	eingaben, err := store.AllFixkostenEingabenDetails(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range eingaben {
		if e.Monat != "2026-12-01" {
			continue
		}
		in := fixkostenMitPreisen(e.Monat)
		in.WallboxZuordnung = store.WallboxJeWohnung
		if err := store.UpdateFixkostenEingabe(db, e.ID, in); err != nil {
			t.Fatal(err)
		}
	}
	body := zeige("")
	mustContain(t, body, hinweisKeineOhneZuordnung)
	mustNotContain(t, body, karteWallboxen, monateWallboxen, nichtsFreigegeben)
}

func TestDashboard_NurRechtWallboxenFehlenderWertZeigtKarte(t *testing.T) {
	for _, r := range wallboxRollen {
		t.Run(r.name, func(t *testing.T) {
			db := openTestDB(t)
			wallboxAblesungen(t, db, nil, nil, false)
			body := dashboardNurMit(t, db, r.rolle, store.RechtWallboxen)("")
			mustContain(t, body, karteWallboxen, monateWallboxen)
			mustNotContain(t, body, nichtsFreigegeben, hinweisKeineOhneZuordnung)
		})
	}
}

// "Ablesung anlegen" shows the button "Neue Ablesung", so it is not true that
// nothing is set; the Wallbox hint needs the right "Wallboxen".
func TestDashboard_NurRechtAblesungAnlegenKeinHinweis(t *testing.T) {
	for _, r := range wallboxRollen {
		t.Run(r.name, func(t *testing.T) {
			db := openTestDB(t)
			w2 := 15.0
			wallboxAblesungen(t, db, nil, &w2, false)
			body := dashboardNurMit(t, db, r.rolle, store.RechtAblesungAnlegen)("")
			mustContain(t, body, "Neue Ablesung")
			mustNotContain(t, body, nichtsFreigegeben, hinweisKeineOhneZuordnung)
		})
	}
}
