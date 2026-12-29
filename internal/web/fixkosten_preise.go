package web

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// fixkostenSwitchHinweis is the help text of a switch in the form, by Switch.Name.
var fixkostenSwitchHinweis = map[string]string{
	"PVGutschriftW1": "Die Vergütung für den eingespeisten PV-Strom dieses Monats erhöht das Guthaben von Wohnung 1. Ohne Häkchen wird sie keiner Wohnung gutgeschrieben.",
}

// fixkostenPreisFeld is a price input of the form, Wert ready for value=.
type fixkostenPreisFeld struct {
	Name, Label, Wert string
}

// fixkostenHaekchenFeld is a switch checkbox of the form.
type fixkostenHaekchenFeld struct {
	Name, Label, Hinweis string
	An                   bool
}

// The choice "Wallbox-Zuordnung" of a month (#611): the form field, the CSV
// column and the column of the old switch, which an import still reads.
const (
	wallboxZuordnungFeld = "wallbox_zuordnung"
	wallboxAltSpalte     = "wallbox_komplett_wohnung1"
)

// wallboxZuordnungOption is one option of the select.
type wallboxZuordnungOption struct {
	Wert, Label string
	Gewaehlt    bool
}

// buildWallboxZuordnungOptionen prefills the select from the Eingabe to start
// from, "je Wohnung eine" without one.
func buildWallboxZuordnungOptionen(vorlage *store.FixkostenEingabeDetails) []wallboxZuordnungOption {
	gewaehlt := store.WallboxJeWohnung
	if vorlage != nil {
		gewaehlt = vorlage.WallboxZuordnung
	}
	var out []wallboxZuordnungOption
	for _, z := range store.WallboxZuordnungen {
		out = append(out, wallboxZuordnungOption{Wert: string(z), Label: z.Label(), Gewaehlt: z == gewaehlt})
	}
	return out
}

// pvPlatzFelder are the form fields of the three places of the PV order (#619).
var pvPlatzFelder = []string{"pv_platz_1", "pv_platz_2", "pv_platz_3"}

// pvPlatz is the select of one place.
type pvPlatz struct {
	Name, Label string
	Optionen    []pvOption
}

type pvOption struct {
	Wert, Label string
	Gewaehlt    bool
}

// buildPVPlaetze prefills the three places from the Eingabe to start from,
// with the default order without one.
func buildPVPlaetze(vorlage *store.FixkostenEingabeDetails) []pvPlatz {
	var reihenfolge store.PVReihenfolge
	if vorlage != nil {
		reihenfolge = vorlage.PVReihenfolge
	}
	gewaehlt := reihenfolge.Plaetze()
	out := make([]pvPlatz, len(pvPlatzFelder))
	for i, name := range pvPlatzFelder {
		out[i] = pvPlatz{Name: name, Label: fmt.Sprintf("%d. Platz", i+1)}
		for _, v := range store.PVVerbraucherAlle {
			out[i].Optionen = append(out[i].Optionen, pvOption{Wert: string(v), Label: v.Label(), Gewaehlt: v == gewaehlt[i]})
		}
	}
	return out
}

// pvWallboxFeld is the form field of the box that gets the PV first inside
// the Wallboxen (#620).
const pvWallboxFeld = "pv_wallbox_zuerst"

// buildPVWallboxOptionen prefills the choice from the Eingabe to start from,
// Wallbox 1 without one.
func buildPVWallboxOptionen(vorlage *store.FixkostenEingabeDetails) []pvOption {
	gewaehlt := store.PVWallbox1
	if vorlage != nil {
		gewaehlt = vorlage.PVWallboxZuerst
	}
	var out []pvOption
	for _, w := range []store.PVWallbox{store.PVWallbox1, store.PVWallbox2} {
		out = append(out, pvOption{Wert: string(w), Label: w.Label(), Gewaehlt: w == gewaehlt})
	}
	return out
}

// pvReihenfolgeSpalte is the CSV column of the PV order (#621). The column of
// the box has the name of the form field, pvWallboxFeld.
const pvReihenfolgeSpalte = "pv_reihenfolge"

// pvReihenfolgeText lists the order of a month, apartment 1 always first.
func pvReihenfolgeText(r store.PVReihenfolge) string {
	namen := pvNamen(r, store.PVVerbraucher.Label)
	return strings.Join(append([]string{"Wohnung 1"}, namen...), ", ")
}

// pvNamen names the places of an order with name, the first to get PV first.
func pvNamen(r store.PVReihenfolge, name func(store.PVVerbraucher) string) []string {
	var out []string
	for _, v := range r.Plaetze() {
		out = append(out, name(v))
	}
	return out
}

