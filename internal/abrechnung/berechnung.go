package abrechnung

// Berechnung of the Jahresabrechnung, Übertrag Vorjahre and Monatsverlauf.

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// GemessenerVerbrauch is the small grey text under the consumption rows
// Wasser, Strom and Wallbox, in the place of the Verteilerschlüssel.
const GemessenerVerbrauch = "Gemessener Verbrauch"

// Zeile is one line of the cost overview: a position (or a block
// of consecutive months of it with the same Verteilerschlüssel) with the
// whole-house cost and the share of the settled apartment.
type Zeile struct {
	Position string
	// Von/Bis are the first and last Abrechnungsmonat of the block
	// ("YYYY-MM-01").
	Von, Bis string
	// Schluessel is the Verteilerschlüssel as text, e.g. "Je Wohneinheit".
	Schluessel string
	// Gesamt is the whole-house cost, the sum of the months' values rounded
	// to the cent. Betrag is the apartment's share, the sum of the months'
	// shares each rounded to the cent (same convention as the Dashboard, so
	// Abrechnung, Saldo and Dashboard agree to the cent). Prozent is the
	// effective share Betrag/Gesamt - it can differ by a few cents from
	// "Gesamt times the Schlüssel" because of that rounding.
	Gesamt, Betrag, Prozent float64
	// VerbrauchM3 is the apartment's measured water consumption, only set
	// for Wasser (0 when there is none). Wasser has no Prozent.
	VerbrauchM3 float64
	// Geteilt is true if the position has several lines because its
	// Verteilerschlüssel changed during the period.
	Geteilt bool
}

// SonderkostenEintrag is one row of the Sonderkosten-Anlage: an umlegbar entry
// with a share above 0 for the settled apartment. Art and Objekt are the
// stored keys, the page turns them into labels. Anteil is the apartment's
// share, rounded like the one in the Betriebskosten.
type SonderkostenEintrag struct {
	Monat, Betreff, Art, Firma, Rechnungsnummer, Objekt string
	Rechnungsbetrag                                     float64
	Schluessel                                          string
	Anteil                                              float64
}

// sonderkostenAnlage returns the Zeile and the Anlage rows of the entries that
// count for the settled apartment: the list of calc.SonderkostenMonate
// (umlegbar, berechenbar, share above 0) already cut to the range.
func sonderkostenAnlage(sonderkosten []calc.MonatsSonderkosten) (*Zeile, []SonderkostenEintrag) {
	var rows []SonderkostenEintrag
	z := Zeile{Position: "Sonderkosten", Schluessel: "Nach Eintrag"}
	for _, sk := range sonderkosten {
		e := sk.Eintrag
		rows = append(rows, SonderkostenEintrag{
			Monat: e.Monat, Betreff: e.Betreff, Art: e.Art, Firma: e.Firma, Rechnungsnummer: e.Rechnungsnummer,
			Objekt: e.Objekt, Rechnungsbetrag: e.Betrag, Schluessel: calc.LogikLabels[sk.Logik], Anteil: sk.Betrag,
		})
		z.Gesamt += e.Betrag
		z.Betrag += sk.Betrag
	}
	if len(rows) == 0 {
		return nil, nil
	}
	z.Gesamt, z.Betrag = calc.Round2(z.Gesamt), calc.Round2(z.Betrag)
	z.Prozent = prozent(z.Betrag, z.Gesamt)
	return &z, rows
}

// Strom is the household electricity of the settled apartment (#280), passed
// on by agreement when rented (not a Betriebskostenart).
type Strom struct {
	// Position is the text of the block on the page.
	Position             string
	VerbrauchKWh, Kosten float64
}

// Wallbox is the Wallbox cost of the settled apartment (#228): its share of
// the Zwischenzähler "Wallboxen", a block of its own next to the Strom block.
type Wallbox struct {
	Position             string
	VerbrauchKWh, Kosten float64
}

// PVGutschrift is the credit of the PV system for Wohnung 1 (#228).
type PVGutschrift struct {
	Betrag float64
}

// VerbrauchZeile is one meter in the Anhang: the Zählerstand at
// the start and the end of the period and the consumption in between.
type VerbrauchZeile struct {
	Zaehler, Einheit        string
	Beginn, Ende, Verbrauch float64
	// BeginnFehlt/EndeFehlt are true for an optional Einzelzähler without a
	// reading at that end ("nicht erfasst", shown as "-"); the consumption is
	// then not calculable and shown as "-" too.
	BeginnFehlt, EndeFehlt bool
	// Eigen is true for a meter that assigns own costs to the settled
	// apartment, shown in bold.
	Eigen bool
}

// ZaehlerSpalte is one meter column of the Zählerstände table.
type ZaehlerSpalte struct {
	Zaehler, Einheit string
	// Eigen is like VerbrauchZeile.Eigen.
	Eigen bool
}

// ZaehlerstandZeile is one Ablesung of the Zählerstände table.
type ZaehlerstandZeile struct {
	// Ablesedatum is the reading date ("YYYY-MM-DD"), Monat the
	// Abrechnungsmonat ("YYYY-MM-01") the Ablesung is assigned to.
	Ablesedatum, Monat string
	// Ausgangsstand is true for the first row, the start of the period.
	Ausgangsstand bool
	// Staende are the Zählerstände in the order of the columns.
	Staende []Zaehlerstand
}

