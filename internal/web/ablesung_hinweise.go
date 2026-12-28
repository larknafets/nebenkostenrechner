package web

import (
	"encoding/json"
	"strings"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// ablesung_hinweise.go holds the notes the Ablesung input shows about the
// Fixkosteneingabe (#359): the Wallbox note of the wizard and the check which
// Abrechnungsmonate still lack their Fixkosten. The Ablesung itself carries
// neither prices, Personenzahl nor switches any more.

const (
	wallboxHinweisGesetzt      = "Häkchen gesetzt: die Einzelzähler bestimmen die Kosten nicht"
	wallboxHinweisNichtGesetzt = "nicht gesetzt: Wohnung 2 bestimmt ihren Anteil"
	wallboxHinweisFehlt        = "Fixkosten für %s fehlen"
)

// wallboxHinweisDaten is what the wizard's script needs to update the Wallbox
// note when the month changes: the switch of every month that has a
// Fixkosteneingabe (key "YYYY-MM", the format of the month input), and the
// texts, so the wording lives in one place.
type wallboxHinweisDaten struct {
	Gesetzt      string          `json:"gesetzt"`
	NichtGesetzt string          `json:"nichtGesetzt"`
	Fehlt        string          `json:"fehlt"`
	Monate       []string        `json:"monate"`
	Haekchen     map[string]bool `json:"haekchen"`
}

func neueWallboxHinweisDaten(eingaben []*store.FixkostenEingabeDetails) wallboxHinweisDaten {
	d := wallboxHinweisDaten{
		Gesetzt: wallboxHinweisGesetzt, NichtGesetzt: wallboxHinweisNichtGesetzt,
		Fehlt:    strings.Replace(wallboxHinweisFehlt, "%s", "{monat}", 1),
		Monate:   store.Monatsnamen[:],
		Haekchen: make(map[string]bool, len(eingaben)),
	}
	for _, e := range eingaben {
		if m := monatInputFromStored(e.Monat); m != "" {
			d.Haekchen[string(m)] = e.WallboxZuordnung == store.WallboxWohnung1
		}
	}
	return d
}

// text is the note for a month ("YYYY-MM" or "YYYY-MM-01"): the state of the
// switch in that month's Fixkosteneingabe, or that the Fixkosten are missing.
// An empty month has no note.
func (d wallboxHinweisDaten) text(monat string) string {
	m := monatInputFromStored(monat)
	if m == "" {
		return ""
	}
	gesetzt, ok := d.Haekchen[string(m)]
	switch {
	case !ok:
		return strings.Replace(d.Fehlt, "{monat}", store.MonatLabel(m.toStored()), 1)
	case gesetzt:
		return d.Gesetzt
	}
	return d.NichtGesetzt
}

func (d wallboxHinweisDaten) json() string {
	b, err := json.Marshal(d)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// wallboxZuordnungText names the choice of a month, in the wizard and the
// Ablesung detail view (#612). "je Wohnung eine" needs the value of Wallbox 2.
func wallboxZuordnungText(z store.WallboxZuordnung) string {
	if z == store.WallboxJeWohnung {
		return z.Label() + ", dafür ist der Wert für Wallbox 2 nötig"
	}
	return z.Label()
}
