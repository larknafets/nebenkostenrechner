package web

import (
	"database/sql"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// wechselMonat is one month of wechselDB. The amounts are those of Wohnung 2,
// grundpreis is the whole house's (half of it is Wohnung 2's). zaehler is what
// the meters have counted since the month before, it sets every reading.
type wechselMonat struct {
	monat                                        string
	abschlag, miete, einmal, grundpreis, zaehler float64
	strompreis, frischwasser, abwasser, einsp    float64
}

// wechselMonate: Wohnung 2 has the former tenants from October 2024 to January
// 2025, stands empty in February (with amounts stored all the same) and has the
// current tenants from March 2025 on. Every number before March 2025 is one of
// a kind, so a test can look for it in a whole answer.
var wechselMonate = []wechselMonat{
	{"2024-10-01", 611.13, 1311.31, 0, 86.86, 0, 0.3131, 1.717, 4.747, 0.0717},
	{"2024-11-01", 613.17, 1313.33, 0, 88.88, 313, 0.3137, 1.727, 4.757, 0.0727},
	{"2024-12-01", 617.19, 1317.37, 0, 90.90, 317, 0.3139, 1.737, 4.767, 0.0737},
	{"2025-01-01", 619.23, 1319.39, 173.71, 92.92, 331, 0.3149, 1.747, 4.787, 0.0747},
	{"2025-02-01", 627.27, 1327.27, 0, 94.94, 337, 0.3151, 1.757, 4.797, 0.0757},
	{"2025-03-01", 250, 900, 0, 20, 101, 0.30, 2, 4, 0.08},
	{"2025-04-01", 250, 900, 0, 20, 103, 0.30, 2, 4, 0.08},
}

// The months of wechselDB from which on the current tenants live in Wohnung 2,
// and in which it stands empty.
const (
	wechselEinzug    = "2025-03-01"
	wechselLeerstand = "2025-02-01"
)

// wechselVorzeit are the entries from before the move-in of the current
// tenants of Wohnung 2, as the pages write them.
var wechselVorzeit = []string{
	"Viktoria Vorzeit", "Altweg 71",
	// Abschlag, Miete and Einmalzahlung, the vacant month included.
	"611,13", "613,17", "617,19", "619,23", "627,27",
	"1.311,31", "1.313,33", "1.317,37", "1.319,39", "1.327,27",
	"173,71",
	// The share of Wohnung 2 in Grundgebühr Strom.
	"43,43", "44,44", "45,45", "46,46", "47,47",
	// Strompreis.
	"0,3131", "0,3137", "0,3139", "0,3149", "0,3151",
	// Zählerstand Strom Wohnung 2 of November 2024.
	"33.326",
	// Sonderkosten.
	"Vorzeit-Schloss", "419,41", "Vorzeit-Dach", "431,43",
}

// wechselDB is the shared data of the tests of #647: a change of tenants with a
// vacancy in Wohnung 2 (vermietet), Wohnung 1 (Eigennutzung) has no
// Mietverhältnis. The Vermieter reads it through the returned mux.
func wechselDB(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()
	mux, db := mvUmgebung(t)
	saveStammdaten(t, db, func(s *store.StammdatenSave) {
		s.Apartments = map[int64]store.StammdatenInput{1: {QM: 100, FlurstueckGroesse: 400}, 2: {QM: 80, FlurstueckGroesse: 300}}
		s.Flags.StromWeiterberechnen = true
	})
	for _, m := range []store.Mietverhaeltnis{
		{ApartmentID: 2, Name: "Viktoria Vorzeit", Anschrift: "Altweg 71\n71717 Vorstadt", Einzug: wechselMonate[0].monat, Auszug: "2025-01-01"},
		{ApartmentID: 2, Name: "Nora Neu", Anschrift: "Neuweg 2\n22222 Neustadt", Einzug: wechselEinzug},
	} {
		if _, err := store.SaveMietverhaeltnis(db, m); err != nil {
			t.Fatalf("SaveMietverhaeltnis %s: %v", m.Name, err)
		}
	}

	staende := map[string]float64{}
	for i, key := range store.MeterKeys {
		staende[key] = float64(31013 + 2000*i)
	}
	for _, m := range wechselMonate {
		for _, key := range store.MeterKeys {
			// The flats use less than the whole house.
			delta := m.zaehler
			if key == "strom_gesamt" || key == "wasser_gesamt" {
				delta *= 5
			}
			staende[key] += delta
		}
		readings := map[string]float64{}
		for k, v := range staende {
			readings[k] = v
		}
		if _, err := store.CreatePeriod(db, store.PeriodInput{ReadingDate: m.monat, Monat: m.monat, Readings: readings}); err != nil {
			t.Fatalf("CreatePeriod %s: %v", m.monat, err)
		}

		werte := map[int64]store.FixkostenPositionWert{}
		for _, kd := range store.KostenpositionDefaults {
			w := store.FixkostenPositionWert{Logik: kd.Logik, Typ: kd.Typ}
			if kd.Key == "strom_grundpreis" {
				w.Wert = m.grundpreis
			}
			werte[kd.ID] = w
		}
		in := store.FixkostenInput{
			Monat:             m.monat,
			Personen:          map[int64]float64{1: 2, 2: 2},
			Werte:             werte,
			Abschlag:          map[int64]float64{2: m.abschlag},
			Miete:             map[int64]float64{2: m.miete},
			Einmalzahlung:     map[int64]float64{2: m.einmal},
			Strompreis:        store.Float64(m.strompreis),
			FrischwasserPreis: store.Float64(m.frischwasser),
			AbwasserPreis:     store.Float64(m.abwasser),
			EinspeisungPreis:  store.Float64(m.einsp),
		}
		if _, err := store.CreateFixkostenEingabe(db, in); err != nil {
			t.Fatalf("CreateFixkostenEingabe %s: %v", m.monat, err)
		}
	}

	for _, s := range []store.Sonderkosten{
		{Monat: "2024-11-01", Betreff: "Vorzeit-Schloss", Art: store.ArtReparatur, Betrag: 419.41, Objekt: store.ObjektWohnung2, Umlegbar: true},
		{Monat: "2025-01-01", Betreff: "Vorzeit-Dach", Art: store.ArtReparatur, Betrag: 431.43, Objekt: store.ObjektWohnung2},
	} {
		if _, err := store.CreateSonderkosten(db, s); err != nil {
			t.Fatalf("CreateSonderkosten %s: %v", s.Betreff, err)
		}
	}
	return mux, db
}

// Every entry of wechselVorzeit is on a page of the Vermieter, otherwise a test
// that misses it on another viewer's page would prove nothing.
func TestWechsel_VorzeitStehtAufDenSeiten(t *testing.T) {
	mux, db := wechselDB(t)
	pfade := []string{"/dashboard?jahr=2024", "/dashboard", "/sonderkosten?jahr=2024", "/sonderkosten?jahr=2025", "/stammdaten", "/ablesungen/2"}
	rows, err := db.Query(`SELECT id FROM fixkosten_eingaben WHERE monat < ?`, wechselEinzug)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		pfade = append(pfade, "/fixkosten/"+strconv.FormatInt(id, 10))
	}
	rows.Close()
	var alles strings.Builder
	for _, p := range pfade {
		alles.WriteString(seite(t, mux, nil, p))
	}
	mustContain(t, alles.String(), wechselVorzeit...)
}

