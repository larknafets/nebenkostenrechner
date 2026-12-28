package steuer

import (
	"strings"
	"testing"
	"time"

	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

func TestMonatsAnteil(t *testing.T) {
	apartments := []store.Apartment{{ID: 1, QM: 120}, {ID: 2, QM: 80}}
	e := func(miete, abschlag map[int64]float64) *store.FixkostenEingabeDetails {
		return &store.FixkostenEingabeDetails{Miete: miete, Abschlag: abschlag}
	}
	for name, tc := range map[string]struct {
		eingabe *store.FixkostenEingabeDetails
		want    float64
	}{
		"nur Wohnung 2 (Miete)":  {e(map[int64]float64{2: 500}, nil), 0.4},
		"nur Abschlag, mietfrei": {e(map[int64]float64{2: 0}, map[int64]float64{2: 90}), 0.4},
		"beide Wohnungen":        {e(map[int64]float64{1: 700, 2: 500}, nil), 1},
		"Miete und Abschlag 0":   {e(map[int64]float64{2: 0}, map[int64]float64{2: 0}), 0},
		"nur Wohnung 1":          {e(nil, map[int64]float64{1: 10}), 0.6},
		"nichts gespeichert":     {e(nil, nil), 0},
	} {
		if got := MonatsAnteil(tc.eingabe, apartments); got < tc.want-1e-9 || got > tc.want+1e-9 {
			t.Errorf("%s: MonatsAnteil = %v, want %v", name, got, tc.want)
		}
	}
	if got := Anteil([]store.Apartment{{ID: 1}, {ID: 2}}, map[int64]bool{1: true}); got != 0 {
		t.Errorf("Anteil ohne Wohnfläche = %v, want 0", got)
	}
}

// kostenDaten builds the data of 2025 by hand: Wohnung 1 (120 m2, Eigennutzung
// in the data, never rented), Wohnung 2 (80 m2) pays an Abschlag from August
// (5 months) and has rising meter readings every month, so there is Verbrauch.
// The Kostenpositionen are chosen so every Steuerauswahl and every
// Einordnung occurs once.
func kostenDaten() abr.BerechnungsDaten {
	apartments := []store.Apartment{
		{ID: 1, Name: "Wohnung 1", QM: 120, FlurstueckGroesse: 600, Status: store.StatusEigennutzung},
		{ID: 2, Name: "Wohnung 2", QM: 80, FlurstueckGroesse: 400, Status: store.StatusVermietet, MieterName: "Erika Beispiel", MieterAnschrift: "Beispielweg 1\n12345 Musterstadt"},
	}
	haus := store.Haus{StromWeiterberechnen: true, HeizungWaermeGewichtung: 0.7, ObjektAnschrift: "Beispielweg 1", VermieterName: "Max Mustermann", VermieterAnschrift: "Hauptstraße 5"}
	kostenpositionen := []store.Kostenposition{
		{ID: 1, Key: "grundsteuer", Label: "Grundsteuer", Umlagefaehig: true, Steuer: store.SteuerWohnflaeche},
		{ID: 2, Key: "kaminkehrer", Label: "Kaminkehrer", Umlagefaehig: true, Steuer: store.SteuerAbrechnung},
		{ID: 3, Key: "versicherung", Label: "Versicherung", Umlagefaehig: false, Steuer: store.SteuerWohnflaeche},
		{ID: 4, Key: "pv_wartung", Label: "PV-Wartung", Umlagefaehig: true, Steuer: store.SteuerNichtAbziehbar},
		{ID: 5, Key: "muell", Label: "Müll", Umlagefaehig: true, Steuer: store.SteuerAbrechnung},
	}
	var periods []*store.LatestPeriod
	var eingaben []*store.FixkostenEingabeDetails
	for i := 0; i <= 12; i++ {
		m := time.Date(2024, time.December, 1, 0, 0, 0, 0, time.UTC).AddDate(0, i, 0)
		key := m.Format("2006-01-02")
		readings := map[string]float64{}
		for j, k := range store.MeterKeys {
			readings[k] = float64(i * (j + 1) * 10)
		}
		// The totals exceed the sub-meters, so the rest is a plausible share.
		readings["strom_gesamt"], readings["wasser_gesamt"] = float64(i*1000), float64(i*1000)
		periods = append(periods, &store.LatestPeriod{ID: int64(i + 1), ReadingDate: m.Format("2006-01") + "-28", Monat: key, Readings: readings})
		if i == 0 {
			continue
		}
		abschlag := 0.0
		if m.Month() >= time.August {
			abschlag = 100
		}
		eingaben = append(eingaben, &store.FixkostenEingabeDetails{
			ID: int64(i), Monat: key, Personen: map[int64]float64{1: 2, 2: 1},
			Strompreis: store.Float64(0.22), FrischwasserPreis: store.Float64(1.46),
			AbwasserPreis: store.Float64(4.87), EinspeisungPreis: store.Float64(0.08),
			Werte: map[int64]store.FixkostenPositionWert{
				1: {Logik: store.LogikQM, Typ: store.TypJaehrlich, Wert: 600},
				2: {Logik: store.LogikWohnung1, Typ: store.TypMonatlich, Wert: 20},
				3: {Logik: store.LogikWohneinheit, Typ: store.TypMonatlich, Wert: 10},
				4: {Logik: store.LogikWohnung2, Typ: store.TypMonatlich, Wert: 7},
				5: {Logik: store.LogikWohnung2, Typ: store.TypMonatlich, Wert: 30},
			},
			Miete:    map[int64]float64{1: 0, 2: 0},
			Abschlag: map[int64]float64{1: 0, 2: abschlag},
		})
	}
	d := abr.BerechnungsDaten{
		Pruef:            abr.Daten{Periods: periods, Eingaben: eingaben, Apartments: apartments, Haus: haus},
		Kostenpositionen: kostenpositionen,
		Fixkosten:        calc.NewFixkostenreihe(calc.FixkostenDaten{Eingaben: eingaben, Kostenpositionen: kostenpositionen, Apartments: apartments}),
	}
	d.Kosten = calc.New(calc.Daten{Periods: periods, Eingaben: eingaben, Apartments: apartments, Haus: haus})
	return d
}

// stichtag is the fixed "today" of the tests: the test years are over.
var stichtag = time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC)

