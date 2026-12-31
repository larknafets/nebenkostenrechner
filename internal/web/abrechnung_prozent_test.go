package web

import (
	"database/sql"
	"net/http"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// prozentDB is a Teiljahr (Oct to Dec 2026) whose Anteile are awkward
// percentages. Wohnung 2 owns 90.53 % of the Wohnfläche and 9.45 % of the
// Flurstück. Position 3 (Deichbeitrag) goes fully to Wohnung 2 with a month
// of 0.92667: the house total is 2.78, the share rounded per month 2.79.
// Position 2 (Gebäudeversicherung) is split: QM in Oct/Nov, Flurstück in Dec.
func prozentDB(t *testing.T) *sql.DB {
	t.Helper()
	db := openTestDB(t)
	abrechnungStammdaten(t, db, true)
	saveStammdaten(t, db, func(s *store.StammdatenSave) {
		s.Apartments = map[int64]store.StammdatenInput{
			1: {QM: 9.47, FlurstueckGroesse: 90.55},
			2: {QM: 90.53, FlurstueckGroesse: 9.45},
		}
	})
	legeAblesungAn(t, db, 0, "2026-09-15", "2026-09-01")
	legeAblesungAn(t, db, 1, "2026-10-28", "2026-10-01")
	legeAblesungAn(t, db, 2, "2026-11-28", "2026-11-01")
	legeAblesungAn(t, db, 3, "2026-12-28", "2026-12-01")
	for i, monat := range []string{"2026-10-01", "2026-11-01", "2026-12-01"} {
		geteilt := wert(store.LogikQM, store.TypJaehrlich, 1200)
		if i == 2 {
			geteilt = wert(store.LogikFlurstueck, store.TypJaehrlich, 1200)
		}
		in := store.FixkostenInput{
			Monat: monat, Personen: map[int64]float64{1: 2, 2: 1},
			Werte: map[int64]store.FixkostenPositionWert{
				2: geteilt,
				3: wert(store.LogikWohnung2, store.TypJaehrlich, 11.12),
			},
			Abschlag:   map[int64]float64{1: 200, 2: 100},
			Strompreis: store.Float64(0.22), FrischwasserPreis: store.Float64(1.46),
			AbwasserPreis: store.Float64(4.87), EinspeisungPreis: store.Float64(0.08),
		}
		if _, err := store.CreateFixkostenEingabe(db, in); err != nil {
			t.Fatalf("CreateFixkostenEingabe %s: %v", monat, err)
		}
	}
	return db
}

// The Anteil column shows whole percent: 100.36 % reads "100 %", the split
// lines 90.53 % and 9.45 % read "91 %" and "9 %".
func TestAbrechnungSeite_ProzentGanzzahlig(t *testing.T) {
	db := prozentDB(t)
	status, body := getAbrechnung(t, vermieterMux(t, db, openTestDB(t), "", ""), "?jahr=2026&wohnung=2", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	mustContain(t, body, "2,78&nbsp;€", "2,79&nbsp;€", `data-l="Anteil">100&nbsp;%</td>`, `data-l="Anteil">91&nbsp;%</td>`, `data-l="Anteil">9&nbsp;%</td>`)
	mustNotContain(t, body, "100,4&nbsp;%", "90,5&nbsp;%", "9,4&nbsp;%", "9,5&nbsp;%")
}
