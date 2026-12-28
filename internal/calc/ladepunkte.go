package calc

import (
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

// WallboxOhneZuordnung is the house-wide Wallbox amount of one period that is
// assigned to no Wohnung: "getrennt", or no value of charger 2. Pure PV (0 EUR,
// kWh > 0) counts. Without such an amount Gezaehlt is false.
func WallboxOhneZuordnung(s *StromErgebnis) Ladepunktsumme {
	if s == nil || s.WallboxVerteilt || s.WallboxVerbrauchKWh() <= 0 {
		return Ladepunktsumme{}
	}
	return Ladepunktsumme{EUR: s.KostenWallbox, KWh: s.WallboxAnteilKWh, PVKWh: s.PVAnteilWallboxKWh, Gezaehlt: true}
}

// Ladepunkte is what one card shows of the Wallboxen in a year, split by
// Ladepunkt: a Wohnung's card what is assigned to it (Add), the card
// "Wallboxen" what is assigned to nobody (AddOhneZuordnung). Offen is the amount that cannot be split because
// charger 2 has no meter value, OffenMonate names those months (index 0 is
// January). Together the parts of all three cards add up to the whole
// Zwischenzähler.
type Ladepunkte struct {
	Eins, Zwei, Offen Ladepunktsumme
	OffenMonate       [12]bool

	// OhneWallbox2 is set for a viewer of Wohnung 1 who may not see Wohnung
	// 2: the months "alle zu Wohnung 1" are not split then, but summed in
	// Gemeinsam.
	OhneWallbox2 bool
	Gemeinsam    Ladepunktsumme
}

// Add counts one period's charge. Wohnung 2 is charger 2. Wohnung 1 is charger
// 1, and with "alle zu Wohnung 1" it pays both, then
// charger 2 is shown as its meter says and charger 1 is the rest.
func (l *Ladepunkte) Add(apartmentID int64, monat string, s *StromErgebnis) {
	if s == nil || !s.WallboxVerteilt {
		return
	}
	// What charger 1 does not get of the PV share went into charger 2.
	pv2 := s.PVAnteilWallboxKWh - s.Wallbox1PVKWh
	switch {
	case apartmentID == 2:
		if s.WallboxZuordnung != store.WallboxWohnung1 {
			l.Zwei.add(s.KostenWallboxW2, s.WallboxW2KWh, pv2)
		}
	case l.OhneWallbox2 && s.WallboxZuordnung == store.WallboxWohnung1:
		l.Gemeinsam.add(s.KostenWallboxW1, s.WallboxW1KWh, s.PVAnteilWallboxKWh)
	case s.WallboxZuordnung != store.WallboxWohnung1:
		l.Eins.add(s.KostenWallboxW1, s.WallboxW1KWh, s.Wallbox1PVKWh)
	case s.WallboxW2Gemessen:
		l.Zwei.add(s.Wallbox2Kosten, s.Wallbox2KWh, pv2)
		l.Eins.add(s.KostenWallboxW1-s.Wallbox2Kosten, s.WallboxW1KWh-s.Wallbox2KWh, s.Wallbox1PVKWh)
	default:
		l.addOffen(monat, s)
	}
}

// AddOhneZuordnung counts a period whose Wallbox costs went to nobody, by
// charger if charger 2 has a meter value, else in Offen.
func (l *Ladepunkte) AddOhneZuordnung(monat string, s *StromErgebnis) {
	switch {
	case !WallboxOhneZuordnung(s).Gezaehlt:
	case s.WallboxW2Gemessen:
		l.Eins.add(s.KostenWallbox-s.Wallbox2Kosten, s.WallboxAnteilKWh-s.Wallbox2KWh, s.Wallbox1PVKWh)
		l.Zwei.add(s.Wallbox2Kosten, s.Wallbox2KWh, s.PVAnteilWallboxKWh-s.Wallbox1PVKWh)
	default:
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

// Aufteilung returns the blocks to show and, for an amount that could not be
// split next to split blocks, the months without a meter value of charger 2
// (index 0 is January; nil otherwise). Without any split the one block is
// "Wallboxen".
func (l Ladepunkte) Aufteilung() (bloecke []Ladepunktblock, fehlend []int) {
	if l.Eins.Gezaehlt {
		bloecke = append(bloecke, Ladepunktblock{"Wallbox 1", l.Eins})
	}
	if l.Zwei.Gezaehlt {
		bloecke = append(bloecke, Ladepunktblock{"Wallbox 2", l.Zwei})
	}
	if l.Gemeinsam.Gezaehlt {
		bloecke = append(bloecke, Ladepunktblock{"Wallboxen", l.Gemeinsam})
	}
	switch {
	case !l.Offen.Gezaehlt:
	case len(bloecke) == 0:
		bloecke = append(bloecke, Ladepunktblock{"Wallboxen", l.Offen})
	case l.Offen.KWh+l.Offen.PVKWh > 0:
		bloecke = append(bloecke, Ladepunktblock{"Nicht aufgeteilt", l.Offen})
		for i, fehlt := range l.OffenMonate {
			if fehlt {
				fehlend = append(fehlend, i)
			}
		}
	}
	return bloecke, fehlend
}