func zeile(zeilen []AnteiligeZeile, bezeichnung string) (AnteiligeZeile, bool) {
	for _, z := range zeilen {
		if z.Bezeichnung == bezeichnung {
			return z, true
		}
	}
	return AnteiligeZeile{}, false
}

// Wohnung 2 is rented August to December (5 months), Anteil 80/200 = 40 %.
func TestBerechne_LaufendeKosten_DreiSteuerwerte(t *testing.T) {
	u := Berechne(kostenDaten(), 2025, stichtag)

	// nach Wohnfläche: Grundsteuer 600 / 12 = 50 per month, 5 x 50 x 40 % =
	// 100,00 (Gesamt 5 x 50 = 250,00). Umlagefähig and Wohnung 2 gets 40 %
	// from the Abrechnung logic, so umgelegt.
	z, ok := zeile(u.Umgelegt.Anteilig, "Grundsteuer")
	if !ok || z.Betrag != 100 || z.Gesamt != 250 || z.Anteil < 0.4-1e-9 || z.Anteil > 0.4+1e-9 {
		t.Errorf("Grundsteuer umgelegt = %+v (ok %v), want Betrag 100, Gesamt 250, Anteil 0,4", z, ok)
	}
	// wie in der Abrechnung: Müll 30 per month goes fully to Wohnung 2 =
	// 150,00; Kaminkehrer goes fully to Wohnung 1, so 0 for the rented
	// Wohnung 2: no amount to the Mietwohnungen, so it stands with 0,00 under
	// nicht umgelegt: the cost of 5 x 20 = 100 is not forgotten.
	if z, ok := zeile(u.Umgelegt.Anteilig, "Müll"); !ok || z.Betrag != 150 || z.Gesamt != 150 {
		t.Errorf("Müll umgelegt = %+v (ok %v), want 150 of 150", z, ok)
	}
	if _, ok := zeile(u.Umgelegt.Anteilig, "Kaminkehrer"); ok {
		t.Error("Kaminkehrer ohne Betrag für die Mietwohnung steht unter umgelegt")
	}
	if z, ok := zeile(u.NichtUmgelegt.Anteilig, "Kaminkehrer"); !ok || z.Betrag != 0 || z.Gesamt != 100 || z.Anteil != 0 {
		t.Errorf("Kaminkehrer nicht umgelegt = %+v (ok %v), want 0 of 100, Anteil 0", z, ok)
	}
	// not umlagefähig: nicht umgelegt. Versicherung 10 per month x 40 % x 5 = 20.
	if z, ok := zeile(u.NichtUmgelegt.Anteilig, "Versicherung"); !ok || z.Betrag != 20 || z.Gesamt != 50 {
		t.Errorf("Versicherung nicht umgelegt = %+v (ok %v), want 20 of 50", z, ok)
	}
	if _, ok := zeile(u.Umgelegt.Anteilig, "Versicherung"); ok {
		t.Error("Versicherung (nicht in der Abrechnung) steht unter umgelegt")
	}
	// nicht abziehbar: listed with the reason, in no block.
	var gefunden bool
	for _, n := range u.NichtBeruecksichtigt {
		if n.Bezeichnung == "PV-Wartung" {
			gefunden = true
			if n.Grund != GrundNichtAbziehbar {
				t.Errorf("Grund = %q, want %q", n.Grund, GrundNichtAbziehbar)
			}
		}
	}
	if !gefunden {
		t.Error("PV-Wartung fehlt unter Nicht berücksichtigt")
	}
	for _, b := range []KostenBlock{u.Umgelegt, u.NichtUmgelegt} {
		if _, ok := zeile(b.Anteilig, "PV-Wartung"); ok {
			t.Error("PV-Wartung steht in einem Kostenblock")
		}
	}
	// Summe adds the rounded rows (Verbrauch rows are in Direkt).
	var summe float64
	for _, z := range u.Umgelegt.Direkt {
		summe += z.Betrag
	}
	for _, z := range u.Umgelegt.Anteilig {
		summe += z.Betrag
	}
	if d := summe - u.Umgelegt.Summe; d < -0.005 || d > 0.005 {
		t.Errorf("Summe umgelegt = %v, rows add up to %v", u.Umgelegt.Summe, summe)
	}
}

