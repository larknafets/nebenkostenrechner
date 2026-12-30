package web

import (
	"slices"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// sichtbareWohnung is one visible apartment: its Jahreskarte and Verlauf.
type sichtbareWohnung struct {
	Card    dashboardJahresCard
	Verlauf dashboardVerlaufSpalte
}

// sichtbarerSimple is the card and the Verlauf of Wallboxen or PV-Anlage.
type sichtbarerSimple struct {
	Card    dashboardSimpleCard
	Verlauf dashboardSimpleSpalte
}

// ansicht is the fully filtered view for one Zugriff: what is not
// visible to them is not in it, so the rest of the data never reaches a
// template (server-side hiding in the template would leave it in the HTML).
type ansicht struct {
	// Cards and VerlaufSpalten hold the visible apartments in the same order.
	Cards          []dashboardJahresCard
	VerlaufSpalten []dashboardVerlaufSpalte
	// Haus lists the visible whole-house entries in the order of the cards
	// and the dropdown (after the apartments): Wärmepumpe, Wallboxen, PV-Anlage.
	// What a role does not see is not in it. The order is set only in
	// sichtbareAnsicht.
	Haus []sichtbarerSimple
	// WallboxAusgelassen: the viewer may see the Wallbox series, but it is left out
	// for lack of values (NurMitWert), so an empty view does not mean no right.
	WallboxAusgelassen bool
	// WohnungAusgelassen: the viewer has the right for an apartment, but it
	// stands empty, so nothing of it shows (#662).
	WohnungAusgelassen bool
}

// entitaetArt is the kind of one entity of the Dashboard: an apartment or
// one of the whole-house series.
type entitaetArt int

const (
	// entitaetWohnung is an apartment, identified by entitaet.ApartmentID.
	entitaetWohnung entitaetArt = iota
	entitaetWallbox
	entitaetWP
	entitaetPV
)

// entitaet names one of the 5 entities (Wohnung 1/2, Wallboxen, Wärmepumpe, PV-Anlage).
type entitaet struct {
	Art         entitaetArt
	ApartmentID int64 // only for entitaetWohnung
}

func wohnungEntitaet(id int64) entitaet {
	return entitaet{Art: entitaetWohnung, ApartmentID: id}
}

// sichtbareWohnungPerID returns the apartment with the given id from
// apartments if z may see it (Zugriff.Sichtbar). The match is by id, never by
// position; ok is false for an unknown id and for an apartment z may not see.
// Pages use it to filter apartments server-side before a template gets them.
func sichtbareWohnungPerID(z Zugriff, apartments []store.Apartment, id int64) (store.Apartment, bool) {
	if !z.Sichtbar(wohnungEntitaet(id)) {
		return store.Apartment{}, false
	}
	for _, a := range apartments {
		if a.ID == id {
			return a, true
		}
	}
	return store.Apartment{}, false
}

// sichtbareWohnungen returns the apartments z may see, in the order of
// apartments, each checked by id through sichtbareWohnungPerID.
func sichtbareWohnungen(z Zugriff, apartments []store.Apartment) []store.Apartment {
	var sichtbar []store.Apartment
	for _, k := range apartments {
		if a, ok := sichtbareWohnungPerID(z, apartments, k.ID); ok {
			sichtbar = append(sichtbar, a)
		}
	}
	return sichtbar
}

// rechtFuer is the right that lets a Mieter or a visitor who is not logged in
// see e; ok is false for an entity no right exists for.
func (e entitaet) rechtFuer() (recht store.Recht, ok bool) {
	switch e.Art {
	case entitaetWP:
		return store.RechtWaermepumpe, true
	case entitaetWallbox:
		return store.RechtWallboxen, true
	case entitaetPV:
		return store.RechtPVAnlage, true
	case entitaetWohnung:
		return store.WohnungRecht(e.ApartmentID)
	}
	return "", false
}

// sichtbareAnsicht decides the visibility for z and calls the builders (kept
// apart, ADR 0002) for what stays visible. miete is read only when z may see
// the Miete (#278); it is ignored otherwise, so the caller may pass nil.
func sichtbareAnsicht(z Zugriff, dd dashboardData, miete []mieteMonat, offen []calc.OffenerMonat) ansicht {
	var v ansicht
	for _, a := range dd.Apartments {
		switch {
		case !z.Sichtbar(wohnungEntitaet(a.ID)):
		case dd.grenze.wohnungFremdLeer(a.ID):
			v.WohnungAusgelassen = true
		default:
			v.addWohnung(z, dd, a, miete, offen)
		}
	}
	// The one place that fixes the order of the whole-house cards and dropdown
	// entries.
	for _, h := range []struct {
		art    entitaetArt
		series simpleSeries
	}{{entitaetWP, wpSeries}, {entitaetWallbox, wallboxSeries}, {entitaetPV, pvSeries}} {
		if !z.Sichtbar(entitaet{Art: h.art}) {
			continue
		}
		s := buildSichtbarerSimple(h.series, dd)
		if h.series.NurMitWert && len(s.Verlauf.Eintraege) == 0 {
			v.WallboxAusgelassen = true
			continue
		}
		// Wallbox 1 is the sum less Wallbox 2, so single values need both
		// Wohnungen.
		if h.art == entitaetWallbox && z.Sichtbar(wohnungEntitaet(1)) && z.Sichtbar(wohnungEntitaet(2)) {
			s.Card.Bloecke = wallboxenBloecke(dd)
		}
		v.Haus = append(v.Haus, s)
	}
	return v
}

// addWohnung builds card and Verlauf of one visible apartment.
func (v *ansicht) addWohnung(z Zugriff, dd dashboardData, a store.Apartment, miete []mieteMonat, offen []calc.OffenerMonat) {
	dd.zugriff = z
	// Nothing of a month the viewer does not see of this apartment (#662).
	zeigt := func(monat string) bool { return dd.grenze.zeigtWohnung(a.ID, monat) }
	dd = dd.nur(a, dd.erfasst).nur(a, zeigt)
	miete = nurMonate(miete, zeigt, mieteMonatKey)
	offen = nurMonate(offen, zeigt, offenMonat)
	drin, _ := dd.kartenMonate(a)
	card, verlauf := buildEntityView(dd, offen, a.ID)
	// The amount that does not count is information for the Vermieter only.
	if !z.Vermieter {
		card.NichtVereinbartEUR = 0
	}
	// Miete (#278, #311, #549): only for a rented apartment and a viewer whose
	// cell for this card (own or foreign apartment) has the
	// right, so the rent stays out of the view otherwise.
	if store.NewWohnungsregelnOhneHaus(a).Vermietung() && z.Darf(store.RechtMiete, a.ID) {
		summe := mieteinnahmen(a.ID, dd.Jahr, bisMonat(nurMonate(miete, drin, mieteMonatKey), dd.Grenze(), mieteMonatKey))
		if card.Ohne == "" {
			card.Mieteinnahmen = &summe
		}
	}
	if z.Darf(store.RechtSonderkostenJahreskarte, a.ID) {
		card.Sonderkosten = sonderkostenZeile(dd, a, drin)
	}
	if !z.Darf(store.RechtEinmalzahlung, a.ID) {
		verlauf.ohneEinmalzahlung()
	}
	v.Cards = append(v.Cards, card)
	v.VerlaufSpalten = append(v.VerlaufSpalten, verlauf)
}

func buildSichtbarerSimple(s simpleSeries, dd dashboardData) sichtbarerSimple {
	return sichtbarerSimple{
		Card:    buildSimpleJahresCard(s, dd.Jahr, bisMonat(dd.PeriodenKosten, dd.Grenze(), pkMonat)),
		Verlauf: buildSimpleVerlauf(s, dd.PeriodenKosten),
	}
}

// Wohnung returns the visible apartment with the given id.
func (v ansicht) Wohnung(id int64) (sichtbareWohnung, bool) {
	for i, c := range v.Cards {
		if c.ApartmentID == id {
			return sichtbareWohnung{Card: c, Verlauf: v.VerlaufSpalten[i]}, true
		}
	}
	return sichtbareWohnung{}, false
}

// sonderkostenZeile builds the row Sonderkosten of one apartment for the year
// up to the chosen month (#591), of the months drin reports; nil when the
// apartment has no entry in them. A not
// umlegbar entry counts once its month is selectable, it creates none itself.
func sonderkostenZeile(dd dashboardData, a store.Apartment, drin func(string) bool) *dashboardSonderkostenZeile {
	inJahr := func(monat string) bool {
		y, ok := store.Abrechnungsmonat(monat).Jahr()
		return ok && y == dd.Jahr && drin(monat)
	}
	var umgelegt float64
	var n int
	for _, sk := range bisMonat(dd.Sonderkosten[a.ID], dd.Grenze(), skMonat) {
		if inJahr(sk.Monat) {
			umgelegt += sk.Betrag
			n++
		}
	}
	grenze := dd.Grenze()
	vermieter, m := calc.NichtUmlegbar(dd.sonderkostenAlle, a.ID, func(monat string) bool {
		return inJahr(monat) && slices.Contains(dd.Monate, monat) && (grenze == "" || monat <= grenze)
	})
	if n+m == 0 {
		return nil
	}
	return &dashboardSonderkostenZeile{UmgelegtEUR: calc.Round2(umgelegt), VermieterEUR: vermieter}
}
