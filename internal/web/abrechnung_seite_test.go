package web

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// getAbrechnung renders /abrechnung with the given query string and returns
// status and body. headers are added to the request (e.g. X-Ingress-Path).
func getAbrechnung(t *testing.T, mux *http.ServeMux, query string, headers map[string]string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/abrechnung"+query, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func mustContain(t *testing.T, body string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(body, want) {
			t.Errorf("body does not contain %q", want)
		}
	}
}

// between returns the text after the first start and before the next end
// following it, or "" if either is missing.
func between(s, start, end string) string {
	i := strings.Index(s, start)
	if i < 0 {
		return ""
	}
	s = s[i+len(start):]
	j := strings.Index(s, end)
	if j < 0 {
		return ""
	}
	return s[:j]
}

func mustNotContain(t *testing.T, body string, nots ...string) {
	t.Helper()
	for _, not := range nots {
		if strings.Contains(body, not) {
			t.Errorf("body contains %q, want it absent", not)
		}
	}
}

// demoMux is a mux over a demo-seeded database (months 2023-08 to 2026-10):
// 2023 is the Teiljahr, 2024 and 2025 are complete, 2026 misses Nov and Dec.
func demoMux(t *testing.T) *http.ServeMux {
	t.Helper()
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	// The demo rents out both Wohnungen; these tests need the Eigennutzung path.
	setStatus(t, db, 1, store.StatusEigennutzung)
	// Its Mietverhältnis goes too: its months would not be Eigennutzung.
	if _, err := db.Exec(`DELETE FROM mietverhaeltnisse WHERE apartment_id = 1`); err != nil {
		t.Fatal(err)
	}
	return vermieterMux(t, db, openTestDB(t), "", "")
}

func TestAbrechnungJahreUndStandard(t *testing.T) {
	periods := []*store.LatestPeriod{
		{ID: 3, ReadingDate: "2026-01-05", Monat: "2025-12-01"}, // Abrechnungsmonat wins over the reading date
		{ID: 2, ReadingDate: "2025-06-10", Monat: "2025-06-01"},
		{ID: 1, ReadingDate: "2024-12-30", Monat: ""}, // a Teilstand: the reading date counts
	}
	eingaben := []*store.FixkostenEingabeDetails{{ID: 1, Monat: "2027-02-01"}}
	got := abrechnungJahre(abr.Daten{Periods: periods, Eingaben: eingaben})
	if len(got) != 3 || got[0] != 2027 || got[1] != 2025 || got[2] != 2024 {
		t.Errorf("abrechnungJahre = %v, want [2027 2025 2024] newest first, each once", got)
	}

	apartments := []store.Apartment{{ID: 1, Status: store.StatusEigennutzung}, {ID: 2, Status: store.StatusVermietet}}
	if got := standardWohnung(apartments); got != 2 {
		t.Errorf("standardWohnung = %d, want the first rented one (2)", got)
	}
	apartments[1].Status = store.StatusEigennutzung
	if got := standardWohnung(apartments); got != 1 {
		t.Errorf("standardWohnung without a rented apartment = %d, want 1", got)
	}
}

func TestAbrechnungSeite_KeineDaten(t *testing.T) {
	mux := vermieterMux(t, openTestDB(t), openTestDB(t), "", "")
	code, body := getAbrechnung(t, mux, "", nil)
	if code != http.StatusOK {
		t.Fatalf("status = %d, want %d", code, http.StatusOK)
	}
	mustContain(t, body, "Noch keine Daten für eine Abrechnung", "</html>")
	mustNotContain(t, body, `name="jahr"`)
}

