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

const wallboxHinweisFehlt = "Fixkosten für %s fehlen"

// wallboxZuordnungText names the choice of a month, in the wizard and the
// Ablesung detail view (#612). "je Wohnung eine" needs the value of Wallbox 2.
func wallboxZuordnungText(z store.WallboxZuordnung) string {
	if z == store.WallboxJeWohnung {
		return z.Label() + ", dafür ist der Wert für Wallbox 2 nötig"
	}
	return z.Label()
}

// wallboxHinweisDaten is what the wizard's script needs to update the Wallbox
// note when the month changes: the note of every month that has a
// Fixkosteneingabe (key "YYYY-MM", the format of the month input), and the
// text for the others, so the wording lives in one place.
type wallboxHinweisDaten struct {
	Fehlt  string            `json:"fehlt"`
	Monate []string          `json:"monate"`
	Texte  map[string]string `json:"texte"`
	// Ab is the first month the viewer sees (#647), a month before it has no
	// note.
	Ab string `json:"ab,omitempty"`
	// Warnungen is the warning of a missing value of Wallbox 2 for every month
	// "je Wohnung eine", only filled for the Vermieter (#614). Vorwert says that
	// the Ablesung before has the value, so the field of this one decides.
	Warnungen map[string]string `json:"warnungen,omitempty"`
	Vorwert   bool              `json:"vorwert,omitempty"`
}

func neueWallboxHinweisDaten(eingaben []*store.FixkostenEingabeDetails) wallboxHinweisDaten {
	d := wallboxHinweisDaten{
		Fehlt:  strings.Replace(wallboxHinweisFehlt, "%s", "{monat}", 1),
		Monate: store.Monatsnamen[:],
		Texte:  make(map[string]string, len(eingaben)),
	}
	for _, e := range eingaben {
		if m := monatInputFromStored(e.Monat); m != "" {
			d.Texte[string(m)] = "Zuordnung der Wallbox-Kosten: " + wallboxZuordnungText(e.WallboxZuordnung)
		}
	}
	return d
}

// text is the note for a month ("YYYY-MM" or "YYYY-MM-01"): the
// Wallbox-Zuordnung of that month's Fixkosteneingabe, or that the Fixkosten are
// missing. An empty month has no note.
func (d wallboxHinweisDaten) text(monat string) string {
	m := monatInputFromStored(monat)
	if m == "" || string(m) < d.Ab {
		return ""
	}
	if text, ok := d.Texte[string(m)]; ok {
		return text
	}
	return strings.Replace(d.Fehlt, "{monat}", store.MonatLabel(m.toStored()), 1)
}

func (d wallboxHinweisDaten) json() string {
	b, err := json.Marshal(d)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// mitWarnungen adds the warnings of the months "je Wohnung eine".
func (d *wallboxHinweisDaten) mitWarnungen(eingaben []*store.FixkostenEingabeDetails, vorwert bool) {
	d.Vorwert, d.Warnungen = vorwert, map[string]string{}
	for _, e := range eingaben {
		if m := monatInputFromStored(e.Monat); m != "" && e.WallboxZuordnung == store.WallboxJeWohnung {
			d.Warnungen[string(m)] = wallboxWarnung(store.MonatLabel(e.Monat))
		}
	}
}
