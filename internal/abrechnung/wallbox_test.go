package abrechnung

import (
	"reflect"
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
	berechne := func(t *testing.T, d BerechnungsDaten) *Jahresabrechnung {
		t.Helper()
		// store.Meters lists the optional Einzelzähler too, after the required ones.
		d.Meters = append(append([]store.Meter{}, einzelzaehlerMeters...), meterDefs(store.OptionalMeterKeys...)...)
		erg, err := Berechne(d, 2027, GanzesJahr, 2)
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
		ab := berechne(t, d)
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
		// Wohnung 2 is settled: its Einzelzähler is the own one.
		for i, s := range ab.Zaehlerstaende.Spalten {
			if want := s.Zaehler == "Wallbox Whg 2"; s.Eigen != want {
				t.Errorf("Spalte %d %s: Eigen = %v, want %v", i, s.Zaehler, s.Eigen, want)
			}
		}
	})

	t.Run("fehlender Stand wird als fehlend markiert, nicht als 0", func(t *testing.T) {
		d := wallboxDaten(store.StatusEigennutzung, store.StatusVermietet, false, false)
		delete(d.Pruef.Periods[2].Readings, store.MeterKeyWallboxWohnung2) // Dezember 2026, the Ausgangsstand of 2027
		ab := berechne(t, d)
		if got := spaltenNamen(ab.Zaehlerstaende); !reflect.DeepEqual(got, []string{"Strom gesamt", "Wallboxen", "Wallbox Whg 2", "Wasser gesamt"}) {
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
		ab := berechne(t, d)
		if got := spaltenNamen(ab.Zaehlerstaende); !reflect.DeepEqual(got, []string{"Strom gesamt", "Wallboxen", "Wasser gesamt"}) {
			t.Errorf("Spalten = %v, want without Einzelzähler", got)
		}
		if len(ab.Verbrauch) != len(einzelzaehlerMeters) {
			t.Errorf("Verbrauchsübersicht hat %d Zeilen, want %d", len(ab.Verbrauch), len(einzelzaehlerMeters))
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
