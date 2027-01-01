package abrechnung

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// wallboxDaten builds the Übertrag fixture (Ablesungen Oktober 2026 to
// Dezember 2027, Wohnung 2 pays an Abschlag of 90 and bears a Fixkosten
// position of 100, Wohnung 1 neither) and gives every month after the
// Ausgangsstand the consumption: Zwischenzähler Wallboxen 40 kWh, Einzelzähler Wohnung 2 20 kWh,
// Einspeisung 10 kWh. At 0,22 EUR/kWh and 0,08 EUR/kWh Einspeisung that is per
// month: Wallbox Wohnung 2 4,40 EUR (20 kWh), Wallbox Wohnung 1 the rest 4,40
// EUR (20 kWh), PV-Gutschrift 0,80 EUR; per year 52,80 EUR, 52,80 EUR, 9,60 EUR.
func wallboxDaten(statusW1, statusW2 string, komplettW1, pvSchalter bool) BerechnungsDaten {
	d := uebertragDaten(monat(2026, time.October), monat(2026, time.November), nil, nil)
	for k, p := range d.Pruef.Periods {
		p.Readings["strom_gesamt"] = 100 * float64(k)
		p.Readings["strom_wallbox"] = 40 * float64(k)
		p.Readings["strom_einspeisung"] = 10 * float64(k)
		p.Readings[store.MeterKeyWallboxWohnung2] = 20 * float64(k)
	}
	for _, m := range d.Fixkosten.Neueste() {
		if komplettW1 {
			m.Eingabe.WallboxZuordnung = store.WallboxWohnung1
		}
		m.Eingabe.PVGutschriftW1 = pvSchalter
	}
	d.Pruef.Apartments[0].Status, d.Pruef.Apartments[1].Status = statusW1, statusW2
	// A rented apartment needs its tenant data, or the Prüfung finds a Mangel.
	d.Pruef.Apartments[0].MieterName, d.Pruef.Apartments[0].MieterAnschrift = "Paul Beispiel", "Beispielweg 1\n12345 Musterstadt"
	d.Kosten = verbrauchskostenVon(d)
	return d
}

// TestBerechne_Statustabelle runs the Wallbox and PV-Gutschrift per
// Wohnungsstatus and monthly switch and checks that the Jahressaldo and the
// Endsaldo of the Monatsverlauf count exactly the shown items:
// Vorauszahlungen minus Betriebskosten minus Wallbox plus PV-Gutschrift. Each
// apartment pays what its months assign to it, rented or not (#567); paying
// nothing means no Wallbox block.
func TestBerechne_Statustabelle(t *testing.T) {
	eigen, miete := store.StatusEigennutzung, store.StatusVermietet

	tests := []struct {
		name     string
		statusW1 string
		statusW2 string
		komplett bool
		wohnung  int64
		monate   float64 // months of charger 1's 4,40 EUR the apartment pays
		wantPV   bool
	}{
		{"Wohnung 2 vermietet", eigen, miete, false, 2, 1, false},
		{"Wohnung 2 vermietet, Schalter an: kein Block", eigen, miete, true, 2, 0, false},
		{"Wohnung 2 Eigennutzung", eigen, eigen, false, 2, 1, false},
		{"Wohnung 1 Eigennutzung", eigen, miete, false, 1, 1, true},
		{"Wohnung 1 Eigennutzung, Schalter an: beide Wallboxen", eigen, miete, true, 1, 2, true},
		{"Wohnung 1 vermietet: Gutschrift wie bei Eigennutzung", miete, miete, false, 1, 1, true},
		{"Wohnung 1 vermietet, Schalter an: beide Wallboxen", miete, miete, true, 1, 2, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := wallboxDaten(tc.statusW1, tc.statusW2, tc.komplett, true)
			erg, err := Berechne(d, 2027, GanzesJahr, tc.wohnung)
			if err != nil || erg.Abrechnung == nil {
				t.Fatalf("Berechne: err %v, Maengel %v", err, maengelTexte(erg.Pruefung))
			}
			ab := erg.Abrechnung

			wantSaldo := 0.0 // Wohnung 1: no Abschlag, no Fixkosten
			if tc.wohnung == 2 {
				wantSaldo = 90*12 - 100*12
			} else {
				// #280: Wohnung 1's Strom (the rest of the Netzbezug,
				// 13,20 EUR per month) is shown too; the fixture's flag
				// is on. Wohnung 2 has no Zwischenzähler here, so 0.
				wantSaldo -= 12 * 13.20
			}
			jeMonat := tc.monate * 4.40
			if tc.monate > 0 {
				if ab.Wallbox == nil || !gleich(ab.Wallbox.Kosten, 12*jeMonat) || ab.Wallbox.VerbrauchKWh != 240*tc.monate {
					t.Fatalf("Wallbox = %+v, want %v kWh and %.2f EUR", ab.Wallbox, 240*tc.monate, 12*jeMonat)
				}
				wantSaldo -= 12 * jeMonat
			} else if ab.Wallbox != nil {
				t.Fatalf("Wallbox = %+v, want none", ab.Wallbox)
			}
			if tc.wantPV {
				if ab.PVGutschrift == nil || ab.PVGutschrift.Betrag != 9.60 {
					t.Fatalf("PVGutschrift = %+v, want 9,60 EUR", ab.PVGutschrift)
				}
				wantSaldo += 9.60
			} else if ab.PVGutschrift != nil {
				t.Fatalf("PVGutschrift = %+v, want none", ab.PVGutschrift)
			}

			if got := jahressaldoOhneUebertrag(ab); !gleich(got, wantSaldo) {
				t.Errorf("Jahressaldo = %v, want %v", got, wantSaldo)
			}
			v := ab.Monatsverlauf
			// Übertrag: November and Dezember 2026, same items per month.
			wantUebertrag := -2 * jeMonat
			if tc.wohnung == 2 {
				wantUebertrag += 2 * (90 - 100)
			} else {
				wantUebertrag -= 2 * 13.20
			}
			if tc.wantPV {
				wantUebertrag += 2 * 0.80
			}
			if !gleich(v.Uebertrag.Betrag, wantUebertrag) {
				t.Errorf("Übertrag = %v, want %v", v.Uebertrag.Betrag, wantUebertrag)
			}
			if want := v.Uebertrag.Betrag + wantSaldo; !gleich(v.Endsaldo, want) {
				t.Errorf("Endsaldo = %v, want Übertrag %v + Jahressaldo %v = %v", v.Endsaldo, v.Uebertrag.Betrag, wantSaldo, want)
			}
		})
	}
}

