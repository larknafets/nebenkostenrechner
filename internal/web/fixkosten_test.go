package web

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
	"github.com/larknafets/nebenkostenrechner/internal/store/storetest"
)

// openStore migrates once per test binary and copies the finished file, see storetest.
var openStore = storetest.Opener(store.Open)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	return openStore(t)
}

func TestParseFixkostenMonat(t *testing.T) {
	got, err := parseFixkostenMonat("2026-09")
	if err != nil {
		t.Fatalf("parseFixkostenMonat: %v", err)
	}
	if got != "2026-09-01" {
		t.Errorf("parseFixkostenMonat(2026-09) = %q, want 2026-09-01", got)
	}

	if _, err := parseFixkostenMonat("not-a-month"); err == nil {
		t.Error("parseFixkostenMonat(not-a-month): want error, got nil")
	}
	if _, err := parseFixkostenMonat(""); err == nil {
		t.Error("parseFixkostenMonat(\"\"): want error, got nil")
	}
}

func TestMonatForInput(t *testing.T) {
	if got := monatForInput("2026-09-01"); got != "2026-09" {
		t.Errorf("monatForInput(2026-09-01) = %q, want 2026-09", got)
	}
	if got := monatForInput("garbage"); got != "" {
		t.Errorf("monatForInput(garbage) = %q, want empty string", got)
	}
}

func TestBuildFixkostenPositionRows(t *testing.T) {
	kostenpositionen := []store.Kostenposition{
		{ID: 1, Key: "grundsteuer", Label: "Grundsteuer"},
		{ID: 10, Key: "strom_grundpreis", Label: "Grundgebühr Strom"},
	}
	values := map[int64]store.FixkostenPositionWert{
		1:  {Logik: store.LogikQM, Typ: store.TypJaehrlich, Wert: 480},
		10: {Logik: store.LogikWohneinheit, Typ: store.TypMonatlich, Wert: 39.90},
	}

	rows, _ := buildFixkostenPositionRows(kostenpositionen, values)

	if len(rows) != 2 {
		t.Fatalf("len(rows) = %d, want 2", len(rows))
	}
	if rows[0].ID != 1 || rows[0].Logik != store.LogikQM || rows[0].Typ != store.TypJaehrlich || rows[0].Wert != 480 {
		t.Errorf("rows[0] = %+v, want id:1 Logik:%s Typ:%s Wert:480", rows[0], store.LogikQM, store.TypJaehrlich)
	}
	if rows[1].ID != 10 || rows[1].Logik != store.LogikWohneinheit || rows[1].Typ != store.TypMonatlich || rows[1].Wert != 39.90 {
		t.Errorf("rows[1] = %+v, want id:10 Logik:%s Typ:%s Wert:39.90", rows[1], store.LogikWohneinheit, store.TypMonatlich)
	}
}

// TestBuildFixkostenPositionRows_OhneVorherigeEingabe covers #105/#108: the
// very first fixed-cost entry ever created has no values, but doesn't fall
// back to an empty Logik/Typ - instead it falls back to
// store.KostenpositionDefaults, the same starting values a freshly created
// Kostenposition year row used to get.
func TestBuildFixkostenPositionRows_OhneVorherigeEingabe(t *testing.T) {
	kostenpositionen := []store.Kostenposition{
		{ID: 1, Key: "grundsteuer", Label: "Grundsteuer"},
		{ID: 13, Key: "internet", Label: "Grundgebühr Internet"},
	}

	rows, _ := buildFixkostenPositionRows(kostenpositionen, nil)

	if len(rows) != 2 {
		t.Fatalf("len(rows) = %d, want 2", len(rows))
	}
	if rows[0].Logik != store.LogikQM || rows[0].Typ != store.TypJaehrlich || rows[0].Wert != 0 {
		t.Errorf("Grundsteuer ohne Vorwert = %+v, want Logik:%s Typ:%s Wert:0 (aus KostenpositionDefaults)", rows[0], store.LogikQM, store.TypJaehrlich)
	}
	if rows[1].Logik != store.LogikWohneinheit || rows[1].Typ != store.TypMonatlich || rows[1].Wert != 0 {
		t.Errorf("Internet ohne Vorwert = %+v, want Logik:%s Typ:%s Wert:0 (aus KostenpositionDefaults)", rows[1], store.LogikWohneinheit, store.TypMonatlich)
	}
}

