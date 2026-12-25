package web

import (
	"database/sql"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// dashboard_wallbox_test.go covers the category "Wallbox" and the negative
// line "PV-Gutschrift" in the Dashboard (#227) through the data and
// HTTP seams.

func segmentByLabel(segs []dashboardSegment, label string) *dashboardSegment {
	for i := range segs {
		if segs[i].Label == label {
			return &segs[i]
		}
	}
	return nil
}

// wallboxPVAblesungen stores wallboxAblesungen (Wallbox Wohnung 2 at 15 kWh,
// so 3,30 EUR for Wohnung 2 and 1,10 EUR for Wohnung 1) and, in the second
// Ablesung, 52,5 kWh feed-in (4,20 EUR) with the given PV switch.
func wallboxPVAblesungen(t *testing.T, db *sql.DB, pvSchalter bool) {
	t.Helper()
	w2 := 15.0
	first := seedPeriodInputAt("2026-10-01")
	first.Readings[wbW1], first.Readings[wbW2] = 0, 0
	if _, err := createPeriod(db, first); err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	second := seedPeriodInputAt("2026-11-01")
	second.Readings["strom_gesamt"] = 100
	second.Readings["strom_wohnung2"] = 30
	second.Readings["strom_waermepumpe"] = 50
	second.Readings["strom_wallbox"] = 40
	second.Readings["strom_einspeisung"] = 52.5
	second.Readings[wbW2] = w2
	if _, err := createPeriod(db, second, mitHaekchen(false, pvSchalter)); err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
}

func TestJahreskarte_WallboxBlockBeiBeidenWohnungen(t *testing.T) {
	db := openTestDB(t)
	wallboxPVAblesungen(t, db, false)
	dd, _, _, err := loadDashboardData(db, wunsch{}, 2026)
	if err != nil {
		t.Fatalf("loadDashboardData: %v", err)
	}

	for _, c := range []struct {
		apt  int64
		euro float64
		kWh  float64
	}{{1, 1.10, 5}, {2, 3.30, 15}} {
		card, _ := buildEntityView(dd, nil, c.apt)
		// The Wallbox leaves the main bar and the chips (#304).
		if seg := segmentByLabel(card.Segmente, "Wallbox"); seg != nil {
			t.Errorf("Wohnung %d: Segment Wallbox im Hauptbalken: %+v", c.apt, seg)
		}
		// Charger 1 carries the 20 kWh PV share besides its 5 kWh grid draw,
		// charger 2 none.
		wantProzent := 100.0
		if c.apt == 1 {
			wantProzent = 20
		}
		if len(card.Wallboxen) != 1 || len(card.Wallboxen[0].Segmente) != 2 {
			t.Fatalf("Wohnung %d: Wallbox-Blöcke = %+v, want einen mit 2 Segmenten", c.apt, card.Wallboxen)
		}
		seg := card.Wallboxen[0].Segmente[0]
		if seg.Label != "Stromkosten" || seg.Kosten != c.euro || seg.Verbrauch != c.kWh || seg.Einheit != "kWh" || seg.ProzentNeuestesGesamt != wantProzent {
			t.Errorf("Wohnung %d: Block-Segment = %+v, want Stromkosten %v EUR, %v kWh, %v%%", c.apt, seg, c.euro, c.kWh, wantProzent)
		}
		if card.WallboxEUR != c.euro {
			t.Errorf("Wohnung %d: WallboxEUR = %v, want %v", c.apt, card.WallboxEUR, c.euro)
		}
		// Wallbox is a consumption cost: it stays part of Verbrauch and Gesamt.
		if want := card.StromEUR + card.WallboxEUR + card.HeizungEUR + card.WasserEUR; card.VerbrauchEUR != calc.Round2(want) {
			t.Errorf("Wohnung %d: VerbrauchEUR = %v, want %v", c.apt, card.VerbrauchEUR, want)
		}
	}

	// Strom stays the household electricity of Wohnung 2 (30 kWh * 0,22 EUR).
	card2, _ := buildEntityView(dd, nil, 2)
	if card2.StromEUR != 6.60 {
		t.Errorf("Wohnung 2: StromEUR = %v, want 6.60 (ohne Wallbox)", card2.StromEUR)
	}
}

// Without an assignment of the Wallbox costs only the owner-occupied card has
// a block, "Wallboxen"; the Monatsverlauf still lists the Wallbox with 0 EUR
// for both (#227).
func TestJahreskarte_WallboxOhneZuordnungBeiEigennutzung(t *testing.T) {
	db := openTestDB(t)
	// Without Einzelzähler and switch the Wallbox costs stay informative.
	wallboxAblesungen(t, db, nil, nil, false)
	dd, _, _, err := loadDashboardData(db, wunsch{}, 2026)
	if err != nil {
		t.Fatalf("loadDashboardData: %v", err)
	}
	dd.zugriff = Zugriff{Vermieter: true}
	for _, apt := range []int64{1, 2} {
		card, verlauf := buildEntityView(dd, nil, apt)
		var got []string
		for _, b := range card.Wallboxen {
			got = append(got, b.Name)
		}
		var want []string
		if apt == 1 {
			want = []string{"Wallboxen"}
		}
		if !slices.Equal(got, want) {
			t.Errorf("Wohnung %d: Blöcke ohne Zuordnung = %v, want %v", apt, got, want)
		}
		m := verlauf.Eintraege[0].Monat
		if m == nil || segmentByLabel(m.VerbrauchSegmente, "Wallbox") == nil {
			t.Errorf("Wohnung %d: Monatsverlauf soll Wallbox auch mit 0 EUR zeigen", apt)
		}
	}
}

// Each charger has its own block. With the switch "Wallboxen vollständig
// Wohnung 1" Wohnung 1 is split by charger 2's meter, and without that value
// its amount stays "Wallboxen", or "Nicht aufgeteilt" next to split months.
func TestJahreskarte_WallboxBloeckeJeLadepunkt(t *testing.T) {
	type block struct {
		name         string
		eur, kWh, pv float64
	}
	// 20 kWh grid draw and 20 kWh PV for the 40 kWh of the Wallboxen. 30 kWh
	// at charger 2 take 10 kWh of that PV themselves.
	w2, viel := 15.0, 30.0
	for _, c := range []struct {
		name     string
		einzelW2 *float64
		komplett bool
		// dezemberKomplett adds a month with the switch on and no meter value.
		dezemberKomplett bool
		wohnung1         []block
		wohnung2         []block
		hinweis          string
	}{
		{"je Wohnung", &w2, false, false, []block{{"Wallbox 1", 1.10, 5, 20}}, []block{{"Wallbox 2", 3.30, 15, 0}}, ""},
		{"alles Wohnung 1, mit Zählerwert", &w2, true, false, []block{{"Wallbox 1", 1.10, 5, 20}, {"Wallbox 2", 3.30, 15, 0}}, nil, ""},
		{"Wallbox 2 über dem Netzbezug", &viel, true, false, []block{{"Wallbox 1", 0, 0, 10}, {"Wallbox 2", 4.40, 20, 10}}, nil, ""},
		{"alles Wohnung 1, ohne Zählerwert", nil, true, false, []block{{"Wallboxen", 4.40, 20, 20}}, nil, ""},
		{"ohne Zählerwert und Schalter", nil, false, false, []block{{"Wallboxen", 4.40, 20, 20}}, nil, ""},
		{"ein Monat ohne Zählerwert", &w2, false, true, []block{{"Wallbox 1", 1.10, 5, 20}, {"Nicht aufgeteilt", 4.40, 20, 20}}, []block{{"Wallbox 2", 3.30, 15, 0}}, "Zählerwert Wallbox 2 fehlt: Dezember"},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := openTestDB(t)
			wallboxAblesungen(t, db, nil, c.einzelW2, c.komplett)
			if c.dezemberKomplett {
				third := seedPeriodInputAt("2026-12-01")
				third.Readings["strom_gesamt"] = 200
				third.Readings["strom_wohnung2"] = 60
				third.Readings["strom_waermepumpe"] = 100
				third.Readings["strom_wallbox"] = 80
				delete(third.Readings, wbW1)
				delete(third.Readings, wbW2)
				if _, err := createPeriod(db, third, mitHaekchen(true, false)); err != nil {
					t.Fatalf("CreatePeriod: %v", err)
				}
			}
			dd := mustLoadDashboard(t, db)
			dd.zugriff = Zugriff{Vermieter: true}
			for apt, want := range map[int64][]block{1: c.wohnung1, 2: c.wohnung2} {
				card, _ := buildEntityView(dd, nil, apt)
				var got []block
				for _, b := range card.Wallboxen {
					var pv float64
					if len(b.Segmente) == 2 {
						pv = b.Segmente[1].Verbrauch
					}
					got = append(got, block{b.Name, b.Segmente[0].Kosten, b.Segmente[0].Verbrauch, pv})
				}
				if !slices.Equal(got, want) {
					t.Errorf("Wohnung %d: Blöcke = %v, want %v", apt, got, want)
				}
				if apt == 1 && card.WallboxHinweis != c.hinweis {
					t.Errorf("Hinweis = %q, want %q", card.WallboxHinweis, c.hinweis)
				}
			}
		})
	}
}