// einzelzaehlerMeters are the required meters of the Anlagen in these tests.
var einzelzaehlerMeters = meterDefs("strom_gesamt", "strom_wallbox", "wasser_gesamt")

// meterDefs returns the store's descriptors of the given meter keys.
func meterDefs(keys ...string) []store.Meter {
	var out []store.Meter
	for _, key := range keys {
		m, _ := store.MeterByKey(key)
		out = append(out, m)
	}
	return out
}

func spaltenNamen(z Zaehlerstaende) []string {
	var out []string
	for _, s := range z.Spalten {
		out = append(out, s.Zaehler)
	}
	return out
}

func TestBerechne_EinzelzaehlerInDenAnlagen(t *testing.T) {
	berechne := func(t *testing.T, d BerechnungsDaten, wohnung int64) *Jahresabrechnung {
		t.Helper()
		// store.Meters lists the optional Einzelzähler too, after the required ones.
		d.Meters = append(append([]store.Meter{}, einzelzaehlerMeters...), meterDefs(store.OptionalMeterKeys...)...)
		erg, err := Berechne(d, 2027, GanzesJahr, wohnung)
		if err != nil || erg.Abrechnung == nil {
			t.Fatalf("Berechne: err %v, Maengel %v (Einzelzähler dürfen nie ein Mangel sein)", err, maengelTexte(erg.Pruefung))
		}
		return erg.Abrechnung
	}

	t.Run("beide Einzelzähler stehen direkt unter Wallboxen", func(t *testing.T) {
		d := wallboxDaten(store.StatusEigennutzung, store.StatusVermietet, false, false)
		for _, p := range d.Pruef.Periods {
			p.Readings[store.MeterKeyWallboxWohnung1] = p.Readings[store.MeterKeyWallboxWohnung2] * 2
		}
		ab := berechne(t, d, 1)
		want := []string{"Strom gesamt", "Wallboxen", "Wallbox Whg 1", "Wallbox Whg 2", "Wasser gesamt"}
		if got := spaltenNamen(ab.Zaehlerstaende); !reflect.DeepEqual(got, want) {
			t.Errorf("Spalten = %v, want %v", got, want)
		}
		var zeilen []string
		for _, v := range ab.Verbrauch {
			zeilen = append(zeilen, v.Zaehler)
		}
		if want := []string{"Stromzähler Gesamt", "Zwischenzähler Wallboxen", "Wallbox Wohnung 1", "Wallbox Wohnung 2", "Wasserzähler Gesamt"}; !reflect.DeepEqual(zeilen, want) {
			t.Errorf("Verbrauchsübersicht = %v, want %v", zeilen, want)
		}
		// Wohnung 1 is settled, "je Wohnung eine": its Einzelzähler is the bold one.
		for i, s := range ab.Zaehlerstaende.Spalten {
			if want := s.Zaehler == "Wallbox Whg 1"; s.Eigen != want {
				t.Errorf("Spalte %d %s: Eigen = %v, want %v", i, s.Zaehler, s.Eigen, want)
			}
		}
	})

	t.Run("fehlender Stand wird als fehlend markiert, nicht als 0", func(t *testing.T) {
		d := wallboxDaten(store.StatusEigennutzung, store.StatusVermietet, false, false)
		delete(d.Pruef.Periods[2].Readings, store.MeterKeyWallboxWohnung2) // Dezember 2026, the Ausgangsstand of 2027
		ab := berechne(t, d, 2)
		if got := spaltenNamen(ab.Zaehlerstaende); !reflect.DeepEqual(got, []string{"Strom gesamt", "Wallboxen", "Wallbox Whg 2"}) {
			t.Fatalf("Spalten = %v", got)
		}
		erste, zweite := ab.Zaehlerstaende.Zeilen[0], ab.Zaehlerstaende.Zeilen[1]
		if !erste.Staende[2].Fehlt || zweite.Staende[2].Fehlt {
			t.Errorf("Fehlt: Ausgangsstand %v, nächste Ablesung %v, want true/false", erste.Staende[2].Fehlt, zweite.Staende[2].Fehlt)
		}
		for _, v := range ab.Verbrauch {
			if v.Zaehler == "Wallbox Wohnung 2" && (!v.BeginnFehlt || v.EndeFehlt) {
				t.Errorf("Verbrauchsübersicht Wallbox Wohnung 2: BeginnFehlt %v EndeFehlt %v, want true/false", v.BeginnFehlt, v.EndeFehlt)
			}
		}
	})

	t.Run("ohne jeden Stand im Zeitraum entfallen die Zeilen", func(t *testing.T) {
		d := wallboxDaten(store.StatusEigennutzung, store.StatusVermietet, false, false)
		for _, p := range d.Pruef.Periods {
			delete(p.Readings, store.MeterKeyWallboxWohnung2)
		}
		ab := berechne(t, d, 2)
		if got := spaltenNamen(ab.Zaehlerstaende); !reflect.DeepEqual(got, []string{"Strom gesamt", "Wallboxen"}) {
			t.Errorf("Spalten = %v, want without Einzelzähler", got)
		}
		if len(ab.Verbrauch) != 2 {
			t.Errorf("Verbrauchsübersicht hat %d Zeilen, want 2", len(ab.Verbrauch))
		}
	})
}

