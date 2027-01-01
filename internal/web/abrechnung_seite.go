package web

import (
	"fmt"
	"math"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"time"

	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/steuer"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// personenZelle renders one occupant count for the Anhang: "-" if the source
// has no value for the apartment that month.
func personenZelle(m map[int64]float64, apartmentID int64) string {
	n, ok := m[apartmentID]
	if !ok {
		return "-"
	}
	return formatDecimalDE(n)
}

// abrechnungJahre lists the years there is data for - from the Ablesungen
// (by Abrechnungsmonat, else reading date) and the Fixkosteneingaben - newest
// first.
func abrechnungJahre(d abr.Daten) []int {
	seen := map[int]bool{}
	for _, p := range d.Periods {
		if y, ok := store.Abrechnungsmonat(p.Monat).Jahr(); ok {
			seen[y] = true
		} else if t, err := time.Parse("2006-01-02", p.ReadingDate); err == nil {
			seen[t.Year()] = true
		}
	}
	for _, e := range d.Eingaben {
		if y, ok := store.Abrechnungsmonat(e.Monat).Jahr(); ok {
			seen[y] = true
		}
	}
	out := make([]int, 0, len(seen))
	for y := range seen {
		out = append(out, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(out)))
	return out
}

// standardWohnung is the preselected apartment: the first rented one, else
// the first apartment.
func standardWohnung(apartments []store.Apartment) int64 {
	for _, a := range apartments {
		if a.Vermietet() {
			return a.ID
		}
	}
	return apartments[0].ID
}

// abrechnungWahl is one entry of the Mietverhältnis selection, ID 0 the
// internal overview of an apartment in Eigennutzung.
type abrechnungWahl struct {
	ID   int64
	Text string
}

// mietverhaeltnisName is the name of a Mietverhaeltnis as a page shows it.
func mietverhaeltnisName(m store.Mietverhaeltnis) string {
	if m.Name == "" {
		return "ohne Name"
	}
	return m.Name
}

// mietverhaeltnisText is a Mietverhaeltnis as an entry of a selection, which
// starts with a capital letter.
func mietverhaeltnisText(m store.Mietverhaeltnis) string {
	name := m.Name
	if name == "" {
		name = "Ohne Name"
	}
	return name + ", " + m.Zeitraum()
}

// abrechnungAuswahl returns the choices of the Mietverhältnis selection of the
// apartment in jahr, the chosen one (gewaehlt if among them, else the last)
// and the data its Abrechnung is computed from. The internal overview is one if
// a recorded month of jahr belongs to no Mietverhältnis. An apartment without
// any has no choices.
func abrechnungAuswahl(d abr.Daten, apartmentID int64, jahr int, gewaehlt int64) (wahlen []abrechnungWahl, id int64, sicht abr.Daten) {
	mv := abr.AbrechnungMietverhaeltnisse(d.Mietverhaeltnisse, apartmentID, jahr)
	for _, m := range mv {
		wahlen = append(wahlen, abrechnungWahl{ID: m.ID, Text: mietverhaeltnisText(m)})
	}
	for _, a := range d.Apartments {
		if a.ID == apartmentID && !a.Vermietet() && abrechnungEigeneMonate(d, mv, a.ID, jahr) {
			wahlen = append(wahlen, abrechnungWahl{Text: "Interne Übersicht (Eigennutzung)"})
		}
	}
	if len(wahlen) == 0 {
		return nil, 0, d
	}
	id = wahlen[len(wahlen)-1].ID
	if slices.ContainsFunc(wahlen, func(w abrechnungWahl) bool { return w.ID == gewaehlt }) {
		id = gewaehlt
	}
	for _, m := range mv {
		if m.ID == id {
			d = abr.AbrechnungMit(d, m)
		}
	}
	return wahlen, id, d
}

// abrechnungEigeneMonate reports whether the internal overview has a month to
// show: the apartment has Mietverhältnisse (mv are those of jahr) and a recorded
// month of jahr is in none of them.
func abrechnungEigeneMonate(d abr.Daten, mv []store.Mietverhaeltnis, apartmentID int64, jahr int) bool {
	if len(d.Periods) == 0 || !d.AbrechnungHatMietverhaeltnisse(apartmentID) {
		return false
	}
	_, beginn, err := abr.Erfassungsbeginn(d.Periods[0])
	if err != nil {
		return false
	}
	for m := time.January; m <= time.December; m++ {
		monat := fmt.Sprintf("%d-%02d-01", jahr, m)
		if _, ok := store.MietverhaeltnisIm(mv, apartmentID, monat); !ok && monat >= beginn.Format("2006-01-02") {
			return true
		}
	}
	return false
}

// standardJahr is the preselected year, jahre being newest first and jetzt
// the current calendar year. In this order: the newest year not after jetzt
// the check passes for the apartment; else jetzt if it has data; else the
// newest year with data not after jetzt; else the newest year (only future
// data, the page needs some year and then shows its Mängelliste).
func standardJahr(d abr.Daten, jahre []int, apartmentID int64, jetzt int) (int, error) {
	for _, y := range jahre {
		if y > jetzt {
			continue
		}
		_, _, sicht := abrechnungAuswahl(d, apartmentID, y, 0)
		p, err := abr.Pruefe(sicht, y, abr.GanzesJahr, apartmentID)
		if err != nil {
			return 0, err
		}
		if p.Abrechenbar() {
			return y, nil
		}
	}
	for _, y := range jahre {
		if y <= jetzt {
			return y, nil
		}
	}
	return jahre[0], nil
}

// monatOption is one entry of the Von-/Bis-Monat selection.
type monatOption struct {
	Nr   int
	Name string
}

// abrechnungSeite is the data of the /abrechnung page.
type abrechnungSeite struct {
	navData
	Aktuell string

	// KeineDaten is true if there is no Ablesung or Fixkosteneingabe at
	// all - the page then shows only a note, no selection.
	KeineDaten bool
	Jahre      []int
	Jahr       int
	// Teilzeitraum is the checkbox "abweichender Zeitraum", Bereich its
	// Von-/Bis-Monat (1-12, the whole year unless the checkbox is set and
	// the range is valid).
	Teilzeitraum bool
	Bereich      abr.Monatsbereich
	Monate       []monatOption
	Apartments   []store.Apartment
	ApartmentID  int64
	// Apartment is the settled one, with the name and address of the chosen
	// Mietverhältnis.
	Apartment store.Apartment
	// Mietverhaeltnisse is the selection of the year, MietverhaeltnisID the
	// chosen entry. OhneMietverhaeltnis is true if the apartment has some, but
	// none in the year.
	Mietverhaeltnisse   []abrechnungWahl
	MietverhaeltnisID   int64
	OhneMietverhaeltnis bool
	Haus                store.Haus

	// Steuer is the Steuerübersicht (art=steuer), nil for the Nebenkosten-
	// abrechnung. The page then shows only Art and Jahr.
	Steuer *steuerSeitenModell

	Ergebnis abr.Ergebnis
	// Vorschlag is the suggested Nebenkostenabschlag, nil unless the page
	// shows the last closed year of a rented apartment (#651). In print it
	// stands only as the Hochrechnung of the Anhang (#707).
	Vorschlag *abr.Vorschlag
	// Anschreiben is the letter in front of the Abrechnung, nil without one.
	Anschreiben *anschreiben
	// Von/Bis are the period's days ("YYYY-MM-DD") and Erstellt the day of
	// the call, for the head.
	Von, Bis, Erstellt string
	Eigennutzung       bool
	// GewichtungWaerme/GewichtungFlaeche are the Heizungs-Gewichtung as
	// whole percent, for the explanation of the Verteilerschlüssel.
	GewichtungWaerme, GewichtungFlaeche int
	// SaldoText is the balance with a leading minus for a Nachzahlung, so it
	// stays readable in black and white print.
	SaldoText string
	// Hinweise are notes for the person creating the Abrechnung, shown on
	// screen only (not in print).
	Hinweise []string
	// WallboxWarnung is the warning of a missing value of Wallbox 2 in the
	// months of the Zeitraum, "" without one, screen only (#614). The page is
	// Vermieter only, so it needs no further check.
	WallboxWarnung string
	// PVSaetze say in which order the PV was distributed, part of the printed
	// statement (#622).
	PVSaetze []string
}

// handleAbrechnung serves GET /abrechnung?jahr=&wohnung= (Issue #167). It
// sits behind NurVermieter: the Abrechnung carries names, addresses and the
// IBAN. An invalid or missing jahr/wohnung falls back to the preselection.
func handleAbrechnung(z *Zugang, jahrJetzt func() int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())

		daten, err := ladeAbrechnungDaten(db)
		if err != nil {
			http.Error(w, "abrechnung: "+err.Error(), http.StatusInternalServerError)
			return
		}
		apartments, haus := daten.Pruef.Apartments, daten.Pruef.Haus

		data := abrechnungSeite{navData: z.NavData(r), Aktuell: "abrechnung", Apartments: apartments, Haus: haus}
		if r.URL.Query().Get("art") == "steuer" {
			data.Jahre = steuer.Jahre(daten)
			if len(data.Jahre) == 0 {
				data.KeineDaten = true
			} else {
				data.Jahr = steuerJahr(data.Jahre, r.URL.Query().Get("jahr"), jahrJetzt())
				data.Steuer = &steuerSeitenModell{Uebersicht: steuer.Berechne(daten, data.Jahr, uhr())}
			}
			renderAbrechnung(w, data)
			return
		}
		data.Jahre = abrechnungJahre(daten.Pruef)
		if len(data.Jahre) == 0 {
			data.KeineDaten = true
			renderAbrechnung(w, data)
			return
		}

		data.ApartmentID = standardWohnung(apartments)
		if id, err := strconv.ParseInt(r.URL.Query().Get("wohnung"), 10, 64); err == nil {
			for _, ap := range apartments {
				if ap.ID == id {
					data.ApartmentID = id
				}
			}
		}

		data.Jahr, err = standardJahr(daten.Pruef, data.Jahre, data.ApartmentID, jahrJetzt())
		if err != nil {
			http.Error(w, "abrechnung: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if y, err := strconv.Atoi(r.URL.Query().Get("jahr")); err == nil {
			for _, known := range data.Jahre {
				if known == y {
					data.Jahr = y
				}
			}
		}

		data.Bereich = abr.GanzesJahr
		for i, name := range store.Monatsnamen {
			data.Monate = append(data.Monate, monatOption{Nr: i + 1, Name: name})
		}
		if r.URL.Query().Get("teil") == "1" {
			von, _ := strconv.Atoi(r.URL.Query().Get("von"))
			bis, _ := strconv.Atoi(r.URL.Query().Get("bis"))
			if b := (abr.Monatsbereich{Von: von, Bis: bis}); b.Gueltig() {
				data.Teilzeitraum, data.Bereich = true, b
			}
		}

		// -1 is no entry: without the parameter the preselection counts.
		gewaehlt, err := strconv.ParseInt(r.URL.Query().Get("mietverhaeltnis"), 10, 64)
		if err != nil {
			gewaehlt = -1
		}
		abrechnung := daten
		data.Mietverhaeltnisse, data.MietverhaeltnisID, abrechnung.Pruef = abrechnungAuswahl(daten.Pruef, data.ApartmentID, data.Jahr, gewaehlt)
		data.OhneMietverhaeltnis = daten.Pruef.AbrechnungHatMietverhaeltnisse(data.ApartmentID) &&
			len(abr.AbrechnungMietverhaeltnisse(daten.Pruef.Mietverhaeltnisse, data.ApartmentID, data.Jahr)) == 0
		for _, ap := range abrechnung.Pruef.Apartments {
			if ap.ID == data.ApartmentID {
				data.Apartment = ap
			}
		}
		data.Eigennutzung = !data.Apartment.Vermietet()

		data.Ergebnis, err = abr.Berechne(abrechnung, data.Jahr, data.Bereich, data.ApartmentID)
		if err != nil {
			http.Error(w, "abrechnung: "+err.Error(), http.StatusInternalServerError)
			return
		}
		// On 31 December the year is closed once December is recorded (#698).
		heute := uhr()
		jahrMorgen := heute.AddDate(0, 0, 1).Year()
		data.Vorschlag = abr.Abschlagsvorschlag(daten, data.ApartmentID, data.Jahr, jahrMorgen)
		data.Erstellt = heute.Format("2006-01-02")
		if ab := data.Ergebnis.Abrechnung; ab != nil {
			data.Von, data.Bis = ab.Zeitraum.Von.Format("2006-01-02"), ab.Zeitraum.Bis.Format("2006-01-02")
			if ab.Saldo != nil {
				data.SaldoText = saldoText(ab.Saldo)
			}
			data.GewichtungWaerme = int(math.Round(ab.Gewichtung * 100))
			data.GewichtungFlaeche = 100 - data.GewichtungWaerme
			data.Hinweise = abrechnungHinweise(ab, data.Eigennutzung)
			data.WallboxWarnung = abrechnungWallboxWarnung(daten.Kosten, data.Jahr, abr.Monatsbereich{Von: int(ab.Zeitraum.ErsterMonat.Month()), Bis: int(ab.Zeitraum.LetzterMonat.Month())})
			data.PVSaetze = abrechnungPVSaetze(daten.Kosten, ab.Zeitraum)
			if !data.Eigennutzung && len(data.PVSaetze) > 1 {
				data.Hinweise = append(data.Hinweise, pvWechselHinweis)
			}
			// A letter only for one Mietverhältnis and its whole Zeitraum.
			i := slices.IndexFunc(daten.Pruef.Mietverhaeltnisse, func(m store.Mietverhaeltnis) bool { return m.ID == data.MietverhaeltnisID })
			switch {
			case i < 0 || data.Bereich != abr.GanzesJahr:
			case ab.Saldo == nil:
				data.Hinweise = append(data.Hinweise, "Kein Anschreiben, das Ergebnis ist nicht berechenbar. "+ab.Monatsverlauf.Uebertrag.Hinweis)
			default:
				letztesJahr := abr.LetztesAbgeschlossenesJahr(daten.Pruef, jahrMorgen)
				data.Anschreiben = neuesAnschreiben(ab, daten.Pruef.Mietverhaeltnisse[i], haus, data.Vorschlag, r.URL.Query(), letztesJahr, heute)
			}
		}

		renderAbrechnung(w, data)
	}
}