// A charger that is not passed on to its rented Wohnung shows on the card of
// the owner-occupied one, whichever it is.
func TestJahreskarte_NichtWeiterberechneteWallboxBeiEigennutzung(t *testing.T) {
	db := openTestDB(t)
	wallboxPVAblesungen(t, db, false)
	for _, eigen := range []int64{1, 2} {
		dd := mustLoadDashboard(t, db)
		dd.zugriff = Zugriff{Vermieter: true}
		dd.WallboxWeiterberechnen = false
		for i, a := range dd.Apartments {
			dd.Apartments[i].Status = store.StatusVermietet
			if a.ID == eigen {
				dd.Apartments[i].Status = store.StatusEigennutzung
			}
		}
		for apt, want := range map[int64][]string{eigen: {"Wallbox 1", "Wallbox 2"}, 3 - eigen: nil} {
			card, _ := buildEntityView(dd, nil, apt)
			var got []string
			for _, b := range card.Wallboxen {
				got = append(got, b.Name)
			}
			if !slices.Equal(got, want) {
				t.Errorf("Eigennutzung Wohnung %d, Karte %d: Blöcke = %v, want %v", eigen, apt, got, want)
			}
		}
	}
}

// Figures that are not the card's own show only with the right "Wallboxen",
// those of the other Wohnung's charger also with the right for that Wohnung.
// Without a login only the card of Wohnung 2 is visible by default.
func TestJahreskarte_FremdeWallboxNurMitRecht(t *testing.T) {
	einzelW2 := 15.0
	for _, c := range []struct {
		name     string
		einzelW2 *float64
		recht    store.Recht // granted to "Nicht angemeldet" besides the defaults
		want     []string
	}{
		{"Voreinstellung", &einzelW2, "", []string{"Wallbox 2"}},
		{"Recht Wallboxen", &einzelW2, store.RechtWallboxen, []string{"Wallbox 1", "Wallbox 2"}},
		{"Recht Wohnung 1", &einzelW2, store.RechtWohnung1, []string{"Wallbox 1", "Wallbox 2"}},
		{"ohne Zuordnung, Voreinstellung", nil, "", nil},
		{"ohne Zuordnung, Recht Wallboxen", nil, store.RechtWallboxen, []string{"Wallboxen"}},
		{"ohne Zuordnung, Recht Wohnung 1", nil, store.RechtWohnung1, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := openTestDB(t)
			wallboxAblesungen(t, db, nil, c.einzelW2, false)
			dd := mustLoadDashboard(t, db)
			dd.WallboxWeiterberechnen = false
			for i, a := range dd.Apartments {
				dd.Apartments[i].Status = store.StatusVermietet
				if a.ID == 2 {
					dd.Apartments[i].Status = store.StatusEigennutzung
				}
			}
			b := store.DefaultBerechtigungen()
			if c.recht != "" {
				b[store.ZelleNichtAngemeldet][c.recht] = true
			}
			ansicht := sichtbareAnsicht(zugriffFuer(store.RolleNichtAngemeldet, matrixAus{b: b}), dd, nil, nil)
			w, ok := ansicht.Wohnung(2)
			if !ok {
				t.Fatal("Karte Wohnung 2 fehlt")
			}
			var got []string
			for _, block := range w.Card.Wallboxen {
				got = append(got, block.Name)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("Blöcke = %v, want %v", got, c.want)
			}
		})
	}
}

