package web

import (
	"slices"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// sichtgrenze says which months a viewer may see (#647). It comes on top of the
// rights, never instead of them. The zero value shows every month.
type sichtgrenze struct {
	ab     string // first month that shows, "" = from the start
	nichts bool   // no month shows
	// eigene is the running Mietverhaeltnis of a Mieter: of that apartment only
	// its months show. nil = no limit of its own.
	eigene *store.Mietverhaeltnis
}

// zeigt reports whether data of monat ("YYYY-MM-01") may leave the server.
// What belongs to one apartment asks zeigtWohnung instead.
func (g sichtgrenze) zeigt(monat string) bool { return !g.nichts && monat >= g.ab }

// zeigtWohnung reports whether data of the apartment in monat may leave the
// server.
func (g sichtgrenze) zeigtWohnung(id int64, monat string) bool {
	return g.zeigt(monat) && (g.eigene == nil || id != g.eigene.ApartmentID || g.eigene.Enthaelt(monat))
}

// sichtgrenze of z. A Mieter whose apartment has a running Mietverhaeltnis sees
// nothing from before it and, of that apartment, nothing after its Auszug
// either (the values of the house stay). With Mietverhaeltnisse but none running
// they see no month at all. Everybody else, and a Mieter of an apartment without
// any, sees all.
func (z Zugriff) sichtgrenze(alle []store.Mietverhaeltnis) sichtgrenze {
	if z.Rolle != store.RolleMieter {
		return sichtgrenze{}
	}
	if m, ok := store.MietverhaeltnisIm(alle, z.Wohnung, uhr().Format("2006-01")+"-01"); ok {
		return sichtgrenze{ab: m.Einzug, eigene: &m}
	}
	return sichtgrenze{nichts: slices.ContainsFunc(alle, func(m store.Mietverhaeltnis) bool { return m.ApartmentID == z.Wohnung })}
}
