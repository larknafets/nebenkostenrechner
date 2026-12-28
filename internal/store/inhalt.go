package store

import (
	"bytes"
	"database/sql"
	"fmt"
)

// Eintragsart names an entry a form can correct.
type Eintragsart string

const (
	EintragAblesung   Eintragsart = "ablesung"
	EintragFixkosten  Eintragsart = "fixkosten"
	EintragStammdaten Eintragsart = "stammdaten" // one entry, id is ignored
)

// inhaltAbfragen are the rows that make up an entry, ?1 is its id.
func inhaltAbfragen(art Eintragsart) []string {
	switch art {
	case EintragAblesung:
		return []string{
			`SELECT * FROM periods WHERE id = ?`,
			`SELECT * FROM meter_readings WHERE period_id = ? ORDER BY meter_id`,
		}
	case EintragFixkosten:
		out := []string{
			`SELECT * FROM fixkosten_eingaben WHERE id = ?`,
			`SELECT * FROM fixkosten_werte WHERE fixkosten_eingabe_id = ? ORDER BY kostenposition_id`,
		}
		for _, w := range Wohnungsfelder {
			out = append(out, `SELECT * FROM `+w.Tabelle+` WHERE fixkosten_eingabe_id = ? ORDER BY apartment_id`)
		}
		return out
	case EintragStammdaten:
		return []string{
			`SELECT * FROM apartments ORDER BY id`,
			`SELECT * FROM kostenpositionen ORDER BY id`,
			`SELECT * FROM haus ORDER BY id`,
		}
	}
	return nil
}

// Inhalt returns every stored column of an entry, as the input of the marker
// that tells whether a form is stale. A new column counts without a change
// here. Row ids are left out: rewriting a row unchanged is no change.
func Inhalt(db *sql.DB, art Eintragsart, id int64) ([]byte, error) {
	var out bytes.Buffer
	for _, abfrage := range inhaltAbfragen(art) {
		var args []any
		if art != EintragStammdaten {
			args = []any{id}
		}
		if err := schreibeZeilen(&out, db, abfrage, args...); err != nil {
			return nil, fmt.Errorf("inhalt %s: %w", art, err)
		}
	}
	// The effective rights, not their rows: the first save of a form writes
	// the defaults as rows without changing anything.
	if art == EintragStammdaten {
		b, err := GetBerechtigungen(db)
		if err != nil {
			return nil, fmt.Errorf("inhalt %s: %w", art, err)
		}
		fmt.Fprintf(&out, "\n--\n%v", b) // fmt prints maps in key order
	}
	return out.Bytes(), nil
}

func schreibeZeilen(out *bytes.Buffer, db *sql.DB, abfrage string, args ...any) error {
	rows, err := db.Query(abfrage, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	spalten, err := rows.Columns()
	if err != nil {
		return err
	}
	werte := make([]any, len(spalten))
	ziele := make([]any, len(spalten))
	for i := range werte {
		ziele[i] = &werte[i]
	}
	out.WriteString("\n--\n")
	for rows.Next() {
		if err := rows.Scan(ziele...); err != nil {
			return err
		}
		for i, spalte := range spalten {
			if spalte != "id" {
				fmt.Fprintf(out, "%s=%#v;", spalte, werte[i])
			}
		}
		out.WriteByte('\n')
	}
	return rows.Err()
}