// Zaehlerstand is one Zählerstand of a row, Eigen like its column.
type Zaehlerstand struct {
	Wert  float64
	Eigen bool
	// Fehlt is true for an optional Einzelzähler without a reading in this
	// Ablesung, shown as "-".
	Fehlt bool
}

// Zaehlerstaende is the Zählerstände table of the Anhang.
type Zaehlerstaende struct {
	Spalten []ZaehlerSpalte
	Zeilen  []ZaehlerstandZeile
}

// Bezugsgroesse is one row of the Bezugsgrößen table: the
// reference value of a Verteilerschlüssel per apartment and in total.
type Bezugsgroesse struct {
	Schluessel     string
	W1, W2, Gesamt float64
}

// HeizungMonat is one Abrechnungsmonat of the heating table in
// the Anhang.
type HeizungMonat struct {
	Monat string
	// WPStromKWh is the heat pump electricity of the whole house, Waerme*
	// the heat meter consumption per apartment (MWh), Anteil the settled
	// apartment's heating cost of the month.
	WPStromKWh, WaermeW1MWh, WaermeW2MWh, Anteil float64
}

// PersonenMonat is the occupant count of one month from its Fixkosteneingabe.
// A nil map means there is no Eingabe that month (e.g. in the month of the
// first Ablesung).
type PersonenMonat struct {
	Monat     string
	Fixkosten map[int64]float64
}

// MonatZeile is one Abrechnungsmonat of the Monatsverlauf (Anlage
// 4): the month's costs of the settled apartment against its
// Nebenkostenabschlag, and the balance accumulated up to and including the
// month. All values are rounded to the cent.
type MonatZeile struct {
	Monat string
	// Fixkosten are the umlagefähige Kostenpositionen, Verbrauch is
	// Heizung plus Wasser and, if passed on, the electricity of Wohnung 2.
	Fixkosten, Verbrauch, Abschlag float64
	// Gutschrift is the PV-Gutschrift of the month (#228), 0 if it is not
	// part of this Abrechnung.
	Gutschrift float64
	// Einmalzahlung is the one-off payment of the month, counted in the
	// balance like an Abschlag.
	Einmalzahlung float64
	// Saldo is the running balance (Abschlag plus Einmalzahlung plus Gutschrift minus costs)
	// from the first month of the period; positive Guthaben, negative
	// Nachzahlung.
	Saldo float64
}

// Monatsverlauf is the Monatsverlauf with its sum row.
type Monatsverlauf struct {
	Zeilen []MonatZeile
	// Uebertrag is the balance carried in from the months before the period,
	// the running balance starts with it.
	Uebertrag Uebertrag
	// Fixkosten, Verbrauch and Abschlag are the column sums of the period,
	// Endsaldo the balance of the last month (including the Übertrag).
	Fixkosten, Verbrauch, Abschlag, Gutschrift, Einmalzahlung, Endsaldo float64
	// HatEinmalzahlung is true if a month of the period or of the Übertrag
	// has an Einmalzahlung: only then the table shows its column.
	HatEinmalzahlung bool
}

// Uebertrag is the "Übertrag Vorjahre" of the Monatsverlauf: the
// balance (Abschlag minus costs) of the months from the start month (the
// later of the Einzug of the Mietverhaeltnis and the start of the recording)
// up to the month before the period.
type Uebertrag struct {
	// Vorhanden is true if the table shows the row. It does not if there is
	// nothing to carry in (no month before the period, e.g. the first
	// Erfassungsjahr or a move-in at the start of the period) or the carry-
	// over cannot be calculated.
	Vorhanden bool
	Betrag    float64
	// Von/Bis are the first and last month with data that are summed
	// ("YYYY-MM-01").
	Von, Bis string
	// Hinweis explains why there is no Übertrag although there could be one:
	// a Mangel in a month before the period.
	Hinweis string
	// NichtBerechenbar is true if a Mangel in a month before the period
	// stops the carry-over (Hinweis names it). The Endsaldo, and so the
	// Saldo of the Abrechnung, is then unknown.
	NichtBerechenbar bool
	// HatEinmalzahlung is true if a summed month has an Einmalzahlung (it is
	// part of Betrag).
	HatEinmalzahlung bool
}

