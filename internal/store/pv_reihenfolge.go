package store

import (
	"slices"
	"strings"
)

// PVVerbraucher is one of the consumers whose place in the PV order can be
// chosen (#619). Apartment 1 is not one of them: it has no submeter and always
// gets what is left of the grid draw.
type PVVerbraucher string

const (
	// PVWallboxen is the Zwischenzähler "Wallboxen", both boxes as one block.
	PVWallboxen   PVVerbraucher = "wallboxen"
	PVWaermepumpe PVVerbraucher = "waermepumpe"
	PVWohnung2    PVVerbraucher = "wohnung2"
)

// PVVerbraucherAlle are the consumers in the default order.
var PVVerbraucherAlle = []PVVerbraucher{PVWallboxen, PVWaermepumpe, PVWohnung2}

// Label is the German name of the consumer.
func (v PVVerbraucher) Label() string {
	switch v {
	case PVWallboxen:
		return "Wallboxen"
	case PVWaermepumpe:
		return "Wärmepumpe"
	case PVWohnung2:
		return "Wohnung 2"
	}
	return ""
}

// PVReihenfolge says who gets the PV first in the month of a Fixkosteneingabe:
// all of PVVerbraucherAlle, each once, joined by "|" (also the stored form).
type PVReihenfolge string

// PVReihenfolgeStandard is the order of an empty field, of a new database and
// of every Eingabe from before the setting.
const PVReihenfolgeStandard PVReihenfolge = "wallboxen|waermepumpe|wohnung2"

// NeuePVReihenfolge joins the places, first place first. The result is only
// valid (Gueltig) with each consumer once.
func NeuePVReihenfolge(plaetze ...PVVerbraucher) PVReihenfolge {
	teile := make([]string, len(plaetze))
	for i, v := range plaetze {
		teile[i] = string(v)
	}
	return PVReihenfolge(strings.Join(teile, "|"))
}

// Plaetze returns the consumers, the first to get PV first. An empty order is
// PVReihenfolgeStandard.
func (r PVReihenfolge) Plaetze() []PVVerbraucher {
	var out []PVVerbraucher
	for teil := range strings.SplitSeq(string(r.OderVorgabe()), "|") {
		out = append(out, PVVerbraucher(teil))
	}
	return out
}

// Gueltig reports whether r names each consumer exactly once.
func (r PVReihenfolge) Gueltig() bool {
	if r == "" {
		return false
	}
	plaetze := r.Plaetze()
	return len(plaetze) == len(PVVerbraucherAlle) &&
		!slices.ContainsFunc(PVVerbraucherAlle, func(v PVVerbraucher) bool { return !slices.Contains(plaetze, v) })
}

// OderVorgabe is r, or PVReihenfolgeStandard for an empty one.
func (r PVReihenfolge) OderVorgabe() PVReihenfolge {
	if r == "" {
		return PVReihenfolgeStandard
	}
	return r
}

// PVWallbox says which box inside the Wallboxen gets the PV first.
type PVWallbox string

const (
	PVWallbox1 PVWallbox = "wallbox1"
	PVWallbox2 PVWallbox = "wallbox2"
)

// Gueltig reports whether w names one of the two boxes.
func (w PVWallbox) Gueltig() bool { return w == PVWallbox1 || w == PVWallbox2 }

// Andere is the box that is not w.
func (w PVWallbox) Andere() PVWallbox {
	if w == PVWallbox2 {
		return PVWallbox1
	}
	return PVWallbox2
}

// Label is the German name of the box.
func (w PVWallbox) Label() string {
	switch w {
	case PVWallbox1:
		return "Wallbox 1"
	case PVWallbox2:
		return "Wallbox 2"
	}
	return ""
}

// OderVorgabe is w, or PVWallbox1 for an empty one.
func (w PVWallbox) OderVorgabe() PVWallbox {
	if w == "" {
		return PVWallbox1
	}
	return w
}
