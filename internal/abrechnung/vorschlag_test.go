package abrechnung

import (
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

func TestQuellmonat(t *testing.T) {
	// Einzug in April: January and February take December, March November.
	for _, tc := range []struct {
		monat, erster, quelle time.Month
		herkunft              string
	}{
		{time.January, time.April, time.December, HerkunftErsatz},
		{time.February, time.April, time.December, HerkunftErsatz},
		{time.March, time.April, time.November, HerkunftErsatz},
		{time.April, time.April, time.April, HerkunftEigen},
		{time.May, time.June, time.September, HerkunftErsatz},
		{time.July, time.September, time.August, HerkunftVorEinzug},
		{time.March, time.December, time.November, HerkunftVorEinzug},
		{time.September, time.October, time.September, HerkunftVorEinzug},
	} {
		q, h := quellmonat(tc.monat, tc.erster)
		if q != tc.quelle || h != tc.herkunft {
			t.Errorf("quellmonat(%v, %v) = %v %q, want %v %q", tc.monat, tc.erster, q, h, tc.quelle, tc.herkunft)
		}
	}
}

// uebertragDaten: Wohnung 2 costs 100 per month in Fixkosten, no consumption
// costs, first Ablesung in October 2026, data up to December 2027.
func TestAbschlagsvorschlag(t *testing.T) {
	for _, tc := range []struct {
		name      string
		abschlag  float64
		mieterin  string
		start     string
		nullMonat bool
	}{
		// 14 months of -10 since November 2026.
		{name: "Nachzahlung", abschlag: 90, start: "2028-01-01"},
		// 14 months of +30 = 420: four months are covered, May is not.
		{name: "Guthaben", abschlag: 130, start: "2028-05-01", nullMonat: true},
		// From the Einzug on: 9 months of +30 = 270, two months covered.
		{name: "Einzug im April", abschlag: 130, mieterin: "2027-04-01", start: "2028-03-01", nullMonat: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := uebertragDaten(monat(2026, time.October), monat(2026, time.November), nil, nil)
			for _, e := range d.Pruef.Eingaben {
				e.Abschlag[2] = tc.abschlag
			}
			d.Pruef.Apartments[1].MieterSeit = tc.mieterin

			v := Abschlagsvorschlag(d, 2, 2027, 2028)
			if v == nil || len(v.Gruende) > 0 {
				t.Fatalf("no Vorschlag: %+v", v)
			}
			if v.Betrag != 100 || v.Jahressumme != 1200 || len(v.Monate) != 12 {
				t.Errorf("Betrag %v, Jahressumme %v, %d Monate, want 100, 1200, 12", v.Betrag, v.Jahressumme, len(v.Monate))
			}
			if v.Start != tc.start || v.NullMonate != tc.nullMonat {
				t.Errorf("Start %q NullMonate %v, want %q %v", v.Start, v.NullMonate, tc.start, tc.nullMonat)
			}
		})
	}
}

// The prices, Fixkosten and Personenzahl of January of the following year
// count for all twelve months.
func TestAbschlagsvorschlagPreisstand(t *testing.T) {
	d := uebertragDaten(monat(2026, time.October), monat(2026, time.November), nil, nil)
	januar := *d.Pruef.Eingaben[len(d.Pruef.Eingaben)-1]
	januar.ID, januar.Monat = 99, "2028-01-01"
	januar.Werte = map[int64]store.FixkostenPositionWert{1: {Logik: store.LogikWohnung2, Typ: store.TypMonatlich, Wert: 110.5}}
	d.Pruef.Eingaben = append(d.Pruef.Eingaben, &januar)
	d.Fixkosten = calc.NewFixkostenreihe(calc.FixkostenDaten{Eingaben: d.Pruef.Eingaben, Kostenpositionen: d.Kostenpositionen, Apartments: d.Pruef.Apartments})

	v := Abschlagsvorschlag(d, 2, 2027, 2028)
	if v == nil || v.Preisstand != "2028-01-01" || v.Betrag != 111 {
		t.Fatalf("got %+v, want Preisstand 2028-01-01 and Betrag 111 (110,50 rounded up)", v)
	}
}