func TestAbrechnungSeite_Vorbelegung(t *testing.T) {
	mux := demoMux(t)
	code, body := getAbrechnung(t, mux, "", nil)
	if code != http.StatusOK {
		t.Fatalf("status = %d, want %d", code, http.StatusOK)
	}
	// Newest complete year (2025, 2026 is incomplete) and the rented apartment.
	mustContain(t, body,
		"Nebenkostenabrechnung 2025",
		`<option value="2025" selected>`,
		`name="wohnung" onchange="this.form.submit()">`,
		`<option value="2" selected>Wohnung 2 (Vermietung)</option>`,
		`Wohnung 1 (Eigennutzung)</option>`,
		"Zeitraum: 01.01.2025 bis 31.12.2025",
		"</html>")

	t.Run("gueltige Parameter gewinnen", func(t *testing.T) {
		_, body := getAbrechnung(t, mux, "?jahr=2024&wohnung=1", nil)
		mustContain(t, body, "Nebenkostenabrechnung 2024",
			`<option value="1" selected>Wohnung 1 (Eigennutzung)</option>`,
			`Wohnung 2 (Vermietung)</option>`)
		mustNotContain(t, body, `<option value="2" selected>Wohnung 2`)
	})
	t.Run("Wohnung 2 per Parameter ist vorgewählt", func(t *testing.T) {
		_, body := getAbrechnung(t, mux, "?jahr=2024&wohnung=2", nil)
		mustContain(t, body, `<option value="2" selected>Wohnung 2 (Vermietung)</option>`)
		mustNotContain(t, body, `<option value="1" selected>Wohnung 1`)
	})
	t.Run("keine Wohnungs-Buttons und kein verstecktes Feld", func(t *testing.T) {
		_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
		// The select and its options sit inside the GET form.
		form := between(body, `<form method="get"`, `</form>`)
		// In that form the select is the only control named wohnung, whatever the
		// attribute order. The choice of a new Abschlag is a form of its own.
		if n := strings.Count(form, `name="wohnung"`); n != 1 {
			t.Errorf(`name="wohnung" occurs %d times, want 1 (the select)`, n)
		}
		sel := between(form, `<select id="f-wohnung" name="wohnung" onchange="this.form.submit()">`, `</select>`)
		mustContain(t, sel, `<option value="1"`, `<option value="2" selected>`)
	})
	t.Run("ungueltige Parameter fallen auf die Vorbelegung zurueck", func(t *testing.T) {
		for _, q := range []string{"?jahr=1999&wohnung=9", "?jahr=abc&wohnung=", "?jahr=2030"} {
			code, body := getAbrechnung(t, mux, q, nil)
			if code != http.StatusOK {
				t.Errorf("%s: status = %d, want %d", q, code, http.StatusOK)
			}
			mustContain(t, body, "Nebenkostenabrechnung 2025")
		}
	})
}

func TestAbrechnungSeite_Maengelliste(t *testing.T) {
	mux := demoMux(t)
	_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", map[string]string{"X-Ingress-Path": "/api/hassio_ingress/abc"})
	mustContain(t, body,
		"Abrechnung 2026 nicht möglich",
		"Ablesung fehlt: November 2026",
		"Fixkosteneingabe fehlt: November 2026",
		// Links to fix a finding carry the ingress base.
		`href="/api/hassio_ingress/abc/ablesungen/neu"`,
		`href="/api/hassio_ingress/abc/fixkosten/neu"`)
	mustNotContain(t, body, "Nebenkostenabrechnung 2026", "Drucken")
}

func TestAbrechnungSeite_FixkostenUnvollstaendig(t *testing.T) {
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	var id int64
	if err := db.QueryRow(`SELECT id FROM fixkosten_eingaben WHERE monat = '2025-06-01'`).Scan(&id); err != nil {
		t.Fatalf("Eingabe Juni 2025: %v", err)
	}
	if _, err := db.Exec(`UPDATE fixkosten_eingaben SET strompreis = NULL WHERE id = ?`, id); err != nil {
		t.Fatalf("Strompreis entfernen: %v", err)
	}
	_, body := getAbrechnung(t, vermieterMux(t, db, openTestDB(t), "", ""), "?jahr=2025&wohnung=2", map[string]string{"X-Ingress-Path": "/api/hassio_ingress/abc"})
	mustContain(t, body,
		"Abrechnung 2025 nicht möglich",
		"Fixkosteneingabe ist unvollständig: Juni 2025",
		"Fixkosten ergänzen",
		fmt.Sprintf(`href="/api/hassio_ingress/abc/fixkosten/%d/bearbeiten"`, id))
}

func TestAbrechnungSeite_Eigennutzung(t *testing.T) {
	mux := demoMux(t)
	_, body := getAbrechnung(t, mux, "?jahr=2024&wohnung=1", nil)
	mustContain(t, body, "Interne Übersicht, keine Nebenkostenabrechnung", "(Eigennutzung)")
	// No tenant block, no legal notes, no screen notes for the own use.
	mustNotContain(t, body, "<strong>Mieter:innen</strong>", "Belege können auf Verlangen", "Einwendungen", "Hinweise zur Abrechnung", "<h3>Hinweise</h3>", "Bankverbindung", "Rundungsdifferenzen")
}

