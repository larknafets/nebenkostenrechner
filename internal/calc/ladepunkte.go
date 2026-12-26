package calc

import (
	"strings"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Wallbox amounts per Ladepunkt (Wallbox 1, Wallbox 2) and the rest that
// cannot be assigned to one. The Dashboard shows what is returned here and
// converts no Ladepunkt itself.

// Ladepunktsumme is one line of the Wallbox amounts. Gezaehlt says that at
// least one period counted into it, also with 0.
type Ladepunktsumme struct {
	EUR, KWh, PVKWh float64
	Gezaehlt        bool
}

func (s *Ladepunktsumme) add(eur, kwh, pvKWh float64) {
	s.EUR += eur
	s.KWh += kwh
	s.PVKWh += pvKWh
	s.Gezaehlt = true
}

// WallboxGesamt is the house-wide Wallbox amount of one period, split by no
// Ladepunkt: the Zwischenzähler's costs, billed kWh and PV share. A nil
// Strom counts nowhere (Gezaehlt false).
func WallboxGesamt(s *StromErgebnis) Ladepunktsumme {
	if s == nil {
		return Ladepunktsumme{}
	}
	return Ladepunktsumme{EUR: s.KostenWallbox, KWh: s.WallboxAnteilKWh, PVKWh: s.PVAnteilWallboxKWh, Gezaehlt: true}
}

// Ladepunkte is what one Wohnung's card shows of the Wallboxen in a year,
// split by Ladepunkt. Offen is the amount that cannot be split because
// charger 2 has no meter value, OffenMonate names those months (index 0 is
// January). Together the parts of both Wohnungen add up to the house-wide
// Wallboxen.
type Ladepunkte struct {
	Eins, Zwei, Offen Ladepunktsumme
	OffenMonate       [12]bool
}

// Add counts one period's charge. Wohnung 2 is charger 2. Wohnung 1 is charger
// 1, and with the switch "Wallboxen vollständig Wohnung 1" it pays both, then
// charger 2 is shown as its meter says and charger 1 is the rest.
func (l *Ladepunkte) Add(apartmentID int64, monat string, s *StromErgebnis) {
	if s == nil || !s.WallboxVerteilt {
		return
	}
	// What charger 1 does not get of the PV share went into charger 2.
	pv2 := s.PVAnteilWallboxKWh - s.Wallbox1PVKWh
	switch {
	case apartmentID == 2:
		if !s.WallboxKomplettW1 {
			l.Zwei.add(s.KostenWallboxW2, s.WallboxW2KWh, pv2)
		}
	case !s.WallboxKomplettW1:
		l.Eins.add(s.KostenWallboxW1, s.WallboxW1KWh, s.Wallbox1PVKWh)
	case s.WallboxW2Gemessen:
		l.Zwei.add(s.Wallbox2Kosten, s.Wallbox2KWh, pv2)
		l.Eins.add(s.KostenWallboxW1-s.Wallbox2Kosten, s.WallboxW1KWh-s.Wallbox2KWh, s.Wallbox1PVKWh)
	default:
		l.addOffen(monat, s)
	}
}

// AddOhneZuordnung counts a period whose Wallbox costs went to nobody (switch
// off and no value of charger 2). The owners bear them.
func (l *Ladepunkte) AddOhneZuordnung(monat string, s *StromErgebnis) {
	if s != nil && !s.WallboxVerteilt && s.WallboxAnteilKWh+s.PVAnteilWallboxKWh > 0 {
		l.addOffen(monat, s)
	}
}

func (l *Ladepunkte) addOffen(monat string, s *StromErgebnis) {
	l.Offen.add(s.KostenWallbox, s.WallboxAnteilKWh, s.PVAnteilWallboxKWh)
	if d, err := time.Parse("2006-01-02", monat); err == nil && s.WallboxAnteilKWh+s.PVAnteilWallboxKWh > 0 {
		l.OffenMonate[d.Month()-1] = true
	}
}

// Ladepunktblock is one block of the Wallbox amounts under a name. Summe.EUR
// is not rounded.
type Ladepunktblock struct {
	Name  string
	Summe Ladepunktsumme
}

// Aufteilung returns the blocks to show and the hint for an amount that could
// not be split. Without any split the one block is "Wallboxen".
func (l Ladepunkte) Aufteilung() (bloecke []Ladepunktblock, hinweis string) {
	if l.Eins.Gezaehlt {
		bloecke = append(bloecke, Ladepunktblock{"Wallbox 1", l.Eins})
	}
	if l.Zwei.Gezaehlt {
		bloecke = append(bloecke, Ladepunktblock{"Wallbox 2", l.Zwei})
	}
	switch {
	case !l.Offen.Gezaehlt:
	case len(bloecke) == 0:
		bloecke = append(bloecke, Ladepunktblock{"Wallboxen", l.Offen})
	case l.Offen.KWh+l.Offen.PVKWh > 0:
		bloecke = append(bloecke, Ladepunktblock{"Nicht aufgeteilt", l.Offen})
		var monate []string
		for i, fehlt := range l.OffenMonate {
			if fehlt {
				monate = append(monate, store.Monatsnamen[i])
			}
		}
		hinweis = "Zählerwert Wallbox 2 fehlt: " + strings.Join(monate, ", ")
	}
	return bloecke, hinweis
}
