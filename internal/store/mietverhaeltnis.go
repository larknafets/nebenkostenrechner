package store

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
)

// Mietverhaeltnis is one tenancy of an apartment: who rents it from which
// month to which (#647). Months are Abrechnungsmonate ("YYYY-MM-01"), the app
// never splits one. Personal data: shown and edited only by the Vermieter.
type Mietverhaeltnis struct {
	ID          int64
	ApartmentID int64
	Name        string
	Anschrift   string
	// Du and Vornamen are how the Anschreiben addresses the tenants: "du"
	// instead of "Sie", and by these names (#705).
	Du       bool
	Vornamen string
	// Einzug is the first month, Auszug the last one, "" = no end.
	Einzug string
	Auszug string
}

// Enthaelt reports whether monat belongs to the tenancy.
func (m Mietverhaeltnis) Enthaelt(monat string) bool {
	return monat >= m.Einzug && (m.Auszug == "" || monat <= m.Auszug)
}

// Zeitraum is the tenancy in words, "März 2024 bis Juni 2025" or "ab Juli 2025".
func (m Mietverhaeltnis) Zeitraum() string {
	if m.Auszug == "" {
		return "ab " + MonatLabel(m.Einzug)
	}
	return MonatLabel(m.Einzug) + " bis " + MonatLabel(m.Auszug)
}

// ueberschneidet reports whether the two tenancies share a month.
func (m Mietverhaeltnis) ueberschneidet(o Mietverhaeltnis) bool {
	return (o.Auszug == "" || m.Einzug <= o.Auszug) && (m.Auszug == "" || o.Einzug <= m.Auszug)
}

// Mietverhaeltnisse returns all tenancies, by apartment and Einzug.
func Mietverhaeltnisse(db *sql.DB) ([]Mietverhaeltnis, error) {
	return mietverhaeltnisse(db)
}

