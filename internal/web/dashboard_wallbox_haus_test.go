package web

import (
	"database/sql"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// dashboard_wallbox_haus_test.go covers the card and Monatsübersicht
// "Wallboxen" (#613): only costs that are assigned to no Wohnung.

func mitZuordnung(z store.WallboxZuordnung) func(*store.FixkostenInput) {
	return func(f *store.FixkostenInput) { f.WallboxZuordnung = z }
}

// wallboxMonat stores the Ablesung of month n (2 = December 2026, after
// wallboxAblesungen) with the same consumption again: 20 kWh grid draw and
// 20 kWh PV for the Wallboxen. w2 nil leaves out the meter of Wallbox 2.
func wallboxMonat(t *testing.T, db *sql.DB, n int, w2 *float64, z store.WallboxZuordnung) {
	t.Helper()
	in := seedPeriodInputAt([]string{"2026-12-01", "2027-01-01"}[n-2])
	f := float64(n)
	in.Readings["strom_gesamt"] = 100 * f
	in.Readings["strom_wohnung2"] = 30 * f
	in.Readings["strom_waermepumpe"] = 50 * f
	in.Readings["strom_wallbox"] = 40 * f
	delete(in.Readings, wbW1)
	delete(in.Readings, wbW2)
	if w2 != nil {
		in.Readings[wbW2] = 15 + *w2
	}
	if _, err := createPeriod(db, in, mitZuordnung(z)); err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
}

type hausBlock struct {
	name         string
	eur, kWh, pv float64
}

func blockWerte(bloecke []dashboardSimpleCard) []hausBlock {
	var out []hausBlock
	for _, b := range bloecke {
		out = append(out, hausBlock{b.Name, b.Segmente[0].Kosten, b.Segmente[0].Verbrauch, b.Segmente[1].Verbrauch})
	}
	return out
}

func ansichtFuer(t *testing.T, db *sql.DB, z Zugriff) ansicht {
	t.Helper()
	return sichtbareAnsicht(z, mustLoadDashboard(t, db), nil, nil)
}

var vermieterZugriff = Zugriff{Vermieter: true}

// ohneWohnungMit is a Mieter who lives in neither apartment, with the default
// rights, the card of Wohnung 2 and rechte for both apartments.
func ohneWohnungMit(rechte ...store.Recht) Zugriff {
	b := store.DefaultBerechtigungen()
	for _, r := range append(rechte, store.RechtWohnung2) {
		b[store.ZelleEigene][r] = true
		b[store.ZelleFremde][r] = true
	}
	return zugriffFuer(store.RolleMieter, matrixAus{b: b})
}

func wallboxMonate(s dashboardSimpleSpalte) []float64 {
	var out []float64
	for _, e := range s.Eintraege {
		if e.Monat != nil {
			out = append(out, e.Monat.EUR)
		}
	}
	return out
}

// The demo data has a month "getrennt" in the current year (#616).
func TestWallboxenKarte_Demodaten(t *testing.T) {
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Now()); err != nil {
		t.Fatal(err)
	}
	mustContain(t, dashboardHTML(t, db), "<strong>Wallboxen</strong>", `<option value="wallbox">`)
}

// Assigned months are no part of the card or the Monatsübersicht "Wallboxen";
// without any other cost there is neither.
func TestWallboxenKarte_OhneKostenOhneZuordnungKeine(t *testing.T) {
	db := openTestDB(t)
	w2 := 15.0
	wallboxAblesungen(t, db, nil, &w2, false)
	if v := ansichtFuer(t, db, vermieterZugriff); v.haus("wallbox") != nil {
		t.Errorf("Wallboxen = %+v, want keine Karte und keine Monatsübersicht", v.haus("wallbox"))
	}
	body := dashboardHTML(t, db)
	mustNotContain(t, body, "<strong>Wallboxen</strong>", `<option value="wallbox">`)
}

// A getrennt month shows on the card, each charger on its own; the
// Monatsübersicht has their sum and leaves out the assigned month.
func TestWallboxenKarte_NurOhneZuordnung(t *testing.T) {
	db := openTestDB(t)
	w2, dez := 15.0, 15.0
	wallboxAblesungen(t, db, nil, &w2, false)
	wallboxMonat(t, db, 2, &dez, store.WallboxGetrennt)

	s := ansichtFuer(t, db, vermieterZugriff).haus("wallbox")
	if s == nil || s.Card.Leer {
		t.Fatalf("Karte Wallboxen fehlt: %+v", s)
	}
	if s.Card.GesamtEUR != 4.40 {
		t.Errorf("GesamtEUR = %v, want 4.40", s.Card.GesamtEUR)
	}
	want := []hausBlock{{"Wallbox 1", 1.10, 5, 20}, {"Wallbox 2", 3.30, 15, 0}}
	if got := blockWerte(s.Card.Bloecke); !slices.Equal(got, want) {
		t.Errorf("Blöcke = %v, want %v", got, want)
	}
	mustContain(t, dashboardHTML(t, db), "<strong>Wallboxen</strong>", `<option value="wallbox">`)
	if got := wallboxMonate(s.Verlauf); !slices.Equal(got, []float64{4.40}) {
		t.Errorf("Monate = %v, want nur Dezember mit 4.40", got)
	}
}

