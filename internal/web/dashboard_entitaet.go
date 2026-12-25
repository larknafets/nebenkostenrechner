package web

import (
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
	verlauf := buildDashboardVerlauf(a.ID, a.Name, dd.PeriodenKosten, dd.FixkostenListe, offen, dd.Sonderkosten[a.ID])
	// The yearly card runs up to the chosen month (dd.Bis), the Verlauf keeps
	// every month.
	grenze := dd.Grenze()
	bisPK := bisMonat(dd.PeriodenKosten, grenze, pkMonat)
	bisFK := bisMonat(dd.FixkostenListe, grenze, fkMonat)
	bisSK := bisMonat(dd.Sonderkosten[a.ID], grenze, skMonat)
	card := buildJahresCard(a.ID, a.Name, a.QM, a.FlurstueckGroesse, dd.Jahr, bisPK, bisFK, bisSK)
	card.Vermietet = a.Vermietet()
	// The Wallbox blocks (#304) show only when the Wohnung carries the
	// Wallbox in its Abrechnung. What nobody else is billed for stays with the
	// owners and shows on the owner-occupied card: a charger that is not passed
	// on to its rented Wohnung, and months without any assignment (Wohnung 1's
	// card, if both are owner-occupied). Totals and Saldo stay untouched (every
	// card's sums keep its own charger). Both are not the card's own figures:
	// they need the right "Wallboxen", a charger also shows with the right for
	// its Wohnung.
	haus := store.Haus{WallboxWeiterberechnen: dd.WallboxWeiterberechnen}
	regeln := store.NewWohnungsregeln(a, haus)
	if regeln.AbrechnungWallbox() {
		hausRecht := dd.zugriff.Sichtbar(entitaet{Art: entitaetWallbox})
		nimmtRest := hausRecht && !a.Vermietet() && (a.ID == 1 || findApartment(dd.Apartments, 1).Vermietet())
		for _, pk := range bisPK {
			if y, ok := store.Abrechnungsmonat(pk.Monat).Jahr(); !ok || y != dd.Jahr {
				continue
			}
			for _, andere := range dd.Apartments {
				if andere.ID != a.ID && !store.NewWohnungsregeln(andere, haus).AbrechnungWallbox() &&
					(hausRecht || dd.zugriff.Sichtbar(wohnungEntitaet(andere.ID))) {
					card.wallbox.add(andere.ID, pk.Monat, pk.K.Strom)
				}
			}
			if nimmtRest {
				card.wallbox.addOhneZuordnung(pk.Monat, pk.K.Strom)
			}
		}
		card.Wallboxen, card.WallboxHinweis = card.wallbox.bloecke()
	}
	// The Saldo is cumulative, so up to the chosen month it comes from a Verlauf
	// of the months up to then.
	card.Saldo = verlauf.LatestSaldo
	if grenze != "" {
		bisOffen := bisMonat(offen, grenze, offenMonat)
		card.Saldo = buildDashboardVerlauf(a.ID, a.Name, bisPK, bisFK, bisOffen, bisSK).LatestSaldo
		offen = bisOffen
	}
	if !regeln.DashboardSaldo() {
		card.Saldo = nil
	}
	card.Vorlaeufig = vorlaeufigText(offen, dd.Jahr)
	return card, verlauf
}
