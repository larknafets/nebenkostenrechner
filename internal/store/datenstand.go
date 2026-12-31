package store

import (
	"database/sql"
	"fmt"
)

// Datenstand is everything the cost calculations, the Prüfung and the
// Dashboard read, loaded once: the Ablesungen and Fixkosteneingaben with
// their details, and the Stammdaten they depend on. Plain data without a
// database handle, so a test can build one by hand. calc.KostenAus and
// calc.FixkostenreiheAus compute from it, the Abrechnung takes it as is.
type Datenstand struct {
	// Periods are the Ablesungen, oldest first by reading date, then id.
	Periods []*LatestPeriod
	// Eingaben are the Fixkosteneingaben, oldest first.
	Eingaben []*FixkostenEingabeDetails
	// Sonderkosten are all entries, oldest Abrechnungsmonat first.
	Sonderkosten []Sonderkosten
	Apartments   []Apartment
	// Mietverhaeltnisse are all tenancies, by apartment and Einzug. Whom a
	// month belongs to says Monatsbesitz.
	Mietverhaeltnisse []Mietverhaeltnis
	Haus              Haus
	Kostenpositionen  []Kostenposition
	Meters            []Meter
}

// LadeDatenstand reads the whole Datenstand, every table at most once.
func LadeDatenstand(db *sql.DB) (*Datenstand, error) {
	periods, err := AllPeriodDetails(db)
	if err != nil {
		return nil, fmt.Errorf("periods: %w", err)
	}
	eingaben, err := AllFixkostenEingabenDetails(db)
	if err != nil {
		return nil, fmt.Errorf("fixkosten eingaben: %w", err)
	}
	mietverhaeltnisse, err := Mietverhaeltnisse(db)
	if err != nil {
		return nil, fmt.Errorf("mietverhaeltnisse: %w", err)
	}
	apartments, err := apartmentsMit(db, mietverhaeltnisse)
	if err != nil {
		return nil, fmt.Errorf("apartments: %w", err)
	}
	haus, err := GetHaus(db)
	if err != nil {
		return nil, fmt.Errorf("haus: %w", err)
	}
	kostenpositionen, err := Kostenpositionen(db)
	if err != nil {
		return nil, fmt.Errorf("kostenpositionen: %w", err)
	}
	meters, err := Meters(db)
	if err != nil {
		return nil, fmt.Errorf("meters: %w", err)
	}
	sonderkosten, err := AllSonderkosten(db)
	if err != nil {
		return nil, fmt.Errorf("sonderkosten: %w", err)
	}
	return &Datenstand{Periods: periods, Eingaben: eingaben, Sonderkosten: sonderkosten, Apartments: apartments, Mietverhaeltnisse: mietverhaeltnisse, Haus: haus, Kostenpositionen: kostenpositionen, Meters: meters}, nil
}
