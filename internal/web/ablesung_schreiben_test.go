package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// ablesung_schreiben_test.go: writing a reading follows the own apartment and
// the house, not what a Mieter may see (#552).

// mieterZugang is the Zugang of a Mieter of apartment wohnung with "fremde
// Wohnung" switched on for both apartments.
func mieterZugang(wohnung int64) *Zugang {
	b := berechtigtMit(store.RolleMieter, store.RechtAblesungAnlegen,
		store.RechtAblesungenAnsehen, store.RechtWohnung1, store.RechtWohnung2)
	return NewZugang(festeRolle{rolle: store.RolleMieter, sitz: true, wohnung: wohnung}, matrixAus{b: b})
}

func teilFormular(werte map[string]string) url.Values {
	f := url.Values{"reading_date": {"2026-11-01"}, "monat": {"2026-11"}}
	for k, v := range werte {
		f.Set(k, v)
	}
	return f
}

func TestAblesungAnlegen_NurEigeneWohnungUndHaus(t *testing.T) {
	// Mieter 1 sees Wohnung 2 ("fremde" on), but writes only own and house.
	for _, fremd := range []string{"strom_wohnung2", "wasser_wohnung2", "waerme_wohnung2", store.MeterKeyWallboxWohnung2} {
		t.Run(fremd, func(t *testing.T) {
			db := openTestDB(t)
			w := httptest.NewRecorder()
			form := teilFormular(map[string]string{"strom_gesamt": "5", fremd: "7"})
			handleCreateAblesung(mieterZugang(1))(w, requestWithDB(formRequest(t, form), db))
			if w.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403 (body: %s)", w.Code, w.Body.String())
			}
			if all, _ := store.AllPeriods(db); len(all) != 0 {
				t.Errorf("AllPeriods = %d, want 0", len(all))
			}
		})
	}

	t.Run("eigene Wohnung und Haus werden gespeichert", func(t *testing.T) {
		db := openTestDB(t)
		w := httptest.NewRecorder()
		form := teilFormular(map[string]string{"strom_gesamt": "5", "waerme_wohnung1": "3", store.MeterKeyWallboxWohnung1: "2"})
		handleCreateAblesung(mieterZugang(1))(w, requestWithDB(formRequest(t, form), db))
		if w.Code != http.StatusFound {
			t.Fatalf("status = %d, want 302 (body: %s)", w.Code, w.Body.String())
		}
	})

	t.Run("Sichtbarkeit vor jeder anderen Prüfung", func(t *testing.T) {
		db := openTestDB(t)
		w := httptest.NewRecorder()
		form := teilFormular(map[string]string{"reading_date": "gestern", "strom_wohnung2": "abc"})
		handleCreateAblesung(mieterZugang(1))(w, requestWithDB(formRequest(t, form), db))
		if w.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403 (body: %s)", w.Code, w.Body.String())
		}
	})

	t.Run("Mieter 2 darf Wohnung 1 nicht", func(t *testing.T) {
		db := openTestDB(t)
		w := httptest.NewRecorder()
		handleCreateAblesung(mieterZugang(2))(w, requestWithDB(formRequest(t, teilFormular(map[string]string{"waerme_wohnung1": "1"})), db))
		if w.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", w.Code)
		}
	})
}

func TestTeilstand_FremdeWohnungAbgelehntUndErhalten(t *testing.T) {
	db := openTestDB(t)
	in := seedPeriodInputAt("2026-11-01")
	delete(in.Readings, "waerme_wohnung1")
	in.Readings["strom_wohnung2"] = 42
	id, err := store.CreatePeriod(db, in)
	if err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	post := func(form url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/ablesungen/"+strconv.FormatInt(id, 10), strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.SetPathValue("id", strconv.FormatInt(id, 10))
		w := httptest.NewRecorder()
		handleUpdateAblesung(mieterZugang(1))(w, requestWithDB(req, db))
		return w
	}

	if w := post(teilFormular(map[string]string{"waerme_wohnung1": "1", "strom_wohnung2": "99"})); w.Code != http.StatusForbidden {
		t.Fatalf("fremder Zähler: status = %d, want 403", w.Code)
	}
	if p, _ := store.GetPeriodDetails(db, id); p.Readings["strom_wohnung2"] != 42 {
		t.Errorf("strom_wohnung2 = %v, want 42", p.Readings["strom_wohnung2"])
	}

	// Own meter without the foreign field: the foreign reading stays.
	form := teilFormular(map[string]string{"waerme_wohnung1": "1"})
	for _, k := range store.MeterKeys {
		if k != "strom_wohnung2" && k != "wasser_wohnung2" && k != "waerme_wohnung2" {
			form.Set(k, "1")
		}
	}
	if w := post(form); w.Code != http.StatusFound {
		t.Fatalf("eigener Zähler: status = %d, want 302 (body: %s)", w.Code, w.Body.String())
	}
	if p, _ := store.GetPeriodDetails(db, id); p.Readings["strom_wohnung2"] != 42 {
		t.Errorf("strom_wohnung2 nach Speichern = %v, want 42 erhalten", p.Readings["strom_wohnung2"])
	}
}