func TestAbrechnungSeite_Hinweise(t *testing.T) {
	db := teiljahrDB(t, true)
	if _, err := db.Exec(`UPDATE haus SET iban = 'DE00 1234 5678'`); err != nil {
		t.Fatalf("set iban: %v", err)
	}
	mux := vermieterMux(t, db, openTestDB(t), "", "")

	t.Run("Nachzahlung: Frist, Aufbewahrung, Schluesselwechsel, IBAN", func(t *testing.T) {
		code, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
		if code != http.StatusOK {
			t.Fatalf("status = %d", code)
		}
		mustContain(t, body,
			`betrag nachzahlung">- `,
			"Frist: Die Abrechnung muss den Mieter:innen bis zum 31.12.2027 zugehen",
			"Aufbewahrung: Den verschickten Stand als PDF aufbewahren",
			"Wechsel des Verteilerschlüssels im Jahr bei: Wohngebäudeversicherung",
			"§ 556a Abs. 2 BGB",
			"Bankverbindung: Max Mustermann, IBAN DE00 1234 5678",
			"Belege können auf Verlangen eingesehen werden",
			"Fixkosten und Vorauszahlungen ab Oktober 2026",
			// A split position names its months.
			"(Okt 2026 bis Nov 2026)")
		// The notes and controls are screen-only.
		mustContain(t, body, `class="panel no-print"`, `class="no-print"`, "Zum Sichern als PDF: Drucken, Ziel PDF", `onclick="window.print()"`, "@media print { .no-print")
	})

	t.Run("Kontoinhaber ersetzt den Vermieter bei der Bankverbindung", func(t *testing.T) {
		if _, err := db.Exec(`UPDATE haus SET kontoinhaber = 'Max und Erika Mustermann'`); err != nil {
			t.Fatalf("set kontoinhaber: %v", err)
		}
		t.Cleanup(func() { _, _ = db.Exec(`UPDATE haus SET kontoinhaber = ''`) })
		_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
		mustContain(t, body, "Bankverbindung: Max und Erika Mustermann, IBAN DE00 1234 5678")
	})

	t.Run("Guthaben: keine Frist, keine IBAN", func(t *testing.T) {
		if _, err := db.Exec(`UPDATE nebenkosten_abschlaege SET wert = 100000 WHERE apartment_id = 2`); err != nil {
			t.Fatalf("raise Abschlag: %v", err)
		}
		_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
		mustContain(t, body, `betrag guthaben">`, "Aufbewahrung: Den verschickten Stand")
		mustNotContain(t, body, "Frist: Die Abrechnung muss", "Bankverbindung", `betrag nachzahlung">`)
	})
}

func TestAbrechnungSeite_Navigation(t *testing.T) {
	t.Run("angemeldet: Menuepunkt vorhanden", func(t *testing.T) {
		body := getDashboard(t, vermieterMux(t, openTestDB(t), openTestDB(t), "", ""), nil)
		mustContain(t, body, `href="/abrechnung">Abrechnung</a>`)
	})
	t.Run("nicht angemeldet: kein Menuepunkt", func(t *testing.T) {
		t.Setenv("VERMIETER_PASSWORD", "geheim")
		body := getDashboard(t, NewMux(openTestDB(t), openTestDB(t), "", ""), nil)
		mustNotContain(t, body, `href="/abrechnung"`)
	})
}

// A visitor who is not logged in gets no Abrechnung (it carries names,
// addresses and the IBAN) - TestRouten_Verdrahtung checks the
// redirect, this checks that no data leaks with it.
func TestAbrechnungSeite_NichtAngemeldetKeineDaten(t *testing.T) {
	t.Setenv("VERMIETER_PASSWORD", "geheim")
	db := teiljahrDB(t, true)
	mux := NewMux(db, openTestDB(t), "", "")
	code, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
	if code != http.StatusFound {
		t.Fatalf("status = %d, want a redirect to the login", code)
	}
	mustNotContain(t, body, "Erika Beispiel", "Max Mustermann")
}