// buildFixkostenPreisFelder makes the form group from the Eingabe to prefill
// from (nil on the very first Eingabe: empty prices, switches off). A price
// that is not recorded stays empty, so the required field asks for it.
func buildFixkostenPreisFelder(vorlage *store.FixkostenEingabeDetails) ([]fixkostenPreisFeld, []fixkostenHaekchenFeld) {
	preise := make([]fixkostenPreisFeld, 0, len(store.Preise))
	for _, p := range store.Preise {
		f := fixkostenPreisFeld{Name: p.Spalte, Label: p.Label + " (" + p.Einheit + ")"}
		if vorlage != nil {
			if v := *p.FixkostenDetail(vorlage); v != nil {
				f.Wert = inputNumber(*v)
			}
		}
		preise = append(preise, f)
	}
	haekchen := make([]fixkostenHaekchenFeld, 0, len(store.Switches))
	for _, s := range store.Switches {
		h := fixkostenHaekchenFeld{Name: s.FormName, Label: s.Label, Hinweis: fixkostenSwitchHinweis[s.Name]}
		if vorlage != nil {
			h.An = *s.FixkostenDetail(vorlage)
		}
		haekchen = append(haekchen, h)
	}
	return preise, haekchen
}

var (
	errPreisFehlt     = errors.New("Preis fehlt")
	errPreisKeineZahl = errors.New("Preis muss eine Zahl sein")
)

// preisFormularFehler words a price problem for the form.
func preisFormularFehler(p store.Preis, grund error) error {
	return fmt.Errorf("ungültiger Preis für %s: %w", p.Kurz, grund)
}

// parseFixkostenPreise reads the four required prices, the Wallbox-Zuordnung,
// the PV order with the box that goes first
// and the switches of a submitted form into in. A price is required (0 is
// allowed). Whether it is
// finite and not negative is checked by FixkostenInput.Validate.
func parseFixkostenPreise(formValue func(string) string, in *store.FixkostenInput) error {
	for _, p := range store.Preise {
		raw := strings.TrimSpace(formValue(p.Spalte))
		if raw == "" {
			return preisFormularFehler(p, errPreisFehlt)
		}
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return preisFormularFehler(p, errPreisKeineZahl)
		}
		*p.FixkostenInput(in) = &v
	}
	in.WallboxZuordnung = store.WallboxZuordnung(formValue(wallboxZuordnungFeld))
	if !in.WallboxZuordnung.Gueltig() {
		return errors.New("ungültige Zuordnung der Wallbox-Kosten")
	}
	var plaetze []store.PVVerbraucher
	for _, name := range pvPlatzFelder {
		plaetze = append(plaetze, store.PVVerbraucher(formValue(name)))
	}
	in.PVReihenfolge = store.NeuePVReihenfolge(plaetze...)
	if !in.PVReihenfolge.Gueltig() {
		return errors.New("ungültige PV-Reihenfolge: jeder Verbraucher muss genau einmal vorkommen")
	}
	in.PVWallboxZuerst = store.PVWallbox(formValue(pvWallboxFeld))
	if !in.PVWallboxZuerst.Gueltig() {
		return errors.New("ungültige Wahl bei \"Welche Wallbox zuerst?\"")
	}
	// An unchecked checkbox sends no field: absent means off.
	for _, s := range store.Switches {
		*s.FixkostenInput(in) = formValue(s.FormName) != ""
	}
	return nil
}

// fixkostenDetailPreis is a price row of the detail view.
type fixkostenDetailPreis struct {
	Label, Einheit string
	Erfasst        bool
	Wert           float64
}

// fixkostenDetailHaekchen is a switch row of the detail view.
type fixkostenDetailHaekchen struct {
	Label string
	An    bool
}

func buildFixkostenDetailPreise(f *store.FixkostenEingabeDetails, sichtbar func(wohnungID int64) bool) ([]fixkostenDetailPreis, []fixkostenDetailHaekchen) {
	preise := make([]fixkostenDetailPreis, 0, len(store.Preise))
	for _, p := range store.Preise {
		row := fixkostenDetailPreis{Label: p.Label, Einheit: p.Einheit}
		if v := *p.FixkostenDetail(f); v != nil {
			row.Erfasst, row.Wert = true, *v
		}
		preise = append(preise, row)
	}
	haekchen := make([]fixkostenDetailHaekchen, 0, len(store.Switches))
	for _, s := range store.Switches {
		// A switch of an apartment the role may not see stays out (#542).
		if !sichtbar(s.WohnungID) {
			continue
		}
		haekchen = append(haekchen, fixkostenDetailHaekchen{Label: s.Label, An: *s.FixkostenDetail(f)})
	}
	return preise, haekchen
}

