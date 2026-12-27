package web

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// fixkosten_einmalzahlung_csv_test.go covers the Einmalzahlung columns of the
// Fixkosten CSV (#560) at the handler seam: import, export and round trip.
// In the test database Wohnung 1 is Eigennutzung and Wohnung 2 rented.

// csvEinmalzahlungRow is a row with the Einmalzahlung cells of Wohnung 1 and 2.
func csvEinmalzahlungRow(e1, e2 string) string {
	return strings.TrimSuffix(fixkostenCSVRow("2026-06-01", "100"), ";;") + ";" + e1 + ";" + e2
}

func importFixkostenCSV(t *testing.T, db *sql.DB, csvText string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, csvText), db))
	return w
}

func exportFixkostenCSV(db *sql.DB) string {
	w := httptest.NewRecorder()
	handleExportFixkostenCSV()(w, requestWithDB(httptest.NewRequest(http.MethodGet, "/fixkosten/export.csv", nil), db))
	return w.Body.String()
}

func TestFixkostenCSV_ImportEinmalzahlung(t *testing.T) {
	for _, c := range []struct {
		zelle string
		want  float64
		da    bool
	}{
		{"240,5", 240.5, true},
		{"-240,50", -240.5, true},
		{"12.345", 12.35, true},
		{"", 0, false},
		{"0", 0, false},
		{"0,004", 0, false},
	} {
		db := openTestDB(t)
		w := importFixkostenCSV(t, db, strings.Join(fixkostenCsvHeader, ";")+"\n"+csvEinmalzahlungRow("", c.zelle)+"\n")
		if w.Code != http.StatusFound {
			t.Fatalf("%q: status %d (%s)", c.zelle, w.Code, w.Body.String())
		}
		all, _ := store.AllFixkostenEingabenDetails(db)
		got, da := all[0].Einmalzahlung[2]
		if da != c.da || got != c.want {
			t.Errorf("%q: Einmalzahlung = %v (da %v), want %v (da %v)", c.zelle, got, da, c.want, c.da)
		}
	}
}

func TestFixkostenCSV_ImportEinmalzahlungUngueltigSpeichertNichts(t *testing.T) {
	for _, bad := range []string{"NaN", "Inf", "1e308", "1000000,01", "-1000000,01", "abc"} {
		db := openTestDB(t)
		w := importFixkostenCSV(t, db, strings.Join(fixkostenCsvHeader, ";")+"\n"+csvEinmalzahlungRow("", bad)+"\n")
		if w.Code != http.StatusBadRequest {
			t.Errorf("%q: status %d, want 400", bad, w.Code)
		}
		if !strings.Contains(w.Body.String(), "Einmalzahlung") {
			t.Errorf("%q: body %q nennt die Einmalzahlung nicht", bad, w.Body.String())
		}
		if all, _ := store.AllFixkostenEingaben(db); len(all) != 0 {
			t.Errorf("%q: %d Eingaben gespeichert, want 0", bad, len(all))
		}
	}
}

func TestFixkostenCSV_ImportEinmalzahlungEigennutzung(t *testing.T) {
	db := openTestDB(t)
	w := importFixkostenCSV(t, db, strings.Join(fixkostenCsvHeader, ";")+"\n"+csvEinmalzahlungRow("50", "")+"\n")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"Zeile 2", "Einmalzahlung", "Eigennutzung", "Stammdaten müssen zuerst wiederhergestellt werden"} {
		if !strings.Contains(body, want) {
			t.Errorf("Meldung %q enthält %q nicht", body, want)
		}
	}
	if all, _ := store.AllFixkostenEingaben(db); len(all) != 0 {
		t.Errorf("%d Eingaben gespeichert, want 0", len(all))
	}

	// An empty cell and a 0 are fine for the Eigennutzung apartment.
	for _, ok := range []string{"", "0"} {
		db := openTestDB(t)
		if w := importFixkostenCSV(t, db, strings.Join(fixkostenCsvHeader, ";")+"\n"+csvEinmalzahlungRow(ok, "")+"\n"); w.Code != http.StatusFound {
			t.Errorf("%q: status %d (%s), want 302", ok, w.Code, w.Body.String())
		}
	}
}

