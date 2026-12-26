package web

import (
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// sicht is the one place that hands the pages Ablesung, Fixkosteneingabe and
// Sonderkosten their data already trimmed to one Zugriff: what the viewer may
// not see is not in the result, so the handlers only render it and trim
// nothing themselves (a template that hid it would leave it in the HTML).
// The Dashboard has its own, ansicht (ADR 0002).
type sicht struct {
	z Zugriff
	// Wohnungen are the apartments z may see, matched by id (#551).
	Wohnungen        []store.Apartment
	SiehtW1, SiehtW2 bool
}

// sichtFuer builds the sicht of z on apartments.
func sichtFuer(z Zugriff, apartments []store.Apartment) sicht {
	return sicht{
		z:         z,
		Wohnungen: sichtbareWohnungen(z, apartments),
		SiehtW1:   z.Sichtbar(wohnungEntitaet(1)),
		SiehtW2:   z.Sichtbar(wohnungEntitaet(2)),
	}
}

// ablesungSicht is what the Ablesung detail view shows of the meters.
type ablesungSicht struct {
	Apartments       []store.Apartment
	SiehtW1, SiehtW2 bool
	Meters           []meterZeile
	// Kaskade is set only for a viewer of both apartments: each row's "übrig"
	// gives the other apartment's share away.
	Kaskade []kaskadeZeile
}

// Ablesung trims the Zähler table and the allocation cascade of period.
// vorperiode is empty for the oldest period, strom is nil without a result.
func (s sicht) Ablesung(period *store.LatestPeriod, vorperiode []store.PeriodReadings, status store.TeilstandStatus, strom *calc.StromErgebnis) ablesungSicht {
	a := ablesungSicht{Apartments: s.Wohnungen, SiehtW1: s.SiehtW1, SiehtW2: s.SiehtW2}
	// Diff is each meter's absolute change since the previous reading
	// ("+23,00" / "-5,00"), formatted ready-to-print - empty for the
	// oldest period (no previous period to diff against). Erfasst
	// (recorded, Ticket #131) comes from status.MeterErfasst - unlike
	// Value (always 0 for a missing meter reading, since Go's map
	// access has no "missing" distinction).
	for _, m := range meterDisplays {
		if m.ApartmentID != 0 && !s.z.Sichtbar(wohnungEntitaet(m.ApartmentID)) {
			// The Rest row of Wohnung 1 hangs on the last meter of its group:
			// the meter is hidden, the row stays if Wohnung 1 is visible.
			if s.SiehtW1 && len(vorperiode) > 0 {
				if z := wohnung1RestZeile(m.Key, m.Unit, period.Readings, vorperiode[0].Readings); z != nil {
					a.Meters = append(a.Meters, *z)
				}
			}
			continue
		}
		entry := meterZeile{Label: m.AblesungLabel, Value: period.Readings[m.Key], Unit: m.Unit, Erfasst: status.MeterErfasst[m.Key], Optional: m.Optional, Eingerueckt: m.Eingerueckt}
		if len(vorperiode) > 0 {
			// No consumption unless both readings exist, never computed
			// against 0. A recorded optional Einzelzähler (#224) without
			// a Vorperiode stand is "nicht berechenbar".
			if d, ok := store.Verbrauch(period.Readings, vorperiode[0].Readings, m.Key); ok {
				entry.Diff = formatMeterDiff(d, 0)
			} else if m.Optional && entry.Erfasst {
				entry.NichtBerechenbar = true
			}
		}
		a.Meters = append(a.Meters, entry)
		if len(vorperiode) == 0 || !s.SiehtW1 {
			continue
		}
		if z := wohnung1RestZeile(m.Key, m.Unit, period.Readings, vorperiode[0].Readings); z != nil {
			a.Meters = append(a.Meters, *z)
		}
	}
	// The allocation cascade lays Wohnung 2 and the Rest of Wohnung 1 side by
	// side: only whole.
	if s.SiehtW1 && s.SiehtW2 {
		a.Kaskade = kaskadeZeilen(strom)
	}
	return a
}

// fixkostenListeSicht is the Fixkosten list: a column per visible apartment
// (#543), the sums of the others never reach the template.
type fixkostenListeSicht struct {
	Spalten  []string
	Eingaben []fixkostenListItem
}

// FixkostenListe trims the list of the Fixkosteneingaben, newest first.
func (s sicht) FixkostenListe(reihe *calc.Fixkostenreihe) fixkostenListeSicht {
	var l fixkostenListeSicht
	for _, a := range s.Wohnungen {
		l.Spalten = append(l.Spalten, a.Name)
	}
	for _, m := range reihe.Neueste() {
		item := fixkostenListItem{ID: m.Eingabe.ID, Label: store.MonatLabel(m.Eingabe.Monat)}
		for _, a := range s.Wohnungen {
			item.Summen = append(item.Summen, m.Ergebnis.KostenFor(a.ID))
		}
		l.Eingaben = append(l.Eingaben, item)
	}
	return l
}

// fixkostenDetailSicht is the detail view of one Fixkosteneingabe: columns,
// Summenzeile and switches follow the visible apartments (#542).
type fixkostenDetailSicht struct {
	Wohnungen  []fixkostenDetailApartment
	Spalten    []string
	Summen     []float64
	Positionen []fixkostenDetailPosition
	Preise     []fixkostenDetailPreis
	Haekchen   []fixkostenDetailHaekchen
	// EinmalzahlungSpalte is true if a visible row has one.
	EinmalzahlungSpalte bool
}

// FixkostenDetail trims one month of the Fixkostenreihe.
func (s sicht) FixkostenDetail(m calc.FixkostenMonat) fixkostenDetailSicht {
	eingabe, erg := m.Eingabe, m.Ergebnis
	d := fixkostenDetailSicht{Positionen: make([]fixkostenDetailPosition, len(erg.Positionen))}
	for i, p := range erg.Positionen {
		d.Positionen[i] = fixkostenDetailPosition{Label: p.Label, LogikLabel: calc.LogikLabels[p.Logik]}
	}
	wirksam := store.WirksameEinmalzahlung(eingabe, s.Wohnungen)
	for _, ap := range s.Wohnungen {
		// Only the row of a visible apartment, matched by id (#541).
		w := fixkostenDetailApartment{
			Name:      ap.Name,
			Personen:  eingabe.Personen[ap.ID],
			Abschlag:  eingabe.Abschlag[ap.ID],
			Vermietet: store.NewWohnungsregelnOhneHaus(ap).FixkostenDetailMiete() && s.z.Darf(store.RechtMiete, ap.ID),
		}
		if w.Vermietet {
			w.Miete, w.MieteErfasst = eingabe.Miete[ap.ID]
		}
		// The Einmalzahlung is decided here: the Vermieter sees it always,
		// anybody else with the right Einmalzahlung for this apartment
		// (the Wohnungsrecht is given by the visible row).
		if v, ok := wirksam[ap.ID]; ok && s.z.Darf(store.RechtEinmalzahlung, ap.ID) {
			w.Einmalzahlung, w.HatEinmalzahlung = v, true
			d.EinmalzahlungSpalte = true
		}
		d.Wohnungen = append(d.Wohnungen, w)
		d.Spalten = append(d.Spalten, ap.Name)
		d.Summen = append(d.Summen, erg.KostenFor(ap.ID))
		for i, p := range erg.Positionen {
			d.Positionen[i].Kosten = append(d.Positionen[i].Kosten, p.KostenFor(ap.ID))
		}
	}
	d.Preise, d.Haekchen = buildFixkostenDetailPreise(eingabe, func(id int64) bool {
		_, ok := sichtbareWohnungPerID(s.z, s.Wohnungen, id)
		return ok
	})
	return d
}

// sonderkostenSicht is what the Sonderkosten page may build from.
type sonderkostenSicht struct {
	z Zugriff
	// Eintraege are the entries the viewer may see; everything on the page
	// builds from these only.
	Eintraege []store.Sonderkosten
	// Objekte are the Objekte of the filter and the Aufstellung,
	// ErfassbareObjekte those of the entry form.
	Objekte, ErfassbareObjekte []store.Auswahl
}

// Sonderkosten trims the entries alle to the visible ones.
func (s sicht) Sonderkosten(alle []store.Sonderkosten) sonderkostenSicht {
	return sonderkostenSicht{
		z:                 s.z,
		Eintraege:         sonderkostenSichtbareAus(s.z, alle),
		Objekte:           sonderkostenObjekteFuer(func(o string) bool { return sonderkostenSichtbar(s.z, o) }),
		ErfassbareObjekte: sonderkostenObjekteFuer(func(o string) bool { return sonderkostenErfassbar(s.z, o) }),
	}
}

// Aufstellung is the Aufstellung of the visible entries for filter, without a
// column for a hidden Objekt.
func (k sonderkostenSicht) Aufstellung(filter sonderkostenFilter) sonderkostenAufstellung {
	return baueSonderkostenAufstellung(k.Eintraege, filter).nurObjekte(func(o string) bool { return sonderkostenSichtbar(k.z, o) })
}