// TestAbrechnungSeite_Layout checks the structure of the A4 layout (Variante
// D of the prototype): head with result box, two columns with a sidebar, the
// Anhang on its own page, and the print/mobile rules.
func TestAbrechnungSeite_Layout(t *testing.T) {
	mux := demoMux(t)
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)

	t.Run("Aufbau", func(t *testing.T) {
		mustContain(t, body,
			`class="abr-ergebnis"`, `class="abr-body"`, `class="abr-haupt"`, `<aside class="abr-seite">`,
			"<h3>Fixkosten</h3>", "<h3>Verbrauchsabhängig</h3>", "<h3>Saldoberechnung</h3>",
			`<div class="anhang">`, "<h3>Anlage 7: Verbrauchsübersicht</h3>", "<h3>Anlage 3: Bezugsgrößen der Verteilerschlüssel</h3>", "<h3>Anlage 4: Personenzahl je Monat</h3>")
		// The sidebar carries the calculation and the notes, the notes name the legal basis.
		mustContain(t, body, "<h3>Hinweise</h3>", "Belege können auf Verlangen eingesehen werden")
		mustNotContain(t, body, "Rundungsdifferenzen")
		// The month table of the heating has no weighting and no Personen column.
		mustNotContain(t, body, "Gewichtung</th>")
	})

	t.Run("Druck: immer DIN A4, hell, ohne Bedienelemente", func(t *testing.T) {
		const seitenzahl = `@bottom-right { content: "Seite " counter(page) " von " counter(pages); font: 8pt sans-serif; }`
		mustContain(t, body,
			"@page { size: A4; margin: 14mm 15mm 16mm; "+seitenzahl+" }",
			"@page quer { size: A4 landscape; margin: 14mm 12mm 16mm; "+seitenzahl+" }",
			"break-before: page",
			".anlage { break-inside: avoid; }", "thead { display: table-header-group; }",
			"--bg: #fff !important", "--text: #000 !important",
			`<header class="no-print">`,       // brand, navigation and the theme switch
			`<h1 class="no-print">Abrechnung`, // the page title above the document
			// Pico reads its own variables in dark mode: print resets them too.
			"--pico-background-color: #fff !important", "--pico-color: #000 !important", "box-shadow: none;")
	})

	t.Run("Mobil nur am Bildschirm", func(t *testing.T) {
		// The printable width of an A4 page is below 760px too: a plain
		// max-width rule would print the card layout (8 pages instead of 3).
		mustContain(t, body, "@media screen and (max-width: 760px)", `data-l="Betrag"`)
		mustNotContain(t, body, "@media (max-width: 760px)")
	})
}

// TestAbrechnungSeite_GewaehlteWohnungFett checks that the values of the
// settled apartment are bold in the Anhang, for both apartments.
func TestAbrechnungSeite_GewaehlteWohnungFett(t *testing.T) {
	mux := demoMux(t)

	_, w2 := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
	mustContain(t, w2,
		`class="r b" data-l="Wärme Wohnung 2 (MWh)"`, `class="r" data-l="Wärme Wohnung 1 (MWh)"`,
		`class="r b" data-l="Wohnung 2"`, `class="r" data-l="Wohnung 1"`,
		`class="r b" data-l="Fixkosten Wohnung 2"`, `class="r" data-l="Fixkosten Wohnung 1"`,
		`<th class="r sel">Anteil Wohnung 2</th>`)
	// Its own meters: Strom, Wasser, Wärme and the Wallbox-Einzelzähler of
	// Wohnung 2 (the demo has readings for it in 2025), nothing of Wohnung 1.
	if got := strings.Count(w2, `<tr class="b">`); got != 4 {
		t.Errorf("bold meter rows for Wohnung 2 = %d, want 4 (Strom, Wasser, Wärme, Wallbox)", got)
	}

	_, w1 := getAbrechnung(t, mux, "?jahr=2025&wohnung=1", nil)
	mustContain(t, w1,
		`class="r b" data-l="Wärme Wohnung 1 (MWh)"`, `class="r" data-l="Wärme Wohnung 2 (MWh)"`,
		`class="r b" data-l="Wohnung 1"`, `<th class="r sel">Anteil Wohnung 1</th>`)
	if got := strings.Count(w1, `<tr class="b">`); got != 2 {
		t.Errorf("bold meter rows for Wohnung 1 = %d, want 2 (its heat meter and its Wallbox-Einzelzähler)", got)
	}
}

