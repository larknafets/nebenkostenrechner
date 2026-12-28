package web

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #362: form, detail and CSV of the Fixkosteneingabe carry the four
// prices and the two switches of the month.

var preisFelder = []string{"strompreis", "frischwasser_preis", "abwasser_preis", "einspeisung_preis"}

func TestFixkostenFormular_ZeigtGruppeLeerBeiErsterEingabe(t *testing.T) {
	db := openTestDB(t)
	body := getFixkostenForm(t, db, "")

	if !strings.Contains(body, "Preise und Einstellungen des Monats") {
		t.Error("Gruppe fehlt")
	}
	if !strings.Contains(body, "Die Vergütung für den eingespeisten PV-Strom dieses Monats erhöht das Guthaben von Wohnung 1.") {
		t.Error("Erklärtext zur Einspeisevergütung fehlt")
	}
	for _, n := range preisFelder {
		tag := inputTag(t, body, n)
		if !strings.Contains(tag, "required") {
			t.Errorf("%s ist keine Pflicht: %s", n, tag)
		}
		if strings.Contains(tag, "value=") {
			t.Errorf("%s bei der ersten Eingabe nicht leer: %s", n, tag)
		}
	}
	for _, s := range store.Switches {
		if strings.Contains(inputTag(t, body, s.FormName), "checked") {
			t.Errorf("Häkchen %s bei der ersten Eingabe gesetzt", s.FormName)
		}
	}
	if strings.Index(body, "Preise und Einstellungen des Monats") > strings.Index(body, "<h3>Fixkosten</h3>") {
		t.Error("Gruppe steht nicht oberhalb der Positionen")
	}
}

func TestFixkostenFormular_BelegtAusLetzterEingabeVor(t *testing.T) {
	db := openTestDB(t)
	in := seedFixkostenInput("2026-05-01")
	in.Strompreis, in.FrischwasserPreis = store.Float64(0.31), store.Float64(1.9)
	in.AbwasserPreis, in.EinspeisungPreis = store.Float64(2.4), store.Float64(0.0786)
	in.PVGutschriftW1 = true
	if _, err := store.CreateFixkostenEingabe(db, in); err != nil {
		t.Fatal(err)
	}
	body := getFixkostenForm(t, db, "")
	for n, want := range map[string]string{"strompreis": "0.31", "frischwasser_preis": "1.9", "abwasser_preis": "2.4", "einspeisung_preis": "0.0786"} {
		if tag := inputTag(t, body, n); !strings.Contains(tag, `value="`+want+`"`) {
			t.Errorf("%s nicht vorbelegt mit %s: %s", n, want, tag)
		}
	}
	if !strings.Contains(inputTag(t, body, "pv_gutschrift_w1"), "checked") {
		t.Error("PV-Gutschrift nicht vorbelegt")
	}
}

func TestFixkostenFormular_SpeichertPreiseUndHaekchen(t *testing.T) {
	db := openTestDB(t)
	f := fixkostenForm("2026-09")
	f.Set("einspeisung_preis", "0")
	f.Set("wallbox_zuordnung", "wohnung1")
	if w := postFixkosten(t, db, f); w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	all, _ := store.AllFixkostenEingabenDetails(db)
	d := all[0]
	if d.Strompreis == nil || *d.Strompreis != 0.3 || d.EinspeisungPreis == nil || *d.EinspeisungPreis != 0 {
		t.Errorf("Preise = %v %v, want 0.3 und 0 (erlaubt)", d.Strompreis, d.EinspeisungPreis)
	}
	if d.WallboxZuordnung != store.WallboxWohnung1 || d.PVGutschriftW1 {
		t.Errorf("Zuordnung, Häkchen = %v %v, want wohnung1 und aus", d.WallboxZuordnung, d.PVGutschriftW1)
	}
}

