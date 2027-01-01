package abrechnung

import (
	"slices"
	"testing"
	"time"
)

func TestBerechneZahlungsplan(t *testing.T) {
	// alle is n months of betrag.
	alle := func(n int, betrag float64) []float64 { return slices.Repeat([]float64{betrag}, n) }
	januar := time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name             string
		guthaben, bisher float64
		// neu and start are the choice of a new Abschlag (#707), wantStart and
		// fruehester the months it may apply from.
		neu                   float64
		start                 string
		wantStart, fruehester string
		heute                 time.Time
		auszug                string
		ausgezogen            bool
		erster, letzter       string
		betraege              []float64
		verrechnet, rest      float64
	}{
		{name: "Beispiel der Spec", guthaben: 450, bisher: 300, heute: januar,
			erster: "2027-01-01", letzter: "2027-12-01",
			betraege: append(alle(1, 0), alle(11, 300)...), verrechnet: 300, rest: 150},
		{name: "ganze Monate, kein Rest", guthaben: 600.30, bisher: 200.10, heute: januar,
			erster: "2027-01-01", letzter: "2027-12-01",
			betraege: append(alle(3, 0), alle(9, 200.10)...), verrechnet: 600.30, rest: 0},
		{name: "Druck am 31.12.", guthaben: 300, bisher: 300, heute: time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC),
			erster: "2027-01-01", letzter: "2027-12-01",
			betraege: append(alle(1, 0), alle(11, 300)...), verrechnet: 300},
		{name: "später Druck", guthaben: 300, bisher: 300, heute: time.Date(2027, time.March, 1, 0, 0, 0, 0, time.UTC),
			erster: "2027-04-01", letzter: "2028-03-01",
			betraege: append(alle(1, 0), alle(11, 300)...), verrechnet: 300},
		{name: "Januar ein Jahr zu spät", guthaben: 300, bisher: 300, heute: time.Date(2028, time.January, 10, 0, 0, 0, 0, time.UTC),
			erster: "2028-02-01", letzter: "2029-01-01",
			betraege: append(alle(1, 0), alle(11, 300)...), verrechnet: 300},
		{name: "über zwölf Monate", guthaben: 5000, bisher: 300, heute: januar,
			erster: "2027-01-01", letzter: "2027-12-01",
			betraege: alle(12, 0), verrechnet: 3600, rest: 1400},
		{name: "deckt keinen Monat", guthaben: 299.99, bisher: 300, heute: januar,
			erster: "2027-01-01", letzter: "2027-12-01",
			betraege: alle(12, 300), rest: 299.99},
		{name: "Nachzahlung oder ausgeglichen", bisher: 300, heute: januar,
			erster: "2027-01-01", letzter: "2027-12-01", betraege: alle(12, 300)},
		{name: "ohne bisherigen Abschlag", guthaben: 450, heute: januar,
			erster: "2027-01-01", letzter: "2027-12-01", betraege: alle(12, 0), rest: 450},
		{name: "Auszug vor dem ersten Monat", guthaben: 450, bisher: 300, heute: januar,
			auszug: "2026-12-01", ausgezogen: true, rest: 450},
		{name: "Auszug im ersten Monat", guthaben: 450, bisher: 300, heute: januar,
			auszug: "2027-01-01", erster: "2027-01-01", letzter: "2027-01-01",
			betraege: alle(1, 0), verrechnet: 300, rest: 150},
		{name: "späterer Auszug", guthaben: 450, bisher: 300, heute: januar,
			auszug: "2027-03-01", erster: "2027-01-01", letzter: "2027-03-01",
			betraege: []float64{0, 300, 300}, verrechnet: 300, rest: 150},
		{name: "neuer Betrag, frühester Start", guthaben: 450, bisher: 300, neu: 200, heute: januar,
			wantStart: "2027-03-01", fruehester: "2027-03-01", erster: "2027-01-01", letzter: "2027-12-01",
			betraege: append(alle(2, 0), alle(10, 200)...), verrechnet: 400, rest: 50},
		{name: "neuer Betrag, späterer Start", guthaben: 450, bisher: 300, neu: 200, start: "2027-04-01", heute: januar,
			wantStart: "2027-04-01", fruehester: "2027-03-01", erster: "2027-01-01", letzter: "2027-12-01",
			betraege: append([]float64{0, 300, 300}, alle(9, 200)...), verrechnet: 300, rest: 150},
		{name: "zu früher Start", guthaben: 450, bisher: 300, neu: 200, start: "2027-01-01", heute: januar,
			wantStart: "2027-03-01", fruehester: "2027-03-01", erster: "2027-01-01", letzter: "2027-12-01",
			betraege: append(alle(2, 0), alle(10, 200)...), verrechnet: 400, rest: 50},
		{name: "neuer Betrag, Guthaben über zwölf Monate", guthaben: 5000, bisher: 300, neu: 200, heute: januar,
			wantStart: "2027-12-01", fruehester: "2027-12-01", erster: "2027-01-01", letzter: "2027-12-01",
			betraege: alle(12, 0), verrechnet: 2400, rest: 2600},
		{name: "neuer Betrag ohne Guthaben, später Start", bisher: 300, neu: 200, start: "2027-03-01", heute: januar,
			wantStart: "2027-03-01", fruehester: "2027-01-01", erster: "2027-01-01", letzter: "2027-12-01",
			betraege: append(alle(2, 300), alle(10, 200)...)},
		{name: "neuer Betrag ohne bisherigen Abschlag", guthaben: 450, neu: 200, start: "2027-04-01", heute: januar,
			wantStart: "2027-04-01", fruehester: "2027-03-01", erster: "2027-01-01", letzter: "2027-12-01",
			betraege: append(alle(5, 0), alle(7, 200)...), verrechnet: 400, rest: 50},
		{name: "neuer Betrag bis zum Auszug", guthaben: 1000, bisher: 300, neu: 200, auszug: "2027-03-01", heute: januar,
			wantStart: "2027-03-01", fruehester: "2027-03-01", erster: "2027-01-01", letzter: "2027-03-01",
			betraege: alle(3, 0), verrechnet: 600, rest: 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := BerechneZahlungsplan(ZahlungsplanVorgabe{
				Jahr: 2026, Heute: tc.heute, Guthaben: tc.guthaben, Bisher: tc.bisher, Auszug: tc.auszug,
				Neu: tc.neu, Start: tc.start,
			})
			var betraege []float64
			var erster, letzter string
			for _, m := range p.Monate {
				betraege = append(betraege, m.Betrag)
				if erster == "" {
					erster = m.Monat
				}
				letzter = m.Monat
			}
			if !slices.Equal(betraege, tc.betraege) || erster != tc.erster || letzter != tc.letzter {
				t.Errorf("%v from %q to %q, want %v from %q to %q", betraege, erster, letzter, tc.betraege, tc.erster, tc.letzter)
			}
			if p.Start != tc.wantStart || p.Fruehester != tc.fruehester {
				t.Errorf("Start %q, frühestens %q, want %q, %q", p.Start, p.Fruehester, tc.wantStart, tc.fruehester)
			}
			if p.Verrechnet != tc.verrechnet || p.Rest != tc.rest || p.Ausgezogen != tc.ausgezogen {
				t.Errorf("verrechnet %v, Rest %v, ausgezogen %v, want %v, %v, %v", p.Verrechnet, p.Rest, p.Ausgezogen, tc.verrechnet, tc.rest, tc.ausgezogen)
			}
		})
	}
}
