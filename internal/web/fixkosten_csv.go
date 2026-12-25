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
// static meter keys), then Personen/Abschlag/Miete per apartment (fixed ids
// 1/2, see store's seed()), then the four prices and the two switches of the
// month (fixkostenCsvPreisSpalten, #359), then the Einmalzahlung per apartment
// (fixkostenCsvEinmalzahlungSpalten, #560). The export always has all columns,
// an empty cell means "not recorded" (#277).
var fixkostenCsvHeader = buildFixkostenCsvHeader()

// fixkostenCsvMieteSpalten are columns an import may lack: files exported
// before the Miete existed stay importable. So are the prices and switches
// (fixkostenCsvPreisSpalten): a missing price is "nicht erfasst", a missing
// switch is off.
var fixkostenCsvMieteSpalten = []string{"miete_1", "miete_2"}

// fixkostenCsvEinmalzahlungSpalten are the last columns (#560), also optional
// for an import: a file without them leaves the stored values alone, an empty
// cell or 0 deletes a stored one. The export leaves the cell of an owner-occupied
// apartment empty, the import rejects a value other than 0 there.
var fixkostenCsvEinmalzahlungSpalten = []string{"einmalzahlung_1", "einmalzahlung_2"}

func buildFixkostenCsvHeader() []string {
	header := []string{"monat"}
	for _, kd := range store.KostenpositionDefaults {
		header = append(header, kd.Key+"_logik", kd.Key+"_typ", kd.Key+"_wert")
	}
	header = append(header, "personen_1", "personen_2", "abschlag_1", "abschlag_2")
	header = append(header, fixkostenCsvMieteSpalten...)
	header = append(header, fixkostenCsvPreisSpalten...)
	return append(header, fixkostenCsvEinmalzahlungSpalten...)
}

// fixkostenCsvPflichtSpalten is the header an import requires: everything
// the export writes except the optional Miete, price and switch columns.
func fixkostenCsvPflichtSpalten() []string {
	return fixkostenCsvHeader[:len(fixkostenCsvHeader)-len(fixkostenCsvMieteSpalten)-len(fixkostenCsvPreisSpalten)-len(fixkostenCsvEinmalzahlungSpalten)]
}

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
		RunCSVExport(w, "fixkosten.csv", fixkostenCsvHeader, details, func(f *store.FixkostenEingabeDetails) []string {
			return formatFixkostenCSVRow(f, apartments)
		})
	}
}

func formatFixkostenCSVRow(f *store.FixkostenEingabeDetails, apartments []store.Apartment) []string {
	row := make([]string, 0, len(fixkostenCsvHeader))
	row = append(row, f.Monat)
	for _, kd := range store.KostenpositionDefaults {
		w := f.Werte[kd.ID]
		row = append(row, w.Logik, w.Typ, formatCSVZahl(w.Wert))
	}
	row = append(row,
		formatCSVZahl(f.Personen[1]),
		formatCSVZahl(f.Personen[2]),
		formatErfasst(f.Abschlag, 1),
		formatErfasst(f.Abschlag, 2),
		formatErfasst(f.Miete, 1),
		formatErfasst(f.Miete, 2),
	)
	row = append(row, formatFixkostenPreisCSVZellen(f)...)
	// The one rule "does not count for an owner-occupied apartment" (#557).
	ez := store.WirksameEinmalzahlung(f, apartments)
	return append(row, formatErfasst(ez, 1), formatErfasst(ez, 2))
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

// validateEinmalzahlungVermietet rejects an Einmalzahlung other than 0 for an
// apartment that is not rented (#560). The Stammdaten come first in a restore,
// so the message says so.
func validateEinmalzahlungVermietet(db *sql.DB, rows []fixkostenImportRow) error {
	apartments, err := store.Apartments(db)
	if err != nil {
		return err
	}
	for _, row := range rows {
		for _, a := range apartments {
			if store.NewWohnungsregelnOhneHaus(a).Einmalzahlung() {
				continue
			}
			if v := calc.Round2(row.input.Einmalzahlung[a.ID]); v != 0 {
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

	personen := make(map[int64]float64, 2)
	abschlag := make(map[int64]float64, 2)
	miete := make(map[int64]float64, 2)
	einmalzahlung := make(map[int64]float64, 2)
	for _, id := range [2]int64{1, 2} {
		personenCol := fmt.Sprintf("personen_%d", id)
		p, err := parseCSVZahl(cell(personenCol))
		if err != nil {
			return fixkostenImportRow{}, fmt.Errorf("Zeile %d: ungültige Personenzahl für Wohnung %d: %q", line, id, cell(personenCol))
		}
		personen[id] = p

		abschlagCol := fmt.Sprintf("abschlag_%d", id)
		// Taken regardless of the apartment's status, empty = not recorded.
		a, ok, err := parseErfasst(cell(abschlagCol))
		if err != nil {
			return fixkostenImportRow{}, fmt.Errorf("Zeile %d: ungültiger Abschlag für Wohnung %d: %q", line, id, cell(abschlagCol))
		}
		if ok {
			abschlag[id] = a
		}

		mieteCol := fmt.Sprintf("miete_%d", id)
		m, ok, err := parseErfasst(cell(mieteCol))
		if err != nil {
			return fixkostenImportRow{}, fmt.Errorf("Zeile %d: ungültige Miete für Wohnung %d: %q", line, id, cell(mieteCol))
		}
		if ok {
			miete[id] = m
		}

		// An empty cell of a present column deletes a stored value like a 0,
		// a missing column leaves it alone (#560).
		ezCol := fmt.Sprintf("einmalzahlung_%d", id)
		ez, ok, err := parseErfasst(cell(ezCol))
		if err != nil {
			return fixkostenImportRow{}, fmt.Errorf("Zeile %d: ungültige Einmalzahlung für Wohnung %d: %q", line, id, cell(ezCol))
		}
		if _, da := colIdx[ezCol]; ok || da {
			einmalzahlung[id] = ez
		}
	}

	in := store.FixkostenInput{
		Monat:    monat,
		Personen: personen,
		Werte:    werte,
		Abschlag: abschlag,
		Miete:    miete,

		Einmalzahlung: einmalzahlung,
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
	case store.FeldPersonen:
		return fmt.Errorf("Zeile %d: ungültige Personenzahl für Wohnung %d: %q (%w)", line, ef.ID, roh(fmt.Sprintf("personen_%d", ef.ID)), ef.Err)
	case store.FeldWert:
		return fmt.Errorf("Zeile %d: ungültiger Wert für %s: %q (%w)", line, label(ef.ID), roh(kostenKey(ef.ID)+"_wert"), ef.Err)
	case store.FeldAbschlag:
		return fmt.Errorf("Zeile %d: ungültiger Abschlag für Wohnung %d: %q (%w)", line, ef.ID, roh(fmt.Sprintf("abschlag_%d", ef.ID)), ef.Err)
	case store.FeldMiete:
		return fmt.Errorf("Zeile %d: ungültige Miete für Wohnung %d: %q (%w)", line, ef.ID, roh(fmt.Sprintf("miete_%d", ef.ID)), ef.Err)
	case store.FeldEinmalzahlung:
		return fmt.Errorf("Zeile %d: ungültige Einmalzahlung für Wohnung %d: %q (%w)", line, ef.ID, roh(fmt.Sprintf("einmalzahlung_%d", ef.ID)), ef.Err)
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
