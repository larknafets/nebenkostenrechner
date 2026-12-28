package web

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// TestFixkostenFormular_UngueltigeFelderMeldungen pins the German messages and
// the status code the form answers for fields the store's Validate rejects.
func TestFixkostenFormular_UngueltigeFelderMeldungen(t *testing.T) {
	db := openTestDB(t)
	first := strconv.FormatInt(store.KostenpositionDefaults[0].ID, 10)
	label := store.KostenpositionDefaults[0].Label

	for _, c := range []struct {
		name string
		set  func(v url.Values)
		want string
	}{
		{"Logik", func(v url.Values) { v.Set("logik_"+first, "x") }, "ungültige Berechnungslogik für " + label},
		{"Typ", func(v url.Values) { v.Set("typ_"+first, "x") }, "ungültiger Typ für " + label},
		{"Personenzahl", func(v url.Values) { v.Set("personen_1", "-1") }, "ungültige Personenzahl für "},
	} {
		t.Run(c.name, func(t *testing.T) {
			form := fixkostenForm("2026-09")
			c.set(form)
			req := httptest.NewRequest(http.MethodPost, "/fixkosten", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			handleCreateFixkosten()(w, requestWithDB(req, db))
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
			}
			if !strings.Contains(w.Body.String(), c.want) {
				t.Errorf("body = %q, want it to contain %q", w.Body.String(), c.want)
			}
		})
	}
}

// TestHandleImportFixkostenCSV_UngueltigeFelderMeldungen pins status code, line
// number and German text for the fields the store's Validate rejects.
func TestHandleImportFixkostenCSV_UngueltigeFelderMeldungen(t *testing.T) {
	kd := store.KostenpositionDefaults[0]
	zeile := func(monat, logik, typ string) string {
		cells := []string{monat, logik, typ, "100"}
		for _, k := range store.KostenpositionDefaults[1:] {
			cells = append(cells, k.Logik, k.Typ, "100")
		}
		return strings.Join(append(cells, "2", "1", "150", "90", "", "800"), ";") + ";" + fixkostenCSVPreiseTail + ";;"
	}
	for _, c := range []struct {
		name, row, want string
	}{
		{"Monat", zeile("2026-06", kd.Logik, kd.Typ), `Zeile 2: ungültiger Monat "2026-06" (Format JJJJ-MM-01)`},
		{"Logik", zeile("2026-06-01", "x", kd.Typ), `Zeile 2: ungültige Berechnungslogik für ` + kd.Label + `: "x"`},
		{"Typ", zeile("2026-06-01", kd.Logik, "y"), `Zeile 2: ungültiger Typ für ` + kd.Label + `: "y"`},
		{"Personenzahl keine Zahl", fixkostenCSVRowMitPersonen("2026-06-01", "abc", "1"), `Zeile 2: ungültige Personenzahl für Wohnung 1: "abc"`},
		{"Personenzahl zu viele Nachkommastellen", fixkostenCSVRowMitPersonen("2026-06-01", "1,255", "1"), `Zeile 2: ungültige Personenzahl für Wohnung 1: "1,255" (Personenzahl darf höchstens 2 Nachkommastellen haben)`},
		{"Personenzahl", fixkostenCSVRowMitPersonen("2026-06-01", "-1", "1"), `Zeile 2: ungültige Personenzahl für Wohnung 1: "-1" (Personenzahl darf nicht negativ sein)`},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := openTestDB(t)
			csvText := strings.Join(fixkostenCsvHeader, ";") + "\n" + c.row + "\n"
			w := httptest.NewRecorder()
			handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, csvText), db))
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
			}
			if !strings.Contains(w.Body.String(), c.want) {
				t.Errorf("body = %q, want it to contain %q", w.Body.String(), c.want)
			}
		})
	}
}

