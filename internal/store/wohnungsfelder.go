package store

import (
	"database/sql"
	"fmt"
	"math"
	"strconv"
)

// Leerregel says what an empty value of a Wohnungsfeld means.
type Leerregel int

const (
	// LeerPflicht: the value is required, empty is an error.
	LeerPflicht Leerregel = iota
	// LeerNichtErfasst: empty means "not recorded", the field has no entry.
	LeerNichtErfasst
	// LeerFehltBehaeltLeerLoescht: a missing field or CSV column leaves the
	// stored value alone, an empty field, an empty cell or 0 deletes it.
	LeerFehltBehaeltLeerLoescht
)

// Wohnungsfeld is one of the four per-Wohnung number fields of a
// Fixkosteneingabe. Wohnungsfelder is the single place they are written down:
// the validation and the error texts of the form and the CSV import derive
// from it, like Preise does for the prices.
//
// Adding a field means: one entry in Wohnungsfelder and the table with its
// value column in schema.sql (plus a migration step). The store (create,
// correct, read, delete), the validation, the form parse and the CSV follow
// from the entry. A field the calculation reads gets a typed map on
// FixkostenInput and FixkostenEingabeDetails and the two accessors below;
// without them the values live in Weitere, by Spalte.
// Limits: only optional fields get a form input and a CSV column from the
// entry (the Personen input is hand-written), and the CSV covers Wohnung 1
// and 2 only.
type Wohnungsfeld struct {
	// Spalte is the name prefix of the form field and CSV column
	// ("abschlag" gives abschlag_<id> in the form and abschlag_1 in the CSV).
	Spalte string
	// Label is the form label ("Abschlag"), Badge an optional tag next to it
	// ("monatlich") and Hinweis an optional note below the input. Label
	// defaults to Spalte.
	Label, Badge, Hinweis string
	// Ungueltig is the start of the error text ("ungültiger Abschlag").
	Ungueltig string
	// Feld is the Feldart an EingabeFehler reports for this field.
	Feld Feldart
	// Leer is the rule for an empty value.
	Leer Leerregel
	// FehltAlsNull: a form prefilled from an Eingabe shows 0 when the
	// Eingabe has no value for a Wohnung, otherwise the field stays empty.
	FehltAlsNull bool
	// CSVOptional: an import may lack the columns (older files), the export
	// always writes them.
	CSVOptional bool
	// CSVNachPreisen: in the CSV the columns come after the prices and
	// switches of the month, not before them (the order of #359 and #560).
	CSVNachPreisen bool

	// Tabelle is the table with one row per Eingabe and Wohnung, WertSpalte
	// its REAL column. The table has the columns fixkosten_eingabe_id and
	// apartment_id with a UNIQUE over both.
	Tabelle, WertSpalte string

	// check is the field rule for one value, nil means a Betrag (finite, at
	// most MaxBetrag in absolute value).
	check func(float64) error

	fixkostenInput  func(*FixkostenInput) map[int64]float64
	fixkostenDetail func(*FixkostenEingabeDetails) map[int64]float64
}

// FixkostenInput returns the field's map on in (apartment id -> value).
func (w Wohnungsfeld) FixkostenInput(in *FixkostenInput) map[int64]float64 {
	if w.fixkostenInput != nil {
		return w.fixkostenInput(in)
	}
	if in.Weitere == nil {
		in.Weitere = map[string]map[int64]float64{}
	}
	if in.Weitere[w.Spalte] == nil {
		in.Weitere[w.Spalte] = map[int64]float64{}
	}
	return in.Weitere[w.Spalte]
}

// lies is FixkostenInput without creating the map of a field in Weitere.
func (w Wohnungsfeld) lies(in *FixkostenInput) map[int64]float64 {
	if w.fixkostenInput != nil {
		return w.fixkostenInput(in)
	}
	return in.Weitere[w.Spalte]
}

// FixkostenDetail returns the field's map on f (apartment id -> value).
func (w Wohnungsfeld) FixkostenDetail(f *FixkostenEingabeDetails) map[int64]float64 {
	if w.fixkostenDetail != nil {
		return w.fixkostenDetail(f)
	}
	if f.Weitere == nil {
		f.Weitere = map[string]map[int64]float64{}
	}
	if f.Weitere[w.Spalte] == nil {
		f.Weitere[w.Spalte] = map[int64]float64{}
	}
	return f.Weitere[w.Spalte]
}

// pruefe applies the field rule to one value.
func (w Wohnungsfeld) pruefe(v float64) error {
	if w.check == nil {
		return validiereBetrag(v, w.Spalte)
	}
	return w.check(v)
}

