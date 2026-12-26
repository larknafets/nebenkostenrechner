package store

import (
	"database/sql"
	"fmt"
)

// Recht is one right the Vermieter can grant to the Nicht angemeldet and the
// logged-in Mieter:innen with checkboxes (GLOSSARY.md, decision
// "Berechtigungsmatrix"). The Vermieter always has every right, so there is
// no Vermieter column.
type Recht string

const (
	RechtWohnung1             Recht = "wohnung1"
	RechtWohnung2             Recht = "wohnung2"
	RechtWaermepumpe          Recht = "waermepumpe"
	RechtWallboxen            Recht = "wallboxen"
	RechtPVAnlage             Recht = "pv_anlage"
	RechtAblesungenAnsehen    Recht = "ablesungen_ansehen"
	RechtAblesungAnlegen      Recht = "ablesung_anlegen"
	RechtStammdatenAnsehen    Recht = "stammdaten_ansehen"
	RechtFixkostenAnsehen     Recht = "fixkosten_ansehen"
	RechtMiete                Recht = "miete"
	RechtEinmalzahlung        Recht = "einmalzahlung"
	RechtSonderkostenAnsehen  Recht = "sonderkosten_ansehen"
	RechtSonderkostenErfassen Recht = "sonderkosten_erfassen"
	// RechtSonderkostenJahreskarte shows the row Sonderkosten of the
	// Jahreskarte, for the own apartment only.
	RechtSonderkostenJahreskarte Recht = "sonderkosten_jahreskarte"
)

// Gruppe is the subheading a right stands under in the matrix on the
// Stammdaten page. Rechte lists the rights grouped, one group after the other.
type Gruppe string

const (
	GruppeDashboard Gruppe = "Dashboard"
	GruppeBetraege  Gruppe = "Beträge je Wohnung"
	GruppeSeiten    Gruppe = "Seiten"
)

// Rolle is a role of a request. Nicht angemeldet and Mieter are the roles
// whose rights are configurable; their rights live in Zellen.
type Rolle string

const (
	RolleNichtAngemeldet Rolle = "nicht_angemeldet"
	RolleMieter          Rolle = "mieter"
)

// Zelle is one column of the Berechtigungsmatrix: who asks, in which
// relation to the subject of the right.
type Zelle string

const (
	// ZelleNichtAngemeldet is the column of the Gast.
	ZelleNichtAngemeldet Zelle = "nicht_angemeldet"
	// ZelleEigene is "Angemeldet, eigene Wohnung". For a Haus-Recht it is the
	// one checkbox for every logged-in Mieter:in.
	ZelleEigene Zelle = "angemeldet_eigene"
	// ZelleFremde is "Angemeldet, fremde Wohnung". A Haus-Recht and a right with
	// NurEigene have no such cell: it is always false and never stored.
	ZelleFremde Zelle = "angemeldet_fremde"
)

// Zellen lists the columns of the matrix in display order.
var Zellen = []Zelle{ZelleNichtAngemeldet, ZelleEigene, ZelleFremde}

// RechtInfo describes one right: its label, its kind and the default per
// Zelle. A Wohnungs-Recht (Wohnung 1/2, Miete, Sonderkosten (Jahreskarte),
// Einmalzahlung) belongs to an apartment and has three cells, or two with
// NurEigene. A Haus-Recht has two (Nicht angemeldet and one for all logged in).
type RechtInfo struct {
	Recht  Recht
	Label  string
	Gruppe Gruppe
	// Wohnung is true for a Wohnungs-Recht: the cell depends on whether the
	// subject is the own or a foreign apartment.
	Wohnung bool
	// NurEigene is a Wohnungs-Recht without the cell "fremde Wohnung": a
	// Mieter:in never gets it for the other apartment, whatever is stored.
	NurEigene              bool
	DefaultNichtAngemeldet bool
	DefaultEigene          bool
	DefaultFremde          bool
}

