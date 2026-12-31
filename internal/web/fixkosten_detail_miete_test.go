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

// Tests for #281 and #541: the Fixkosten detail page shows the Miete of a
// rented apartment only with the right Miete, the row of an apartment only
// with its Wohnungsrecht.

func fixkostenDetailHTML(t *testing.T, db *sql.DB, a *Zugang, id int64) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/fixkosten/"+strconv.FormatInt(id, 10), nil)
	req.SetPathValue("id", strconv.FormatInt(id, 10))
	w := httptest.NewRecorder()
	handleFixkostenDetail(a)(w, requestWithDB(req, db))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", w.Code, w.Body.String())
	}
	return w.Body.String()
}

func mieteDetailEingabe(t *testing.T, db *sql.DB, monat string, miete map[int64]float64) int64 {
	t.Helper()
	in := seedFixkostenInput(monat)
	in.Miete = miete
	id, err := store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatalf("CreateFixkostenEingabe: %v", err)
	}
	return id
}

// apartmentRow returns the <tr> of the top table that starts with name.
func apartmentRow(t *testing.T, body, name string) string {
	t.Helper()
	i := strings.Index(body, "<tr><td>"+name+"</td>")
	if i < 0 {
		t.Fatalf("Zeile %q fehlt", name)
	}
	j := strings.Index(body[i:], "</tr>")
	return body[i : i+j]
}

func TestFixkostenDetail_MieteNurBeiVermietung(t *testing.T) {
	db := openTestDB(t)
	// Wohnung 1 is Eigennutzung: a stored Miete must stay hidden.
	id := mieteDetailEingabe(t, db, "2026-01-01", map[int64]float64{1: 555.55, 2: 712.34})
	body := fixkostenDetailHTML(t, db, vermieterZugang(), id)

	if !strings.Contains(body, "<th>Miete</th>") {
		t.Error("Spalte Miete fehlt")
	}
	if row := apartmentRow(t, body, "Wohnung 2"); !strings.Contains(row, "712,34") {
		t.Errorf("Wohnung 2 ohne Miete 712,34: %s", row)
	}
	if strings.Contains(body, "555,55") {
		t.Error("Miete der Eigennutzung sichtbar")
	}
}

func TestFixkostenDetail_MieteNullUndNichtErfasst(t *testing.T) {
	db := openTestDB(t)
	zero := mieteDetailEingabe(t, db, "2026-01-01", map[int64]float64{2: 0})
	old := mieteDetailEingabe(t, db, "2026-02-01", nil)

	if row := apartmentRow(t, fixkostenDetailHTML(t, db, vermieterZugang(), zero), "Wohnung 2"); !strings.HasSuffix(row, "<td>0,00&nbsp;€</td>") {
		t.Errorf("erfasste 0 nicht als 0,00 €: %s", row)
	}
	row := apartmentRow(t, fixkostenDetailHTML(t, db, vermieterZugang(), old), "Wohnung 2")
	if !strings.HasSuffix(row, "<td>–</td>") {
		t.Errorf("nicht erfasste Miete nicht als Strich: %s", row)
	}
}

func TestFixkostenDetail_EigennutzungZelleLeer(t *testing.T) {
	db := openTestDB(t)
	id := mieteDetailEingabe(t, db, "2026-01-01", map[int64]float64{1: 555.55, 2: 712.34})
	row := apartmentRow(t, fixkostenDetailHTML(t, db, vermieterZugang(), id), "Wohnung 1")
	if !strings.HasSuffix(row, "<td></td>") {
		t.Errorf("Zelle der Eigennutzung nicht leer: %s", row)
	}
}

// zugangMit is a Zugang for rolle that holds exactly rechte. A Mieter is the
// one of Wohnung 2: Miete and Einmalzahlung exist for the own apartment only.
func zugangMit(rolle store.Rolle, rechte ...store.Recht) *Zugang {
	f := festeRolle{rolle: rolle, sitz: rolle != store.RolleNichtAngemeldet}
	if rolle == store.RolleMieter {
		f.wohnung = 2
	}
	return NewZugang(f, matrixAus{b: berechtigtMit(rolle, rechte...)})
}

