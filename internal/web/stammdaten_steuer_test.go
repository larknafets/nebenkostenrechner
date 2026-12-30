package web

import (
	"database/sql"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// steuerWerte reads the saved Steuerauswahl per Kostenposition id.
func steuerWerte(t *testing.T, db *sql.DB) map[int64]string {
	t.Helper()
	kps, err := store.Kostenpositionen(db)
	if err != nil {
		t.Fatal(err)
	}
	out := map[int64]string{}
	for _, kp := range kps {
		out[kp.ID] = kp.Steuer
	}
	return out
}

func TestStammdaten_TabelleKostenpositionenFuerVermieter(t *testing.T) {
	mux, _ := rechteMux(t)
	body := stammdatenSeite(t, mux, loginCookies(t, mux, "vermieter", "geheim"))
	for _, want := range []string{"Kostenpositionen", "In der Abrechnung", "Für die Steuer", `name="umlagefaehig_1"`, `name="steuer_1"`, "Nach Wohnfläche", "Wie in der Abrechnung", "Nicht abziehbar"} {
		if !strings.Contains(body, want) {
			t.Errorf("%q fehlt auf den Stammdaten der Vermieter:in", want)
		}
	}
	if strings.Contains(body, "Umlagefähige Kostenpositionen") {
		t.Error("alte Überschrift „Umlagefähige Kostenpositionen“ steht noch da")
	}
}

// Only the Vermieter sees the column: it is not in the page source for anybody
// else, not even with the right "Stammdaten ansehen".
func TestStammdaten_SteuerauswahlNurFuerVermieterSichtbar(t *testing.T) {
	mux, db := rechteMux(t)
	for _, z := range store.Zellen {
		setzeZelle(t, db, z, store.RechtStammdatenAnsehen, true)
	}
	mieter := loginCookies(t, mux, "mieter_wohnung1", "mieter")
	for name, cookies := range map[string][]*http.Cookie{"Mieter": mieter, "nicht angemeldet": nil} {
		body := stammdatenSeite(t, mux, cookies)
		if !strings.Contains(body, "In der Abrechnung") {
			t.Errorf("%s: Spalte „In der Abrechnung“ fehlt", name)
		}
		for _, verboten := range []string{"Für die Steuer", "steuer_", "Nicht abziehbar", "nicht_abziehbar", "Nach Wohnfläche"} {
			if strings.Contains(body, verboten) {
				t.Errorf("%s: %q steht im Quelltext der Stammdaten", name, verboten)
			}
		}
	}
}

func TestStammdaten_VermieterSetztSteuerauswahlUndSieBleibt(t *testing.T) {
	mux, db := rechteMux(t)
	vermieter := loginCookies(t, mux, "vermieter", "geheim")
	form := stammdatenForm(url.Values{"status_1": {"vermietet"},
		"steuer_1": {store.SteuerAbrechnung},
		"steuer_2": {store.SteuerNichtAbziehbar},
		"steuer_3": {store.SteuerWohnflaeche},
	})
	if w := postPfad(t, mux, vermieter, "/stammdaten", form); w.Code != http.StatusFound {
		t.Fatalf("POST status = %d: %s", w.Code, w.Body.String())
	}
	got := steuerWerte(t, db)
	want := map[int64]string{1: "abrechnung", 2: "nicht_abziehbar", 3: "wohnflaeche"}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("Kostenposition %d: Steuer = %q, want %q", id, got[id], w)
		}
	}
	body := stammdatenSeite(t, mux, vermieter)
	i := strings.Index(body, `name="steuer_2"`)
	if i < 0 || !strings.Contains(body[i:i+strings.Index(body[i:], "</select>")], `value="nicht_abziehbar" selected`) {
		t.Error("gespeicherte Auswahl von Kostenposition 2 ist nicht vorgewählt")
	}
}

func TestStammdaten_FehlendesFeldLaesstSteuerauswahlStehen(t *testing.T) {
	mux, db := rechteMux(t)
	vermieter := loginCookies(t, mux, "vermieter", "geheim")
	before := steuerWerte(t, db)
	if w := postPfad(t, mux, vermieter, "/stammdaten", stammdatenForm(url.Values{"status_1": {"vermietet"}, "steuer_1": {store.SteuerNichtAbziehbar}})); w.Code != http.StatusFound {
		t.Fatalf("POST status = %d", w.Code)
	}
	before[1] = store.SteuerNichtAbziehbar
	// The next form carries no steuer_ field at all (e.g. an old page).
	if w := postPfad(t, mux, vermieter, "/stammdaten", stammdatenForm(url.Values{"status_1": {"vermietet"}})); w.Code != http.StatusFound {
		t.Fatalf("POST status = %d", w.Code)
	}
	if got := steuerWerte(t, db); !reflect.DeepEqual(got, before) {
		t.Errorf("Steuer nach Formular ohne Feld = %v, want %v", got, before)
	}
}

func TestStammdaten_MitgeschickteSteuerauswahlAnderer(t *testing.T) {
	mux, db := rechteMux(t)
	before := steuerWerte(t, db)
	form := stammdatenForm(url.Values{"status_1": {"vermietet"}, "steuer_1": {store.SteuerNichtAbziehbar}})
	mieter := loginCookies(t, mux, "mieter_wohnung1", "mieter")
	for name, cookies := range map[string][]*http.Cookie{"Mieter": mieter, "nicht angemeldet": nil} {
		if w := postPfad(t, mux, cookies, "/stammdaten", form); w.Code == http.StatusFound && !strings.Contains(w.Header().Get("Location"), "login") {
			t.Errorf("%s: POST angenommen (Status %d)", name, w.Code)
		}
		if got := steuerWerte(t, db); !reflect.DeepEqual(got, before) {
			t.Errorf("%s: Steuer geändert auf %v", name, got)
		}
	}
}

func TestStammdatenAusFormular_Steuerauswahl(t *testing.T) {
	form := gueltigesFormular(url.Values{"steuer_10": {"abrechnung"}})
	got, err := stammdatenAusFormular(form, testWohnungen, testPositionen, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := map[int64]string{10: "abrechnung"}; !reflect.DeepEqual(got.Flags.Steuer, want) {
		t.Errorf("Steuer = %v, want %v (11 fehlt im Formular und bleibt unberührt)", got.Flags.Steuer, want)
	}
	_, err = stammdatenAusFormular(gueltigesFormular(url.Values{"steuer_10": {"quatsch"}}), testWohnungen, testPositionen, nil)
	if status, _, _ := stammdatenFehler(err, ""); err == nil || status != http.StatusBadRequest {
		t.Errorf("ungültige Steuerauswahl: err = %v, status %d, want 400", err, status)
	}
}
