package store

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// JahrFromMonat parses a Fixkosteneingabe's Monat ("YYYY-MM-01") into its
// calendar year - shared by calc.Fixkosten and the web layer so both read
// the same "YYYY-MM-01" convention through one place.
func JahrFromMonat(monat string) (int, error) {
	t, err := time.Parse("2006-01-02", monat)
	if err != nil {
		return 0, fmt.Errorf("invalid monat %q: %w", monat, err)
	}
	return t.Year(), nil
}

// Logik values for fixkosten_werte.logik - the allocation rules a
// Kostenposition can be split between Wohnung 1/2 by (Issue #60).
// LogikWohnung1/LogikWohnung2 allocate a position fully (100%) to one of
// the 2 apartments instead of splitting it (Issue #143).
const (
	LogikWohneinheit = "wohneinheit"
	LogikFlurstueck  = "flurstueck"
	LogikQM          = "qm"
	LogikPersonen    = "personen"
	LogikWohnung1    = "wohnung1"
	LogikWohnung2    = "wohnung2"
)

// Typ values for fixkosten_werte.typ.
const (
	TypJaehrlich = "jaehrlich"
	TypMonatlich = "monatlich"
)

// Kostenposition is one of the fixed cost positions (Issue #60) - id/key/
// label only, app-fixed structure like meters. Logik/Typ/Wert are per-
// Fixkosteneingabe data, see FixkostenPositionWert.
type Kostenposition struct {
	ID    int64
	Key   string
	Label string
	// Umlagefaehig is the Stammdaten flag (Issue #163): only umlagefähige
	// Positionen appear in the Jahresabrechnung. Dashboard and Verlauf
	// ignore it and keep showing every position.
	Umlagefaehig bool
}

// Kostenpositionen returns all Kostenpositionen in display order (see
// MoveKostenposition).
func Kostenpositionen(db *sql.DB) ([]Kostenposition, error) {
	rows, err := db.Query(`SELECT id, key, label, umlagefaehig FROM kostenpositionen ORDER BY sort, id`)
	if err != nil {
		return nil, fmt.Errorf("query kostenpositionen: %w", err)
	}
	defer rows.Close()

	var out []Kostenposition
	for rows.Next() {
		var kp Kostenposition
		if err := rows.Scan(&kp.ID, &kp.Key, &kp.Label, &kp.Umlagefaehig); err != nil {
			return nil, fmt.Errorf("scan kostenposition: %w", err)
		}
		out = append(out, kp)
	}
	return out, rows.Err()
}

// ErrKostenpositionNotFound is returned by MoveKostenposition for an unknown id.
var ErrKostenpositionNotFound = errors.New("kostenposition not found")

// MoveKostenposition moves one Kostenposition a step up (earlier) or down
// (later) in the display order, which Fixkosteneingabe, Stammdaten and
// Abrechnung share. At the first or last place it changes nothing. The whole
// order is renumbered, so it stays gap- and tie-free.
func MoveKostenposition(db *sql.DB, id int64, up bool) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.Query(`SELECT id FROM kostenpositionen ORDER BY sort, id`)
	if err != nil {
		return fmt.Errorf("query kostenpositionen: %w", err)
	}
	var ids []int64
	for rows.Next() {
		var kpID int64
		if err := rows.Scan(&kpID); err != nil {
			rows.Close()
			return fmt.Errorf("scan kostenposition: %w", err)
		}
		ids = append(ids, kpID)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	pos := slices.Index(ids, id)
	if pos < 0 {
		return ErrKostenpositionNotFound
	}
	other := pos + 1
	if up {
		other = pos - 1
	}
	if other < 0 || other >= len(ids) {
		return nil
	}
	ids[pos], ids[other] = ids[other], ids[pos]
	for i, kpID := range ids {
		if _, err := tx.Exec(`UPDATE kostenpositionen SET sort = ? WHERE id = ?`, i+1, kpID); err != nil {
			return fmt.Errorf("set sort for kostenposition %d: %w", kpID, err)
		}
	}
	return tx.Commit()
}