// fixkostenCsvPreisSpalten are the eight columns after the Miete: the four
// prices, the Wallbox-Zuordnung, the PV order with the box that goes first and
// the switches. An import may
// lack them, the export always writes them.
var fixkostenCsvPreisSpalten = buildFixkostenCsvPreisSpalten()

func buildFixkostenCsvPreisSpalten() []string {
	var cols []string
	for _, p := range store.Preise {
		cols = append(cols, p.Spalte)
	}
	cols = append(cols, wallboxZuordnungFeld, pvReihenfolgeSpalte, pvWallboxFeld)
	for _, s := range store.Switches {
		cols = append(cols, s.CSVColumn)
	}
	return cols
}

// formatPreisCSV renders a price cell, "" for a price that is not recorded.
// It keeps up to 4 decimals, so a re-import gives the same price.
func formatPreisCSV(v *float64) string {
	if v == nil {
		return ""
	}
	return strings.ReplaceAll(strconv.FormatFloat(math.Round(*v*1e4)/1e4, 'f', -1, 64), ".", ",")
}

// formatFixkostenPreisCSVZellen returns the eight cells of formatFixkostenCSVRow.
func formatFixkostenPreisCSVZellen(f *store.FixkostenEingabeDetails) []string {
	var cells []string
	for _, p := range store.Preise {
		cells = append(cells, formatPreisCSV(*p.FixkostenDetail(f)))
	}
	cells = append(cells, string(f.WallboxZuordnung), string(f.PVReihenfolge), string(f.PVWallboxZuerst))
	for _, s := range store.Switches {
		cells = append(cells, formatSwitchCSV(*s.FixkostenDetail(f)))
	}
	return cells
}

// parseFixkostenPreisCSV reads the prices, the Wallbox-Zuordnung, the PV order
// with the box that goes first and the switches of one CSV row into in.
// cell gives "" for a column the file lacks.
func parseFixkostenPreisCSV(record []string, colIdx map[string]int, cell func(string) string, line int, in *store.FixkostenInput) error {
	for _, p := range store.Preise {
		v, ok, err := parseErfasst(cell(p.Spalte))
		if err != nil {
			return fmt.Errorf("Zeile %d: ungültiger Preis für %s: %q", line, p.Kurz, cell(p.Spalte))
		}
		if ok {
			*p.FixkostenInput(in) = &v
		}
	}
	z, err := parseWallboxZuordnungCSV(colIdx, cell, line)
	if err != nil {
		return err
	}
	in.WallboxZuordnung = z
	// Empty means the default, FixkostenInput.Validate rejects anything invalid.
	in.PVReihenfolge = store.PVReihenfolge(strings.TrimSpace(cell(pvReihenfolgeSpalte)))
	in.PVWallboxZuerst = store.PVWallbox(strings.TrimSpace(cell(pvWallboxFeld)))
	for _, s := range store.Switches {
		on, err := parseSwitchCSV(record, colIdx, s, line)
		if err != nil {
			return err
		}
		*s.FixkostenInput(in) = on
	}
	return nil
}

// parseWallboxZuordnungCSV reads the column wallbox_zuordnung, or in a file
// without it the old switch column: 1 is "wohnung1", 0 is "je_wohnung". A
// missing column and an empty cell mean "je_wohnung".
func parseWallboxZuordnungCSV(colIdx map[string]int, cell func(string) string, line int) (store.WallboxZuordnung, error) {
	spalte, erlaubt := wallboxZuordnungFeld, "wohnung1, je_wohnung oder getrennt"
	if _, neu := colIdx[spalte]; !neu {
		spalte, erlaubt = wallboxAltSpalte, "0 oder 1"
	}
	roh := cell(spalte)
	wert := strings.TrimSpace(roh)
	switch {
	case wert == "":
		return store.WallboxJeWohnung, nil
	case spalte == wallboxZuordnungFeld && store.WallboxZuordnung(wert).Gueltig():
		return store.WallboxZuordnung(wert), nil
	case spalte == wallboxAltSpalte && wert == "1":
		return store.WallboxWohnung1, nil
	case spalte == wallboxAltSpalte && wert == "0":
		return store.WallboxJeWohnung, nil
	}
	return "", fmt.Errorf("Zeile %d: ungültiger Wert für %s: %q (erlaubt: %s)", line, spalte, roh, erlaubt)
}
