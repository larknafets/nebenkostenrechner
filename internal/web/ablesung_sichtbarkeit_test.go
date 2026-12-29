package web

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #551: the Ablesungen (list and detail) show data of an apartment
// only to a viewer who may see that apartment, per relation (Gast, own
// apartment, foreign apartment, Vermieter). House data stays with the house
// rights.

// sichtbarkeitAblesungen stores two Ablesungen whose values tell the
// apartments apart and returns the id of the newer one.
func sichtbarkeitAblesungen(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	vor := seedPeriodInputAt("2026-10-01")
	vor.Readings[store.MeterKeyWallboxWohnung1] = 10
	vor.Readings[store.MeterKeyWallboxWohnung2] = 20
	if _, err := createPeriod(db, vor, mitHaekchen(true, true)); err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	cur := seedPeriodInputAt("2026-11-01")
	for k, v := range map[string]float64{
		"strom_gesamt": 500, "strom_wohnung2": 60, "strom_waermepumpe": 100, "strom_wallbox": 50,
		"waerme_wohnung1": 3, "waerme_wohnung2": 2,
		"wasser_gesamt": 30, "wasser_wohnung2": 10, "wasser_warmwasseraufbereitung": 5,
		store.MeterKeyWallboxWohnung1: 30, store.MeterKeyWallboxWohnung2: 40,
	} {
		cur.Readings[k] = v
	}
	id, err := createPeriod(db, cur, mitHaekchen(true, true))
	if err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	return id
}

// zugangBeziehung builds a Zugang for one relation: the Gast (cell Nicht
// angemeldet) or the Mieter of apartment wohnung, with the rights of the own
// cell (the Gast's only cell) and of the cell "fremde Wohnung".
func zugangBeziehung(rolle store.Rolle, wohnung int64, eigene, fremde []store.Recht) *Zugang {
	b := store.Berechtigungen{
		store.ZelleNichtAngemeldet: {},
		store.ZelleEigene:          {},
		store.ZelleFremde:          {},
	}
	zelle := store.ZelleEigene
	if rolle == store.RolleNichtAngemeldet {
		zelle = store.ZelleNichtAngemeldet
	}
	for _, r := range eigene {
		b[zelle][r] = true
	}
	for _, r := range fremde {
		b[store.ZelleFremde][r] = true
	}
	return NewZugang(festeRolle{rolle: rolle, wohnung: wohnung, sitz: rolle != store.RolleNichtAngemeldet}, matrixAus{b: b})
}

func ablesungGet(t *testing.T, z *Zugang, db *sql.DB, pfad, id string, h func(*Zugang) http.HandlerFunc) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, pfad, nil)
	if id != "" {
		req.SetPathValue("id", id)
	}
	w := httptest.NewRecorder()
	h(z)(w, requestWithDB(req, db))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d (body: %s)", w.Code, w.Body.String())
	}
	return w.Body.String()
}

