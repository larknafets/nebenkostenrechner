package web

import (
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// meterDisplayOrder is the order of the meters on the Ablesung detail view,
// it matches the wizard's step grouping. Label, unit, Optional and
// Eingerueckt come from the store's meter descriptor.
var meterDisplayOrder = []string{
	"strom_gesamt",
	"strom_einspeisung",
	"strom_wohnung2",
	"strom_waermepumpe",
	"strom_wallbox",
	store.MeterKeyWallboxWohnung1,
	store.MeterKeyWallboxWohnung2,
	"waerme_wohnung1",
	"waerme_wohnung2",
	"wasser_gesamt",
	"wasser_wohnung2",
	"wasser_warmwasseraufbereitung",
}

// meterDisplays resolves meterDisplayOrder against the meter descriptor.
var meterDisplays = func() []store.Meter {
	out := make([]store.Meter, 0, len(meterDisplayOrder))
	for _, key := range meterDisplayOrder {
		m, ok := store.MeterByKey(key)
		if !ok {
			panic("unknown meter key " + key)
		}
		if m.Unit == "m3" {
			m.Unit = "m³"
		}
		out = append(out, m)
	}
	return out
}()

// meterZeile is one row of the Zähler table on the Ablesung detail view.
type meterZeile struct {
	Label   string
	Value   float64
	Unit    string
	Diff    string
	Erfasst bool
	// Optional/Eingerueckt: see meterDisplay.
	Optional    bool
	Eingerueckt bool
	// NichtBerechenbar: the Stand exists, but the consumption can't be
	// computed because the previous reading lacks it.
	NichtBerechenbar bool
	// Abgeleitet: Wohnung 1 has no meter, this row shows its remainder
	// (italic), only Diff is set.
	Abgeleitet bool
}

// formatMeterDiff renders one meter's absolute change since the previous
// reading (Ticket #73), "+"-prefixed when it rose (the normal case - a
// meter reading only falls after a meter swap/correction, where the bare
// minus sign from formatDecimalDE2 already reads correctly), padded to 2
// decimal places (Ticket #76) like every other displayed consumption
// value.
func formatMeterDiff(current, previous float64) string {
	diff := current - previous
	sign := ""
	if diff > 0 {
		sign = "+"
	}
	return sign + formatDecimalDE2(diff)
}

// handleAblesungDetail shows one period's meter readings and full cost
// breakdown (Kostenaufstellung, Ticket #43, generalized from the old
// "letzte Ablesung" view to any period by id), with a dropdown to jump to
// any other period.
func handleAblesungDetail(z *Zugang) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		periodID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "invalid period id", http.StatusBadRequest)
			return
		}

		// One load serves the Ablesung, its Vorperiode, the dropdown and the
		// Kosten: ds.Periods is ordered oldest first by reading date, then id.
		ds, err := store.LadeDatenstand(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// Data of an apartment (its meters, its Rest row, its cost columns and
		// switches) appears only for a viewer who may see that apartment, matched
		// by id (#551). House data stays with the house rights.
		zugriff := z.Zugriff(r)
		sicht := sichtFuer(zugriff, ds.Apartments, ds.Mietverhaeltnisse)

		var period *store.LatestPeriod
		var vorperiode []store.PeriodReadings
		allPeriods := make([]store.PeriodSummary, len(ds.Periods))
		for i, p := range ds.Periods {
			allPeriods[len(ds.Periods)-1-i] = store.PeriodSummary{ID: p.ID, ReadingDate: p.ReadingDate, Monat: p.Monat}
			if p.ID != periodID {
				continue
			}
			period = p
			if i > 0 {
				v := ds.Periods[i-1]
				vorperiode = []store.PeriodReadings{{ID: v.ID, ReadingDate: v.ReadingDate, Readings: v.Readings}}
			}
		}
		sichtbar, ohneVorgaenger := sicht.grenze.ablesungen(allPeriods)
		if _, ok := ohneVorgaenger[periodID]; !ok {
			http.NotFound(w, r)
			return
		}

		// ZeitraumStart is the immediately preceding period's ReadingDate -
		// the values shown here are the *consumption over that interval*,
		// not just a single point-in-time reading, so the detail view
		// spells out the whole span, not only its end date.
		var zeitraumStart string
		if len(vorperiode) > 0 && !ohneVorgaenger[periodID] {
			zeitraumStart = vorperiode[0].ReadingDate
		}

		// The apartments of another Mietverhaeltnis stay out (#662).
		sicht = sicht.fremdImMonat(ablesungsMonat(allPeriods, slices.IndexFunc(allPeriods, func(p store.PeriodSummary) bool { return p.ID == periodID })))

		status := period.Teilstand()

		v := calc.KostenAus(ds)
		ablesung, _ := v.Ablesung(period.ID)
		k := ablesung.Kosten

		fix := fixkostenAnsicht(ds, period)
		// Empty without an Eingabe, the allocation then takes the default.
		var reihenfolge store.PVReihenfolge
		eingabeDesMonats := v.Eingabe(period.Monat)
		if eingabeDesMonats != nil {
			reihenfolge = eingabeDesMonats.PVReihenfolge
		}
		var hinweis *fixkostenHinweis
		stromKWh := k.Strom
		if ablesung.Grund == calc.GrundFixkostenFehlen {
			hinweis = ablesungFixkostenHinweis(v, period.Monat)
			if len(vorperiode) > 0 {
				verbrauch := make(map[string]float64, len(store.MeterKeys))
				for _, key := range store.MeterKeys {
					verbrauch[key], _ = store.Verbrauch(period.Readings, vorperiode[0].Readings, key)
				}
				stromKWh = calc.StromZuteilung(verbrauch, reihenfolge)
			}
		}

		a := sicht.Ablesung(period, vorperiode, status, stromKWh, reihenfolge)

		data := struct {
			navData
			store.TeilstandStatus
			Aktuell       string
			Period        *store.LatestPeriod
			AllPeriods    []periodListItem
			Apartments    []store.Apartment
			ZeitraumStart string
			// Erste: no Ablesung before this one at all.
			Erste   bool
			Meters  []meterZeile
			Strom   *calc.StromErgebnis
			Kaskade []kaskadeZeile
			// PVVorlaeufig marks a cascade in the default order because the month
			// has no Fixkosteneingabe (#619).
			PVVorlaeufig bool
			// Wallbox rows and notes of the Strom table, trimmed by the sicht (#574).
			SiehtWallboxen         bool
			WallboxZeilen          []wallboxZeile
			WallboxNichtZugeordnet bool
			WallboxEinzelHinweis   bool
			WallboxEinzelSumme     float64
			// WallboxWarnung is the warning of a missing value of Wallbox 2,
			// "" without one (#614).
			WallboxWarnung string
			// SiehtW1/SiehtW2: the viewer may see that apartment, its columns,
			// rows and switches are in the page only then (#551).
			SiehtW1, SiehtW2 bool
			PVSumme          float64
			// WasserW1/W2 are the results in the heading of the Wasser block.
			WasserW1, WasserW2 float64
			Wasser             *calc.WasserErgebnis
			Heizung            *calc.HeizungErgebnis
			Einspeisung        *calc.EinspeisungErgebnis
			// WaermeProzent/FlaecheProzent are the Heizungs-Gewichtung of the
			// Stammdaten, as the Heizung block names it.
			WaermeProzent, FlaecheProzent int
			KostenNote                    string
			MonatLabel                    string
			// FixkostenBanner is set right after saving an Ablesung whose
			// Abrechnungsmonat lacks its Fixkosten (#366).
			FixkostenBanner *fixkostenHinweis

			// Fix reads the Fixkosteneingabe of the month, FixkostenHinweis
			// is set when it is missing (#359), instead of the Euro blocks.
			Fix              ablesungFixkosten
			FixkostenHinweis *fixkostenHinweis
			// KannKorrigieren shows the correct/complete button (Vermieter, or
			// a Teilstand the user may complete).
			KannKorrigieren bool
		}{
			navData:         z.NavData(r),
			TeilstandStatus: status,
			Aktuell:         "ablesungen-detail",
			Period:          period,
			AllPeriods:      periodListItems(sichtbar),
			Apartments:      a.Apartments,
			ZeitraumStart:   zeitraumStart,
			Erste:           len(vorperiode) == 0,
			Meters:          a.Meters,
			Strom:           k.Strom,
			Kaskade:         a.Kaskade,
			PVVorlaeufig:    eingabeDesMonats == nil,
			SiehtWallboxen:  a.SiehtWallboxen,
			WallboxZeilen:   a.WallboxZeilen,

			WallboxNichtZugeordnet: a.WallboxNichtZugeordnet,
			WallboxEinzelHinweis:   a.WallboxEinzelHinweis,
			WallboxEinzelSumme:     a.WallboxEinzelSumme,
			SiehtW1:                a.SiehtW1,
			SiehtW2:                a.SiehtW2,
			PVSumme:                pvGedeckt(stromKWh),
			Wasser:                 k.Wasser,
			Heizung:                k.Heizung,
			Einspeisung:            k.Einspeisung,
			KostenNote:             kostenHinweis(ablesung.Grund),
			MonatLabel:             store.MonatLabel(period.Monat),
			Fix:                    fix,
			FixkostenHinweis:       hinweis,
		}
		data.WaermeProzent = int(math.Round(ds.Haus.HeizungWaermeGewichtung * 100))
		data.FlaecheProzent = 100 - data.WaermeProzent
		if a.Wallbox2Fehlt {
			data.WallboxWarnung = wallboxWarnung(data.MonatLabel)
		}
		if wa := k.Wasser; wa != nil {
			data.WasserW1 = calc.SummeGerundet(wa.KostenFrischwasserW1, wa.KostenAbwasserW1)
			data.WasserW2 = calc.SummeGerundet(wa.KostenFrischwasserW2, wa.KostenAbwasserW2)
		}
		data.KannKorrigieren = data.Vermieter || (data.IstTeilstand && data.KannAblesungAnlegen)
		// One note per page: the banner only where the Kostenbereich shows none
		// (Teilstand, first Ablesung).
		if r.URL.Query().Get(fixkostenFehlenParam) != "" && hinweis == nil {
			data.FixkostenBanner = ablesungFixkostenHinweis(v, period.Monat)
		}

		if err := ablesungTemplate.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// ablesungFixkosten is what the Ablesung detail view reads from the
// Fixkosteneingabe of the Abrechnungsmonat: prices, Wallbox-Zuordnung and
// PV-Gutschrift (#359). Vorhanden is false when the month has no Eingabe.
type ablesungFixkosten struct {
	Vorhanden bool
	EingabeID int64
	Preise    []fixkostenDetailPreis
	// WallboxZuordnung is the note on the choice of the month (#612).
	WallboxZuordnung string
	PVGutschriftW1   bool
}

// fixkostenAnsicht finds the Fixkosteneingabe of the period's Abrechnungsmonat
// (the last one if there are several, like the calculation does).
func fixkostenAnsicht(ds *store.Datenstand, period *store.LatestPeriod) ablesungFixkosten {
	var eingabe *store.FixkostenEingabeDetails
	for _, e := range ds.Eingaben {
		if e.Monat == period.Monat {
			eingabe = e
		}
	}
	if eingabe == nil {
		return ablesungFixkosten{}
	}
	preise, _ := buildFixkostenDetailPreise(eingabe, func(int64) bool { return true })
	return ablesungFixkosten{
		Vorhanden: true, EingabeID: eingabe.ID, Preise: preise,
		WallboxZuordnung: wallboxZuordnungText(eingabe.WallboxZuordnung), PVGutschriftW1: eingabe.PVGutschriftW1,
	}
}

// kaskadeZeile is one stage of the Netzbezug allocation as the Ablesung view
// shows it: Verbrauch = Anteil + PV, Uebrig = Uebrig of the row above - Anteil.
// The first row (Netzbezug) only has Uebrig, the last row (Wohnung 1) has no
// Zähler: HatVerbrauch is false, its Verbrauch and PV are not measurable.
type kaskadeZeile struct {
	Label        string
	Gesamt       bool
	HatVerbrauch bool
	Verbrauch    float64
	Anteil       float64
	PV           float64
	Uebrig       float64
}

// kaskadeZeilen lays out the allocation row by row in calculation order (the
// reverse PV order of the month, #619), nil without a result (Teilstand, first
// Ablesung).
func kaskadeZeilen(s *calc.StromErgebnis) []kaskadeZeile {
	if s == nil {
		return nil
	}
	out := []kaskadeZeile{{Label: "Netzbezug Gesamt", Gesamt: true, Uebrig: s.NetzbezugGesamtKWh}}
	for i, st := range s.Stufen() {
		out = append(out, kaskadeZeile{Label: fmt.Sprintf("%d. %s", i+1, st.Verbraucher.Label()), HatVerbrauch: true,
			Verbrauch: st.VerbrauchKWh, Anteil: st.AnteilKWh, PV: st.PVKWh, Uebrig: st.UebrigKWh})
	}
	return append(out, kaskadeZeile{Label: fmt.Sprintf("%d. Wohnung 1 (Rest)", len(out)), Anteil: s.W1RestKWh})
}

// pvGedeckt is the PV-covered sum of the three submeters, 0 without a result.
func pvGedeckt(s *calc.StromErgebnis) float64 {
	if s == nil {
		return 0
	}
	return s.PVGedecktKWh()
}

// wohnung1RestZeile is the italic remainder row of apartment 1, which has no
// meter: it follows the last meter of the Strom group (key) or the Wasser
// group, so a new meter at the end of a group in meterDisplayOrder moves the
// anchor (TestWohnung1RestZeile_AnkerLetzterZaehler). nil when the row does not apply: Strom only while the grid draw
// leaves a remainder (otherwise PV covered it and the amount is unknown),
// and only when every consumption it depends on is recorded in both readings.
func wohnung1RestZeile(key, unit string, cur, vor map[string]float64, reihenfolge store.PVReihenfolge) *meterZeile {
	var label string
	var rest float64
	switch key {
	case store.MeterKeyWallboxWohnung2:
		verbrauch := make(map[string]float64, len(store.MeterKeys))
		for _, k := range store.MeterKeys {
			v, ok := store.Verbrauch(cur, vor, k)
			if !ok {
				return nil
			}
			verbrauch[k] = v
		}
		if rest = calc.StromZuteilung(verbrauch, reihenfolge).W1RestKWh; rest <= 0 {
			return nil
		}
		label = "Strom Wohnung 1 (Rest)"
	case "wasser_warmwasseraufbereitung":
		verbrauch := make(map[string]float64, 3)
		for _, k := range []string{"wasser_gesamt", "wasser_wohnung2", key} {
			v, ok := store.Verbrauch(cur, vor, k)
			if !ok {
				return nil
			}
			verbrauch[k] = v
		}
		rest, label = calc.WasserRestW1(verbrauch), "Wasser Wohnung 1 (Rest)"
	default:
		return nil
	}
	return &meterZeile{Label: label, Unit: unit, Diff: formatMeterDiff(rest, 0), Abgeleitet: true}
}