// FixkostenPositionWert is one Kostenposition's Logik/Typ/Wert for a single
// Fixkosteneingabe (Issue #105/#106/#107) - lives per Eingabe now, each
// Eingabe independent, instead of yearly in kostenpositionen_jahre. For
// Typ "jaehrlich" Wert is an annual total amount (divided by 12 for the
// monthly value, see calc.Fixkosten), for "monatlich" a direct monthly
// amount.
type FixkostenPositionWert struct {
	Logik string
	Typ   string
	Wert  float64
}

// FixkostenInput is one monthly Fixkosteneingabe, ready to be persisted.
type FixkostenInput struct {
	Monat    string                          // YYYY-MM-01, same convention as PeriodInput.ReadingDate
	Personen map[int64]float64               // apartment id -> Personenzahl - own to Fixkosten (Issue #60 Story 8)
	Werte    map[int64]FixkostenPositionWert // kostenposition id -> Logik/Typ/Wert for this Eingabe
	Abschlag map[int64]float64               // apartment id -> Nebenkostenabschlag value - not a Kostenposition, covers Fixkosten AND consumption costs together, see nebenkosten_abschlaege
	// Miete: apartment id -> monthly rent, see mieten. A missing entry is "not recorded"
	// (in Update it leaves the stored value alone). Goes into no calculation.
	Miete map[int64]float64
	// Einmalzahlung: apartment id -> one-off payment of the month, see
	// einmalzahlungen. Negative is a payout to the Mieter:in. A missing entry
	// leaves the stored value alone, an entry that rounds to 0 at 2 places
	// deletes it. Stored rounded to cents, no row for 0.
	Einmalzahlung map[int64]float64
	// Strompreis/EinspeisungPreis/FrischwasserPreis/AbwasserPreis are the
	// prices of the month (#359). nil means "nicht erfasst" and is allowed in
	// the store. Unlike Miete, a write always overwrites them, nil included.
	Strompreis        *float64
	FrischwasserPreis *float64
	AbwasserPreis     *float64
	EinspeisungPreis  *float64
	// WallboxKomplettW1 ("Wallboxen vollständig Wohnung 1") and PVGutschriftW1
	// ("PV-Gutschrift Wohnung 1") are the switches of the month, see Switches.
	// A write always overwrites them, false is a real answer.
	WallboxKomplettW1 bool
	PVGutschriftW1    bool
}

// Validate checks the field rules every Fixkosteneingabe must meet, without a
// database: Monat, then Logik and Typ per Kostenposition (ascending id), then
// the Personenzahl per Wohnung (ascending id), then the four prices (Strom,
// Einspeisung, Frischwasser, Abwasser): finite and not negative, empty (nil)
// is allowed, then Abschlag, Miete and Einmalzahlung per Wohnung. Every number field must be
// finite and at most MaxBetrag in absolute value (#519). Abschlag, Miete and
// Einmalzahlung may be negative, a missing entry means "not recorded" and is not checked,
// whether it is required is up to the adapter. It returns the first violation
// as an *EingabeFehler.
func (in FixkostenInput) Validate() error {
	if _, err := time.Parse("2006-01-02", in.Monat); err != nil {
		return &EingabeFehler{Feld: FeldMonat, Wert: in.Monat}
	}
	for _, id := range idsAufsteigend(in.Werte) {
		w := in.Werte[id]
		if !Logiken[w.Logik] {
			return &EingabeFehler{Feld: FeldLogik, ID: id, Wert: w.Logik}
		}
		if w.Typ != TypJaehrlich && w.Typ != TypMonatlich {
			return &EingabeFehler{Feld: FeldTyp, ID: id, Wert: w.Typ}
		}
		if err := validiereBetrag(w.Wert, "Wert"); err != nil {
			return &EingabeFehler{Feld: FeldWert, ID: id, Err: err, Wert: strconv.FormatFloat(w.Wert, 'f', -1, 64)}
		}
	}
	for _, id := range idsAufsteigend(in.Personen) {
		if err := ValidierePersonenzahl(in.Personen[id]); err != nil {
			return &EingabeFehler{
				Feld: FeldPersonen, ID: id, Err: err,
				Wert: strconv.FormatFloat(in.Personen[id], 'f', -1, 64),
			}
		}
	}
	for _, p := range Preise {
		wert := *p.FixkostenInput(&in)
		if err := validierePreis(wert); err != nil {
			return &EingabeFehler{Feld: p.Feld, Err: err, Wert: strconv.FormatFloat(*wert, 'f', -1, 64)}
		}
	}
	for _, f := range []struct {
		feld Feldart
		name string
		m    map[int64]float64
	}{{FeldAbschlag, "Abschlag", in.Abschlag}, {FeldMiete, "Miete", in.Miete}, {FeldEinmalzahlung, "Einmalzahlung", in.Einmalzahlung}} {
		for _, id := range idsAufsteigend(f.m) {
			if err := validiereBetrag(f.m[id], f.name); err != nil {
				return &EingabeFehler{Feld: f.feld, ID: id, Err: err, Wert: strconv.FormatFloat(f.m[id], 'f', -1, 64)}
			}
		}
	}
	return nil
}

