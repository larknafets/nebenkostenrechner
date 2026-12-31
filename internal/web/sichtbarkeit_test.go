package web

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Table test for the Sichtbarkeit module (#293) at its seam: no HTTP, no
// database. Both apartments are rented, so Mieteinnahmen exist wherever the
// viewer may see them.
func TestSichtbareAnsicht_JeRolle(t *testing.T) {
	dd := dashboardData{
		HasAnyData:     true,
		monatsauswahl:  monatsauswahl{Jahr: 2026},
		PeriodenKosten: ohneZuordnung(),
		Apartments: []store.Apartment{
			{ID: 1, Name: "Wohnung 1", Status: store.StatusVermietet},
			{ID: 2, Name: "Wohnung 2", Status: store.StatusVermietet},
		},
	}
	miete := []mieteMonat{
		{Monat: "2026-11-01", Miete: map[int64]float64{1: 300, 2: 712.34}},
	}

	tests := []struct {
		name         string
		zugang       *Zugang
		wohnungen    []int64
		wallboxPV    bool
		mieteinnahme map[int64]float64 // apartment id -> expected sum, absent = nil
	}{
		{"Mieter:in Wohnung 2 ohne Miete", mieterOhneMiete(), []int64{2}, false, nil},
		{"Vermieter:in", vermieterZugang(), []int64{1, 2}, true, map[int64]float64{1: 300, 2: 712.34}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := sichtbareAnsicht(tt.zugang.Zugriff(neueAnfrage(http.MethodGet, "/")), dd, miete, nil)

			if len(v.Cards) != len(tt.wohnungen) || len(v.VerlaufSpalten) != len(tt.wohnungen) {
				t.Fatalf("Cards/Verlauf = %d/%d, want %d each", len(v.Cards), len(v.VerlaufSpalten), len(tt.wohnungen))
			}
			for i, id := range tt.wohnungen {
				c := v.Cards[i]
				if c.ApartmentID != id || v.VerlaufSpalten[i].ApartmentID != id {
					t.Errorf("entry %d: card/verlauf apartment = %d/%d, want %d", i, c.ApartmentID, v.VerlaufSpalten[i].ApartmentID, id)
				}
				want, ok := tt.mieteinnahme[id]
				switch {
				case !ok && c.Mieteinnahmen != nil:
					t.Errorf("Wohnung %d: Mieteinnahmen = %v, want nil", id, *c.Mieteinnahmen)
				case ok && (c.Mieteinnahmen == nil || *c.Mieteinnahmen != want):
					t.Errorf("Wohnung %d: Mieteinnahmen = %v, want %v", id, c.Mieteinnahmen, want)
				}
			}
			if (v.haus("wallbox") != nil) != tt.wallboxPV || (v.haus("pv") != nil) != tt.wallboxPV {
				t.Errorf("Wallbox/PV present = %v/%v, want %v", v.haus("wallbox") != nil, v.haus("pv") != nil, tt.wallboxPV)
			}
			// The heat pump card has no condition, not even a login (#296).
			if v.haus("waermepumpe") == nil {
				t.Error("Wärmepumpe fehlt")
			}
		})
	}
}

// loadDashboardData hands the Miete over as a projection of the loaded
// Datenstand (Abrechnungsmonat and Miete per apartment, #294), so the
// dashboard needs no second query for it.
func TestLoadDashboardData_LiefertMieteProjektion(t *testing.T) {
	db := openTestDB(t)
	row := strings.Replace(fixkostenCSVRow("2026-06-01", "100"), ";2;1;150;90;;800", ";2;1;150;;300;", 1)
	csvText := strings.Join(fixkostenCsvHeader, ";") + "\n" + row + "\n"
	w := httptest.NewRecorder()
	handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, csvText), db))
	if w.Code != http.StatusFound {
		t.Fatalf("import status %d (%s)", w.Code, w.Body.String())
	}

	_, miete, _, err := loadDashboardData(db, wunsch{}, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(miete) != 1 || miete[0].Monat != "2026-06-01" || miete[0].Miete[1] != 300 {
		t.Errorf("Miete projection = %+v, want one entry 2026-06-01 with Wohnung 1 = 300", miete)
	}
}

// The dropdown of the Monatsverlauf lists what the viewer sees, in card
// order; with one entry only the template shows no dropdown (#306).
func TestVerlaufAuswahl(t *testing.T) {
	dd := dashboardData{
		HasAnyData:     true,
		monatsauswahl:  monatsauswahl{Jahr: 2026},
		PeriodenKosten: ohneZuordnung(),
		Apartments: []store.Apartment{
			{ID: 1, Name: "Wohnung 1", Status: store.StatusVermietet},
			{ID: 2, Name: "Wohnung 2", Status: store.StatusVermietet},
		},
	}
	ids := func(z *Zugang) []string {
		var out []string
		for _, o := range verlaufAuswahl(sichtbareAnsicht(z.Zugriff(neueAnfrage(http.MethodGet, "/")), dd, nil, nil)) {
			out = append(out, o.ID)
		}
		return out
	}
	if got, want := ids(vermieterZugang()), []string{"1", "2", "waermepumpe", "wallbox", "pv"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Vermieter:in = %v, want %v", got, want)
	}
	if got, want := ids(mieterOhneMiete()), []string{"2", "waermepumpe"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Mieter:in = %v, want %v", got, want)
	}
	dd.Apartments = nil
	if got, want := ids(mieterOhneMiete()), []string{"waermepumpe"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Mieter:in ohne Wohnungen = %v, want %v", got, want)
	}
}

// haus returns the whole-house entry with the Verlauf id ("waermepumpe",
// "wallbox", "pv"), nil when the view does not carry it.
func (v ansicht) haus(id string) *sichtbarerSimple {
	for i := range v.Haus {
		if v.Haus[i].Verlauf.ID == id {
			return &v.Haus[i]
		}
	}
	return nil
}

// zugriffMitDefaults is the Zugriff of rolle on a database with the default
// Berechtigungen (what a nil Berechtigungen used to stand for).
func zugriffMitDefaults(rolle store.Rolle) Zugriff {
	return zugriffFuer(rolle, matrixAus{b: store.DefaultBerechtigungen()})
}

// A Dashboard that cannot load the Berechtigungen answers 500 like the gates
// do (#323), for a Mieter; a visitor who is not logged in loads none (#671) and
// the Vermieter needs none, both get the page.
func TestDashboard_LadefehlerDerBerechtigungen(t *testing.T) {
	db := openTestDB(t)
	wallboxPVAblesungen(t, db, false)
	fehler := matrixAus{err: errors.New("db weg")}
	for _, tt := range []struct {
		rolle store.Rolle
		want  int
	}{
		{store.RolleMieter, http.StatusInternalServerError},
		{store.RolleNichtAngemeldet, http.StatusOK},
		{RolleVermieter, http.StatusOK},
	} {
		t.Run(string(tt.rolle), func(t *testing.T) {
			logAufnehmen(t)
			h := handleDashboard("dev", "", NewZugang(festeRolle{rolle: tt.rolle}, fehler))
			w := httptest.NewRecorder()
			h(w, requestWithDB(httptest.NewRequest(http.MethodGet, "/dashboard", nil), db))
			if w.Code != tt.want {
				t.Errorf("status %d, want %d (%s)", w.Code, tt.want, w.Body.String())
			}
		})
	}
}