// Without a rented month no cost counts.
func TestBerechne_LaufendeKosten_NurVermieteteMonate(t *testing.T) {
	d := kostenDaten()
	// December 2024 has costs but no Miete and no Abschlag.
	e := *d.Pruef.Eingaben[0]
	e.ID, e.Monat = 99, "2024-12-01"
	e.Miete = map[int64]float64{1: 0, 2: 0}
	e.Abschlag = map[int64]float64{1: 0, 2: 0}
	d.Pruef.Eingaben = append(d.Pruef.Eingaben, &e)
	d.Fixkosten = calc.NewFixkostenreihe(calc.FixkostenDaten{Eingaben: d.Pruef.Eingaben, Kostenpositionen: d.Kostenpositionen, Apartments: d.Pruef.Apartments})
	u := Berechne(d, 2024, stichtag)
	if len(u.Umgelegt.Anteilig)+len(u.NichtUmgelegt.Anteilig)+len(u.Umgelegt.Direkt) != 0 {
		t.Errorf("Jahr ohne vermietete Monate hat Kosten: %+v", u)
	}
}

// The Verbrauch rows are the Jahresabrechnung's rows of the same Wohnung and
// months (August to December, the months rented).
func TestBerechne_LaufendeKosten_VerbrauchGleichJahresabrechnung(t *testing.T) {
	d := kostenDaten()
	u := Berechne(d, 2025, stichtag)
	erg, err := abr.Berechne(d, 2025, abr.Monatsbereich{Von: 8, Bis: 12}, 2)
	if err != nil || erg.Abrechnung == nil {
		t.Fatalf("Jahresabrechnung: %v %+v", err, erg.Pruefung.Maengel)
	}
	ab := erg.Abrechnung
	want := map[string]float64{}
	if ab.Heizung.Betrag != 0 {
		want["Heizung und Warmwasser Wohnung 2"] = ab.Heizung.Betrag
	}
	if ab.Wasser.Betrag != 0 {
		want["Wasser und Abwasser Wohnung 2"] = ab.Wasser.Betrag
	}
	if ab.Strom != nil && ab.Strom.Kosten != 0 {
		want["Strom Wohnung 2"] = ab.Strom.Kosten
	}
	if ab.Wallbox != nil && ab.Wallbox.Kosten != 0 {
		want["Wallbox Wohnung 2"] = ab.Wallbox.Kosten
	}
	if len(want) < 3 {
		t.Fatalf("Testdaten mit zu wenig Verbrauch: %v", want)
	}
	got := map[string]float64{}
	for _, z := range u.Umgelegt.Direkt {
		got[z.Bezeichnung] = z.Betrag
	}
	for name, betrag := range want {
		if got[name] != betrag {
			t.Errorf("%s = %v, Jahresabrechnung %v", name, got[name], betrag)
		}
	}
	if len(got) != len(want) {
		t.Errorf("direkt = %v, want only %v", got, want)
	}
}

