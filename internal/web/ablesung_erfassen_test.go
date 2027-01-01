package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// ablesung_erfassen_test.go covers the entry form of a new Ablesung (#604).
// The "korrigieren" form keeps its layout, completing a Teilstand gets keypad
// and "zuletzt:".

func TestWizard_ErfassenKompakt(t *testing.T) {
	body := wizardBody(t, openTestDB(t))

	for _, k := range store.MeterKeys {
		if tag := inputTag(t, body, k); !strings.Contains(tag, `inputmode="decimal"`) {
			t.Errorf("%s ohne Zifferntastatur: %s", k, tag)
		}
	}
	for _, want := range []string{`>Strom</div>`, `>Wärme</div>`, `>Wasser</div>`, `id="monat-zeile"`, `id="monat-aendern"`} {
		if !strings.Contains(body, want) {
			t.Errorf("Formular ohne %s", want)
		}
	}
	for _, weg := range []string{`id="teilstand-progress-bar"`, `1 · Strom`, `>zuletzt: `} {
		if strings.Contains(body, weg) {
			t.Errorf("Formular mit %s", weg)
		}
	}
}

func TestWizard_Zuletzt(t *testing.T) {
	db := openTestDB(t)
	in := seedPeriodInputAt("2026-10-01")
	in.Readings["strom_gesamt"] = 1234.5
	in.Readings["waerme_wohnung1"] = 12.345
	in.Readings[wbW2] = 40
	delete(in.Readings, wbW1)
	if _, err := createPeriod(db, in); err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}

	for name, z := range map[string]*Zugang{"Vermieter:in": vermieterZugang(), "Mieter:in 1": mieterZugang(1)} {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			handleWizardForm(z)(w, requestWithDB(httptest.NewRequest(http.MethodGet, "/ablesungen/neu", nil), db))
			body := w.Body.String()
			for _, want := range []string{">zuletzt: 1.234,500</small>", ">zuletzt: 12,345</small>"} {
				if !strings.Contains(body, want) {
					t.Errorf("Formular ohne %q", want)
				}
			}
			// Only the values the page carries anyway, as data-prev.
			if z, p := strings.Count(body, ">zuletzt: "), strings.Count(body, `data-prev="`); z != p || z == 0 {
				t.Errorf("%d mal zuletzt, %d mal data-prev, want gleich viele", z, p)
			}
		})
	}
}

// An optional meter left blank last time still shows its last value, filtered
// by the same right as the others.
func TestWizard_ZuletztAeltererStand(t *testing.T) {
	db := openTestDB(t)
	alt := seedPeriodInputAt("2026-10-01")
	alt.Readings[wbW1] = 70
	if _, err := createPeriod(db, alt); err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	// Longer ago than the four Ablesungen the warnings look at.
	for _, datum := range []string{"2026-11-01", "2026-12-01", "2027-01-01", "2027-02-01", "2027-03-01"} {
		neu := seedPeriodInputAt(datum)
		delete(neu.Readings, wbW1)
		if _, err := createPeriod(db, neu); err != nil {
			t.Fatalf("CreatePeriod: %v", err)
		}
	}

	if body := wizardBody(t, db); !strings.Contains(body, ">zuletzt: 70,000</small>") {
		t.Error("Formular ohne den älteren Stand der Wallbox Wohnung 1")
	}
	w := httptest.NewRecorder()
	handleWizardForm(mieterZugang(2))(w, requestWithDB(httptest.NewRequest(http.MethodGet, "/ablesungen/neu", nil), db))
	if strings.Contains(w.Body.String(), "70,000") {
		t.Error("Mieter:in 2 sieht den Stand der Wallbox Wohnung 1")
	}
}

func TestWizard_TeilstandVervollstaendigen(t *testing.T) {
	db := openTestDB(t)
	in := seedPeriodInputAt("2026-10-01")
	in.Readings["strom_gesamt"] = 1234.5
	if _, err := createPeriod(db, in); err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	teil := seedPeriodInputAt("2026-11-01")
	delete(teil.Readings, "strom_gesamt")
	id, err := createPeriod(db, teil)
	if err != nil {
		t.Fatalf("CreatePeriod Teilstand: %v", err)
	}

	body := editWizardBody(t, db, id)
	if tag := inputTag(t, body, "strom_gesamt"); !strings.Contains(tag, `inputmode="decimal"`) {
		t.Errorf("Vervollständigen ohne Zifferntastatur: %s", tag)
	}
	if !strings.Contains(body, ">zuletzt: 1.234,500</small>") {
		t.Error("Vervollständigen ohne den letzten Stand")
	}
}

func TestWizard_KorrigierenBleibt(t *testing.T) {
	db := openTestDB(t)
	id := wallboxAblesungen(t, db, nil, nil, true)
	body := editWizardBody(t, db, id)

	for _, want := range []string{`id="teilstand-progress-bar"`, `>1 · Strom</div>`, `id="btn-save">`} {
		if !strings.Contains(body, want) {
			t.Errorf("Korrigieren ohne %s", want)
		}
	}
	for _, neu := range []string{`>zuletzt: `, `id="monat-zeile"`, `data-fruehestens=`} {
		if strings.Contains(body, neu) {
			t.Errorf("Korrigieren mit %s", neu)
		}
	}
}
