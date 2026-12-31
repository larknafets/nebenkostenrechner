package web

import (
	"database/sql"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #595: the Steuerübersicht under /abrechnung?art=steuer, through
// the HTTP seam. The expected values are worked out by hand in the comments.

const steuerAnfrage = "?art=steuer&jahr="

// steuerDB has Wohnung 1 with 120 m2 and Wohnung 2 with 80 m2 (house 200 m2,
// Anteil of Wohnung 2 alone 40 %). Both are still rented, the tests change
// the status after the months are stored.
func steuerDB(t *testing.T) *sql.DB {
	t.Helper()
	db := openTestDB(t)
	if _, err := db.Exec(`UPDATE apartments SET qm = 120 WHERE id = 1`); err != nil {
		t.Fatalf("qm 1: %v", err)
	}
	if _, err := db.Exec(`UPDATE apartments SET qm = 80 WHERE id = 2`); err != nil {
		t.Fatalf("qm 2: %v", err)
	}
	setStatus(t, db, 1, store.StatusVermietet)
	return db
}

// steuerMonat stores a Fixkosteneingabe with the given Miete, Abschlag and
// Einmalzahlung of Wohnung 2 (Wohnung 1: nothing, 0 Abschlag).
func steuerMonat(t *testing.T, db *sql.DB, monat string, miete, abschlag, einmal float64) {
	t.Helper()
	in := seedFixkostenInput(monat)
	in.Abschlag = map[int64]float64{1: 0, 2: abschlag}
	in.Miete = map[int64]float64{1: 0, 2: miete}
	if einmal != 0 {
		in.Einmalzahlung = map[int64]float64{2: einmal}
	}
	if _, err := store.CreateFixkostenEingabe(db, in); err != nil {
		t.Fatalf("CreateFixkostenEingabe %s: %v", monat, err)
	}
}

func steuerSeite(t *testing.T, db *sql.DB, jahr string) string {
	t.Helper()
	code, body := getAbrechnung(t, vermieterMux(t, db, openTestDB(t), "", ""), steuerAnfrage+jahr, nil)
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	return body
}

// text is the visible text of an HTML fragment with collapsed whitespace.
func text(s string) string {
	s = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(s, " ")
	s = strings.NewReplacer("&nbsp;", " ", "&#43;", "+", "&#34;", `"`).Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// Wohnung 2 is rented from July 2025 (July rent-free but with an Abschlag),
// and no longer today. January has an Einmalzahlung although the month is not
// rented, December pays one back.
func steuerDB2025(t *testing.T) *sql.DB {
	db := steuerDB(t)
	for _, m := range []string{"01", "02", "03", "04", "05", "06"} {
		e := 0.0
		if m == "01" {
			e = 20
		}
		steuerMonat(t, db, "2025-"+m+"-01", 0, 0, e)
	}
	steuerMonat(t, db, "2025-07-01", 0, 100, 0)
	for _, m := range []string{"08", "09", "10", "11"} {
		steuerMonat(t, db, "2025-"+m+"-01", 500, 100, 0)
	}
	steuerMonat(t, db, "2025-12-01", 500, 100, -75)
	setStatus(t, db, 2, store.StatusEigennutzung)
	setStatus(t, db, 1, store.StatusEigennutzung)
	return db
}

func TestSteuerUebersicht_KopfUndEinnahmen(t *testing.T) {
	body := steuerSeite(t, steuerDB2025(t), "2025")
	seite := text(between(body, `<div class="panel abrechnung"`, "</html>"))

	// Wohnung 2 counts July to December: 6 months. Kaltmiete 5 x 500 =
	// 2.500,00, Abschläge 6 x 100 = 600,00, Einmalzahlungen +20,00 and
	// -75,00 (both listed, whatever the month), Summe 2500 + 600 + 20 - 75.
	for _, want := range []string{
		"Steuerübersicht 2025",
		"Wohnfläche gesamt 200 m²",
		"Wohnfläche vermietet 80 m²",
		"Anteil 40 %",
		"Wohnung 2 6 Monate",
		"Kaltmiete Wohnung 2 2.500,00 €",
		"Nebenkostenabschläge Wohnung 2 600,00 €",
		"Einmalzahlung Januar 2025 Wohnung 2 20,00 €",
		"Einmalzahlung Dezember 2025 Wohnung 2 -75,00 €",
		"Summe Einnahmen 3.045,00 €",
	} {
		if !strings.Contains(seite, want) {
			t.Errorf("Seite enthält nicht %q\n%s", want, seite)
		}
	}
	if strings.Contains(seite, "keine Miete erfasst") {
		t.Error("Warnung ohne Grund")
	}
	// No "Einnahmen minus Kosten" and no Anlage V line numbers.
	for _, not := range []string{"Einnahmen minus Kosten", "Zeile "} {
		if strings.Contains(seite, not) {
			t.Errorf("Seite enthält %q", not)
		}
	}
}

func TestSteuerUebersicht_JahrOhneMieteWarnt(t *testing.T) {
	db := steuerDB(t)
	steuerMonat(t, db, "2024-03-01", 0, 0, 0)
	setStatus(t, db, 1, store.StatusEigennutzung) // Wohnung 2 stays rented today
	seite := text(between(steuerSeite(t, db, "2024"), `<div class="panel abrechnung"`, "</html>"))
	for _, want := range []string{
		"In diesem Jahr ist keine Miete erfasst",
		"Kosten sind nur abziehbar, wenn damals schon vermietet werden sollte",
		"Wohnfläche vermietet 80 m²", "Anteil 40 %", "Wohnung 2 0 Monate",
		"Summe Einnahmen 0,00 €",
	} {
		if !strings.Contains(seite, want) {
			t.Errorf("Seite enthält nicht %q\n%s", want, seite)
		}
	}
}

func TestSteuerUebersicht_EinmalzahlungOhneMietwohnung(t *testing.T) {
	db := steuerDB(t)
	steuerMonat(t, db, "2023-03-01", 0, 0, -30)
	setStatus(t, db, 1, store.StatusEigennutzung)
	setStatus(t, db, 2, store.StatusEigennutzung)
	seite := text(between(steuerSeite(t, db, "2023"), `<div class="panel abrechnung"`, "</html>"))
	for _, want := range []string{
		"Einmalzahlung März 2023 Wohnung 2 -30,00 €", "Summe Einnahmen -30,00 €",
		"Wohnfläche vermietet 0 m²", "Anteil 0 %",
	} {
		if !strings.Contains(seite, want) {
			t.Errorf("Seite enthält nicht %q\n%s", want, seite)
		}
	}
	if strings.Contains(seite, "keine Miete erfasst") {
		t.Error("Warnung ohne Mietwohnung: es gibt keine Wohnung mit Status Vermietung")
	}
}

func TestSteuerUebersicht_HinweisStattZahlen(t *testing.T) {
	t.Run("weder Mietwohnung noch Einmalzahlung", func(t *testing.T) {
		db := steuerDB(t)
		steuerMonat(t, db, "2023-03-01", 0, 0, 0)
		setStatus(t, db, 2, store.StatusEigennutzung)
		setStatus(t, db, 1, store.StatusEigennutzung)
		seite := text(between(steuerSeite(t, db, "2023"), `<div class="panel abrechnung"`, "</html>"))
		mustContain(t, seite, "Keine Mietwohnung und keine Einmalzahlung in diesem Jahr")
		mustNotContain(t, seite, "Summe Einnahmen", "Kaltmiete", "Wohnfläche gesamt", "Monate vermietet")
	})
	t.Run("Wohnfläche 0", func(t *testing.T) {
		db := steuerDB2025(t)
		if _, err := db.Exec(`UPDATE apartments SET qm = 0 WHERE id = 1`); err != nil {
			t.Fatal(err)
		}
		seite := text(between(steuerSeite(t, db, "2025"), `<div class="panel abrechnung"`, "</html>"))
		mustContain(t, seite, "Eine Wohnfläche ist 0")
		mustNotContain(t, seite, "Summe Einnahmen", "Kaltmiete", "Wohnfläche gesamt", "Monate vermietet")
	})
}

func TestSteuerUebersicht_ArtUndJahresauswahl(t *testing.T) {
	db := steuerDB2025(t)
	steuerMonat(t, db, "2026-01-01", 0, 0, 0)
	mux := vermieterMux(t, db, openTestDB(t), "", "")

	_, standard := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
	mustContain(t, standard, `<select id="f-art" name="art" onchange="this.form.submit()">`, `<option value="" selected>Nebenkostenabrechnung</option>`, `<option value="steuer">Steuerübersicht</option>`)
	mustNotContain(t, standard, "Summe Einnahmen")

	_, body := getAbrechnung(t, mux, steuerAnfrage+"2025", nil)
	form := between(body, `<form method="get"`, `</form>`)
	mustContain(t, form, `<option value="steuer" selected>`, `<option value="2026"`, `<option value="2025" selected>`)
	mustNotContain(t, form, `name="wohnung"`, `name="teil"`, `name="von"`)
	// Print: a button, no menu or form in the printed page.
	mustContain(t, body, "window.print()")
	mustContain(t, body, `class="no-print"`)
}

func TestSteuerUebersicht_NurVermieter(t *testing.T) {
	db := steuerDB2025(t)
	t.Setenv("VERMIETER_PASSWORD", "geheim")
	t.Setenv("MIETER_WOHNUNG2_PASSWORD", "mieter")
	mux := NewMux(db, openTestDB(t), "", "")
	pfad := "/abrechnung" + steuerAnfrage + "2025"

	vermieter := getMitCookies(t, mux, pfad, loginCookies(t, mux, "vermieter", "geheim"))
	if vermieter.Code != http.StatusOK || !strings.Contains(vermieter.Body.String(), "Steuerübersicht 2025") {
		t.Fatalf("Vermieter: status %d", vermieter.Code)
	}
	for name, cookies := range map[string][]*http.Cookie{
		"Mieter":           loginCookies(t, mux, "mieter_wohnung2", "mieter"),
		"nicht angemeldet": nil,
	} {
		w := getMitCookies(t, mux, pfad, cookies)
		if w.Code == http.StatusOK {
			t.Errorf("%s: status 200, want no access", name)
		}
		for _, not := range []string{"Steuerübersicht", "Summe Einnahmen", "Kaltmiete", `value="steuer"`} {
			if strings.Contains(w.Body.String(), not) {
				t.Errorf("%s: Antwort enthält %q", name, not)
			}
		}
	}
	// The navigation of a Mieter does not offer it either.
	w := getMitCookies(t, mux, "/", loginCookies(t, mux, "mieter_wohnung2", "mieter"))
	mustNotContain(t, w.Body.String(), "Steuerübersicht", `value="steuer"`)
}

// #596: Wohnung 2 is rented August to December 2025 (5 months, Anteil 40 %).
// The Kostenpositionen keep their Vorgaben (Grundsteuer "Nach Wohnfläche",
// Wartungskosten PV-Anlage "Nicht abziehbar"); Grundsteuer is set to 600 EUR
// per year: 5 x 50 x 40 % = 100,00 from a total of 250,00.
func TestSteuerUebersicht_LaufendeKosten(t *testing.T) {
	db := steuerDB(t)
	for _, m := range []string{"01", "02", "03", "04", "05", "06", "07"} {
		steuerMonat(t, db, "2025-"+m+"-01", 0, 0, 0)
	}
	for _, m := range []string{"08", "09", "10", "11", "12"} {
		steuerMonat(t, db, "2025-"+m+"-01", 500, 100, 0)
	}
	if _, err := db.Exec(`UPDATE fixkosten_werte SET logik = 'qm', typ = 'jaehrlich', wert = 600
		WHERE kostenposition_id = (SELECT id FROM kostenpositionen WHERE key = 'grundsteuer')`); err != nil {
		t.Fatalf("grundsteuer: %v", err)
	}
	setStatus(t, db, 1, store.StatusEigennutzung)
	setStatus(t, db, 2, store.StatusEigennutzung)
	seite := text(between(steuerSeite(t, db, "2025"), `<div class="panel abrechnung"`, "</html>"))
	for _, want := range []string{
		"Umgelegte Kosten", "Anteilig", "Grundsteuer (gesamt 250,00 €, Anteil 40 %) 100,00 €",
		"Nicht umgelegte Kosten", "Nicht berücksichtigt", "Wartungskosten PV-Anlage Für die Steuer: nicht abziehbar",
	} {
		if !strings.Contains(seite, want) {
			t.Errorf("Seite enthält nicht %q", want)
		}
	}
	// The blocks stand after Einnahmen, in the order of the spec.
	i := strings.Index(seite, "Summe Einnahmen")
	j := strings.Index(seite, "Umgelegte Kosten")
	k := strings.Index(seite, "Nicht umgelegte Kosten")
	l := strings.Index(seite, "Nicht berücksichtigt")
	if i >= j || j >= k || k >= l {
		t.Errorf("Reihenfolge der Blöcke falsch: %d %d %d %d", i, j, k, l)
	}
}

// #598: the Hinweise at the end. Wohnung 2 (rented today) is rented since
// March 2025: January has a rent before that (hint "außerhalb"),
// February is before the start and empty (no hint), March is paid and April
// has neither Miete nor Abschlag (hint "keine Miete"). Wohnung 1 is
// Eigennutzung and never gets a month hint.
func TestSteuerUebersicht_Hinweise(t *testing.T) {
	db := steuerDB(t)
	steuerMonat(t, db, "2025-01-01", 500, 0, 0)
	steuerMonat(t, db, "2025-02-01", 0, 0, 0)
	steuerMonat(t, db, "2025-03-01", 500, 100, 0)
	steuerMonat(t, db, "2025-04-01", 0, 0, 0)
	setStatus(t, db, 1, store.StatusEigennutzung)
	einzugAm(t, db, 2, "2025-03-01")
	body := steuerSeite(t, db, "2025")
	seite := text(between(body, `<div class="panel abrechnung"`, "</html>"))

	mustContain(t, seite,
		"Hinweise",
		"Wohnung 2: April 2025 sollte vermietet sein, hat aber weder Miete noch Abschlag.",
		"Wohnung 2: Januar 2025 hat Miete oder Abschlag außerhalb eines Mietverhältnisses.",
		"Der Verbrauch ist aus den Zählerständen errechnet.",
		"Nicht enthalten sind Abschreibung, Schuldzinsen, Finanzierungskosten und Verwaltungskosten.",
		"Reparaturen stehen voll im Zahlungsjahr. Verteilung, Abschreibung und Zuschüsse sind nicht berücksichtigt",
		"selbst rechnen",
		"keine Steuerberatung",
		"Arbeitshilfe zum Abtippen, kein ausgefülltes Formular",
	)
	mustNotContain(t, seite, "Februar 2025 sollte", "Wohnung 1: ")

	// The blocks stand in the order of the spec, Hinweise last.
	pos := 0
	for _, h := range []string{"Summe Einnahmen", "Reparaturen und Instandhaltung", "Umgelegte Kosten",
		"Nicht umgelegte Kosten", "abziehbare Kosten gesamt", "Nicht berücksichtigt", "Hinweise"} {
		i := strings.Index(seite[pos:], h)
		if i < 0 {
			t.Fatalf("Block %q fehlt oder steht zu früh:\n%s", h, seite)
		}
		pos += i + len(h)
	}

	// Print: the form and the menu are no-print, the Hinweise are in the
	// printed panel.
	druck := between(body, `<div class="panel abrechnung"`, "</html>")
	mustContain(t, druck, "Hinweise")
	mustNotContain(t, druck, `class="no-print"`)
	mustContain(t, body, `<form method="get" action="`)
}

// #615: Wallbox costs without a Wohnung stand under "Nicht berücksichtigt".
func TestSteuerUebersicht_WallboxOhneZuordnung(t *testing.T) {
	db := steuerDB(t)
	readings := map[string]float64{}
	for i, datum := range []string{"2024-12-28", "2025-01-28"} {
		for j, k := range store.MeterKeys {
			readings[k] = float64(i * (j + 1) * 10)
		}
		readings["strom_gesamt"], readings["wasser_gesamt"] = float64(i*1000), float64(i*1000)
		monat := datum[:7] + "-01"
		if _, err := store.CreatePeriod(db, store.PeriodInput{ReadingDate: datum, Monat: monat, Readings: readings}); err != nil {
			t.Fatalf("CreatePeriod %s: %v", datum, err)
		}
	}
	in := seedFixkostenInput("2025-01-01")
	in.Miete = map[int64]float64{1: 0, 2: 500}
	in.Strompreis = store.Float64(0.25)
	in.FrischwasserPreis, in.AbwasserPreis, in.EinspeisungPreis = store.Float64(1), store.Float64(2), store.Float64(0.08)
	in.WallboxZuordnung = store.WallboxGetrennt
	if _, err := store.CreateFixkostenEingabe(db, in); err != nil {
		t.Fatalf("CreateFixkostenEingabe: %v", err)
	}
	// Zwischenzähler "Wallboxen": 40 kWh x 0,25 = 10,00 EUR.
	seite := text(between(steuerSeite(t, db, "2025"), `<div class="panel abrechnung"`, "</html>"))
	mustContain(t, seite, "Nicht berücksichtigt", "Wallboxen (10,00 €) keiner Wohnung zugeordnet")
}

// A past month without a Fixkosteneingabe is named under Hinweise, the current
// one is not. The first Ablesung (December 2024) starts the records.
func TestSteuerUebersicht_FehlendeMonate(t *testing.T) {
	db := steuerDB(t)
	if _, err := store.CreatePeriod(db, seedPeriodInputAt("2024-12-28")); err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	steuerMonat(t, db, "2025-01-01", 500, 0, 0)

	orig := uhr
	uhr = func() time.Time { return time.Date(2025, time.March, 15, 0, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { uhr = orig })

	body := text(steuerSeite(t, db, "2025"))
	if !strings.Contains(body, "Februar 2025: Fixkosteneingabe fehlt, der Monat ist nicht in den Summen.") {
		t.Errorf("Februar fehlt unter den Hinweisen:\n%s", body)
	}
	if strings.Contains(body, "März 2025: Fixkosteneingabe fehlt") {
		t.Errorf("der laufende Monat steht da:\n%s", body)
	}
}

// Wohnung 2 was let in 2025 and is not today: the month without rent is still
// named, without the claim that it should be let.
func TestSteuerUebersicht_HinweiseNachAuszug(t *testing.T) {
	db := steuerDB(t)
	steuerMonat(t, db, "2025-01-01", 500, 0, 0)
	steuerMonat(t, db, "2025-02-01", 0, 0, 0)
	setStatus(t, db, 1, store.StatusEigennutzung)
	setStatus(t, db, 2, store.StatusEigennutzung)

	seite := text(steuerSeite(t, db, "2025"))
	mustContain(t, seite, "Wohnung 2: Februar 2025 hat weder Miete noch Abschlag und zählt nicht als vermietet.")
	mustNotContain(t, seite, "sollte vermietet sein")
}

// #659: in a vacancy no rent is missing, rent in it is named.
func TestSteuerUebersicht_HinweiseLeerstand(t *testing.T) {
	db := steuerDB(t)
	steuerMonat(t, db, "2025-01-01", 500, 0, 0)
	steuerMonat(t, db, "2025-02-01", 0, 0, 0)
	steuerMonat(t, db, "2025-03-01", 500, 0, 0)
	steuerMonat(t, db, "2025-04-01", 0, 0, 0)
	setStatus(t, db, 1, store.StatusEigennutzung)
	for _, m := range []store.Mietverhaeltnis{
		{ApartmentID: 2, Einzug: "2025-01-01", Auszug: "2025-01-01"},
		{ApartmentID: 2, Einzug: "2025-04-01"},
	} {
		if _, err := store.SaveMietverhaeltnis(db, m); err != nil {
			t.Fatalf("SaveMietverhaeltnis: %v", err)
		}
	}
	seite := text(between(steuerSeite(t, db, "2025"), `<div class="panel abrechnung"`, "</html>"))

	mustContain(t, seite,
		"Wohnung 2: März 2025 hat Miete oder Abschlag außerhalb eines Mietverhältnisses.",
		"Wohnung 2: April 2025 sollte vermietet sein, hat aber weder Miete noch Abschlag.",
	)
	mustNotContain(t, seite, "Februar 2025 sollte", "Februar 2025 hat")
}
