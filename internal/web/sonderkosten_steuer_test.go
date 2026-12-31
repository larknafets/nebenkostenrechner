package web

import (
	"database/sql"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

func steuerForm(extra url.Values) url.Values {
	f := gueltigesSonderkostenForm()
	for k, v := range extra {
		f[k] = v
	}
	return f
}

func letzterEintrag(t *testing.T, db *sql.DB) store.Sonderkosten {
	t.Helper()
	alle, err := store.AllSonderkosten(db)
	if err != nil || len(alle) == 0 {
		t.Fatalf("AllSonderkosten: %v, %d Einträge", err, len(alle))
	}
	return alle[len(alle)-1]
}

func TestSonderkostenSteuer_VermieterSpeichertUndAendertBeides(t *testing.T) {
	mux, db := sonderkostenMux(t)
	c := loginCookies(t, mux, "vermieter", "geheim")
	f := steuerForm(url.Values{"bezahlt_am": {"2026-11-03"}, "steuer": {"wohnung2"}})
	if w := postSonderkosten(t, mux, c, f); w.Code != http.StatusFound {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	s := letzterEintrag(t, db)
	if s.BezahltAm != "2026-11-03" || s.Steuer != "wohnung2" {
		t.Errorf("gespeichert: bezahlt_am=%q steuer=%q", s.BezahltAm, s.Steuer)
	}
	body := getMitCookies(t, mux, "/sonderkosten?jahr=2026", c).Body.String()
	for _, want := range []string{`name="bezahlt_am"`, `value="2026-11-03"`, `name="steuer"`, "Ganzes Haus", "Nicht abziehbar", "Wohnung 1 (Eigennutzung)", "Wohnung 2 (vermietet)", `value="wohnung2" selected`} {
		if !strings.Contains(body, want) {
			t.Errorf("%q fehlt in der Liste der Vermieter:in", want)
		}
	}
	// Ändern.
	g := steuerForm(url.Values{"bezahlt_am": {""}, "steuer": {"haus"}})
	if w := postPfad(t, mux, c, "/sonderkosten/"+strconv.FormatInt(s.ID, 10), g); w.Code != http.StatusFound {
		t.Fatalf("Korrigieren status %d: %s", w.Code, w.Body)
	}
	if s := letzterEintrag(t, db); s.BezahltAm != "" || s.Steuer != "haus" {
		t.Errorf("nach Korrigieren: bezahlt_am=%q steuer=%q", s.BezahltAm, s.Steuer)
	}
}

func TestSonderkostenSteuer_UngueltigeWerteGeben400(t *testing.T) {
	mux, _ := sonderkostenMux(t)
	c := loginCookies(t, mux, "vermieter", "geheim")
	for _, f := range []url.Values{
		steuerForm(url.Values{"steuer": {"quatsch"}}),
		steuerForm(url.Values{"bezahlt_am": {"03.11.2026"}}),
	} {
		if w := postSonderkosten(t, mux, c, f); w.Code != http.StatusBadRequest {
			t.Errorf("status %d, want 400 für %v", w.Code, f)
		}
	}
}

// Without the fields in the form the Vermieter's entry gets the default
// "Nicht abziehbar" and no date.
func TestSonderkostenSteuer_VermieterOhneFelderBekommtVorgabe(t *testing.T) {
	mux, db := sonderkostenMux(t)
	c := loginCookies(t, mux, "vermieter", "geheim")
	if w := postSonderkosten(t, mux, c, gueltigesSonderkostenForm()); w.Code != http.StatusFound {
		t.Fatalf("status %d", w.Code)
	}
	if s := letzterEintrag(t, db); s.BezahltAm != "" || s.Steuer != "nicht_abziehbar" {
		t.Errorf("bezahlt_am=%q steuer=%q, want leer und nicht_abziehbar", s.BezahltAm, s.Steuer)
	}
}

func TestSonderkostenSteuer_NurVermieterSiehtDieFelder(t *testing.T) {
	mux, c := skSichtbarMux(t)
	for _, wer := range []string{"gast", "mieter1", "mieter2"} {
		body := getMitCookies(t, mux, "/sonderkosten?jahr=alle", c[wer]).Body.String()
		if !strings.Contains(body, "Rechnungsdatum") {
			t.Fatalf("%s: Maske fehlt, Test sagt nichts", wer)
		}
		for _, verboten := range []string{"bezahlt am", "Bezahlt am", "bezahlt_am", "Für die Steuer", `name="steuer"`, "nicht_abziehbar", "Nicht abziehbar"} {
			if strings.Contains(body, verboten) {
				t.Errorf("%s: %q steht im Quelltext", wer, verboten)
			}
		}
	}
	if body := getMitCookies(t, mux, "/sonderkosten?jahr=alle", c["vermieter"]).Body.String(); !strings.Contains(body, "Für die Steuer") || !strings.Contains(body, "Bezahlt am") {
		t.Error("Vermieter:in sieht die Felder nicht")
	}
}

// Anybody else's entry is "Nicht abziehbar", whatever the form sent; only the
// Vermieter makes it deductible.
func TestSonderkostenSteuer_FremderEintragIstNichtAbziehbar(t *testing.T) {
	mux, db := sonderkostenMux(t)
	db2 := db
	t.Setenv("MIETER_WOHNUNG2_PASSWORD", "mieter2")
	for _, z := range store.Zellen {
		setzeZelle(t, db2, z, store.RechtSonderkostenAnsehen, true)
		setzeZelle(t, db2, z, store.RechtSonderkostenErfassen, true)
	}
	for name, cookies := range map[string][]*http.Cookie{"Mieter": loginCookies(t, mux, "mieter_wohnung1", "mieter"), "nicht angemeldet": nil} {
		f := steuerForm(url.Values{"bezahlt_am": {"2026-11-03"}, "steuer": {"haus"}})
		if w := postSonderkosten(t, mux, cookies, f); w.Code != http.StatusFound {
			t.Fatalf("%s: status %d: %s", name, w.Code, w.Body)
		}
		if s := letzterEintrag(t, db); s.BezahltAm != "" || s.Steuer != "nicht_abziehbar" {
			t.Errorf("%s: bezahlt_am=%q steuer=%q, want leer und nicht_abziehbar", name, s.BezahltAm, s.Steuer)
		}
	}
	v := loginCookies(t, mux, "vermieter", "geheim")
	s := letzterEintrag(t, db)
	if w := postPfad(t, mux, v, "/sonderkosten/"+strconv.FormatInt(s.ID, 10), steuerForm(url.Values{"steuer": {"haus"}})); w.Code != http.StatusFound {
		t.Fatalf("Korrigieren status %d", w.Code)
	}
	if s := letzterEintrag(t, db); s.Steuer != "haus" {
		t.Errorf("Vermieter:in macht ihn abziehbar: steuer=%q", s.Steuer)
	}
}

// A form without the fields (an old tab) leaves the stored values alone.
func TestSonderkostenSteuer_FehlendeFelderLassenWerteStehen(t *testing.T) {
	mux, db := sonderkostenMux(t)
	c := loginCookies(t, mux, "vermieter", "geheim")
	postSonderkosten(t, mux, c, steuerForm(url.Values{"bezahlt_am": {"2026-11-03"}, "steuer": {"nicht_abziehbar"}}))
	s := letzterEintrag(t, db)
	f := gueltigesSonderkostenForm()
	f.Set("betreff", "Neu")
	if w := postPfad(t, mux, c, "/sonderkosten/"+strconv.FormatInt(s.ID, 10), f); w.Code != http.StatusFound {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if s := letzterEintrag(t, db); s.Betreff != "Neu" || s.BezahltAm != "2026-11-03" || s.Steuer != "nicht_abziehbar" {
		t.Errorf("betreff=%q bezahlt_am=%q steuer=%q", s.Betreff, s.BezahltAm, s.Steuer)
	}
}

func TestSonderkostenSteuer_CsvRundlauf(t *testing.T) {
	mux, db := sonderkostenMux(t,
		store.Sonderkosten{Monat: "2026-03-01", Betreff: "A", Art: store.ArtWartung, Betrag: 10, Objekt: store.ObjektHaus, BezahltAm: "2025-12-30", Steuer: "wohnung2"},
		store.Sonderkosten{Monat: "2026-04-01", Betreff: "B", Art: store.ArtWartung, Betrag: 20, Objekt: store.ObjektHaus, Steuer: "nicht_abziehbar"},
		store.Sonderkosten{Monat: "2026-05-01", Betreff: "C", Art: store.ArtWartung, Betrag: 30, Objekt: store.ObjektHaus},
	)
	c := loginCookies(t, mux, "vermieter", "geheim")
	exp := getMitCookies(t, mux, "/sonderkosten/export.csv", c).Body.String()
	lines := strings.Split(strings.TrimSpace(strings.TrimPrefix(exp, "\uFEFF")), "\n")
	if !strings.HasSuffix(strings.TrimSpace(lines[0]), ";rechnungsdatum;bezahlt_am;steuer;in_fixkosten") {
		t.Errorf("Kopfzeile = %q", lines[0])
	}
	for i, want := range []string{";;2025-12-30;Wohnung 2;0", ";;;Nicht abziehbar;0", ";;;Nicht abziehbar;0"} {
		if !strings.HasSuffix(strings.TrimSpace(lines[i+1]), want) {
			t.Errorf("Zeile %d = %q, want Ende %q", i+1, lines[i+1], want)
		}
	}
	// Round trip into an empty database.
	mux2, c2, alle := skImportMux(t)
	if w := postSonderkostenImport(t, mux2, c2, exp); w.Code != http.StatusFound {
		t.Fatalf("Import status %d: %s", w.Code, w.Body)
	}
	got, want := alle(), mustAlle(t, db)
	if len(got) != 3 {
		t.Fatalf("%d Einträge", len(got))
	}
	for i := range got {
		if got[i].BezahltAm != want[i].BezahltAm || got[i].Steuer != want[i].Steuer {
			t.Errorf("Eintrag %d: %q/%q, want %q/%q", i, got[i].BezahltAm, got[i].Steuer, want[i].BezahltAm, want[i].Steuer)
		}
	}
}

func mustAlle(t *testing.T, db *sql.DB) []store.Sonderkosten {
	t.Helper()
	a, err := store.AllSonderkosten(db)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestSonderkostenSteuer_ImportOhneSpaltenUndUnbekannterWert(t *testing.T) {
	zeile := "2026-09-01;Spülmaschine;;Neuanschaffung;;;649;Wohnung 2;1;"
	mux, c, alle := skImportMux(t)
	if w := postSonderkostenImport(t, mux, c, skKopf+"\n"+zeile+"\n"); w.Code != http.StatusFound {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if g := alle(); len(g) != 1 || g[0].Steuer != "nicht_abziehbar" || g[0].BezahltAm != "" {
		t.Errorf("ohne Spalten: %+v", g)
	}
	for name, kopf := range map[string]string{"steuer": ";rechnungsdatum;bezahlt_am;steuer", "datum": ";rechnungsdatum;bezahlt_am;steuer"} {
		mux, c, alle := skImportMux(t)
		z := zeile + ";;;quatsch"
		if name == "datum" {
			z = zeile + ";;30.08.2026;Nicht abziehbar"
		}
		w := postSonderkostenImport(t, mux, c, skKopf+kopf+"\n"+z+"\n")
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Zeile 2") {
			t.Errorf("%s: status %d, body %q", name, w.Code, w.Body)
		}
		if len(alle()) != 0 {
			t.Errorf("%s: Einträge gespeichert", name)
		}
	}
}
