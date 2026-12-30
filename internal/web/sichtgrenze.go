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
	// fremd narrows single apartments with Mietverhaeltnisse to what is not
	// foreign to the viewer: the own apartment to the running one (sichtgrenze),
	// the others as mitFremden says. A nil func: no month at all.
	fremd map[int64]func(monat string) bool
}

// zeigt reports whether data of monat ("YYYY-MM-01") may leave the server.
// What belongs to one apartment asks zeigtWohnung instead.
func (g sichtgrenze) zeigt(monat string) bool { return !g.nichts && monat >= g.ab }

// zeigtWohnung reports whether data of the apartment in monat may leave the
// server.
func (g sichtgrenze) zeigtWohnung(id int64, monat string) bool {
	nur, begrenzt := g.fremd[id]
	return g.zeigt(monat) && (!begrenzt || nur != nil && nur(monat))
}

// zeigtObjekt is zeigt for Sonderkosten of the Objekt.
func (g sichtgrenze) zeigtObjekt(objekt, monat string) bool {
	if id, ok := sonderkostenWohnung(objekt); ok {
		return g.zeigtWohnung(id, monat)
	}
	return g.zeigt(monat)
}

// wohnungFremdLeer reports whether nothing of the apartment shows at all: it is
// not the viewer's and stands empty.
func (g sichtgrenze) wohnungFremdLeer(id int64) bool {
	nur, begrenzt := g.fremd[id]
	return begrenzt && nur == nil
}

// mitFremden adds to g the limits of the apartments z does not live in (#662):
// of one with Mietverhaeltnisse the visitor and the other apartment see the
// running one only, in a Leerstand nothing, in Eigennutzung the months after
// the last Auszug.
func (g sichtgrenze) mitFremden(z Zugriff, apartments []store.Apartment, alle []store.Mietverhaeltnis) sichtgrenze {
	if z.Rolle != store.RolleMieter && z.Rolle != store.RolleNichtAngemeldet {
		return g
	}
	heute := uhr().Format("2006-01") + "-01"
	if g.fremd == nil {
		g.fremd = map[int64]func(string) bool{}
	}
	for _, a := range apartments {
		if z.Rolle == store.RolleMieter && a.ID == z.Wohnung {
			continue
		}
		switch art, m := store.Monatsbesitz(alle, a, heute); art {
		case store.MonatImMietverhaeltnis:
			g.fremd[a.ID] = m.Enthaelt
		case store.MonatLeerstand:
			g.fremd[a.ID] = nil
		case store.MonatEigennutzung:
			var letzterAuszug string
			for _, m := range alle {
				if m.ApartmentID == a.ID && m.Auszug < heute {
					letzterAuszug = max(letzterAuszug, m.Auszug)
				}
			}
			g.fremd[a.ID] = func(monat string) bool {
				art, _ := store.Monatsbesitz(alle, a, monat)
				return art == store.MonatEigennutzung && monat > letzterAuszug
			}
		}
	}
	return g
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
	if m, ok := store.LaufendesMietverhaeltnis(alle, z.Wohnung, uhr().Format("2006-01")+"-01"); ok {
		return sichtgrenze{ab: m.Einzug, fremd: map[int64]func(string) bool{z.Wohnung: m.Enthaelt}}
	}
	return sichtgrenze{nichts: slices.ContainsFunc(alle, func(m store.Mietverhaeltnis) bool { return m.ApartmentID == z.Wohnung })}
}
