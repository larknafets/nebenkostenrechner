package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The number rule of the CSV import and export (#539): no thousands
// separator, "." or "," as decimal separator, a bad cell is rejected with
// line, field and value and nothing is imported.

// kaputteZahlen are cells that must be rejected in every CSV.
var kaputteZahlen = []string{"1.234,50", "1.2.3", "1e3", "NaN", "Inf", "1 000"}

func TestAblesungenImport_Zahlenformat(t *testing.T) {
	for raw, want := range map[string]float64{"12,50": 12.5, "12.50": 12.5, "2345,43": 2345.43, "-1,5": -1.5, "0,125": 0.125} {
		rows, err := parseImportCSV(strings.NewReader(strings.Join(csvHeader, ";") + "\n" + csvRow("2026-06-01", raw) + "\n"))
		if err != nil {
			t.Errorf("%q: %v", raw, err)
			continue
		}
		if got := rows[0].input.Readings["strom_gesamt"]; got != want {
			t.Errorf("%q gelesen als %v, want %v", raw, got, want)
		}
	}
	for _, bad := range kaputteZahlen {
		t.Run(bad, func(t *testing.T) {
			db := openTestDB(t)
			csvText := strings.Join(csvHeader, ";") + "\n" + csvRow("2026-06-01", "100") + "\n" + csvRow("2026-07-01", bad) + "\n"
			w := httptest.NewRecorder()
			handleImportCSV()(w, requestWithDB(csvUploadRequest(t, csvText), db))
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", w.Code)
			}
			for _, want := range []string{"Zeile 3", "strom_gesamt", `"` + bad + `"`} {
				if !strings.Contains(w.Body.String(), want) {
					t.Errorf("Meldung %q enthält %q nicht", w.Body.String(), want)
				}
			}
			if ps, _ := store.AllPeriods(db); len(ps) != 0 {
				t.Errorf("%d Ablesungen importiert, want 0", len(ps))
			}
		})
	}
}

func TestAblesungenCSV_HinUndRueckOhneTausenderpunkt(t *testing.T) {
	db := openTestDB(t)
	in := seedPeriodInput()
	in.Readings["strom_gesamt"] = 12345.67
	in.Readings["wasser_gesamt"] = 1234.5
	if _, err := store.CreatePeriod(db, in); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handleExportCSV()(w, requestWithDB(httptest.NewRequest(http.MethodGet, "/ablesungen/export.csv", nil), db))
	body := w.Body.String()
	if strings.Contains(body, ".") || !strings.Contains(body, "12345,67") {
		t.Fatalf("Export enthält einen Punkt oder 12345,67 nicht: %q", body)
	}

	db2 := openTestDB(t)
	w = httptest.NewRecorder()
	handleImportCSV()(w, requestWithDB(csvUploadRequest(t, body), db2))
	if w.Code != http.StatusFound {
		t.Fatalf("status = %d (%s)", w.Code, w.Body.String())
	}
	ps, err := store.RecentPeriodReadings(db2, 10)
	if err != nil || len(ps) != 1 {
		t.Fatalf("AllPeriods = %v, %v", ps, err)
	}
	if got := ps[0].Readings["strom_gesamt"]; got != 12345.67 {
		t.Errorf("strom_gesamt = %v, want 12345.67", got)
	}
	if got := ps[0].Readings["wasser_gesamt"]; got != 1234.5 {
		t.Errorf("wasser_gesamt = %v, want 1234.5", got)
	}
}

func TestFixkostenImport_Zahlenformat(t *testing.T) {
	import1 := func(wert string) (*httptest.ResponseRecorder, *store.FixkostenEingabeDetails) {
		db := openTestDB(t)
		csvText := strings.Join(fixkostenCsvHeader, ";") + "\n" + fixkostenCSVRow("2026-06-01", "100") + "\n" +
			strings.Replace(fixkostenCSVRow("2026-07-01", "100"), ";100;", ";"+wert+";", 1) + "\n"
		w := httptest.NewRecorder()
		handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, csvText), db))
		alle, _ := store.AllFixkostenEingabenDetails(db)
		if w.Code == http.StatusFound {
			return w, alle[len(alle)-1]
		}
		if len(alle) != 0 {
			t.Errorf("%d Eingaben importiert, want 0", len(alle))
		}
		return w, nil
	}
	for raw, want := range map[string]float64{"12,50": 12.5, "12.50": 12.5, "2345,43": 2345.43, "-1,5": -1.5} {
		w, d := import1(raw)
		if d == nil {
			t.Errorf("%q: status %d (%s)", raw, w.Code, w.Body.String())
			continue
		}
		if got := d.Werte[store.KostenpositionDefaults[0].ID].Wert; got != want {
			t.Errorf("%q gelesen als %v, want %v", raw, got, want)
		}
	}
	for _, bad := range kaputteZahlen {
		w, _ := import1(bad)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%q: status = %d, want 400", bad, w.Code)
		}
		want := "Zeile 3: ungültiger Wert für " + store.KostenpositionDefaults[0].Label + `: "` + bad + `"`
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("%q: Meldung %q enthält %q nicht", bad, w.Body.String(), want)
		}
	}
}

