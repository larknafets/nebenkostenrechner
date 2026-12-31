package web

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// fixkostenCsvHeader is the canonical CSV column order for both export
// (Issue #132) and import (Issue #133) - monat, then Logik/Typ/Wert per
// Kostenposition (in store.KostenpositionDefaults' fixed order, not the display order, since
// Logik/Typ are editable per Eingabe and can't be omitted like a period's
// static meter keys), then the Wohnungsfelder before the prices (Personen,
// Abschlag, Miete, per apartment, see fixkostenCsvWohnungen), then the four
// prices, the Wallbox-Zuordnung, the PV order and the switches of the month
// (fixkostenCsvPreisSpalten, #359),
// then the Wohnungsfelder after them (Einmalzahlung, #560). All of it derives
// from store.Wohnungsfelder. The export always has all columns, an empty cell
// means "not recorded" (#277).
var fixkostenCsvHeader = buildFixkostenCsvHeader()

// fixkostenCsvPflichtSpalten is the header an import requires: everything
// the export writes except the optional columns of the Wohnungsfelder
// (Miete, Einmalzahlung), the prices and the switches. Files exported before
// those existed stay importable: a missing price is "nicht erfasst", a missing
// switch is off, a missing Einmalzahlung column leaves the stored values alone
// and an empty cell or 0 deletes one (#560). The export leaves the cell of an
// owner-occupied apartment empty, the import rejects a value other than 0 there.
func fixkostenCsvPflichtSpalten() []string {
	return fixkostenCsvSpalten(func(w store.Wohnungsfeld) bool { return !w.CSVOptional }, false)
}

func buildFixkostenCsvHeader() []string {
	return fixkostenCsvSpalten(func(store.Wohnungsfeld) bool { return true }, true)
}

// fixkostenCsvSpalten lists the columns: monat, the Kostenpositionen, the
// Wohnungsfelder before the prices, the prices and switches (if mitPreise),
// then the Wohnungsfelder after them. nimm selects the Wohnungsfelder.
func fixkostenCsvSpalten(nimm func(store.Wohnungsfeld) bool, mitPreise bool) []string {
	header := []string{"monat"}
	for _, kd := range store.KostenpositionDefaults {
		header = append(header, kd.Key+"_logik", kd.Key+"_typ", kd.Key+"_wert")
	}
	wohnungsspalten := func(nachPreisen bool) {
		for _, w := range store.Wohnungsfelder {
			if w.CSVNachPreisen != nachPreisen || !nimm(w) {
				continue
			}
			for _, id := range fixkostenCsvWohnungen {
				header = append(header, fmt.Sprintf("%s_%d", w.Spalte, id))
			}
		}
	}
	wohnungsspalten(false)
	if mitPreise {
		header = append(header, fixkostenCsvPreisSpalten...)
	}
	wohnungsspalten(true)
	return header
}

// fixkostenCsvWohnungen are the fixed apartment ids of the CSV columns, see
// store's seed().
var fixkostenCsvWohnungen = [2]int64{1, 2}

// formatErfasst renders a recorded value, "" for a value that is not recorded.
func formatErfasst(m map[int64]float64, id int64) string {
	v, ok := m[id]
	if !ok {
		return ""
	}
	return formatCSVZahl(v)
}

// parseErfasst reads an optional cell: empty means "not recorded" (ok false).
func parseErfasst(cell string) (v float64, ok bool, err error) {
	if strings.TrimSpace(cell) == "" {
		return 0, false, nil
	}
	v, err = parseCSVZahl(cell)
	return v, err == nil, err
}

// handleExportFixkostenCSV streams every Fixkosteneingabe as CSV (Issue #132).
func handleExportFixkostenCSV() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		details, err := store.AllFixkostenEingabenDetails(db)
		if err != nil {
			http.Error(w, "fixkosten eingaben: "+err.Error(), http.StatusInternalServerError)
			return
		}
		apartments, err := store.Apartments(db)
		if err != nil {
			http.Error(w, "apartments: "+err.Error(), http.StatusInternalServerError)
			return
		}
		mietverhaeltnisse, err := store.Mietverhaeltnisse(db)
		if err != nil {
			http.Error(w, "mietverhaeltnisse: "+err.Error(), http.StatusInternalServerError)
			return
		}
		RunCSVExport(w, "fixkosten.csv", buildFixkostenCsvHeader(), details, func(f *store.FixkostenEingabeDetails) []string {
			return formatFixkostenCSVRow(f, apartments, mietverhaeltnisse)
		})
	}
}

