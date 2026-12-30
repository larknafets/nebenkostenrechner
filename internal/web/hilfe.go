package web

import (
	"slices"
	"strconv"
	"sync/atomic"
)

// hilfe is one Fragezeichen with its text (#632), for the templates
// "hilfe-knopf" and "hilfe-text" of the layout.
type hilfe struct {
	ID, Label string
	Zeilen    []string
}

var hilfeZaehler atomic.Uint64

// neueHilfe gives every occurrence its own ID, also when a form stands several
// times on one page. Each of zeilen is a line of the text, an empty one is left out.
func neueHilfe(label string, zeilen ...string) hilfe {
	return hilfe{ID: "hilfe-" + strconv.FormatUint(hilfeZaehler.Add(1), 10), Label: label, Zeilen: slices.DeleteFunc(zeilen, func(z string) bool { return z == "" })}
}

// saldoHilfe is the help of a Saldo on the Dashboard, on the card and in the
// view "Abschlag".
func saldoHilfe(wohnung string, gutschrift bool) hilfe {
	pv := ""
	if gutschrift {
		pv = "Die PV-Gutschrift von Wohnung 1 zählt dazu, in den Monaten mit dem Häkchen in der Fixkosteneingabe."
	}
	return neueHilfe("Saldo "+wohnung,
		"Nebenkostenabschläge und Einmalzahlungen minus Kosten, seit Beginn der Erfassung bis zum neuesten oder gewählten Monat.",
		"Jedes Mietverhältnis beginnt mit seinem ersten Monat bei 0 und endet mit seinem letzten. Ein Leerstand hat keinen Saldo.",
		pv,
		"Abschlag und Verbrauch eines Monats zählen erst mit dessen Fixkosteneingabe.",
		"Es zählen dieselben Posten wie in der Jahresabrechnung.")
}
