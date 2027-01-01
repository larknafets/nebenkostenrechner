package store

import (
	"database/sql"
	"fmt"
	"sort"
	"time"
)

type Apartment struct {
	ID                int64
	Name              string
	QM                float64
	FlurstueckGroesse float64
	// MieterName/MieterAnschrift name the tenant (or resident) and their
	// delivery address (Issue #164): for a rented apartment those of its
	// current Mietverhaeltnis, in Eigennutzung the residents of the
	// Stammdaten. Personal data: shown and edited only for logged-in users.
	MieterName      string
	MieterAnschrift string
	// Status is StatusVermietet or StatusEigennutzung. It steers how the
	// Jahresabrechnung is presented, which Stammdaten are required and which
	// items count there and on the Dashboard (#653), never how a cost is
	// calculated.
	Status string
	// MieterSeit is the Einzug ("YYYY-MM-01") of the current Mietverhaeltnis
	// of a rented apartment, or "" for "since the start of the recording".
	// Personal data like MieterName.
	MieterSeit string
}

// Einzug is the Abrechnungsmonat from which a rented apartment counts, on the
// Dashboard as in the Abrechnung (#653); "" = from the start of recording.
func (a Apartment) Einzug() string {
	if a.Vermietet() {
		return a.MieterSeit
	}
	return ""
}

// Wohnungsstatus values for apartments.status (Issue #164).
const (
	StatusVermietet    = "vermietet"
	StatusEigennutzung = "eigennutzung"
)

// Vermietet reports whether the apartment is rented out. Callers use it
// instead of comparing Status; "not Vermietet" means Eigennutzung.
func (a Apartment) Vermietet() bool {
	return a.Status == StatusVermietet
}

// AlsVermietet is a copy of a that counts as rented, whatever its
// Wohnungsstatus today: for a Mietverhaeltnis or the rented months of a year.
func (a Apartment) AlsVermietet() Apartment {
	a.Status = StatusVermietet
	return a
}

// validStatus reports whether s is a known Wohnungsstatus.
func validStatus(s string) bool {
	return s == StatusVermietet || s == StatusEigennutzung
}

// Apartments returns the 2 apartments ordered by id.
func Apartments(db *sql.DB) ([]Apartment, error) {
	return apartments(db)
}

// apartments is Apartments against a *sql.DB or a *sql.Tx.
func apartments(q querier) ([]Apartment, error) {
	// Read first: a transaction has one connection, so one open result at a time.
	mietverhaeltnisse, err := mietverhaeltnisse(q)
	if err != nil {
		return nil, err
	}
	return apartmentsMit(q, mietverhaeltnisse)
}