// A position without any cost stays out; an umlegbare Sonderkosten entry
// keeps its row although nothing of it is deductible after rounding.
func TestBerechne_Nullzeilen(t *testing.T) {
	d := kostenDaten()
	for _, e := range d.Pruef.Eingaben {
		e.Werte[3] = store.FixkostenPositionWert{Logik: store.LogikWohneinheit, Typ: store.TypMonatlich, Wert: 0}
		e.Werte[4] = store.FixkostenPositionWert{Logik: store.LogikWohnung2, Typ: store.TypMonatlich, Wert: 0}
	}
	d.Fixkosten = calc.NewFixkostenreihe(calc.FixkostenDaten{Eingaben: d.Pruef.Eingaben, Kostenpositionen: d.Kostenpositionen, Apartments: d.Pruef.Apartments})
	d.Sonderkosten = []store.Sonderkosten{{Art: "reparatur", Betreff: "Cent", Betrag: 0.01, Umlegbar: true, Steuer: store.ObjektHaus, Monat: "2025-08-01"}}

	u := Berechne(d, 2025, stichtag)
	for _, b := range []KostenBlock{u.Umgelegt, u.NichtUmgelegt} {
		if z, ok := zeile(b.Anteilig, "Versicherung"); ok {
			t.Errorf("Position ohne Kosten steht da: %+v", z)
		}
	}
	for _, n := range u.NichtBeruecksichtigt {
		if n.Bezeichnung == "PV-Wartung" {
			t.Errorf("nicht abziehbare Position ohne Kosten steht da: %+v", n)
		}
	}
	var gefunden bool
	for _, z := range u.Umgelegt.Anteilig {
		if strings.HasSuffix(z.Bezeichnung, ": Cent") {
			gefunden = z.Betrag == 0 && z.Gesamt == 0.01
		}
	}
	if !gefunden {
		t.Errorf("Sonderkosten mit 0,00 abziehbar fehlen: %+v", u.Umgelegt.Anteilig)
	}
}
