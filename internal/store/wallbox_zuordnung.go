package store

import "slices"

// WallboxZuordnung says which apartment pays the Wallboxen in the month of a
// Fixkosteneingabe (#611).
type WallboxZuordnung string

const (
	// WallboxWohnung1: apartment 1 pays both, the Einzelzähler do not decide
	// the costs.
	WallboxWohnung1 WallboxZuordnung = "wohnung1"
	// WallboxJeWohnung: each apartment pays its own Wallbox. It is the value
	// of an empty field and of a new database.
	WallboxJeWohnung WallboxZuordnung = "je_wohnung"
	// WallboxGetrennt: the costs go to no apartment.
	WallboxGetrennt WallboxZuordnung = "getrennt"
)

// WallboxZuordnungen are the three choices in the order of the form.
var WallboxZuordnungen = []WallboxZuordnung{WallboxWohnung1, WallboxJeWohnung, WallboxGetrennt}

// Gueltig reports whether z is one of WallboxZuordnungen.
func (z WallboxZuordnung) Gueltig() bool { return slices.Contains(WallboxZuordnungen, z) }

// Label is the German name of the choice.
func (z WallboxZuordnung) Label() string {
	switch z {
	case WallboxWohnung1:
		return "Alle zu Wohnung 1"
	case WallboxJeWohnung:
		return "Je Wohnung eine"
	case WallboxGetrennt:
		return "Keiner Wohnung"
	}
	return ""
}

// oderVorgabe is z, or WallboxJeWohnung for an empty one.
func (z WallboxZuordnung) oderVorgabe() WallboxZuordnung {
	if z == "" {
		return WallboxJeWohnung
	}
	return z
}