// wechselZeile is one month of the Monatsübersicht: the combined costs and the
// balance as written, "" for a month without one.
type wechselZeile struct {
	kosten float64
	saldo  string
}

var (
	reWechselZeile = regexp.MustCompile(`(?s)<div class="verlauf-row [^"]*">\s*<span class="month-label">([^<]+)</span>.*?<span class="value-label" data-modus="kombiniert">([^<]*?)(?:&nbsp;€)?(?: <small.*?</small>)?</span>\s*<span class="value-label [^"]*" data-modus="abschlag">([^<]*?)(?:&nbsp;€)?</span>`)
	reDeZahl       = strings.NewReplacer(".", "", ",", ".", "&#43;", "", "+", "", "&minus;", "-", "−", "-")
)

func deZahl(t *testing.T, s string) float64 {
	t.Helper()
	f, err := strconv.ParseFloat(reDeZahl.Replace(s), 64)
	if err != nil {
		t.Fatalf("Zahl %q: %v", s, err)
	}
	return f
}

// wechselVerlauf reads the Monatsübersicht of one apartment by month label.
func wechselVerlauf(t *testing.T, body string, wohnung int) map[string]wechselZeile {
	t.Helper()
	_, teil, ok := strings.Cut(body, `<div class="wohnung-panel" data-wohnung="`+strconv.Itoa(wohnung)+`">`)
	if !ok {
		t.Fatalf("keine Monatsübersicht für Wohnung %d", wohnung)
	}
	teil, _, _ = strings.Cut(teil, `<div class="wohnung-panel"`)
	out := map[string]wechselZeile{}
	for _, m := range reWechselZeile.FindAllStringSubmatch(teil, -1) {
		out[m[1]] = wechselZeile{kosten: deZahl(t, m[2]), saldo: m[3]}
	}
	return out
}

// wechselKarte is the Jahreskarte of Wohnung 2.
func wechselKarte(t *testing.T, body string) string {
	t.Helper()
	// The Vermieter has the cards of both apartments, a Mieter the own one only:
	// the last card is the one of Wohnung 2.
	teile := strings.Split(body, `<div class="panel stat-card">`)
	karte, _, _ := strings.Cut(teile[len(teile)-1], `<div class="wohnung-auswahl">`)
	karte, _, _ = strings.Cut(karte, `<div class="grid dash-haus">`)
	if len(teile) < 2 || !strings.Contains(karte, "<strong>Wohnung 2</strong>") {
		t.Fatalf("%d Jahreskarten, keine von Wohnung 2", len(teile)-1)
	}
	return karte
}

