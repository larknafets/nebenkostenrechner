package web

import (
	"cmp"
	"database/sql"
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #625: a form whose entry has changed meanwhile saves nothing.

func mussVeraltet(t *testing.T, name string, code int, body string) {
	t.Helper()
	if code != http.StatusBadRequest || !strings.Contains(body, veraltetText) {
		t.Errorf("%s: %d %q, want 400 %q", name, code, body, veraltetText)
	}
}

// pruefeVeraltet posts the form as rendered (unchanged saves), then again
// after a second save of the same form changed one value, and without marker.
func pruefeVeraltet(t *testing.T, mux *http.ServeMux, c []*http.Cookie, pfad string, laden func() url.Values, feld, neu string) {
	t.Helper()
	erstes := laden()
	if erstes.Get("stand") == "" {
		t.Fatal("Formular ohne Stand")
	}
	if w := postRoh(mux, c, pfad, erstes); w.Code != http.StatusFound {
		t.Fatalf("unverändert speichern: %d %s", w.Code, w.Body.String())
	}
	// Saving without a change makes no other form stale.
	if w := postRoh(mux, c, pfad, erstes); w.Code != http.StatusFound {
		t.Fatalf("zweimal unverändert: %d %s", w.Code, w.Body.String())
	}
	anderes := laden()
	anderes.Set(feld, neu)
	if w := postRoh(mux, c, pfad, anderes); w.Code != http.StatusFound {
		t.Fatalf("ändern: %d %s", w.Code, w.Body.String())
	}
	danach := laden()
	w := postRoh(mux, c, pfad, erstes)
	mussVeraltet(t, "altes Formular", w.Code, w.Body.String())
	ohne := laden()
	ohne.Del("stand")
	w = postRoh(mux, c, pfad, ohne)
	mussVeraltet(t, "ohne Stand", w.Code, w.Body.String())
	if got := laden(); got.Encode() != danach.Encode() {
		t.Errorf("abgelehnt, aber geändert:\n%s\n%s", danach.Encode(), got.Encode())
	}
}

func TestVeraltet_Fixkosten(t *testing.T) {
	mux, db, c := vermieterDemo(t)
	id := neuesteFixkostenID(t, db)
	laden := func() url.Values {
		return formularWerte(t, seite(t, mux, c, "/fixkosten/"+id+"/bearbeiten"), `class="panel" data-fehler-overlay autocomplete="off">`)
	}
	form := laden()
	form.Set("miete_1", "0")
	if w := postRoh(mux, c, "/fixkosten/"+id, form); w.Code != http.StatusFound {
		t.Fatalf("vervollständigen: %d %s", w.Code, w.Body.String())
	}
	pruefeVeraltet(t, mux, c, "/fixkosten/"+id, laden, "strompreis", "0.4444")

	// Any writer counts, here the store as a CSV import or migration uses it.
	alt := laden()
	if _, err := db.Exec(`UPDATE fixkosten_personen SET personen = personen + 1 WHERE fixkosten_eingabe_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	w := postRoh(mux, c, "/fixkosten/"+id, alt)
	mussVeraltet(t, "anderer Schreiber", w.Code, w.Body.String())
}

func TestVeraltet_Ablesung(t *testing.T) {
	mux, db := sonderkostenMux(t)
	c := loginCookies(t, mux, "vermieter", "geheim")
	id := wallboxAblesungen(t, db, nil, nil, false)
	pfad := fmt.Sprintf("/ablesungen/%d", id)
	laden := func() url.Values {
		return formularWerte(t, seite(t, mux, c, pfad+"/bearbeiten"), `class="panel" data-fehler-overlay autocomplete="off">`)
	}
	pruefeVeraltet(t, mux, c, pfad, laden, "strom_gesamt", "111")
}

func TestVeraltet_Stammdaten(t *testing.T) {
	mux, db := sonderkostenMux(t)
	c := loginCookies(t, mux, "vermieter", "geheim")
	laden := func() url.Values {
		return formularWerte(t, seite(t, mux, c, "/stammdaten"), `stammdaten-form" data-fehler-overlay autocomplete="off">`)
	}
	pruefeVeraltet(t, mux, c, "/stammdaten", laden, "vermieter_name", "Neu")

	// A revoked permission is not given back by an old form, and moving a
	// Kostenposition counts as a change.
	alt := laden()
	neu := laden()
	if neu.Get("recht_miete") == "" {
		t.Fatal("kein Recht zum Entziehen")
	}
	neu.Del("recht_miete")
	if w := postRoh(mux, c, "/stammdaten", neu); w.Code != http.StatusFound {
		t.Fatalf("Recht entziehen: %d %s", w.Code, w.Body.String())
	}
	entzogen := laden()
	w := postRoh(mux, c, "/stammdaten", alt)
	mussVeraltet(t, "nach Entzug", w.Code, w.Body.String())
	if got := laden(); got.Encode() != entzogen.Encode() {
		t.Error("nach Entzug: abgelehnt, aber geändert")
	}

	alt = laden()
	positionen, err := store.Kostenpositionen(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE kostenpositionen SET sort = sort + 100 WHERE id = ?`, positionen[0].ID); err != nil {
		t.Fatal(err)
	}
	verschoben := laden()
	w = postRoh(mux, c, "/stammdaten", alt)
	mussVeraltet(t, "nach Verschieben", w.Code, w.Body.String())
	if got := laden(); got.Encode() != verschoben.Encode() {
		t.Error("nach Verschieben: abgelehnt, aber geändert")
	}
}

func TestVeraltet_Sonderkosten(t *testing.T) {
	mux, db := sonderkostenMux(t, beispielSonderkosten...)
	c := loginCookies(t, mux, "vermieter", "geheim")
	alle, err := store.AllSonderkosten(db)
	if err != nil {
		t.Fatal(err)
	}
	pfad := "/sonderkosten/" + strconv.FormatInt(alle[0].ID, 10)
	laden := func() url.Values {
		body := seite(t, mux, c, "/sonderkosten?jahr=alle")
		return formularWerte(t, body, `action="`+pfad+`" class="sk-maske" data-fehler-overlay autocomplete="off" hidden>`)
	}
	pruefeVeraltet(t, mux, c, pfad, laden, "betreff", "Anders")
}

// pruefeLoeschenVeraltet posts the delete form of a page rendered before
// aendern changed the data (#685), then without marker: both delete nothing.
// The form of the current page deletes.
func pruefeLoeschenVeraltet(t *testing.T, mux *http.ServeMux, db *sql.DB, c []*http.Cookie, seitenPfad, pfad string, aendern func()) {
	t.Helper()
	laden := func() url.Values {
		return formularWerte(t, seite(t, mux, c, seitenPfad), `action="`+pfad+`"`)
	}
	alt := laden()
	if alt.Get("stand") == "" {
		t.Fatal("Löschformular ohne Stand")
	}
	aendern()
	danach := dbAbzug(t, db)
	w := postRoh(mux, c, pfad, alt)
	mussVeraltet(t, "alte Seite", w.Code, w.Body.String())
	w = postRoh(mux, c, pfad, nil)
	mussVeraltet(t, "ohne Stand", w.Code, w.Body.String())
	if !slices.Equal(dbAbzug(t, db), danach) {
		t.Error("abgelehnt, aber geändert")
	}
	if w := postRoh(mux, c, pfad, laden()); w.Code != http.StatusFound {
		t.Fatalf("aktuelle Seite: %d %s", w.Code, w.Body.String())
	}
}

// The newest id is given out again after a delete: the old page must not
// delete the entry that has it now.
func TestVeraltet_SonderkostenLoeschen(t *testing.T) {
	mux, db := sonderkostenMux(t, beispielSonderkosten...)
	c := loginCookies(t, mux, "vermieter", "geheim")
	alle, err := store.AllSonderkosten(db)
	if err != nil {
		t.Fatal(err)
	}
	juengster := slices.MaxFunc(alle, func(a, b store.Sonderkosten) int { return cmp.Compare(a.ID, b.ID) })
	pfad := "/sonderkosten/" + strconv.FormatInt(juengster.ID, 10) + "/loeschen"
	pruefeLoeschenVeraltet(t, mux, db, c, "/sonderkosten?jahr=alle", pfad, func() {
		if err := store.DeleteSonderkosten(db, juengster.ID); err != nil {
			t.Fatal(err)
		}
		neu := juengster
		neu.Betreff = "Neu angelegt"
		id, err := store.CreateSonderkosten(db, neu)
		if err != nil || id != juengster.ID {
			t.Fatalf("neuer Eintrag: id %d, %v", id, err)
		}
	})
	if nach, _ := store.AllSonderkosten(db); len(nach) != len(alle)-1 {
		t.Errorf("%d Einträge, want %d", len(nach), len(alle)-1)
	}
	if w := postRoh(mux, c, pfad, nil); w.Code != http.StatusNotFound {
		t.Errorf("schon gelöscht: %d, want 404", w.Code)
	}
}

func TestVeraltet_FixkostenLoeschen(t *testing.T) {
	mux, db, c := vermieterDemo(t)
	id := neuesteFixkostenID(t, db)
	pruefeLoeschenVeraltet(t, mux, db, c, "/fixkosten/"+id, "/fixkosten/"+id+"/loeschen", func() {
		if _, err := db.Exec(`UPDATE fixkosten_personen SET personen = personen + 1 WHERE fixkosten_eingabe_id = ?`, id); err != nil {
			t.Fatal(err)
		}
	})
	// Gone already is still "not found".
	if w := postRoh(mux, c, "/fixkosten/"+id+"/loeschen", nil); w.Code != http.StatusNotFound {
		t.Errorf("schon gelöscht: %d, want 404", w.Code)
	}
}

func TestVeraltet_AblesungLoeschen(t *testing.T) {
	mux, db := sonderkostenMux(t)
	c := loginCookies(t, mux, "vermieter", "geheim")
	id := wallboxAblesungen(t, db, nil, nil, false)
	pfad := fmt.Sprintf("/ablesungen/%d", id)
	pruefeLoeschenVeraltet(t, mux, db, c, pfad, pfad+"/loeschen", func() {
		if _, err := db.Exec(`UPDATE meter_readings SET zaehlerstand = zaehlerstand + 1 WHERE period_id = ?`, id); err != nil {
			t.Fatal(err)
		}
	})
	if w := postRoh(mux, c, pfad+"/loeschen", nil); w.Code != http.StatusNotFound {
		t.Errorf("schon gelöscht: %d, want 404", w.Code)
	}
}

// Every writing route of the table refuses a form without marker (#694): a new
// one fails here until it checks the marker or is named as an exception.
func TestVeraltet_Routentabelle(t *testing.T) {
	// Nothing to go stale: login and logout, new entries and the imports, which
	// only add.
	ausnahmen := map[string]bool{
		"/login": true, "/logout": true,
		"/ablesungen": true, "/fixkosten": true, "/sonderkosten": true, "/stammdaten/mietverhaeltnisse": true,
		"/ablesungen/import": true, "/fixkosten/import": true, "/sonderkosten/import": true,
	}
	mux, db, c := vermieterDemo(t)
	perioden, err := store.AllPeriods(db)
	if err != nil {
		t.Fatal(err)
	}
	mietverhaeltnisse, err := store.Mietverhaeltnisse(db)
	if err != nil {
		t.Fatal(err)
	}
	sonderkosten, err := store.AllSonderkosten(db)
	if err != nil {
		t.Fatal(err)
	}
	// An existing entry per "{id}", so that the answer is not "not found".
	ids := map[string]string{
		"/ablesungen/":                   strconv.FormatInt(perioden[0].ID, 10),
		"/fixkosten/":                    neuesteFixkostenID(t, db),
		"/sonderkosten/":                 strconv.FormatInt(sonderkosten[0].ID, 10),
		"/stammdaten/mietverhaeltnisse/": strconv.FormatInt(mietverhaeltnisse[0].ID, 10),
	}
	vorher := dbAbzug(t, db)
	for _, r := range testRouten(NewZugang(festeRolle{}, matrixAus{})) {
		if r.Methode == http.MethodGet {
			continue
		}
		if ausnahmen[r.Pfad] {
			delete(ausnahmen, r.Pfad)
			continue
		}
		pfad := r.Pfad
		if sammlung, rest, ok := strings.Cut(pfad, "{id}"); ok {
			id, da := ids[sammlung]
			if !da {
				t.Errorf("%s: kein Eintrag zum Prüfen", r.Pfad)
				continue
			}
			pfad = sammlung + id + rest
		}
		w := postRoh(mux, c, pfad, nil)
		mussVeraltet(t, r.Pfad, w.Code, w.Body.String())
	}
	if !slices.Equal(dbAbzug(t, db), vorher) {
		t.Error("abgelehnt, aber geändert")
	}
	for pfad := range ausnahmen {
		t.Errorf("Ausnahme %s ist keine Route", pfad)
	}
}

// The tenant's completion form, after the Vermieter has completed the
// Teilstand: the same message, not 403 or the login.
func TestVeraltet_TeilstandInzwischenVervollstaendigt(t *testing.T) {
	mux, db := sonderkostenMux(t)
	mietet(t, db, 1)
	v := loginCookies(t, mux, "vermieter", "geheim")
	m := loginCookies(t, mux, "mieter_wohnung1", "mieter")
	voll := seedPeriodInputAt("2026-10-01")
	if _, err := createPeriod(db, voll); err != nil {
		t.Fatal(err)
	}
	teil := seedPeriodInputAt("2026-11-01")
	delete(teil.Readings, "strom_gesamt")
	id, err := createPeriod(db, teil)
	if err != nil {
		t.Fatal(err)
	}
	pfad := fmt.Sprintf("/ablesungen/%d", id)
	alt := formularWerte(t, seite(t, mux, m, pfad+"/bearbeiten"), `class="panel" data-fehler-overlay autocomplete="off">`)
	fertig := formularWerte(t, seite(t, mux, v, pfad+"/bearbeiten"), `class="panel" data-fehler-overlay autocomplete="off">`)
	fertig.Set("strom_gesamt", "5")
	if w := postRoh(mux, v, pfad, fertig); w.Code != http.StatusFound {
		t.Fatalf("vervollständigen: %d %s", w.Code, w.Body.String())
	}
	gespeichert, err := store.GetPeriodDetails(db, id)
	if err != nil {
		t.Fatal(err)
	}
	w := postRoh(mux, m, pfad, alt)
	mussVeraltet(t, "Mieter", w.Code, w.Body.String())
	if got := antwortVon(postRoh(mux, nil, pfad, alt)); got != anmeldeRedirect {
		t.Errorf("ohne Anmeldung: antwort %s, want %s", got, anmeldeRedirect)
	}
	if got, err := store.GetPeriodDetails(db, id); err != nil || !maps.Equal(got.Readings, gespeichert.Readings) {
		t.Errorf("abgelehnt, aber geändert: %v %v", got.Readings, err)
	}
}

func TestAblesung_UnendlicherZaehlerstandAbgelehnt(t *testing.T) {
	for _, wert := range []string{"Inf", "-Inf", "NaN"} {
		mux, db := sonderkostenMux(t)
		c := loginCookies(t, mux, "vermieter", "geheim")
		form := vollesFormular()
		form.Set("strom_gesamt", wert)
		w := postRoh(mux, c, "/ablesungen", form)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Zählerstand") {
			t.Errorf("%s erfassen: %d %q, want 400", wert, w.Code, w.Body.String())
		}
		id, err := createPeriod(db, seedPeriodInputAt("2026-10-01"))
		if err != nil {
			t.Fatal(err)
		}
		pfad := fmt.Sprintf("/ablesungen/%d", id)
		korrektur := formularWerte(t, seite(t, mux, c, pfad+"/bearbeiten"), `class="panel" data-fehler-overlay autocomplete="off">`)
		korrektur.Set("strom_gesamt", wert)
		w = postRoh(mux, c, pfad, korrektur)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Zählerstand") {
			t.Errorf("%s korrigieren: %d %q, want 400", wert, w.Code, w.Body.String())
		}
		if alle, err := store.AllPeriods(db); err != nil || len(alle) != 1 {
			t.Errorf("%s: %d Ablesungen, want 1 (%v)", wert, len(alle), err)
		}
		if got, err := store.GetPeriodDetails(db, id); err != nil || got.Readings["strom_gesamt"] != 0 {
			t.Errorf("%s: strom_gesamt = %v, want 0 (%v)", wert, got.Readings["strom_gesamt"], err)
		}
	}
}

// An infinite value stored before #625 keeps its entry correctable.
func TestVeraltet_GespeicherterUnendlicherStandBleibtKorrigierbar(t *testing.T) {
	mux, db := sonderkostenMux(t)
	c := loginCookies(t, mux, "vermieter", "geheim")
	id, err := createPeriod(db, seedPeriodInputAt("2026-10-01"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE meter_readings SET zaehlerstand = ? WHERE period_id = ?`, math.Inf(1), id); err != nil {
		t.Fatal(err)
	}
	pfad := fmt.Sprintf("/ablesungen/%d", id)
	form := formularWerte(t, seite(t, mux, c, pfad+"/bearbeiten"), `class="panel" data-fehler-overlay autocomplete="off">`)
	for _, key := range store.MeterKeys {
		form.Set(key, "1")
	}
	if w := postRoh(mux, c, pfad, form); w.Code != http.StatusFound {
		t.Fatalf("korrigieren: %d %s", w.Code, w.Body.String())
	}
}

// postRoh posts exactly the given form, without postPfad's marker.
func postRoh(mux *http.ServeMux, cookies []*http.Cookie, pfad string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, pfad, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	attachCookies(req, cookies)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

// A stored infinite value on a meter the tenant may not write does not stop
// them from saving.
func TestVeraltet_FremderUnendlicherStandSperrtNicht(t *testing.T) {
	db := openTestDB(t)
	in := seedPeriodInputAt("2026-11-01")
	delete(in.Readings, "wasser_gesamt")
	in.Readings["waerme_wohnung2"] = math.Inf(1)
	id, err := store.CreatePeriod(db, in)
	if err != nil {
		t.Fatal(err)
	}
	form := mitStand(t, db, store.EintragAblesung, id, teilFormular(map[string]string{"wasser_gesamt": "1"}))
	req := httptest.NewRequest(http.MethodPost, "/ablesungen/"+strconv.FormatInt(id, 10), strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("id", strconv.FormatInt(id, 10))
	w := httptest.NewRecorder()
	handleUpdateAblesung(mieterZugang(1))(w, requestWithDB(req, db))
	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, body %s", w.Code, w.Body.String())
	}
}

// A refused upload is not read: it would be spooled to disk.
func TestVeraltet_AblehnungLiestKeinenUpload(t *testing.T) {
	mux, db := sonderkostenMux(t)
	id, err := createPeriod(db, seedPeriodInputAt("2026-10-01"))
	if err != nil {
		t.Fatal(err)
	}
	m := loginCookies(t, mux, "mieter_wohnung1", "mieter")
	for name, cookies := range map[string][]*http.Cookie{"Mieter": m, "nicht angemeldet": nil} {
		body := strings.NewReader("--x\r\nContent-Disposition: form-data; name=\"stand\"\r\n\r\n1\r\n--x--\r\n")
		groesse := body.Len()
		req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/ablesungen/%d", id), body)
		req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
		attachCookies(req, cookies)
		mux.ServeHTTP(httptest.NewRecorder(), req)
		if body.Len() != groesse {
			t.Errorf("%s: Upload gelesen", name)
		}
	}
}