// Rechte lists every configurable right in display order, the one place of
// the matrix.
var Rechte = []RechtInfo{
	{RechtWohnung1, "Wohnung 1 (Jahreskarte, Monatsübersicht)", GruppeDashboard, true, false, false, true, false},
	{RechtWohnung2, "Wohnung 2 (Jahreskarte, Monatsübersicht)", GruppeDashboard, true, false, true, true, false},
	{RechtWaermepumpe, "Wärmepumpe (Jahreskarte, Monatsübersicht)", GruppeDashboard, false, false, true, true, false},
	{RechtWallboxen, "Wallboxen (Jahreskarte, Monatsübersicht)", GruppeDashboard, false, false, false, false, false},
	{RechtPVAnlage, "PV-Anlage (Jahreskarte, Monatsübersicht)", GruppeDashboard, false, false, false, false, false},
	{RechtMiete, "Miete (Jahreskarte, Fixkosten-Detail)", GruppeBetraege, true, true, false, true, false},
	{RechtSonderkostenJahreskarte, "Sonderkosten (Jahreskarte)", GruppeBetraege, true, true, false, false, false},
	{RechtEinmalzahlung, "Einmalzahlung (Monatsübersicht, Fixkosten-Detail)", GruppeBetraege, true, true, false, true, false},
	{RechtAblesungenAnsehen, "Ablesungen ansehen (Liste, Detail)", GruppeSeiten, false, false, true, true, false},
	{RechtAblesungAnlegen, "Ablesungen erfassen (neu, Teilstand vervollständigen)", GruppeSeiten, false, false, true, true, false},
	{RechtFixkostenAnsehen, "Fixkosten ansehen (Liste, Detail)", GruppeSeiten, false, false, true, true, false},
	{RechtSonderkostenAnsehen, "Sonderkosten ansehen (Liste, Summen)", GruppeSeiten, false, false, false, false, false},
	{RechtSonderkostenErfassen, "Sonderkosten erfassen (neuer Eintrag)", GruppeSeiten, false, false, false, false, false},
	{RechtStammdatenAnsehen, "Stammdaten ansehen (ohne Personenbezug)", GruppeSeiten, false, false, true, true, false},
}

// IstWohnungsRecht reports whether recht is a Wohnungs-Recht.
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

// Hat reports whether the right exists in the cell: a Haus-Recht and a right
// with NurEigene have no cell "fremde Wohnung".
func (i RechtInfo) Hat(z Zelle) bool {
	return z != ZelleFremde || (i.Wohnung && !i.NurEigene)
}

// Default returns the default of the right for the cell.
func (i RechtInfo) Default(z Zelle) bool {
	switch z {
	case ZelleNichtAngemeldet:
		return i.DefaultNichtAngemeldet
	case ZelleEigene:
		return i.DefaultEigene
	case ZelleFremde:
		return i.Hat(z) && i.DefaultFremde
	}
	return false
}

// Berechtigungen holds, per cell, which rights are granted. A value from
// GetBerechtigungen or DefaultBerechtigungen is complete: every right of
// Rechte has an entry for every cell of Zellen.
type Berechtigungen map[Zelle]map[Recht]bool

// DefaultBerechtigungen returns the defaults of every right.
func DefaultBerechtigungen() Berechtigungen {
	b := make(Berechtigungen, len(Zellen))
	for _, zelle := range Zellen {
		b[zelle] = make(map[Recht]bool, len(Rechte))
		for _, info := range Rechte {
			b[zelle][info.Recht] = info.Default(zelle)
		}
	}
	return b
}

// Erlaubt reports whether the cell has the right. Unknown cells and rights
// have nothing.
func (b Berechtigungen) Erlaubt(zelle Zelle, recht Recht) bool {
	return b[zelle][recht]
}

// GetBerechtigungen reads the saved rights, filling every right that was never
// saved with its default.
func GetBerechtigungen(db *sql.DB) (Berechtigungen, error) {
	return getBerechtigungen(db)
}

func getBerechtigungen(q querier) (Berechtigungen, error) {
	b := DefaultBerechtigungen()
	rows, err := q.Query(`SELECT recht, rolle, erlaubt FROM berechtigungen`)
	if err != nil {
		return nil, fmt.Errorf("query berechtigungen: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var recht, rolle string
		var erlaubt bool
		if err := rows.Scan(&recht, &rolle, &erlaubt); err != nil {
			return nil, fmt.Errorf("scan berechtigung: %w", err)
		}
		// A saved right that no longer exists is ignored, and so are the rows
		// of the role "mieter" from before the cells (they stay for a way back
		// but are not read, #549).
		if _, ok := b[Zelle(rolle)][Recht(recht)]; ok && istZelle(Zelle(rolle), Recht(recht)) {
			b[Zelle(rolle)][Recht(recht)] = erlaubt
		}
	}
	return b, rows.Err()
}

// istZelle reports whether the right has a cell z (see RechtInfo.Hat).
func istZelle(z Zelle, recht Recht) bool {
	for _, i := range Rechte {
		if i.Recht == recht {
			return i.Hat(z)
		}
	}
	return false
}

// saveBerechtigungenTx writes every cell of every right. Keys the
// matrix does not know are not written.
func saveBerechtigungenTx(tx *sql.Tx, b Berechtigungen) error {
	for _, zelle := range Zellen {
		for _, info := range Rechte {
			if !info.Hat(zelle) {
				continue
			}
			if _, err := tx.Exec(
				`INSERT INTO berechtigungen (recht, rolle, erlaubt) VALUES (?, ?, ?)
				 ON CONFLICT(recht, rolle) DO UPDATE SET erlaubt = excluded.erlaubt`,
				string(info.Recht), string(zelle), b[zelle][info.Recht],
			); err != nil {
				return fmt.Errorf("save berechtigung %s/%s: %w", zelle, info.Recht, err)
			}
		}
	}
	return nil
}
