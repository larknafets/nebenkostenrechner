package steuer

import (
	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// GrundNichtAbziehbar is the Grund of an entry in NichtBeruecksichtigt.
const GrundNichtAbziehbar = "Für die Steuer: nicht abziehbar"

// GrundKeinerWohnungZugeordnet is the Grund of the Wallbox costs that went to
// no Wohnung (#615).
const GrundKeinerWohnungZugeordnet = "keiner Wohnung zugeordnet"

// AnteiligeZeile is a row of a cost that is split: Gesamt is the whole-house
// amount of the rented months, Betrag the deductible part, Anteil the part of
// Gesamt that is deductible (0 to 1). Both amounts are rounded to the cent.
type AnteiligeZeile struct {
	Bezeichnung    string
	Gesamt, Betrag float64
	Anteil         float64
}

// KostenBlock is a block of the Steuerübersicht that separates the amounts
// assigned directly to a Mietwohnung (Verbrauch) from the shared ones. Summe
// adds the rounded rows.
type KostenBlock struct {
	Titel    string
	Direkt   []Zeile
	Anteilig []AnteiligeZeile
	Summe    float64
}

// Prozent is Anteil as percent for the display.
func (z AnteiligeZeile) Prozent() float64 { return z.Anteil * 100 }

func (b *KostenBlock) addiere() {
	b.Summe = 0
	for _, z := range b.Direkt {
		b.Summe = calc.Round2(b.Summe + z.Betrag)
	}
	for _, z := range b.Anteilig {
		b.Summe = calc.Round2(b.Summe + z.Betrag)
	}
}

// NichtBeruecksichtigt is one item that does not count, with the reason.
type NichtBeruecksichtigt struct {
	Bezeichnung string
	Grund       string
	// Betrag is the whole-house amount of the rented months (0 if unknown).
	Betrag float64
	// MitBetrag says that the page shows Betrag.
	MitBetrag bool
}

// wallboxOhneZuordnung lists the Wallbox costs no Wohnung carries ("getrennt",
// or no value of charger 2) with their full amount, over the months with at
// least one rented apartment. They are in no KostenBlock.
func (u *Uebersicht) wallboxOhneZuordnung(d abr.BerechnungsDaten, vermieteteMonate map[int64]map[string]bool) {
	var summe float64
	for _, ab := range d.Kosten.Berechenbare() {
		if ab.Kosten.Strom.WallboxVerteilt {
			continue
		}
		for _, monate := range vermieteteMonate {
			if monate[ab.Period.Monat] {
				summe += ab.Kosten.Strom.KostenWallbox
				break
			}
		}
	}
	if summe = calc.Round2(summe); summe != 0 {
		u.NichtBeruecksichtigt = append(u.NichtBeruecksichtigt, NichtBeruecksichtigt{
			Bezeichnung: "Wallboxen", Grund: GrundKeinerWohnungZugeordnet, Betrag: summe, MitBetrag: true})
	}
}

// laufendeKosten fills Umgelegt, NichtUmgelegt and NichtBeruecksichtigt from
// the rented months of the year (vermieteteMonate: apartment id to the set of
// Abrechnungsmonate rented).
func (u *Uebersicht) laufendeKosten(d abr.BerechnungsDaten, eingaben []*store.FixkostenEingabeDetails, vermieteteMonate map[int64]map[string]bool) {
	apartments := d.Pruef.Apartments
	u.Umgelegt.Titel, u.NichtUmgelegt.Titel = "Umgelegte Kosten", "Nicht umgelegte Kosten"

	// Verbrauch: the Verbrauchsmonate of calc, the same fold as Dashboard and
	// Jahresabrechnung, over the rented months of each apartment, with the
	// rules of a rented apartment.
	for _, a := range apartments {
		rented := vermieteteMonate[a.ID]
		if len(rented) == 0 {
			continue
		}
		var kosten []calc.MonatsKosten
		for _, ab := range d.Kosten.Berechenbare() {
			if rented[ab.Period.Monat] {
				kosten = append(kosten, calc.MonatsKosten{Monat: ab.Period.Monat, Kosten: ab.Kosten})
			}
		}
		summe := calc.SummeVerbrauch(calc.Verbrauchsmonate(a.ID, kosten), func(string) bool { return true })
		miete := a
		miete.Status = store.StatusVermietet
		zeilen := []Zeile{{"Heizung und Warmwasser " + a.Name, summe.Heizung}, {"Wasser und Abwasser " + a.Name, summe.Wasser}}
		if store.NewWohnungsregeln(miete, d.Pruef.Haus).AbrechnungStrom() {
			zeilen = append(zeilen, Zeile{"Strom " + a.Name, summe.Strom})
		}
		zeilen = append(zeilen, Zeile{"Wallbox " + a.Name, summe.Wallbox})
		for _, z := range zeilen {
			if z.Betrag != 0 {
				u.Umgelegt.Direkt = append(u.Umgelegt.Direkt, z)
			}
		}
	}

	// Fixkosten: per Kostenposition over the rented months.
	for _, kp := range d.Kostenpositionen {
		var gesamt, wohnflaeche, abrechnung float64
		var vorhanden bool
		for _, e := range eingaben {
			rented := VermieteteWohnungen(e, apartments)
			if len(rented) == 0 {
				continue
			}
			fm, ok := d.Fixkosten.Monat(e.Monat)
			if !ok || fm.Ergebnis == nil {
				continue
			}
			for _, pos := range fm.Ergebnis.Positionen {
				if pos.Key != kp.Key {
					continue
				}
				vorhanden = true
				gesamt += pos.Monatswert
				wohnflaeche += pos.Monatswert * MonatsAnteil(e, apartments)
				for id := range rented {
					abrechnung += pos.KostenFor(id)
				}
			}
		}
		if !vorhanden {
			continue
		}
		var betrag float64
		switch kp.Steuer {
		case store.SteuerNichtAbziehbar:
			if calc.Round2(gesamt) == 0 {
				continue
			}
			u.NichtBeruecksichtigt = append(u.NichtBeruecksichtigt, NichtBeruecksichtigt{Bezeichnung: kp.Label, Grund: GrundNichtAbziehbar, Betrag: calc.Round2(gesamt)})
			continue
		case store.SteuerAbrechnung:
			betrag = abrechnung
		default:
			betrag = wohnflaeche
		}
		z := AnteiligeZeile{Bezeichnung: kp.Label, Gesamt: calc.Round2(gesamt), Betrag: calc.Round2(betrag)}
		if z.Betrag == 0 && z.Gesamt == 0 {
			continue
		}
		if z.Gesamt != 0 {
			z.Anteil = z.Betrag / z.Gesamt
		}
		if kp.Umlagefaehig && calc.Round2(abrechnung) > 0 {
			u.Umgelegt.Anteilig = append(u.Umgelegt.Anteilig, z)
		} else {
			u.NichtUmgelegt.Anteilig = append(u.NichtUmgelegt.Anteilig, z)
		}
	}
	u.NichtUmgelegt.addiere()
}