// The blocks of both cards add up to the house-wide Wallboxen card, with and
// without the pass-on flag. The demo has a first month without assignment and
// months in which charger 2 takes PV.
func TestJahreskarte_WallboxBloeckeErgebenHausSumme(t *testing.T) {
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Now()); err != nil {
		t.Fatal(err)
	}
	setStatus(t, db, 1, store.StatusEigennutzung)
	jahr := time.Now().Year()
	dd, _, _, err := loadDashboardData(db, wunsch{jahr: jahr}, jahr)
	if err != nil {
		t.Fatal(err)
	}
	dd.zugriff = Zugriff{Vermieter: true}
	var eur, kWh, pv float64
	for _, pk := range dd.PeriodenKosten {
		if y, ok := store.Abrechnungsmonat(pk.Monat).Jahr(); ok && y == jahr {
			eur += pk.K.Strom.KostenWallbox
			kWh += pk.K.Strom.WallboxAnteilKWh
			pv += pk.K.Strom.PVAnteilWallboxKWh
		}
	}
	for _, weiter := range []bool{true, false} {
		dd.WallboxWeiterberechnen = weiter
		var gotEUR, gotKWh, gotPV float64
		for _, apt := range []int64{1, 2} {
			card, _ := buildEntityView(dd, nil, apt)
			for _, b := range card.Wallboxen {
				gotEUR += b.Segmente[0].Kosten
				gotKWh += b.Segmente[0].Verbrauch
				gotPV += b.Segmente[1].Verbrauch
			}
		}
		if math.Abs(gotEUR-eur) > 0.005 || math.Abs(gotKWh-kWh) > 0.001 || math.Abs(gotPV-pv) > 0.001 {
			t.Errorf("weiterberechnen=%v: Blöcke %.2f EUR %.1f kWh %.1f PV, Haus %.2f EUR %.1f kWh %.1f PV", weiter, gotEUR, gotKWh, gotPV, eur, kWh, pv)
		}
	}
}

