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
		"Guthaben oder Nachzahlung: die Nebenkostenabschläge und Einmalzahlungen seit Beginn der Erfassung minus Fixkosten und verbrauchsabhängige Kosten, bis zum neuesten oder gewählten Monat.",
		pv,
		"Monate ohne Fixkosteneingabe zählen noch nicht, nur umgelegte Sonderkosten daraus.",
		"Die Jahresabrechnung zählt nur, was in ihr steht, und kann deshalb abweichen.")
}