func TestBerechneAbrechnung_VerbrauchEigenUndBezugsgroessen(t *testing.T) {
	db := teiljahrDB(t, true)
	for _, tc := range []struct {
		apartmentID int64
		wantEigen   []string
	}{
		{2, []string{"Zwischenstromzähler Wohnung 2", "Zwischenwasserzähler Wohnung 2", "Wärmemengenzähler Wohnung 2"}},
		{1, []string{"Wärmemengenzähler Wohnung 1"}},
	} {
		erg, err := berechneAbrechnungDB(db, 2026, tc.apartmentID)
		if err != nil || erg.Abrechnung == nil {
			t.Fatalf("Wohnung %d: err %v, Maengel %v", tc.apartmentID, err, maengelTexte(erg.Pruefung))
		}
		var eigen []string
		for _, v := range erg.Abrechnung.Verbrauch {
			if v.Eigen {
				eigen = append(eigen, v.Zaehler)
			}
		}
		if fmt.Sprint(eigen) != fmt.Sprint(tc.wantEigen) {
			t.Errorf("Wohnung %d: own meters = %v, want %v", tc.apartmentID, eigen, tc.wantEigen)
		}
	}

	erg, _ := berechneAbrechnungDB(db, 2026, 2)
	b := erg.Abrechnung.Bezugsgroessen
	if len(b) != 2 || b[0].Schluessel != "Wohnfläche (m²)" || b[0].W1 != 100 || b[0].W2 != 50 || b[0].Gesamt != 150 {
		t.Errorf("Wohnfläche = %+v, want 100 / 50 / 150", b)
	}
	if b[1].Schluessel != "Flurstück (m²)" || b[1].W1 != 600 || b[1].W2 != 400 || b[1].Gesamt != 1000 {
		t.Errorf("Flurstück = %+v, want 600 / 400 / 1000", b[1])
	}
	for _, v := range erg.Abrechnung.Verbrauch {
		if strings.Contains(v.Einheit, "m3") {
			t.Errorf("Einheit %q of %s, want m³", v.Einheit, v.Zaehler)
		}
	}
}

func TestAbrechnungSeite_Teilzeitraum(t *testing.T) {
	db := teiljahrDB(t, true)
	mux := vermieterMux(t, db, openTestDB(t), "", "")

	t.Run("Standard: Jahr, Felder verborgen", func(t *testing.T) {
		_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
		mustContain(t, body, "Nebenkostenabrechnung 2026", `id="zeitraum-felder" hidden`, ".zeitraum-felder[hidden] { display: none; }")
		mustNotContain(t, body, "Wechsel der Mietpartei: Ein Monat gehört")
	})
	t.Run("Haken: Zeitraum, Titel, Frist, Hinweis", func(t *testing.T) {
		_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2&teil=1&von=10&bis=11", nil)
		mustContain(t, body,
			"Nebenkostenabrechnung Oktober 2026 bis November 2026",
			"Zeitraum: 01.10.2026 bis 30.11.2026",
			"Frist: Die Abrechnung muss den Mieter:innen bis zum 30.11.2027 zugehen",
			"Wechsel der Mietpartei: Ein Monat gehört ganz zu dem Zeitraum",
			`name="teil" value="1" checked`,
			`<option value="10" selected>Oktober`, `<option value="11" selected>November`)
		mustNotContain(t, body, `id="zeitraum-felder" hidden`)
	})
	t.Run("ungueltiger Bereich oder ohne Haken: ganzes Jahr", func(t *testing.T) {
		for _, q := range []string{"&teil=1&von=11&bis=10", "&teil=1&von=0&bis=13", "&teil=1&von=x", "&von=10&bis=11"} {
			_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2"+q, nil)
			mustContain(t, body, "Nebenkostenabrechnung 2026")
		}
	})
}