func TestFixkostenFormular_PreiseSindPflichtUndGeprueft(t *testing.T) {
	for _, c := range []struct {
		name, feld, wert, want string
	}{
		{"fehlt", "strompreis", "", "ungültiger Preis für Strom: Preis fehlt"},
		{"keine Zahl", "frischwasser_preis", "abc", "ungültiger Preis für Frischwasser: Preis muss eine Zahl sein"},
		{"NaN", "abwasser_preis", "NaN", "ungültiger Preis für Abwasser: Preis muss eine Zahl sein"},
		{"negativ", "einspeisung_preis", "-0.01", "ungültiger Preis für Einspeisung: Preis darf nicht negativ sein"},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := openTestDB(t)
			f := fixkostenForm("2026-09")
			f.Set(c.feld, c.wert)
			w := postFixkosten(t, db, f)
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), c.want) {
				t.Errorf("status %d body %q, want 400 mit %q", w.Code, w.Body.String(), c.want)
			}
			if all, _ := store.AllFixkostenEingaben(db); len(all) != 0 {
				t.Error("trotz Fehler gespeichert")
			}
		})
	}
}

func TestFixkostenFormular_UnvollstaendigeEingabeLaesstSichVervollstaendigen(t *testing.T) {
	db := openTestDB(t)
	id, err := store.CreateFixkostenEingabe(db, seedFixkostenInput("2026-09-01")) // no prices
	if err != nil {
		t.Fatal(err)
	}
	sid := strconv.FormatInt(id, 10)

	edit := getFixkostenForm(t, db, sid)
	if tag := inputTag(t, edit, "strompreis"); strings.Contains(tag, "value=") || !strings.Contains(tag, "required") {
		t.Errorf("Strompreis im Bearbeiten-Formular: %s", tag)
	}

	f := fixkostenForm("2026-09")
	f.Del("abwasser_preis")
	if w := postFixkostenForm(t, db, "/fixkosten/"+sid, f, sid); w.Code != http.StatusBadRequest {
		t.Fatalf("ohne Preis: status %d, want 400", w.Code)
	}
	if w := postFixkostenForm(t, db, "/fixkosten/"+sid, fixkostenForm("2026-09"), sid); w.Code != http.StatusFound {
		t.Fatalf("vollständig: status %d (%s)", w.Code, w.Body.String())
	}
	d, _ := store.GetFixkostenEingabeDetails(db, id)
	if d.Strompreis == nil || d.AbwasserPreis == nil || *d.AbwasserPreis != 2 {
		t.Errorf("Preise nach Vervollständigen: %v %v", d.Strompreis, d.AbwasserPreis)
	}
}