func formatFixkostenCSVRow(f *store.FixkostenEingabeDetails, apartments []store.Apartment, mietverhaeltnisse []store.Mietverhaeltnis) []string {
	row := make([]string, 0, len(fixkostenCsvHeader))
	row = append(row, f.Monat)
	for _, kd := range store.KostenpositionDefaults {
		w := f.Werte[kd.ID]
		row = append(row, w.Logik, w.Typ, formatCSVZahl(w.Wert))
	}
	// The one rule when an Einmalzahlung counts (#557, #658).
	wirksam := *f
	wirksam.Einmalzahlung = store.WirksameEinmalzahlung(f, apartments, mietverhaeltnisse)
	wohnungszellen := func(nachPreisen bool) {
		for _, w := range store.Wohnungsfelder {
			if w.CSVNachPreisen != nachPreisen {
				continue
			}
			m := w.FixkostenDetail(&wirksam)
			for _, id := range fixkostenCsvWohnungen {
				if w.Leer == store.LeerPflicht {
					row = append(row, formatCSVZahl(m[id]))
				} else {
					row = append(row, formatErfasst(m, id))
				}
			}
		}
	}
	wohnungszellen(false)
	row = append(row, formatFixkostenPreisCSVZellen(f)...)
	wohnungszellen(true)
	return row
}

// handleImportFixkostenCSV bootstraps a completely empty Fixkosten history
// from a CSV in the fixkostenCsvHeader format (Issue #133) - rejected if
// any Fixkosteneingabe already exists, even though the form button is
// already hidden in that case (defense in depth). A hard error in any row
// aborts the whole import (all or nothing); unlike the Ablesungen import,
// there are no plausibility warnings to report back (Issue #133).
func handleImportFixkostenCSV() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())

		cfg := ImportConfig[fixkostenImportRow]{
			Header: fixkostenCsvPflichtSpalten(),
			CheckExisting: func(db *sql.DB) (bool, error) {
				existing, err := store.AllFixkostenEingaben(db)
				return len(existing) > 0, err
			},
			ExistingErrMsg: "Import nur möglich, solange noch keine Fixkosteneingabe existiert",
			ParseRow:       parseImportFixkostenRow,
			EmptyErrMsg:    "CSV enthält keine Fixkosteneingaben",
			SortKey:        func(row fixkostenImportRow) string { return row.input.Monat },
			ValidateRows: func(rows []fixkostenImportRow) error {
				if err := validateFixkostenMonateEindeutig(fixkostenInputs(rows)); err != nil {
					return err
				}
				return validateEinmalzahlungVermietet(db, rows)
			},
			Insert: insertFixkostenRows,
		}

		ids, _, ok := RunCSVImport(w, r, db, cfg)
		if !ok {
			return
		}

		redirectURL := fmt.Sprintf("%s/fixkosten?imported=%d", requestBase(r), len(ids))
		http.Redirect(w, r, redirectURL, http.StatusFound)
	}
}

// fixkostenImportRow keeps the CSV line number next to the parsed input, so
// the safety net can still point at the uploaded file after the rows are
// re-sorted into chronological order.
type fixkostenImportRow struct {
	input store.FixkostenInput
	line  int
}

func fixkostenInputs(rows []fixkostenImportRow) []store.FixkostenInput {
	inputs := make([]store.FixkostenInput, len(rows))
	for i, row := range rows {
		inputs[i] = row.input
	}
	return inputs
}

