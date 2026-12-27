package store

import (
	"fmt"
	"time"
)

// Abrechnungsmonat is a periods.monat value ("YYYY-MM-01") - see GLOSSARY.md.
type Abrechnungsmonat string

// Jahr returns the calendar year, or ok=false if m isn't a valid "YYYY-MM-01"
// value (the store checks the order of Monat values, not their format, see reihe.go).
func (m Abrechnungsmonat) Jahr() (jahr int, ok bool) {
	t, err := time.Parse("2006-01-02", string(m))
	if err != nil {
		return 0, false
	}
	return t.Year(), true
}

// VorbelegterMonat is the Abrechnungsmonat preassigned to an entry made on
// datum (#604): up to the 10th the month before, afterwards the month of datum,
// and never before fruehestens, the Monat of the last Ablesung ("" without one).
// templates/vorbelegung.js is the same rule for the reading form.
func VorbelegterMonat(datum time.Time, fruehestens Abrechnungsmonat) Abrechnungsmonat {
	if datum.Day() <= 10 {
		datum = datum.AddDate(0, 0, -datum.Day()) // last day of the month before
	}
	return max(Abrechnungsmonat(datum.Format("2006-01")+"-01"), fruehestens)
}

// Monatsnamen are the German month names, January first.
var Monatsnamen = [...]string{
	"Januar", "Februar", "März", "April", "Mai", "Juni",
	"Juli", "August", "September", "Oktober", "November", "Dezember",
}

// MonatLabel renders a date ("YYYY-MM-DD") as its German month name and year
// (e.g. "November 2026"). Falls back to the raw string if it isn't a
// parseable date.
func MonatLabel(datum string) string {
	t, err := time.Parse("2006-01-02", datum)
	if err != nil {
		return datum
	}
	return fmt.Sprintf("%s %d", Monatsnamen[t.Month()-1], t.Year())
}
