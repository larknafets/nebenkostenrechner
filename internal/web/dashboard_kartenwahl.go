package web

import (
	"net/url"
	"slices"
	"strconv"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Vermieter:in picks per apartment the Mietverhaeltnis its Jahreskarte
// shows (#676). The choice is in the address only and changes nothing else.

// kartenwahlName is the parameter of the apartment in the address.
func kartenwahlName(apartmentID int64) string {
	return "kartenwahl" + strconv.FormatInt(apartmentID, 10)
}

// kartenwahlAus reads the choices from the address. An unknown value and the
// Mietverhaeltnis of another apartment pick nothing.
func kartenwahlAus(q url.Values, alle []store.Mietverhaeltnis) map[int64]store.Mietverhaeltnis {
	out := map[int64]store.Mietverhaeltnis{}
	for _, m := range alle {
		if q.Get(kartenwahlName(m.ApartmentID)) == strconv.FormatInt(m.ID, 10) {
			out[m.ApartmentID] = m
		}
	}
	return out
}

// kartenwahlEintrag is one Mietverhaeltnis of the selection on a card.
type kartenwahlEintrag struct {
	ID       int64
	Text     string
	Gewaehlt bool
}

// kartenwahlEintraege are the Mietverhaeltnisse to pick from, none without any.
func (dd dashboardData) kartenwahlEintraege(apartmentID int64) (out []kartenwahlEintrag) {
	for _, m := range dd.Mietverhaeltnisse {
		if m.ApartmentID == apartmentID {
			out = append(out, kartenwahlEintrag{ID: m.ID, Text: mietverhaeltnisText(m), Gewaehlt: dd.kartenwahl[apartmentID].ID == m.ID})
		}
	}
	return out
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
}

// kartenwahlStand is the chosen year up to the Bis-Monat of the picked
// Mietverhaeltnis. Without a month there, its last year with data.
func (dd dashboardData) kartenwahlStand(a store.Apartment) kartenwahlStand {
	m, gewaehlt := dd.kartenwahl[a.ID]
	if !gewaehlt {
		drin, ohne := dd.kartenMonate(a)
		return kartenwahlStand{dashboardData: dd, wohnung: a, drin: drin, ohne: ohne}
	}
	a.Status = store.StatusVermietet
	s := kartenwahlStand{dashboardData: dd, wohnung: a, drin: m.Enthaelt}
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
	for id, m := range dd.kartenwahl {
		q.Set(kartenwahlName(id), strconv.FormatInt(m.ID, 10))
	}
	return q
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
	for id, m := range dd.kartenwahl {
		q.Set(kartenwahlName(id), strconv.FormatInt(m.ID, 10))
	}
	return "?" + q.Encode()
}