// gespeicherterZahlenwert reads the number a field kind of the regeln tests
// ("Wert", "Personen", "Abschlag", "Miete" or a price name) holds in the
// stored Eingabe, so a boundary test can prove the value was persisted.
func gespeicherterZahlenwert(t *testing.T, d *store.FixkostenEingabeDetails, name string) float64 {
	t.Helper()
	var v float64
	var ok bool
	preis := func(p *float64) {
		if p != nil {
			v, ok = *p, true
		}
	}
	switch name {
	case "Wert":
		w, found := d.Werte[store.KostenpositionDefaults[0].ID]
		v, ok = w.Wert, found
	case "Personen":
		v, ok = d.Personen[2]
	case "Personen Wohnung 1":
		v, ok = d.Personen[1]
	case "Abschlag":
		v, ok = d.Abschlag[2]
	case "Abschlag Wohnung 1":
		v, ok = d.Abschlag[1]
	case "Miete":
		v, ok = d.Miete[2]
	case "Strompreis", "Preis":
		preis(d.Strompreis)
	case "Einspeisung":
		preis(d.EinspeisungPreis)
	case "Frischwasser":
		preis(d.FrischwasserPreis)
	case "Abwasser":
		preis(d.AbwasserPreis)
	default:
		t.Fatalf("unknown field kind %q", name)
	}
	if !ok {
		t.Fatalf("%s is not stored", name)
	}
	return v
}

// zeigeEinzigeEingabe loads the one Eingabe in the database.
func zeigeEinzigeEingabe(t *testing.T, db *sql.DB) *store.FixkostenEingabeDetails {
	t.Helper()
	alle, err := store.AllFixkostenEingabenDetails(db)
	if err != nil || len(alle) != 1 {
		t.Fatalf("AllFixkostenEingabenDetails: %v, %d Eingaben, want 1", err, len(alle))
	}
	return alle[0]
}

// TestFixkostenFormular_ZahlenfelderGrenzen: every number field of the form
// must be finite and at most 1.000.000 in absolute value (#519). The answer
// is 400 with the field and the Wohnung, nothing is saved. NaN used to end in
// a 500 for the Kostenposition-Wert, Abschlag and Miete.
func TestFixkostenFormular_ZahlenfelderGrenzen(t *testing.T) {
	first := strconv.FormatInt(store.KostenpositionDefaults[0].ID, 10)
	label := store.KostenpositionDefaults[0].Label
	apartments, err := store.Apartments(openTestDB(t))
	if err != nil {
		t.Fatal(err)
	}
	wohnung2 := apartments[1].Name

	felder := []struct{ name, key, want string }{
		{"Wert", "wert_" + first, "ungültiger Wert für " + label},
		{"Personen", "personen_2", "ungültige Personenzahl für " + wohnung2},
		{"Abschlag", "abschlag_2", "ungültiger Abschlag für " + wohnung2},
		{"Miete", "miete_2", "ungültige Miete für " + wohnung2},
		{"Strompreis", "strompreis", ""},
		{"Einspeisung", "einspeisung_preis", ""},
		{"Frischwasser", "frischwasser_preis", ""},
		{"Abwasser", "abwasser_preis", ""},
	}
	for _, f := range felder {
		for _, bad := range []string{"NaN", "Inf", "-Inf", "1e308", "-1e308", "1000000.01", "-1000000.01"} {
			t.Run(f.name+" "+bad, func(t *testing.T) {
				db := openTestDB(t)
				form := fixkostenForm("2026-09")
				form.Set(f.key, bad)
				req := httptest.NewRequest(http.MethodPost, "/fixkosten", strings.NewReader(form.Encode()))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				w := httptest.NewRecorder()
				handleCreateFixkosten()(w, requestWithDB(req, db))
				if w.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400 (body %q)", w.Code, w.Body.String())
				}
				if f.want != "" && !strings.Contains(w.Body.String(), f.want) {
					t.Errorf("body = %q, want it to contain %q", w.Body.String(), f.want)
				}
				if alle, _ := store.AllFixkostenEingaben(db); len(alle) != 0 {
					t.Errorf("%d Eingaben gespeichert, want 0", len(alle))
				}
			})
		}
		t.Run(f.name+" Grenze", func(t *testing.T) {
			db := openTestDB(t)
			form := fixkostenForm("2026-09")
			form.Set(f.key, "1000000")
			req := httptest.NewRequest(http.MethodPost, "/fixkosten", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			handleCreateFixkosten()(w, requestWithDB(req, db))
			if w.Code != http.StatusFound {
				t.Fatalf("status = %d, want success (body %q)", w.Code, w.Body.String())
			}
			if got := gespeicherterZahlenwert(t, zeigeEinzigeEingabe(t, db), f.name); got != 1000000 {
				t.Errorf("stored %s = %v, want 1000000", f.name, got)
			}
		})
	}
}

