package web

import (
	"strconv"

	"github.com/larknafets/nebenkostenrechner/internal/steuer"
)

// steuerSeitenModell is what the template shows for the Steuerübersicht: the
// model of the steuer package plus what only the rendering needs.
type steuerSeitenModell struct {
	steuer.Uebersicht
}

// AnteilProzent is the Anteil as percent for the display.
func (m steuerSeitenModell) AnteilProzent() float64 { return m.Kopf.Anteil * 100 }

// FesteHinweise are the fixed hints at the end of the page.
func (m steuerSeitenModell) FesteHinweise() []string { return steuer.FesteHinweise }

// steuerJahr picks the year of the Steuerübersicht from the requested one,
// jahre being newest first: a known requested year, else the newest year not
// after jetzt, else the newest.
func steuerJahr(jahre []int, angefragt string, jetzt int) int {
	if y, err := strconv.Atoi(angefragt); err == nil {
		for _, known := range jahre {
			if known == y {
				return y
			}
		}
	}
	for _, y := range jahre {
		if y <= jetzt {
			return y
		}
	}
	return jahre[0]
}