// schreibeTx writes the field of an input into its table, one row per
// Wohnung: an existing row is overwritten, a missing entry changes nothing.
// The rule LeerFehltBehaeltLeerLoescht stores rounded to cents and deletes the
// row for 0.
func (w Wohnungsfeld) schreibeTx(tx *sql.Tx, eingabeID int64, in *FixkostenInput) error {
	for apartmentID, wert := range w.lies(in) {
		if w.Leer == LeerFehltBehaeltLeerLoescht {
			wert = math.Round(wert*100) / 100
			if wert == 0 {
				if _, err := tx.Exec(
					`DELETE FROM `+w.Tabelle+` WHERE fixkosten_eingabe_id = ? AND apartment_id = ?`,
					eingabeID, apartmentID,
				); err != nil {
					return fmt.Errorf("delete %s for apartment %d: %w", w.Spalte, apartmentID, err)
				}
				continue
			}
		}
		if _, err := tx.Exec(
			`INSERT INTO `+w.Tabelle+` (fixkosten_eingabe_id, apartment_id, `+w.WertSpalte+`) VALUES (?, ?, ?)
			 ON CONFLICT(fixkosten_eingabe_id, apartment_id) DO UPDATE SET `+w.WertSpalte+` = excluded.`+w.WertSpalte,
			eingabeID, apartmentID, wert,
		); err != nil {
			return fmt.Errorf("write %s for apartment %d: %w", w.Spalte, apartmentID, err)
		}
	}
	return nil
}

// ladeDetails reads the field of every Eingabe in byID.
func (w Wohnungsfeld) ladeDetails(db *sql.DB, byID map[int64]*FixkostenEingabeDetails) error {
	rows, err := db.Query(`SELECT fixkosten_eingabe_id, apartment_id, ` + w.WertSpalte + ` FROM ` + w.Tabelle)
	if err != nil {
		return fmt.Errorf("query %s: %w", w.Tabelle, err)
	}
	defer rows.Close()
	for rows.Next() {
		var eingabeID, apartmentID int64
		var wert float64
		if err := rows.Scan(&eingabeID, &apartmentID, &wert); err != nil {
			return fmt.Errorf("scan %s: %w", w.Spalte, err)
		}
		if f, ok := byID[eingabeID]; ok {
			w.FixkostenDetail(f)[apartmentID] = wert
		}
	}
	return rows.Err()
}

// validiere checks the field of every Wohnung in ascending id, a missing
// entry is not checked. It returns the first violation.
func (w Wohnungsfeld) validiere(in *FixkostenInput) error {
	m := w.lies(in)
	for _, id := range idsAufsteigend(m) {
		if err := w.pruefe(m[id]); err != nil {
			return &EingabeFehler{Feld: w.Feld, ID: id, Err: err, Wert: strconv.FormatFloat(m[id], 'f', -1, 64)}
		}
	}
	return nil
}

func betragsregel(name string) func(float64) error {
	return func(v float64) error { return validiereBetrag(v, name) }
}

// Wohnungsfelder lists the four fields in the order of the form, the detail
// view and the CSV: Personen, Abschlag, Miete, Einmalzahlung.
var Wohnungsfelder = []Wohnungsfeld{
	{
		Tabelle: "fixkosten_personen", WertSpalte: "personen",
		Spalte: "personen", Ungueltig: "ungültige Personenzahl", Feld: FeldPersonen, Leer: LeerPflicht,
		check:           ValidierePersonenzahl,
		fixkostenInput:  func(in *FixkostenInput) map[int64]float64 { return in.Personen },
		fixkostenDetail: func(f *FixkostenEingabeDetails) map[int64]float64 { return f.Personen },
	},
	{
		Tabelle: "nebenkosten_abschlaege", WertSpalte: "wert",
		Spalte: "abschlag", Label: "Abschlag", Badge: "monatlich", Ungueltig: "ungültiger Abschlag", Feld: FeldAbschlag, Leer: LeerNichtErfasst, FehltAlsNull: true,
		check:           betragsregel("Abschlag"),
		fixkostenInput:  func(in *FixkostenInput) map[int64]float64 { return in.Abschlag },
		fixkostenDetail: func(f *FixkostenEingabeDetails) map[int64]float64 { return f.Abschlag },
	},
	{
		Tabelle: "mieten", WertSpalte: "wert",
		Spalte: "miete", Label: "Miete", Badge: "monatlich", Ungueltig: "ungültige Miete", Feld: FeldMiete, Leer: LeerNichtErfasst, CSVOptional: true,
		check:           betragsregel("Miete"),
		fixkostenInput:  func(in *FixkostenInput) map[int64]float64 { return in.Miete },
		fixkostenDetail: func(f *FixkostenEingabeDetails) map[int64]float64 { return f.Miete },
	},
	{
		Tabelle: "einmalzahlungen", WertSpalte: "wert",
		Spalte: "einmalzahlung", Label: "Einmalzahlung", Badge: "optional",
		Hinweis:   "Einzahlung der Mieter:in positiv, Auszahlung negativ. Leer oder 0 löscht den Wert.",
		Ungueltig: "ungültige Einmalzahlung", Feld: FeldEinmalzahlung, Leer: LeerFehltBehaeltLeerLoescht, CSVOptional: true, CSVNachPreisen: true,
		check:           betragsregel("Einmalzahlung"),
		fixkostenInput:  func(in *FixkostenInput) map[int64]float64 { return in.Einmalzahlung },
		fixkostenDetail: func(f *FixkostenEingabeDetails) map[int64]float64 { return f.Einmalzahlung },
	},
}

// WohnungsfeldFuerFeld returns the field a Feldart belongs to.
func WohnungsfeldFuerFeld(feld Feldart) (Wohnungsfeld, bool) {
	for _, w := range Wohnungsfelder {
		if w.Feld == feld {
			return w, true
		}
	}
	return Wohnungsfeld{}, false
}
