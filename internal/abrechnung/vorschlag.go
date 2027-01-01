package abrechnung

import (
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Vorschlag Nebenkostenabschlag (#651): what a rented apartment is
// expected to cost per month in a full year, taken from the last closed
// calendar year, and the month from which the new amount applies.

// Herkunft of a month's consumption.
const (
	HerkunftEigen     = ""
	HerkunftErsatz    = "Ersatzmonat"
	HerkunftVorEinzug = "vor dem Einzug"
)

// ersatzmonat is the month of the same year whose consumption stands in for a
// month before the Einzug. August to December stand only for themselves.
var ersatzmonat = map[time.Month]time.Month{
	time.January: time.December, time.February: time.December, time.March: time.November,
	time.April: time.October, time.May: time.September, time.June: time.August, time.July: time.August,
	time.August: time.August, time.September: time.September, time.October: time.October,
	time.November: time.November, time.December: time.December,
}

// quellmonat is the month whose consumption counts for m. erster is the first
// own month of the Mietpartei in the year (1 for a whole year). In the first
// year of recording August may hold no consumption: September then stands in
// (#698), the caller does that.
func quellmonat(m, erster time.Month) (time.Month, string) {
	if m >= erster {
		return m, HerkunftEigen
	}
	if q := ersatzmonat[m]; q >= erster {
		return q, HerkunftErsatz
	}
	return ersatzmonat[m], HerkunftVorEinzug
}

// VorschlagMonat is one of the twelve months of the Vorschlag.
type VorschlagMonat struct {
	// Monat is the month of the basis year, Quelle the one whose consumption
	// counts ("YYYY-MM-01"), Herkunft says why they differ.
	Monat, Quelle, Herkunft string
	Kosten                  float64
}

// MonatName is the month's name without the year, which is the same for all
// twelve.
func (m VorschlagMonat) MonatName() string {
	t, err := time.Parse("2006-01-02", m.Monat)
	if err != nil {
		return m.Monat
	}
	return store.Monatsnamen[t.Month()-1]
}

// Vorschlag is the suggested Nebenkostenabschlag of one rented apartment.
type Vorschlag struct {
	// Jahr is the closed year the consumption comes from.
	Jahr int
	// Mieter names the tenants the amount is for, "" without a name. The page
	// may show the Abrechnung of a former Mietverhaeltnis below.
	Mieter string
	// Gruende say why there is no amount; all fields below are then empty.
	Gruende []string

	// Betrag is the monthly amount in whole Euro, Jahressumme the expected
	// cost of the twelve months.
	Betrag, Jahressumme float64
	Monate              []VorschlagMonat
	// Hinweise say that months come from before the Einzug and, if the
	// Personenzahl of then shows it, that Betrag is too low or too high.
	Hinweise []string
	// Preisstand is the month of the Fixkosteneingabe whose prices, Fixkosten
	// and Personenzahl count.
	Preisstand string
	// OhnePreiseAb is the January after Jahr while it has no Fixkosteneingabe,
	// else "": the costs that change then are not in Betrag yet (#698).
	OhnePreiseAb string

	// Saldo is the balance from the Einzug up to the month SaldoBis, nil with
	// the reason in SaldoGrund.
	Saldo                *calc.AbschlagSaldo
	SaldoBis, SaldoGrund string
	// Start is the month from which Betrag applies, "" for a Betrag of 0 or
	// without a Saldo. NullMonate says that months before it are paid with 0 €
	// because the Guthaben covers them.
	Start      string
	NullMonate bool
}

// Abschlagsvorschlag returns the Vorschlag of apartmentID for jahr. It is nil
// unless the apartment is rented and jahr is the last closed year before
// jahrJetzt. The page counts 31 December as the next year (#698).
func Abschlagsvorschlag(d BerechnungsDaten, apartmentID int64, jahr, jahrJetzt int) *Vorschlag {
	var apartment store.Apartment
	for _, a := range d.Pruef.Apartments {
		if a.ID == apartmentID {
			apartment = a
		}
	}
	if !apartment.Vermietet() || jahr == 0 || jahr != letztesAbgeschlossenesJahr(d.Pruef, jahrJetzt) {
		return nil
	}
	_, beginn, err := Erfassungsbeginn(d.Pruef.Periods[0])
	if err != nil {
		return nil
	}
	// Without a running or announced Mietverhaeltnis there is no Einzug: the
	// whole year counts and there is no balance (#657).
	ohneMietverhaeltnis := apartment.MieterSeit == "" && d.Pruef.AbrechnungHatMietverhaeltnisse(apartmentID)
	einzug := beginn
	if seit, err := time.Parse("2006-01-02", apartment.MieterSeit); err == nil && seit.After(beginn) {
		einzug = seit
	}

	v := &Vorschlag{Jahr: jahr, Mieter: apartment.MieterName}
	januar := time.Date(jahr, time.January, 1, 0, 0, 0, 0, time.UTC)
	dezember := januar.AddDate(0, 11, 0)
	if einzug.After(dezember) {
		v.Gruende = []string{"Das Mietverhältnis beginnt im " + store.MonatLabel(apartment.MieterSeit) + ", also nach dem Jahr " + strconv.Itoa(jahr) + "."}
		return v
	}

	// The prices: the Eingabe of January after the basis year, else the newest.
	preisstand := d.Pruef.Eingaben[len(d.Pruef.Eingaben)-1]
	folgeJanuar := januar.AddDate(1, 0, 0).Format("2006-01-02")
	v.OhnePreiseAb = folgeJanuar
	for _, e := range d.Pruef.Eingaben {
		if e.Monat == folgeJanuar {
			preisstand, v.OhnePreiseAb = e, ""
		}
	}
	if !preisstand.PreiseVollstaendig() {
		v.Gruende = []string{"Fixkosteneingabe ist unvollständig: " + store.MonatLabel(preisstand.Monat)}
		return v
	}

	// The Verbrauchskosten again, every month with the prices and Personenzahl
	// of the Preisstand and its own switches: no second cost formula.
	mitPreisen := make([]*store.FixkostenEingabeDetails, len(d.Pruef.Eingaben))
	for i, e := range d.Pruef.Eingaben {
		k := *e
		k.Strompreis, k.FrischwasserPreis = preisstand.Strompreis, preisstand.FrischwasserPreis
		k.AbwasserPreis, k.EinspeisungPreis = preisstand.AbwasserPreis, preisstand.EinspeisungPreis
		k.Personen = preisstand.Personen
		mitPreisen[i] = &k
	}
	gemessen := map[string][]calc.Kosten{}
	for _, a := range calc.New(calc.Daten{Periods: d.Pruef.Periods, Eingaben: mitPreisen, Apartments: d.Pruef.Apartments, Haus: d.Pruef.Haus}).Berechenbare() {
		gemessen[a.Period.Monat] = append(gemessen[a.Period.Monat], a.Kosten)
	}

	// The month of the first Ablesung is an own month and a source once later
	// Ablesungen measured consumption in it (#698).
	erster := einzug
	if erster.Equal(beginn) && gemessen[beginn.Format("2006-01-02")] == nil {
		erster = erster.AddDate(0, 1, 0)
	}
	ersterImJahr := time.January
	switch {
	case erster.After(dezember):
		ersterImJahr = time.December + 1
	case erster.After(januar):
		ersterImJahr = erster.Month()
	}

	var maengel []Mangel
	if von := januar.AddDate(0, int(ersterImJahr)-1, 0); !von.After(dezember) {
		maengel = PruefeMonate(d.Pruef, von, dezember, FixkostenBeginn(beginn, von, apartment.Einzug()))
	}
	august := januar.AddDate(0, int(time.August)-1, 0)
	augustOhne := !august.After(beginn) && gemessen[august.Format("2006-01-02")] == nil
	for i := range 12 {
		q, herkunft := quellmonat(time.Month(i+1), ersterImJahr)
		if q == time.August && augustOhne {
			q, herkunft = time.September, HerkunftErsatz
			if q < ersterImJahr {
				herkunft = HerkunftVorEinzug
			}
		}
		monat := januar.AddDate(0, int(q)-1, 0)
		quelle := monat.Format("2006-01-02")
		v.Monate = append(v.Monate, VorschlagMonat{Monat: januar.AddDate(0, i, 0).Format("2006-01-02"), Quelle: quelle, Herkunft: herkunft})
		if herkunft == HerkunftVorEinzug {
			maengel = append(maengel, PruefeMonate(d.Pruef, monat, monat, FixkostenBeginn(beginn, monat, apartment.Einzug()))...)
		}
		// The consumption is the difference to the Ablesung before: without one
		// in the month before, the source would hold more than a month.
		if davor := monat.AddDate(0, -1, 0); monat.After(beginn) {
			maengel = append(maengel, PruefeMonate(d.Pruef, davor, davor, monat)...)
		}
	}
	for _, m := range v.Monate {
		if gemessen[m.Quelle] == nil && !slices.ContainsFunc(maengel, func(x Mangel) bool { return x.Monat == m.Quelle }) {
			maengel = append(maengel, Mangel{Monat: m.Quelle, Text: "Kein gemessener Verbrauch: " + store.MonatLabel(m.Quelle)})
		}
	}
	if len(maengel) > 0 {
		sort.SliceStable(maengel, func(i, j int) bool { return maengel[i].Monat < maengel[j].Monat })
		for _, m := range maengel {
			if !slices.Contains(v.Gruende, m.Text) {
				v.Gruende = append(v.Gruende, m.Text)
			}
		}
		v.Monate = nil
		return v
	}

	posten := Posten(d.Kostenpositionen, store.NewWohnungsregeln(apartment, d.Pruef.Haus))
	v.Hinweise = hinweise(d.Pruef.Eingaben, v.Monate, apartmentID, preisstand.Personen[apartmentID])
	fix, _ := d.Fixkosten.Monat(preisstand.Monat)
	v.Preisstand = preisstand.Monat
	for i := range v.Monate {
		m := &v.Monate[i]
		var kosten []calc.MonatsKosten
		for _, k := range gemessen[m.Quelle] {
			kosten = append(kosten, calc.MonatsKosten{Monat: m.Monat, Kosten: k})
		}
		// One month goes in, so one value comes out.
		w := calc.Monatswerte(apartmentID, kosten, []calc.MonatsFixkosten{{Monat: m.Monat, Ergebnis: fix.Ergebnis}}, posten)[0]
		m.Kosten = calc.Round2(calc.Round2(w.Fixkosten) + calc.Round2(w.Verbrauch) - calc.Round2(w.Gutschrift))
		v.Jahressumme += m.Kosten
	}
	v.Jahressumme = calc.Round2(v.Jahressumme)
	v.Betrag = max(0, math.Ceil(v.Jahressumme/12))

	if ohneMietverhaeltnis {
		v.SaldoGrund = "Es läuft kein Mietverhältnis."
		return v
	}
	saldoUndStart(d, v, apartment, beginn, einzug)
	return v
}

// hinweise judges the months taken from before the Einzug by the Personenzahl
// recorded for them, against heute, the one the Betrag is meant for.
func hinweise(eingaben []*store.FixkostenEingabeDetails, monate []VorschlagMonat, apartmentID int64, heute float64) []string {
	damals := map[string]float64{}
	for _, e := range eingaben {
		damals[e.Monat] = e.Personen[apartmentID]
	}
	var namen []string
	var leer, weniger, mehr bool
	for _, m := range monate {
		if m.Herkunft != HerkunftVorEinzug {
			continue
		}
		namen = append(namen, m.MonatName())
		// A source with consumption always has its Eingabe.
		p := damals[m.Quelle]
		switch {
		case p == 0 && heute > 0:
			leer = true
		case p < heute:
			weniger = true
		case p > heute:
			mehr = true
		}
	}
	if len(namen) == 0 {
		return nil
	}
	out := []string{"Kein Ersatzmonat seit dem Einzug für " + strings.Join(namen, ", ") + ". Gezählt ist, was vor dem Einzug im Haus gemessen wurde."}
	if leer {
		out = append(out, "Die Wohnung stand damals leer (0 Personen): Der Vorschlag fällt zu niedrig aus.")
	}
	if weniger {
		out = append(out, "Damals wohnten dort weniger Personen als heute: Der Vorschlag kann zu niedrig ausfallen.")
	}
	if mehr {
		out = append(out, "Damals wohnten dort mehr Personen als heute: Der Vorschlag kann zu hoch ausfallen.")
	}
	return out
}

// saldoUndStart fills the balance from the Einzug up to the newest recorded
// month, by the rules of the Jahresabrechnung, and the month from which the
// Betrag applies: the first one the Guthaben does not fully cover.
func saldoUndStart(d BerechnungsDaten, v *Vorschlag, apartment store.Apartment, beginn, einzug time.Time) {
	eingaben := map[string]bool{}
	for _, e := range d.Pruef.Eingaben {
		eingaben[e.Monat] = true
	}
	newest := ""
	for _, p := range d.Pruef.Periods {
		if p.Monat > newest && eingaben[p.Monat] && !p.Teilstand().IstTeilstand {
			newest = p.Monat
		}
	}
	bis, err := time.Parse("2006-01-02", newest)
	if err != nil || bis.Before(einzug) {
		v.SaldoGrund = "Seit dem Einzug ist noch kein Monat vollständig erfasst."
		return
	}
	if maengel := PruefeMonate(d.Pruef, einzug, bis, FixkostenBeginn(beginn, einzug, apartment.Einzug())); len(maengel) > 0 {
		v.SaldoGrund = fruehester(maengel).Text
		return
	}

	endsaldo := faltMonate(d, einzug, bis, apartment.ID, store.NewWohnungsregeln(apartment, d.Pruef.Haus)).verlauf(0).Endsaldo
	v.Saldo, v.SaldoBis = calc.NewAbschlagSaldo(endsaldo), newest
	if v.Betrag == 0 {
		return
	}
	start := bis.AddDate(0, 1, 0)
	// Ends: the twelve months add up to more than 0, so the rest shrinks.
	for rest := calc.Round2(endsaldo); rest > 0 && rest >= v.Monate[start.Month()-1].Kosten; {
		rest = calc.Round2(rest - v.Monate[start.Month()-1].Kosten)
		start = start.AddDate(0, 1, 0)
		v.NullMonate = true
	}
	v.Start = start.Format("2006-01-02")
}

// letztesAbgeschlossenesJahr is the newest year before jahrJetzt whose
// December has a complete Ablesung and a Fixkosteneingabe, 0 without one.
func letztesAbgeschlossenesJahr(d Daten, jahrJetzt int) int {
	eingaben := map[string]bool{}
	for _, e := range d.Eingaben {
		eingaben[e.Monat] = true
	}
	jahr := 0
	for _, p := range d.Periods {
		t, err := time.Parse("2006-01-02", p.Monat)
		if err == nil && t.Month() == time.December && t.Year() < jahrJetzt && t.Year() > jahr && eingaben[p.Monat] && !p.Teilstand().IstTeilstand {
			jahr = t.Year()
		}
	}
	return jahr
}