// Jahresabrechnung is the computed Jahresabrechnung of one apartment and year.
type Jahresabrechnung struct {
	Jahr      int
	Apartment store.Apartment
	Zeitraum  Zeitraum

	// Fixkosten are the umlagefähige Kostenpositionen, Heizung and Wasser
	// the two consumption-based lines (zero Gesamt if there is no data).
	Fixkosten []Zeile
	Heizung   Zeile
	Wasser    Zeile
	// Sonderkosten is the line "Sonderkosten" of the Kostenübersicht (#407),
	// nil without umlegbar entries for the apartment in the period. Its Betrag
	// is already part of Betriebskosten, never add it a second time.
	Sonderkosten *Zeile
	// SonderkostenAnlage are the entries behind that line (the Anlage).
	SonderkostenAnlage []SonderkostenEintrag
	// Betriebskosten is the sum of Fixkosten, Heizung, Wasser and Sonderkosten.
	Betriebskosten float64
	// Strom is nil for a rented apartment unless the Stammdaten flag
	// "Stromverbrauch weiterberechnen" is on (Eigennutzung always shows it).
	Strom *Strom
	// Wallbox is the apartment's Wallbox share (#228): what the months of the
	// period assign to it, whatever its Wohnungsstatus (#567). It is nil if
	// that is nothing.
	Wallbox *Wallbox
	// PVGutschrift is nil unless Wohnung 1 is settled and the period has a
	// PV-Gutschrift.
	PVGutschrift *PVGutschrift
	// Vorauszahlungen is the sum of the Nebenkostenabschläge of the period
	// (a month without a recorded Abschlag counts as 0).
	Vorauszahlungen float64
	// Einmalzahlungen is the sum of the Einmalzahlungen of the period, a
	// separate item beside the Vorauszahlungen.
	Einmalzahlungen float64
	// HatEinmalzahlungen is true if a month of the period has an
	// Einmalzahlung, also when they add up to 0 (the Saldoberechnung then
	// still lists the item).
	HatEinmalzahlungen bool
	// Saldo is the Ergebnis: the Endsaldo of the Monatsverlauf, so
	// Vorauszahlungen plus Einmalzahlungen plus PV-Gutschrift minus
	// Betriebskosten, Strom and Wallbox, plus the Übertrag Vorjahre:
	// positive Guthaben, negative Nachzahlung. It is nil if the Übertrag
	// cannot be calculated (Monatsverlauf.Uebertrag.NichtBerechenbar). Not the
	// cumulative balance of the Dashboard, which counts every item.
	Saldo *calc.AbschlagSaldo

	// Anhang data.
	Monatsverlauf  Monatsverlauf
	Zaehlerstaende Zaehlerstaende
	Verbrauch      []VerbrauchZeile
	HeizungMonate  []HeizungMonat
	PersonenMonate []PersonenMonat
	Bezugsgroessen []Bezugsgroesse
	Gewichtung     float64
	Apartments     []store.Apartment
}

// BerechnungsDaten is everything Berechne reads, all of it loaded by the
// caller: Berechne itself never touches a database.
type BerechnungsDaten struct {
	// Pruef is the subset the Prüfung and the Übertrag need.
	Pruef            Daten
	Kostenpositionen []store.Kostenposition
	Meters           []store.Meter
	// Fixkosten are the Fixkosten results of every Fixkosteneingabe.
	Fixkosten *calc.Fixkostenreihe
	// Kosten are the Verbrauchskosten of every Ablesung in Pruef.Periods.
	Kosten *calc.Verbrauchskosten
	// Sonderkosten are all entries (Datenstand.Sonderkosten).
	Sonderkosten []store.Sonderkosten
}

// Ergebnis is what the page needs: the check and, if it found
// nothing, the Abrechnung.
type Ergebnis struct {
	Pruefung Pruefung
	// Abrechnung is nil if the Pruefung found Mängel.
	Abrechnung *Jahresabrechnung
}

