package web

import (
	"net/url"
	"slices"
	"strconv"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Vermieter:in picks per apartment what its Jahreskarte shows: a
// Mietverhaeltnis (#676) or "alles" (#677). The choice is in the address only and
// changes nothing else. In dashboardData.kartenwahl the zero Mietverhaeltnis
// stands for "alles".

// kartenwahlName is the parameter of the apartment in the address.
func kartenwahlName(apartmentID int64) string {
	return "kartenwahl" + strconv.FormatInt(apartmentID, 10)
}

const kartenwahlAlles = "alles"

// kartenwahlWert is the choice as it stands in the address.
func kartenwahlWert(m store.Mietverhaeltnis) string {
	if m.ID == 0 {
		return kartenwahlAlles
	}
	return strconv.FormatInt(m.ID, 10)
}

// kartenwahlAus reads the choices from the address. An unknown value and the
// Mietverhaeltnis of another apartment pick nothing.
func kartenwahlAus(q url.Values, alle []store.Mietverhaeltnis) map[int64]store.Mietverhaeltnis {
	out := map[int64]store.Mietverhaeltnis{}
	for _, m := range alle {
		switch q.Get(kartenwahlName(m.ApartmentID)) {
		case kartenwahlWert(m):
			out[m.ApartmentID] = m
		case kartenwahlAlles:
			out[m.ApartmentID] = store.Mietverhaeltnis{}
		}
	}
	return out
}

// kartenwahlEintrag is one entry of the selection on a card.
type kartenwahlEintrag struct {
	Wert     string
	Text     string
	Gewaehlt bool
}

// kartenwahlEintraege are "alles" and the Mietverhaeltnisse to pick from, none
// without any.
func (dd dashboardData) kartenwahlEintraege(apartmentID int64) (out []kartenwahlEintrag) {
	gewaehlt, ok := dd.kartenwahl[apartmentID]
	for _, m := range dd.Mietverhaeltnisse {
		if m.ApartmentID == apartmentID {
			out = append(out, kartenwahlEintrag{Wert: kartenwahlWert(m), Text: mietverhaeltnisText(m), Gewaehlt: gewaehlt.ID == m.ID})
		}
	}
	if len(out) == 0 {
		return nil
	}
	alles := kartenwahlEintrag{Wert: kartenwahlAlles, Text: "Alle Monate zusammen", Gewaehlt: ok && gewaehlt.ID == 0}
	return append([]kartenwahlEintrag{alles}, out...)
}

// kartenwahlStand is what one Jahreskarte stands on.
type kartenwahlStand struct {
	// dashboardData carries the year and the Bis-Monat of the card.
	dashboardData
	// wohnung is rented for a picked Mietverhaeltnis, whatever its status today.
	wohnung store.Apartment
	// drin are the months the card counts, ohne see kartenMonate.
	drin func(string) bool
	ohne string
	// zeitraum names the shown months when they are not the chosen ones.
	zeitraum string
	// alles: every month counts, each with its own rules.
	alles bool
}

// kartenwahlStand is the chosen year up to the Bis-Monat of the picked
// Mietverhaeltnis. Without a month there, its last year with data.
func (dd dashboardData) kartenwahlStand(a store.Apartment) kartenwahlStand {
	m, gewaehlt := dd.kartenwahl[a.ID]
	if !gewaehlt {
		drin, ohne := dd.kartenMonate(a)
		return kartenwahlStand{dashboardData: dd, wohnung: a, drin: drin, ohne: ohne}
	}
	if m.ID == 0 {
		return kartenwahlStand{dashboardData: dd, wohnung: a, drin: func(string) bool { return true }, alles: true}
	}
	s := kartenwahlStand{dashboardData: dd, wohnung: a.AlsVermietet(), drin: m.Enthaelt}
	monate := nurMonate(dd.Monate, func(monat string) bool { return m.Enthaelt(monat) && dd.erfasst(monat) }, func(monat string) string { return monat })
	bis := dd.Grenze()
	switch {
	case len(monate) == 0:
		s.drin = func(string) bool { return false }
		s.ohne = "Noch keine Daten für dieses Mietverhältnis."
	case !slices.ContainsFunc(monateImJahr(monate, dd.Jahr), func(monat string) bool { return bis == "" || monat <= bis }):
		s.monatsauswahl = neueMonatsauswahl(monate, wunsch{}, dd.Jahr)
		von, letzter := s.BisMonate[len(s.BisMonate)-1], s.BisMonate[0]
		s.zeitraum = "Zeigt " + store.MonatLabel(von)
		if von != letzter {
			s.zeitraum += " bis " + store.MonatLabel(letzter)
		}
		s.zeitraum += "."
	}
	return s
}

// bisGrenze is what the card sums: its months up to the chosen one.
func (s kartenwahlStand) bisGrenze() (dashboardData, []periodKosten, []fixkostenKosten, calc.Posten) {
	kd := s.nur(s.wohnung, s.drin)
	bis := s.Grenze()
	posten := dashboardPosten(kd, s.wohnung)
	posten.Sonderkosten = bisMonat(posten.Sonderkosten, bis, skMonat)
	return kd, bisMonat(kd.PeriodenKosten, bis, pkMonat), bisMonat(kd.FixkostenListe, bis, fkMonat), posten
}

// saldo is the Saldo of the card, cumulative over all its months up to the
// chosen one and not only those of the year. nil for an apartment that is not
// rented.
func (s kartenwahlStand) saldo(konto saldoKonto) *calc.AbschlagSaldo {
	if !s.wohnung.Vermietet() {
		return nil
	}
	_, pk, fk, posten := s.bisGrenze()
	return letzterSaldo(monatswerte(s.wohnung.ID, pk, fk, posten), konto)
}

// mietMonate are the months of the card whose Miete counts, vermietung whether
// it shows a Miete at all (#278). With "alles" the month decides: none in a
// Leerstand or Eigennutzung (#677).
func (s kartenwahlStand) mietMonate() (drin func(string) bool, vermietung bool) {
	vermietung = store.NewWohnungsregelnOhneHaus(s.wohnung).Vermietung()
	if !s.alles {
		return s.drin, vermietung
	}
	drin = func(monat string) bool { return store.FixkostenMietfelder(s.Mietverhaeltnisse, s.wohnung, monat) }
	return drin, vermietung || slices.ContainsFunc(bisMonat(s.BisMonate, s.Grenze(), func(m string) string { return m }), drin)
}

// saldoAlles is the Saldo of "alles": the sum over the Mietverhaeltnisse with
// months in the shown range, each as on its own choice. nil without one.
func (dd dashboardData) saldoAlles(a store.Apartment, konto saldoKonto) *calc.AbschlagSaldo {
	var summe float64
	var hat bool
	for _, m := range dd.Mietverhaeltnisse {
		if m.ApartmentID != a.ID {
			continue
		}
		dd.kartenwahl = map[int64]store.Mietverhaeltnis{a.ID: m}
		// Its own choice would show another range or none: no month in this one.
		s := dd.kartenwahlStand(a)
		if s.zeitraum != "" || s.ohne != "" {
			continue
		}
		if saldo := s.saldo(konto); saldo != nil {
			summe += saldo.Wert()
			hat = true
		}
	}
	if !hat {
		return nil
	}
	return calc.NewAbschlagSaldo(calc.Round2(summe))
}

// kartenwahlFelder are the parameters of the page as shown, for the links that
// change year or Bis-Monat and for the selections.
func (dd dashboardData) kartenwahlFelder() url.Values {
	q := url.Values{}
	if dd.Jahr != dd.NeuesJahr {
		q.Set("jahr", strconv.Itoa(dd.Jahr))
	}
	if dd.Bis != "" {
		q.Set("bis", dd.Bis)
	}
	dd.setzeKartenwahl(q)
	return q
}

// setzeKartenwahl puts the choices into the parameters of an address.
func (dd dashboardData) setzeKartenwahl(q url.Values) {
	for id, m := range dd.kartenwahl {
		q.Set(kartenwahlName(id), kartenwahlWert(m))
	}
}

// kartenwahlLink adds the choices to a link of the timeline or a year arrow
// ("" = no link).
func (dd dashboardData) kartenwahlLink(link string) string {
	if link == "" || len(dd.kartenwahl) == 0 {
		return link
	}
	u, err := url.Parse(link)
	if err != nil {
		return link
	}
	q := u.Query()
	dd.setzeKartenwahl(q)
	return "?" + q.Encode()
}
