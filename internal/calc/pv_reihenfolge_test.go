package calc_test

import (
	"reflect"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// pv_reihenfolge_test.go covers the allocation by the PV order of the month
// (#619): grid draw goes out in the reverse PV order.

func TestStromZuteilung_PVReihenfolge(t *testing.T) {
	// Submeters: Wohnung 2 30, heat pump 50, Wallboxen 40.
	stufe := func(v store.PVVerbraucher, anteil, pv, uebrig float64) calc.StromStufe {
		verbrauch := map[store.PVVerbraucher]float64{store.PVWohnung2: 30, store.PVWaermepumpe: 50, store.PVWallboxen: 40}[v]
		return calc.StromStufe{Verbraucher: v, VerbrauchKWh: verbrauch, AnteilKWh: anteil, PVKWh: pv, UebrigKWh: uebrig}
	}
	umgekehrt := store.NeuePVReihenfolge(store.PVWohnung2, store.PVWaermepumpe, store.PVWallboxen)
	for _, c := range []struct {
		name        string
		reihenfolge store.PVReihenfolge
		netz        float64
		w1          float64
		stufen      []calc.StromStufe
	}{
		{"Standard", store.PVReihenfolgeStandard, 100, 0, []calc.StromStufe{
			stufe(store.PVWohnung2, 30, 0, 70), stufe(store.PVWaermepumpe, 50, 0, 20), stufe(store.PVWallboxen, 20, 20, 0)}},
		{"Wohnung 2 bekommt die PV zuerst", umgekehrt, 100, 0, []calc.StromStufe{
			stufe(store.PVWallboxen, 40, 0, 60), stufe(store.PVWaermepumpe, 50, 0, 10), stufe(store.PVWohnung2, 10, 20, 0)}},
		{"Netzbezug 0", umgekehrt, 0, 0, []calc.StromStufe{
			stufe(store.PVWallboxen, 0, 40, 0), stufe(store.PVWaermepumpe, 0, 50, 0), stufe(store.PVWohnung2, 0, 30, 0)}},
		{"Netzbezug größer als alle Zwischenzähler", umgekehrt, 200, 80, []calc.StromStufe{
			stufe(store.PVWallboxen, 40, 0, 160), stufe(store.PVWaermepumpe, 50, 0, 110), stufe(store.PVWohnung2, 30, 0, 80)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := calc.StromZuteilung(map[string]float64{
				"strom_gesamt": c.netz, "strom_wohnung2": 30, "strom_waermepumpe": 50, "strom_wallbox": 40,
			}, c.reihenfolge)
			if got := e.Stufen(); !reflect.DeepEqual(got, c.stufen) {
				t.Errorf("Stufen = %+v, want %+v", got, c.stufen)
			}
			if e.W1RestKWh != c.w1 {
				t.Errorf("W1RestKWh = %v, want %v", e.W1RestKWh, c.w1)
			}
		})
	}
}
