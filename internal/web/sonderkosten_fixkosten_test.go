package web

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #630: an entry "Schon in den Fixkosten enthalten" is only a
// receipt, through the HTTP seam. The demo data of 2025 has no Sonderkosten.

func belegForm(extra url.Values) url.Values {
	f := gueltigesSonderkostenForm()
	// Everything the hidden fields still send along.
	for k, v := range (url.Values{"monat": {"2025-06"}, "art": {"wartung"}, "betreff": {"Heizungswartung"}, "betrag": {"300"},
		"in_fixkosten": {"1"}, "steuer": {"haus"}, "bezahlt_am": {"2025-06-20"}}) {
		f[k] = v
	}
	for k, v := range extra {
		f[k] = v
	}
	return f
}

func TestSonderkostenInFixkosten_EintragIstNurEinBeleg(t *testing.T) {
	mux, db := sonderkostenMux(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM sonderkosten`); err != nil {
		t.Fatal(err)
	}
	c := loginCookies(t, mux, "vermieter", "geheim")
	betraege := func() string {
		var out []string
		for _, w := range []string{"1", "2"} {
			body := getMitCookies(t, mux, "/abrechnung?jahr=2025&wohnung="+w, c).Body.String()
			out = append(out, text(between(body, `<div class="panel abrechnung"`, "</html>")))
		}
		dash := getMitCookies(t, mux, "/dashboard?jahr=2025", c).Body.String()
		return strings.Join(append(out, text(between(dash, "<main", "</main>"))), "\n")
	}
	steuerText := func() string {
		return text(getMitCookies(t, mux, "/abrechnung"+steuerAnfrage+"2025", c).Body.String())
	}
	vorher := betraege()

	if w := postSonderkosten(t, mux, c, belegForm(nil)); w.Code != http.StatusFound {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	s := letzterEintrag(t, db)
	if !s.InFixkosten || s.Umlegbar || s.Logik != "" || s.Steuer != "haus" || s.BezahltAm != "2025-06-20" {
		t.Fatalf("gespeichert: %+v", s)
	}

	// Abrechnung, Monatsübersicht and Jahreskarte are as without the entry.
	if nachher := betraege(); nachher != vorher {
		t.Errorf("Abrechnung oder Dashboard geändert\nvorher:  %s\nnachher: %s", vorher, nachher)
	}
	if z := sonderkostenZeilen(getMitCookies(t, mux, "/dashboard?jahr=2025", c).Body.String()); len(z) != 0 {
		t.Errorf("Zeile Sonderkosten trotz reiner Belege: %v", z)
	}

	// The page Sonderkosten keeps counting and marks it for the Vermieter.
	seite := text(getMitCookies(t, mux, "/sonderkosten?jahr=2025", c).Body.String())
	for _, want := range []string{"Gesamt 300,00 €", "trägt Vermieter:in 300,00 €", "Heizungswartung", "schon in den Fixkosten"} {
		if !strings.Contains(seite, want) {
			t.Errorf("Sonderkosten-Seite ohne %q\n%s", want, seite)
		}
	}
	if strings.Contains(seite, "nicht umlegbar ·") {
		t.Errorf("Markierung ersetzt \"nicht umlegbar\" nicht\n%s", seite)
	}

	steuer := steuerText()
	rep := between(steuer, "Reparaturen und Instandhaltung", "Umgelegte Kosten")
	if strings.Contains(rep, "Heizungswartung") {
		t.Errorf("Beleg unter Reparaturen\n%s", rep)
	}
	if want := "Wartung: Heizungswartung Sonderkosten: schon in den Fixkosten enthalten"; !strings.Contains(steuer, want) {
		t.Errorf("Steuerübersicht ohne %q\n%s", want, steuer[strings.LastIndex(steuer, "Nicht berücksichtigt"):])
	}

	// Korrigieren removes it again, the stored "Für die Steuer" works again.
	g := belegForm(nil)
	g.Del("in_fixkosten")
	g.Del("umlegbar")
	g.Del("logik")
	if w := postPfad(t, mux, c, "/sonderkosten/"+strconv.FormatInt(s.ID, 10), g); w.Code != http.StatusFound {
		t.Fatalf("Korrigieren status %d: %s", w.Code, w.Body)
	}
	if s := letzterEintrag(t, db); s.InFixkosten {
		t.Errorf("Häkchen nicht entfernt: %+v", s)
	}
	steuer = steuerText()
	if rep := between(steuer, "Reparaturen und Instandhaltung", "Umgelegte Kosten"); !strings.Contains(rep, "Heizungswartung") {
		t.Errorf("ohne Häkchen fehlt der Eintrag unter Reparaturen\n%s", rep)
	}
	// And sets it on an existing entry.
	if w := postPfad(t, mux, c, "/sonderkosten/"+strconv.FormatInt(s.ID, 10), belegForm(nil)); w.Code != http.StatusFound {
		t.Fatalf("Korrigieren status %d: %s", w.Code, w.Body)
	}
	if s := letzterEintrag(t, db); !s.InFixkosten || s.Umlegbar {
		t.Errorf("Häkchen nicht gesetzt: %+v", s)
	}
}

func TestSonderkostenInFixkosten_MaskeUndRechte(t *testing.T) {
	mux, db := sonderkostenMux(t, store.Sonderkosten{Monat: "2026-10-01", Betreff: "Beleg", Art: store.ArtWartung, Betrag: 50, Objekt: store.ObjektHaus, InFixkosten: true})
	for _, z := range store.Zellen {
		setzeZelle(t, db, z, store.RechtSonderkostenAnsehen, true)
		setzeZelle(t, db, z, store.RechtSonderkostenErfassen, true)
	}
	v := loginCookies(t, mux, "vermieter", "geheim")
	body := getMitCookies(t, mux, "/sonderkosten?jahr=2026", v).Body.String()
	maske := between(body, `id="sk-maske"`, "</form>")
	rechnung := between(maske, "Rechnung</h4>", "Nebenkostenabrechnung (Mieter:innen)")
	for _, want := range []string{`name="in_fixkosten"`, "Schon in den Fixkosten enthalten", "Der Eintrag ist nur ein Beleg: Er zählt in den Summen dieser Seite, nicht in Dashboard, Abrechnung und Steuer."} {
		if !strings.Contains(rechnung, want) {
			t.Errorf("Block Rechnung ohne %q", want)
		}
	}
	if !strings.Contains(body, `name="in_fixkosten" value="1" checked`) {
		t.Error("Korrigieren-Maske ohne gesetztes Häkchen")
	}

	for name, cookies := range map[string][]*http.Cookie{"Mieter": loginCookies(t, mux, "mieter_wohnung1", "mieter"), "nicht angemeldet": nil} {
		body := getMitCookies(t, mux, "/sonderkosten?jahr=2026", cookies).Body.String()
		for _, verboten := range []string{`name="in_fixkosten"`, "in den Fixkosten"} {
			if strings.Contains(body, verboten) {
				t.Errorf("%s: %q steht im Quelltext", name, verboten)
			}
		}
		if !strings.Contains(text(body), "nicht umlegbar · trägt Vermieter:in") {
			t.Errorf("%s: Eintrag nicht wie bisher", name)
		}
		if w := postSonderkosten(t, mux, cookies, belegForm(url.Values{"monat": {"2026-12"}})); w.Code != http.StatusFound {
			t.Fatalf("%s: status %d: %s", name, w.Code, w.Body)
		}
		if s := letzterEintrag(t, db); s.InFixkosten || !s.Umlegbar {
			t.Errorf("%s: gespeichert: %+v", name, s)
		}
	}
}

// Export and import keep the flag, a file from before has none, and a
// contradiction to "umlegbar" is refused with its line (#630).
func TestSonderkostenInFixkosten_CSV(t *testing.T) {
	mux, _ := sonderkostenMux(t, store.Sonderkosten{Monat: "2026-10-01", Betreff: "Beleg", Art: store.ArtWartung, Betrag: 50, Objekt: store.ObjektHaus, InFixkosten: true},
		store.Sonderkosten{Monat: "2026-11-01", Betreff: "Sonst", Art: store.ArtWartung, Betrag: 60, Objekt: store.ObjektHaus})
	c := loginCookies(t, mux, "vermieter", "geheim")
	export := getMitCookies(t, mux, "/sonderkosten/export.csv", c).Body.String()
	for _, want := range []string{";steuer;in_fixkosten\n", ";Nicht abziehbar;1\n", ";Nicht abziehbar;0\n"} {
		if !strings.Contains(export, want) {
			t.Errorf("Export ohne %q\n%s", want, export)
		}
	}

	const alt = "monat;betreff;beschreibung;art;firma;rechnungsnummer;betrag;objekt;umlegbar;logik"
	neu := alt + ";in_fixkosten"
	for name, f := range map[string]struct {
		csv  string
		want []bool
	}{
		"Export":      {export, []bool{true, false}},
		"alte Datei":  {alt + "\n2026-10-01;A;;Wartung;;;5;Ganzes Haus;0;\n", []bool{false}},
		"leere Zelle": {neu + "\n2026-10-01;A;;Wartung;;;5;Ganzes Haus;0;;\n", []bool{false}},
		"angehakt":    {neu + "\n2026-10-01;A;;Wartung;;;5;Ganzes Haus;0;;1\n", []bool{true}},
	} {
		mux, db := sonderkostenMux(t)
		c := loginCookies(t, mux, "vermieter", "geheim")
		if w := postSonderkostenImport(t, mux, c, f.csv); w.Code != http.StatusFound {
			t.Errorf("%s: status %d: %s", name, w.Code, w.Body)
			continue
		}
		alle, err := store.AllSonderkosten(db)
		if err != nil || len(alle) != len(f.want) {
			t.Fatalf("%s: %d Einträge, %v", name, len(alle), err)
		}
		for i, s := range alle {
			if s.InFixkosten != f.want[i] {
				t.Errorf("%s: %s InFixkosten = %v, want %v", name, s.Betreff, s.InFixkosten, f.want[i])
			}
		}
	}

	for name, zeile := range map[string]string{
		"umlegbar": "2026-10-01;A;;Wartung;;;5;Ganzes Haus;1;qm;1",
		"Wert":     "2026-10-01;A;;Wartung;;;5;Ganzes Haus;0;;ja",
	} {
		mux, _ := sonderkostenMux(t)
		c := loginCookies(t, mux, "vermieter", "geheim")
		w := postSonderkostenImport(t, mux, c, neu+"\n"+zeile+"\n")
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Zeile 2: ") || !strings.Contains(w.Body.String(), "in den Fixkosten") && !strings.Contains(w.Body.String(), "in_fixkosten") {
			t.Errorf("%s: status %d: %s", name, w.Code, w.Body)
		}
	}
}