// The status badge names the Wohnungsstatus, and only a rented card shows
// Guthaben/Nachzahlung; the Verlauf keeps the balance for both.
func TestJahreskarte_StatusUndSaldoNurBeiVermietung(t *testing.T) {
	db := openTestDB(t)
	wallboxAblesungen(t, db, nil, nil, false)
	dd := mustLoadDashboard(t, db)
	for _, c := range []struct {
		apt       int64
		vermietet bool
	}{{1, false}, {2, true}} {
		card, verlauf := buildEntityView(dd, nil, c.apt)
		if card.Vermietet != c.vermietet {
			t.Errorf("Wohnung %d: Vermietet = %v, want %v", c.apt, card.Vermietet, c.vermietet)
		}
		if (card.Saldo != nil) != c.vermietet {
			t.Errorf("Wohnung %d: Saldo der Jahreskarte = %v, vermietet %v", c.apt, card.Saldo, c.vermietet)
		}
		if verlauf.LatestSaldo == nil {
			t.Errorf("Wohnung %d: Saldo fehlt im Verlauf", c.apt)
		}
	}
	body := dashboardHTML(t, db)
	for _, want := range []string{"</svg>Vermietet</span>", "</svg>Eigennutzung</span>"} {
		if !strings.Contains(body, want) {
			t.Errorf("Dashboard: Bubble %q fehlt", want)
		}
	}
}

func TestMonatsverlauf_WallboxKWhAlsZugeordneterNetzbezug(t *testing.T) {
	db := openTestDB(t)
	wallboxPVAblesungen(t, db, false)
	dd, _, _, err := loadDashboardData(db, wunsch{}, 2026)
	if err != nil {
		t.Fatalf("loadDashboardData: %v", err)
	}
	// 20 kWh grid draw are left for the Wallboxen: Wohnung 2 15, Wohnung 1 the rest.
	for _, c := range []struct {
		apt  int64
		want float64
	}{{1, 5}, {2, 15}} {
		_, verlauf := buildEntityView(dd, nil, c.apt)
		m := verlauf.Eintraege[0].Monat
		seg := segmentByLabel(m.VerbrauchSegmente, "Wallbox")
		if seg == nil || seg.Verbrauch != c.want || seg.Einheit != "kWh" {
			t.Errorf("Wohnung %d: Verbrauchswert Wallbox = %+v, want %v kWh", c.apt, seg, c.want)
		}
	}
}