// jahressaldoOhneUebertrag is the balance of the period alone: the Endsaldo
// of the Monatsverlauf without the Übertrag (the Ergebnis of an Abrechnung
// includes it since #558).
func jahressaldoOhneUebertrag(ab *Jahresabrechnung) float64 {
	return calc.Round2(ab.Monatsverlauf.Endsaldo - ab.Monatsverlauf.Uebertrag.Betrag)
}

func gleich(a, b float64) bool {
	d := a - b
	return d > -0.005 && d < 0.005
}

// zaehlerSichtDaten is wallboxDaten with every meter, both apartments rented
// and the Wallbox-Zuordnung of the months given by zuordnung.
func zaehlerSichtDaten(zuordnung func(monat string) store.WallboxZuordnung) BerechnungsDaten {
	d := wallboxDaten(store.StatusVermietet, store.StatusVermietet, false, false)
	d.Meters = store.MeterDefs()
	for k, p := range d.Pruef.Periods {
		p.Readings[store.MeterKeyWallboxWohnung1] = 20 * float64(k)
	}
	for _, m := range d.Fixkosten.Neueste() {
		m.Eingabe.WallboxZuordnung = zuordnung(m.Eingabe.Monat)
	}
	d.Kosten = verbrauchskostenVon(d)
	return d
}