// TestHandleImportFixkostenCSV_ZahlenfelderGrenzen: the same finite and
// 1.000.000 rule as in the form (#519), per field kind, with line and field
// in the message, nothing is imported.
func TestHandleImportFixkostenCSV_ZahlenfelderGrenzen(t *testing.T) {
	kd := store.KostenpositionDefaults[0]
	// A valid row with one cell replaced: the value after the Kostenposition,
	// a Personen/Abschlag/Miete cell or a price.
	row := func(ersetze func(r string) string) string {
		return ersetze(fixkostenCSVRow("2026-06-01", "100"))
	}
	felder := []struct {
		name string
		set  func(bad string) string
		want string
	}{
		{"Wert", func(b string) string {
			return strings.Replace(fixkostenCSVRow("2026-06-01", "100"), ";100;", ";"+b+";", 1)
		}, "ungültiger Wert für " + kd.Label},
		{"Personen", func(b string) string {
			return row(func(r string) string { return strings.Replace(r, "2;1;150;90;;800", b+";1;150;90;;800", 1) })
		}, "ungültige Personenzahl für Wohnung 1"},
		{"Abschlag", func(b string) string {
			return row(func(r string) string { return strings.Replace(r, "2;1;150;90;;800", "2;1;"+b+";90;;800", 1) })
		}, "ungültiger Abschlag für Wohnung 1"},
		{"Miete", func(b string) string {
			return row(func(r string) string { return strings.Replace(r, "2;1;150;90;;800", "2;1;150;90;;"+b, 1) })
		}, "ungültige Miete für Wohnung 2"},
		{"Preis", func(b string) string {
			return row(func(r string) string {
				return strings.Replace(r, fixkostenCSVPreiseTail, b+";0,08;1,5;2;je_wohnung;;;1", 1)
			})
		}, "ungültiger Preis für "},
	}
	post := func(db *sql.DB, csvRow string) *httptest.ResponseRecorder {
		csvText := strings.Join(fixkostenCsvHeader, ";") + "\n" + csvRow + "\n"
		w := httptest.NewRecorder()
		handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, csvText), db))
		return w
	}
	for _, f := range felder {
		for _, bad := range []string{"NaN", "Inf", "-Inf", "1e308", "-1e308", "1000000,01"} {
			t.Run(f.name+" "+bad, func(t *testing.T) {
				db := openTestDB(t)
				w := post(db, f.set(bad))
				if w.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400 (body %q)", w.Code, w.Body.String())
				}
				if !strings.Contains(w.Body.String(), "Zeile 2: "+f.want) {
					t.Errorf("body = %q, want it to contain %q", w.Body.String(), "Zeile 2: "+f.want)
				}
				if alle, _ := store.AllFixkostenEingaben(db); len(alle) != 0 {
					t.Errorf("%d Eingaben importiert, want 0", len(alle))
				}
			})
		}
		t.Run(f.name+" Grenze", func(t *testing.T) {
			db := openTestDB(t)
			if w := post(db, f.set("1000000")); w.Code != http.StatusFound {
				t.Fatalf("status = %d, want 302 (body %q)", w.Code, w.Body.String())
			}
			// The CSV row sets Personen and Abschlag of Wohnung 1.
			name := f.name
			if name == "Personen" || name == "Abschlag" {
				name += " Wohnung 1"
			}
			if got := gespeicherterZahlenwert(t, zeigeEinzigeEingabe(t, db), name); got != 1000000 {
				t.Errorf("stored %s = %v, want 1000000", name, got)
			}
		})
	}
	t.Run("Abschlag minus 1000000 an der Grenze", func(t *testing.T) {
		db := openTestDB(t)
		if w := post(db, felder[2].set("-1000000")); w.Code != http.StatusFound {
			t.Fatalf("status = %d, want 302 (body %q)", w.Code, w.Body.String())
		}
		if got := gespeicherterZahlenwert(t, zeigeEinzigeEingabe(t, db), "Abschlag Wohnung 1"); got != -1000000 {
			t.Errorf("stored Abschlag = %v, want -1000000", got)
		}
	})
	t.Run("negativer Abschlag bleibt erlaubt", func(t *testing.T) {
		db := openTestDB(t)
		if w := post(db, felder[2].set("-50")); w.Code != http.StatusFound {
			t.Fatalf("status = %d, want 302 (body %q)", w.Code, w.Body.String())
		}
	})
}

