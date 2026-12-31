package web

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// newZugang builds the production Zugang for a Vermieter password only (no
// Mieter login), the way the tests of the pages need it.
func newZugang(vermieter string, demoDB *sql.DB) *Zugang {
	return zugangFuer(auth{vermieter: vermieter, demoDB: demoDB})
}

// helferKennwort is the Vermieter password of vermieterMux, told apart from
// the one a test sets itself.
const helferKennwort = "helfer-kennwort"

func eigenesKennwort() bool {
	k := os.Getenv("VERMIETER_PASSWORD")
	return k != "" && k != helferKennwort
}

// vermieterMux is NewMux with a Vermieter password, logged in: a request
// that brings no cookie of its own carries the session of the Vermieter. A
// test with a password of its own logs its viewers in itself and must not use
// it: its visitor would become the Vermieter.
func vermieterMux(t *testing.T, db, demoDB *sql.DB, version, buildDate string) *http.ServeMux {
	t.Helper()
	if eigenesKennwort() {
		t.Fatal("vermieterMux: the test has set a VERMIETER_PASSWORD of its own")
	}
	t.Setenv("VERMIETER_PASSWORD", helferKennwort)
	mux := NewMux(db, demoDB, version, buildDate)
	sitzung := loginCookies(t, mux, "vermieter", helferKennwort)
	angemeldet := http.NewServeMux()
	angemeldet.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") == "" {
			r = r.Clone(r.Context())
			attachCookies(r, sitzung)
		}
		mux.ServeHTTP(w, r)
	})
	return angemeldet
}

// vermieterZugang is the Zugang of a logged-in Vermieter:in, for the tests
// that call a handler directly.
func vermieterZugang() *Zugang {
	return NewZugang(festeRolle{rolle: RolleVermieter, sitz: true}, storeMatrix{})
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
// "eigene" and "fremde Wohnung" alike (a Haus-Recht, Miete and Einmalzahlung
// in "eigene" only, as the matrix has it).
func berechtigtMit(rolle store.Rolle, rechte ...store.Recht) store.Berechtigungen {
	b := store.Berechtigungen{}
	for _, z := range zellenVon(rolle) {
		b[z] = map[store.Recht]bool{}
		for _, r := range rechte {
			if z == store.ZelleFremde && !hatFremde(r) {
				continue
			}
			b[z][r] = true
		}
	}
	return b
}

func hatFremde(recht store.Recht) bool {
	for _, i := range store.Rechte {
		if i.Recht == recht {
			return i.Hat(store.ZelleFremde)
		}
	}
	return false
}

func farFuture() time.Time { return time.Now().Add(time.Hour) }
