package web

import (
	"net/url"
	"slices"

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
	// grenze are the months z may see, on top of the rights (#647).
	grenze sichtgrenze
	// Wohnungen are the apartments z may see, matched by id (#551), without
	// those the grenze hides altogether (#662).
	Wohnungen        []store.Apartment
	SiehtW1, SiehtW2 bool
	// SiehtWallboxen is the right "Wallboxen" (#574): the house-wide Wallbox
	// data (Zwischenzähler, cost row, Aufteilung, hints) needs it.
	SiehtWallboxen bool
}

// sichtFuer builds the sicht of z on apartments with these Mietverhaeltnisse.
func sichtFuer(z Zugriff, apartments []store.Apartment, mietverhaeltnisse []store.Mietverhaeltnis) sicht {
	grenze := z.sichtgrenze(mietverhaeltnisse).mitFremden(z, apartments, mietverhaeltnisse)
	return sicht{
		z:      z,
		grenze: grenze,
		Wohnungen: slices.DeleteFunc(sichtbareWohnungen(z, apartments), func(a store.Apartment) bool {
			return grenze.wohnungFremdLeer(a.ID)
		}),
		SiehtW1: z.Sichtbar(wohnungEntitaet(1)) && !grenze.wohnungFremdLeer(1),
		SiehtW2: z.Sichtbar(wohnungEntitaet(2)) && !grenze.wohnungFremdLeer(2),

		SiehtWallboxen: z.Sichtbar(entitaet{Art: entitaetWallbox}),
	}
}

// fremdImMonat narrows s to the apartments whose data of monat show (#662).
func (s sicht) fremdImMonat(monat string) sicht {
	s.Wohnungen = slices.DeleteFunc(slices.Clone(s.Wohnungen), func(a store.Apartment) bool {
		return !s.grenze.zeigtWohnung(a.ID, monat)
	})
	s.SiehtW1 = s.SiehtW1 && s.grenze.zeigtWohnung(1, monat)
	s.SiehtW2 = s.SiehtW2 && s.grenze.zeigtWohnung(2, monat)
	return s
}

// AblesungenListe are the visible Ablesungen of alle (newest first) and their
// rows by month. One with a hidden Vorperiode does not name its start.
func (s sicht) AblesungenListe(alle []store.PeriodSummary, teilstandID int64) ([]store.PeriodSummary, []periodMonatGroup) {
	sichtbar, ohneVorgaenger := s.grenze.ablesungen(alle)
	gruppen := periodOverviewGroups(sichtbar, teilstandID)
	for _, g := range gruppen {
		for i, row := range g.Rows {
			if ohneVorgaenger[row.ID] {
				g.Rows[i].Zeitraum = "bis " + row.ReadingDate
			}
		}
	}
	return sichtbar, gruppen
}

// ablesungDetailSicht is what the detail view of one Ablesung builds from.
type ablesungDetailSicht struct {
	// Sicht is narrowed to the apartments that show in its month (#662).
	Sicht sicht
	// Auswahl are the visible Ablesungen of the dropdown, newest first.
	Auswahl []store.PeriodSummary
	// ZeitraumStart is the date of the Vorperiode, "" without a visible one.
	ZeitraumStart string
}

// AblesungDetail trims alle (newest first) for the view of the Ablesung id, ok
// is false for an unknown and for a hidden one alike.
func (s sicht) AblesungDetail(alle []store.PeriodSummary, id int64) (d ablesungDetailSicht, ok bool) {
	sichtbar, ohneVorgaenger := s.grenze.ablesungen(alle)
	verborgen, ok := ohneVorgaenger[id]
	if !ok {
		return d, false
	}
	i := slices.IndexFunc(alle, func(p store.PeriodSummary) bool { return p.ID == id })
	d = ablesungDetailSicht{Sicht: s.fremdImMonat(ablesungsMonat(alle, i)), Auswahl: sichtbar}
	if i+1 < len(alle) && !verborgen {
		d.ZeitraumStart = alle[i+1].ReadingDate
	}
	return d, true
}