// Berechne checks whether jahr can be settled for apartmentID and,
// if so, computes the Jahresabrechnung (Issue #166). It reuses
// the Fixkostenreihe and the Verbrauchskosten per Ablesung and
// only sums them, there is no second cost formula. The Übertrag Vorjahre
// and the Jahresabrechnung read their months through the same fold
// (faltMonate), only the range differs.
func Berechne(d BerechnungsDaten, jahr int, bereich Monatsbereich, apartmentID int64) (Ergebnis, error) {
	pruefung, err := Pruefe(d.Pruef, jahr, bereich, apartmentID)
	if err != nil {
		return Ergebnis{}, err
	}
	if !pruefung.Abrechenbar() {
		return Ergebnis{Pruefung: pruefung}, nil
	}

	periods, apartments, haus := d.Pruef.Periods, d.Pruef.Apartments, d.Pruef.Haus
	kostenpositionen, meters := d.Kostenpositionen, d.Meters

	var apartment store.Apartment
	for _, a := range apartments {
		if a.ID == apartmentID {
			apartment = a
		}
	}

	z := *pruefung.Zeitraum
	p := store.NewWohnungsregeln(apartment, haus)
	// The months of the period, oldest first.
	f := faltMonate(d, z.ErsterMonat, z.LetzterMonat, apartmentID, p)

	ab := &Jahresabrechnung{Jahr: jahr, Apartment: apartment, Zeitraum: z, Gewichtung: haus.HeizungWaermeGewichtung, Apartments: apartments}

	// Fixkosten: one Eingabe per month (the Pruefung guarantees at most
	// one, and none only in the month of the first Ablesung).
	for _, m := range f.monate {
		if fm, ok := f.fixkosten[m]; ok {
			ab.Vorauszahlungen += fm.Eingabe.Abschlag[apartmentID]
			ez := store.WirksameEinmalzahlung(fm.Eingabe, apartments, d.Pruef.Mietverhaeltnisse)[apartmentID]
			ab.Einmalzahlungen += ez
			ab.HatEinmalzahlungen = ab.HatEinmalzahlungen || ez != 0
		}
	}
	for _, kp := range kostenpositionen {
		if !kp.Umlagefaehig {
			continue
		}
		zeilen := fixkostenZeilen(kp, f.monate, f.fixkosten, apartmentID)
		for i := range zeilen {
			zeilen[i].Geteilt = len(zeilen) > 1
		}
		ab.Fixkosten = append(ab.Fixkosten, zeilen...)
	}

	// Verbrauch: every complete Ablesung of the period, except the Ausgangs-
	// stand of the first year, which has no predecessor and so no consumption.
	var heizungMonate []HeizungMonat
	heizungIdx := map[string]int{}
	heizungJeMonat := map[string]float64{}
	for _, m := range f.verbrauch {
		heizungJeMonat[m.Monat] = m.Heizung
	}
	var stromKWh, wallboxKWh float64
	ab.Heizung = Zeile{Position: "Heizung und Warmwasser", Schluessel: heizungSchluessel(haus.HeizungWaermeGewichtung)}
	ab.Wasser = Zeile{Position: "Wasser und Abwasser", Schluessel: GemessenerVerbrauch}
	for _, a := range f.ablesungen {
		period := a.Period

		anteil := a.Kosten.Anteil(apartmentID)
		stromKWh += anteil.StromKWh
		wallboxKWh += anteil.WallboxKWh
		ab.Heizung.Gesamt += anteil.HeizungGesamt
		ab.Wasser.Gesamt += anteil.WasserGesamt
		ab.Wasser.VerbrauchM3 += anteil.WasserM3
		ab.Heizung.Von, ab.Heizung.Bis = vonBis(ab.Heizung.Von, ab.Heizung.Bis, period.Monat)
		ab.Wasser.Von, ab.Wasser.Bis = vonBis(ab.Wasser.Von, ab.Wasser.Bis, period.Monat)

		i, ok := heizungIdx[period.Monat]
		if !ok {
			i = len(heizungMonate)
			heizungIdx[period.Monat] = i
			heizungMonate = append(heizungMonate, HeizungMonat{Monat: period.Monat})
		}
		heizungMonate[i].WPStromKWh += a.Kosten.Heizung.WPVerbrauchW1KWh + a.Kosten.Heizung.WPVerbrauchW2KWh
		heizungMonate[i].WaermeW1MWh += a.Kosten.Heizung.WaermeW1MWh
		heizungMonate[i].WaermeW2MWh += a.Kosten.Heizung.WaermeW2MWh
	}
	// The amounts come from calc, nothing is summed here.
	summe := calc.SummeVerbrauch(f.verbrauch, func(string) bool { return true })
	for i := range heizungMonate {
		heizungMonate[i].Anteil = calc.Round2(heizungJeMonat[heizungMonate[i].Monat])
	}
	ab.Heizung.Betrag, ab.Wasser.Betrag = summe.Heizung, summe.Wasser
	ab.HeizungMonate = heizungMonate
	for _, zeile := range []*Zeile{&ab.Heizung, &ab.Wasser} {
		zeile.Gesamt = calc.Round2(zeile.Gesamt)
	}
	ab.Heizung.Prozent = prozent(ab.Heizung.Betrag, ab.Heizung.Gesamt)

	if p.AbrechnungStrom() {
		ab.Strom = &Strom{Position: fmt.Sprintf("Strom Wohnung %d", apartmentID), VerbrauchKWh: stromKWh, Kosten: summe.Strom}
	}
	if wallboxKWh != 0 || summe.Wallbox != 0 {
		ab.Wallbox = &Wallbox{Position: fmt.Sprintf("Wallbox Wohnung %d", apartmentID), VerbrauchKWh: wallboxKWh, Kosten: summe.Wallbox}
	}
	if p.AbrechnungPVGutschrift() && summe.HatPVGutschrift {
		ab.PVGutschrift = &PVGutschrift{Betrag: summe.PVGutschrift}
	}

	ab.Betriebskosten = ab.Heizung.Betrag + ab.Wasser.Betrag
	for _, z := range ab.Fixkosten {
		ab.Betriebskosten += z.Betrag
	}
	ab.Sonderkosten, ab.SonderkostenAnlage = sonderkostenAnlage(f.sonderkosten)
	for _, sk := range f.sonderkosten {
		ab.Betriebskosten += sk.Betrag
	}
	ab.Betriebskosten = calc.Round2(ab.Betriebskosten)
	ab.Vorauszahlungen = calc.Round2(ab.Vorauszahlungen)
	ab.Einmalzahlungen = calc.Round2(ab.Einmalzahlungen)

	// The Ergebnis is the Endsaldo of the Monatsverlauf, which starts at the
	// Übertrag: there is no second balance beside it.
	uebertrag := berechneUebertrag(d, z, apartment, p)
	ab.Monatsverlauf = f.verlauf(uebertrag.Betrag)
	ab.Monatsverlauf.Uebertrag = uebertrag
	ab.Monatsverlauf.HatEinmalzahlung = ab.Monatsverlauf.HatEinmalzahlung || uebertrag.HatEinmalzahlung
	if !uebertrag.NichtBerechenbar {
		ab.Saldo = calc.NewAbschlagSaldo(ab.Monatsverlauf.Endsaldo)
	}
	sicht := zaehlerSicht(f.ablesungen, apartmentID, p, ab.PVGutschrift != nil)
	ab.Verbrauch = verbrauchUebersicht(periods, meters, f.imBereich, sicht)
	ab.Zaehlerstaende = zaehlerstaende(periods, meters, f.imBereich, sicht)
	ab.Bezugsgroessen = bezugsgroessen(apartments)
	ab.PersonenMonate = personenMonate(f.monate, f.fixkosten)

	return Ergebnis{Pruefung: pruefung, Abrechnung: ab}, nil
}