// FixkostenImportError is returned by ImportFixkostenEingaben when one input
// breaks a rule (FixkostenInput.Validate or ErrFixkostenMonatBelegt):
// the store knows no CSV line numbers, so the error names the input's
// position in the list (0-based). Err is the rule's own error.
type FixkostenImportError struct {
	Index int
	Err   error
}

func (e *FixkostenImportError) Error() string {
	return fmt.Sprintf("fixkosten input %d: %v", e.Index, e.Err)
}

func (e *FixkostenImportError) Unwrap() error { return e.Err }

// ErrFixkostenEingabeNotFound is returned by UpdateFixkostenEingabe and
// DeleteFixkostenEingabe when the given id doesn't exist.
var ErrFixkostenEingabeNotFound = errors.New("fixkosten eingabe not found")

// ErrFixkostenMonatBelegt is returned when a write would give one month a
// second Fixkosteneingabe (Issue #161): there is exactly one per month, the
// Jahresabrechnung and the Dashboard both rely on it.
var ErrFixkostenMonatBelegt = errors.New("fixkosten eingabe fuer diesen monat existiert bereits")

// monatUniqueErr maps a violation of the UNIQUE index on
// fixkosten_eingaben.monat to ErrFixkostenMonatBelegt, so a write that got
// past the preflight check (e.g. a concurrent request for the same month)
// still ends in the same readable conflict instead of a raw SQLite error.
// Any other error is returned unchanged.
func monatUniqueErr(err error, monat string) error {
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: fixkosten_eingaben.monat") {
		return fmt.Errorf("%w: %s", ErrFixkostenMonatBelegt, monat)
	}
	return err
}