// TestStammdaten_FlagsAnzeigenUndSpeichern verifies the /stammdaten flags
// (Issue #163): the page lists every Kostenposition with its current
// Umlagefähig state plus the Strom flag, and the POST handler saves
// them - an unchecked checkbox is absent from the form and means "No".
func TestStammdaten_FlagsAnzeigenUndSpeichern(t *testing.T) {
	db := openTestDB(t)
	a := newZugang("", nil)

	req := httptest.NewRequest(http.MethodGet, "/stammdaten", nil)
	w := httptest.NewRecorder()
	handleStammdatenForm(a)(w, requestWithDB(req, db))
	if w.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", w.Code, http.StatusOK)
	}
	body := w.Body.String()
	for _, want := range []string{"Streaming-Dienste", "Grundgebühr Strom", "Stromverbrauch weiterberechnen", `name="umlagefaehig_10" value="1" checked`} {
		if !strings.Contains(body, want) {
			t.Errorf("GET /stammdaten body does not contain %q", want)
		}
	}
	if strings.Contains(body, `name="umlagefaehig_15" value="1" checked`) {
		t.Error("Streaming-Dienste is checked by default, want unchecked (Startwert Nein)")
	}

	// Streaming on, everything else (incl. Strom flag) left unchecked.
	form := url.Values{
		"qm_1": {"100"}, "flurstueck_groesse_1": {"600"},
		"qm_2": {"50"}, "flurstueck_groesse_2": {"400"},
		"status_1": {"eigennutzung"}, "status_2": {"vermietet"}, "mieter_seit_2": {"2000-01"}, "heizung_gewichtung": {"0.7"},
		"umlagefaehig_15": {"1"},
	}
	post := httptest.NewRequest(http.MethodPost, "/stammdaten", strings.NewReader(mitStand(t, db, store.EintragStammdaten, 0, form).Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	pw := httptest.NewRecorder()
	handleUpdateStammdaten()(pw, requestWithDB(post, db))
	if pw.Code != http.StatusFound {
		t.Fatalf("POST status = %d, want %d (body: %s)", pw.Code, http.StatusFound, pw.Body.String())
	}

	kps, err := store.Kostenpositionen(db)
	if err != nil {
		t.Fatalf("Kostenpositionen: %v", err)
	}
	for _, kp := range kps {
		want := kp.ID == 15
		if kp.Umlagefaehig != want {
			t.Errorf("%s: Umlagefaehig = %v, want %v", kp.Key, kp.Umlagefaehig, want)
		}
	}
	haus, err := store.GetHaus(db)
	if err != nil {
		t.Fatalf("GetHaus: %v", err)
	}
	if haus.StromWeiterberechnen {
		t.Error("StromWeiterberechnen = true, want false (checkbox absent from the form)")
	}
}

// TestStammdaten_MieterUndVermieterNurAngemeldet verifies Issue #164: the
// tenant, landlord, address and IBAN fields are shown to logged-in users
// only (the server does not even send the values otherwise), the
// Wohnungsstatus is visible to everyone but only editable when logged in,
// and the POST handler saves everything.
func TestStammdaten_MieterUndVermieterNurAngemeldet(t *testing.T) {
	db := openTestDB(t)

	form := url.Values{
		"qm_1": {"100"}, "flurstueck_groesse_1": {"600"},
		"qm_2": {"50"}, "flurstueck_groesse_2": {"400"},
		"status_1": {"eigennutzung"}, "status_2": {"vermietet"}, "mieter_seit_2": {"2000-01"}, "heizung_gewichtung": {"0.7"},
		"mieter_name_2":         {"  Erika Beispiel \n"},
		"mieter_anschrift_2":    {"Beispielweg 1\r\nWohnung 2\r\n12345 Musterstadt"},
		"vermieter_name":        {"Max Mustermann"},
		"vermieter_anschrift":   {"Hauptstraße 5"},
		"objekt_anschrift":      {"Beispielweg 1, 12345 Musterstadt"},
		"iban":                  {"DE00 1234 5678"},
		"kontoinhaber":          {"Max und Erika Beispielkonto"},
		"strom_weiterberechnen": {"1"},
	}
	post := httptest.NewRequest(http.MethodPost, "/stammdaten", strings.NewReader(mitStand(t, db, store.EintragStammdaten, 0, form).Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	pw := httptest.NewRecorder()
	handleUpdateStammdaten()(pw, requestWithDB(post, db))
	if pw.Code != http.StatusFound {
		t.Fatalf("POST status = %d, want %d (body: %s)", pw.Code, http.StatusFound, pw.Body.String())
	}

	apartments, err := store.Apartments(db)
	if err != nil {
		t.Fatalf("Apartments: %v", err)
	}
	if got := apartments[1].MieterName; got != "Erika Beispiel" {
		t.Errorf("MieterName = %q, want trimmed %q", got, "Erika Beispiel")
	}
	if got := apartments[1].MieterAnschrift; got != "Beispielweg 1\nWohnung 2\n12345 Musterstadt" {
		t.Errorf("MieterAnschrift = %q, want line breaks normalized to \\n", got)
	}

	secrets := []string{"Erika Beispiel", "Max Mustermann", "Hauptstraße 5", "DE00 1234 5678", "Max und Erika Beispielkonto", "12345 Musterstadt"}

	// Logged in (no LOGIN_PASSWORD configured): everything is visible.
	req := httptest.NewRequest(http.MethodGet, "/stammdaten", nil)
	w := httptest.NewRecorder()
	handleStammdatenForm(newZugang("", nil))(w, requestWithDB(req, db))
	if w.Code != http.StatusOK {
		t.Fatalf("GET (logged in) status = %d", w.Code)
	}
	for _, want := range secrets {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("GET /stammdaten (logged in) does not contain %q", want)
		}
	}

	// Not logged in (LOGIN_PASSWORD set, no cookie): personal data is gone,
	// the status is visible but disabled.
	req = httptest.NewRequest(http.MethodGet, "/stammdaten", nil)
	w = httptest.NewRecorder()
	handleStammdatenForm(newZugang("geheim", nil))(w, requestWithDB(req, db))
	if w.Code != http.StatusOK {
		t.Fatalf("GET (not logged in) status = %d", w.Code)
	}
	body := w.Body.String()
	for _, secret := range secrets {
		if strings.Contains(body, secret) {
			t.Errorf("GET /stammdaten (not logged in) leaks %q", secret)
		}
	}
	for _, field := range []string{`name="mieter_name_`, `name="vermieter_name"`, `name="iban"`, `name="kontoinhaber"`} {
		if strings.Contains(body, field) {
			t.Errorf("GET /stammdaten (not logged in) renders the field %s", field)
		}
	}
	if !strings.Contains(body, `<select id="f-status_2" name="status_2" disabled>`) || !strings.Contains(body, `value="vermietet" selected`) {
		t.Error("GET /stammdaten (not logged in) does not show the Wohnungsstatus as a disabled select")
	}
}

func TestStammdaten_UngueltigerStatusWird400(t *testing.T) {
	db := openTestDB(t)

	form := url.Values{
		"qm_1": {"100"}, "flurstueck_groesse_1": {"600"},
		"qm_2": {"50"}, "flurstueck_groesse_2": {"400"},
		"status_1": {"leerstand"}, "status_2": {"vermietet"}, "mieter_seit_2": {"2000-01"}, "heizung_gewichtung": {"0.7"},
	}
	post := httptest.NewRequest(http.MethodPost, "/stammdaten", strings.NewReader(mitStand(t, db, store.EintragStammdaten, 0, form).Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	pw := httptest.NewRecorder()
	handleUpdateStammdaten()(pw, requestWithDB(post, db))
	if pw.Code != http.StatusBadRequest {
		t.Fatalf("POST status = %d, want %d", pw.Code, http.StatusBadRequest)
	}
}

// TestStammdaten_HeizungGewichtung verifies Issue #162: the page offers the
// three allowed weightings with the saved one selected, the POST handler
// saves a valid choice and rejects an invalid one with HTTP 400.
func TestStammdaten_HeizungGewichtung(t *testing.T) {
	db := openTestDB(t)

	form := func(gewichtung string) url.Values {
		return url.Values{
			"qm_1": {"100"}, "flurstueck_groesse_1": {"600"},
			"qm_2": {"50"}, "flurstueck_groesse_2": {"400"},
			"status_1": {"eigennutzung"}, "status_2": {"vermietet"}, "mieter_seit_2": {"2000-01"},
			"heizung_gewichtung": {gewichtung},
		}
	}
	post := func(v url.Values) int {
		req := httptest.NewRequest(http.MethodPost, "/stammdaten", strings.NewReader(mitStand(t, db, store.EintragStammdaten, 0, v).Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		handleUpdateStammdaten()(w, requestWithDB(req, db))
		return w.Code
	}

	if code := post(form("0.55")); code != http.StatusBadRequest {
		t.Fatalf("POST with 0.55: status = %d, want %d", code, http.StatusBadRequest)
	}
	if code := post(form("0.6")); code != http.StatusFound {
		t.Fatalf("POST with 0.6: status = %d, want %d", code, http.StatusFound)
	}
	haus, err := store.GetHaus(db)
	if err != nil {
		t.Fatalf("GetHaus: %v", err)
	}
	if haus.HeizungWaermeGewichtung != 0.6 {
		t.Errorf("HeizungWaermeGewichtung = %v, want 0.6", haus.HeizungWaermeGewichtung)
	}

	req := httptest.NewRequest(http.MethodGet, "/stammdaten", nil)
	w := httptest.NewRecorder()
	handleStammdatenForm(newZugang("", nil))(w, requestWithDB(req, db))
	body := w.Body.String()
	for _, want := range []string{`name="heizung_gewichtung" value="0.7" `, `name="heizung_gewichtung" value="0.6" checked`, `name="heizung_gewichtung" value="0.5" `, "60 % / 40 %"} {
		if !strings.Contains(body, want) {
			t.Errorf("GET /stammdaten does not contain %q", want)
		}
	}
	if strings.Contains(body, `value="0.7" checked`) {
		t.Error("70/30 is checked although 60/40 was saved")
	}
}

// fixkostenForm builds a complete /fixkosten form for the given month
// ("YYYY-MM") - every Kostenposition on Wohneinheit/monatlich with value 10.
func fixkostenForm(monat string) url.Values {
	v := url.Values{
		"monat":      {monat},
		"personen_1": {"2"}, "personen_2": {"1"}, "wallbox_zuordnung": {"je_wohnung"},
		"pv_platz_1": {"wallboxen"}, "pv_platz_2": {"waermepumpe"}, "pv_platz_3": {"wohnung2"}, "pv_wallbox_zuerst": {"wallbox1"},
		"abschlag_1": {"0"}, "abschlag_2": {"100"}, "miete_2": {"750"},
		"strompreis": {"0.3"}, "frischwasser_preis": {"1.5"}, "abwasser_preis": {"2"}, "einspeisung_preis": {"0.08"},
	}
	for _, kd := range store.KostenpositionDefaults {
		id := strconv.FormatInt(kd.ID, 10)
		v.Set("logik_"+id, store.LogikWohneinheit)
		v.Set("typ_"+id, store.TypMonatlich)
		v.Set("wert_"+id, "10")
	}
	return v
}

// TestFixkosten_EineEingabeJeMonat verifies Issue #161 at the form level:
// a second Eingabe for a month, and moving one onto an occupied month, are
// answered with HTTP 400 and a readable German message, nothing is saved.
func TestFixkosten_EineEingabeJeMonat(t *testing.T) {
	db := openTestDB(t)

	post := func(path string, form url.Values, id string) *httptest.ResponseRecorder {
		if n, err := strconv.ParseInt(id, 10, 64); err == nil {
			form = mitStand(t, db, store.EintragFixkosten, n, form)
		}
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		if id == "" {
			handleCreateFixkosten()(w, requestWithDB(req, db))
		} else {
			req.SetPathValue("id", id)
			handleUpdateFixkosten()(w, requestWithDB(req, db))
		}
		return w
	}

	if w := post("/fixkosten", fixkostenForm("2026-09"), ""); w.Code != http.StatusFound {
		t.Fatalf("first create status = %d, want %d (body: %s)", w.Code, http.StatusFound, w.Body.String())
	}
	w := post("/fixkosten", fixkostenForm("2026-09"), "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("second create for the same month: status = %d, want %d", w.Code, http.StatusBadRequest)
	}
	for _, want := range []string{"September 2026", "bereits eine Fixkosteneingabe"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("message %q does not contain %q", w.Body.String(), want)
		}
	}

	if w := post("/fixkosten", fixkostenForm("2026-10"), ""); w.Code != http.StatusFound {
		t.Fatalf("create for 2026-10 status = %d, want %d", w.Code, http.StatusFound)
	}
	eingaben, err := store.AllFixkostenEingaben(db)
	if err != nil {
		t.Fatalf("AllFixkostenEingaben: %v", err)
	}
	if len(eingaben) != 2 {
		t.Fatalf("eingaben = %d, want 2 (September and Oktober)", len(eingaben))
	}

	// eingaben are newest first: [0] = Oktober. Moving it onto September fails.
	okt := strconv.FormatInt(eingaben[0].ID, 10)
	if w := post("/fixkosten/"+okt, fixkostenForm("2026-09"), okt); w.Code != http.StatusBadRequest {
		t.Errorf("update onto an occupied month: status = %d, want %d", w.Code, http.StatusBadRequest)
	}
	// Correcting it under its own month works.
	if w := post("/fixkosten/"+okt, fixkostenForm("2026-10"), okt); w.Code != http.StatusFound {
		t.Errorf("update keeping its own month: status = %d, want %d", w.Code, http.StatusFound)
	}
}

func TestValidateFixkostenMonateEindeutig(t *testing.T) {
	in := func(monat string) store.FixkostenInput { return store.FixkostenInput{Monat: monat} }

	if err := validateFixkostenMonateEindeutig([]store.FixkostenInput{in("2026-01-01"), in("2026-02-01")}); err != nil {
		t.Errorf("distinct months: unexpected error %v", err)
	}
	err := validateFixkostenMonateEindeutig([]store.FixkostenInput{in("2026-01-01"), in("2026-02-01"), in("2026-01-01")})
	if err == nil || !strings.Contains(err.Error(), "Januar 2026") {
		t.Errorf("duplicate month: err = %v, want an error naming Januar 2026", err)
	}
}

// TestStammdaten_MieterSeit verifies "Mieter seit": saved from the form as
// an Abrechnungsmonat, shown only to logged-in users and only for a rented
// apartment, and an invalid value is rejected.
func TestStammdaten_MieterSeit(t *testing.T) {
	db := openTestDB(t)
	basis := func() url.Values {
		return url.Values{
			"qm_1": {"100"}, "flurstueck_groesse_1": {"600"},
			"qm_2": {"50"}, "flurstueck_groesse_2": {"400"},
			"status_1": {"eigennutzung"}, "status_2": {"vermietet"}, "mieter_seit_2": {"2000-01"}, "heizung_gewichtung": {"0.7"},
		}
	}
	post := func(form url.Values) int {
		req := httptest.NewRequest(http.MethodPost, "/stammdaten", strings.NewReader(mitStand(t, db, store.EintragStammdaten, 0, form).Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		handleUpdateStammdaten()(w, requestWithDB(req, db))
		return w.Code
	}
	get := func(a *Zugang) string {
		req := httptest.NewRequest(http.MethodGet, "/stammdaten", nil)
		w := httptest.NewRecorder()
		handleStammdatenForm(a)(w, requestWithDB(req, db))
		if w.Code != http.StatusOK {
			t.Fatalf("GET status = %d", w.Code)
		}
		return w.Body.String()
	}

	form := basis()
	form.Set("mieter_seit_2", "2025-07")
	if code := post(form); code != http.StatusFound {
		t.Fatalf("POST status = %d, want %d", code, http.StatusFound)
	}
	apartments, err := store.Apartments(db)
	if err != nil {
		t.Fatalf("Apartments: %v", err)
	}
	if got := apartments[1].MieterSeit; got != "2025-07-01" {
		t.Errorf("MieterSeit = %q, want 2025-07-01", got)
	}

	// Logged in: the field shows the month, hidden for the Eigennutzung apartment.
	body := get(newZugang("", nil))
	if !strings.Contains(body, `name="mieter_seit_2" aria-required="true" value="2025-07"`) {
		t.Error("logged in: the field of Wohnung 2 does not show 2025-07")
	}
	if !strings.Contains(body, `<div class="field mieter-seit" hidden>`) {
		t.Error("logged in: the field of the Eigennutzung apartment is not hidden")
	}

	// Not logged in: no field, no value.
	body = get(newZugang("geheim", nil))
	if strings.Contains(body, `name="mieter_seit_`) || strings.Contains(body, "2025-07") {
		t.Error("not logged in: Mieter seit is visible")
	}

	bad := basis()
	bad.Set("mieter_seit_2", "kein-monat")
	if code := post(bad); code != http.StatusBadRequest {
		t.Errorf("invalid Mieter seit: POST status = %d, want %d", code, http.StatusBadRequest)
	}
	// Required for a rented apartment (#653): clearing is rejected.
	leer := basis()
	leer.Del("mieter_seit_2")
	if code := post(leer); code != http.StatusBadRequest {
		t.Errorf("clearing Mieter seit: POST status = %d, want %d", code, http.StatusBadRequest)
	}
	apartments, _ = store.Apartments(db)
	if got := apartments[1].MieterSeit; got != "2025-07-01" {
		t.Errorf("MieterSeit after the rejected clearing = %q, want 2025-07-01", got)
	}
}

// TestStammdaten_KostenpositionVerschieben verifies the shared order: moving a
// position on /stammdaten changes Stammdaten and the Fixkosteneingabe form.
func TestStammdaten_KostenpositionVerschieben(t *testing.T) {
	db := openTestDB(t)
	a := newZugang("", nil)

	move := func(id, richtung string) *httptest.ResponseRecorder {
		form := url.Values{"id": {id}, "richtung": {richtung}}
		req := httptest.NewRequest(http.MethodPost, "/stammdaten/sortierung", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		handleMoveKostenposition()(w, requestWithDB(req, db))
		return w
	}
	// ab: only the part of the page after this marker is compared, so the
	// Stammdaten check looks at the order list and not at the Umlagefähig
	// list above it.
	reihenfolgeOK := func(name string, h http.HandlerFunc, path, ab string) {
		t.Helper()
		w := httptest.NewRecorder()
		h(w, requestWithDB(httptest.NewRequest(http.MethodGet, path, nil), db))
		_, body, ok := strings.Cut(w.Body.String(), ab)
		if !ok {
			t.Fatalf("%s: Marker %q nicht gefunden", name, ab)
		}
		pv, internet := strings.Index(body, "Wartungskosten PV-Anlage"), strings.Index(body, "Grundgebühr Internet")
		if pv < 0 || internet < 0 || pv > internet {
			t.Errorf("%s: PV-Anlage bei %d, Internet bei %d, want PV-Anlage zuerst", name, pv, internet)
		}
	}

	if w := move("17", "hoch"); w.Code != http.StatusFound {
		t.Fatalf("POST status = %d, want %d (body: %s)", w.Code, http.StatusFound, w.Body.String())
	}
	reihenfolgeOK("Fixkosteneingabe", handleFixkostenForm(a), "/fixkosten/neu", "")
	w := httptest.NewRecorder()
	handleStammdatenForm(a)(w, requestWithDB(httptest.NewRequest(http.MethodGet, "/stammdaten", nil), db))
	if got := strings.Count(w.Body.String(), `name="richtung" value="hoch"`); got != 17 {
		t.Errorf("Hoch-Buttons = %d, want 17", got)
	}
	reihenfolgeOK("Stammdaten", handleStammdatenForm(a), "/stammdaten", `id="reihenfolge"`)

	// Internet leads the block below the divider (#641): up changes nothing.
	move("17", "runter")
	vorher, _ := store.Kostenpositionen(db)
	move("13", "hoch")
	if nachher, _ := store.Kostenpositionen(db); !slices.Equal(nachher, vorher) {
		t.Errorf("hoch am Blockrand: %v, want %v", nachher, vorher)
	}

	if w := move("17", "seitwaerts"); w.Code != http.StatusBadRequest {
		t.Errorf("ungültige Richtung: status = %d, want %d", w.Code, http.StatusBadRequest)
	}
	if w := move("999", "hoch"); w.Code != http.StatusNotFound {
		t.Errorf("unbekannte Position: status = %d, want %d", w.Code, http.StatusNotFound)
	}
}

// TestStammdaten_ReihenfolgeDarstellung verifies the order list (Issue #255):
// every position is numbered, the buttons carry an accessible name, and only
// the first "nach oben" and the last "nach unten" button of each block (#641)
// are disabled.
func TestStammdaten_ReihenfolgeDarstellung(t *testing.T) {
	db := openTestDB(t)
	a := newZugang("", nil)

	w := httptest.NewRecorder()
	handleStammdatenForm(a)(w, requestWithDB(httptest.NewRequest(http.MethodGet, "/stammdaten", nil), db))
	_, panel, ok := strings.Cut(w.Body.String(), `id="reihenfolge"`)
	if !ok {
		t.Fatal("kein Reihenfolge-Block auf /stammdaten")
	}

	for n := 1; n <= 17; n++ {
		if want := fmt.Sprintf(`<span class="reihenfolge-nr">%d</span>`, n); !strings.Contains(panel, want) {
			t.Errorf("Nummer %d fehlt (%s)", n, want)
		}
	}
	for _, want := range []string{`aria-label="Grundsteuer nach oben"`, `aria-label="Grundsteuer nach unten"`} {
		if !strings.Contains(panel, want) {
			t.Errorf("Block enthält %s nicht", want)
		}
	}
	if got := len(regexp.MustCompile(`value="hoch"[^>]*disabled`).FindAllString(panel, -1)); got != 2 {
		t.Errorf("gesperrte Hoch-Buttons = %d, want 2 (die erste je Block)", got)
	}
	if got := len(regexp.MustCompile(`value="runter"[^>]*disabled`).FindAllString(panel, -1)); got != 2 {
		t.Errorf("gesperrte Runter-Buttons = %d, want 2 (die letzte je Block)", got)
	}
}
