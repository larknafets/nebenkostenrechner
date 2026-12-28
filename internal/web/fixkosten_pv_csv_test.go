package web

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// fixkosten_pv_csv_test.go covers the columns of the PV order (#621).

const csvPVReihenfolge, csvPVWallbox = "pv_reihenfolge", "pv_wallbox_zuerst"

// csvMitPVSpalten builds a one-row file whose PV columns are exactly spalten.
func csvMitPVSpalten(spalten, zellen []string) string {
	var h, r []string
	row := strings.Split(fixkostenCSVRow("2026-06-01", "100"), ";")
	for i, col := range fixkostenCsvHeader {
		if col != csvPVReihenfolge && col != csvPVWallbox {
			h, r = append(h, col), append(r, row[i])
		}
	}
	return strings.Join(append(h, spalten...), ";") + "\n" + strings.Join(append(r, zellen...), ";") + "\n"
}

func TestFixkostenCSV_ImportPVReihenfolge(t *testing.T) {
	beide := []string{csvPVReihenfolge, csvPVWallbox}
	const standard = store.PVReihenfolgeStandard
	for _, c := range []struct {
		name            string
		spalten, zellen []string
		reihenfolge     store.PVReihenfolge // "" = rejected
		wallbox         store.PVWallbox
		meldung         string
	}{
		{"mit Spalten", beide, []string{"wohnung2|wallboxen|waermepumpe", "wallbox2"}, "wohnung2|wallboxen|waermepumpe", store.PVWallbox2, ""},
		{"ohne Spalten", nil, nil, standard, store.PVWallbox1, ""},
		{"leere Zellen", beide, []string{"", ""}, standard, store.PVWallbox1, ""},
		{"doppelter Verbraucher", beide, []string{"wallboxen|wallboxen|wohnung2", "wallbox1"}, "", "",
			`Zeile 2: ungültiger Wert für pv_reihenfolge: "wallboxen|wallboxen|wohnung2" (erlaubt: wallboxen, waermepumpe und wohnung2, jeder genau einmal, mit | getrennt)`},
		{"fehlender Verbraucher", beide, []string{"wallboxen|waermepumpe", ""}, "", "", `Zeile 2: ungültiger Wert für pv_reihenfolge: "wallboxen|waermepumpe"`},
		{"ungültige Wallbox", beide, []string{"", "wallbox3"}, "", "",
			`Zeile 2: ungültiger Wert für pv_wallbox_zuerst: "wallbox3" (erlaubt: wallbox1 oder wallbox2)`},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := openTestDB(t)
			w := importFixkostenCSV(t, db, csvMitPVSpalten(c.spalten, c.zellen))
			all, err := store.AllFixkostenEingabenDetails(db)
			if err != nil {
				t.Fatal(err)
			}
			if c.reihenfolge == "" {
				if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), c.meldung) || len(all) != 0 {
					t.Errorf("status %d body %q, %d Eingaben", w.Code, w.Body.String(), len(all))
				}
				return
			}
			if w.Code != http.StatusFound || len(all) != 1 || all[0].PVReihenfolge != c.reihenfolge || all[0].PVWallboxZuerst != c.wallbox {
				t.Errorf("status %d body %q, Eingaben %+v, want %q %q", w.Code, w.Body.String(), all, c.reihenfolge, c.wallbox)
			}
		})
	}
}

func TestFixkostenCSV_ExportPVReihenfolge(t *testing.T) {
	db := openTestDB(t)
	in := seedFixkostenInput("2026-06-01")
	in.PVReihenfolge, in.PVWallboxZuerst = "waermepumpe|wohnung2|wallboxen", store.PVWallbox2
	if _, err := store.CreateFixkostenEingabe(db, in); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimPrefix(exportFixkostenCSV(db), "\xEF\xBB\xBF"), "\n")
	kopf, zeile := strings.Split(strings.TrimSpace(lines[0]), ";"), strings.Split(strings.TrimSpace(lines[1]), ";")
	for spalte, want := range map[string]string{csvPVReihenfolge: "waermepumpe|wohnung2|wallboxen", csvPVWallbox: "wallbox2"} {
		if i := slices.Index(kopf, spalte); i < 0 || zeile[i] != want {
			t.Errorf("Spalte %s fehlt oder falsch, want %q:\n%v\n%v", spalte, want, kopf, zeile)
		}
	}
}
