package web

import (
	"slices"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// sichtgrenze says which months a viewer may see (#647). It comes on top of the
// rights of the matrix, never instead of them. The zero value shows every month.
type sichtgrenze struct {
	ab     string // first month that shows, "" = from the start
	nichts bool   // no month shows
}

// zeigt reports whether data of monat ("YYYY-MM-01") may leave the server.
func (g sichtgrenze) zeigt(monat string) bool { return !g.nichts && monat >= g.ab }

// sichtgrenze of z. A Mieter whose apartment has a running Mietverhaeltnis sees
// nothing from before it, with Mietverhaeltnisse but none running no month at
// all. Everybody else, and a Mieter of an apartment without any, sees all.
func (z Zugriff) sichtgrenze(alle []store.Mietverhaeltnis) sichtgrenze {
	if z.Rolle != store.RolleMieter {
		return sichtgrenze{}
	}
	if m, ok := store.LaufendesMietverhaeltnis(alle, z.Wohnung, uhr().Format("2006-01")+"-01"); ok {
		return sichtgrenze{ab: m.Einzug}
	}
	return sichtgrenze{nichts: slices.ContainsFunc(alle, func(m store.Mietverhaeltnis) bool { return m.ApartmentID == z.Wohnung })}
}
