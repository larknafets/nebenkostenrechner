package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// skSichtbarMux builds a mux with one Sonderkosten per Objekt (Haus 2026,
// Wohnung 1 2026, Wohnung 2 2024) and both Mieter logins. Sonderkosten
// ansehen and erfassen are on for every cell. With the default matrix
// Mieter 1 does not see Wohnung 2, Mieter 2 sees Wohnung 1.
func skSichtbarMux(t *testing.T) (*http.ServeMux, map[string][]*http.Cookie) {
	t.Helper()
	t.Setenv("MIETER_WOHNUNG2_PASSWORD", "mieter2")
	mux, db := sonderkostenMux(t,
		store.Sonderkosten{Monat: "2026-03-01", Betreff: "PostenHaus", Art: store.ArtWartung, Firma: "F", Betrag: 10, Objekt: store.ObjektHaus},
		store.Sonderkosten{Monat: "2026-03-01", Betreff: "PostenEins", Art: store.ArtWartung, Firma: "F", Betrag: 20, Objekt: store.ObjektWohnung1},
		store.Sonderkosten{Monat: "2024-03-01", Betreff: "PostenZwei", Art: store.ArtWartung, Firma: "F", Betrag: 300, Objekt: store.ObjektWohnung2},
	)
	for _, z := range store.Zellen {
		setzeZelle(t, db, z, store.RechtSonderkostenAnsehen, true)
		setzeZelle(t, db, z, store.RechtSonderkostenErfassen, true)
	}
	return mux, map[string][]*http.Cookie{
		"gast":      nil,
		"mieter1":   loginCookies(t, mux, "mieter_wohnung1", "mieter"),
		"mieter2":   loginCookies(t, mux, "mieter_wohnung2", "mieter2"),
		"vermieter": loginCookies(t, mux, "vermieter", "geheim"),
	}
}

func TestSonderkostenListe_NurSichtbareWohnungen(t *testing.T) {
	mux, c := skSichtbarMux(t)
	tests := []struct {
		wer          string
		sieht, nicht []string
	}{
		// Default matrix: Gast sees Wohnung 2 only, a Mieter only the own one.
		{"gast", []string{"PostenHaus", "PostenZwei"}, []string{"PostenEins"}},
		{"mieter1", []string{"PostenHaus", "PostenEins"}, []string{"PostenZwei"}},
		{"mieter2", []string{"PostenHaus", "PostenZwei"}, []string{"PostenEins"}},
		{"vermieter", []string{"PostenHaus", "PostenEins", "PostenZwei"}, nil},
	}
	for _, tt := range tests {
		body := getMitCookies(t, mux, "/sonderkosten?jahr=alle", c[tt.wer]).Body.String()
		for _, want := range tt.sieht {
			if !strings.Contains(body, want) {
				t.Errorf("%s: %s fehlt", tt.wer, want)
			}
		}
		for _, no := range tt.nicht {
			if strings.Contains(body, no) {
				t.Errorf("%s sieht %s", tt.wer, no)
			}
		}
	}
}

// The Aufstellung has no column for an invisible Wohnung, not even one with
// 0,00 (header and cells stay aligned).
func TestSonderkostenAufstellung_VersteckteWohnungOhneSpalte(t *testing.T) {
	mux, c := skSichtbarMux(t)
	body := getMitCookies(t, mux, "/sonderkosten?jahr=alle", c["mieter1"]).Body.String()
	i := strings.Index(body, `class="panel sk-aufstellung"`)
	if i < 0 {
		t.Fatal("Aufstellung fehlt")
	}
	panel := body[i:]
	if strings.Contains(panel, "<th style=\"text-align:right\">Wohnung 2</th>") {
		t.Error("Kopf der unsichtbaren Wohnung 2 steht in der Aufstellung")
	}
	if strings.Contains(panel, ">0,00&nbsp;€<") {
		t.Error("Aufstellung zeigt eine 0,00-Spalte für die unsichtbare Wohnung")
	}
	// Haus and Wohnung 1 only: two amount cells in the Wartung row.
	row := panel[strings.Index(panel, "<td>Wartung</td>"):]
	row = row[:strings.Index(row, "</tr>")]
	if n := strings.Count(row, "<td style="); n != 2 {
		t.Errorf("Wartung-Zeile hat %d Betragszellen, want 2: %s", n, row)
	}
}