// validateEinmalzahlungVermietet rejects an Einmalzahlung other than 0 for a
// month without the field (store.FixkostenMietfelder, #560, #658). Stammdaten
// and Mietverhaeltnisse come first in a restore, so the message says so.
func validateEinmalzahlungVermietet(db *sql.DB, rows []fixkostenImportRow) error {
	apartments, err := store.Apartments(db)
	if err != nil {
		return err
	}
	mietverhaeltnisse, err := store.Mietverhaeltnisse(db)
	if err != nil {
		return err
	}
	for _, row := range rows {
		for _, a := range apartments {
			art, _ := store.Monatsbesitz(mietverhaeltnisse, a, row.input.Monat)
			if store.FixkostenMietfelder(mietverhaeltnisse, a, row.input.Monat) {
				continue
			}
			if v := calc.Round2(row.input.Einmalzahlung[a.ID]); v != 0 {
				if art != store.MonatOhneMietverhaeltnisse {
					return fmt.Errorf("Zeile %d: Einmalzahlung für %s ungleich 0, aber im %s hat die Wohnung kein Mietverhältnis: Die Mietverhältnisse müssen zuerst wiederhergestellt werden", row.line, a.Name, store.MonatLabel(row.input.Monat))
				}
				return fmt.Errorf("Zeile %d: Einmalzahlung für %s ungleich 0, aber die Wohnung ist Eigennutzung: Die Stammdaten müssen zuerst wiederhergestellt werden, damit die Wohnung vermietet ist", row.line, a.Name)
			}
		}
	}
	return nil
}

// insertFixkostenRows imports the parsed rows. A rule violation the store
// reports (store.FixkostenImportError) becomes a 400 with the CSV line number.
func insertFixkostenRows(db *sql.DB, rows []fixkostenImportRow) ([]int64, error) {
	ids, err := store.ImportFixkostenEingaben(db, fixkostenInputs(rows))
	var row *store.FixkostenImportError
	if errors.As(err, &row) {
		var ef *store.EingabeFehler
		if errors.As(row.Err, &ef) && row.Index < len(rows) {
			// parseImportFixkostenRow validates already, so this is a safety net.
			return nil, &importEingabeFehler{msg: fixkostenCsvFehler(ef, rows[row.Index].line, nil, nil).Error()}
		}
	}
	return ids, err
}

// validateFixkostenMonateEindeutig rejects a CSV that has more than one row
// for the same month (Issue #161: one Fixkosteneingabe per month).
func validateFixkostenMonateEindeutig(rows []store.FixkostenInput) error {
	seen := make(map[string]bool, len(rows))
	var doppelt []string
	for _, in := range rows {
		if seen[in.Monat] {
			doppelt = append(doppelt, store.MonatLabel(in.Monat))
			continue
		}
		seen[in.Monat] = true
	}
	if len(doppelt) > 0 {
		return fmt.Errorf("CSV: je Monat darf es nur eine Fixkosteneingabe geben, mehrfach vorhanden: %s", strings.Join(doppelt, ", "))
	}
	return nil
}

// parseImportFixkostenRow validates one CSV record (semicolon-separated,
// comma-decimal) into a FixkostenInput.
func parseImportFixkostenRow(record []string, colIdx map[string]int, line int) (fixkostenImportRow, error) {
	// A column an old file lacks (the Miete columns) reads as an empty cell.
	cell := func(col string) string {
		i, ok := colIdx[col]
		if !ok {
			return ""
		}
		return record[i]
	}

	monat := strings.TrimSpace(cell("monat"))

	werte := make(map[int64]store.FixkostenPositionWert, len(store.KostenpositionDefaults))
	for _, kd := range store.KostenpositionDefaults {
		wert, err := parseCSVZahl(cell(kd.Key + "_wert"))
		if err != nil {
			return fixkostenImportRow{}, fmt.Errorf("Zeile %d: ungültiger Wert für %s: %q", line, kd.Label, cell(kd.Key+"_wert"))
		}
		// Logik and Typ are checked by FixkostenInput.Validate below.
		werte[kd.ID] = store.FixkostenPositionWert{
			Logik: strings.TrimSpace(cell(kd.Key + "_logik")),
			Typ:   strings.TrimSpace(cell(kd.Key + "_typ")),
			Wert:  wert,
		}
	}

	in := store.FixkostenInput{
		Monat:         monat,
		Werte:         werte,
		Personen:      make(map[int64]float64, 2),
		Abschlag:      make(map[int64]float64, 2),
		Miete:         make(map[int64]float64, 2),
		Einmalzahlung: make(map[int64]float64, 2),
	}
	for _, id := range fixkostenCsvWohnungen {
		for _, f := range store.Wohnungsfelder {
			col := fmt.Sprintf("%s_%d", f.Spalte, id)
			fehler := fmt.Errorf("Zeile %d: %s für Wohnung %d: %q", line, f.Ungueltig, id, cell(col))
			var v float64
			switch f.Leer {
			case store.LeerPflicht:
				var err error
				if v, err = parseCSVZahl(cell(col)); err != nil {
					return fixkostenImportRow{}, fehler
				}
			case store.LeerNichtErfasst:
				// Taken regardless of the apartment's status, empty = not recorded.
				v2, ok, err := parseErfasst(cell(col))
				if err != nil {
					return fixkostenImportRow{}, fehler
				}
				if !ok {
					continue
				}
				v = v2
			case store.LeerFehltBehaeltLeerLoescht:
				// An empty cell of a present column deletes a stored value like
				// a 0, a missing column leaves it alone (#560).
				v2, ok, err := parseErfasst(cell(col))
				if err != nil {
					return fixkostenImportRow{}, fehler
				}
				if _, da := colIdx[col]; !ok && !da {
					continue
				}
				v = v2
			}
			f.FixkostenInput(&in)[id] = v
		}
	}
	if err := parseFixkostenPreisCSV(record, colIdx, cell, line, &in); err != nil {
		return fixkostenImportRow{}, err
	}
	if err := in.Validate(); err != nil {
		return fixkostenImportRow{}, fixkostenCsvFehler(err, line, colIdx, record)
	}
	return fixkostenImportRow{input: in, line: line}, nil
}