func TestPVGutschrift_NegativeZeileBeiWohnung1(t *testing.T) {
	for _, schalter := range []bool{true, false} {
		db := openTestDB(t)
		wallboxPVAblesungen(t, db, schalter)
		dd, _, _, err := loadDashboardData(db, wunsch{}, 2026)
		if err != nil {
			t.Fatalf("loadDashboardData: %v", err)
		}
		want := 0.0
		if schalter {
			want = 4.20
		}

		card, verlauf := buildEntityView(dd, nil, 1)
		if card.PVGutschriftEUR != want {
			t.Errorf("Schalter %v: PVGutschriftEUR = %v, want %v", schalter, card.PVGutschriftEUR, want)
		}
		if brutto := calc.Round2(card.VerbrauchEUR + card.FixkostenEUR); card.GesamtEUR != calc.Round2(brutto-want) {
			t.Errorf("Schalter %v: GesamtEUR = %v, want %v (Verbrauch+Fix %v minus Gutschrift)", schalter, card.GesamtEUR, brutto-want, brutto)
		}
		if segmentByLabel(card.Segmente, "PV-Gutschrift") != nil {
			t.Errorf("Schalter %v: PV-Gutschrift darf kein Segment im Mini-Balken sein", schalter)
		}

		m := verlauf.Eintraege[0].Monat
		if m.PVGutschrift != want {
			t.Errorf("Schalter %v: Monat.PVGutschrift = %v, want %v", schalter, m.PVGutschrift, want)
		}
		if brutto := calc.Round2(m.VerbrauchGesamt); m.KombiniertGesamt != calc.Round2(brutto-want) {
			t.Errorf("Schalter %v: KombiniertGesamt = %v, want %v", schalter, m.KombiniertGesamt, brutto-want)
		}
		// Neither in Verbrauch nor in Verbrauchswerte (both read VerbrauchSegmente).
		if segmentByLabel(m.VerbrauchSegmente, "PV-Gutschrift") != nil || segmentByLabel(m.KombiniertSegmente, "PV-Gutschrift") != nil {
			t.Errorf("Schalter %v: PV-Gutschrift darf kein Balkensegment sein", schalter)
		}

		// Wohnung 2 never gets a credit.
		card2, verlauf2 := buildEntityView(dd, nil, 2)
		if card2.PVGutschriftEUR != 0 || verlauf2.Eintraege[0].Monat.PVGutschrift != 0 {
			t.Errorf("Schalter %v: Wohnung 2 hat eine Gutschrift", schalter)
		}
	}
}

func TestSaldo_GutschriftErhoehtGuthabenOhneDeckel(t *testing.T) {
	monate := []dashboardMonat{{Label: "Nov"}, {Label: "Okt"}}
	werte := []calc.Monatswert{
		{Monat: "2026-10-01", HatFixkosten: true, Fixkosten: 30, Abschlag: 100},
		{Monat: "2026-11-01", HatFixkosten: true, Fixkosten: 25, Abschlag: 100, Gutschrift: 5},
	}
	// Brutto Nov = 25 (net 20 + 5 credit): saldo Okt 100-30 = 70, Nov 70 + 100 - 20 = 150.
	applySaldo(monate, []string{"2026-11-01", "2026-10-01"}, werte)
	if got := monate[1].Saldo; got == nil || got.Betrag() != 70 {
		t.Fatalf("Okt.Saldo = %+v, want 70", got)
	}
	if got := monate[0].Saldo; got == nil || got.Betrag() != 150 || !got.Guthaben() {
		t.Fatalf("Nov.Saldo = %+v, want 150 Guthaben (Gutschrift ohne Deckel)", got)
	}
}