// TestAbrechnungSeite_Anlagen checks the numbered Anlagen of the Anhang for
// both Wohnungen: the headings and the list on page 1 carry the same numbers
// and titles in the order rules first, then the result, then the Belege, and
// each Anlage is its own block that does not break.
func TestAbrechnungSeite_Anlagen(t *testing.T) {
	want := []string{
		"Anlage 1: Verteilung des PV-Stroms",
		"Anlage 2: Verteilerschlüssel",
		"Anlage 3: Bezugsgrößen der Verteilerschlüssel",
		"Anlage 4: Personenzahl je Monat",
		"Anlage 5: Monatsverlauf und Saldo",
		"Anlage 6: Heizung und Warmwasser je Monat",
		"Anlage 7: Verbrauchsübersicht",
		"Anlage 8: Zählerstände",
	}
	for _, wohnung := range []string{"1", "2"} {
		t.Run("Wohnung "+wohnung, func(t *testing.T) {
			mux := demoMux(t)
			_, body := getAbrechnung(t, mux, "?jahr=2025&neu=0&wohnung="+wohnung, nil)

			headings := regexp.MustCompile(`<h3>(Anlage \d+: [^<]*)</h3>`).FindAllStringSubmatch(body, -1)
			var got []string
			for _, m := range headings {
				got = append(got, m[1])
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("headings = %v, want %v", got, want)
			}

			liste := regexp.MustCompile(`<li value="(\d+)">([^<]*)</li>`).FindAllStringSubmatch(body, -1)
			var items []string
			for _, m := range liste {
				items = append(items, "Anlage "+m[1]+": "+m[2])
			}
			if !reflect.DeepEqual(items, want) {
				t.Errorf("Anlagenliste = %v, want %v", items, want)
			}

			// The list sits in the sidebar of page 1, before the Anhang.
			if strings.Index(body, `class="klein anlagen-liste"`) > strings.Index(body, `<div class="anhang">`) {
				t.Error("Anlagenliste steht nicht vor dem Anhang")
			}
			if got := strings.Count(body, `<section class="anlage`); got != len(want) {
				t.Errorf("Anlage blocks = %d, want %d", got, len(want))
			}
		})
	}
}

// TestAbrechnungSeite_VerteilerschluesselJeZeile checks that Anlage 2 shows
// each Schlüssel in its own paragraph, with the Heizung weighting computed.
func TestAbrechnungSeite_VerteilerschluesselJeZeile(t *testing.T) {
	mux := demoMux(t)
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)

	i := strings.Index(body, `id="anlage-schluessel"`)
	if i < 0 {
		t.Fatal("keine Anlage Verteilerschlüssel")
	}
	sektion := body[i : i+strings.Index(body[i:], "</section>")]
	absaetze := regexp.MustCompile(`(?s)<p[^>]*>(.*?)</p>`).FindAllStringSubmatch(sektion, -1)
	var got []string
	for _, m := range absaetze {
		got = append(got, m[1])
	}
	if len(got) != 5 {
		t.Fatalf("Zeilen = %d, want 5: %v", len(got), got)
	}
	for k, prefix := range []string{
		"<strong>Je Wohneinheit:</strong> beide Wohnungen zu gleichen Teilen.",
		"<strong>Wohnfläche:</strong> Anteil an der Gesamtwohnfläche laut Tabelle.",
		"<strong>Flurstück:</strong> Anteil am Grundstück laut Tabelle.",
		"<strong>Personen:</strong> Personenzahl je Monat laut Fixkosteneingabe, über den Zeitraum gewichtet.",
		"<strong>Heizung und Warmwasser:</strong> Die Kosten des Wärmepumpenstroms werden nach gemessenem Wärmeverbrauch und nach Wohnfläche im Verhältnis ",
	} {
		if !strings.HasPrefix(strings.TrimSpace(got[k]), prefix) {
			t.Errorf("Zeile %d = %q, want prefix %q", k+1, got[k], prefix)
		}
	}
	if !regexp.MustCompile(`im Verhältnis 70 % zu 30 % verteilt\.`).MatchString(got[4]) {
		t.Errorf("Heizungs-Gewichtung fehlt: %q", got[4])
	}
}

// TestAbrechnungSeite_Monatsverlauf checks that the Monatsverlauf (Anlage 5)
// is rendered with its rows and the sum row, without a second "Jahressaldo".
func TestAbrechnungSeite_Monatsverlauf(t *testing.T) {
	mux := demoMux(t)
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)

	mustContain(t, body,
		"<h3>Anlage 5: Monatsverlauf und Saldo</h3>",
		`data-l="Saldo kumuliert"`, "Januar 2025", "Dezember 2025",
		"sowie der Strom Wohnung 2")
	// The Monatsverlauf is directly followed by the Heizung Anlage.
	if strings.Index(body, "Anlage 5: Monatsverlauf") > strings.Index(body, "Anlage 6: Heizung") {
		t.Error("Anlage 5 steht nicht vor Anlage 6")
	}
	mustNotContain(t, body, "Jahressaldo")
	// The Ergebnis is the Endsaldo including the Übertrag from 2023 and 2024
	// (#558), so the page shows it in the Ergebnis on top, in the
	// Saldoberechnung and in the sum row of the table.
	// The demo data has PV self-consumption in summer, which lowers the grid draw.
	// The Warmwasser split of the months with one person in Wohnung 2 in the
	// Ablesung now follows the two persons of their Fixkosteneingabe (#359).
	// From July 2025 the heat pump gets the PV first in the demo (#623).
	if got := strings.Count(body, "545,85"); got < 3 {
		t.Errorf("Endsaldo - 545,85 € erscheint %d Mal, want at least 3 (Ergebnis, Saldoberechnung, Summenzeile)", got)
	}
}