// ablesungSicht is what the Ablesung detail view shows of the meters.
type ablesungSicht struct {
	Apartments       []store.Apartment
	SiehtW1, SiehtW2 bool
	Meters           []meterZeile
	// Kaskade is set only for a viewer of both apartments: each row's "übrig"
	// gives the other apartment's share away.
	Kaskade []kaskadeZeile
	// SiehtWallboxen: the viewer has the right "Wallboxen" (#574).
	SiehtWallboxen bool
	// WallboxZeilen are the Wallbox rows of the Strom cost table: with the
	// right the house row and "davon Wohnung N", without only the own share of
	// a visible apartment as "Wallbox Wohnung N".
	WallboxZeilen []wallboxZeile
	// WallboxNichtZugeordnet and WallboxEinzelHinweis are the two notes on the
	// Wallbox costs, set only with the right "Wallboxen". The Einzelzähler note
	// also needs both apartments, it names the sum of the Einzelzähler.
	WallboxNichtZugeordnet bool
	WallboxEinzelHinweis   bool
	WallboxEinzelSumme     float64
	// Wallbox2Fehlt is the warning of a missing value of Wallbox 2, only ever
	// set for the Vermieter (#614).
	Wallbox2Fehlt bool
}

// wallboxZeile is one Wallbox row of the Strom cost table.
type wallboxZeile struct {
	Label string
	KWh   float64
	EUR   float64
	// Haus is the house row "Wallboxen" (bold), else a share of an apartment.
	Haus bool
	// Eingerueckt is a "davon" row below the house row.
	Eingerueckt bool
}