// TestFixkostenAendern_ZahlenfelderGrenzen: the edit path applies the same
// rule as create (#519). A bad number is answered with 400 and the stored
// Eingabe stays unchanged; -1000000 as Abschlag is accepted at the boundary.
func TestFixkostenAendern_ZahlenfelderGrenzen(t *testing.T) {
	first := strconv.FormatInt(store.KostenpositionDefaults[0].ID, 10)
	seed := func(t *testing.T) (*sql.DB, int64) {
		t.Helper()
		db := openTestDB(t)
		req := httptest.NewRequest(http.MethodPost, "/fixkosten", strings.NewReader(fixkostenForm("2026-09").Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		handleCreateFixkosten()(w, requestWithDB(req, db))
		if w.Code != http.StatusFound {
			t.Fatalf("seed status = %d (%s)", w.Code, w.Body.String())
		}
		alle, err := store.AllFixkostenEingaben(db)
		if err != nil || len(alle) != 1 {
			t.Fatalf("seed: %v, %d Eingaben", err, len(alle))
		}
		return db, alle[0].ID
	}
	for _, key := range []string{"wert_" + first, "personen_2", "abschlag_2", "miete_2", "strompreis"} {
		for _, bad := range []string{"NaN", "Inf", "1e308"} {
			t.Run(key+" "+bad, func(t *testing.T) {
				db, id := seed(t)
				vorher, err := store.GetFixkostenEingabeDetails(db, id)
				if err != nil || vorher == nil {
					t.Fatalf("details: %v", err)
				}
				form := fixkostenForm("2026-09")
				form.Set(key, bad)
				w := fixkostenPost(t, db, handleUpdateFixkosten(), "/fixkosten/x", id, form)
				if w.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400 (body %q)", w.Code, w.Body.String())
				}
				nachher, err := store.GetFixkostenEingabeDetails(db, id)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(vorher, nachher) {
					t.Errorf("Eingabe geändert: vorher %+v, nachher %+v", vorher, nachher)
				}
			})
		}
	}
	t.Run("Abschlag minus 1000000 an der Grenze", func(t *testing.T) {
		db, id := seed(t)
		form := fixkostenForm("2026-09")
		form.Set("abschlag_2", "-1000000")
		w := fixkostenPost(t, db, handleUpdateFixkosten(), "/fixkosten/x", id, form)
		if w.Code != http.StatusFound {
			t.Fatalf("status = %d, want 302 (body %q)", w.Code, w.Body.String())
		}
		if got := gespeicherterZahlenwert(t, zeigeEinzigeEingabe(t, db), "Abschlag"); got != -1000000 {
			t.Errorf("stored Abschlag = %v, want -1000000", got)
		}
	})
}

// TestFixkostenFormular_AbschlagMinusGrenze: a negative Abschlag at the
// boundary is accepted when creating through the form.
func TestFixkostenFormular_AbschlagMinusGrenze(t *testing.T) {
	db := openTestDB(t)
	form := fixkostenForm("2026-09")
	form.Set("abschlag_2", "-1000000")
	req := httptest.NewRequest(http.MethodPost, "/fixkosten", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	handleCreateFixkosten()(w, requestWithDB(req, db))
	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302 (body %q)", w.Code, w.Body.String())
	}
}