// TestAbrechnungSeite_Zaehlerstaende checks the Zählerstände: the meters as columns,
// the Ausgangsstand, the landscape page rule in the right order and the
// Anlage as the last block of the Anhang.
func TestAbrechnungSeite_Zaehlerstaende(t *testing.T) {
	mux := demoMux(t)
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2&neu=0", nil)

	mustContain(t, body,
		"<h3>Anlage 8: Zählerstände</h3>", `id="anlage-zaehlerstaende"`, "Ausgangsstand",
		"Ablesedatum", "Abrechnungsmonat", "Wallboxen", "01.12.2024", "Dezember 2024")
	// Nothing Wohnung 2 does not pay by (#704).
	mustNotContain(t, body, "Einspeisung (PV)", "Wasser gesamt", "Einspeisezähler")

	// The named page must come after the default @page rule, or Chrome keeps
	// everything in portrait.
	standard := strings.Index(body, "@page { size: A4;")
	quer := strings.Index(body, "@page quer { size: A4 landscape;")
	if standard < 0 || quer < 0 || quer < standard {
		t.Errorf("@page quer (%d) must follow the default @page (%d)", quer, standard)
	}
	mustContain(t, body, ".anlage-quer { page: quer; break-before: page; }")

	// Zählerstände is the last block of the Anhang: after it only closing tags.
	rest := body[strings.Index(body, `id="anlage-zaehlerstaende"`):]
	rest = rest[strings.Index(rest, "</section>")+len("</section>"):]
	nach := regexp.MustCompile(`(?s)^(\s|</div>)*`).FindString(rest)
	if after := strings.TrimPrefix(rest, nach); strings.Contains(after[:min(len(after), 400)], "<section") || strings.Contains(after[:min(len(after), 400)], "<h3") {
		t.Errorf("there is more content after the Zählerstände: %q", after[:min(len(after), 120)])
	}

	// Not in the card layout: the mobile rules keep it a table.
	mustContain(t, body, ".anlage-quer table { display: table;")
	mustNotContain(t, body, `data-l="Strom gesamt"`)
}

// TestAbrechnungSeite_Uebertrag checks the Übertrag Vorjahre in Anlage 4: the
// row and the explaining footnote, and the note when it cannot be calculated.
func TestAbrechnungSeite_Uebertrag(t *testing.T) {
	t.Run("Übertrag und Fußnote", func(t *testing.T) {
		_, body := getAbrechnung(t, demoMux(t), "?jahr=2025&wohnung=2", nil)
		mustContain(t, body, "<em>Übertrag Vorjahre</em>", "Übertrag Vorjahre: Saldo aus Nebenkostenabschlag minus Kosten der Monate")
		mustNotContain(t, body, "Übertrag nicht berechenbar")
	})

	t.Run("nicht berechenbar", func(t *testing.T) {
		db := openTestDB(t)
		if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
			t.Fatalf("SeedDemoData: %v", err)
		}
		eingaben, err := store.AllFixkostenEingabenDetails(db)
		if err != nil {
			t.Fatalf("AllFixkostenEingabenDetails: %v", err)
		}
		for _, e := range eingaben {
			if e.Monat == "2024-06-01" {
				if err := store.DeleteFixkostenEingabe(db, e.ID); err != nil {
					t.Fatalf("DeleteFixkostenEingabe: %v", err)
				}
			}
		}
		mux := vermieterMux(t, db, openTestDB(t), "", "")
		_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
		mustContain(t, body, "Übertrag nicht berechenbar: Fixkosteneingabe fehlt: Juni 2024")
		mustNotContain(t, body, "<em>Übertrag Vorjahre</em>")
	})
}