// monatsfaltung is the monthly fold shared by the Jahresabrechnung and the
// Übertrag Vorjahre: for a range of Abrechnungsmonate and one apartment, the
// Fixkosteneingabe and its result per month and the consumption cost per
// month. Everything else (cost overview, Monatsverlauf, Übertrag) is a sum
// over it.
type monatsfaltung struct {
	// monate are the Abrechnungsmonate of the range ("YYYY-MM-01"), oldest
	// first; imBereich is the same as a set.
	monate    []string
	imBereich map[string]bool
	// fixkosten is the Fixkosteneingabe and its result per month (a month
	// without an Eingabe is missing).
	fixkosten map[string]calc.FixkostenMonat
	// ablesungen are the Ablesungen of the range that have Verbrauchskosten,
	// oldest first. werte are the values per Abrechnungsmonat of the
	// Monatsverlauf (calc.Monatswerte), counting exactly the posten of the
	// Abrechnung.
	ablesungen []calc.Ablesung
	werte      []calc.Monatswert
	// verbrauch are the Verbrauchskosten per Posten and month (calc).
	verbrauch []calc.Verbrauchsmonat
	// sonderkosten are the entries of the range that count for the apartment.
	sonderkosten []calc.MonatsSonderkosten
}

// faltMonate folds the months von to bis (first of month, both included) for
// apartmentID. The Jahressaldo, the Monatsverlauf and the Übertrag Vorjahre
// all read the same Wohnungsregeln s, so they count exactly the items the
// Abrechnung shows (#228). The internal overview of an apartment in
// Eigennutzung leaves out the months of its tenancies: each has its own
// Abrechnung and balance, as on the Dashboard (#657).
func faltMonate(d BerechnungsDaten, von, bis time.Time, apartmentID int64, s store.Wohnungsregeln) monatsfaltung {
	f := monatsfaltung{imBereich: map[string]bool{}}
	for m := von; !m.After(bis); m = m.AddDate(0, 1, 0) {
		key := m.Format("2006-01-02")
		// shortcut: the Zählerstände and the Verbrauch of the Anhang span a
		// tenancy inside the period; split them if that ever happens.
		if _, vermietet := store.MietverhaeltnisIm(d.Pruef.Mietverhaeltnisse, apartmentID, key); vermietet && !s.Vermietung() {
			continue
		}
		f.monate = append(f.monate, key)
		f.imBereich[key] = true
	}
	f.fixkosten = fixkostenJeMonat(d.Fixkosten, f.monate)
	var kosten []calc.MonatsKosten
	for _, a := range d.Kosten.Berechenbare() {
		if !f.imBereich[a.Period.Monat] {
			continue
		}
		f.ablesungen = append(f.ablesungen, a)
		kosten = append(kosten, calc.MonatsKosten{Monat: a.Period.Monat, Kosten: a.Kosten})
	}
	var fixkosten []calc.MonatsFixkosten
	for _, m := range f.monate {
		if fm, ok := f.fixkosten[m]; ok {
			fixkosten = append(fixkosten, calc.MonatsFixkosten{Monat: m, Ergebnis: fm.Ergebnis, Abschlag: fm.Eingabe.Abschlag, Einmalzahlung: store.WirksameEinmalzahlung(fm.Eingabe, d.Pruef.Apartments, d.Pruef.Mietverhaeltnisse)})
		}
	}
	// Like Umlagefähig of a Kostenposition, a Sonderkosten entry counts by its
	// umlegbar flag alone, the Wohnungsstatus s does not matter.
	for _, sk := range calc.SonderkostenMonate(d.Sonderkosten, d.Pruef.Apartments, d.Fixkosten, apartmentID) {
		if f.imBereich[sk.Monat] {
			f.sonderkosten = append(f.sonderkosten, sk)
		}
	}
	f.verbrauch = calc.Verbrauchsmonate(apartmentID, kosten)
	posten := Posten(d.Kostenpositionen, s)
	posten.Sonderkosten = f.sonderkosten
	f.werte = calc.Monatswerte(apartmentID, kosten, fixkosten, posten)
	return f
}

// Posten are the items the Abrechnung of an apartment with the rules s counts,
// without the Sonderkosten, which the caller adds. The Dashboard counts the same
// (#653).
func Posten(kostenpositionen []store.Kostenposition, s store.Wohnungsregeln) calc.Posten {
	umlagefaehig := map[string]bool{}
	for _, kp := range kostenpositionen {
		umlagefaehig[kp.Key] = kp.Umlagefaehig
	}
	return calc.Posten{
		Strom: s.AbrechnungStrom(), PVGutschrift: s.AbrechnungPVGutschrift(),
		Fixkosten: func(key string) bool { return umlagefaehig[key] },
	}
}

// fruehester is the Mangel of the earliest month, maengel not empty.
func fruehester(maengel []Mangel) Mangel {
	return slices.MinFunc(maengel, func(a, b Mangel) int { return strings.Compare(a.Monat, b.Monat) })
}

// fixkostenJeMonat returns the Fixkosteneingabe and its calculated result per
// Abrechnungsmonat for the given months (a month without an Eingabe is
// missing from the map).
func fixkostenJeMonat(reihe *calc.Fixkostenreihe, monate []string) map[string]calc.FixkostenMonat {
	out := map[string]calc.FixkostenMonat{}
	for _, m := range monate {
		if fm, ok := reihe.Monat(m); ok {
			out[m] = fm
		}
	}
	return out
}

