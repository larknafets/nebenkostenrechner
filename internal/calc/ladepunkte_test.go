package calc

import (
	"reflect"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

func TestLadepunkte(t *testing.T) {
	// Charger 2 measured 40 of 100 kWh grid draw, 20 kWh PV share, 10 kWh of
	// charger 2's meter above the grid draw.
	gemessen := &StromErgebnis{
		WallboxVerteilt: true, WallboxW2Gemessen: true,
		KostenWallbox: 30, WallboxAnteilKWh: 100, PVAnteilWallboxKWh: 20,
		KostenWallboxW1: 18, KostenWallboxW2: 12, WallboxW1KWh: 60, WallboxW2KWh: 40,
		Wallbox2KWh: 40, Wallbox2Kosten: 12, Wallbox1PVKWh: 15,
	}

	t.Run("Wohnung 2 ist Wallbox 2, Wohnung 1 Wallbox 1", func(t *testing.T) {
		var l1, l2 Ladepunkte
		l1.Add(1, "2026-01-01", gemessen)
		l2.Add(2, "2026-01-01", gemessen)
		if got := l1.Eins; !got.Gezaehlt || got.EUR != 18 || got.KWh != 60 || got.PVKWh != 15 || l1.Zwei.Gezaehlt {
			t.Errorf("Wohnung 1 = %+v", l1)
		}
		if got := l2.Zwei; !got.Gezaehlt || got.EUR != 12 || got.KWh != 40 || got.PVKWh != 5 || l2.Eins.Gezaehlt {
			t.Errorf("Wohnung 2 = %+v", l2)
		}
	})

	t.Run("Schalter Wohnung 1 mit Zähler: Wohnung 1 zahlt beide, Wallbox 2 nach Zähler", func(t *testing.T) {
		s := *gemessen
		s.WallboxZuordnung = store.WallboxWohnung1
		s.KostenWallboxW1, s.WallboxW1KWh, s.KostenWallboxW2, s.WallboxW2KWh = 30, 100, 0, 0
		var l Ladepunkte
		l.Add(1, "2026-01-01", &s)
		if l.Zwei.EUR != 12 || l.Zwei.KWh != 40 || l.Eins.EUR != 18 || l.Eins.KWh != 60 || l.Eins.PVKWh != 15 {
			t.Errorf("Ladepunkte = %+v", l)
		}
	})

	t.Run("Schalter ohne Zählerwert Wallbox 2: Rest mit Hinweis", func(t *testing.T) {
		s := &StromErgebnis{WallboxVerteilt: true, WallboxZuordnung: store.WallboxWohnung1, KostenWallbox: 30, WallboxAnteilKWh: 100, PVAnteilWallboxKWh: 20}
		var l Ladepunkte
		l.Add(1, "2026-03-01", s)
		l.Add(1, "2026-05-01", s)
		bloecke, fehlend := l.Aufteilung()
		if len(bloecke) != 1 || bloecke[0].Name != "Wallboxen" || bloecke[0].Summe.EUR != 60 {
			t.Errorf("Blöcke = %+v", bloecke)
		}
		if len(fehlend) != 0 {
			t.Errorf("fehlend = %v, want leer ohne Aufteilung", fehlend)
		}
		l.Add(1, "2026-04-01", gemessen)
		bloecke, fehlend = l.Aufteilung()
		if len(bloecke) != 2 || bloecke[1].Name != "Nicht aufgeteilt" || !reflect.DeepEqual(fehlend, []int{2, 4}) {
			t.Errorf("Blöcke = %+v, fehlend = %v", bloecke, fehlend)
		}
	})

	t.Run("ohne Zuordnung bleibt es bei den Eigentümern", func(t *testing.T) {
		s := &StromErgebnis{KostenWallbox: 30, WallboxAnteilKWh: 100, PVAnteilWallboxKWh: 20}
		var l Ladepunkte
		l.AddOhneZuordnung("2026-01-01", s)
		l.AddOhneZuordnung("2026-02-01", &StromErgebnis{})
		if !l.Offen.Gezaehlt || l.Offen.EUR != 30 || l.Offen.KWh != 100 || l.Offen.PVKWh != 20 {
			t.Errorf("Offen = %+v", l.Offen)
		}
	})

	t.Run("ohne Zuordnung je Ladepunkt", func(t *testing.T) {
		s := &StromErgebnis{KostenWallbox: 30, WallboxAnteilKWh: 100, PVAnteilWallboxKWh: 20,
			WallboxW2Gemessen: true, Wallbox2KWh: 40, Wallbox2Kosten: 12, Wallbox1PVKWh: 15}
		var l Ladepunkte
		l.AddOhneZuordnung("2026-01-01", s)
		if l.Eins.EUR != 18 || l.Eins.KWh != 60 || l.Eins.PVKWh != 15 || l.Zwei.EUR != 12 || l.Zwei.PVKWh != 5 || l.Offen.Gezaehlt {
			t.Errorf("Eins = %+v, Zwei = %+v, Offen = %+v", l.Eins, l.Zwei, l.Offen)
		}
	})

	t.Run("Wallboxen ohne Zuordnung des ganzen Hauses", func(t *testing.T) {
		s := StromErgebnis{KostenWallbox: 30, WallboxAnteilKWh: 100, PVAnteilWallboxKWh: 20}
		got := WallboxOhneZuordnung(&s)
		if !got.Gezaehlt || got.EUR != 30 || got.KWh != 100 || got.PVKWh != 20 {
			t.Errorf("ohne Zuordnung = %+v", got)
		}
		s.WallboxVerteilt = true
		if got := WallboxOhneZuordnung(&s); got.Gezaehlt {
			t.Errorf("zugeordnet zählt: %+v", got)
		}
	})
}