// Ablesung trims the Zähler table and the allocation cascade of period.
// vorperiode is empty for the oldest period, strom is nil without a result,
// reihenfolge is the PV order of the month (#619).
func (s sicht) Ablesung(period *store.LatestPeriod, vorperiode []store.PeriodReadings, status store.TeilstandStatus, strom *calc.StromErgebnis, reihenfolge store.PVReihenfolge) ablesungSicht {
	a := ablesungSicht{Apartments: s.Wohnungen, SiehtW1: s.SiehtW1, SiehtW2: s.SiehtW2, SiehtWallboxen: s.SiehtWallboxen}
	if strom != nil {
		a.wallboxZeilen(s, strom)
		a.Wallbox2Fehlt = strom.Wallbox2Fehlt() && s.z.Vermieter
	}
	// Diff is each meter's absolute change since the previous reading
	// ("+23,00" / "-5,00"), formatted ready-to-print - empty for the
	// oldest period (no previous period to diff against). Erfasst
	// (recorded, Ticket #131) comes from status.MeterErfasst - unlike
	// Value (always 0 for a missing meter reading, since Go's map
	// access has no "missing" distinction).
	for _, m := range meterDisplays {
		// The Zwischenzähler Wallboxen is house data (#574).
		if m.Key == "strom_wallbox" && !s.SiehtWallboxen {
			continue
		}
		if m.ApartmentID != 0 && !slices.ContainsFunc(s.Wohnungen, func(a store.Apartment) bool { return a.ID == m.ApartmentID }) {
			// The Rest row of Wohnung 1 hangs on the last meter of its group:
			// the meter is hidden, the row stays if Wohnung 1 is visible.
			if s.SiehtW1 && len(vorperiode) > 0 {
				if z := wohnung1RestZeile(m.Key, m.Unit, period.Readings, vorperiode[0].Readings, reihenfolge); z != nil {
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
		if z := wohnung1RestZeile(m.Key, m.Unit, period.Readings, vorperiode[0].Readings, reihenfolge); z != nil {
			a.Meters = append(a.Meters, *z)
		}
	}
	// The allocation cascade lays Wohnung 2 and the Rest of Wohnung 1 side by
	// side: only whole.
	// It has a stage Wallboxen: only with that right too.
	if s.SiehtW1 && s.SiehtW2 && s.SiehtWallboxen {
		a.Kaskade = kaskadeZeilen(strom)
	}
	return a
}

// wallboxZeilen fills the Wallbox rows and notes of the Strom cost table.
func (a *ablesungSicht) wallboxZeilen(s sicht, strom *calc.StromErgebnis) {
	if s.SiehtWallboxen {
		a.WallboxZeilen = append(a.WallboxZeilen, wallboxZeile{Label: "Wallboxen", KWh: strom.WallboxAnteilKWh, EUR: strom.KostenWallbox, Haus: true})
		a.WallboxNichtZugeordnet = !strom.WallboxVerteilt
		a.WallboxEinzelHinweis = strom.WallboxEinzelAuffaellig && s.SiehtW1 && s.SiehtW2
		a.WallboxEinzelSumme = strom.WallboxEinzelSumme
	}
	if !strom.WallboxVerteilt {
		return
	}
	for _, w := range []struct {
		sieht bool
		nr    string
		kwh   float64
		eur   float64
	}{
		{s.SiehtW1, "1", strom.WallboxW1KWh, strom.KostenWallboxW1},
		{s.SiehtW2, "2", strom.WallboxW2KWh, strom.KostenWallboxW2},
	} {
		if !w.sieht {
			continue
		}
		z := wallboxZeile{Label: "Wallbox Wohnung " + w.nr, KWh: w.kwh, EUR: w.eur}
		if s.SiehtWallboxen {
			z.Label, z.Eingerueckt = "davon Wohnung "+w.nr, true
		}
		a.WallboxZeilen = append(a.WallboxZeilen, z)
	}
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
		if !s.grenze.zeigt(m.Eingabe.Monat) {
			continue
		}
		jahr, _ := store.Abrechnungsmonat(m.Eingabe.Monat).Jahr()
		item := fixkostenListItem{ID: m.Eingabe.ID, Label: store.MonatLabel(m.Eingabe.Monat), Jahr: jahr, Verborgen: map[int]bool{}}
		for i, a := range s.Wohnungen {
			var summe float64
			if s.grenze.zeigtWohnung(a.ID, m.Eingabe.Monat) {
				summe = m.Ergebnis.KostenFor(a.ID)
			} else {
				item.Verborgen[i] = true
			}
			item.Summen = append(item.Summen, summe)
		}
		l.Eingaben = append(l.Eingaben, item)
	}
	return l
}

// Fixkosten is the month of the Fixkosteneingabe id, ok is false for an unknown
// and for a hidden one alike.
func (s sicht) Fixkosten(reihe *calc.Fixkostenreihe, id int64) (calc.FixkostenMonat, bool) {
	m, ok := reihe.Eingabe(id)
	if !ok || !s.grenze.zeigt(m.Eingabe.Monat) {
		return calc.FixkostenMonat{}, false
	}
	return m, true
}

// FixkostenAuswahl are the visible entries of the dropdown, newest first.
func (s sicht) FixkostenAuswahl(reihe *calc.Fixkostenreihe) []fixkostenListItem {
	var out []fixkostenListItem
	for _, m := range reihe.Neueste() {
		if s.grenze.zeigt(m.Eingabe.Monat) {
			out = append(out, fixkostenListItem{ID: m.Eingabe.ID, Label: store.MonatLabel(m.Eingabe.Monat)})
		}
	}
	return out
}

// GeloeschtHinweis is the note after deleting a Fixkosteneingabe, nil without
// one. It names the Monat of the address, so only a visible one.
func (s sicht) GeloeschtHinweis(ds *store.Datenstand, q url.Values) *fixkostenHinweis {
	if !s.grenze.zeigt(q.Get(paramGeloescht)) {
		return nil
	}
	return fehlenHinweisAusQuery(calc.KostenAus(ds), q, paramGeloescht)
}

// AenderungHinweise are the notes after a correction, none if the former Monat
// of the address is hidden.
func (s sicht) AenderungHinweise(v *calc.Verbrauchskosten, q url.Values, neuerMonat string) []fixkostenHinweis {
	if !s.grenze.zeigt(q.Get(paramAlterMonat)) {
		return nil
	}
	return fixkostenHinweiseNachAenderung(v, q, neuerMonat)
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
	// PVReihenfolge is the PV order of the month, apartment 1 first (#619).
	PVReihenfolge string
	// PVWallboxZuerst is the box that gets the PV first (#620), a setting like
	// PVReihenfolge, so without the right "Wallboxen" too.
	PVWallboxZuerst string
	// WallboxZuordnung is the choice of the month, "" without the right
	// "Wallboxen" (#612).
	WallboxZuordnung string
	// EinmalzahlungSpalte is true if a visible row has one.
	EinmalzahlungSpalte bool
}

// FixkostenDetail trims one month of the Fixkostenreihe.
func (s sicht) FixkostenDetail(m calc.FixkostenMonat, mietverhaeltnisse []store.Mietverhaeltnis) fixkostenDetailSicht {
	s = s.fremdImMonat(m.Eingabe.Monat)
	eingabe, erg := m.Eingabe, m.Ergebnis
	d := fixkostenDetailSicht{Positionen: make([]fixkostenDetailPosition, len(erg.Positionen))}
	for i, p := range erg.Positionen {
		d.Positionen[i] = fixkostenDetailPosition{Label: p.Label, LogikLabel: calc.LogikLabels[p.Logik]}
	}
	wirksam := store.WirksameEinmalzahlung(eingabe, s.Wohnungen, mietverhaeltnisse)
	for _, ap := range s.Wohnungen {
		// Only the row of a visible apartment, matched by id (#541).
		w := fixkostenDetailApartment{
			Name:     ap.Name,
			Personen: eingabe.Personen[ap.ID],
			Abschlag: eingabe.Abschlag[ap.ID],
			// A rented apartment shows what a Leerstand still has stored.
			Vermietet: (ap.Vermietet() || store.FixkostenMietfelder(mietverhaeltnisse, ap, eingabe.Monat)) && s.z.Darf(store.RechtMiete, ap.ID),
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
	d.PVReihenfolge = pvReihenfolgeText(eingabe.PVReihenfolge)
	d.PVWallboxZuerst = eingabe.PVWallboxZuerst.Label()
	d.Preise, d.Haekchen = buildFixkostenDetailPreise(eingabe, func(id int64) bool {
		_, ok := sichtbareWohnungPerID(s.z, s.Wohnungen, id)
		return ok
	})
	if s.SiehtWallboxen {
		d.WallboxZuordnung = eingabe.WallboxZuordnung.Label()
	}
	return d
}

// sonderkostenSicht is what the Sonderkosten page may build from.
type sonderkostenSicht struct {
	z      Zugriff
	grenze sichtgrenze
	// Eintraege are the entries the viewer may see; everything on the page
	// builds from these only.
	Eintraege []store.Sonderkosten
	// Objekte are the Objekte of the filter and the Aufstellung,
	// ErfassbareObjekte those of the entry form.
	Objekte, ErfassbareObjekte []store.Auswahl
}

// Sonderkosten trims the entries alle to the visible ones.
func (s sicht) Sonderkosten(alle []store.Sonderkosten) sonderkostenSicht {
	k := sonderkostenSicht{z: s.z, grenze: s.grenze}
	k.Eintraege = slices.DeleteFunc(sonderkostenSichtbareAus(s.z, alle), func(e store.Sonderkosten) bool {
		return !s.grenze.zeigtObjekt(e.Objekt, e.Monat)
	})
	k.Objekte = sonderkostenObjekteFuer(k.objektSichtbar)
	k.ErfassbareObjekte = sonderkostenObjekteFuer(func(o string) bool { return sonderkostenErfassbar(s.z, o) })
	return k
}

// FixMonate are the months ("YYYY-MM") of the visible Fixkosteneingaben.
func (s sicht) FixMonate(eingaben []store.FixkostenEingabeSummary) []string {
	out := make([]string, 0, len(eingaben))
	for _, e := range eingaben {
		if s.grenze.zeigt(e.Monat) {
			out = append(out, e.Monat[:7])
		}
	}
	return out
}

// KannErfassen narrows the right to record Sonderkosten: without any month to
// see there is none to record in.
func (s sicht) KannErfassen(recht bool) bool { return recht && !s.grenze.nichts }

// objektSichtbar reports whether the Objekt has a filter option and a column.
func (k sonderkostenSicht) objektSichtbar(objekt string) bool {
	id, ok := sonderkostenWohnung(objekt)
	return sonderkostenSichtbar(k.z, objekt) && (!ok || !k.grenze.wohnungFremdLeer(id))
}

// Aufstellung is the Aufstellung of the visible entries for filter, without a
// column for a hidden Objekt.
func (k sonderkostenSicht) Aufstellung(filter sonderkostenFilter) sonderkostenAufstellung {
	return baueSonderkostenAufstellung(k.Eintraege, filter).nurObjekte(k.objektSichtbar)
}
