package abrechnung

import (
	"slices"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
)

// The Zahlungsplan Nebenkostenabschlag (#706): what is to pay in the next
// twelve months, a Guthaben counted against them as whole months of 0 €. A new
// Abschlag may apply from one of them on (#707).

// ZahlungsplanVorgabe is what a Zahlungsplan is computed from.
type ZahlungsplanVorgabe struct {
	// Jahr is the settled year, Heute the day of printing.
	Jahr  int
	Heute time.Time
	// Guthaben is the Ergebnis of the Jahresabrechnung, 0 without one, Bisher
	// the monthly Abschlag paid so far (BisherigerAbschlag).
	Guthaben, Bisher float64
	// Auszug is the last month of the tenancy ("YYYY-MM-01"), "" while it runs.
	Auszug string
	// Neu is the new monthly Abschlag, 0 without one, Start the chosen month it
	// applies from ("YYYY-MM-01"), "" for the earliest.
	Neu   float64
	Start string
}

// PlanMonat is one month of the Zahlungsplan.
type PlanMonat struct {
	Monat  string
	Betrag float64
}

// Zahlungsplan is the plan and what it does with the Guthaben.
type Zahlungsplan struct {
	// Ausgezogen: the tenancy ended before the first month, so there are no
	// months and a Guthaben is paid out.
	Ausgezogen bool
	Monate     []PlanMonat
	// Start is the month from which Neu applies, Fruehester the first it can,
	// both "" without Neu.
	Start, Fruehester string
	// Verrechnet is the part of the Guthaben the months of 0 € use up, Rest the
	// part left for the next Abrechnung.
	Verrechnet, Rest float64
}

// BerechneZahlungsplan returns the twelve months from the one after Heute, fewer
// if the tenancy ends. Printed in January after Jahr, that January still counts.
// Months are 0 while the Guthaben covers a whole one, after the first paid month
// none is 0 again.
func BerechneZahlungsplan(v ZahlungsplanVorgabe) Zahlungsplan {
	erster := time.Date(v.Heute.Year(), v.Heute.Month()+1, 1, 0, 0, 0, 0, time.UTC)
	if v.Heute.Year() == v.Jahr+1 && v.Heute.Month() == time.January {
		erster = erster.AddDate(0, -1, 0)
	}
	p := Zahlungsplan{Rest: v.Guthaben}
	if v.Auszug != "" && v.Auszug < erster.Format("2006-01-02") {
		p.Ausgezogen = true
		return p
	}
	var monate []string
	for i := range 12 {
		monat := erster.AddDate(0, i, 0).Format("2006-01-02")
		if v.Auszug != "" && monat > v.Auszug {
			break
		}
		monate = append(monate, monat)
	}
	// The earliest start is after the months the Guthaben covers in full at Neu.
	var frueh, ab int
	if v.Neu > 0 {
		frueh = min(max(0, int(v.Guthaben/v.Neu)), len(monate)-1)
		ab = max(frueh, slices.Index(monate, v.Start))
		p.Start, p.Fruehester = monate[ab], monate[frueh]
	}
	deckt := true
	for i, monat := range monate {
		betrag := v.Bisher
		// At the earliest start the months before it count at Neu already, a
		// later one leaves them at the bisherige Abschlag.
		if v.Neu > 0 && (i >= ab || ab == frueh) {
			betrag = v.Neu
		}
		if deckt && betrag > 0 {
			if p.Rest >= betrag {
				p.Rest = calc.Round2(p.Rest - betrag)
				betrag = 0
			} else {
				deckt = false
			}
		}
		p.Monate = append(p.Monate, PlanMonat{Monat: monat, Betrag: betrag})
	}
	p.Verrechnet = calc.Round2(v.Guthaben - p.Rest)
	return p
}

// BisherigerAbschlag is the last Nebenkostenabschlag above 0 recorded in the
// Zeitraum, 0 without one.
func (ab *Jahresabrechnung) BisherigerAbschlag() float64 {
	for _, z := range slices.Backward(ab.Monatsverlauf.Zeilen) {
		if z.Abschlag > 0 {
			return z.Abschlag
		}
	}
	return 0
}