func TestFixkostenDetail_ZeigtPreiseUndHaekchen(t *testing.T) {
	// The switches belong to Wohnung 1, so every role needs its Wohnungsrecht
	// to see them (#542).
	zugaenge := map[string]*Zugang{
		"nicht angemeldet": zugangMit(store.RolleNichtAngemeldet, store.RechtWohnung1, store.RechtWallboxen),
		"mieter":           zugangMit(store.RolleMieter, store.RechtFixkostenAnsehen, store.RechtWohnung1, store.RechtWallboxen),
		"vermieter":        zugangMit(RolleVermieter),
	}
	for name, z := range zugaenge {
		t.Run(name, func(t *testing.T) {
			db := openTestDB(t)
			voll := seedFixkostenInput("2026-08-01")
			voll.Strompreis, voll.FrischwasserPreis = store.Float64(0.31), store.Float64(1.9)
			voll.AbwasserPreis, voll.EinspeisungPreis = store.Float64(2.4), store.Float64(0.0786)
			voll.PVGutschriftW1 = true
			idVoll, err := store.CreateFixkostenEingabe(db, voll)
			if err != nil {
				t.Fatal(err)
			}
			idLeer, err := store.CreateFixkostenEingabe(db, seedFixkostenInput("2026-09-01"))
			if err != nil {
				t.Fatal(err)
			}

			body := fixkostenDetailHTML(t, db, z, idVoll)
			for label, want := range map[string]string{"Strompreis": "0,31", "Frischwasser": "1,90", "Abwasser": "2,40", "Einspeisung": "0,0786"} {
				if row := tabellenzeile(t, body, label); !strings.Contains(row, want) {
					t.Errorf("%s: %q ohne %q", label, row, want)
				}
			}
			if strings.Contains(body, "nicht erfasst") {
				t.Error("vollständige Eingabe zeigt \"nicht erfasst\"")
			}
			if row := tabellenzeile(t, body, "Einspeisevergütung an Wohnung 1 gutschreiben"); !strings.Contains(row, "Ja") {
				t.Errorf("PV-Zeile %q ohne Ja", row)
			}
			if row := tabellenzeile(t, body, "Zuordnung der Wallbox-Kosten"); !strings.Contains(row, "Je Wohnung eine") {
				t.Errorf("Wallbox-Zeile %q ohne Zuordnung", row)
			}

			leer := fixkostenDetailHTML(t, db, z, idLeer)
			for _, label := range []string{"Strompreis", "Frischwasser", "Abwasser", "Einspeisung"} {
				if row := tabellenzeile(t, leer, label); !strings.Contains(row, "nicht erfasst") {
					t.Errorf("%s: %q ohne \"nicht erfasst\"", label, row)
				}
			}
		})
	}
}

func TestFixkostenCSV_PreiseImportMitUndOhneSpalten(t *testing.T) {
	// With the eight columns.
	db := openTestDB(t)
	csvText := strings.Join(fixkostenCsvHeader, ";") + "\n" + fixkostenCSVRow("2026-06-01", "100") + "\n"
	w := httptest.NewRecorder()
	handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, csvText), db))
	if w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	all, err := store.AllFixkostenEingabenDetails(db)
	if err != nil || len(all) == 0 {
		t.Fatalf("AllFixkostenEingabenDetails = %d Einträge, %v", len(all), err)
	}
	d := all[0]
	if d.Strompreis == nil || d.FrischwasserPreis == nil || d.AbwasserPreis == nil || d.EinspeisungPreis == nil {
		t.Fatalf("Preise nicht alle gesetzt: %v %v %v %v", d.Strompreis, d.FrischwasserPreis, d.AbwasserPreis, d.EinspeisungPreis)
	}
	if *d.Strompreis != 0.3 || *d.FrischwasserPreis != 1.5 || *d.AbwasserPreis != 2 || *d.EinspeisungPreis != 0.08 {
		t.Errorf("Preise falsch: %v %v %v %v", d.Strompreis, d.FrischwasserPreis, d.AbwasserPreis, d.EinspeisungPreis)
	}
	if d.WallboxZuordnung != store.WallboxJeWohnung || !d.PVGutschriftW1 {
		t.Errorf("Zuordnung, Häkchen = %v %v, want je_wohnung und an", d.WallboxZuordnung, d.PVGutschriftW1)
	}

	// Export writes all eight.
	ex := httptest.NewRecorder()
	handleExportFixkostenCSV()(ex, requestWithDB(httptest.NewRequest(http.MethodGet, "/fixkosten/export.csv", nil), db))
	lines := strings.Split(strings.TrimSpace(strings.TrimPrefix(ex.Body.String(), "\xEF\xBB\xBF")), "\n")
	if !strings.HasSuffix(lines[0], ";strompreis;einspeisung_preis;frischwasser_preis;abwasser_preis;wallbox_zuordnung;pv_reihenfolge;pv_wallbox_zuerst;pv_gutschrift_wohnung1;einmalzahlung_1;einmalzahlung_2") {
		t.Errorf("Kopfzeile: %s", lines[0])
	}
	if !strings.HasSuffix(strings.TrimSpace(lines[1]), ";0,3;0,08;1,5;2;je_wohnung;wallboxen|waermepumpe|wohnung2;wallbox1;1;;") {
		t.Errorf("Datenzeile: %s", lines[1])
	}

	// Without the eight columns: price = nicht erfasst, switch = aus.
	db = openTestDB(t)
	alt := fixkostenCsvHeader[:len(fixkostenCsvHeader)-8-2]
	altRow := strings.TrimSuffix(fixkostenCSVRow("2026-06-01", "100"), ";"+fixkostenCSVPreiseTail+";;")
	w = httptest.NewRecorder()
	handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, strings.Join(alt, ";")+"\n"+altRow+"\n"), db))
	if w.Code != http.StatusFound {
		t.Fatalf("ohne Spalten: status %d (%s)", w.Code, w.Body.String())
	}
	all, _ = store.AllFixkostenEingabenDetails(db)
	d = all[0]
	if d.Strompreis != nil || d.FrischwasserPreis != nil || d.AbwasserPreis != nil || d.EinspeisungPreis != nil || d.WallboxZuordnung != store.WallboxJeWohnung || d.PVGutschriftW1 {
		t.Errorf("ohne Spalten: %+v, want nicht erfasst und aus", d)
	}

	// Empty cells inside the columns read the same.
	db = openTestDB(t)
	leer := strings.TrimSuffix(fixkostenCSVRow("2026-06-01", "100"), fixkostenCSVPreiseTail+";;") + ";;;;;;;;;"
	w = httptest.NewRecorder()
	handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, strings.Join(fixkostenCsvHeader, ";")+"\n"+leer+"\n"), db))
	if w.Code != http.StatusFound {
		t.Fatalf("leere Zellen: status %d (%s)", w.Code, w.Body.String())
	}
	all, _ = store.AllFixkostenEingabenDetails(db)
	if all[0].Strompreis != nil || all[0].WallboxZuordnung != store.WallboxJeWohnung {
		t.Errorf("leere Zellen: %+v", all[0])
	}
}

