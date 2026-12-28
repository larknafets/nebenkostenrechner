package calc

import (
	"math"
	"slices"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// StromErgebnis is the PV grid-draw allocation result for one period. See
// https://github.com/larknafets/nebenkostenrechner/issues/2 for the formula:
// the grid draw is allocated in the reverse PV order of the month (#619), so
// whoever gets the PV last is served first, each consumer capped at its own
// consumption. Whatever's left is apartment 1's household electricity
// (W1RestKWh, #279).
type StromErgebnis struct {
	NetzbezugGesamtKWh float64
	W2AnteilKWh        float64
	WPAnteilKWh        float64
	WallboxAnteilKWh   float64

	// PVReihenfolge is the order of the month, the first gets the PV first.
	PVReihenfolge store.PVReihenfolge

	// W1RestKWh is what remains of the grid draw after all consumers of the PV
	// order are served: apartment 1's household electricity (#279),
	// never negative. Apartment 1's share of the Wallbox stays in the Wallbox
	// position, so nothing is counted twice. There is no submeter for
	// apartment 1, hence no PV share for it.
	W1RestKWh float64

	// W2VerbrauchKWh is apartment 2's actual (raw) submeter consumption,
	// without the PV deduction - unlike W2AnteilKWh (the billed share, capped
	// at grid draw). Equal to W2AnteilKWh+PVAnteilW2KWh.
	W2VerbrauchKWh float64

	// PVAnteilW2KWh/PVAnteilWPKWh/PVAnteilWallboxKWh is the gap between the
	// submeter's own consumption and what the min()-cap actually attributed
	// to grid draw - since the submeters read gross consumption while grid
	// draw is net of PV self-consumption, a gap can only exist because
	// PV covered it (Ticket #50: "not attributed to grid draw (PV)").
	PVAnteilW2KWh      float64
	PVAnteilWPKWh      float64
	PVAnteilWallboxKWh float64

	// KostenW2 is the displayed cost position for apartment 2 - rounded to
	// the cent using commercial rounding (Issue #8).
	KostenW2 float64

	// KostenW1 is apartment 1's household electricity, W1RestKWh times the
	// Strompreis rounded to the cent per Ablesung (#279). No cent adjustment
	// against NetzbezugGesamtKWh times the Strompreis.
	KostenW1 float64

	// KostenWPGesamtUnrounded is the (not yet rounded) total cost of the
	// heat pump's electricity - it isn't a displayed position on its own,
	// it's the input the heating cost calculation (Ticket #7 / #16)
	// splits 70/30 between the two apartments.
	KostenWPGesamtUnrounded float64

	// KostenWallbox is the cost of the whole Zwischenzähler "Wallboxen"
	// (Ticket #67), rounded to the cent using commercial rounding (Issue
	// #8). Whether and how it is split between the apartments is decided by
	// the KostenWallboxW1/W2 fields below; unassigned, it stays purely
	// informational.
	KostenWallbox float64

	// WallboxVerteilt reports whether the Wallbox costs are assigned to the
	// apartments (#225), by the Wallbox-Zuordnung of the month (#611): with
	// "alle zu Wohnung 1", or with "je Wohnung eine" and a calculable
	// consumption of Wallbox 2. Otherwise KostenWallboxW1/W2 and
	// WallboxW1KWh/W2KWh are 0 and KostenWallbox stays informational.
	WallboxVerteilt bool
	// KostenWallboxW1/W2 always add up to KostenWallbox (to the cent) when
	// WallboxVerteilt. Wohnung 1 is the remainder, including the share not
	// attributed to grid draw.
	KostenWallboxW1 float64
	KostenWallboxW2 float64
	// WallboxW1KWh/W2KWh split WallboxAnteilKWh the same way.
	WallboxW1KWh float64
	WallboxW2KWh float64

	// WallboxZuordnung is the choice of the month (#611).
	WallboxZuordnung  store.WallboxZuordnung
	WallboxW2Gemessen bool
	Wallbox2KWh       float64
	Wallbox2Kosten    float64
	// Wallbox1PVKWh is charger 1's share of PVAnteilWallboxKWh, only with
	// WallboxW2Gemessen. It depends on the box that gets the PV first (#620):
	// what its consumption exceeds its share of the grid draw.
	Wallbox1PVKWh float64

	// WallboxEinzelPruefbar is true when both Einzelzähler have a
	// consumption, only then the plausibility check against the
	// Zwischenzähler is made. WallboxEinzelSumme is the sum of both
	// consumptions, WallboxEinzelAuffaellig says it deviates from the
	// Zwischenzähler by more than 5 % or 2 kWh, whichever is larger. Never
	// blocks anything (#225).
	WallboxEinzelPruefbar   bool
	WallboxEinzelSumme      float64
	WallboxEinzelAuffaellig bool
}

// stromEingabe is everything the electricity allocation reads: the
// period's price and its meter consumptions.
type stromEingabe struct {
	Strompreis float64
	Verbrauch  map[string]float64
	// EinzelVerbrauch holds the consumption of each optional Einzelzähler
	// that is calculable (reading in the Ablesung and the Vorperiode); a
	// missing key means "nicht berechenbar".
	EinzelVerbrauch map[string]float64
	// WallboxZuordnung is the choice of the month (#611).
	WallboxZuordnung store.WallboxZuordnung
	// PVReihenfolge is the order of the month (#619), empty the default.
	PVReihenfolge store.PVReihenfolge
	// PVWallboxZuerst is the box of the Wallboxen that gets the PV first
	// (#620), empty Wallbox 1.
	PVWallboxZuerst store.PVWallbox
}

// Plausibility thresholds for the Wallbox Einzelzähler (#225).
const (
	wallboxAbweichungProzent = 0.05
	wallboxAbweichungMinKWh  = 2.0
)

// Wallbox2Fehlt reports "je Wohnung eine" without a calculable consumption of
// Wallbox 2: its costs go to no apartment, whatever the consumption (#614). It
// is false without a result (e nil).
func (e *StromErgebnis) Wallbox2Fehlt() bool {
	return e != nil && e.WallboxZuordnung == store.WallboxJeWohnung && !e.WallboxW2Gemessen
}

// StromZuteilung is the kWh allocation alone, without price and switches: a
// pure meter value, so the Ablesung view can show the cascade while the
// Fixkosten are still missing. verbrauch holds the consumption per meter key,
// as store.Verbrauch gives it, an empty reihenfolge is the default.
func StromZuteilung(verbrauch map[string]float64, reihenfolge store.PVReihenfolge) *StromErgebnis {
	return berechneStrom(stromEingabe{Verbrauch: verbrauch, PVReihenfolge: reihenfolge})
}

// StromStufe is one consumer's step of the grid-draw allocation.
type StromStufe struct {
	Verbraucher store.PVVerbraucher
	// VerbrauchKWh is the raw submeter consumption: AnteilKWh from the grid
	// draw plus PVKWh that PV covered.
	VerbrauchKWh, AnteilKWh, PVKWh float64
	// UebrigKWh is the grid draw left after this step.
	UebrigKWh float64
}

// Stufen are the steps in the order the grid draw is allocated, the reverse of
// the PV order. What is left after the last one is W1RestKWh.
func (e *StromErgebnis) Stufen() []StromStufe {
	je := map[store.PVVerbraucher]StromStufe{
		store.PVWohnung2:    {VerbrauchKWh: e.W2VerbrauchKWh, AnteilKWh: e.W2AnteilKWh, PVKWh: e.PVAnteilW2KWh},
		store.PVWaermepumpe: {VerbrauchKWh: e.WPVerbrauchKWh(), AnteilKWh: e.WPAnteilKWh, PVKWh: e.PVAnteilWPKWh},
		store.PVWallboxen:   {VerbrauchKWh: e.WallboxVerbrauchKWh(), AnteilKWh: e.WallboxAnteilKWh, PVKWh: e.PVAnteilWallboxKWh},
	}
	uebrig := e.NetzbezugGesamtKWh
	var out []StromStufe
	for _, v := range slices.Backward(e.PVReihenfolge.Plaetze()) {
		s := je[v]
		uebrig -= s.AnteilKWh
		s.Verbraucher, s.UebrigKWh = v, uebrig
		out = append(out, s)
	}
	return out
}

// WPVerbrauchKWh and WallboxVerbrauchKWh are the raw submeter consumptions,
// like W2VerbrauchKWh: the grid share plus the share PV covered.
func (e *StromErgebnis) WPVerbrauchKWh() float64 { return e.WPAnteilKWh + e.PVAnteilWPKWh }

func (e *StromErgebnis) WallboxVerbrauchKWh() float64 {
	return e.WallboxAnteilKWh + e.PVAnteilWallboxKWh
}

// Wallbox2PVKWh is charger 2's share of PVAnteilWallboxKWh, what charger 1
// does not get. Only meaningful with WallboxW2Gemessen.
func (e *StromErgebnis) Wallbox2PVKWh() float64 {
	return e.PVAnteilWallboxKWh - e.Wallbox1PVKWh
}

// WohnungsWallboxPVKWh is the PV share of the Wallbox amount assigned to the
// apartment, 0 while nothing is assigned (WallboxVerteilt).
func (e *StromErgebnis) WohnungsWallboxPVKWh(apartmentID int64) float64 {
	switch {
	case !e.WallboxVerteilt:
		return 0
	case e.WallboxZuordnung == store.WallboxWohnung1:
		if apartmentID == 2 {
			return 0
		}
		return e.PVAnteilWallboxKWh
	case apartmentID == 2:
		return e.Wallbox2PVKWh()
	default:
		return e.Wallbox1PVKWh
	}
}

// PVGedecktKWh is the consumption of the three submeters that PV covered.
func (e *StromErgebnis) PVGedecktKWh() float64 {
	return e.PVAnteilW2KWh + e.PVAnteilWPKWh + e.PVAnteilWallboxKWh
}

// pvZaehler is the submeter of each consumer of the PV order.
var pvZaehler = map[store.PVVerbraucher]string{
	store.PVWallboxen:   "strom_wallbox",
	store.PVWaermepumpe: "strom_waermepumpe",
	store.PVWohnung2:    "strom_wohnung2",
}

// berechneStrom is the allocation itself, a pure function of its input.
func berechneStrom(in stromEingabe) *StromErgebnis {
	verbrauch := in.Verbrauch
	netzbezugGesamt := verbrauch["strom_gesamt"]
	reihenfolge := in.PVReihenfolge
	if reihenfolge == "" {
		reihenfolge = store.PVReihenfolgeStandard
	}

	// Whoever gets the PV last gets grid draw first (#619). Every step is
	// capped at the remainder before it, so the rest is never negative, also
	// for a falling meter reading (only warned about on input, it reaches this
	// point). No clamp needed (#279).
	anteil := map[store.PVVerbraucher]float64{}
	rest := netzbezugGesamt
	for _, v := range slices.Backward(reihenfolge.Plaetze()) {
		anteil[v] = min(rest, verbrauch[pvZaehler[v]])
		rest -= anteil[v]
	}
	w2Anteil, wpAnteil, wallboxAnteil := anteil[store.PVWohnung2], anteil[store.PVWaermepumpe], anteil[store.PVWallboxen]
	w1Rest := rest

	e := &StromErgebnis{
		NetzbezugGesamtKWh:      netzbezugGesamt,
		PVReihenfolge:           reihenfolge,
		W2AnteilKWh:             w2Anteil,
		WPAnteilKWh:             wpAnteil,
		WallboxAnteilKWh:        wallboxAnteil,
		W1RestKWh:               w1Rest,
		W2VerbrauchKWh:          verbrauch["strom_wohnung2"],
		PVAnteilW2KWh:           max(0, verbrauch["strom_wohnung2"]-w2Anteil),
		PVAnteilWPKWh:           max(0, verbrauch["strom_waermepumpe"]-wpAnteil),
		PVAnteilWallboxKWh:      max(0, verbrauch["strom_wallbox"]-wallboxAnteil),
		KostenW2:                Round2(w2Anteil * in.Strompreis),
		KostenW1:                Round2(w1Rest * in.Strompreis),
		KostenWPGesamtUnrounded: wpAnteil * in.Strompreis,
		KostenWallbox:           Round2(wallboxAnteil * in.Strompreis),
	}
	verteileWallbox(e, in)
	return e
}

// verteileWallbox splits the Wallbox costs between the apartments (#225,
// decision in #219) by the Wallbox-Zuordnung of the month (#611): "alle zu
// Wohnung 1" puts everything on apartment 1; with "je Wohnung eine" apartment 2
// pays charger 2, and apartment 1 carries the rest (so the sum stays
// cent-exact). With "getrennt", or without charger 2's consumption, nothing is
// assigned. The grid draw of charger 2 depends on the box that gets the PV
// first (#620): the other one is served with grid draw first.
func verteileWallbox(e *StromErgebnis, in stromEingabe) {
	w1, ok1 := in.EinzelVerbrauch[store.MeterKeyWallboxWohnung1]
	w2, ok2 := in.EinzelVerbrauch[store.MeterKeyWallboxWohnung2]

	if ok1 && ok2 {
		zwischen := in.Verbrauch["strom_wallbox"]
		e.WallboxEinzelPruefbar = true
		e.WallboxEinzelSumme = w1 + w2
		schwelle := max(wallboxAbweichungProzent*math.Abs(zwischen), wallboxAbweichungMinKWh)
		e.WallboxEinzelAuffaellig = math.Abs(e.WallboxEinzelSumme-zwischen) > schwelle
	}

	e.WallboxZuordnung = in.WallboxZuordnung
	if ok2 {
		e.WallboxW2Gemessen = true
		if in.PVWallboxZuerst == store.PVWallbox2 {
			// Charger 2 consumes what its meter shows, between 0 and the
			// block, charger 1 the rest. With a falling block meter charger 1
			// takes the negative share.
			block := in.Verbrauch["strom_wallbox"]
			verbrauch1 := block - min(max(w2, 0), max(block, 0))
			anteil1 := min(verbrauch1, e.WallboxAnteilKWh)
			e.Wallbox2KWh = e.WallboxAnteilKWh - anteil1
			e.Wallbox1PVKWh = max(0, verbrauch1-anteil1)
		} else {
			e.Wallbox2KWh = min(max(w2, 0), e.WallboxAnteilKWh)
			e.Wallbox1PVKWh = max(0, e.PVAnteilWallboxKWh-max(0, w2-e.Wallbox2KWh))
		}
		e.Wallbox2Kosten = Round2(e.Wallbox2KWh * in.Strompreis)
	}

	switch {
	case in.WallboxZuordnung == store.WallboxWohnung1:
		e.WallboxVerteilt = true
		e.KostenWallboxW1, e.WallboxW1KWh = e.KostenWallbox, e.WallboxAnteilKWh
	case in.WallboxZuordnung == store.WallboxGetrennt:
	case ok2:
		e.WallboxVerteilt = true
		e.WallboxW2KWh, e.KostenWallboxW2 = e.Wallbox2KWh, e.Wallbox2Kosten
		e.WallboxW1KWh = e.WallboxAnteilKWh - e.WallboxW2KWh
		e.KostenWallboxW1 = Round2(e.KostenWallbox - e.KostenWallboxW2)
	}
}
