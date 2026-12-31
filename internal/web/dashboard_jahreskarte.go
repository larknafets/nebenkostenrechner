package web

import (
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// dashboardJahresCard is one apartment's yearly-totals card (Issue #60
// Story 21) - fixed costs first, then Strom/Heizung/Wasser (electricity/
// heating/water), same field order the mini-bar segments use. Also feeds
// the KPI strip below the apartment switcher (VerbrauchEUR/FixkostenEUR/
// GesamtEUR), so the numbers always match between the two.
type dashboardJahresCard struct {
	ApartmentID         int64
	ApartmentName       string
	ApartmentQM         float64
	ApartmentFlurstueck float64
	PersonenSchnitt     float64
	FixkostenEUR        float64
	StromEUR            float64
	WallboxEUR          float64
	HeizungEUR          float64
	WasserEUR           float64
	VerbrauchEUR        float64
	// PVGutschriftEUR is the yearly PV-Gutschrift (#227), a positive amount
	// shown as a negative line, only ever set for apartment 1. It lowers
	// GesamtEUR but not VerbrauchEUR and is no bar segment.
	PVGutschriftEUR float64
	// HatPVGutschrift shows the PV-Gutschrift line (apartment 1), also at 0.
	HatPVGutschrift bool
	GesamtEUR       float64
	// Vorlaeufig is "vorläufig, ohne <Monate>" when the year holds a month
	// whose Ablesungen wait for their Fixkosten (#364), shown at Gesamt. "" =
	// none. SaldoVorlaeufig is the same at the Saldo, of its own months only.
	Vorlaeufig      string
	SaldoVorlaeufig string
	Segmente        []dashboardSegment

	// Vermietet picks the status badge (Wohnungsstatus). Set by
	// buildKartenwahlCard.
	Vermietet bool

	// Ohne says why the card states no amounts (kartenMonate), "" = it does.
	Ohne string

	// Kartenwahl is the selection of a Mietverhaeltnis, set by addWohnung for the
	// Vermieter alone (#676). KartenwahlZeitraum names the shown months when they
	// are not the chosen ones.
	Kartenwahl         []kartenwahlEintrag
	KartenwahlZeitraum string
	// KartenwahlAlles: the card counts every month (#677), the help says so.
	KartenwahlAlles bool
	// VerlaufSaldoHilfe: the view "Abschlag" below needs the help of the Saldo,
	// as the card without a choice has none. Set by buildEntityView.
	VerlaufSaldoHilfe bool

	// Wallboxen are the apartment's own Wallbox blocks (#304), one bar
	// "Stromkosten" in EUR and kWh per charger, WallboxHinweis names the
	// months that could not be split. Set by buildKartenwahlCard, the Wallbox no
	// longer sits in Segmente.
	Wallboxen      []dashboardSimpleCard
	WallboxHinweis string

	// PVAnteilKWh is the yearly total of StromErgebnis.PVAnteilW2KWh ("not
	// allocated to grid draw (PV)", GLOSSARY.md) - only set for apartment 2
	// (Issue #98), since apartment 1 has no own electricity meter. 0 =
	// row is hidden.
	PVAnteilKWh float64
	// NichtVereinbartEUR is the share of the Kostenpositionen without "In der
	// Abrechnung": information only, part of no sum. Only the Vermieter get it.
	NichtVereinbartEUR float64
	// HatPVAnteil shows the PV-Anteil line (apartment 2), also at 0.
	HatPVAnteil bool

	// Nebenkostenabschlag-Saldo (utility advance payment balance):
	// continuously accumulated since recording began (no yearly reset),
	// as of the latest month - see buildDashboardVerlauf, which computes
	// the balance per month; taken over from there (handleDashboard), not
	// computed here in buildJahresCard. nil = no balance calculable (see
	// AbschlagSaldo).
	Saldo *calc.AbschlagSaldo

	// Mieteinnahmen is the yearly sum of the Miete (#278), rounded to the
	// cent, shown below the Saldo. nil = no block: set only by
	// handleDashboard for a rented apartment and a logged-in user, so the
	// rent never reaches the template otherwise.
	Mieteinnahmen *float64

	// Sonderkosten is the row "Sonderkosten" (#591). nil = no row: set only by
	// addWohnung for a viewer with the right "Sonderkosten sehen" and an
	// apartment that has an entry, so the amount that is not umlegbar never
	// reaches the template otherwise.
	Sonderkosten *dashboardSonderkostenZeile
}

// dashboardSonderkostenZeile holds the two values of the row: what is already
// umgelegt (the share in the Fixkosten) and what the Vermieter:in bears (not
// umlegbar), both for the year up to the chosen month.
type dashboardSonderkostenZeile struct {
	UmgelegtEUR, VermieterEUR float64
}

// mieteinnahmen sums the Miete of the apartment over every Miete projection
// of jahr (the Abrechnungsmonat counts), rounded to the cent. Pure display
// value, it enters no calculation.
func mieteinnahmen(apartmentID int64, jahr int, eingaben []mieteMonat) float64 {
	var summe float64
	for _, e := range eingaben {
		if y, ok := store.Abrechnungsmonat(e.Monat).Jahr(); ok && y == jahr {
			summe += e.Miete[apartmentID]
		}
	}
	return calc.Round2(summe)
}

// buildJahresCard sums the given apartment's consumption and fixed costs
// over every period/entry whose date falls in jahr, and (Ticket #75)
// averages the apartment's occupant count over jahr's Fixkosteneingaben
// (exactly one per Monat, so each month weighs the same; shown with up to 2
// decimal places, 0 if the year has no entry yet).
func buildJahresCard(apartmentID int64, apartmentName string, apartmentQM, apartmentFlurstueck float64, jahr int, periodenKosten []periodKosten, fixkostenListe []fixkostenKosten, posten calc.Posten) dashboardJahresCard {
	var fix, nichtVereinbart float64
	var personenSumme float64
	var personenAnzahl int
	// Sonderkosten are one more item of the Fixkosten, the same number as in
	// the Verlauf and the Jahresabrechnung.
	for _, sk := range posten.Sonderkosten {
		if y, ok := store.Abrechnungsmonat(sk.Monat).Jahr(); ok && y == jahr {
			fix += sk.Betrag
		}
	}
	for _, fk := range fixkostenListe {
		y, ok := store.Abrechnungsmonat(fk.Monat).Jahr()
		if !ok || y != jahr {
			continue
		}
		fix += fk.Erg.KostenFor(apartmentID)
		for _, pos := range fk.Erg.Positionen {
			if !posten.ZaehltFix(pos.Key) {
				fix -= pos.KostenFor(apartmentID)
				nichtVereinbart += pos.KostenFor(apartmentID)
			}
		}
		if p, ok := fk.Personen[apartmentID]; ok {
			personenSumme += p
			personenAnzahl++
		}
	}
	var personenSchnitt float64
	if personenAnzahl > 0 {
		personenSchnitt = personenSumme / float64(personenAnzahl)
	}
	fix = calc.Round2(fix)
	// The Verbrauchskosten of the year come from calc. Only a card without
	// Strom sums the rest itself.
	kosten := make([]calc.MonatsKosten, len(periodenKosten))
	for i, pk := range periodenKosten {
		kosten[i] = calc.MonatsKosten{Monat: pk.Monat, Kosten: pk.K}
	}
	monate := calc.Verbrauchsmonate(apartmentID, kosten)
	imJahr := func(monat string) bool {
		y, ok := store.Abrechnungsmonat(monat).Jahr()
		return ok && y == jahr
	}
	summe := calc.SummeVerbrauch(monate, imJahr)
	strom := calc.SummeVerbrauch(monate, func(monat string) bool { return imJahr(monat) && posten.ZaehltStrom(monat) }).Strom
	wallbox, heizung, wasser, gutschrift := summe.Wallbox, summe.Heizung, summe.Wasser, summe.PVGutschrift
	verbrauch := calc.Round2(strom + wallbox + heizung + wasser)
	brutto := calc.Round2(verbrauch + fix)
	gesamt := calc.Round2(brutto - gutschrift)

	segs := []dashboardSegment{{Farbe: "fix", Label: "Fixkosten", Kosten: fix}}
	if posten.Strom {
		segs = append(segs, dashboardSegment{Farbe: "strom", Label: "Strom", Kosten: strom})
	}
	segs = append(segs,
		dashboardSegment{Farbe: "heizung", Label: "Heizung/Ww", Kosten: heizung},
		dashboardSegment{Farbe: "wasser", Label: "Wasser", Kosten: wasser},
	)
	// The bar shows the consumption categories only: the Fixkosten grow too
	// fast and crowd out the consumption (they stay a chip and in the total).
	// The Wallbox has its own block (#304), so it is no segment either. The
	// segments add up to 100% of what the bar shows, the Fixkosten segment
	// (first) gets no width.
	setSegmentPct(segs[1:], calc.Round2(strom+heizung+wasser))

	// Which lines the card carries comes from the Wohnungsanteil, not from the
	// data: an empty Kosten tells it without a period.
	zeilen := calc.Kosten{Strom: &calc.StromErgebnis{}, Wasser: &calc.WasserErgebnis{}, Heizung: &calc.HeizungErgebnis{}}.Anteil(apartmentID)

	return dashboardJahresCard{
		HatPVGutschrift: zeilen.HatPVGutschrift, HatPVAnteil: zeilen.HatPVAnteil,
		ApartmentID: apartmentID, ApartmentName: apartmentName, ApartmentQM: apartmentQM,
		ApartmentFlurstueck: apartmentFlurstueck, PersonenSchnitt: personenSchnitt,
		FixkostenEUR: fix, StromEUR: strom, WallboxEUR: wallbox, HeizungEUR: heizung, WasserEUR: wasser,
		VerbrauchEUR: verbrauch, PVGutschriftEUR: gutschrift, GesamtEUR: gesamt, Segmente: segs,
		PVAnteilKWh: summe.PVAnteilKWh, NichtVereinbartEUR: calc.Round2(nichtVereinbart),
	}
}
