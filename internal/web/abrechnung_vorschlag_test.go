package web

import (
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Vorschlag Nebenkostenabschlag on GET /abrechnung (#651). demoMux has
// data from 2023-08 to 2026-10, so 2025 is the last closed year. The route
// itself is Vermieter only, checked with the other routes.
func TestAbrechnungAbschlagsvorschlag(t *testing.T) {
	mux := demoMux(t)

	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
	kasten := between(body, `id="abschlagsvorschlag"`, "</details>")
	if kasten == "" {
		t.Fatal("no Vorschlag for the rented apartment in the last closed year")
	}
	mustContain(t, kasten, "Vorschlag Nebenkostenabschlag für Erika Beispiel</h2>", "im Monat", "Herkunft der zwölf Monate", "Fixkosteneingabe für")
	for _, name := range store.Monatsnamen {
		if n := strings.Count(kasten, "<tr><td>"+name+"</td>"); n != 1 {
			t.Errorf("%s is in %d rows of the table, want 1", name, n)
		}
	}
	mustContain(t, body, `class="panel vorschlag no-print"`)

	for name, query := range map[string]string{
		"older year":   "?jahr=2024&wohnung=2",
		"running year": "?jahr=2026&wohnung=2",
		"Eigennutzung": "?jahr=2025&wohnung=1",
		"Steuer":       "?art=steuer&jahr=2025",
	} {
		_, body := getAbrechnung(t, mux, query, nil)
		if strings.Contains(body, `id="abschlagsvorschlag"`) {
			t.Errorf("%s shows the Vorschlag", name)
		}
	}
}

// The consumption is priced with January of the following year, not with the
// prices of its own month.
func TestAbrechnungAbschlagsvorschlagPreise(t *testing.T) {
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	jahressumme := func(wo string) string {
		t.Helper()
		if _, err := db.Exec(`UPDATE fixkosten_eingaben SET strompreis = strompreis * 2 WHERE ` + wo); err != nil {
			t.Fatalf("update: %v", err)
		}
		_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
		return between(body, "aus dem Verbrauch 2025: ", "&nbsp;€")
	}

	vorher := jahressumme("0")
	if got := jahressumme("monat LIKE '2025-%'"); vorher == "" || got != vorher {
		t.Errorf("prices of 2025 changed the sum: %q, before %q", got, vorher)
	}
	if got := jahressumme("monat = '2026-01-01'"); got == "" || got == vorher {
		t.Errorf("the price of January 2026 left the sum at %q", got)
	}
}

// The other parts of the Vorschlag: Hinweise, a Guthaben that covers months and
// the reasons for no amount.
func TestAbrechnungAbschlagsvorschlagTexte(t *testing.T) {
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	kasten := func() string {
		t.Helper()
		_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
		return between(body, `id="abschlagsvorschlag"`, "\n</div>")
	}

	einzugAm(t, db, 2, "2025-10-01")
	exec(`UPDATE fixkosten_personen SET personen = 0 WHERE apartment_id = 2 AND fixkosten_eingabe_id IN
		(SELECT id FROM fixkosten_eingaben WHERE monat BETWEEN '2025-01-01' AND '2025-09-01')`)
	mustContain(t, kasten(), "Kein Ersatzmonat seit dem Einzug", "stand damals leer", "(vor dem Einzug)")

	exec(`INSERT INTO einmalzahlungen (fixkosten_eingabe_id, apartment_id, wert)
		SELECT id, 2, 100000 FROM fixkosten_eingaben WHERE monat = '2025-10-01'`)
	mustContain(t, kasten(), "Guthaben decken alle Monate des Plans (12 × ")

	einzugAm(t, db, 2, "2027-01-01")
	mustContain(t, kasten(), "lässt sich kein Vorschlag berechnen", "nach dem Jahr 2025")
}

// Below the Abrechnung of a former Mietverhältnis the Vorschlag names the
// running one, whose Abschlag it is.
func TestAbrechnungAbschlagsvorschlagNachWechsel(t *testing.T) {
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	for _, query := range []string{
		`UPDATE mietverhaeltnisse SET auszug = '2026-06-01' WHERE apartment_id = 2`,
		`INSERT INTO mietverhaeltnisse (apartment_id, name, einzug) VALUES (2, 'Nina Nachmieter', '2026-07-01')`,
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}

	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2&mietverhaeltnis="+abrechnungMvID(t, db, "Erika Beispiel"), nil)
	mustContain(t, abrechnungBlatt(body), "Erika Beispiel")
	mustContain(t, body, "Vorschlag Nebenkostenabschlag für Nina Nachmieter</h2>")
}

// A year is closed from 31 December, never before, and while January after it
// has no Fixkosteneingabe the Vorschlag says so (#698).
func TestAbrechnungAbschlagsvorschlagAb3112(t *testing.T) {
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	seite := func(datum string) string {
		t.Helper()
		mitUhr(t, datum)
		_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
		return body
	}
	const hinweis = "Für Januar 2027 gibt es noch keine Fixkosteneingabe"

	frueher := seite("2026-12-30")
	mustContain(t, frueher, `class="panel abrechnung"`)
	if strings.Contains(frueher, `id="abschlagsvorschlag"`) {
		t.Error("Vorschlag on 30 December")
	}
	body := seite("2026-12-31")
	mustContain(t, body, `id="abschlagsvorschlag"`, "im Monat")
	if strings.Contains(body, hinweis) {
		t.Error("hint although January 2027 is recorded")
	}
	if err := store.DeleteFixkostenEingabe(db, fixkostenEingabeVon(t, db, "2027-01-01").ID); err != nil {
		t.Fatal(err)
	}
	mustContain(t, seite("2026-12-31"), hinweis)
}

// In the first year of recording the month of the first Ablesung counts once it
// has consumption, and September stands in for an August without (#698).
func TestAbrechnungAbschlagsvorschlagErstesJahr(t *testing.T) {
	for name, erste := range map[string][2]string{
		"Ausgangsstand Ende August im Monat September": {"2026-08-31", "2026-09-01"},
		"im August nur der Ausgangsstand":              {"2026-08-01", "2026-08-01"},
	} {
		t.Run(name, func(t *testing.T) {
			db := openTestDB(t)
			einzugAm(t, db, 2, "2026-09-01")
			for i, ablesung := range [][2]string{erste, {"2026-09-30", "2026-09-01"}, {"2026-10-31", "2026-10-01"}, {"2026-11-30", "2026-11-01"}, {"2026-12-31", "2026-12-01"}} {
				in := seedPeriodInputAt(ablesung[0])
				in.Monat = ablesung[1]
				for key := range in.Readings {
					in.Readings[key] = float64(i * 10)
				}
				in.Readings["strom_gesamt"], in.Readings["wasser_gesamt"] = float64(i*100), float64(i*100)
				if _, err := createPeriod(db, in); err != nil {
					t.Fatalf("%s: %v", ablesung[0], err)
				}
			}
			mux := vermieterMux(t, db, openTestDB(t), "", "")

			_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2", nil)
			kasten := between(body, `id="abschlagsvorschlag"`, "</details>")
			mustContain(t, kasten, "im Monat",
				"<tr><td>September</td><td>September 2026</td>",
				"<tr><td>Juni</td><td>September 2026 (Ersatzmonat)</td>",
				"<tr><td>August</td><td>September 2026 (Ersatzmonat)</td>")
		})
	}
}