func TestWizard_NurSichtbareZaehlerUndWallboxHinweis(t *testing.T) {
	get := func(z *Zugang) string {
		db := openTestDB(t)
		req := httptest.NewRequest(http.MethodGet, "/ablesungen/neu", nil)
		w := httptest.NewRecorder()
		handleWizardForm(z)(w, requestWithDB(req, db))
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d", w.Code)
		}
		return w.Body.String()
	}
	body := get(mieterZugang(1))
	for _, k := range []string{"strom_wohnung2", "wasser_wohnung2", "waerme_wohnung2", store.MeterKeyWallboxWohnung2} {
		if strings.Contains(body, `name="`+k+`"`) {
			t.Errorf("Feld %s für Mieter 1 im Formular", k)
		}
	}
	for _, k := range []string{"strom_gesamt", "waerme_wohnung1", store.MeterKeyWallboxWohnung1, "wasser_gesamt"} {
		if !strings.Contains(body, `name="`+k+`"`) {
			t.Errorf("Feld %s fehlt für Mieter 1", k)
		}
	}
	if !strings.Contains(body, `id="wallbox-hinweis"`) {
		t.Error("Wallbox-Hinweis fehlt für Mieter 1 (Wohnung 1 sichtbar)")
	}

	// Mieter 2 without the right for foreign apartments does not see Wohnung 1.
	b := berechtigtMit(store.RolleMieter, store.RechtAblesungAnlegen, store.RechtWohnung2)
	z := NewZugang(festeRolle{rolle: store.RolleMieter, sitz: true, wohnung: 2}, matrixAus{b: b})
	body = get(z)
	if strings.Contains(body, `id="wallbox-hinweis"`) {
		t.Error("Wallbox-Hinweis für nicht sichtbare Wohnung 1")
	}
	if strings.Contains(body, `name="waerme_wohnung1"`) {
		t.Error("Feld waerme_wohnung1 für Mieter 2")
	}
}

func TestAblesungAnlegen_GastSchreibtKeineWohnungszaehler(t *testing.T) {
	b := berechtigtMit(store.RolleNichtAngemeldet, store.RechtAblesungAnlegen,
		store.RechtAblesungenAnsehen, store.RechtWohnung2)
	gast := NewZugang(festeRolle{rolle: store.RolleNichtAngemeldet}, matrixAus{b: b})
	for _, k := range []string{"strom_wohnung2", "wasser_wohnung2", "waerme_wohnung2"} {
		t.Run(k, func(t *testing.T) {
			db := openTestDB(t)
			w := httptest.NewRecorder()
			form := teilFormular(map[string]string{"strom_gesamt": "5", k: "7"})
			handleCreateAblesung(gast)(w, requestWithDB(formRequest(t, form), db))
			if w.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403 (body: %s)", w.Code, w.Body.String())
			}
			if all, _ := store.AllPeriods(db); len(all) != 0 {
				t.Errorf("AllPeriods = %d, want 0", len(all))
			}
		})
	}
}

func TestAblesungAnlegen_VermieterSchreibtWohnungszaehler(t *testing.T) {
	vermieter := NewZugang(festeRolle{rolle: RolleVermieter, sitz: true}, matrixAus{b: store.Berechtigungen{}})
	db := openTestDB(t)
	w := httptest.NewRecorder()
	form := teilFormular(map[string]string{"strom_gesamt": "5", "strom_wohnung2": "7"})
	handleCreateAblesung(vermieter)(w, requestWithDB(formRequest(t, form), db))
	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302 (body: %s)", w.Code, w.Body.String())
	}
}
