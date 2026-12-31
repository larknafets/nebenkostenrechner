package store

import (
	"database/sql"
	"fmt"
)

// Recht is one right the Vermieter can grant to the logged-in Mieter:innen
// with a checkbox (GLOSSARY.md, decision "Berechtigungsmatrix"). The Vermieter
// always has every right.
type Recht string

const (
	RechtWohnung1          Recht = "wohnung1"
	RechtWohnung2          Recht = "wohnung2"
	RechtWaermepumpe       Recht = "waermepumpe"
	RechtWallboxen         Recht = "wallboxen"
	RechtPVAnlage          Recht = "pv_anlage"
	RechtAblesungenAnsehen Recht = "ablesungen_ansehen"
	RechtAblesungAnlegen   Recht = "ablesung_anlegen"
	RechtFixkostenAnsehen  Recht = "fixkosten_ansehen"
	RechtMiete             Recht = "miete"
	RechtEinmalzahlung     Recht = "einmalzahlung"
	// RechtSonderkostenJahreskarte shows the row Sonderkosten of the
	// Jahreskarte.
	RechtSonderkostenJahreskarte Recht = "sonderkosten_jahreskarte"
)

// Gruppe is the subheading a right stands under in the list on the Stammdaten
// page. Rechte lists the rights grouped, one group after the other.
type Gruppe string

const (
	GruppeWohnung Gruppe = "Eigene Wohnung"
	GruppeHaus    Gruppe = "Ganzes Haus"
	GruppeSeiten  Gruppe = "Seiten"
)

// Rolle is a role of a request. Only the rights of Mieter are configurable.
type Rolle string

const (
	RolleNichtAngemeldet Rolle = "nicht_angemeldet"
	RolleMieter          Rolle = "mieter"
)

// RechtInfo describes one right: its label, its kind and its default.
type RechtInfo struct {
	Recht  Recht
	Label  string
	Gruppe Gruppe
	// Wohnung is true for a right on an apartment: a Mieter:in has it for the
	// own apartment only.
	Wohnung bool
	Default bool
}

// Rechte lists every configurable right in display order, the one place of
// the list.
var Rechte = []RechtInfo{
	{RechtWohnung1, "Wohnung 1", GruppeWohnung, true, true},
	{RechtWohnung2, "Wohnung 2", GruppeWohnung, true, true},
	{RechtMiete, "Miete", GruppeWohnung, true, true},
	{RechtEinmalzahlung, "Einmalzahlung", GruppeWohnung, true, true},
	{RechtSonderkostenJahreskarte, "Summe der Sonderkosten", GruppeWohnung, true, false},
	{RechtWaermepumpe, "Wärmepumpe", GruppeHaus, false, true},
	{RechtWallboxen, "Wallboxen", GruppeHaus, false, false},
	{RechtPVAnlage, "PV-Anlage", GruppeHaus, false, false},
	{RechtAblesungenAnsehen, "Ablesungen ansehen", GruppeSeiten, false, true},
	{RechtAblesungAnlegen, "Ablesungen erfassen", GruppeSeiten, false, true},
	{RechtFixkostenAnsehen, "Fixkosten ansehen", GruppeSeiten, false, true},
}

// IstWohnungsRecht reports whether recht is a right on an apartment.
// An unknown right is none.
func IstWohnungsRecht(recht Recht) bool {
	for _, i := range Rechte {
		if i.Recht == recht {
			return i.Wohnung
		}
	}
	return false
}

// wohnungRechte maps an apartment id to the right that shows it, next to the
// rights themselves. An apartment without an entry has no right.
var wohnungRechte = map[int64]Recht{
	1: RechtWohnung1,
	2: RechtWohnung2,
}

// WohnungRecht returns the right that lets a role see the apartment with the
// given id; ok is false for an apartment no right exists for.
func WohnungRecht(apartmentID int64) (recht Recht, ok bool) {
	recht, ok = wohnungRechte[apartmentID]
	return recht, ok
}

// zelleMieter is the value of the column rolle of the saved rights. Rows with
// another value stay from older versions and are not read (#549, #673).
const zelleMieter = "angemeldet_eigene"

// Berechtigungen holds which rights are granted. A value from
// GetBerechtigungen or DefaultBerechtigungen is complete: every right of
// Rechte has an entry.
type Berechtigungen map[Recht]bool

// DefaultBerechtigungen returns the defaults of every right.
func DefaultBerechtigungen() Berechtigungen {
	b := make(Berechtigungen, len(Rechte))
	for _, info := range Rechte {
		b[info.Recht] = info.Default
	}
	return b
}

// Erlaubt reports whether the right is granted. An unknown right is not.
func (b Berechtigungen) Erlaubt(recht Recht) bool {
	return b[recht]
}

// GetBerechtigungen reads the saved rights, filling every right that was never
// saved with its default.
func GetBerechtigungen(db *sql.DB) (Berechtigungen, error) {
	return getBerechtigungen(db)
}

func getBerechtigungen(q querier) (Berechtigungen, error) {
	b := DefaultBerechtigungen()
	rows, err := q.Query(`SELECT recht, erlaubt FROM berechtigungen WHERE rolle = ?`, zelleMieter)
	if err != nil {
		return nil, fmt.Errorf("query berechtigungen: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var recht string
		var erlaubt bool
		if err := rows.Scan(&recht, &erlaubt); err != nil {
			return nil, fmt.Errorf("scan berechtigung: %w", err)
		}
		// A saved right that no longer exists is ignored.
		if _, ok := b[Recht(recht)]; ok {
			b[Recht(recht)] = erlaubt
		}
	}
	return b, rows.Err()
}

// saveBerechtigungenTx writes every right. Keys Rechte does not know are not
// written, rows of other values of rolle stay as they are.
func saveBerechtigungenTx(tx *sql.Tx, b Berechtigungen) error {
	for _, info := range Rechte {
		if _, err := tx.Exec(
			`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES (?, ?, ?)
			 ON CONFLICT(recht, rolle) DO UPDATE SET erlaubt = excluded.erlaubt`,
			string(info.Recht), zelleMieter, b[info.Recht],
		); err != nil {
			return fmt.Errorf("save berechtigung %s: %w", info.Recht, err)
		}
	}
	return nil
}
