package web

import (
	"database/sql"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

func mvForm(wohnung, name, einzug, auszug string) url.Values {
	return url.Values{"wohnung": {wohnung}, "name": {name}, "anschrift": {"Weg 1\r\n12345 Ort"}, "einzug": {einzug}, "auszug": {auszug}}
}

// mvAnlegen creates a Mietverhältnis through the form of /stammdaten.
func mvAnlegen(t *testing.T, mux *http.ServeMux, c []*http.Cookie, form url.Values) string {
	t.Helper()
	w := postPfad(t, mux, c, "/stammdaten/mietverhaeltnisse", form)
	if w.Code != http.StatusFound {
		t.Fatalf("anlegen %v: %d: %s", form, w.Code, w.Body.String())
	}
	return w.Header().Get("Location")
}

func mvListe(t *testing.T, db *sql.DB) []store.Mietverhaeltnis {
	t.Helper()
	l, err := store.Mietverhaeltnisse(db)
	if err != nil {
		t.Fatalf("Mietverhaeltnisse: %v", err)
	}
	return l
}

func mvUmgebung(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()
	db := openTestDB(t)
	// sichtMux sets its own passwords and logs its viewers in itself.
	if eigenesKennwort() {
		return NewMux(db, openTestDB(t), "", ""), db
	}
	return vermieterMux(t, db, openTestDB(t), "", ""), db
}

// einzugAm lets the Mietverhältnis of the apartment start with monat.
func einzugAm(t *testing.T, db *sql.DB, apartmentID int64, monat string) {
	t.Helper()
	res, err := db.Exec(`UPDATE mietverhaeltnisse SET einzug = ? WHERE apartment_id = ?`, monat, apartmentID)
	if err != nil {
		t.Fatalf("set einzug: %v", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if _, err := db.Exec(`INSERT INTO mietverhaeltnisse (apartment_id, einzug) VALUES (?, ?)`, apartmentID, monat); err != nil {
			t.Fatalf("insert mietverhaeltnis: %v", err)
		}
	}
}

// monatAb is the month n months from today as the month input sends it.
func monatAb(n int) string {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, n, 0).Format("2006-01")
}

// Several Mietverhältnisse per apartment, and after creating one the page asks
// to change the password of that apartment (#655).
func TestMietverhaeltnis_Anlegen(t *testing.T) {
	t.Setenv("MIETER_WOHNUNG2_PASSWORD", "zwei")
	mux, db := mvUmgebung(t)
	mvAnlegen(t, mux, nil, mvForm("2", "Alte Mieterin", "2024-03", "2025-06"))
	ziel := mvAnlegen(t, mux, nil, mvForm("2", "Neue Mieterin", "2025-07", ""))

	l := mvListe(t, db)
	if len(l) != 2 || l[1].Name != "Neue Mieterin" || l[1].Einzug != "2025-07-01" || l[1].Auszug != "" ||
		l[0].Auszug != "2025-06-01" || l[0].Anschrift != "Weg 1\n12345 Ort" || l[0].ApartmentID != 2 {
		t.Fatalf("Mietverhältnisse = %+v", l)
	}

	seiteNeu := seite(t, mux, nil, strings.TrimSuffix(ziel, "#mietverhaeltnisse"))
	mustContain(t, seiteNeu,
		"Kennwort der Mieter:innen von Wohnung 2", "erst ab Juli 2025 weiter",
		"Alte Mieterin, März 2024 bis Juni 2025", "Neue Mieterin, ab Juli 2025",
		"Eine Schlusszahlung wird im letzten Monat des Mietverhältnisses erfasst.",
		"Mietverhältnis löschen?", "können für andere wieder sichtbar werden", "die ganze Vorgeschichte der Wohnung sichtbar")
	mustNotContain(t, seite(t, mux, nil, "/stammdaten"), "Kennwort der Mieter:innen von")

	apartments, err := store.Apartments(db)
	if err != nil {
		t.Fatal(err)
	}
	if a := apartments[1]; a.MieterName != "Neue Mieterin" || a.MieterSeit != "2025-07-01" {
		t.Errorf("Wohnung 2 liest %q seit %q, want the running Mietverhältnis", a.MieterName, a.MieterSeit)
	}
}

func TestMietverhaeltnis_Abgelehnt(t *testing.T) {
	mux, db := mvUmgebung(t)
	mvAnlegen(t, mux, nil, mvForm("2", "Alt", "2024-03", "2025-06"))
	mvAnlegen(t, mux, nil, mvForm("2", "Neu", "2025-09", ""))
	for _, c := range []struct {
		name, einzug, auszug, feld, text string
	}{
		{"ohne Einzugsmonat", "", "", "einzug", "Der Einzugsmonat ist ein Pflichtfeld."},
		{"ungültiger Einzug", "2025-13", "", "einzug", "Ungültiger Einzugsmonat."},
		{"ungültiger Auszug", "2025-07", "bald", "auszug", "Ungültiger Auszugsmonat."},
		{"Auszug vor Einzug", "2025-08", "2025-07", "auszug", "Der Auszugsmonat liegt vor dem Einzugsmonat."},
		{"zweites laufendes", "2026-01", "", "auszug", "Es läuft schon ein Mietverhältnis: Neu, ab September 2025."},
		{"Überschneidung", "2025-06", "2025-08", "einzug", "Überschneidet sich mit einem anderen Mietverhältnis: Alt, März 2024 bis Juni 2025."},
		{"offen über ein späteres hinaus", "2023-01", "2024-03", "einzug", "Überschneidet sich"},
	} {
		w := postPfad(t, mux, nil, "/stammdaten/mietverhaeltnisse", mvForm("2", "X", c.einzug, c.auszug))
		if w.Code != http.StatusBadRequest || w.Header().Get(fehlerFeldHeader) != c.feld || !strings.Contains(w.Body.String(), c.text) {
			t.Errorf("%s: %d, Feld %q: %s", c.name, w.Code, w.Header().Get(fehlerFeldHeader), w.Body.String())
		}
	}
	if w := postPfad(t, mux, nil, "/stammdaten/mietverhaeltnisse", mvForm("9", "X", "2020-01", "")); w.Code != http.StatusBadRequest {
		t.Errorf("unbekannte Wohnung: %d", w.Code)
	}
	if l := mvListe(t, db); len(l) != 2 {
		t.Errorf("Mietverhältnisse = %+v, want the two saved ones", l)
	}
	// Name and address stay optional, the other apartment has its own months.
	mvAnlegen(t, mux, nil, mvForm("1", "", "2025-06", "2025-12"))
}

func TestMietverhaeltnis_AendernUndLoeschen(t *testing.T) {
	mux, db := mvUmgebung(t)
	mvAnlegen(t, mux, nil, mvForm("2", "Alt", "2024-03", "2025-06"))
	mvAnlegen(t, mux, nil, mvForm("2", "Neu", "2025-07", ""))
	id := mvListe(t, db)[0].ID
	pfad := "/stammdaten/mietverhaeltnisse/" + strconv.FormatInt(id, 10)

	// Its own months are no overlap, the apartment cannot be changed.
	form := mvForm("1", "Berichtigt", "2024-04", "2025-06")
	form = mitSeitenStand(t, mux, nil, pfad, form)
	if w := postPfad(t, mux, nil, pfad, form); w.Code != http.StatusFound {
		t.Fatalf("ändern: %d: %s", w.Code, w.Body.String())
	}
	if m := mvListe(t, db)[0]; m.Name != "Berichtigt" || m.Einzug != "2024-04-01" || m.ApartmentID != 2 {
		t.Fatalf("geändert = %+v", m)
	}
	// The same form again is stale (#625).
	if w := postPfad(t, mux, nil, pfad, form); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), veraltetText) {
		t.Errorf("veraltet: %d: %s", w.Code, w.Body.String())
	}
	if w := postPfad(t, mux, nil, pfad, mvForm("2", "Neu", "2024-04", "2025-07")); w.Code != http.StatusBadRequest {
		t.Errorf("Überschneidung beim Ändern: %d", w.Code)
	}

	if w := postPfad(t, mux, nil, pfad+"/loeschen", nil); w.Code != http.StatusFound {
		t.Fatalf("löschen: %d: %s", w.Code, w.Body.String())
	}
	if l := mvListe(t, db); len(l) != 1 || l[0].Name != "Neu" {
		t.Errorf("nach dem Löschen = %+v", l)
	}
	if w := postPfad(t, mux, nil, pfad+"/loeschen", nil); w.Code != http.StatusNotFound {
		t.Errorf("zweimal löschen: %d", w.Code)
	}
}