// zaehlerZeilen lists the meters of the Abrechnung of wohnung, "*" marking a
// bold one, and checks that Verbrauchsübersicht and Zählerstände agree.
func zaehlerZeilen(t *testing.T, d BerechnungsDaten, wohnung int64) []string {
	t.Helper()
	erg, err := Berechne(d, 2027, GanzesJahr, wohnung)
	if err != nil || erg.Abrechnung == nil {
		t.Fatalf("Berechne: err %v, Maengel %v", err, maengelTexte(erg.Pruefung))
	}
	name := func(n string, eigen bool) string {
		if eigen {
			return n + "*"
		}
		return n
	}
	var zeilen, spalten []string
	for _, v := range erg.Abrechnung.Verbrauch {
		m := meterByLabel(t, v.Zaehler)
		zeilen = append(zeilen, name(m.Key, v.Eigen))
	}
	for i, s := range erg.Abrechnung.Zaehlerstaende.Spalten {
		for _, m := range store.MeterDefs() {
			if m.Kurzname == s.Zaehler {
				spalten = append(spalten, name(m.Key, s.Eigen))
			}
		}
		if erg.Abrechnung.Zaehlerstaende.Zeilen[0].Staende[i].Eigen != s.Eigen {
			t.Errorf("column %s: Eigen differs between header and cell", s.Zaehler)
		}
	}
	if !reflect.DeepEqual(zeilen, spalten) {
		t.Errorf("Verbrauchsübersicht %v, Zählerstände %v, want the same meters", zeilen, spalten)
	}
	return zeilen
}

func meterByLabel(t *testing.T, label string) store.Meter {
	t.Helper()
	for _, m := range store.MeterDefs() {
		if m.Label == label {
			return m
		}
	}
	t.Fatalf("unknown meter %q", label)
	return store.Meter{}
}

// wallboxEinzel keeps the Wallbox-Einzelzähler of zeilen.
func wallboxEinzel(zeilen []string) []string {
	var out []string
	for _, z := range zeilen {
		if strings.HasPrefix(z, "strom_wallbox_") {
			out = append(out, z)
		}
	}
	return out
}

func TestBerechne_WallboxZaehlerNachZuordnung(t *testing.T) {
	const wb1, wb2 = store.MeterKeyWallboxWohnung1, store.MeterKeyWallboxWohnung2
	for _, tc := range []struct {
		zuordnung store.WallboxZuordnung
		w1, w2    []string
	}{
		{store.WallboxWohnung1, []string{wb1 + "*", wb2 + "*"}, nil},
		{store.WallboxJeWohnung, []string{wb1 + "*", wb2}, []string{wb2 + "*"}},
		{store.WallboxGetrennt, nil, nil},
	} {
		d := zaehlerSichtDaten(func(string) store.WallboxZuordnung { return tc.zuordnung })
		for wohnung, want := range map[int64][]string{1: tc.w1, 2: tc.w2} {
			if got := wallboxEinzel(zaehlerZeilen(t, d, wohnung)); !reflect.DeepEqual(got, want) {
				t.Errorf("%s, Wohnung %d: %v, want %v", tc.zuordnung, wohnung, got, want)
			}
		}
	}

	t.Run("Wechsel im Zeitraum: ein Monat genügt", func(t *testing.T) {
		d := zaehlerSichtDaten(func(monat string) store.WallboxZuordnung {
			switch monat {
			case "2027-03-01":
				return store.WallboxWohnung1
			case "2027-04-01":
				return store.WallboxJeWohnung
			}
			return store.WallboxGetrennt
		})
		for wohnung, want := range map[int64][]string{1: {wb1 + "*", wb2 + "*"}, 2: {wb2 + "*"}} {
			if got := wallboxEinzel(zaehlerZeilen(t, d, wohnung)); !reflect.DeepEqual(got, want) {
				t.Errorf("Wohnung %d: %v, want %v", wohnung, got, want)
			}
		}
	})
}