func TestFixkostenCSV_ImportAlteDateiOhneEinmalzahlung(t *testing.T) {
	db := openTestDB(t)
	alt := fixkostenCsvHeader[:len(fixkostenCsvHeader)-2]
	row := strings.TrimSuffix(fixkostenCSVRow("2026-06-01", "100"), ";;")
	if w := importFixkostenCSV(t, db, strings.Join(alt, ";")+"\n"+row+"\n"); w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	all, _ := store.AllFixkostenEingabenDetails(db)
	if len(all[0].Einmalzahlung) != 0 {
		t.Errorf("Einmalzahlung = %v, want keine", all[0].Einmalzahlung)
	}
}

func TestFixkostenCSV_ExportEinmalzahlungHinUndZurueck(t *testing.T) {
	db := openTestDB(t)
	in := seedFixkostenInput("2026-06-01")
	in.Einmalzahlung = map[int64]float64{2: -240.5}
	if _, err := store.CreateFixkostenEingabe(db, in); err != nil {
		t.Fatal(err)
	}
	// Wohnung 1 is Eigennutzung: a value stored from the time it was rented
	// stays in the database but not in the export.
	setStatus(t, db, 1, store.StatusVermietet)
	in2 := seedFixkostenInput("2026-07-01")
	in2.Einmalzahlung = map[int64]float64{1: 77}
	if _, err := store.CreateFixkostenEingabe(db, in2); err != nil {
		t.Fatal(err)
	}
	setStatus(t, db, 1, store.StatusEigennutzung)

	csvText := exportFixkostenCSV(db)
	if !strings.Contains(csvText, "einmalzahlung_1;einmalzahlung_2") {
		t.Fatalf("Kopfzeile ohne Einmalzahlung-Spalten: %q", csvText)
	}
	if strings.Contains(csvText, "77") {
		t.Errorf("Einmalzahlung der Eigennutzung im Export: %q", csvText)
	}

	db2 := openTestDB(t)
	if w := importFixkostenCSV(t, db2, csvText); w.Code != http.StatusFound {
		t.Fatalf("Re-Import status %d (%s)", w.Code, w.Body.String())
	}
	all, _ := store.AllFixkostenEingabenDetails(db2)
	if len(all) != 2 {
		t.Fatalf("%d Eingaben, want 2", len(all))
	}
	for _, d := range all {
		switch d.Monat {
		case "2026-06-01":
			if d.Einmalzahlung[2] != -240.5 {
				t.Errorf("Juni: Einmalzahlung = %v, want 2: -240,5", d.Einmalzahlung)
			}
		case "2026-07-01":
			if len(d.Einmalzahlung) != 0 {
				t.Errorf("Juli: Einmalzahlung = %v, want keine", d.Einmalzahlung)
			}
		}
	}
}

// An empty cell of a present column deletes a stored value (key 0), a missing
// column leaves it alone (no key). The import itself runs on an empty history
// only, so the row parser is the seam where the difference is visible (#560).
func TestParseImportFixkostenRow_EinmalzahlungLeereZelleLoescht(t *testing.T) {
	mitSpalten := make(map[string]int, len(fixkostenCsvHeader))
	for i, h := range fixkostenCsvHeader {
		mitSpalten[h] = i
	}
	ohneSpalten := make(map[string]int, len(fixkostenCsvHeader))
	for h, i := range mitSpalten {
		ohneSpalten[h] = i
	}
	for _, col := range []string{"einmalzahlung_1", "einmalzahlung_2"} {
		delete(ohneSpalten, col)
	}
	record := strings.Split(csvEinmalzahlungRow("", ""), ";")

	row, err := parseImportFixkostenRow(record, mitSpalten, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{1, 2} {
		if v, ok := row.input.Einmalzahlung[id]; !ok || v != 0 {
			t.Errorf("leere Zelle Wohnung %d: Einmalzahlung = %v (da %v), want 0 (da true)", id, v, ok)
		}
	}

	row, err = parseImportFixkostenRow(record, ohneSpalten, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(row.input.Einmalzahlung) != 0 {
		t.Errorf("fehlende Spalten: Einmalzahlung = %v, want keine Einträge", row.input.Einmalzahlung)
	}
}
