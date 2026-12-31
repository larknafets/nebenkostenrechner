package web

import (
	"slices"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// setzeTrennzeilen marks in the Monatsübersicht where a Mietverhaeltnis of its
// apartment began or ended (#678). alle are sorted by Einzug per apartment.
func (s dashboardVerlaufSpalte) setzeTrennzeilen(alle []store.Mietverhaeltnis) {
	eigene := slices.DeleteFunc(slices.Clone(alle), func(m store.Mietverhaeltnis) bool { return m.ApartmentID != s.ApartmentID })
	var neuer *dashboardMonat
	for _, e := range s.Eintraege {
		if e.Monat == nil {
			continue
		}
		// The line belongs to the newer month, so at the turn of a year it is in
		// the block of the newer one.
		if neuer != nil {
			neuer.Trennzeilen = trennzeilenZwischen(eigene, e.Monat.trennzeileMonat, neuer.trennzeileMonat)
		}
		neuer = e.Monat
	}
}

// trennzeilenZwischen are the lines between the listed months alt and neu,
// newest first. mv are the tenancies of one apartment by Einzug.
func trennzeilenZwischen(mv []store.Mietverhaeltnis, alt, neu string) (out []string) {
	for i := len(mv) - 1; i >= 0; i-- {
		m := mv[i]
		nachfolge := i+1 < len(mv) && trennzeileFolgtUnmittelbar(m, mv[i+1])
		if !nachfolge && m.Auszug >= alt && m.Auszug < neu {
			out = append(out, "Auszug "+trennzeilenName(m))
		}
		if m.Einzug > alt && m.Einzug <= neu {
			if i > 0 && trennzeileFolgtUnmittelbar(mv[i-1], m) {
				out = append(out, "Mieterwechsel: "+trennzeilenName(mv[i-1])+" → "+trennzeilenName(m))
			} else {
				out = append(out, "Einzug "+trennzeilenName(m))
			}
		}
	}
	return out
}

// trennzeileFolgtUnmittelbar reports whether neu starts in the month after alt ends.
func trennzeileFolgtUnmittelbar(alt, neu store.Mietverhaeltnis) bool {
	ende, err := time.Parse("2006-01-02", alt.Auszug)
	return err == nil && ende.AddDate(0, 1, 0).Format("2006-01-02") == neu.Einzug
}

func trennzeilenName(m store.Mietverhaeltnis) string {
	if m.Name == "" {
		return "ohne Name"
	}
	return m.Name
}