// fixkostenCsvFehler words a store.EingabeFehler for the CSV import with the
// line number. Any other error passes through.
func fixkostenCsvFehler(err error, line int, colIdx map[string]int, record []string) error {
	var ef *store.EingabeFehler
	if !errors.As(err, &ef) {
		return err
	}
	label := func(id int64) string {
		for _, kd := range store.KostenpositionDefaults {
			if kd.ID == id {
				return kd.Label
			}
		}
		return ""
	}
	// The messages quote the cell as written, not the parsed number.
	roh := func(spalte string) string {
		if i, ok := colIdx[spalte]; ok {
			return record[i]
		}
		return ef.Wert
	}
	kostenKey := func(id int64) string {
		for _, kd := range store.KostenpositionDefaults {
			if kd.ID == id {
				return kd.Key
			}
		}
		return ""
	}
	switch ef.Feld {
	case store.FeldMonat:
		return fmt.Errorf("Zeile %d: ungültiger Monat %q (Format JJJJ-MM-01)", line, ef.Wert)
	case store.FeldLogik:
		return fmt.Errorf("Zeile %d: ungültige Berechnungslogik für %s: %q", line, label(ef.ID), ef.Wert)
	case store.FeldTyp:
		return fmt.Errorf("Zeile %d: ungültiger Typ für %s: %q", line, label(ef.ID), ef.Wert)
	case store.FeldPVReihenfolge:
		return fmt.Errorf("Zeile %d: ungültiger Wert für %s: %q (erlaubt: wallboxen, waermepumpe und wohnung2, jeder genau einmal, mit | getrennt)", line, pvReihenfolgeSpalte, roh(pvReihenfolgeSpalte))
	case store.FeldPVWallboxZuerst:
		return fmt.Errorf("Zeile %d: ungültiger Wert für %s: %q (erlaubt: wallbox1 oder wallbox2)", line, pvWallboxFeld, roh(pvWallboxFeld))
	case store.FeldWert:
		return fmt.Errorf("Zeile %d: ungültiger Wert für %s: %q (%w)", line, label(ef.ID), roh(kostenKey(ef.ID)+"_wert"), ef.Err)
	}
	if w, ok := store.WohnungsfeldFuerFeld(ef.Feld); ok {
		return fmt.Errorf("Zeile %d: %s für Wohnung %d: %q (%w)", line, w.Ungueltig, ef.ID, roh(fmt.Sprintf("%s_%d", w.Spalte, ef.ID)), ef.Err)
	}
	if p, ok := store.PreisFuerFeld(ef.Feld); ok {
		raw := ef.Wert
		if i, ok := colIdx[p.Spalte]; ok {
			raw = record[i]
		}
		return fmt.Errorf("Zeile %d: ungültiger Preis für %s: %q (%w)", line, p.Kurz, raw, ef.Err)
	}
	return err
}