// Without the right Miete the amount stays out of the HTML, also for a
// Mieter:in who sees the row of Wohnung 2.
func TestFixkostenDetail_MieteOhneRechtNichtImHTML(t *testing.T) {
	db := openTestDB(t)
	mietet(t, db, 2)
	id := mieteDetailEingabe(t, db, "2026-01-01", map[int64]float64{2: 712.34})
	body := fixkostenDetailHTML(t, db, mieterOhneMiete(), id)
	if strings.Contains(body, "Eingabe korrigieren") {
		t.Fatal("Mieter:in gilt als Vermieter:in, Test prüft nichts")
	}
	if strings.Contains(body, "712,34") {
		t.Error("Miete ohne Recht im HTML")
	}
	if row := apartmentRow(t, body, "Wohnung 2"); !strings.HasSuffix(row, "<td></td>") {
		t.Errorf("Mietzelle ohne Recht nicht leer: %s", row)
	}
}

// For a Mieter:in, with and without Recht Miete: the row of the own apartment
// only, its Miete only with that right. Matching runs through the apartment id,
// not through the position.
func TestFixkostenDetail_WohnungszeileUndMieteJeRolle(t *testing.T) {
	for _, rolle := range []store.Rolle{store.RolleMieter} {
		for _, tt := range []struct {
			name   string
			rechte []store.Recht
			miet   bool
		}{
			{"ohne Rechte", nil, false},
			{"mit Recht Miete", []store.Recht{store.RechtMiete}, true},
		} {
			t.Run(string(rolle)+" "+tt.name, func(t *testing.T) {
				db := openTestDB(t)
				mietet(t, db, 2)
				id := mieteDetailEingabe(t, db, "2026-01-01", map[int64]float64{1: 555.55, 2: 712.34})
				body := fixkostenDetailHTML(t, db, zugangMit(rolle, tt.rechte...), id)

				if !strings.Contains(body, "<th>Miete</th>") {
					t.Error("Spaltenkopf Miete fehlt trotz sichtbarer Zeile")
				}
				has2 := strings.Contains(body, "<tr><td>Wohnung 2</td>")
				has1 := strings.Contains(body, "<tr><td>Wohnung 1</td>")
				if !has2 || has1 {
					t.Fatalf("Zeile W1/W2 = %v/%v, want false/true", has1, has2)
				}
				row := apartmentRow(t, body, "Wohnung 2")
				if !strings.Contains(row, "90,00") {
					t.Errorf("Abschlag fehlt: %s", row)
				}
				if got := strings.Contains(row, "712,34"); got != tt.miet {
					t.Errorf("Miete sichtbar = %v, want %v: %s", got, tt.miet, row)
				}
				if strings.Contains(body, "555,55") || strings.Contains(body, "150,00&nbsp;€</td><td>") {
					t.Error("Beträge der unsichtbaren Wohnung 1 im HTML")
				}
			})
		}
	}
}

// The Vermieter sees every row and the Miete without any stored right.
func TestFixkostenDetail_VermieterSiehtAlles(t *testing.T) {
	db := openTestDB(t)
	id := mieteDetailEingabe(t, db, "2026-01-01", map[int64]float64{2: 712.34})
	body := fixkostenDetailHTML(t, db, zugangMit(RolleVermieter), id)
	apartmentRow(t, body, "Wohnung 1")
	if row := apartmentRow(t, body, "Wohnung 2"); !strings.Contains(row, "712,34") {
		t.Errorf("Vermieter ohne Miete: %s", row)
	}
}

// The helper "visible Wohnung by ID" asks Zugriff.Sichtbar, never a position.
func TestSichtbareWohnungPerID(t *testing.T) {
	aps := []store.Apartment{{ID: 2, Name: "B"}, {ID: 1, Name: "A"}, {ID: 9, Name: "X"}}
	z := zugangBeziehung(1, nil).Zugriff(neueAnfrage(http.MethodGet, "/"))
	if a, ok := sichtbareWohnungPerID(z, aps, 1); !ok || a.Name != "A" {
		t.Errorf("Wohnung 1 = %v, %v", a, ok)
	}
	if _, ok := sichtbareWohnungPerID(z, aps, 2); ok {
		t.Error("die andere Wohnung 2 sichtbar")
	}
	if _, ok := sichtbareWohnungPerID(z, aps, 9); ok {
		t.Error("fremde Wohnung 9 sichtbar für Mieter")
	}
	if _, ok := sichtbareWohnungPerID(zugriffFuer(RolleVermieter, matrixAus{}), aps, 3); ok {
		t.Error("unbekannte ID gefunden")
	}
}
