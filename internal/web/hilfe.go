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
