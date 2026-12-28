// Package steuer builds the Steuerübersicht of a year (#578): the page model
// the /abrechnung page renders, with no HTTP and no database. The later parts
// (laufende Kosten, Sonderkosten, Hinweise) extend Uebersicht and Berechne;
// the rules of "vermietet", "Mietwohnung" and "Anteil" live here and nowhere
// else.
package steuer

import (
	"fmt"
	"sort"
	"time"

	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Vermietet is the one rule of "an Abrechnungsmonat is rented for an
// apartment": the Fixkosteneingabe has a Miete or a Nebenkostenabschlag
// greater than 0 stored for it. The apartment's status today does not count,
// nor does the way the value got there (form or CSV); a rent-free month with
// an Abschlag stays rented.
func Vermietet(e *store.FixkostenEingabeDetails, apartmentID int64) bool {
	return e.Miete[apartmentID] > 0 || e.Abschlag[apartmentID] > 0
}

// VermieteteWohnungen is the set of apartment ids rented in the month of e.
func VermieteteWohnungen(e *store.FixkostenEingabeDetails, apartments []store.Apartment) map[int64]bool {
	out := map[int64]bool{}
	for _, a := range apartments {
		if Vermietet(e, a.ID) {
			out[a.ID] = true
		}
	}
	return out
}

// Anteil is the share of the rented apartments in the whole house: their
// Wohnfläche divided by the total Wohnfläche (0 for a house without area).
// The Fixkosten use it per month with the apartments rented in that month,
// the Sonderkosten with the Mietwohnungen of the year (Uebersicht.Anteil).
func Anteil(apartments []store.Apartment, vermietet map[int64]bool) float64 {
	gesamt := Wohnflaeche(apartments, nil)
	if gesamt <= 0 {
		return 0
	}
	return Wohnflaeche(apartments, vermietet) / gesamt
}

// Wohnflaeche sums the area of the apartments in only (all if only is nil).
func Wohnflaeche(apartments []store.Apartment, only map[int64]bool) float64 {
	var sum float64
	for _, a := range apartments {
		if only == nil || only[a.ID] {
			sum += a.QM
		}
	}
	return sum
}

// Steuerjahr is the tax year of a Sonderkosten entry: the year of "bezahlt
// am" if set, else the year of the Abrechnungsmonat; ok is false for an entry
// without a valid date.
func Steuerjahr(s store.Sonderkosten) (jahr int, ok bool) {
	if s.BezahltAm != "" {
		if t, err := time.Parse("2006-01-02", s.BezahltAm); err == nil {
			return t.Year(), true
		}
	}
	return store.Abrechnungsmonat(s.Monat).Jahr()
}

// Jahre lists the years with a Fixkosteneingabe or a Sonderkosten entry (by
// Steuerjahr), newest first.
func Jahre(d abr.BerechnungsDaten) []int {
	seen := map[int]bool{}
	for _, e := range d.Pruef.Eingaben {
		if y, ok := store.Abrechnungsmonat(e.Monat).Jahr(); ok {
			seen[y] = true
		}
	}
	for _, s := range d.Sonderkosten {
		if y, ok := Steuerjahr(s); ok {
			seen[y] = true
		}
	}
	out := make([]int, 0, len(seen))
	for y := range seen {
		out = append(out, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(out)))
	return out
}

// Zeile is one rounded row of the Steuerübersicht.
type Zeile struct {
	Bezeichnung string
	Betrag      float64
}

// WohnungsMonate is the number of rented months of one apartment.
type WohnungsMonate struct {
	Wohnung store.Apartment
	Monate  int
}

// Kopf is the head of the page.
type Kopf struct {
	Anschrift string
	// WohnflaecheGesamt and WohnflaecheVermietet are in m2, the latter of
	// the Mietwohnungen of the year.
	WohnflaecheGesamt, WohnflaecheVermietet float64
	// Anteil is the share of the Mietwohnungen of the year (0 to 1).
	Anteil float64
	Monate []WohnungsMonate
}

// Einnahmen are the rows of the income block. Zeilen are rounded to the cent,
// Summe adds the rounded rows.
type Einnahmen struct {
	Kaltmiete, Abschlaege, Einmalzahlungen []Zeile
	Summe                                  float64
}

// Uebersicht is the page model of the Steuerübersicht of one year.
type Uebersicht struct {
	Jahr int
	Kopf Kopf
	// Mietwohnungen are the apartments with at least one rented month in the
	// year; without any, the apartments rented today (KeineMiete is set).
	Mietwohnungen []store.Apartment
	// KeineMiete is true if no apartment has a rented month in the year: the
	// page warns that costs are deductible only if renting was intended.
	KeineMiete bool
	// Hinweis replaces the numbers when there is nothing to show (no
	// Mietwohnung and no Einmalzahlung, or a Wohnfläche 0).
	Hinweis   string
	Einnahmen Einnahmen
	// Reparaturen are the Sonderkosten entries that are not umlegbar, one row
	// each (#597); the umlegbare ones are single rows of Umgelegt.
	Reparaturen ReparaturBlock
	// Umgelegt and NichtUmgelegt are the laufende Kosten of the rented
	// months, by "In der Abrechnung" and an amount for the Mietwohnungen.
	Umgelegt, NichtUmgelegt KostenBlock
	// AbziehbarGesamt adds the rounded Summe of Reparaturen, Umgelegt and
	// NichtUmgelegt. There is no row "Einnahmen minus Kosten".
	AbziehbarGesamt float64
	// NichtBeruecksichtigt lists what is left out and why (#596; Sonderkosten
	// and more follow).
	NichtBeruecksichtigt []NichtBeruecksichtigt
	// OhneMiete lists the months without Miete and Abschlag of the apartments
	// rented today or in the year, from "Mieter:innen seit". Ungewiss marks
	// those the app cannot call overdue.
	OhneMiete []MonatsHinweis
	// VorMieterSeit lists the months with Miete or Abschlag before "Mieter:innen
	// seit" (can come from the Vorbelegung when a month is entered late).
	VorMieterSeit []MonatsHinweis
	// OhneEingabe lists the past months without a Fixkosteneingabe in which a
	// Mietwohnung should be rented: they are in no sum.
	OhneEingabe []string
}

// MonatsHinweis names the months of one apartment a hint is about.
type MonatsHinweis struct {
	Wohnung string
	Monate  []string
	// Seit is the label of "Mieter:innen seit" (VorMieterSeit only).
	Seit string
	// Ungewiss says that the app cannot know whether the apartment should have
	// been let: it is not today, or today's tenancy starts after the year
	// (OhneMiete only).
	Ungewiss bool
}

// FesteHinweise are shown below every Steuerübersicht.
var FesteHinweise = []string{
	"Der Verbrauch ist aus den Zählerständen errechnet.",
	"Nicht enthalten sind Abschreibung, Schuldzinsen, Finanzierungskosten und Verwaltungskosten.",
	"Reparaturen stehen voll im Zahlungsjahr. Verteilung, Abschreibung und Zuschüsse sind nicht berücksichtigt: Geförderte Rechnungen auf \"Nicht abziehbar\" setzen und selbst rechnen.",
	"Die Übersicht ist keine Steuerberatung.",
	"Die Übersicht ist eine Arbeitshilfe zum Abtippen, kein ausgefülltes Formular.",
}

// monatshinweise fills OhneMiete and VorMieterSeit from the Eingaben of the
// year (sorted by month): for every apartment with the status Vermietung today or
// rented in the year.
func (u *Uebersicht) monatshinweise(apartments []store.Apartment, eingaben []*store.FixkostenEingabeDetails, vermieteteMonate map[int64]map[string]bool) {
	for _, a := range apartments {
		warVermietet := len(vermieteteMonate[a.ID]) > 0
		if !a.Vermietet() && !warVermietet {
			continue
		}
		// "Mieter:innen seit" after the year belongs to later tenants and says
		// nothing about the rent of this year.
		seit := a.MieterSeit
		spaeter := warVermietet && seit > fmt.Sprintf("%d-12-01", u.Jahr)
		if spaeter {
			seit = ""
		}
		var ohne, vor []string
		for _, e := range eingaben {
			vermietet := Vermietet(e, a.ID)
			vorher := seit != "" && e.Monat < seit
			switch {
			case vorher && vermietet:
				vor = append(vor, store.MonatLabel(e.Monat))
			case !vorher && !vermietet:
				ohne = append(ohne, store.MonatLabel(e.Monat))
			}
		}
		if len(ohne) > 0 {
			u.OhneMiete = append(u.OhneMiete, MonatsHinweis{Wohnung: a.Name, Monate: ohne, Ungewiss: spaeter || !a.Vermietet()})
		}
		if len(vor) > 0 {
			u.VorMieterSeit = append(u.VorMieterSeit, MonatsHinweis{Wohnung: a.Name, Monate: vor, Seit: store.MonatLabel(seit)})
		}
	}
}

// fehlendeMonate fills OhneEingabe: the months of the year before the month of
// heute without a Fixkosteneingabe, from the earliest "Mieter:innen seit" of the
// apartments rented in the year or today. Rent before it belongs to an earlier
// tenancy and lifts that limit. As in the Abrechnung no Eingabe is needed
// before the month after the first Ablesung ever.
func (u *Uebersicht) fehlendeMonate(d abr.Daten, vermietet map[int64]map[string]bool, heute time.Time) {
	if len(d.Periods) == 0 {
		return
	}
	_, erste, err := abr.Erfassungsbeginn(d.Periods[0])
	if err != nil {
		return // the Pruefung of the Abrechnung reports it
	}
	beginn := abr.FixkostenBeginn(erste, erste).Format("2006-01-02")
	ab := ""
	// The same apartments as in monatshinweise.
	for _, a := range d.Apartments {
		if !a.Vermietet() && len(vermietet[a.ID]) == 0 {
			continue
		}
		seit := a.MieterSeit
		for monat := range vermietet[a.ID] {
			if monat < a.MieterSeit {
				seit = ""
			}
		}
		if s := max(seit, beginn); ab == "" || s < ab {
			ab = s
		}
	}
	if ab == "" {
		return
	}
	erfasst := map[string]bool{}
	for _, e := range d.Eingaben {
		erfasst[e.Monat] = true
	}
	bis := heute.Format("2006-01") + "-01"
	for m := time.January; m <= time.December; m++ {
		key := time.Date(u.Jahr, m, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		if key >= ab && key < bis && !erfasst[key] {
			u.OhneEingabe = append(u.OhneEingabe, store.MonatLabel(key))
		}
	}
}

// Hinweise shown instead of numbers.
const (
	HinweisNichtsVermietet = "Keine Mietwohnung und keine Einmalzahlung in diesem Jahr: Es gibt nichts zu zeigen."
	HinweisWohnflaeche0    = "Eine Wohnfläche ist 0: Ohne Wohnflächen lässt sich kein Anteil rechnen. Bitte in den Stammdaten die Wohnflächen eintragen."
)

// MonatsAnteil is the Anteil of the month of e: the apartments rented in that
// month by their Wohnfläche.
func MonatsAnteil(e *store.FixkostenEingabeDetails, apartments []store.Apartment) float64 {
	return Anteil(apartments, VermieteteWohnungen(e, apartments))
}

// Berechne builds the Uebersicht of year from the loaded data.
func Berechne(d abr.BerechnungsDaten, jahr int, heute time.Time) Uebersicht {
	apartments := d.Pruef.Apartments
	u := Uebersicht{Jahr: jahr}

	monate := map[int64]int{}
	vermieteteMonate := map[int64]map[string]bool{}
	var eingaben []*store.FixkostenEingabeDetails
	for _, e := range d.Pruef.Eingaben {
		if y, ok := store.Abrechnungsmonat(e.Monat).Jahr(); !ok || y != jahr {
			continue
		}
		eingaben = append(eingaben, e)
	}
	sort.Slice(eingaben, func(i, j int) bool { return eingaben[i].Monat < eingaben[j].Monat })
	for _, e := range eingaben {
		for id := range VermieteteWohnungen(e, apartments) {
			monate[id]++
			if vermieteteMonate[id] == nil {
				vermieteteMonate[id] = map[string]bool{}
			}
			vermieteteMonate[id][e.Monat] = true
		}
	}

	mieten := map[int64]bool{}
	for _, a := range apartments {
		if monate[a.ID] > 0 {
			mieten[a.ID] = true
			u.Mietwohnungen = append(u.Mietwohnungen, a)
		}
	}
	if len(mieten) == 0 {
		for _, a := range apartments {
			if a.Vermietet() {
				mieten[a.ID] = true
				u.Mietwohnungen = append(u.Mietwohnungen, a)
			}
		}
		u.KeineMiete = len(mieten) > 0
	}

	u.Kopf = Kopf{
		Anschrift:            d.Pruef.Haus.ObjektAnschrift,
		WohnflaecheGesamt:    Wohnflaeche(apartments, nil),
		WohnflaecheVermietet: Wohnflaeche(apartments, mieten),
		Anteil:               Anteil(apartments, mieten),
	}
	for _, a := range apartments {
		u.Kopf.Monate = append(u.Kopf.Monate, WohnungsMonate{Wohnung: a, Monate: monate[a.ID]})
	}

	u.Einnahmen = einnahmen(eingaben, apartments)
	u.monatshinweise(apartments, eingaben, vermieteteMonate)
	u.fehlendeMonate(d.Pruef, vermieteteMonate, heute)

	if !hatWohnflaeche0(apartments) {
		u.laufendeKosten(d, eingaben, vermieteteMonate)
		u.wallboxOhneZuordnung(d, vermieteteMonate)
		u.sonderkosten(d)
		u.Umgelegt.addiere()
		u.AbziehbarGesamt = calc.Round2(calc.Round2(u.Reparaturen.Summe+u.Umgelegt.Summe) + u.NichtUmgelegt.Summe)
	}

	switch {
	case hatWohnflaeche0(apartments):
		u.Hinweis = HinweisWohnflaeche0
	case len(u.Mietwohnungen) == 0 && len(u.Einnahmen.Einmalzahlungen) == 0:
		u.Hinweis = HinweisNichtsVermietet
	}
	return u
}

func hatWohnflaeche0(apartments []store.Apartment) bool {
	for _, a := range apartments {
		if a.QM <= 0 {
			return true
		}
	}
	return false
}

// einnahmen sums Kaltmiete and Abschläge of the rented months per apartment
// and lists every stored Einmalzahlung of the year (raw values, not
// store.WirksameEinmalzahlung: the status today does not matter).
func einnahmen(eingaben []*store.FixkostenEingabeDetails, apartments []store.Apartment) Einnahmen {
	var out Einnahmen
	for _, a := range apartments {
		var miete, abschlag float64
		var gezahlt bool
		for _, e := range eingaben {
			if !Vermietet(e, a.ID) {
				continue
			}
			gezahlt = true
			miete += e.Miete[a.ID]
			abschlag += e.Abschlag[a.ID]
		}
		if !gezahlt {
			continue
		}
		out.Kaltmiete = append(out.Kaltmiete, Zeile{"Kaltmiete " + a.Name, calc.Round2(miete)})
		out.Abschlaege = append(out.Abschlaege, Zeile{"Nebenkostenabschläge " + a.Name, calc.Round2(abschlag)})
	}
	for _, e := range eingaben {
		for _, a := range apartments {
			if v, ok := e.Einmalzahlung[a.ID]; ok && calc.Round2(v) != 0 {
				out.Einmalzahlungen = append(out.Einmalzahlungen, Zeile{
					"Einmalzahlung " + store.MonatLabel(e.Monat) + " " + a.Name, calc.Round2(v)})
			}
		}
	}
	for _, z := range append(append(append([]Zeile{}, out.Kaltmiete...), out.Abschlaege...), out.Einmalzahlungen...) {
		out.Summe = calc.Round2(out.Summe + z.Betrag)
	}
	return out
}