// berechneUebertrag calculates the "Übertrag Vorjahre" for the period z: the
// balance of all months from the start month up to the month before the
// period. The start month is the later of the Einzug of the Mietverhaeltnis
// (only for a rented apartment) and the month of the first Ablesung. Months of the period itself
// are not part of it. If a month before the period has a Mangel of the
// Abrechnungsprüfung the carry-over cannot be calculated and the result says
// why instead of a wrong number. The month range and the first month needing
// a Fixkosteneingabe follow the same rules as the Zeitraum of the Prüfung
// (Zeitraum.Vormonat, FixkostenBeginn).
func berechneUebertrag(d BerechnungsDaten, z Zeitraum, apartment store.Apartment, p store.Wohnungsregeln) Uebertrag {
	periods := d.Pruef.Periods
	if len(periods) == 0 {
		return Uebertrag{}
	}
	_, beginn, err := Erfassungsbeginn(periods[0])
	if err != nil {
		return Uebertrag{} // the Prüfung already reported it
	}
	start := beginn
	if seit, err := time.Parse("2006-01-02", apartment.Einzug()); err == nil && seit.After(start) {
		start = seit
	}
	letzter := z.Vormonat()
	if letzter.Before(start) {
		return Uebertrag{} // nothing before the period
	}

	maengel := PruefeMonate(d.Pruef, start, letzter, FixkostenBeginn(beginn, start, apartment.Einzug()))
	if len(maengel) > 0 {
		return Uebertrag{Hinweis: "Übertrag nicht berechenbar: " + fruehester(maengel).Text, NichtBerechenbar: true}
	}

	v := faltMonate(d, start, letzter, apartment.ID, p).verlauf(0)
	if len(v.Zeilen) == 0 {
		return Uebertrag{} // only the month of the Ausgangsstand, no costs yet
	}
	return Uebertrag{Vorhanden: true, Betrag: v.Endsaldo, Von: v.Zeilen[0].Monat, Bis: v.Zeilen[len(v.Zeilen)-1].Monat, HatEinmalzahlung: v.HatEinmalzahlung}
}

// verlauf builds the Monatsverlauf (Anlage 5), its balance starting at
// uebertrag, from the same monthly values the cost overview sums, so there is
// no second cost formula. A month with neither a Fixkosteneingabe nor a
// computable Ablesung (the month of the first Ablesung, which has no
// consumption) has no row. The balance accumulates in calc.Verlauf.
func (f monatsfaltung) verlauf(uebertrag float64) Monatsverlauf {
	zeilen, endsaldo := calc.Verlauf(uebertrag, f.werte)
	v := Monatsverlauf{Endsaldo: endsaldo}
	for _, z := range zeilen {
		v.Zeilen = append(v.Zeilen, MonatZeile{Monat: z.Monat, Verbrauch: z.Verbrauch, Fixkosten: z.Fixkosten, Abschlag: z.Abschlag, Gutschrift: z.Gutschrift, Einmalzahlung: z.Einmalzahlung, Saldo: z.Saldo})
		v.HatEinmalzahlung = v.HatEinmalzahlung || z.Einmalzahlung != 0
	}
	s := calc.SummeZeilen(zeilen)
	v.Fixkosten, v.Verbrauch, v.Abschlag, v.Gutschrift, v.Einmalzahlung = s.Fixkosten, s.Verbrauch, s.Abschlag, s.Gutschrift, s.Einmalzahlung
	return v
}

// fixkostenZeilen builds the lines of one Kostenposition: consecutive months
// with the same Logik form one line (a change of Typ or Wert alone does not
// split it, the months' values are simply summed). A block in which the
// settled apartment pays nothing - e.g. a position the landlord allocated
// fully to the other apartment - is left out.
func fixkostenZeilen(kp store.Kostenposition, monate []string, erg map[string]calc.FixkostenMonat, apartmentID int64) []Zeile {
	var out []Zeile
	var cur *Zeile
	var curLogik string
	for _, m := range monate {
		fm, ok := erg[m]
		if !ok || fm.Ergebnis == nil {
			continue
		}
		e := fm.Ergebnis
		var pos *calc.FixkostenPosition
		for i := range e.Positionen {
			if e.Positionen[i].Key == kp.Key {
				pos = &e.Positionen[i]
			}
		}
		if pos == nil {
			continue
		}
		if cur == nil || pos.Logik != curLogik {
			out = append(out, Zeile{Position: kp.Label, Von: m, Schluessel: calc.LogikLabels[pos.Logik]})
			cur = &out[len(out)-1]
			curLogik = pos.Logik
		}
		cur.Bis = m
		cur.Gesamt += pos.Monatswert
		cur.Betrag += pos.KostenFor(apartmentID)
	}

	kept := out[:0]
	for _, z := range out {
		z.Gesamt, z.Betrag = calc.Round2(z.Gesamt), calc.Round2(z.Betrag)
		if z.Betrag == 0 {
			continue
		}
		z.Prozent = prozent(z.Betrag, z.Gesamt)
		kept = append(kept, z)
	}
	return kept
}

// vonBis widens the month range [von, bis] to include monat.
func vonBis(von, bis, monat string) (string, string) {
	if von == "" || monat < von {
		von = monat
	}
	if monat > bis {
		bis = monat
	}
	return von, bis
}

