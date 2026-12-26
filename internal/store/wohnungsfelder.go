package store

import "strconv"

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
// Adding a field means: one entry in Wohnungsfelder, a Feldart, the map on
// FixkostenInput and FixkostenEingabeDetails, the column in schema.sql and a
// migration step.
type Wohnungsfeld struct {
	// Spalte is the name prefix of the form field and CSV column
	// ("abschlag" gives abschlag_<id> in the form and abschlag_1 in the CSV).
	Spalte string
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

	// check is the field rule for one value.
	check func(float64) error

	fixkostenInput  func(*FixkostenInput) map[int64]float64
	fixkostenDetail func(*FixkostenEingabeDetails) map[int64]float64
}

// FixkostenInput returns the field's map on in (apartment id -> value).
func (w Wohnungsfeld) FixkostenInput(in *FixkostenInput) map[int64]float64 {
	return w.fixkostenInput(in)
}

// FixkostenDetail returns the field's map on f (apartment id -> value).
func (w Wohnungsfeld) FixkostenDetail(f *FixkostenEingabeDetails) map[int64]float64 {
	return w.fixkostenDetail(f)
}

// validiere checks the field of every Wohnung in ascending id, a missing
// entry is not checked. It returns the first violation.
func (w Wohnungsfeld) validiere(in *FixkostenInput) error {
	m := w.fixkostenInput(in)
	for _, id := range idsAufsteigend(m) {
		if err := w.check(m[id]); err != nil {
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
		Spalte: "personen", Ungueltig: "ungültige Personenzahl", Feld: FeldPersonen, Leer: LeerPflicht,
		check:           ValidierePersonenzahl,
		fixkostenInput:  func(in *FixkostenInput) map[int64]float64 { return in.Personen },
		fixkostenDetail: func(f *FixkostenEingabeDetails) map[int64]float64 { return f.Personen },
	},
	{
		Spalte: "abschlag", Ungueltig: "ungültiger Abschlag", Feld: FeldAbschlag, Leer: LeerNichtErfasst, FehltAlsNull: true,
		check:           betragsregel("Abschlag"),
		fixkostenInput:  func(in *FixkostenInput) map[int64]float64 { return in.Abschlag },
		fixkostenDetail: func(f *FixkostenEingabeDetails) map[int64]float64 { return f.Abschlag },
	},
	{
		Spalte: "miete", Ungueltig: "ungültige Miete", Feld: FeldMiete, Leer: LeerNichtErfasst, CSVOptional: true,
		check:           betragsregel("Miete"),
		fixkostenInput:  func(in *FixkostenInput) map[int64]float64 { return in.Miete },
		fixkostenDetail: func(f *FixkostenEingabeDetails) map[int64]float64 { return f.Miete },
	},
	{
		Spalte: "einmalzahlung", Ungueltig: "ungültige Einmalzahlung", Feld: FeldEinmalzahlung, Leer: LeerFehltBehaeltLeerLoescht, CSVOptional: true, CSVNachPreisen: true,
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