func TestAblesungDetail_NurSichtbareWohnungenJeBeziehung(t *testing.T) {
	// Markers that appear in the HTML only through one apartment.
	w1 := []string{
		"Wärme Wohnung 1", "Wallbox Wohnung 1", "Strom Wohnung 1 (Rest)", "Wasser Wohnung 1 (Rest)",
		"<td>Wohnung 1</td>", "<th>Wohnung 1</th>",
		"Haushalt Wohnung 1", "PV-Gutschrift Wohnung 1", "Einspeisevergütung an Wohnung 1 gutschreiben",
	}
	w2 := []string{
		"Strom Wohnung 2", "Wärme Wohnung 2", "Wasser Wohnung 2", "Wallbox Wohnung 2",
		"<td>Wohnung 2</td>", "<th>Wohnung 2</th>", "Haushalt Wohnung 2",
	}
	ablesungen := []store.Recht{store.RechtAblesungenAnsehen}
	mit := func(r ...store.Recht) []store.Recht { return append(append([]store.Recht{}, ablesungen...), r...) }

	for _, tt := range []struct {
		name           string
		z              *Zugang
		sieht1, sieht2 bool
		// wallboxen: the viewer has the right "Wallboxen" (#574).
		wallboxen bool
	}{
		{"Gast ohne Wohnungsrecht", zugangBeziehung(store.RolleNichtAngemeldet, 0, ablesungen, nil), false, false, false},
		{"Gast mit Wohnung 2", zugangBeziehung(store.RolleNichtAngemeldet, 0, mit(store.RechtWohnung2), nil), false, true, false},
		{"Mieter Wohnung 1, eigene Zelle", zugangBeziehung(store.RolleMieter, 1, mit(store.RechtWohnung1), nil), true, false, false},
		{"Mieter Wohnung 1, fremde Zelle Wohnung 2", zugangBeziehung(store.RolleMieter, 1, ablesungen, []store.Recht{store.RechtWohnung2}), false, true, false},
		{"Mieter Wohnung 2, eigene Zelle", zugangBeziehung(store.RolleMieter, 2, mit(store.RechtWohnung2), nil), false, true, false},
		{"Mieter Wohnung 2, fremde Zelle Wohnung 1", zugangBeziehung(store.RolleMieter, 2, ablesungen, []store.Recht{store.RechtWohnung1}), true, false, false},
		{"Mieter Wohnung 1, eigene und fremde", zugangBeziehung(store.RolleMieter, 1, mit(store.RechtWohnung1), []store.Recht{store.RechtWohnung2}), true, true, false},
		{"Mieter Wohnung 1, eigene und fremde, mit Wallboxen", zugangBeziehung(store.RolleMieter, 1, mit(store.RechtWohnung1, store.RechtWallboxen), []store.Recht{store.RechtWohnung2}), true, true, true},
		{"Mieter Wohnung 2, mit Wallboxen", zugangBeziehung(store.RolleMieter, 2, mit(store.RechtWohnung2, store.RechtWallboxen), nil), false, true, true},
		{"Vermieter", NewZugang(festeRolle{rolle: RolleVermieter, sitz: true}, matrixAus{}), true, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := openTestDB(t)
			id := sichtbarkeitAblesungen(t, db)
			body := ablesungGet(t, tt.z, db, "/ablesungen/"+strconv.FormatInt(id, 10), strconv.FormatInt(id, 10), handleAblesungDetail)

			for _, m := range w1 {
				if got := strings.Contains(body, m); got != tt.sieht1 {
					t.Errorf("Wohnung 1: %q im HTML = %v, want %v", m, got, tt.sieht1)
				}
			}
			for _, m := range w2 {
				if got := strings.Contains(body, m); got != tt.sieht2 {
					t.Errorf("Wohnung 2: %q im HTML = %v, want %v", m, got, tt.sieht2)
				}
			}
			// The allocation cascade gives each apartment's share away through
			// the "übrig" column of the other: it appears only for both.
			// It also names the Wallboxen as a stage: only with that right too (#574).
			for _, m := range []string{"1. Wohnung 2", "4. Wohnung 1 (Rest)"} {
				if got := strings.Contains(body, m); got != (tt.sieht1 && tt.sieht2 && tt.wallboxen) {
					t.Errorf("Kaskade: %q im HTML = %v, want %v", m, got, tt.sieht1 && tt.sieht2 && tt.wallboxen)
				}
			}
			// The Wallbox quantities of the house (#574): Zwischenzähler, cost row,
			// split rows and hints only with the right "Wallboxen". An own share
			// stays, then as "Wallbox Wohnung N".
			for m, want := range map[string]bool{
				"Strom Wallboxen":                    tt.wallboxen,
				"<td>Wallboxen</td>":                 tt.wallboxen,
				"Zuordnung der Wallbox-Kosten":       tt.wallboxen,
				"davon Wohnung 1":                    tt.wallboxen && tt.sieht1,
				"davon Wohnung 2":                    tt.wallboxen && tt.sieht2,
				"Plausibilität Wallbox-Einzelzähler": tt.wallboxen && tt.sieht1 && tt.sieht2,
				"<td>Wallbox Wohnung 1</td><td>":     !tt.wallboxen && tt.sieht1,
				"<td>Wallbox Wohnung 2</td><td>":     !tt.wallboxen && tt.sieht2,
			} {
				if got := strings.Contains(body, m); got != want {
					t.Errorf("Wallbox: %q im HTML = %v, want %v", m, got, want)
				}
			}
			// House data stays: house meters, the house rows of the Kosten.
			for _, m := range []string{"Strom Netzbezug (1.8.0)", "Wärmepumpe (Basis Heizungskosten)", "Einspeisevergütung (PV)", "Strompreis"} {
				if !strings.Contains(body, m) {
					t.Errorf("Haus-Datum %q fehlt", m)
				}
			}
		})
	}
}

func TestAblesungListe_ZeigtKeineWohnungsdaten(t *testing.T) {
	recht := []store.Recht{store.RechtAblesungenAnsehen}
	for _, z := range []*Zugang{
		zugangBeziehung(store.RolleNichtAngemeldet, 0, recht, nil),
		zugangBeziehung(store.RolleMieter, 1, recht, nil),
		zugangBeziehung(store.RolleMieter, 2, recht, nil),
	} {
		db := openTestDB(t)
		sichtbarkeitAblesungen(t, db)
		body := ablesungGet(t, z, db, "/ablesungen", "", handleAblesungenListe)
		for _, m := range []string{"Wärme", "Wallbox", "Strom Wohnung", "Wasser Wohnung", "<td>Wohnung"} {
			if strings.Contains(body, m) {
				t.Errorf("Liste zeigt %q ohne Wohnungsrecht", m)
			}
		}
		if !strings.Contains(body, "Details") {
			t.Error("Liste ohne Ablesungen")
		}
	}
}

// Without the right "Wallboxen" and with only Wohnung 2 nothing in the page,
// source included, names the Zwischenzähler Wallboxen, the cost row "Wallboxen"
// or the charge point of Wohnung 1 (#574).
func TestAblesungDetail_OhneWallboxenKeineAngabeZuWohnung1(t *testing.T) {
	z := zugangBeziehung(store.RolleMieter, 2, []store.Recht{store.RechtAblesungenAnsehen, store.RechtWohnung2}, nil)
	db := openTestDB(t)
	id := sichtbarkeitAblesungen(t, db)
	body := ablesungGet(t, z, db, "/ablesungen/"+strconv.FormatInt(id, 10), strconv.FormatInt(id, 10), handleAblesungDetail)
	for _, m := range []string{
		"Wallboxen", "Zwischenzähler", "keiner Wohnung zugeordnet", "PV-Zuteilung", "Plausibilität", "Einzelzähler",
		"Wallbox Wohnung 1", "davon Wohnung 1", "Zuordnung der Wallbox-Kosten", "Haushalt Wohnung 1", "Wohnung 1 (Rest)", "<td>Wohnung 1</td>",
	} {
		if strings.Contains(body, m) {
			t.Errorf("%q im HTML, want nicht", m)
		}
	}
	if !strings.Contains(body, "<td>Wallbox Wohnung 2</td>") {
		t.Errorf("eigener Anteil \"Wallbox Wohnung 2\" fehlt")
	}
}