func prozent(betrag, gesamt float64) float64 {
	if gesamt == 0 {
		return 0
	}
	return betrag / gesamt * 100
}

// heizungSchluessel describes the Heizungs-Gewichtung as text, e.g.
// "70 % Wärmeverbrauch, 30 % Wohnfläche".
func heizungSchluessel(gewichtung float64) string {
	waerme := int(math.Round(gewichtung * 100))
	return fmt.Sprintf("%d %% Wärmeverbrauch, %d %% Wohnfläche", waerme, 100-waerme)
}

// ablesungenMitVorperiode returns the complete Ablesungen (no Teilstände)
// oldest first from the start of the period to its last one: the Ablesung
// before the period's first one, or in the first Erfassungsjahr that first
// Ablesung itself (the Ausgangsstand). rows[0] is that start, the last row
// the end. nil if no Ablesung is in the period.
func ablesungenMitVorperiode(periods []*store.LatestPeriod, imZeitraum map[string]bool) []*store.LatestPeriod {
	var complete []*store.LatestPeriod
	for _, p := range periods {
		if !p.Teilstand().IstTeilstand {
			complete = append(complete, p)
		}
	}
	sort.SliceStable(complete, func(i, j int) bool { return complete[i].ReadingDate < complete[j].ReadingDate })

	first, last := -1, -1
	for i, p := range complete {
		if imZeitraum[p.Monat] {
			if first == -1 {
				first = i
			}
			last = i
		}
	}
	if first == -1 {
		return nil
	}
	if first > 0 {
		first--
	}
	return complete[first : last+1]
}

// zaehlerSicht says which meters the Abrechnung of the apartment lists (#704):
// those that enter one of its amounts in at least one month, directly, by a
// share or through the PV cascade. A key that is missing is left out, true
// means the consumption assigns own costs to the apartment (bold). The internal
// overview of an apartment in Eigennutzung lists every meter.
func zaehlerSicht(ablesungen []calc.Ablesung, apartmentID int64, s store.Wohnungsregeln, pvGutschrift bool) map[string]bool {
	sicht := map[string]bool{}
	zeige := func(key string, eigen bool) { sicht[key] = sicht[key] || eigen }
	if !s.Vermietung() {
		for _, m := range store.MeterDefs() {
			zeige(m.Key, false)
		}
	}
	// Both apartments, whoever is settled: they make up the shares of the
	// heating and the hot water.
	zeige("strom_gesamt", false)
	zeige("strom_waermepumpe", false)
	zeige("wasser_warmwasseraufbereitung", false)
	zeige("waerme_wohnung1", apartmentID == 1)
	zeige("waerme_wohnung2", apartmentID == 2)
	zeige("wasser_wohnung2", apartmentID == 2)
	if apartmentID == 1 {
		zeige("wasser_gesamt", false) // apartment 1 pays the rest of it
	}
	if pvGutschrift {
		zeige("strom_einspeisung", false)
	}

	zwischenzaehler := map[store.PVVerbraucher]string{
		store.PVWallboxen: "strom_wallbox", store.PVWaermepumpe: "strom_waermepumpe", store.PVWohnung2: "strom_wohnung2",
	}
	for _, a := range ablesungen {
		strom := a.Kosten.Strom
		alleZuW1 := strom.WallboxZuordnung == store.WallboxWohnung1
		wallbox := strom.WallboxVerteilt && (apartmentID == 1 || !alleZuW1)
		if wallbox {
			if apartmentID == 1 {
				zeige(store.MeterKeyWallboxWohnung1, true)
				zeige(store.MeterKeyWallboxWohnung2, alleZuW1)
			} else {
				zeige(store.MeterKeyWallboxWohnung2, true)
			}
		}

		bezahlt := map[store.PVVerbraucher]bool{
			store.PVWaermepumpe: true,
			store.PVWallboxen:   wallbox,
			store.PVWohnung2:    apartmentID == 2 && s.AbrechnungStrom(),
		}
		// The Netzbezug goes to the consumers in the reverse PV order, so each
		// one lowers what is left for those before it here: from the first one
		// the apartment pays, all count. Wohnung 1's own electricity is the
		// rest after all of them.
		zaehlt := apartmentID == 1 && s.AbrechnungStrom()
		for _, v := range strom.PVReihenfolge.Plaetze() {
			zaehlt = zaehlt || bezahlt[v]
			if zaehlt {
				zeige(zwischenzaehler[v], v == store.PVWohnung2 && bezahlt[v])
			}
		}
	}
	return sicht
}

// abrechnungsZaehler are the columns of meters that sicht lists, with the
// Einzelzähler of rows (mitEinzelzaehlern).
func abrechnungsZaehler(meters []store.Meter, rows []*store.LatestPeriod, sicht map[string]bool) []store.Meter {
	return slices.DeleteFunc(mitEinzelzaehlern(meters, rows), func(m store.Meter) bool {
		_, ok := sicht[m.Key]
		return !ok
	})
}