func TestFixkostenCSV_HinUndRueckOhneTausenderpunkt(t *testing.T) {
	db := openTestDB(t)
	in := seedFixkostenInput("2026-06-01")
	kd := store.KostenpositionDefaults[0]
	in.Werte[kd.ID] = store.FixkostenPositionWert{Logik: kd.Logik, Typ: kd.Typ, Wert: 2345.43}
	in.Abschlag = map[int64]float64{1: 1500.5, 2: 90}
	if _, err := store.CreateFixkostenEingabe(db, in); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handleExportFixkostenCSV()(w, requestWithDB(httptest.NewRequest(http.MethodGet, "/fixkosten/export.csv", nil), db))
	body := w.Body.String()
	if strings.Contains(body, ".") || !strings.Contains(body, "2345,43") || !strings.Contains(body, "1500,5") {
		t.Fatalf("Export enthält einen Punkt oder die Werte nicht: %q", body)
	}

	db2 := openTestDB(t)
	w = httptest.NewRecorder()
	handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, body), db2))
	if w.Code != http.StatusFound {
		t.Fatalf("status = %d (%s)", w.Code, w.Body.String())
	}
	d := zeigeEinzigeEingabe(t, db2)
	if got := d.Werte[kd.ID].Wert; got != 2345.43 {
		t.Errorf("Wert = %v, want 2345.43", got)
	}
	if got := d.Abschlag[1]; got != 1500.5 {
		t.Errorf("Abschlag = %v, want 1500.5", got)
	}
}

func TestFixkostenImport_LeereZelleBleibtNichtErfasst(t *testing.T) {
	db := openTestDB(t)
	// The Miete cell of Wohnung 1 is empty in fixkostenCSVRow.
	csvText := strings.Join(fixkostenCsvHeader, ";") + "\n" + fixkostenCSVRow("2026-06-01", "100") + "\n"
	w := httptest.NewRecorder()
	handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, csvText), db))
	if w.Code != http.StatusFound {
		t.Fatalf("status = %d (%s)", w.Code, w.Body.String())
	}
	if _, ok := zeigeEinzigeEingabe(t, db).Miete[1]; ok {
		t.Error("leere Miete wurde als erfasst gelesen")
	}
}

func TestSonderkostenImport_Zahlenformat(t *testing.T) {
	for raw, want := range map[string]float64{"12,50": 12.5, "12.50": 12.5, "2345,43": 2345.43} {
		mux, c, alle := skImportMux(t)
		w := postSonderkostenImport(t, mux, c, skKopf+"\n2026-10-01;X;;Reparatur;;;"+raw+";Haus;0;\n")
		if w.Code != http.StatusFound || len(alle()) != 1 || alle()[0].Betrag != want {
			t.Errorf("%q: status %d, gelesen %+v, want %v (%s)", raw, w.Code, alle(), want, w.Body)
		}
	}
	for _, bad := range kaputteZahlen {
		mux, c, alle := skImportMux(t)
		w := postSonderkostenImport(t, mux, c, skKopf+"\n2026-10-01;X;;Reparatur;;;10;Haus;0;\n2026-10-01;Y;;Reparatur;;;"+bad+";Haus;0;\n")
		if w.Code != http.StatusBadRequest {
			t.Errorf("%q: status %d, want 400", bad, w.Code)
		}
		for _, want := range []string{"Zeile 3", "Betrag", `"` + bad + `"`} {
			if !strings.Contains(w.Body.String(), want) {
				t.Errorf("%q: Meldung %q enthält %q nicht", bad, w.Body, want)
			}
		}
		if n := len(alle()); n != 0 {
			t.Errorf("%q: %d Einträge gespeichert, want 0", bad, n)
		}
	}
}

func TestSonderkostenCSV_HinUndRueckOhneTausenderpunkt(t *testing.T) {
	mux, _ := sonderkostenMux(t, store.Sonderkosten{Monat: "2026-10-01", Betreff: "Dach", Art: store.ArtReparatur, Betrag: 12345.67, Objekt: store.ObjektHaus})
	c := loginCookies(t, mux, "vermieter", "geheim")
	body := getMitCookies(t, mux, "/sonderkosten/export.csv", c).Body.String()
	if strings.Contains(body, ".") || !strings.Contains(body, "12345,67") {
		t.Fatalf("Export enthält einen Punkt oder 12345,67 nicht: %q", body)
	}

	mux2, c2, alle := skImportMux(t)
	w := postSonderkostenImport(t, mux2, c2, body)
	if w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body)
	}
	if got := alle(); len(got) != 1 || got[0].Betrag != 12345.67 {
		t.Errorf("importiert %+v, want Betrag 12345.67", got)
	}
}
