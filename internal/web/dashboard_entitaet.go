package web

import (
	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// findApartment returns the apartment with the given id, or the zero value
// if absent (only reachable if the DB's fixed 2-apartment seed data was
// somehow removed).
func findApartment(apartments []store.Apartment, id int64) store.Apartment {
	for _, a := range apartments {
		if a.ID == id {
			return a
		}
	}
	return store.Apartment{}
}

// dashboardPosten are the items that count for the apartment: the same as in
// its Jahresabrechnung (#653). The months of a Mietverhaeltnis follow the rules
// of Vermietung also in Eigennutzung (#658).
func dashboardPosten(dd dashboardData, a store.Apartment) calc.Posten {
	p := abr.Posten(dd.Kostenpositionen, store.NewWohnungsregeln(a, dd.Haus))
	p.FixkostenJeLogik = true
	p.Sonderkosten = dd.Sonderkosten[a.ID]
	if !a.Vermietet() && !dd.Haus.StromWeiterberechnen {
		p.OhneStrom = func(monat string) bool { return store.FixkostenMietfelder(dd.Mietverhaeltnisse, a, monat) }
	}
	return p
}

// erfasst reports whether monat counts at all: from the start of recording on,
// as in the Jahresabrechnung.
func (dd dashboardData) erfasst(monat string) bool { return monat >= dd.Erfassungsbeginn }

// nur keeps the months of the apartment that drin reports.
func (dd dashboardData) nur(a store.Apartment, drin func(string) bool) dashboardData {
	dd.PeriodenKosten = nurMonate(dd.PeriodenKosten, drin, pkMonat)
	dd.FixkostenListe = nurMonate(dd.FixkostenListe, drin, fkMonat)
	dd.Sonderkosten = map[int64][]calc.MonatsSonderkosten{a.ID: nurMonate(dd.Sonderkosten[a.ID], drin, skMonat)}
	return dd
}

// kartenMonate are the months the Jahreskarte counts. For a rented apartment
// with Mietverhaeltnisse those of the one the Stichmonat belongs to, otherwise
// all. ohne says why the card states no amounts, "" = it does: the Stichmonat
// belongs to no Mietverhaeltnis, or the viewer does not see it (#662). Then no
// month counts.
func (dd dashboardData) kartenMonate(a store.Apartment) (drin func(string) bool, ohne string) {
	// Not what the viewer does not see: in Eigennutzung that is every month up
	// to the last Auszug.
	alle := func(monat string) bool { return dd.grenze.zeigtWohnung(a.ID, monat) }
	keine := func(string) bool { return false }
	stich := dd.Stichmonat()
	if stich != "" && !dd.grenze.zeigtWohnung(a.ID, stich) {
		return keine, "Keine Werte für " + store.MonatLabel(stich) + "."
	}
	if !a.Vermietet() {
		return alle, ""
	}
	switch art, m := store.Monatsbesitz(dd.Mietverhaeltnisse, a, stich); art {
	case store.MonatOhneMietverhaeltnisse:
		return alle, ""
	case store.MonatImMietverhaeltnis:
		return m.Enthaelt, ""
	}
	return keine, "Kein Mietverhältnis im " + store.MonatLabel(stich) + "."
}

// saldoKonto says in which balance a month runs: the id of its
// Mietverhaeltnis, 0 for the one over all other months. ok is false for a month
// without a balance.
type saldoKonto func(monat string) (id int64, ok bool)

// saldoKonto of an apartment: one balance per Mietverhaeltnis, none in a
// Leerstand.
func (dd dashboardData) saldoKonto(a store.Apartment) saldoKonto {
	return func(monat string) (int64, bool) {
		art, m := store.Monatsbesitz(dd.Mietverhaeltnisse, a, monat)
		return m.ID, art != store.MonatLeerstand
	}
}

// buildEntityView bundles what every apartmentID-based Dashboard
// view needs in one place anyway: the yearly-totals card, the monthly
// history, and the balance wired consistently between both (#99,
// candidate 3). Always builds the full history, even when a
// caller only needs the card (#101: no card-only mode, avoiding
// speculative generality). Only intended for the 2 apartments - Wallboxen/
// PV-Anlage have no balance concept and run via buildSimpleJahresCard/
// buildSimpleVerlauf.
func buildEntityView(dd dashboardData, offen []calc.OffenerMonat, apartmentID int64) (dashboardJahresCard, dashboardVerlaufSpalte) {
	a := findApartment(dd.Apartments, apartmentID)
	dd = dd.nur(a, dd.erfasst)
	offen = nurMonate(offen, dd.erfasst, offenMonat)
	posten := dashboardPosten(dd, a)
	konto := dd.saldoKonto(a)
	// The Verlauf keeps every month.
	verlauf := buildDashboardVerlauf(a.ID, a.Name, dd.PeriodenKosten, dd.FixkostenListe, offen, posten, konto)
	// The yearly card counts its own months only, up to the chosen one (dd.Bis).
	drin, ohne := dd.kartenMonate(a)
	kd := dd.nur(a, drin)
	grenze := dd.Grenze()
	bisPK := bisMonat(kd.PeriodenKosten, grenze, pkMonat)
	bisFK := bisMonat(kd.FixkostenListe, grenze, fkMonat)
	bisPosten := dashboardPosten(kd, a)
	bisPosten.Sonderkosten = bisMonat(bisPosten.Sonderkosten, grenze, skMonat)
	card := buildJahresCard(a.ID, a.Name, a.QM, a.FlurstueckGroesse, dd.Jahr, bisPK, bisFK, bisPosten)
	card.Vermietet = a.Vermietet()
	card.Ohne = ohne
	// The Wallbox blocks (#304) show what is assigned to the Wohnung.
	card.Wallboxen, card.WallboxHinweis = wallboxBloecke(wohnungsLadepunkte(kd, a.ID))
	// The Saldo is cumulative over all months of the card's Mietverhaeltnis, so
	// it comes from a Verlauf of them up to the chosen month.
	if a.Vermietet() {
		card.Saldo = buildDashboardVerlauf(a.ID, a.Name, bisPK, bisFK, nil, bisPosten, konto).LatestSaldo
	}
	card.Vorlaeufig = vorlaeufigText(bisMonat(nurMonate(offen, drin, offenMonat), grenze, offenMonat), dd.Jahr)
	return card, verlauf
}