// apartmentsMit is apartments with the tenancies already read.
func apartmentsMit(q querier, mietverhaeltnisse []Mietverhaeltnis) ([]Apartment, error) {
	monat := heutigerMonat()
	rows, err := q.Query(`SELECT id, name, qm, flurstueck_groesse, mieter_name, mieter_anschrift, status FROM apartments ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query apartments: %w", err)
	}
	defer rows.Close()

	var out []Apartment
	for rows.Next() {
		var a Apartment
		if err := rows.Scan(&a.ID, &a.Name, &a.QM, &a.FlurstueckGroesse, &a.MieterName, &a.MieterAnschrift, &a.Status); err != nil {
			return nil, fmt.Errorf("scan apartment: %w", err)
		}
		if a.Vermietet() {
			m := aktuellesMietverhaeltnis(mietverhaeltnisse, a.ID, monat)
			a.MieterName, a.MieterAnschrift, a.MieterSeit = m.Name, m.Anschrift, m.Einzug
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// StammdatenInput is one apartment's Wohnungsgröße/Flurstücksgröße, as
// edited on the /stammdaten page (Issue #61) - unlike Personen/prices, these
// aren't part of a monthly Ablesung anymore: current values only, no
// history, no per-period freezing.
type StammdatenInput struct {
	QM                float64
	FlurstueckGroesse float64
}

func updateApartmentsTx(tx *sql.Tx, in map[int64]StammdatenInput) error {
	for apartmentID, s := range in {
		if _, err := tx.Exec(
			`UPDATE apartments SET qm = ?, flurstueck_groesse = ? WHERE id = ?`,
			s.QM, s.FlurstueckGroesse, apartmentID,
		); err != nil {
			return fmt.Errorf("update stammdaten for apartment %d: %w", apartmentID, err)
		}
	}
	return nil
}

// Haus is the house-wide Stammdaten (the single row of the haus table).
type Haus struct {
	// StromWeiterberechnen says whether the electricity consumption of
	// Wohnung 2 is passed on in the Jahresabrechnung (Issue #163). Not a
	// Betriebskostenart, only passed on by agreement.
	StromWeiterberechnen bool

	// HeizungWaermeGewichtung is the share of the heat pump electricity cost
	// split by heat consumption, the rest by Wohnungsgröße (Issue #162):
	// one of HeizungGewichtungOptions. The contract fixes it for the whole
	// year, so it is a single Stammdaten value, not chosen per Ablesung.
	HeizungWaermeGewichtung float64

	// VermieterName/VermieterAnschrift/ObjektAnschrift/IBAN fill the head
	// and the payment note of the Jahresabrechnung (Issue #164). Personal
	// data: shown and edited only for logged-in users. IBAN is optional;
	// Kontoinhaber is the account holder shown with it, empty = Vermieter.
	VermieterName      string
	VermieterAnschrift string
	ObjektAnschrift    string
	IBAN               string
	Kontoinhaber       string
	// Telefon and Email stand under the Anschreiben, both optional.
	Telefon string
	Email   string
}

// GetHaus returns the house-wide Stammdaten.
func GetHaus(db *sql.DB) (Haus, error) {
	var h Haus
	if err := db.QueryRow(
		`SELECT strom_weiterberechnen, heizung_waerme_gewichtung, vermieter_name, vermieter_anschrift, objekt_anschrift, iban, kontoinhaber, telefon, email FROM haus WHERE id = 1`,
	).Scan(&h.StromWeiterberechnen, &h.HeizungWaermeGewichtung, &h.VermieterName, &h.VermieterAnschrift, &h.ObjektAnschrift, &h.IBAN, &h.Kontoinhaber, &h.Telefon, &h.Email); err != nil {
		return Haus{}, fmt.Errorf("query haus: %w", err)
	}
	return h, nil
}

// HeizungGewichtungOptions are the only allowed heating-split weightings
// (70/30, 60/40, 50/50 by heat consumption / Wohnungsgröße), the lowest
// being the 50 % floor the HeizkostenV names for the consumption share.
var HeizungGewichtungOptions = []float64{0.7, 0.6, 0.5}

// ValidHeizungGewichtung reports whether v is one of HeizungGewichtungOptions.
func ValidHeizungGewichtung(v float64) bool {
	for _, o := range HeizungGewichtungOptions {
		if v == o {
			return true
		}
	}
	return false
}

// StammdatenFlags are the Stammdaten switches the Jahresabrechnung reads
// (Issue #163): which Kostenpositionen are umlagefähig and whether the
// electricity consumption of Wohnung 2 is passed on. Current values, no
// history - a change takes effect for every month and year.
type StammdatenFlags struct {
	// Umlagefaehig maps a kostenposition id to its flag. Only the given
	// positions are touched.
	Umlagefaehig map[int64]bool
	// Steuer maps a kostenposition id to its Steuerauswahl (#593). Only the
	// given positions are touched: a form without the column leaves them.
	Steuer               map[int64]string
	StromWeiterberechnen bool
}

func updateFlagsTx(tx *sql.Tx, in StammdatenFlags) error {
	for kostenpositionID, umlagefaehig := range in.Umlagefaehig {
		if _, err := tx.Exec(
			`UPDATE kostenpositionen SET umlagefaehig = ? WHERE id = ?`,
			boolToInt(umlagefaehig), kostenpositionID,
		); err != nil {
			return fmt.Errorf("update umlagefaehig for kostenposition %d: %w", kostenpositionID, err)
		}
	}
	for kostenpositionID, steuer := range in.Steuer {
		if _, err := tx.Exec(`UPDATE kostenpositionen SET steuer = ? WHERE id = ?`, steuer, kostenpositionID); err != nil {
			return fmt.Errorf("update steuer for kostenposition %d: %w", kostenpositionID, err)
		}
	}
	if _, err := tx.Exec(`UPDATE haus SET strom_weiterberechnen = ? WHERE id = 1`, boolToInt(in.StromWeiterberechnen)); err != nil {
		return fmt.Errorf("update strom weiterberechnen: %w", err)
	}
	return nil
}

// WohnungDetails is one apartment's residents (in Eigennutzung) and
// Wohnungsstatus as edited on /stammdaten (Issue #164).
type WohnungDetails struct {
	MieterName      string
	MieterAnschrift string
	Status          string
}

// HausDetails is the house's Vermieter/Objekt/IBAN data as edited on
// /stammdaten (Issue #164).
type HausDetails struct {
	VermieterName      string
	VermieterAnschrift string
	ObjektAnschrift    string
	IBAN               string
	Kontoinhaber       string
	Telefon            string
	Email              string
}

// StammdatenSave is everything one /stammdaten form submission writes.
type StammdatenSave struct {
	Apartments map[int64]StammdatenInput
	Flags      StammdatenFlags
	// HeizungWaermeGewichtung must be one of HeizungGewichtungOptions.
	HeizungWaermeGewichtung float64
	// Wohnungen maps an apartment id to its details. Only the given
	// apartments are touched.
	Wohnungen map[int64]WohnungDetails
	Haus      HausDetails
	// Berechtigungen are the rights of the Mieter; nil leaves them untouched.
	Berechtigungen Berechtigungen
	// Reihenfolge are the ids of all Kostenpositionen in the new display
	// order; nil leaves it.
	Reihenfolge []int64
}

// InvalidStatusError is returned by SaveStammdaten for a Wohnungsstatus that
// is neither vermietet nor eigennutzung.
type InvalidStatusError struct {
	ApartmentID int64
	Status      string
}

func (e *InvalidStatusError) Error() string {
	return fmt.Sprintf("invalid status %q for apartment %d", e.Status, e.ApartmentID)
}

// MietverhaeltnisLaeuftError is returned by SaveStammdaten for switching an
// apartment to Eigennutzung while a Mietverhaeltnis runs.
type MietverhaeltnisLaeuftError struct {
	ApartmentID int64
}

func (e *MietverhaeltnisLaeuftError) Error() string {
	return fmt.Sprintf("mietverhaeltnis of apartment %d is running", e.ApartmentID)
}

// InvalidHeizungGewichtungError is returned by SaveStammdaten for a
// Heizungs-Gewichtung outside HeizungGewichtungOptions.
type InvalidHeizungGewichtungError struct {
	Gewichtung float64
}

func (e *InvalidHeizungGewichtungError) Error() string {
	return fmt.Sprintf("invalid Heizungs-Gewichtung %v", e.Gewichtung)
}

// validate checks every rule of a /stammdaten submission before anything is
// written, the one place for them: the Wohnungsstatus per apartment (in id
// order), then the Heizungs-Gewichtung. A violation is one of
// the Invalid...Error types, so a caller can answer with 400 instead of 500.
func (in StammdatenSave) validate() error {
	ids := make([]int64, 0, len(in.Wohnungen))
	for id := range in.Wohnungen {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		w := in.Wohnungen[id]
		if !validStatus(w.Status) {
			return &InvalidStatusError{ApartmentID: id, Status: w.Status}
		}
	}
	if !ValidHeizungGewichtung(in.HeizungWaermeGewichtung) {
		return &InvalidHeizungGewichtungError{Gewichtung: in.HeizungWaermeGewichtung}
	}
	return nil
}

// validDatum reports whether s is a real date written "YYYY-MM-DD".
func validDatum(s string) bool {
	t, err := time.Parse("2006-01-02", s)
	return err == nil && len(s) == 10 && t.Format("2006-01-02") == s
}

// validAbrechnungsmonat reports whether s is an Abrechnungsmonat ("YYYY-MM-01").
func validAbrechnungsmonat(s string) bool {
	t, err := time.Parse("2006-01-02", s)
	return err == nil && t.Day() == 1 && len(s) == 10
}

// pruefeEigennutzungTx refuses to switch a rented apartment to Eigennutzung
// while a Mietverhaeltnis runs. It checks the change only, so another save of
// the form stays possible.
func pruefeEigennutzungTx(tx *sql.Tx, wohnungen map[int64]WohnungDetails) error {
	bisher, err := apartments(tx)
	if err != nil {
		return err
	}
	alle, err := mietverhaeltnisse(tx)
	if err != nil {
		return err
	}
	for _, a := range bisher {
		if w, ok := wohnungen[a.ID]; !ok || w.Status != StatusEigennutzung || !a.Vermietet() {
			continue
		}
		if _, laeuft := MietverhaeltnisIm(alle, a.ID, heutigerMonat()); laeuft {
			return &MietverhaeltnisLaeuftError{ApartmentID: a.ID}
		}
	}
	return nil
}

// SaveStammdaten writes one /stammdaten form submission in a single
// transaction, so a failing write never leaves the form half saved. Invalid
// input is refused before anything is written (see validate).
func SaveStammdaten(db *sql.DB, in StammdatenSave) error {
	if err := in.validate(); err != nil {
		return err
	}
	return inTx(db, func(tx *sql.Tx) error {
		if err := pruefeEigennutzungTx(tx, in.Wohnungen); err != nil {
			return err
		}
		if err := updateApartmentsTx(tx, in.Apartments); err != nil {
			return err
		}
		if in.Reihenfolge != nil {
			if err := sortiereKostenpositionenTx(tx, in.Reihenfolge); err != nil {
				return err
			}
		}
		if err := updateFlagsTx(tx, in.Flags); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE haus SET heizung_waerme_gewichtung = ? WHERE id = 1`, in.HeizungWaermeGewichtung); err != nil {
			return fmt.Errorf("update heizung_waerme_gewichtung: %w", err)
		}
		for apartmentID, w := range in.Wohnungen {
			query, args := `UPDATE apartments SET status = ? WHERE id = ?`, []any{w.Status, apartmentID}
			// The names of a rented apartment are those of its Mietverhaeltnisse.
			if w.Status == StatusEigennutzung {
				query = `UPDATE apartments SET mieter_name = ?, mieter_anschrift = ?, status = ? WHERE id = ?`
				args = []any{w.MieterName, w.MieterAnschrift, w.Status, apartmentID}
			}
			if _, err := tx.Exec(query, args...); err != nil {
				return fmt.Errorf("update details for apartment %d: %w", apartmentID, err)
			}
		}
		if _, err := tx.Exec(
			`UPDATE haus SET vermieter_name = ?, vermieter_anschrift = ?, objekt_anschrift = ?, iban = ?, kontoinhaber = ?, telefon = ?, email = ? WHERE id = 1`,
			in.Haus.VermieterName, in.Haus.VermieterAnschrift, in.Haus.ObjektAnschrift, in.Haus.IBAN, in.Haus.Kontoinhaber, in.Haus.Telefon, in.Haus.Email,
		); err != nil {
			return fmt.Errorf("update haus details: %w", err)
		}
		if in.Berechtigungen != nil {
			return saveBerechtigungenTx(tx, in.Berechtigungen)
		}
		return nil
	})
}