// Nothing of an invisible Wohnung shows in list, sums, filter, Aufstellung
// or year list.
func TestSonderkostenListe_UnsichtbareWohnungLiefertNichts(t *testing.T) {
	mux, c := skSichtbarMux(t)
	body := getMitCookies(t, mux, "/sonderkosten?jahr=alle&objekt=wohnung2", c["mieter1"]).Body.String()
	if strings.Contains(body, "PostenZwei") || strings.Contains(body, "300,00") {
		t.Error("Filter auf unsichtbare Wohnung zeigt Daten")
	}
	body = getMitCookies(t, mux, "/sonderkosten?jahr=alle", c["mieter1"]).Body.String()
	if strings.Contains(body, "300,00") || strings.Contains(body, "330,00") {
		t.Error("Summen oder Aufstellung enthalten die unsichtbare Wohnung")
	}
	if strings.Contains(body, `<option value="wohnung2"`) {
		t.Error("Objekt-Filter bietet unsichtbare Wohnung an")
	}
	if strings.Contains(body, `<option value="2024"`) {
		t.Error("Jahresliste enthält ein Jahr, das nur die unsichtbare Wohnung hat")
	}
}

func TestSonderkostenListe_HatEintraegeNurAusSichtbarem(t *testing.T) {
	mux, db := sonderkostenMux(t, store.Sonderkosten{Monat: "2026-03-01", Betreff: "NurZwei", Art: store.ArtWartung, Firma: "F", Betrag: 30, Objekt: store.ObjektWohnung2})
	setzeRecht(t, db, store.RolleMieter, store.RechtSonderkostenAnsehen, true)
	m := loginCookies(t, mux, "mieter_wohnung1", "mieter")
	body := getMitCookies(t, mux, "/sonderkosten?jahr=2026", m).Body.String()
	if !strings.Contains(body, "Noch keine Sonderkosten erfasst.") || strings.Contains(body, "NurZwei") {
		t.Error("Mieter 1 ohne sichtbare Posten soll die leere Seite sehen")
	}
}

func TestSonderkostenErfassen_MaskeBietetHausUndEigeneWohnung(t *testing.T) {
	mux, c := skSichtbarMux(t)
	tests := []struct {
		wer      string
		optionen []string
		verboten []string
	}{
		{"gast", []string{`value="haus"`}, []string{`value="wohnung1"`, `value="wohnung2"`}},
		{"mieter1", []string{`value="haus"`, `value="wohnung1"`}, []string{`value="wohnung2"`}},
		{"mieter2", []string{`value="haus"`, `value="wohnung2"`}, []string{`value="wohnung1"`}},
		{"vermieter", []string{`value="haus"`, `value="wohnung1"`, `value="wohnung2"`}, nil},
	}
	for _, tt := range tests {
		body := getMitCookies(t, mux, "/sonderkosten?jahr=2026", c[tt.wer]).Body.String()
		i := strings.Index(body, `id="sk-objekt"`)
		if i < 0 {
			t.Fatalf("%s: keine Erfassen-Maske", tt.wer)
		}
		sel := body[i : i+strings.Index(body[i:], "</select>")]
		for _, w := range tt.optionen {
			if !strings.Contains(sel, w) {
				t.Errorf("%s: Maske ohne %s", tt.wer, w)
			}
		}
		for _, w := range tt.verboten {
			if strings.Contains(sel, w) {
				t.Errorf("%s: Maske bietet %s an", tt.wer, w)
			}
		}
	}
}

