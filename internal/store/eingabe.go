package store

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Logiken is the set of valid allocation logics (fixkosten_werte.logik). The
// store keeps its own copy because calc imports store, so the store cannot
// read calc.LogikLabels. A test in calc keeps both in sync.
var Logiken = map[string]bool{
	LogikWohneinheit: true,
	LogikFlurstueck:  true,
	LogikQM:          true,
	LogikPersonen:    true,
	LogikWohnung1:    true,
	LogikWohnung2:    true,
}

// Feldart says which field of an input violates a rule.
type Feldart int

const (
	FeldReadingDate Feldart = iota
	FeldMonat
	FeldLogik         // ID = Kostenposition
	FeldTyp           // ID = Kostenposition
	FeldPersonen      // ID = Wohnung
	FeldWert          // ID = Kostenposition, Err gives the reason
	FeldAbschlag      // ID = Wohnung, Err gives the reason
	FeldMiete         // ID = Wohnung, Err gives the reason
	FeldEinmalzahlung // ID = Wohnung, Err gives the reason
	// The four prices of a Fixkosteneingabe, Err gives the reason.
	FeldStrompreis
	FeldFrischwasserPreis
	FeldAbwasserPreis
	FeldEinspeisungPreis
	FeldWallboxZuordnung
	FeldPVReihenfolge
	FeldPVWallboxZuerst
	FeldZaehlerstand // Wert = meter key
)

// EingabeFehler is the typed error for an invalid input. It carries no German
// text: the adapters (forms, CSV imports) build their messages from it.
type EingabeFehler struct {
	Feld Feldart
	ID   int64  // Kostenposition or Wohnung, 0 without reference
	Wert string // the offending value as text
	Err  error  // reason, set for Wert, Personenzahl, Abschlag, Miete and prices
}

func (e *EingabeFehler) Error() string {
	return fmt.Sprintf("invalid input (field %d, id %d): %q", e.Feld, e.ID, e.Wert)
}

func (e *EingabeFehler) Unwrap() error { return e.Err }

// idsAufsteigend returns the keys of m in ascending order.
func idsAufsteigend[V any](m map[int64]V) []int64 {
	ids := make([]int64, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// MaxBetrag is the largest absolute value any number field of a
// Fixkosteneingabe may have (#519). Fields with a smaller limit or a minimum
// keep it on top of this.
const MaxBetrag = 1_000_000

// validiereBetrag is the shared finite-and-capped rule for one number field:
// not NaN, not infinite, |v| <= MaxBetrag. Negative values pass, a field that
// forbids them checks that itself. name is the German noun for the message.
func validiereBetrag(v float64, name string) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%s muss eine Zahl sein", name)
	}
	if math.Abs(v) > MaxBetrag {
		return fmt.Errorf("%s darf höchstens 1.000.000 sein", name)
	}
	return nil
}

// validierePreis is the single check for a price of a Fixkosteneingabe: finite
// and not negative (0 stays allowed). nil is "nicht erfasst" and valid.
func validierePreis(p *float64) error {
	if p == nil {
		return nil
	}
	if err := validiereBetrag(*p, "Preis"); err != nil {
		return err
	}
	if *p < 0 {
		return errors.New("Preis darf nicht negativ sein")
	}
	return nil
}

// ValidierePersonenzahl is the single check for an occupant count: finite,
// at most MaxBetrag, >= 0 (0 stays allowed) and at most 2 decimal places.
// The forms and both CSV imports use it.
func ValidierePersonenzahl(p float64) error {
	if err := validiereBetrag(p, "Personenzahl"); err != nil {
		return err
	}
	if p < 0 {
		return errors.New("Personenzahl darf nicht negativ sein")
	}
	if math.Abs(p*100-math.Round(p*100)) > 1e-9 {
		return errors.New("Personenzahl darf höchstens 2 Nachkommastellen haben")
	}
	return nil
}
