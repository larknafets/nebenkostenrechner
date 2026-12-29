package web

import (
	"fmt"
	"slices"

	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
)

// abrechnungAnlage is one numbered Anlage of the Anhang. The list on page 1
// and the headings of the Anhang both come from anlagenListe, so title and
// number cannot drift apart.
type abrechnungAnlage struct {
	// Key names the Anlage in the templates, Nr is its place in the list of the
	// Abrechnung.
	Key   string
	Nr    int
	Titel string
}

// abrechnungAnlagen lists the Anlagen in print order: the rules (1 to 4),
// then the result over time (5, 6), then the Belege. Sonderkosten stands only
// with umlegbar entries in the period (#407). Zählerstände comes last: it is
// the one landscape page, and before it Sonderkosten can share a portrait page.
var abrechnungAnlagen = []abrechnungAnlage{
	{Key: "pv", Titel: "Verteilung des PV-Stroms"},
	{Key: "schluessel", Titel: "Verteilerschlüssel"},
	{Key: "bezug", Titel: "Bezugsgrößen der Verteilerschlüssel"},
	{Key: "personen", Titel: "Personenzahl je Monat"},
	{Key: "monatsverlauf", Titel: "Monatsverlauf und Saldo"},
	{Key: "heizung", Titel: "Heizung und Warmwasser je Monat"},
	{Key: "verbrauch", Titel: "Verbrauchsübersicht"},
	{Key: "sonderkosten", Titel: "Sonderkosten"},
	{Key: "zaehlerstaende", Titel: "Zählerstände"},
}

// anlageUeberschrift is the heading of an Anlage of ab, "Anlage N: Titel".
func anlageUeberschrift(ab *abr.Jahresabrechnung, key string) (string, error) {
	for _, a := range anlagenListe(ab) {
		if a.Key == key {
			return fmt.Sprintf("Anlage %d: %s", a.Nr, a.Titel), nil
		}
	}
	return "", fmt.Errorf("unbekannte Anlage %q", key)
}

// anlagenListe is the list of the Anlagen of ab, numbered without a gap.
func anlagenListe(ab *abr.Jahresabrechnung) []abrechnungAnlage {
	liste := slices.Clone(abrechnungAnlagen)
	if len(ab.SonderkostenAnlage) == 0 {
		liste = slices.DeleteFunc(liste, func(a abrechnungAnlage) bool { return a.Key == "sonderkosten" })
	}
	for i := range liste {
		liste[i].Nr = i + 1
	}
	return liste
}