// TestBerechne_ZaehlerNachKaskade: a Zwischenzähler counts for the other
// apartment only if the Netzbezug reaches it before something that apartment
// pays, so it depends on the PV order and on "Strom weiterberechnen" (#704).
func TestBerechne_ZaehlerNachKaskade(t *testing.T) {
	// The first of a PV order gets the PV first and the Netzbezug last.
	reihenfolge := func(teile ...store.PVVerbraucher) store.PVReihenfolge {
		var s []string
		for _, v := range teile {
			s = append(s, string(v))
		}
		return store.PVReihenfolge(strings.Join(s, "|"))
	}
	wbZuerst := reihenfolge(store.PVWallboxen, store.PVWaermepumpe, store.PVWohnung2)
	wbZuletzt := reihenfolge(store.PVWohnung2, store.PVWaermepumpe, store.PVWallboxen)

	const (
		gesamt, w2, wp, wb = "strom_gesamt", "strom_wohnung2", "strom_waermepumpe", "strom_wallbox"
		wasser, wasserW2   = "wasser_gesamt", "wasser_wohnung2"
		warm, einspeisung  = "wasser_warmwasseraufbereitung", "strom_einspeisung"
		waerme1, waerme2   = "waerme_wohnung1", "waerme_wohnung2"
		wallbox1, wallbox2 = store.MeterKeyWallboxWohnung1, store.MeterKeyWallboxWohnung2
	)
	for _, tc := range []struct {
		name        string
		wohnung     int64
		reihenfolge store.PVReihenfolge
		strom, pv   bool
		zuordnung   store.WallboxZuordnung
		want        []string
	}{
		{"Wohnung 1, Strom weiterberechnet: alles, was vor ihrem Rest kommt", 1, wbZuerst, true, false, store.WallboxGetrennt,
			[]string{gesamt, w2, wp, wb, wasser, wasserW2, warm, waerme1 + "*", waerme2}},
		{"Wohnung 1 ohne Strom: Wallboxen nach der Wärmepumpe zählen nicht", 1, wbZuerst, false, false, store.WallboxGetrennt,
			[]string{gesamt, w2, wp, wasser, wasserW2, warm, waerme1 + "*", waerme2}},
		{"Wohnung 1 ohne Strom: nichts nach der Wärmepumpe", 1, wbZuletzt, false, false, store.WallboxGetrennt,
			[]string{gesamt, wp, wb, wasser, wasserW2, warm, waerme1 + "*", waerme2}},
		{"Wohnung 1 mit PV-Gutschrift", 1, wbZuerst, false, true, store.WallboxGetrennt,
			[]string{gesamt, w2, wp, wasser, wasserW2, warm, waerme1 + "*", waerme2, einspeisung}},
		{"Wohnung 2, Strom weiterberechnet", 2, wbZuerst, true, true, store.WallboxGetrennt,
			[]string{gesamt, w2 + "*", wp, wasserW2 + "*", warm, waerme1, waerme2 + "*"}},
		{"Wohnung 2 ohne Strom: ihr Zähler kommt vor der Wärmepumpe, nicht fett", 2, wbZuerst, false, false, store.WallboxGetrennt,
			[]string{gesamt, w2, wp, wasserW2 + "*", warm, waerme1, waerme2 + "*"}},
		{"Wohnung 2 ohne Strom: eigener Zähler nach der Wärmepumpe", 2, wbZuletzt, false, false, store.WallboxGetrennt,
			[]string{gesamt, wp, wb, wasserW2 + "*", warm, waerme1, waerme2 + "*"}},
		{"Wohnung 2 zahlt ihre Wallbox: Zwischenzähler dazu", 2, wbZuerst, false, false, store.WallboxJeWohnung,
			[]string{gesamt, w2, wp, wb, wasserW2 + "*", warm, waerme1, waerme2 + "*", wallbox2 + "*"}},
		{"Wohnung 1 zahlt beide Wallboxen", 1, wbZuletzt, false, false, store.WallboxWohnung1,
			[]string{gesamt, wp, wb, wasser, wasserW2, warm, waerme1 + "*", waerme2, wallbox1 + "*", wallbox2 + "*"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := zaehlerSichtDaten(func(string) store.WallboxZuordnung { return tc.zuordnung })
			d.Pruef.Haus.StromWeiterberechnen = tc.strom
			for _, m := range d.Fixkosten.Neueste() {
				m.Eingabe.PVReihenfolge, m.Eingabe.PVGutschriftW1 = tc.reihenfolge, tc.pv
			}
			d.Kosten = verbrauchskostenVon(d)
			got := zaehlerZeilen(t, d, tc.wohnung)
			slices.Sort(got)
			slices.Sort(tc.want)
			if !slices.Equal(got, tc.want) {
				t.Errorf("Zähler = %v, want %v", got, tc.want)
			}
		})
	}

	t.Run("interne Übersicht: alle Zähler", func(t *testing.T) {
		d := zaehlerSichtDaten(func(string) store.WallboxZuordnung { return store.WallboxGetrennt })
		d.Pruef.Apartments[1].Status = store.StatusEigennutzung
		if got := zaehlerZeilen(t, d, 2); len(got) != len(store.MeterDefs()) {
			t.Errorf("Zähler = %v, want all %d", got, len(store.MeterDefs()))
		}
	})
}