func TestWallboxenKarte_FehlenderWertNichtAufgeteilt(t *testing.T) {
	t.Run("ohne Einzelwerte nur der Gesamtwert", func(t *testing.T) {
		db := openTestDB(t)
		wallboxAblesungen(t, db, nil, nil, false)
		s := ansichtFuer(t, db, vermieterZugriff).haus("wallbox")
		if s == nil || s.Card.GesamtEUR != 4.40 || s.Card.Bloecke != nil {
			t.Fatalf("Karte = %+v, want 4.40 ohne Blöcke", s)
		}
	})
	t.Run("neben getrenntem Monat", func(t *testing.T) {
		db := openTestDB(t)
		w2 := 15.0
		wallboxAblesungen(t, db, nil, &w2, false)
		wallboxMonat(t, db, 2, &w2, store.WallboxGetrennt)
		wallboxMonat(t, db, 3, nil, store.WallboxJeWohnung)
		dd := mustLoadDashboard(t, db)
		dd.Jahr = 2026 // January 2027 is not part of this card
		s := sichtbareAnsicht(vermieterZugriff, dd, nil, nil).haus("wallbox")
		if got := blockWerte(s.Card.Bloecke); len(got) != 2 || s.Card.GesamtEUR != 4.40 {
			t.Errorf("Karte 2026 = %v %v, want 4.40 mit 2 Blöcken", s.Card.GesamtEUR, got)
		}
		dd.Jahr = 2027
		s = sichtbareAnsicht(vermieterZugriff, dd, nil, nil).haus("wallbox")
		if got := blockWerte(s.Card.Bloecke); got != nil || s.Card.GesamtEUR != 4.40 {
			t.Errorf("Karte 2027 = %v %v, want nur Gesamtwert 4.40", s.Card.GesamtEUR, got)
		}
	})
}

// Pure PV consumption (0 EUR, kWh > 0) is a cost without assignment.
func TestWallboxenKarte_ReinerPVStrom(t *testing.T) {
	db := openTestDB(t)
	wallboxAblesungen(t, db, nil, nil, true)
	in := seedPeriodInputAt("2026-12-01")
	in.Readings["strom_gesamt"] = 180 // 30 Wohnung 2 + 50 Wärmepumpe, nothing left
	in.Readings["strom_wohnung2"] = 60
	in.Readings["strom_waermepumpe"] = 100
	in.Readings["strom_wallbox"] = 80
	if _, err := createPeriod(db, in, mitZuordnung(store.WallboxGetrennt)); err != nil {
		t.Fatal(err)
	}
	s := ansichtFuer(t, db, vermieterZugriff).haus("wallbox")
	if s == nil || s.Card.Leer || s.Card.GesamtEUR != 0 || s.Card.Segmente[1].Verbrauch != 40 {
		t.Fatalf("Wallboxen = %+v, want Karte mit 0 EUR und 40 kWh PV", s)
	}
}

// Wallbox 1 is the sum less Wallbox 2: the single values need both
// apartment rights besides "Wallboxen".
func TestWallboxenKarte_EinzelwerteMitWohnungsRecht(t *testing.T) {
	db := openTestDB(t)
	w2 := 15.0
	wallboxAblesungen(t, db, nil, &w2, false)
	wallboxMonat(t, db, 2, &w2, store.WallboxGetrennt)
	for _, c := range []struct {
		name   string
		rechte []store.Recht
		want   int
	}{
		{"nur Wallboxen und Wohnung 2", []store.Recht{store.RechtWallboxen}, 0},
		{"beide Wohnungen", []store.Recht{store.RechtWallboxen, store.RechtWohnung1}, 2},
	} {
		s := ansichtFuer(t, db, ohneWohnungMit(c.rechte...)).haus("wallbox")
		if s == nil || s.Card.GesamtEUR != 4.40 || len(s.Card.Bloecke) != c.want {
			t.Errorf("%s: Karte = %+v, want 4.40 mit %d Blöcken", c.name, s, c.want)
		}
	}
	// Without the right of Wohnung 2 there is the sum only, as well.
	b := store.DefaultBerechtigungen()
	for _, z := range []store.Zelle{store.ZelleEigene, store.ZelleFremde} {
		b[z][store.RechtWallboxen] = true
		b[z][store.RechtWohnung1] = true
		b[z][store.RechtWohnung2] = false
	}
	z := zugriffFuer(store.RolleMieter, matrixAus{b: b})
	if s := ansichtFuer(t, db, z).haus("wallbox"); s == nil || s.Card.GesamtEUR != 4.40 || s.Card.Bloecke != nil {
		t.Errorf("ohne Recht Wohnung 2: Karte = %+v, want 4.40 ohne Blöcke", s)
	}
}