func TestFixkostenCSV_UngueltigePreiseWerdenAbgelehnt(t *testing.T) {
	for _, c := range []struct{ name, tail, want string }{
		{"keine Zahl", "x;0,08;1,5;2;je_wohnung;;;1", `Zeile 2: ungültiger Preis für Strom: "x"`},
		{"negativ", "0,3;0,08;1,5;-2;je_wohnung;;;1", `Zeile 2: ungültiger Preis für Abwasser: "-2" (Preis darf nicht negativ sein)`},
		{"Häkchen", "0,3;0,08;1,5;2;je_wohnung;;;2", `Zeile 2: ungültiger Wert für pv_gutschrift_wohnung1: "2" (erlaubt: 0 oder 1)`},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := openTestDB(t)
			row := strings.TrimSuffix(fixkostenCSVRow("2026-06-01", "100"), fixkostenCSVPreiseTail+";;") + c.tail + ";;"
			w := httptest.NewRecorder()
			handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, strings.Join(fixkostenCsvHeader, ";")+"\n"+row+"\n"), db))
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), c.want) {
				t.Errorf("status %d body %q, want 400 mit %q", w.Code, w.Body.String(), c.want)
			}
			if all, _ := store.AllFixkostenEingaben(db); len(all) != 0 {
				t.Error("trotz Fehler importiert")
			}
		})
	}
}

// Order of the four prices (#505): Strompreis, Einspeisung, Frischwasser,
// Abwasser, on every page that shows them.

var preisFelderReihenfolge = []string{"strompreis", "einspeisung_preis", "frischwasser_preis", "abwasser_preis"}

func assertReihenfolge(t *testing.T, body string, marker func(string) string, namen []string) {
	t.Helper()
	letzte := -1
	for _, n := range namen {
		i := strings.Index(body, marker(n))
		if i < 0 {
			t.Fatalf("%s fehlt auf der Seite", n)
		}
		if i <= letzte {
			t.Errorf("%s steht nicht hinter dem Vorgänger, want Reihenfolge %v", n, namen)
		}
		letzte = i
	}
}