// "Eigennutzung" is refused while a Mietverhältnis runs, and no running one
// is saved for an apartment in Eigennutzung.
func TestMietverhaeltnis_Eigennutzung(t *testing.T) {
	mux, db := mvUmgebung(t)
	mvAnlegen(t, mux, nil, mvForm("2", "Neu", "2025-07", ""))
	mv := mvListe(t, db)[0]
	pfad := "/stammdaten/mietverhaeltnisse/" + strconv.FormatInt(mv.ID, 10)
	eigennutzung := func() (int, string) {
		t.Helper()
		form := formularWerte(t, seite(t, mux, nil, "/stammdaten"), `stammdaten-form" data-fehler-overlay autocomplete="off">`)
		for _, f := range []string{"qm_1", "qm_2"} {
			form.Set(f, "50")
		}
		form.Set("status_2", "eigennutzung")
		w := postPfad(t, mux, nil, "/stammdaten", form)
		return w.Code, w.Body.String()
	}
	beenden := func(auszug string) {
		t.Helper()
		if w := postPfad(t, mux, nil, pfad, mvForm("2", "Neu", "2025-07", auszug)); w.Code != http.StatusFound {
			t.Fatalf("Auszug %s: %d: %s", auszug, w.Code, w.Body.String())
		}
	}

	for _, auszug := range []string{"", monatAb(0)} {
		beenden(auszug)
		code, text := eigennutzung()
		if code != http.StatusBadRequest || !strings.Contains(text, "Auszugsmonat") {
			t.Errorf("Auszug %q: %d: %s", auszug, code, text)
		}
	}
	beenden(monatAb(-1))
	if code, text := eigennutzung(); code != http.StatusFound {
		t.Fatalf("nach dem Auszug: %d: %s", code, text)
	}

	w := postPfad(t, mux, nil, pfad, mvForm("2", "Neu", "2025-07", ""))
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Die Wohnung steht auf Eigennutzung.") {
		t.Errorf("laufend bei Eigennutzung: %d: %s", w.Code, w.Body.String())
	}
	// A former one is entered also with Eigennutzung.
	mvAnlegen(t, mux, nil, mvForm("2", "Früher", "2020-01", "2021-12"))
}