// Einzug in December: March to November come from before it, and the
// Personenzahl of those months says which way the Betrag is off.
func TestAbschlagsvorschlagHinweise(t *testing.T) {
	for name, tc := range map[string]struct {
		mieterSeit string
		damals     float64
		want       string
	}{
		"own and replacement months only": {"2027-04-01", 0, ""},
		"empty":                           {"2027-12-01", 0, "stand damals leer"},
		"fewer persons":                   {"2027-12-01", 0.5, "kann zu niedrig"},
		"more persons":                    {"2027-12-01", 3, "kann zu hoch"},
		"same persons":                    {"2027-12-01", 1, "Kein Ersatzmonat seit dem Einzug für März"},
	} {
		d := uebertragDaten(monat(2026, time.October), monat(2026, time.November), nil, nil)
		d.Pruef.Apartments[1].MieterSeit = tc.mieterSeit
		for _, e := range d.Pruef.Eingaben {
			if e.Monat < "2027-12-01" {
				e.Personen = map[int64]float64{1: 2, 2: tc.damals}
			}
		}
		v := Abschlagsvorschlag(d, 2, 2027, 2028)
		if v == nil || len(v.Gruende) > 0 {
			t.Fatalf("%s: no Vorschlag: %+v", name, v)
		}
		got := strings.Join(v.Hinweise, " ")
		if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
			t.Errorf("%s: Hinweise %q, want %q", name, got, tc.want)
		}
		if name == "same persons" && len(v.Hinweise) != 1 {
			t.Errorf("%s: Hinweise %q, want only the first", name, got)
		}
	}
}

func TestAbschlagsvorschlagOhneZahl(t *testing.T) {
	daten := func(mieterSeit string, ohne map[string]bool) BerechnungsDaten {
		d := uebertragDaten(monat(2026, time.October), monat(2026, time.November), ohne, nil)
		d.Pruef.Apartments[1].MieterSeit = mieterSeit
		return d
	}
	neu := uebertragDaten(monat(2027, time.September), monat(2027, time.October), nil, nil)
	v := Abschlagsvorschlag(neu, 2, 2027, 2028)
	// August is no source then: September stands in (#698), and it has no
	// consumption yet.
	for _, want := range []string{"Kein gemessener Verbrauch: September 2027"} {
		if v == nil || !strings.Contains(strings.Join(v.Gruende, ";"), want) {
			t.Errorf("recording since September: got %+v, want Grund %q", v, want)
		}
	}
	if v := Abschlagsvorschlag(daten("", nil), 1, 2027, 2028); v != nil {
		t.Errorf("Eigennutzung: got %+v, want nil", v)
	}
	if v := Abschlagsvorschlag(daten("", nil), 2, 2026, 2028); v != nil {
		t.Errorf("not the last closed year: got %+v, want nil", v)
	}
	if v := Abschlagsvorschlag(daten("", nil), 2, 2027, 2027); v != nil {
		t.Errorf("year still running: got %+v, want nil", v)
	}
	for name, tc := range map[string]struct {
		d    BerechnungsDaten
		want string
	}{
		"missing Ablesung":  {daten("", map[string]bool{"2027-06-01": true}), "Ablesung fehlt: Juni 2027"},
		"Einzug after year": {daten("2028-03-01", nil), "nach dem Jahr 2027"},
		// August would hold the consumption of July and August.
		"gap before a source": {daten("2027-09-01", map[string]bool{"2027-07-01": true}), "Ablesung fehlt: Juli 2027"},
	} {
		v := Abschlagsvorschlag(tc.d, 2, 2027, 2028)
		if v == nil || v.Betrag != 0 || !strings.Contains(strings.Join(v.Gruende, ";"), tc.want) {
			t.Errorf("%s: got %+v, want Grund %q", name, v, tc.want)
		}
	}
}
