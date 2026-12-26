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
	// The Wallbox blocks (#304) show what the Wohnung pays itself. Months
	// without any assignment stay with the owners and show on the
	// owner-occupied card (Wohnung 1's, if both are owner-occupied). That
	// amount is not the card's own figure: it needs the right "Wallboxen".
	if !a.Vermietet() && (a.ID == 1 || findApartment(dd.Apartments, 1).Vermietet()) && dd.zugriff.Sichtbar(entitaet{Art: entitaetWallbox}) {
		for _, pk := range bisPK {
			if y, ok := store.Abrechnungsmonat(pk.Monat).Jahr(); ok && y == dd.Jahr {
				card.wallbox.AddOhneZuordnung(pk.Monat, pk.K.Strom)
			}
		}
	}
	card.Wallboxen, card.WallboxHinweis = wallboxBloecke(card.wallbox)
	// The Saldo is cumulative, so up to the chosen month it comes from a Verlauf
	// of the months up to then.
	card.Saldo = verlauf.LatestSaldo
	if grenze != "" {
		bisOffen := bisMonat(offen, grenze, offenMonat)
		card.Saldo = buildDashboardVerlauf(a.ID, a.Name, bisPK, bisFK, bisOffen, bisSK).LatestSaldo
		offen = bisOffen
	}
	if !store.NewWohnungsregelnOhneHaus(a).Vermietung() {
		card.Saldo = nil
	}
	card.Vorlaeufig = vorlaeufigText(offen, dd.Jahr)
	return card, verlauf
}