var wechselLabels = []string{"Okt 2024", "Nov 2024", "Dez 2024", "Jan 2025", "Feb 2025", "Mär 2025", "Apr 2025"}

// wechselSaldiPruefen checks each month of zeilen: the balance is the one of
// the month before in the same konto, plus what was paid, minus the costs.
// konten[i] is the balance month i runs in, "" for none.
func wechselSaldiPruefen(t *testing.T, zeilen map[string]wechselZeile, konten []string, gezahlt func(wechselMonat) float64) {
	t.Helper()
	stand := map[string]float64{}
	for i, label := range wechselLabels {
		z, ok := zeilen[label]
		if !ok {
			t.Errorf("Monat %s fehlt", label)
			continue
		}
		if konten[i] == "" {
			if z.saldo != "" {
				t.Errorf("%s: Saldo %q, want none", label, z.saldo)
			}
			continue
		}
		stand[konten[i]] = calc.Round2(stand[konten[i]] + gezahlt(wechselMonate[i]) - z.kosten)
		if z.saldo == "" || deZahl(t, z.saldo) != stand[konten[i]] {
			t.Errorf("%s: Saldo %q, want %.2f", label, z.saldo, stand[konten[i]])
		}
	}
}

// Each Mietverhältnis has its own balance from 0, the vacant month has none, an
// apartment without one runs on as before (#656).
func TestWechsel_SaldoJeMietverhaeltnis(t *testing.T) {
	mux, _ := wechselDB(t)
	body := seite(t, mux, nil, "/dashboard")
	w2 := wechselVerlauf(t, body, 2)
	wechselSaldiPruefen(t, w2, []string{"alt", "alt", "alt", "alt", "", "neu", "neu"},
		func(m wechselMonat) float64 { return m.abschlag + m.einmal })
	wechselSaldiPruefen(t, wechselVerlauf(t, body, 1), []string{"w1", "w1", "w1", "w1", "w1", "w1", "w1"},
		func(wechselMonat) float64 { return 0 })

	// The card stands for the Mietverhältnis of the chosen or newest month.
	for _, c := range []struct {
		pfad, saldoMonat string
		kosten           []string
		miete            string
	}{
		{"/dashboard", "Apr 2025", []string{"Mär 2025", "Apr 2025"}, "1.800,00"},
		{"/dashboard?bis=2025-03-01", "Mär 2025", []string{"Mär 2025"}, "900,00"},
		{"/dashboard?bis=2025-01-01", "Jan 2025", []string{"Jan 2025"}, "1.319,39"},
		{"/dashboard?jahr=2024", "Dez 2024", []string{"Okt 2024", "Nov 2024", "Dez 2024"}, "3.942,01"},
	} {
		karte := wechselKarte(t, seite(t, mux, nil, c.pfad))
		var summe float64
		for _, label := range c.kosten {
			summe += w2[label].kosten
		}
		saldo := strings.TrimPrefix(strings.TrimPrefix(w2[c.saldoMonat].saldo, "&#43;"), "&minus;")
		saldo = strings.TrimPrefix(saldo, "+")
		for _, want := range []string{
			`<div class="stat-value">` + formatEuroDE(calc.Round2(summe)) + `&nbsp;€`,
			`<div class="amount">` + saldo + `&nbsp;€`,
			`<div class="amount">` + c.miete + `&nbsp;€`,
		} {
			if !strings.Contains(karte, want) {
				t.Errorf("%s: Karte ohne %q:\n%s", c.pfad, want, karte)
			}
		}
	}

	// A month without a Mietverhältnis: the card states nothing.
	karte := wechselKarte(t, seite(t, mux, nil, "/dashboard?bis="+wechselLeerstand))
	mustContain(t, karte, "Kein Mietverhältnis im Februar 2025.")
	for _, nicht := range []string{"stat-value", "Guthaben", "Nachzahlung", "Miete</div>", "Sonderkosten</span>"} {
		if strings.Contains(karte, nicht) {
			t.Errorf("Leerstand: Karte mit %q:\n%s", nicht, karte)
		}
	}
}

// In Eigennutzung the months outside the Mietverhältnisse keep one balance
// running across them, the card has none as before (#656).
func TestWechsel_Eigennutzung(t *testing.T) {
	mux, db := wechselDB(t)
	if _, err := store.SaveMietverhaeltnis(db, store.Mietverhaeltnis{ApartmentID: 1, Einzug: "2024-12-01", Auszug: "2025-02-01"}); err != nil {
		t.Fatal(err)
	}
	body := seite(t, mux, nil, "/dashboard")
	wechselSaldiPruefen(t, wechselVerlauf(t, body, 1), []string{"eigen", "eigen", "mieter", "mieter", "mieter", "eigen", "eigen"},
		func(wechselMonat) float64 { return 0 })
}
