package steuer

import (
	"sort"
	"time"

	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// ReparaturZeile is one Sonderkosten entry that is not umlegbar: one row of
// the block "Reparaturen und Instandhaltung". Betrag is the invoice amount,
// Anteil the deductible part of it (0 to 1), Abziehbar the rounded result.
type ReparaturZeile struct {
	// Zahlungsdatum is "bezahlt am" as dd.mm.yyyy, else the Abrechnungsmonat
	// as "Monat Jahr".
	Zahlungsdatum string
	Art, Betreff  string
	Betrag        float64
	Anteil        float64
	Abziehbar     float64
}

// Prozent is Anteil as percent for the display.
func (z ReparaturZeile) Prozent() float64 { return z.Anteil * 100 }

// ReparaturBlock is the block "Reparaturen und Instandhaltung"; Summe adds
// the rounded Abziehbar of the rows.
type ReparaturBlock struct {
	Titel  string
	Zeilen []ReparaturZeile
	Summe  float64
}

// GrundSonderkostenNichtAbziehbar is the Grund of a Sonderkosten entry set to
// "nicht abziehbar" (entries of a Mieter:in are stored so).
const GrundSonderkostenNichtAbziehbar = "Sonderkosten: für die Steuer nicht abziehbar"

// nichtAbziehbar reports whether an entry is left out of the deduction:
// set to "nicht abziehbar", or "nach Objekt" for a Wohnung that is no
// Mietwohnung of the year.
func nichtAbziehbar(s store.Sonderkosten, mieten map[int64]bool) bool {
	switch s.Steuer {
	case store.SonderkostenSteuerNichtAbziehbar:
		return true
	case store.SonderkostenSteuerObjekt:
		switch s.Objekt {
		case store.ObjektWohnung1:
			return !mieten[1]
		case store.ObjektWohnung2:
			return !mieten[2]
		}
	}
	return false
}

// sonderkostenAnteil is the deductible share (0 to 1) of an entry that is
// not nichtAbziehbar: "nur Mietwohnung" all of it, "nach Objekt" all of it
// for a Wohnung (which is a Mietwohnung then), else the Anteil of the
// Mietwohnungen of the year (also "ganzes Haus").
func sonderkostenAnteil(s store.Sonderkosten, u *Uebersicht) float64 {
	switch s.Steuer {
	case store.SonderkostenSteuerMietwohnung:
		return 1
	case store.SonderkostenSteuerHaus:
		return u.Kopf.Anteil
	}
	if s.Objekt == store.ObjektWohnung1 || s.Objekt == store.ObjektWohnung2 {
		return 1
	}
	return u.Kopf.Anteil
}

// sonderkosten fills Reparaturen, the umlegbare rows of Umgelegt and the
// "nicht abziehbar" entries of NichtBeruecksichtigt from the entries of the
// year (by Steuerjahr). It runs before Umgelegt.addiere.
func (u *Uebersicht) sonderkosten(d abr.BerechnungsDaten) {
	mieten := map[int64]bool{}
	for _, a := range u.Mietwohnungen {
		mieten[a.ID] = true
	}
	var eintraege []store.Sonderkosten
	for _, s := range d.Sonderkosten {
		if y, ok := Steuerjahr(s); ok && y == u.Jahr {
			eintraege = append(eintraege, s)
		}
	}
	datum := func(s store.Sonderkosten) string {
		if s.BezahltAm != "" {
			return s.BezahltAm
		}
		return s.Monat
	}
	sort.SliceStable(eintraege, func(i, j int) bool { return datum(eintraege[i]) < datum(eintraege[j]) })

	u.Reparaturen.Titel = "Reparaturen und Instandhaltung"
	for _, s := range eintraege {
		if nichtAbziehbar(s, mieten) {
			u.NichtBeruecksichtigt = append(u.NichtBeruecksichtigt, NichtBeruecksichtigt{
				Bezeichnung: artLabel(s.Art) + ": " + s.Betreff, Grund: GrundSonderkostenNichtAbziehbar, Betrag: calc.Round2(s.Betrag)})
			continue
		}
		anteil := sonderkostenAnteil(s, u)
		abziehbar := calc.Round2(s.Betrag * anteil)
		if s.Umlegbar {
			if abziehbar != 0 {
				u.Umgelegt.Anteilig = append(u.Umgelegt.Anteilig, AnteiligeZeile{
					Bezeichnung: artLabel(s.Art) + ": " + s.Betreff, Gesamt: calc.Round2(s.Betrag), Betrag: abziehbar, Anteil: anteil})
			}
			continue
		}
		z := ReparaturZeile{Zahlungsdatum: zahlungsdatum(s), Art: artLabel(s.Art), Betreff: s.Betreff,
			Betrag: calc.Round2(s.Betrag), Anteil: anteil, Abziehbar: abziehbar}
		u.Reparaturen.Zeilen = append(u.Reparaturen.Zeilen, z)
		u.Reparaturen.Summe = calc.Round2(u.Reparaturen.Summe + abziehbar)
	}
}

func artLabel(art string) string {
	for _, a := range store.SonderkostenArten {
		if a.Wert == art {
			return a.Label
		}
	}
	return art
}

func zahlungsdatum(s store.Sonderkosten) string {
	if t, err := time.Parse("2006-01-02", s.BezahltAm); err == nil {
		return t.Format("02.01.2006")
	}
	return store.MonatLabel(s.Monat)
}
