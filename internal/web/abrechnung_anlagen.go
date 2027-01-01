package web

import (
	"fmt"
	"slices"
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
// with umlegbar entries in the period (#407), the Hochrechnung only with a new
// Abschlag (#707), the Zahlungsplan only if the page has one (#706).
// Zählerstände comes last: it is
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
	{Key: "hochrechnung", Titel: "Hochrechnung der zwölf Monate"},
	{Key: "zahlungsplan", Titel: "Zahlungsplan Nebenkostenabschlag"},
	{Key: "zaehlerstaende", Titel: "Zählerstände"},
}

// anlageUeberschrift is the heading of an Anlage of seite, "Anlage N: Titel".
func anlageUeberschrift(seite abrechnungSeite, key string) (string, error) {
	a, err := anlageVon(seite, key)
	return fmt.Sprintf("Anlage %d: %s", a.Nr, a.Titel), err
}

// anlageNr is the number of an Anlage of seite, for a text that refers to it.
func anlageNr(seite abrechnungSeite, key string) (int, error) {
	a, err := anlageVon(seite, key)
	return a.Nr, err
}

func anlageVon(seite abrechnungSeite, key string) (abrechnungAnlage, error) {
	for _, a := range anlagenListe(seite) {
		if a.Key == key {
			return a, nil
		}
	}
	return abrechnungAnlage{}, fmt.Errorf("unbekannte Anlage %q", key)
}

// anlagenListe is the list of the Anlagen of the Abrechnung of seite, numbered
// without a gap.
func anlagenListe(seite abrechnungSeite) []abrechnungAnlage {
	fehlt := map[string]bool{
		"sonderkosten": len(seite.Ergebnis.Abrechnung.SonderkostenAnlage) == 0,
		"hochrechnung": seite.Anschreiben == nil || seite.Anschreiben.Neu == 0,
		"zahlungsplan": seite.Anschreiben == nil || seite.Anschreiben.Plan == nil,
	}
	liste := slices.DeleteFunc(slices.Clone(abrechnungAnlagen), func(a abrechnungAnlage) bool { return fehlt[a.Key] })
	for i := range liste {
		liste[i].Nr = i + 1
	}
	return liste
}