// No card of a Wohnung shows costs without assignment.
func TestJahreskarte_KeineKostenOhneZuordnung(t *testing.T) {
	db := openTestDB(t)
	wallboxAblesungen(t, db, nil, nil, false)
	wallboxMonat(t, db, 2, nil, store.WallboxGetrennt)
	for _, c := range ansichtFuer(t, db, vermieterZugriff).Cards {
		if len(c.Wallboxen) != 0 || c.WallboxHinweis != "" {
			t.Errorf("Wohnung %d: Blöcke = %v, Hinweis %q, want nichts", c.ApartmentID, blockWerte(c.Wallboxen), c.WallboxHinweis)
		}
	}
}

// In months "alle zu Wohnung 1" the card of Wohnung 1 splits by charger only
// for a viewer of Wohnung 2 too.
func TestJahreskarte_AlleOhneRechtWohnung2(t *testing.T) {
	db := openTestDB(t)
	w2 := 15.0
	wallboxAblesungen(t, db, nil, &w2, true)
	wallboxMonat(t, db, 2, nil, store.WallboxWohnung1)
	for _, c := range []struct {
		z    Zugriff
		want []string
	}{
		{vermieterZugriff, []string{"Wallbox 1", "Wallbox 2", "Nicht aufgeteilt"}},
		{nurWohnung1(), []string{"Wallboxen"}},
	} {
		w, _ := ansichtFuer(t, db, c.z).Wohnung(1)
		var got []string
		for _, b := range w.Card.Wallboxen {
			got = append(got, b.Name)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("Blöcke = %v, want %v", got, c.want)
		}
		if len(c.want) == 1 {
			if want := []hausBlock{{"Wallboxen", 8.80, 40, 40}}; !slices.Equal(blockWerte(w.Card.Wallboxen), want) || w.Card.WallboxHinweis != "" {
				t.Errorf("Block = %v, Hinweis %q, want %v", blockWerte(w.Card.Wallboxen), w.Card.WallboxHinweis, want)
			}
		}
	}
}

// ohneZuordnung is one month with a Wallbox cost that is assigned to nobody.
func ohneZuordnung() []periodKosten {
	return []periodKosten{{ReadingDate: "2026-11-01", Monat: "2026-11-01", K: calc.Kosten{
		Strom: &calc.StromErgebnis{WallboxAnteilKWh: 1}, Wasser: &calc.WasserErgebnis{}, Heizung: &calc.HeizungErgebnis{},
	}}}
}

// nurWohnung1 is the Mieter of Wohnung 1 with the default rights.
func nurWohnung1() Zugriff {
	f := festeRolle{rolle: store.RolleMieter, wohnung: 1, sitz: true}
	return NewZugang(f, matrixAus{b: store.DefaultBerechtigungen()}).Zugriff(neueAnfrage(http.MethodGet, "/"))
}

// A change of the Wallbox-Zuordnung within the year: the yearly sum of the
// Abrechnung holds the months with an assignment only.
func TestAbrechnungSeite_WallboxSummeNurZugeordneteMonate(t *testing.T) {
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	zeile := func() string {
		_, body := getAbrechnung(t, mux, "?jahr=2026&wohnung=2&teil=1&von=1&bis=10", nil)
		_, rest, ok := strings.Cut(body, `data-l="Wallbox Wohnung 2">Wallbox Wohnung 2</td><td class="r">`)
		if !ok {
			t.Fatal("Zeile Wallbox fehlt")
		}
		betrag, _, _ := strings.Cut(rest, "&nbsp;")
		return betrag
	}
	// The expected sums come from the monthly amounts, before and after one
	// month becomes "getrennt".
	var monat string // a month of 2026 in which Wohnung 2 pays something
	summe := func() (s float64) {
		kosten, err := calc.Load(db)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range kosten.Berechenbare() {
			if strings.HasPrefix(a.Period.Monat, "2026-") {
				s += a.Kosten.Strom.KostenWallboxW2
				if monat == "" && a.Kosten.Strom.KostenWallboxW2 > 0 {
					monat = a.Period.Monat
				}
			}
		}
		return s
	}
	vorher, vorherSumme := zeile(), summe()
	if _, err := db.Exec(`UPDATE fixkosten_eingaben SET wallbox_zuordnung = 'getrennt' WHERE monat = ?`, monat); err != nil {
		t.Fatal(err)
	}
	nachher, nachherSumme := zeile(), summe()
	if nachherSumme >= vorherSumme || vorher != formatEuroDE(vorherSumme) || nachher != formatEuroDE(nachherSumme) {
		t.Errorf("Wallbox = %s, dann %s, want %s, dann weniger: %s", vorher, nachher, formatEuroDE(vorherSumme), formatEuroDE(nachherSumme))
	}
}