// zaehlerstaende lists the Zählerstände of every complete Ablesung of the
// period (Zählerstände), one row per Ablesung with its date and Abrechnungsmonat.
// The first row is the Ausgangsstand: the Ablesung before the period's first
// one, or in the first Erfassungsjahr that first Ablesung itself, the same
// start the Verbrauchsübersicht uses. Several Ablesungen of one month are
// separate rows.
func zaehlerstaende(periods []*store.LatestPeriod, meters []store.Meter, imZeitraum map[string]bool, sicht map[string]bool) Zaehlerstaende {
	rows := ablesungenMitVorperiode(periods, imZeitraum)
	if rows == nil {
		return Zaehlerstaende{}
	}
	var z Zaehlerstaende
	meters = abrechnungsZaehler(meters, rows, sicht)
	for _, m := range meters {
		unit := m.Unit
		if unit == "m3" {
			unit = "m³"
		}
		z.Spalten = append(z.Spalten, ZaehlerSpalte{Zaehler: zaehlerKurzname(m), Einheit: unit, Eigen: sicht[m.Key]})
	}
	for i, p := range rows {
		zeile := ZaehlerstandZeile{Ablesedatum: p.ReadingDate, Monat: p.Monat, Ausgangsstand: i == 0}
		for _, m := range meters {
			wert, vorhanden := p.Readings[m.Key]
			zeile.Staende = append(zeile.Staende, Zaehlerstand{Wert: wert, Eigen: sicht[m.Key], Fehlt: !vorhanden && m.Optional})
		}
		z.Zeilen = append(z.Zeilen, zeile)
	}
	return z
}

// mitEinzelzaehlern lists the required meters and inserts the optional
// Einzelzähler (#224) directly after the Zwischenzähler "Wallboxen" (#228).
// meters holds both kinds (store.Meters), the Anlage filters here. An
// Einzelzähler without a single reading in rows (the period's Ablesungen) is
// left out, a missing reading in some of them stays visible as such. Without
// the Zwischenzähler no Einzelzähler is listed.
func mitEinzelzaehlern(meters []store.Meter, rows []*store.LatestPeriod) []store.Meter {
	var vorhanden []store.Meter
	for _, m := range meters {
		if !m.Optional {
			continue
		}
		for _, p := range rows {
			if _, ok := p.Readings[m.Key]; ok {
				vorhanden = append(vorhanden, m)
				break
			}
		}
	}
	out := make([]store.Meter, 0, len(meters))
	for _, m := range meters {
		if m.Optional {
			continue
		}
		out = append(out, m)
		if m.Key == "strom_wallbox" {
			out = append(out, vorhanden...)
		}
	}
	return out
}

// zaehlerKurzname is the short column heading of the Zählerstände table.
func zaehlerKurzname(m store.Meter) string {
	if m.Kurzname != "" {
		return m.Kurzname
	}
	return m.Label
}

// verbrauchUebersicht lists every meter of sicht with its Zählerstand at the
// start and end of the period. The start is the stand of the Ablesung before the
// period's first one - or, in the first Erfassungsjahr, the stand of that
// first Ablesung itself (the Ausgangsstand). The end is the stand of the
// period's last Ablesung. Teilstände are ignored.
func verbrauchUebersicht(periods []*store.LatestPeriod, meters []store.Meter, imZeitraum map[string]bool, sicht map[string]bool) []VerbrauchZeile {
	rows := ablesungenMitVorperiode(periods, imZeitraum)
	if rows == nil {
		return nil
	}
	beginn, ende := rows[0], rows[len(rows)-1]
	meters = abrechnungsZaehler(meters, rows, sicht)
	out := make([]VerbrauchZeile, 0, len(meters))
	for _, m := range meters {
		b, okB := beginn.Readings[m.Key]
		e, okE := ende.Readings[m.Key]
		optional := m.Optional
		unit := m.Unit
		if unit == "m3" {
			unit = "m³"
		}
		verbrauch, _ := store.Verbrauch(ende.Readings, beginn.Readings, m.Key)
		out = append(out, VerbrauchZeile{
			Zaehler: m.Label, Einheit: unit, Beginn: b, Ende: e, Verbrauch: verbrauch,
			BeginnFehlt: optional && !okB, EndeFehlt: optional && !okE,
			Eigen: sicht[m.Key],
		})
	}
	return out
}

// bezugsgroessen lists the Wohnfläche and Flurstück of both apartments with
// their totals - the reference values of the Verteilerschlüssel.
func bezugsgroessen(apartments []store.Apartment) []Bezugsgroesse {
	wohnflaeche := Bezugsgroesse{Schluessel: "Wohnfläche (m²)"}
	flurstueck := Bezugsgroesse{Schluessel: "Flurstück (m²)"}
	for _, a := range apartments {
		switch a.ID {
		case 1:
			wohnflaeche.W1, flurstueck.W1 = a.QM, a.FlurstueckGroesse
		case 2:
			wohnflaeche.W2, flurstueck.W2 = a.QM, a.FlurstueckGroesse
		}
	}
	wohnflaeche.Gesamt = wohnflaeche.W1 + wohnflaeche.W2
	flurstueck.Gesamt = flurstueck.W1 + flurstueck.W2
	return []Bezugsgroesse{wohnflaeche, flurstueck}
}

// personenMonate lists the occupant count of every month: the one of the
// Fixkosteneingabe, which decides the Schlüssel "Personen" and the warm water
// split.
func personenMonate(monate []string, fixkosten map[string]calc.FixkostenMonat) []PersonenMonat {
	out := make([]PersonenMonat, 0, len(monate))
	for _, m := range monate {
		row := PersonenMonat{Monat: m}
		if fm, ok := fixkosten[m]; ok {
			row.Fixkosten = fm.Eingabe.Personen
		}
		out = append(out, row)
	}
	return out
}
