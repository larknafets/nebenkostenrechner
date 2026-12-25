package web

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// newZugang builds the production Zugang for a Vermieter password only (no
// Mieter login), the way the tests of the pages need it.
func newZugang(vermieter string, demoDB *sql.DB) *Zugang {
	return zugangFuer(auth{vermieter: vermieter, demoDB: demoDB})
}

// festeRolle is the test adapter of Sitzungen: every request has this role.
type festeRolle struct {
	rolle store.Rolle
	demo  bool
	sitz  bool
	// wohnung is the apartment of a Mieter login, 0 for none.
	wohnung int64
}

func (f festeRolle) Rolle(*http.Request) (store.Rolle, bool, bool) { return f.rolle, f.demo, f.sitz }

func (f festeRolle) Wohnung(*http.Request) int64 { return f.wohnung }

// zellenVon are the cell a role stands for in the tests that do not care about
// the relation: Nicht angemeldet for the Gast, "eigene Wohnung" for a Mieter.
func zellenVon(rolle store.Rolle) []store.Zelle {
	if rolle == store.RolleMieter {
		return []store.Zelle{store.ZelleEigene, store.ZelleFremde}
	}
	return []store.Zelle{store.ZelleNichtAngemeldet}
}

// matrixAus is the test adapter of Matrix: a fixed map or an injected error,
// and a count of the loads.
type matrixAus struct {
	b       store.Berechtigungen
	err     error
	geladen *int
}

func (m matrixAus) Lade(context.Context) (store.Berechtigungen, error) {
	if m.geladen != nil {
		*m.geladen++
	}
	return m.b, m.err
}

// berechtigtMit grants rechte to rolle and nothing else, for a Mieter in
// "eigene" and "fremde Wohnung" alike (a Haus-Recht in "eigene" only, as the
// matrix has it).
func berechtigtMit(rolle store.Rolle, rechte ...store.Recht) store.Berechtigungen {
	b := store.Berechtigungen{}
	for _, z := range zellenVon(rolle) {
		b[z] = map[store.Recht]bool{}
		for _, r := range rechte {
			if z == store.ZelleFremde && !store.IstWohnungsRecht(r) {
				continue
			}
			b[z][r] = true
		}
	}
	return b
}

// berechtigtInZelle grants rechte in the one cell and nothing else.
func berechtigtInZelle(zelle store.Zelle, rechte ...store.Recht) store.Berechtigungen {
	b := store.Berechtigungen{zelle: {}}
	for _, r := range rechte {
		b[zelle][r] = true
	}
	return b
}

func farFuture() time.Time { return time.Now().Add(time.Hour) }