func TestJahreszeile_NettoMitGutschriftSumme(t *testing.T) {
	k := calc.Kosten{
		Strom: &calc.StromErgebnis{}, Wasser: &calc.WasserErgebnis{},
		Heizung: &calc.HeizungErgebnis{KostenHeizungW1: 30}, PVGutschriftW1: 4.20,
	}
	spalte := buildDashboardVerlauf(1, "Wohnung 1", []periodKosten{{ReadingDate: "2026-11-15", Monat: "2026-11-01", K: k}}, nil, nil, nil)
	var jz *dashboardJahreszeile
	for _, e := range spalte.Eintraege {
		if e.Jahreszeile != nil {
			jz = e.Jahreszeile
		}
	}
	if jz == nil || jz.PVGutschriftSumme != 4.20 || jz.GesamtSumme != 25.80 || jz.VerbrauchSumme != 30 {
		t.Errorf("Jahreszeile = %+v, want Verbrauch 30, Gutschrift 4.20, Gesamt 25.80", jz)
	}
}

func dashboardHTML(t *testing.T, db *sql.DB) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	handleDashboard("v0", "", newZugang("", nil))(w, requestWithDB(req, db))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	return w.Body.String()
}

func TestDashboardHTML_WallboxUndPVGutschrift(t *testing.T) {
	db := openTestDB(t)
	wallboxPVAblesungen(t, db, true)
	body := dashboardHTML(t, db)

	if n := strings.Count(body, `class="stat-wallbox"`); n != 2 {
		t.Errorf("Wallbox-Block %d mal in den Jahreskarten, want 2 (Wohnung 1 und 2)", n)
	}
	if !strings.Contains(body, `title="PV-Gutschrift"`) || !strings.Contains(body, "&minus;4,20") {
		t.Error("Jahreskarte Wohnung 1 ohne Zeile PV-Gutschrift 4,20")
	}
	// The house-wide cards stay as they are.
	for _, s := range []string{"<strong>Wallboxen</strong>", "<strong>PV-Anlage</strong>"} {
		if !strings.Contains(body, s) {
			t.Errorf("haus-weite Karte %s fehlt", s)
		}
	}
}

func TestDashboardHTML_OhneSchalterGutschriftNurMitNull(t *testing.T) {
	db := openTestDB(t)
	wallboxPVAblesungen(t, db, false)
	body := dashboardHTML(t, db)
	if !strings.Contains(body, `title="PV-Gutschrift"`) {
		t.Error("Zeile PV-Gutschrift fehlt, sie steht auch mit 0")
	}
	if strings.Contains(body, "&minus;4,20") {
		t.Error("Gutschrift 4,20 ohne Schalter")
	}
}

// The Wärmepumpe has a Monatsverlauf like the Wallboxen (#305): one row per
// month with the segments "Stromkosten" and "PV-Anteil" in kWh.
func TestMonatsverlauf_Waermepumpe(t *testing.T) {
	db := openTestDB(t)
	wallboxPVAblesungen(t, db, false)
	dd, _, _, err := loadDashboardData(db, wunsch{}, 2026)
	if err != nil {
		t.Fatalf("loadDashboardData: %v", err)
	}
	v := sichtbareAnsicht(zugriffMitDefaults(store.RolleNichtAngemeldet), dd, nil, nil)
	if v.haus("waermepumpe") == nil {
		t.Fatal("Wärmepumpe fehlt in der anonymen Ansicht")
	}
	if v.haus("waermepumpe").Verlauf.ID != "waermepumpe" || v.haus("waermepumpe").Verlauf.Name != "Wärmepumpe" || len(v.haus("waermepumpe").Verlauf.Eintraege) == 0 {
		t.Fatalf("Verlauf = %+v, want ID waermepumpe, Name Wärmepumpe und Einträge", v.haus("waermepumpe").Verlauf)
	}
	var monat *dashboardSimpleMonat
	for _, e := range v.haus("waermepumpe").Verlauf.Eintraege {
		if e.Monat != nil {
			monat = e.Monat
			break
		}
	}
	if monat == nil || !monat.HasWert {
		t.Fatalf("keine Monatszeile mit Wert: %+v", v.haus("waermepumpe").Verlauf.Eintraege)
	}
	// 50 kWh Wärmepumpe of 100 kWh grid draw (Wohnung 2 30 kWh) are billed.
	if seg := segmentByLabel(monat.Segmente, "Stromkosten"); seg == nil || seg.Verbrauch != 50 || seg.Einheit != "kWh" {
		t.Errorf("Segment Stromkosten = %+v, want 50 kWh", seg)
	}
	if segmentByLabel(monat.Segmente, "PV-Anteil") == nil {
		t.Error("Segment PV-Anteil fehlt")
	}
}
