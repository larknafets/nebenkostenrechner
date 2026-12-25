package store

import (
	"database/sql"
	"fmt"
	"math"
)

// WirksameEinmalzahlung is the one place of the rule "an Einmalzahlung does
// not count for an owner-occupied apartment": it returns the stored
// Einmalzahlungen of the Eingabe for the rented apartments only. Every path
// that counts or shows the amount (Saldo, Monatsverlauf, Dashboard, export)
// reads it through here and never f.Einmalzahlung directly. The stored value
// stays untouched.
func WirksameEinmalzahlung(f *FixkostenEingabeDetails, apartments []Apartment) map[int64]float64 {
	out := map[int64]float64{}
	for _, a := range apartments {
		if !NewWohnungsregelnOhneHaus(a).Einmalzahlung() {
			continue
		}
		if v, ok := f.Einmalzahlung[a.ID]; ok {
			out[a.ID] = v
		}
	}
	return out
}

// schreibeEinmalzahlungenTx writes the Einmalzahlungen of an input: rounded
// to cents, a value of 0 deletes the stored row, a missing entry changes
// nothing.
func schreibeEinmalzahlungenTx(tx *sql.Tx, eingabeID int64, ez map[int64]float64) error {
	for apartmentID, wert := range ez {
		wert = math.Round(wert*100) / 100
		if wert == 0 {
			if _, err := tx.Exec(
				`DELETE FROM einmalzahlungen WHERE fixkosten_eingabe_id = ? AND apartment_id = ?`,
				eingabeID, apartmentID,
			); err != nil {
				return fmt.Errorf("delete einmalzahlung for apartment %d: %w", apartmentID, err)
			}
			continue
		}
		if _, err := tx.Exec(
			`INSERT INTO einmalzahlungen (fixkosten_eingabe_id, apartment_id, wert) VALUES (?, ?, ?)
			 ON CONFLICT(fixkosten_eingabe_id, apartment_id) DO UPDATE SET wert = excluded.wert`,
			eingabeID, apartmentID, wert,
		); err != nil {
			return fmt.Errorf("write einmalzahlung for apartment %d: %w", apartmentID, err)
		}
	}
	return nil
}
