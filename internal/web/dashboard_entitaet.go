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

// kartenMonate are the months the Jahreskarte counts without a choice on it
// (kartenwahlStand). For a rented apartment
// with Mietverhaeltnisse those of the one the Bis-Monat belongs to, otherwise
// all. ohne says why the card states no amounts, "" = it does: the Bis-Monat
// belongs to no Mietverhaeltnis, or the viewer does not see it (#674). Then no
// month counts.
func (dd dashboardData) kartenMonate(a store.Apartment) (drin func(string) bool, ohne string) {
	// Without a Mietverhaeltnis to follow: every month the viewer sees.
	alle := func(monat string) bool { return dd.grenze.zeigtWohnung(a.ID, monat) }
	keine := func(string) bool { return false }
	bis := dd.BisMonat()
	if bis != "" && !dd.grenze.zeigtWohnung(a.ID, bis) {
		return keine, "Keine Werte für " + store.MonatLabel(bis) + "."
	}
	if !a.Vermietet() {
		return alle, ""
	}
	switch art, m := store.Monatsbesitz(dd.Mietverhaeltnisse, a, bis); art {
	case store.MonatOhneMietverhaeltnisse:
		return alle, ""
	case store.MonatImMietverhaeltnis:
		return m.Enthaelt, ""
	}
	return keine, "Kein Mietverhältnis im " + store.MonatLabel(bis) + "."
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
	card := buildKartenwahlCard(dd, offen, a, konto)
	// A choice on the card changes nothing below it.
	ohneWahl := card
	if _, ok := dd.kartenwahl[a.ID]; ok {
		dd.kartenwahl = nil
		ohneWahl = buildKartenwahlCard(dd, offen, a, konto)
	}
	card.VerlaufSaldoHilfe = ohneWahl.Saldo == nil
	return card, verlauf
}

// buildKartenwahlCard is the Jahreskarte: its own months only, up to the chosen
// one (dd.Bis), or what the choice on it says (kartenwahlStand).
func buildKartenwahlCard(dd dashboardData, offen []calc.OffenerMonat, a store.Apartment, konto saldoKonto) dashboardJahresCard {
	s := dd.kartenwahlStand(a)
	kd := s.nur(a, s.drin)
	bis := s.Grenze()
	bisPK := bisMonat(kd.PeriodenKosten, bis, pkMonat)
	bisFK := bisMonat(kd.FixkostenListe, bis, fkMonat)
	bisPosten := dashboardPosten(kd, s.wohnung)
	bisPosten.Sonderkosten = bisMonat(bisPosten.Sonderkosten, bis, skMonat)
	card := buildJahresCard(a.ID, a.Name, a.QM, a.FlurstueckGroesse, s.Jahr, bisPK, bisFK, bisPosten)
	// The badge stays the status of today.
	card.Vermietet = a.Vermietet()
	card.Ohne = s.ohne
	card.KartenwahlZeitraum = s.zeitraum
	card.KartenwahlAlles = s.alles
	// The Wallbox blocks (#304) show what is assigned to the Wohnung.
	card.Wallboxen, card.WallboxHinweis = wallboxBloecke(wohnungsLadepunkte(kd, a.ID))
	// The Saldo is cumulative over all months of the card's Mietverhaeltnis, so
	// it comes from a Verlauf of them up to the chosen month.
	switch {
	case s.alles:
		card.Saldo = dd.saldoAlles(offen, a, konto)
	case s.wohnung.Vermietet():
		card.Saldo = buildDashboardVerlauf(a.ID, a.Name, bisPK, bisFK, nil, bisPosten, konto).LatestSaldo
	}
	offenBis := bisMonat(nurMonate(offen, s.drin, offenMonat), bis, offenMonat)
	card.Vorlaeufig = vorlaeufigText(offenBis, s.Jahr)
	// An open month outside a Mietverhaeltnis never goes into the Saldo, also
	// not with "alles".
	mietDrin, _ := s.mietMonate()
	card.SaldoVorlaeufig = vorlaeufigText(nurMonate(offenBis, mietDrin, offenMonat), s.Jahr)
	return card
}