func mietverhaeltnisse(q querier) ([]Mietverhaeltnis, error) {
	rows, err := q.Query(`SELECT id, apartment_id, name, anschrift, du, vornamen, einzug, auszug FROM mietverhaeltnisse ORDER BY apartment_id, einzug, id`)
	if err != nil {
		return nil, fmt.Errorf("query mietverhaeltnisse: %w", err)
	}
	defer rows.Close()

	var out []Mietverhaeltnis
	for rows.Next() {
		var m Mietverhaeltnis
		if err := rows.Scan(&m.ID, &m.ApartmentID, &m.Name, &m.Anschrift, &m.Du, &m.Vornamen, &m.Einzug, &m.Auszug); err != nil {
			return nil, fmt.Errorf("scan mietverhaeltnis: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// MietverhaeltnisIm is the tenancy of the apartment that monat lies in, with
// today's month the running one. Monatsbesitz also tells a vacancy from an
// apartment without tenancies.
func MietverhaeltnisIm(alle []Mietverhaeltnis, apartmentID int64, monat string) (Mietverhaeltnis, bool) {
	for _, m := range alle {
		if m.ApartmentID == apartmentID && m.Enthaelt(monat) {
			return m, true
		}
	}
	return Mietverhaeltnis{}, false
}

// Monatsart says whom a month of an apartment belongs to.
type Monatsart int

const (
	// MonatOhneMietverhaeltnisse: the apartment has none at all, every month
	// counts as if there were no tenancies.
	MonatOhneMietverhaeltnisse Monatsart = iota
	// MonatImMietverhaeltnis: the month belongs to one tenancy.
	MonatImMietverhaeltnis
	// MonatLeerstand and MonatEigennutzung: outside every tenancy, by the
	// Wohnungsstatus of today (it has no history).
	MonatLeerstand
	MonatEigennutzung
)

// Monatsbesitz is the one rule for whom a month belongs to (#647). The tenancy
// is set for MonatImMietverhaeltnis only, else it is zero.
func Monatsbesitz(alle []Mietverhaeltnis, a Apartment, monat string) (Monatsart, Mietverhaeltnis) {
	if m, ok := MietverhaeltnisIm(alle, a.ID, monat); ok {
		return MonatImMietverhaeltnis, m
	}
	switch {
	case !slices.ContainsFunc(alle, func(m Mietverhaeltnis) bool { return m.ApartmentID == a.ID }):
		return MonatOhneMietverhaeltnisse, Mietverhaeltnis{}
	case a.Vermietet():
		return MonatLeerstand, Mietverhaeltnis{}
	}
	return MonatEigennutzung, Mietverhaeltnis{}
}

// FixkostenMietfelder reports whether monat of the apartment has the Abschlag,
// Miete and Einmalzahlung fields and follows the rules of Vermietung: every
// month of a Mietverhaeltnis whatever the Wohnungsstatus today, without any
// Mietverhaeltnis by that status, no other month (#658).
func FixkostenMietfelder(alle []Mietverhaeltnis, a Apartment, monat string) bool {
	art, _ := Monatsbesitz(alle, a, monat)
	return art == MonatImMietverhaeltnis || art == MonatOhneMietverhaeltnisse && a.Vermietet()
}

// aktuellesMietverhaeltnis is the one Apartment takes name, address and Einzug
// from: the running one, else the one without an end that has yet to start, so
// that nothing counts before an announced move-in (#653). Zero if neither.
func aktuellesMietverhaeltnis(alle []Mietverhaeltnis, apartmentID int64, monat string) Mietverhaeltnis {
	if m, ok := MietverhaeltnisIm(alle, apartmentID, monat); ok {
		return m
	}
	for _, m := range alle {
		if m.ApartmentID == apartmentID && m.Auszug == "" {
			return m
		}
	}
	return Mietverhaeltnis{}
}

// heutigerMonat is the Abrechnungsmonat of today.
func heutigerMonat() string { return jetzt().Format("2006-01") + "-01" }

// MietverhaeltnisGrund says why a tenancy is not saved.
type MietverhaeltnisGrund int

const (
	MietverhaeltnisWohnungUnbekannt MietverhaeltnisGrund = iota
	MietverhaeltnisEinzugFehlt
	MietverhaeltnisEinzugUngueltig
	MietverhaeltnisAuszugUngueltig
	MietverhaeltnisAuszugVorEinzug
	// MietverhaeltnisZweitesOhneEnde: there is one without an Auszug already.
	MietverhaeltnisZweitesOhneEnde
	MietverhaeltnisUeberschneidung
	// MietverhaeltnisBeiEigennutzung: it would run in an apartment in Eigennutzung.
	MietverhaeltnisBeiEigennutzung
)

// MietverhaeltnisError is returned by SaveMietverhaeltnis for invalid input.
type MietverhaeltnisError struct {
	Grund MietverhaeltnisGrund
	// Anderes is the tenancy in the way (ZweitesOhneEnde, Ueberschneidung).
	Anderes Mietverhaeltnis
}

func (e *MietverhaeltnisError) Error() string {
	return fmt.Sprintf("invalid mietverhaeltnis (reason %d)", e.Grund)
}

// ErrMietverhaeltnisNotFound is returned for an unknown tenancy id.
var ErrMietverhaeltnisNotFound = errors.New("mietverhaeltnis not found")

// SaveMietverhaeltnis creates m (ID 0) or changes it, and returns its id. The
// apartment of an existing one stays. All rules are checked in the transaction
// that writes; a violation is a *MietverhaeltnisError.
func SaveMietverhaeltnis(db *sql.DB, m Mietverhaeltnis) (int64, error) {
	switch {
	case m.Einzug == "":
		return 0, &MietverhaeltnisError{Grund: MietverhaeltnisEinzugFehlt}
	case !validAbrechnungsmonat(m.Einzug):
		return 0, &MietverhaeltnisError{Grund: MietverhaeltnisEinzugUngueltig}
	case m.Auszug != "" && !validAbrechnungsmonat(m.Auszug):
		return 0, &MietverhaeltnisError{Grund: MietverhaeltnisAuszugUngueltig}
	case m.Auszug != "" && m.Auszug < m.Einzug:
		return 0, &MietverhaeltnisError{Grund: MietverhaeltnisAuszugVorEinzug}
	}
	err := inTx(db, func(tx *sql.Tx) error {
		alle, err := mietverhaeltnisse(tx)
		if err != nil {
			return err
		}
		if m.ID != 0 {
			if err := tx.QueryRow(`SELECT apartment_id FROM mietverhaeltnisse WHERE id = ?`, m.ID).Scan(&m.ApartmentID); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return ErrMietverhaeltnisNotFound
				}
				return fmt.Errorf("query mietverhaeltnis %d: %w", m.ID, err)
			}
		}
		var status string
		if err := tx.QueryRow(`SELECT status FROM apartments WHERE id = ?`, m.ApartmentID).Scan(&status); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return &MietverhaeltnisError{Grund: MietverhaeltnisWohnungUnbekannt}
			}
			return fmt.Errorf("query apartment %d: %w", m.ApartmentID, err)
		}
		if status == StatusEigennutzung && m.Enthaelt(heutigerMonat()) {
			return &MietverhaeltnisError{Grund: MietverhaeltnisBeiEigennutzung}
		}
		andere := func(treffer func(Mietverhaeltnis) bool, grund MietverhaeltnisGrund) error {
			for _, o := range alle {
				if o.ApartmentID == m.ApartmentID && o.ID != m.ID && treffer(o) {
					return &MietverhaeltnisError{Grund: grund, Anderes: o}
				}
			}
			return nil
		}
		if err := andere(func(o Mietverhaeltnis) bool { return o.Auszug == "" && m.Auszug == "" }, MietverhaeltnisZweitesOhneEnde); err != nil {
			return err
		}
		if err := andere(m.ueberschneidet, MietverhaeltnisUeberschneidung); err != nil {
			return err
		}
		if m.ID != 0 {
			if _, err := tx.Exec(`UPDATE mietverhaeltnisse SET name = ?, anschrift = ?, du = ?, vornamen = ?, einzug = ?, auszug = ? WHERE id = ?`,
				m.Name, m.Anschrift, m.Du, m.Vornamen, m.Einzug, m.Auszug, m.ID); err != nil {
				return fmt.Errorf("update mietverhaeltnis %d: %w", m.ID, err)
			}
			return nil
		}
		res, err := tx.Exec(`INSERT INTO mietverhaeltnisse (apartment_id, name, anschrift, du, vornamen, einzug, auszug) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			m.ApartmentID, m.Name, m.Anschrift, m.Du, m.Vornamen, m.Einzug, m.Auszug)
		if err != nil {
			return fmt.Errorf("insert mietverhaeltnis: %w", err)
		}
		m.ID, err = res.LastInsertId()
		return err
	})
	if err != nil {
		return 0, err
	}
	return m.ID, nil
}

// DeleteMietverhaeltnis removes a tenancy, stored amounts are not touched.
func DeleteMietverhaeltnis(db *sql.DB, id int64) error {
	res, err := db.Exec(`DELETE FROM mietverhaeltnisse WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete mietverhaeltnis %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrMietverhaeltnisNotFound
	}
	return nil
}