func TestFixkostenFormular_PreiseInReihenfolgeStromEinspeisungFrischwasserAbwasser(t *testing.T) {
	db := openTestDB(t)
	feld := func(n string) string { return `name="` + n + `"` }

	t.Run("erfassen", func(t *testing.T) {
		assertReihenfolge(t, getFixkostenForm(t, db, ""), feld, preisFelderReihenfolge)
	})
	t.Run("korrigieren", func(t *testing.T) {
		id, err := store.CreateFixkostenEingabe(db, seedFixkostenInput("2026-09-01"))
		if err != nil {
			t.Fatal(err)
		}
		assertReihenfolge(t, getFixkostenForm(t, db, strconv.FormatInt(id, 10)), feld, preisFelderReihenfolge)
	})
}

func TestFixkostenDetail_PreiseInReihenfolgeStromEinspeisungFrischwasserAbwasser(t *testing.T) {
	db := openTestDB(t)
	id, err := store.CreateFixkostenEingabe(db, seedFixkostenInput("2026-09-01"))
	if err != nil {
		t.Fatal(err)
	}
	body := fixkostenDetailHTML(t, db, newZugang("", nil), id)
	assertReihenfolge(t, body, func(l string) string { return ">" + l + "</td>" },
		[]string{"Strompreis", "Einspeisung", "Frischwasser", "Abwasser"})
}

// A file exported before #505 has the prices in the old column order; the
// import assigns by column name.
func TestFixkostenCSV_ImportAlteSpaltenreihenfolge(t *testing.T) {
	db := openTestDB(t)
	header := append([]string(nil), fixkostenCsvHeader...)
	for i, h := range header {
		if h == "strompreis" {
			copy(header[i:], []string{"strompreis", "frischwasser_preis", "abwasser_preis", "einspeisung_preis"})
			break
		}
	}
	neu := fixkostenCSVRow("2026-06-01", "100")
	if !strings.HasSuffix(neu, fixkostenCSVPreiseTail+";;") {
		t.Fatalf("Zeile endet nicht auf %q: %q", fixkostenCSVPreiseTail, neu)
	}
	row := strings.TrimSuffix(neu, fixkostenCSVPreiseTail+";;") + "0,3;1,5;2;0,08;je_wohnung;;;1;;"
	w := httptest.NewRecorder()
	handleImportFixkostenCSV()(w, requestWithDB(fixkostenCSVUploadRequest(t, strings.Join(header, ";")+"\n"+row+"\n"), db))
	if w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	all, err := store.AllFixkostenEingabenDetails(db)
	if err != nil || len(all) == 0 {
		t.Fatalf("AllFixkostenEingabenDetails = %d Einträge, %v", len(all), err)
	}
	d := all[0]
	if d.Strompreis == nil || d.FrischwasserPreis == nil || d.AbwasserPreis == nil || d.EinspeisungPreis == nil {
		t.Fatalf("Preise nicht alle gesetzt: %v %v %v %v", d.Strompreis, d.FrischwasserPreis, d.AbwasserPreis, d.EinspeisungPreis)
	}
	if *d.Strompreis != 0.3 || *d.FrischwasserPreis != 1.5 || *d.AbwasserPreis != 2 || *d.EinspeisungPreis != 0.08 {
		t.Errorf("Preise falsch: %v %v %v %v", d.Strompreis, d.FrischwasserPreis, d.AbwasserPreis, d.EinspeisungPreis)
	}
	if d.WallboxZuordnung != store.WallboxJeWohnung || !d.PVGutschriftW1 {
		t.Errorf("Zuordnung, Häkchen = %v %v, want je_wohnung und an", d.WallboxZuordnung, d.PVGutschriftW1)
	}
}
