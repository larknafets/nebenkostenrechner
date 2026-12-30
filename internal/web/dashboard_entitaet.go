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
// its Jahresabrechnung (#653).
func dashboardPosten(dd dashboardData, a store.Apartment) calc.Posten {
	p := abr.Posten(dd.Kostenpositionen, store.NewWohnungsregeln(a, dd.Haus))
	p.FixkostenJeLogik = true
	p.Sonderkosten = dd.Sonderkosten[a.ID]
	return p
}

// abrechnungsBeginn is the first month that counts for the apartment, as in its
// Jahresabrechnung: the start of recording, for a rented apartment the move-in
// if that is later.
func (dd dashboardData) abrechnungsBeginn(a store.Apartment) string {
	return max(dd.Erfassungsbeginn, a.Einzug())
}

// abBeginn keeps the months from abrechnungsBeginn on.
func (dd dashboardData) abBeginn(a store.Apartment) dashboardData {
	von := dd.abrechnungsBeginn(a)
	dd.PeriodenKosten = abMonat(dd.PeriodenKosten, von, pkMonat)
	dd.FixkostenListe = abMonat(dd.FixkostenListe, von, fkMonat)
	dd.Sonderkosten = map[int64][]calc.MonatsSonderkosten{a.ID: abMonat(dd.Sonderkosten[a.ID], von, skMonat)}
	return dd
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
	dd = dd.abBeginn(a)
	offen = abMonat(offen, dd.abrechnungsBeginn(a), offenMonat)
	posten := dashboardPosten(dd, a)
	verlauf := buildDashboardVerlauf(a.ID, a.Name, dd.PeriodenKosten, dd.FixkostenListe, offen, posten)
	// The yearly card runs up to the chosen month (dd.Bis), the Verlauf keeps
	// every month.
	grenze := dd.Grenze()
	bisPK := bisMonat(dd.PeriodenKosten, grenze, pkMonat)
	bisFK := bisMonat(dd.FixkostenListe, grenze, fkMonat)
	bisPosten := posten
	bisPosten.Sonderkosten = bisMonat(posten.Sonderkosten, grenze, skMonat)
	card := buildJahresCard(a.ID, a.Name, a.QM, a.FlurstueckGroesse, dd.Jahr, bisPK, bisFK, bisPosten)
	card.Vermietet = a.Vermietet()
	// The Wallbox blocks (#304) show what is assigned to the Wohnung.
	card.Wallboxen, card.WallboxHinweis = wallboxBloecke(wohnungsLadepunkte(dd, a.ID))
	// The Saldo is cumulative, so up to the chosen month it comes from a Verlauf
	// of the months up to then.
	card.Saldo = verlauf.LatestSaldo
	if grenze != "" {
		bisOffen := bisMonat(offen, grenze, offenMonat)
		card.Saldo = buildDashboardVerlauf(a.ID, a.Name, bisPK, bisFK, bisOffen, bisPosten).LatestSaldo
		offen = bisOffen
	}
	if !store.NewWohnungsregelnOhneHaus(a).Vermietung() {
		card.Saldo = nil
	}
	card.Vorlaeufig = vorlaeufigText(offen, dd.Jahr)
	return card, verlauf
}