// Only the Vermieter sees the Mietverhältnisse, the routes are gated by the
// route table (TestRouten_Verdrahtung).
func TestMietverhaeltnis_NurVermieter(t *testing.T) {
	mux, db, c := vermieterDemo(t)
	for _, zelle := range []store.Zelle{store.ZelleNichtAngemeldet, store.ZelleEigene} {
		setzeZelle(t, db, zelle, store.RechtStammdatenAnsehen, true)
	}
	if !strings.Contains(seite(t, mux, c, "/stammdaten"), "Erika Beispiel") {
		t.Fatal("Vermieter: the demo Mietverhältnis is not listed")
	}
	for name, cookies := range map[string][]*http.Cookie{"nicht angemeldet": nil, "Mieter": loginCookies(t, mux, "mieter_wohnung1", "mieter")} {
		body := seite(t, mux, cookies, "/stammdaten")
		for _, geheim := range []string{"Erika Beispiel", "Max Mustermann", `id="mietverhaeltnisse"`, "Beispielweg"} {
			if strings.Contains(body, geheim) {
				t.Errorf("%s sees %q", name, geheim)
			}
		}
	}
}

// A delete button of an outdated page deletes nothing: the Mietverhältnis
// behind its id may be another one by now, and deleting one changes who sees
// which months.
func TestMietverhaeltnis_LoeschenVeraltet(t *testing.T) {
	mux, db := mvUmgebung(t)
	mvAnlegen(t, mux, nil, mvForm("2", "Alt", "2024-03", "2025-06"))
	pfad := "/stammdaten/mietverhaeltnisse/" + strconv.FormatInt(mvListe(t, db)[0].ID, 10)
	veraltet := mitSeitenStand(t, mux, nil, pfad+"/loeschen", url.Values{})
	if w := postPfad(t, mux, nil, pfad, mvForm("2", "Berichtigt", "2024-04", "2025-06")); w.Code != http.StatusFound {
		t.Fatalf("ändern: %d: %s", w.Code, w.Body.String())
	}
	for name, form := range map[string]url.Values{"veraltet": veraltet, "ohne Stand": {"stand": {""}}} {
		if w := postPfad(t, mux, nil, pfad+"/loeschen", form); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), veraltetText) {
			t.Errorf("%s: %d: %s", name, w.Code, w.Body.String())
		}
	}
	if len(mvListe(t, db)) != 1 {
		t.Fatal("trotz veraltetem Stand gelöscht")
	}
	if w := postPfad(t, mux, nil, pfad+"/loeschen", nil); w.Code != http.StatusFound {
		t.Errorf("aktuell löschen: %d: %s", w.Code, w.Body.String())
	}
}