func renderAbrechnung(w http.ResponseWriter, data abrechnungSeite) {
	if err := abrechnungTemplate.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// saldoText formats the balance as "Betrag EUR", with a leading "- " for a
// Nachzahlung.
func saldoText(s *calc.AbschlagSaldo) string {
	text := formatEuroDE(s.Betrag()) + " €"
	if s.Nachzahlung() {
		return "- " + text
	}
	return text
}

// abrechnungHinweise are the screen-only notes for the person creating the
// Abrechnung - only for a rented apartment, the Eigennutzung overview has no
// legal deadlines.
func abrechnungHinweise(ab *abr.Jahresabrechnung, eigennutzung bool) []string {
	if eigennutzung {
		return nil
	}
	var out []string
	// Without a Ergebnis (Übertrag not calculable) there is no Nachzahlung to
	// demand, so no Frist.
	if ab.Saldo != nil && ab.Saldo.Nachzahlung() {
		frist := time.Date(ab.Zeitraum.Bis.Year()+1, ab.Zeitraum.Bis.Month()+1, 0, 0, 0, 0, 0, time.UTC)
		out = append(out, fmt.Sprintf("Frist: Die Abrechnung muss den Mieter:innen bis zum %s zugehen, sonst ist eine Nachforderung ausgeschlossen (§ 556 Abs. 3 BGB).", frist.Format("02.01.2006")))
	}
	if ab.Zeitraum.Teilzeitraum {
		out = append(out, "Wechsel der Mietpartei: Ein Monat gehört ganz zu dem Zeitraum, in den die Ablesung seines Abrechnungsmonats fällt, auch bei einem Wechsel mitten im Monat. Jedes Mietverhältnis hat seine eigene Abrechnung.")
	}
	out = append(out, "Aufbewahrung: Den verschickten Stand als PDF aufbewahren, die App speichert nichts.")

	var geteilt []string
	for _, z := range ab.Fixkosten {
		if z.Geteilt && (len(geteilt) == 0 || geteilt[len(geteilt)-1] != z.Position) {
			geteilt = append(geteilt, z.Position)
		}
	}
	if len(geteilt) > 0 {
		out = append(out, fmt.Sprintf("Wechsel des Verteilerschlüssels im Jahr bei: %s. Ein anderer Umlageschlüssel muss den Mieter:innen in Textform vor Beginn des Abrechnungszeitraums erklärt werden (§ 556a Abs. 2 BGB).", joinDE(geteilt)))
	}
	return out
}

// pvWechselHinweis warns of a change of the PV order within the Zeitraum, it
// moves costs like another Verteilerschluessel.
const pvWechselHinweis = "Wechsel der PV-Reihenfolge im Jahr. Sie verschiebt Kosten: Prüfe, ob der Wechsel wie ein anderer Umlageschlüssel den Mieter:innen in Textform vor Beginn des Abrechnungszeitraums erklärt werden muss (§ 556a Abs. 2 BGB)."

// abrechnungWallboxWarnung names the months of bereich in jahr that lack the
// value of Wallbox 2, "" without one, the same above both Abrechnungen. Once
// a month of bereich has the value, every month without it counts: there the
// order within the Wallboxen has no effect. A value that is never recorded is
// only missed with "je Wohnung eine", where its costs go to neither apartment.
func abrechnungWallboxWarnung(v *calc.Verbrauchskosten, jahr int, bereich abr.Monatsbereich) string {
	var fehlt, ohneKosten [12]bool
	aufgeteilt := false
	for _, a := range v.Berechenbare() {
		m, err := time.Parse("2006-01-02", a.Period.Monat)
		s := a.Kosten.Strom
		if err != nil || s == nil || m.Year() != jahr || int(m.Month()) < bereich.Von || int(m.Month()) > bereich.Bis {
			continue
		}
		if s.WallboxW2Gemessen {
			aufgeteilt = true
		} else {
			fehlt[m.Month()-1] = true
		}
		if s.Wallbox2Fehlt() {
			ohneKosten[m.Month()-1] = true
		}
	}
	nachsatz := ". Die Wallbox-Reihenfolge wirkt in diesen Monaten nicht."
	if !aufgeteilt {
		fehlt, nachsatz = ohneKosten, ""
	}
	var monate []string
	for i, name := range store.Monatsnamen {
		if fehlt[i] {
			monate = append(monate, name)
		}
	}
	if len(monate) == 0 {
		return ""
	}
	return wallboxWarnung(monate...) + nachsatz
}

// abrechnungPVSaetze names the PV order of the Zeitraum, one sentence per
// order with its months, without them if there is only one. Only months with
// Verbrauchskosten count: in the others (the Ausgangsstand) no PV was
// distributed. A Zeitraum without any such month still gets its sentence, from
// the Fixkosteneingaben of its months, the default for a month without one.
func abrechnungPVSaetze(v *calc.Verbrauchskosten, z abr.Zeitraum) []string {
	// genannt are the months the sentences name.
	var genannt [12]bool
	for _, a := range v.Berechenbare() {
		m, err := time.Parse("2006-01-02", a.Period.Monat)
		if err == nil && !m.Before(z.ErsterMonat) && !m.After(z.LetzterMonat) {
			genannt[m.Month()-1] = true
		}
	}
	if genannt == [12]bool{} {
		for m := z.ErsterMonat; !m.After(z.LetzterMonat); m = m.AddDate(0, 1, 0) {
			genannt[m.Month()-1] = true
		}
	}
	// saetze are in the order of their first month.
	var saetze []string
	monate := map[string][]string{}
	for i, name := range store.Monatsnamen {
		if !genannt[i] {
			continue
		}
		var reihenfolge store.PVReihenfolge
		var zuerst store.PVWallbox
		if e := v.Eingabe(time.Date(z.Jahr, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")); e != nil {
			reihenfolge, zuerst = e.PVReihenfolge, e.PVWallboxZuerst
		}
		satz := pvSatz(reihenfolge.OderVorgabe(), zuerst.OderVorgabe())
		if monate[satz] == nil {
			saetze = append(saetze, satz)
		}
		monate[satz] = append(monate[satz], name)
	}
	if len(saetze) > 1 {
		for i, satz := range saetze {
			saetze[i] = joinDE(monate[satz]) + ": " + satz
		}
	}
	return saetze
}

// pvSatz is the sentence of one PV order, apartment 1 first. It always names
// the order inside the Wallboxen, the setting, whether a month was split or not.
func pvSatz(r store.PVReihenfolge, zuerst store.PVWallbox) string {
	namen := pvNamen(r, func(v store.PVVerbraucher) string {
		switch v {
		case store.PVWallboxen:
			return fmt.Sprintf("die Wallboxen (%s vor %s)", zuerst.Label(), zuerst.Andere().Label())
		case store.PVWaermepumpe:
			return "die " + v.Label()
		}
		return v.Label()
	})
	return "PV ging zuerst an Wohnung 1, danach an " + joinDE(namen) + "."
}

// joinDE joins names with ", ", the last one with " und ".
func joinDE(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	}
	out := ""
	for i, n := range names[:len(names)-1] {
		if i > 0 {
			out += ", "
		}
		out += n
	}
	return out + " und " + names[len(names)-1]
}