// abrechnungVorgewaehlt renders /abrechnung without a year for the apartment
// with a fixed current year and returns the selected year.
func abrechnungVorgewaehlt(t *testing.T, db *sql.DB, jetzt int, wohnung int) (string, string) {
	t.Helper()
	z := vermieterZugang()
	h := withDB(db, db, z.Gate(NurVermieter, handleAbrechnung(z, func() int { return jetzt })))
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/abrechnung?wohnung=%d", wohnung), nil)
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	body := w.Body.String()
	m := regexp.MustCompile(`<option value="(\d{4})" selected>`).FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("no selected year in body")
	}
	return m[1], body
}

func TestAbrechnungSeite_VorauswahlMitFesterUhr(t *testing.T) {
	demo := func(t *testing.T) *sql.DB {
		db := openTestDB(t)
		if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
			t.Fatalf("SeedDemoData: %v", err)
		}
		return db
	}
	eingabe := func(t *testing.T, db *sql.DB, monat string) {
		t.Helper()
		if _, err := db.Exec(`INSERT INTO fixkosten_eingaben (monat) VALUES (?)`, monat); err != nil {
			t.Fatalf("Fixkosteneingabe %s: %v", monat, err)
		}
	}
	cases := []struct {
		name  string
		setup func(t *testing.T) *sql.DB
		jetzt int
		want  string
	}{
		{"laufendes Jahr nicht abrechenbar, Vorjahr abrechenbar", demo, 2026, "2025"},
		{"Eintrag im Folgejahr verschiebt die Vorauswahl nicht", func(t *testing.T) *sql.DB {
			db := demo(t)
			eingabe(t, db, "2027-01-01")
			return db
		}, 2026, "2025"},
		{"laufendes Jahr abrechenbar, neuere Jahre ignoriert", demo, 2024, "2024"},
		{"nichts abrechenbar: laufendes Jahr mit Daten statt Folgejahr", func(t *testing.T) *sql.DB {
			db := openTestDB(t)
			eingabe(t, db, "2026-03-01")
			eingabe(t, db, "2027-01-01")
			return db
		}, 2026, "2026"},
		{"nichts abrechenbar, laufendes Jahr ohne Daten: neuestes Vergangenes", func(t *testing.T) *sql.DB {
			db := openTestDB(t)
			eingabe(t, db, "2025-03-01")
			eingabe(t, db, "2027-01-01")
			return db
		}, 2026, "2025"},
		{"nur Zukunftsdaten: neuestes Jahr", func(t *testing.T) *sql.DB {
			db := openTestDB(t)
			eingabe(t, db, "2027-01-01")
			eingabe(t, db, "2028-01-01")
			return db
		}, 2026, "2028"},
	}
	for _, c := range cases {
		for _, wohnung := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s/Wohnung %d", c.name, wohnung), func(t *testing.T) {
				got, _ := abrechnungVorgewaehlt(t, c.setup(t), c.jetzt, wohnung)
				if got != c.want {
					t.Errorf("vorgewähltes Jahr = %s, want %s", got, c.want)
				}
			})
		}
	}

	t.Run("Jahresliste behaelt Zukunftsjahre", func(t *testing.T) {
		db := demo(t)
		eingabe(t, db, "2027-01-01")
		_, body := abrechnungVorgewaehlt(t, db, 2026, 2)
		mustContain(t, body, `<option value="2027"`, `<option value="2026"`, `<option value="2025" selected>`)
	})

	t.Run("Mangelliste gehoert zum laufenden Jahr, nicht zum Folgejahr", func(t *testing.T) {
		db := openTestDB(t)
		eingabe(t, db, "2026-03-01")
		eingabe(t, db, "2027-01-01")
		_, body := abrechnungVorgewaehlt(t, db, 2026, 2)
		mustContain(t, body, "Abrechnung 2026 nicht möglich")
		mustNotContain(t, body, "Abrechnung 2027 nicht möglich")
	})

	t.Run("explizit gewaehltes Zukunftsjahr bleibt", func(t *testing.T) {
		db := demo(t)
		eingabe(t, db, "2027-01-01")
		z := vermieterZugang()
		h := withDB(db, db, z.Gate(NurVermieter, handleAbrechnung(z, func() int { return 2026 })))
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest(http.MethodGet, "/abrechnung?jahr=2027&wohnung=2", nil))
		mustContain(t, w.Body.String(), `<option value="2027" selected>`, "Abrechnung 2027 nicht möglich")
	})
}