// monatBelegtTx reports whether another Fixkosteneingabe than exceptID
// already owns monat. exceptID 0 means "any" (a new Eingabe). The UNIQUE
// index on monat is the backstop, this check gives the readable error.
func monatBelegtTx(tx *sql.Tx, monat string, exceptID int64) (bool, error) {
	var n int
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM fixkosten_eingaben WHERE monat = ? AND id <> ?`, monat, exceptID,
	).Scan(&n); err != nil {
		return false, fmt.Errorf("check monat %s: %w", monat, err)
	}
	return n > 0, nil
}

// insertFixkostenTx inserts one Fixkosteneingabe with its Werte/Personen.
// Shared by CreateFixkostenEingabe and (a future bulk-insert, should one
// ever be needed) so the write shape stays in one place.
func insertFixkostenTx(tx *sql.Tx, in FixkostenInput) (eingabeID int64, err error) {
	if err := in.Validate(); err != nil {
		return 0, err
	}
	if belegt, err := monatBelegtTx(tx, in.Monat, 0); err != nil {
		return 0, err
	} else if belegt {
		return 0, fmt.Errorf("%w: %s", ErrFixkostenMonatBelegt, in.Monat)
	}

	res, err := tx.Exec(insertFixkostenEingabeSQL(), fixkostenEingabeArgs(in)...)
	if err != nil {
		if mapped := monatUniqueErr(err, in.Monat); mapped != err {
			return 0, mapped
		}
		return 0, fmt.Errorf("insert fixkosten eingabe: %w", err)
	}
	eingabeID, err = res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("fixkosten eingabe id: %w", err)
	}

	for kostenpositionID, w := range in.Werte {
		if _, err := tx.Exec(
			`INSERT INTO fixkosten_werte (fixkosten_eingabe_id, kostenposition_id, wert, logik, typ) VALUES (?, ?, ?, ?, ?)`,
			eingabeID, kostenpositionID, w.Wert, w.Logik, w.Typ,
		); err != nil {
			return 0, fmt.Errorf("insert fixkosten wert for kostenposition %d: %w", kostenpositionID, err)
		}
	}

	for apartmentID, personen := range in.Personen {
		if _, err := tx.Exec(
			`INSERT INTO fixkosten_personen (fixkosten_eingabe_id, apartment_id, personen) VALUES (?, ?, ?)`,
			eingabeID, apartmentID, personen,
		); err != nil {
			return 0, fmt.Errorf("insert fixkosten personen for apartment %d: %w", apartmentID, err)
		}
	}

	for apartmentID, wert := range in.Abschlag {
		if _, err := tx.Exec(
			`INSERT INTO nebenkosten_abschlaege (fixkosten_eingabe_id, apartment_id, wert) VALUES (?, ?, ?)`,
			eingabeID, apartmentID, wert,
		); err != nil {
			return 0, fmt.Errorf("insert nebenkosten abschlag for apartment %d: %w", apartmentID, err)
		}
	}

	for apartmentID, wert := range in.Miete {
		if _, err := tx.Exec(
			`INSERT INTO mieten (fixkosten_eingabe_id, apartment_id, wert) VALUES (?, ?, ?)`,
			eingabeID, apartmentID, wert,
		); err != nil {
			return 0, fmt.Errorf("insert miete for apartment %d: %w", apartmentID, err)
		}
	}

	if err := schreibeEinmalzahlungenTx(tx, eingabeID, in.Einmalzahlung); err != nil {
		return 0, err
	}

	return eingabeID, nil
}

// CreateFixkostenEingabe inserts a new Fixkosteneingabe in its own
// transaction.
func CreateFixkostenEingabe(db *sql.DB, in FixkostenInput) (eingabeID int64, err error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	eingabeID, err = insertFixkostenTx(tx, in)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit tx: %w", err)
	}
	return eingabeID, nil
}

// UpdateFixkostenEingabe overwrites an existing Fixkosteneingabe's Monat/
// Werte/Personen in place - no new row, no history (same "korrigieren"
// convention as UpdatePeriod). Unlike Ablesungen, Fixkosten-Monatswerte
// don't depend on a chronological Vorperiode (no Verbrauch/Diff involved),
// so there's no neighbor-date reordering constraint to enforce here.
func UpdateFixkostenEingabe(db *sql.DB, eingabeID int64, in FixkostenInput) error {
	if err := in.Validate(); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Only a move to another month can clash. Saving an entry under its own
	// month must stay possible, even for an old duplicate (Issue #161) that
	// the user is just about to fix.
	var aktuell string
	switch err := tx.QueryRow(`SELECT monat FROM fixkosten_eingaben WHERE id = ?`, eingabeID).Scan(&aktuell); {
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: eingabe %d", ErrFixkostenEingabeNotFound, eingabeID)
	case err != nil:
		return fmt.Errorf("read fixkosten eingabe %d: %w", eingabeID, err)
	}
	if in.Monat != aktuell {
		if belegt, err := monatBelegtTx(tx, in.Monat, eingabeID); err != nil {
			return err
		} else if belegt {
			return fmt.Errorf("%w: %s", ErrFixkostenMonatBelegt, in.Monat)
		}
	}

	res, err := tx.Exec(updateFixkostenEingabeSQL(), append(fixkostenEingabeArgs(in), eingabeID)...)
	if err != nil {
		if mapped := monatUniqueErr(err, in.Monat); mapped != err {
			return mapped
		}
		return fmt.Errorf("update fixkosten eingabe: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("update fixkosten eingabe rows affected: %w", err)
	} else if n == 0 {
		return fmt.Errorf("%w: eingabe %d", ErrFixkostenEingabeNotFound, eingabeID)
	}

	for kostenpositionID, w := range in.Werte {
		if _, err := tx.Exec(
			`INSERT INTO fixkosten_werte (fixkosten_eingabe_id, kostenposition_id, wert, logik, typ) VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT(fixkosten_eingabe_id, kostenposition_id) DO UPDATE SET wert = excluded.wert, logik = excluded.logik, typ = excluded.typ`,
			eingabeID, kostenpositionID, w.Wert, w.Logik, w.Typ,
		); err != nil {
			return fmt.Errorf("update fixkosten wert for kostenposition %d: %w", kostenpositionID, err)
		}
	}

	for apartmentID, personen := range in.Personen {
		if _, err := tx.Exec(
			`INSERT INTO fixkosten_personen (fixkosten_eingabe_id, apartment_id, personen) VALUES (?, ?, ?)
			 ON CONFLICT(fixkosten_eingabe_id, apartment_id) DO UPDATE SET personen = excluded.personen`,
			eingabeID, apartmentID, personen,
		); err != nil {
			return fmt.Errorf("update fixkosten personen for apartment %d: %w", apartmentID, err)
		}
	}

	for apartmentID, wert := range in.Abschlag {
		if _, err := tx.Exec(
			`INSERT INTO nebenkosten_abschlaege (fixkosten_eingabe_id, apartment_id, wert) VALUES (?, ?, ?)
			 ON CONFLICT(fixkosten_eingabe_id, apartment_id) DO UPDATE SET wert = excluded.wert`,
			eingabeID, apartmentID, wert,
		); err != nil {
			return fmt.Errorf("update nebenkosten abschlag for apartment %d: %w", apartmentID, err)
		}
	}

	for apartmentID, wert := range in.Miete {
		if _, err := tx.Exec(
			`INSERT INTO mieten (fixkosten_eingabe_id, apartment_id, wert) VALUES (?, ?, ?)
			 ON CONFLICT(fixkosten_eingabe_id, apartment_id) DO UPDATE SET wert = excluded.wert`,
			eingabeID, apartmentID, wert,
		); err != nil {
			return fmt.Errorf("update miete for apartment %d: %w", apartmentID, err)
		}
	}

	if err := schreibeEinmalzahlungenTx(tx, eingabeID, in.Einmalzahlung); err != nil {
		return err
	}

	return tx.Commit()
}

// DeleteFixkostenEingabe removes a Fixkosteneingabe together with its
// Werte/Personen in one transaction.
func DeleteFixkostenEingabe(db *sql.DB, eingabeID int64) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM fixkosten_werte WHERE fixkosten_eingabe_id = ?`, eingabeID); err != nil {
		return fmt.Errorf("delete fixkosten werte: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM fixkosten_personen WHERE fixkosten_eingabe_id = ?`, eingabeID); err != nil {
		return fmt.Errorf("delete fixkosten personen: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM nebenkosten_abschlaege WHERE fixkosten_eingabe_id = ?`, eingabeID); err != nil {
		return fmt.Errorf("delete nebenkosten abschlaege: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM mieten WHERE fixkosten_eingabe_id = ?`, eingabeID); err != nil {
		return fmt.Errorf("delete mieten: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM einmalzahlungen WHERE fixkosten_eingabe_id = ?`, eingabeID); err != nil {
		return fmt.Errorf("delete einmalzahlungen: %w", err)
	}

	res, err := tx.Exec(`DELETE FROM fixkosten_eingaben WHERE id = ?`, eingabeID)
	if err != nil {
		return fmt.Errorf("delete fixkosten eingabe: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("delete fixkosten eingabe rows affected: %w", err)
	} else if n == 0 {
		return fmt.Errorf("%w: eingabe %d", ErrFixkostenEingabeNotFound, eingabeID)
	}

	return tx.Commit()
}

// FixkostenEingabeSummary identifies one Fixkosteneingabe without its
// Werte/Personen, for the /fixkosten Übersicht.
type FixkostenEingabeSummary struct {
	ID    int64
	Monat string
}

// AllFixkostenEingaben returns every Fixkosteneingabe (newest first),
// without Werte/Personen.
func AllFixkostenEingaben(db *sql.DB) ([]FixkostenEingabeSummary, error) {
	rows, err := db.Query(`SELECT id, monat FROM fixkosten_eingaben ORDER BY monat DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("query fixkosten eingaben: %w", err)
	}
	defer rows.Close()

	var out []FixkostenEingabeSummary
	for rows.Next() {
		var f FixkostenEingabeSummary
		if err := rows.Scan(&f.ID, &f.Monat); err != nil {
			return nil, fmt.Errorf("scan fixkosten eingabe: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// FixkostenEingabeDetails is one Fixkosteneingabe together with its
// Werte/Personen.
type FixkostenEingabeDetails struct {
	ID       int64
	Monat    string
	Personen map[int64]float64               // apartment id -> Personenzahl
	Werte    map[int64]FixkostenPositionWert // kostenposition id -> Logik/Typ/Wert
	Abschlag map[int64]float64               // apartment id -> Nebenkostenabschlag-Wert
	Miete    map[int64]float64               // apartment id -> monthly rent, missing = not recorded
	// Einmalzahlung: apartment id -> stored one-off payment, missing = 0. It
	// is the stored value, whatever the Wohnungsstatus: use
	// WirksameEinmalzahlung to count it.
	Einmalzahlung map[int64]float64
	// Prices and switches of the month, see FixkostenInput. A nil price is
	// "nicht erfasst".
	Strompreis        *float64
	FrischwasserPreis *float64
	AbwasserPreis     *float64
	EinspeisungPreis  *float64
	WallboxKomplettW1 bool
	PVGutschriftW1    bool
}

// PreiseVollstaendig reports whether all four prices of the Eingabe are
// entered. It is the one rule behind "Fixkosten fehlen": an Ablesung whose
// month has no Eingabe, or one without all prices, cannot be computed.
func (f *FixkostenEingabeDetails) PreiseVollstaendig() bool {
	for _, p := range Preise {
		if *p.FixkostenDetail(f) == nil {
			return false
		}
	}
	return true
}

// GetFixkostenEingabeDetails returns the given Fixkosteneingabe with its
// Werte/Personen, or nil if it doesn't exist. Reuses AllFixkostenEingabenDetails'
// single hydration path rather than its own queries - same fix as
// GetPeriodDetails/AllPeriodDetails (periods.go), data volume here is
// equally small.
func GetFixkostenEingabeDetails(db *sql.DB, eingabeID int64) (*FixkostenEingabeDetails, error) {
	eingaben, err := AllFixkostenEingabenDetails(db)
	if err != nil {
		return nil, err
	}
	for _, f := range eingaben {
		if f.ID == eingabeID {
			return f, nil
		}
	}
	return nil, nil
}

// AllFixkostenEingabenDetails returns every Fixkosteneingabe with its full
// Werte/Personen/Abschlag, oldest first - the CSV export's data source
// (Issue #132). 4 batched queries total (eingaben, werte, personen,
// abschlaege), not one per Eingabe, same shape as AllPeriodDetails.
func AllFixkostenEingabenDetails(db *sql.DB) ([]*FixkostenEingabeDetails, error) {
	rows, err := db.Query(selectFixkostenEingabeSQL())
	if err != nil {
		return nil, fmt.Errorf("query fixkosten eingaben: %w", err)
	}
	defer rows.Close()

	byID := map[int64]*FixkostenEingabeDetails{}
	var out []*FixkostenEingabeDetails
	for rows.Next() {
		f := &FixkostenEingabeDetails{
			Personen: map[int64]float64{},
			Werte:    map[int64]FixkostenPositionWert{},
			Abschlag: map[int64]float64{},
			Miete:    map[int64]float64{},

			Einmalzahlung: map[int64]float64{},
		}
		if err := scanFixkostenEingabeRow(rows, f); err != nil {
			return nil, fmt.Errorf("scan fixkosten eingabe: %w", err)
		}
		byID[f.ID] = f
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	werteRows, err := db.Query(`SELECT fixkosten_eingabe_id, kostenposition_id, wert, logik, typ FROM fixkosten_werte`)
	if err != nil {
		return nil, fmt.Errorf("query fixkosten werte: %w", err)
	}
	defer werteRows.Close()
	for werteRows.Next() {
		var eingabeID, kostenpositionID int64
		var w FixkostenPositionWert
		if err := werteRows.Scan(&eingabeID, &kostenpositionID, &w.Wert, &w.Logik, &w.Typ); err != nil {
			return nil, fmt.Errorf("scan fixkosten wert: %w", err)
		}
		if f, ok := byID[eingabeID]; ok {
			f.Werte[kostenpositionID] = w
		}
	}
	if err := werteRows.Err(); err != nil {
		return nil, err
	}

	personenRows, err := db.Query(`SELECT fixkosten_eingabe_id, apartment_id, personen FROM fixkosten_personen`)
	if err != nil {
		return nil, fmt.Errorf("query fixkosten personen: %w", err)
	}
	defer personenRows.Close()
	for personenRows.Next() {
		var eingabeID, apartmentID int64
		var personen float64
		if err := personenRows.Scan(&eingabeID, &apartmentID, &personen); err != nil {
			return nil, fmt.Errorf("scan fixkosten personen: %w", err)
		}
		if f, ok := byID[eingabeID]; ok {
			f.Personen[apartmentID] = personen
		}
	}
	if err := personenRows.Err(); err != nil {
		return nil, err
	}

	abschlagRows, err := db.Query(`SELECT fixkosten_eingabe_id, apartment_id, wert FROM nebenkosten_abschlaege`)
	if err != nil {
		return nil, fmt.Errorf("query nebenkosten abschlaege: %w", err)
	}
	defer abschlagRows.Close()
	for abschlagRows.Next() {
		var eingabeID, apartmentID int64
		var wert float64
		if err := abschlagRows.Scan(&eingabeID, &apartmentID, &wert); err != nil {
			return nil, fmt.Errorf("scan nebenkosten abschlag: %w", err)
		}
		if f, ok := byID[eingabeID]; ok {
			f.Abschlag[apartmentID] = wert
		}
	}
	if err := abschlagRows.Err(); err != nil {
		return nil, err
	}

	mieteRows, err := db.Query(`SELECT fixkosten_eingabe_id, apartment_id, wert FROM mieten`)
	if err != nil {
		return nil, fmt.Errorf("query mieten: %w", err)
	}
	defer mieteRows.Close()
	for mieteRows.Next() {
		var eingabeID, apartmentID int64
		var wert float64
		if err := mieteRows.Scan(&eingabeID, &apartmentID, &wert); err != nil {
			return nil, fmt.Errorf("scan miete: %w", err)
		}
		if f, ok := byID[eingabeID]; ok {
			f.Miete[apartmentID] = wert
		}
	}
	if err := mieteRows.Err(); err != nil {
		return nil, err
	}

	ezRows, err := db.Query(`SELECT fixkosten_eingabe_id, apartment_id, wert FROM einmalzahlungen`)
	if err != nil {
		return nil, fmt.Errorf("query einmalzahlungen: %w", err)
	}
	defer ezRows.Close()
	for ezRows.Next() {
		var eingabeID, apartmentID int64
		var wert float64
		if err := ezRows.Scan(&eingabeID, &apartmentID, &wert); err != nil {
			return nil, fmt.Errorf("scan einmalzahlung: %w", err)
		}
		if f, ok := byID[eingabeID]; ok {
			f.Einmalzahlung[apartmentID] = wert
		}
	}
	if err := ezRows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

// ImportFixkostenEingaben bulk-inserts every given Fixkosteneingabe in one
// transaction (Issue #133) - bootstrap-only CSV import, same all-or-nothing
// shape as ImportPeriods.
func ImportFixkostenEingaben(db *sql.DB, inputs []FixkostenInput) (ids []int64, err error) {
	err = inTx(db, func(tx *sql.Tx) error {
		ids = make([]int64, 0, len(inputs))
		for i, in := range inputs {
			// Like ImportPeriods: a rule violation (field rules, month
			// taken) names the input's position, a system error passes through.
			if err := in.Validate(); err != nil {
				return &FixkostenImportError{Index: i, Err: err}
			}
			id, err := insertFixkostenTx(tx, in)
			if err != nil {
				if errors.Is(err, ErrFixkostenMonatBelegt) {
					return &FixkostenImportError{Index: i, Err: err}
				}
				return err
			}
			ids = append(ids, id)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// GetLatestFixkostenEingabe returns the most recently dated Fixkosten-
// Eingabe, or nil if none exist yet - the "neu erfassen" form's prefill
// source (Issue #60 Story 2/9).
func GetLatestFixkostenEingabe(db *sql.DB) (*FixkostenEingabeDetails, error) {
	var id int64
	err := db.QueryRow(`SELECT id FROM fixkosten_eingaben ORDER BY monat DESC, id DESC LIMIT 1`).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("query latest fixkosten eingabe id: %w", err)
	}
	return GetFixkostenEingabeDetails(db, id)
}
