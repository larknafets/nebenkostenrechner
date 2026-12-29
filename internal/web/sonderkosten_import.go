package web

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// sonderkostenImportRow keeps the CSV line next to the entry so the sort by
// month stays stable for entries of the same month.
type sonderkostenImportRow struct {
	s    store.Sonderkosten
	line int
}

// handleSonderkostenImport takes over Sonderkosten from a CSV in the export
// format (#409), only while none exist. All or nothing, the first bad row
// aborts with its line number. Each row goes through the same
// store.PruefeSonderkosten as the entry form.
func handleSonderkostenImport() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		cfg := ImportConfig[sonderkostenImportRow]{
			Header: sonderkostenCsvImportHeader,
			// exports before the rename (#453) call the column umsetzung
			OldNames: map[string]string{"objekt": "umsetzung"},
			CheckExisting: func(db *sql.DB) (bool, error) {
				alle, err := store.AllSonderkosten(db)
				return len(alle) > 0, err
			},
			ExistingErrMsg: store.SonderkostenImportNurLeer,
			ParseRow: func(record []string, colIdx map[string]int, line int) (sonderkostenImportRow, error) {
				return parseSonderkostenImportRow(db, record, colIdx, line)
			},
			EmptyErrMsg: "CSV enthält keine Sonderkosten",
			SortKey:     func(row sonderkostenImportRow) string { return fmt.Sprintf("%s%08d", row.s.Monat, row.line) },
			Insert: func(db *sql.DB, rows []sonderkostenImportRow) ([]int64, error) {
				eintraege := make([]store.Sonderkosten, len(rows))
				for i, row := range rows {
					eintraege[i] = row.s
				}
				ids, err := store.ImportSonderkosten(db, eintraege)
				var fehler *store.SonderkostenFehler
				if errors.As(err, &fehler) { // race after the per-row pre-check
					return nil, &importEingabeFehler{msg: strings.Join(fehler.Meldungen, " ")}
				}
				return ids, err
			},
		}
		if _, _, ok := RunCSVImport(w, r, db, cfg); !ok {
			return
		}
		http.Redirect(w, r, requestBase(r)+"/sonderkosten", http.StatusFound)
	}
}

func parseSonderkostenImportRow(db *sql.DB, record []string, colIdx map[string]int, line int) (sonderkostenImportRow, error) {
	cell := func(col string) string { return strings.TrimSpace(record[colIdx[col]]) }
	fehler := func(msg string) (sonderkostenImportRow, error) {
		return sonderkostenImportRow{}, fmt.Errorf("Zeile %d: %s", line, msg)
	}
	s := store.Sonderkosten{
		Monat: cell("monat"), Betreff: csvTextLesen(cell("betreff")), Beschreibung: csvTextLesen(cell("beschreibung")),
		Firma: csvTextLesen(cell("firma")), Rechnungsnummer: csvTextLesen(cell("rechnungsnummer")), Logik: cell("logik"),
	}
	if i, ok := colIdx["rechnungsdatum"]; ok && i < len(record) { // optional column
		s.Rechnungsdatum = strings.TrimSpace(record[i])
	}
	if i, ok := colIdx["bezahlt_am"]; ok && i < len(record) { // optional column
		s.BezahltAm = strings.TrimSpace(record[i])
	}
	var ok bool
	if i, has := colIdx["steuer"]; has && i < len(record) && strings.TrimSpace(record[i]) != "" { // optional column
		if s.Steuer, ok = sonderkostenSteuerSchluessel(strings.TrimSpace(record[i])); !ok {
			return fehler(fmt.Sprintf("Für die Steuer ist ungültig: %q", strings.TrimSpace(record[i])))
		}
	}
	if s.Art, ok = sonderkostenArtSchluessel(cell("art")); !ok {
		return fehler(fmt.Sprintf("Die Art ist ungültig: %q", cell("art")))
	}
	if s.Objekt, ok = sonderkostenObjektSchluessel(cell("objekt")); !ok {
		return fehler(fmt.Sprintf("Das Objekt ist ungültig: %q", cell("objekt")))
	}
	switch cell("umlegbar") {
	case "1":
		s.Umlegbar = true
	case "0":
	default:
		return fehler(fmt.Sprintf("Umlegbar muss 0 oder 1 sein: %q", cell("umlegbar")))
	}
	if i, has := colIdx["in_fixkosten"]; has && i < len(record) { // optional column
		switch v := strings.TrimSpace(record[i]); v {
		case "1":
			s.InFixkosten = true
		case "0", "":
		default:
			return fehler(fmt.Sprintf("in_fixkosten muss 0 oder 1 sein: %q", v))
		}
	}
	var err error
	if s.Betrag, err = parseCSVZahl(cell("betrag")); err != nil {
		return fehler(fmt.Sprintf("Der Betrag ist ungültig: %q", cell("betrag")))
	}
	msgs, err := store.PruefeSonderkosten(db, s)
	if err != nil {
		return sonderkostenImportRow{}, err
	}
	if len(msgs) > 0 {
		return fehler(strings.Join(msgs, " "))
	}
	return sonderkostenImportRow{s: s, line: line}, nil
}