func TestSonderkostenErfassen_ServerLehntFremdeWohnungAb(t *testing.T) {
	mux, db := sonderkostenMux(t)
	for _, z := range store.Zellen {
		setzeZelle(t, db, z, store.RechtSonderkostenErfassen, true)
	}
	// Mieter 1 sees Wohnung 2 ("fremde" on), but may not write to it.
	setzeZelle(t, db, store.ZelleFremde, store.RechtWohnung2, true)
	m := loginCookies(t, mux, "mieter_wohnung1", "mieter")
	f := gueltigesSonderkostenForm()
	f.Set("objekt", "wohnung2")
	f.Set("umlegbar", "")
	if w := postSonderkosten(t, mux, m, f); w.Code != http.StatusForbidden {
		t.Errorf("fremde Wohnung: status %d, want 403", w.Code)
	}
	for _, objekt := range []string{"wohnung1", "wohnung2"} {
		f.Set("objekt", objekt)
		if w := postSonderkosten(t, mux, nil, f); w.Code == http.StatusFound {
			t.Errorf("Gast darf %s erfassen", objekt)
		}
	}
	if alle, _ := store.AllSonderkosten(db); len(alle) != 0 {
		t.Errorf("%d Einträge gespeichert, want 0", len(alle))
	}
	f.Set("objekt", "wohnung1")
	if w := postSonderkosten(t, mux, m, f); w.Code != http.StatusFound {
		t.Errorf("eigene Wohnung: status %d, want 302", w.Code)
	}
	f.Set("objekt", "haus")
	if w := postSonderkosten(t, mux, m, f); w.Code != http.StatusFound {
		t.Errorf("Haus: status %d, want 302", w.Code)
	}
	v := loginCookies(t, mux, "vermieter", "geheim")
	f.Set("objekt", "wohnung2")
	if w := postSonderkosten(t, mux, v, f); w.Code != http.StatusFound {
		t.Errorf("Vermieter: status %d, want 302", w.Code)
	}
}

// With "fremde Wohnung" on, Mieter 1 sees the entries of Wohnung 2, but the
// mask still offers only Haus and the own Wohnung.
func TestSonderkostenListe_FremdeAnZeigtPostenAberBietetNichtAn(t *testing.T) {
	mux, db := sonderkostenMux(t, store.Sonderkosten{Monat: "2026-03-01", Betreff: "PostenZwei", Art: store.ArtWartung, Firma: "F", Betrag: 30, Objekt: store.ObjektWohnung2})
	for _, z := range store.Zellen {
		setzeZelle(t, db, z, store.RechtSonderkostenAnsehen, true)
		setzeZelle(t, db, z, store.RechtSonderkostenErfassen, true)
	}
	setzeZelle(t, db, store.ZelleFremde, store.RechtWohnung2, true)
	m := loginCookies(t, mux, "mieter_wohnung1", "mieter")
	body := getMitCookies(t, mux, "/sonderkosten?jahr=2026", m).Body.String()
	if !strings.Contains(body, "PostenZwei") {
		t.Error("Mieter 1 sieht mit fremde an die Posten von Wohnung 2 nicht")
	}
	i := strings.Index(body, `id="sk-objekt"`)
	if sel := body[i : i+strings.Index(body[i:], "</select>")]; strings.Contains(sel, `value="wohnung2"`) {
		t.Error("Maske bietet fremde Wohnung 2 an")
	}
}

// The Objekt check runs before the validation: an unwritable Objekt is 403
// even when the form is otherwise invalid.
func TestSonderkostenErfassen_ObjektVorValidierung(t *testing.T) {
	mux, c := skSichtbarMux(t)
	for _, wer := range []string{"gast", "mieter1"} {
		w := postSonderkosten(t, mux, c[wer], url.Values{"objekt": {"wohnung2"}})
		if w.Code != http.StatusForbidden {
			t.Errorf("%s: status = %d, want 403", wer, w.Code)
		}
	}
}
