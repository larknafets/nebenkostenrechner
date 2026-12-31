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

// mietet gives the apartments a Mietverhaeltnis that runs from long before the
// test data: without a running one a Mieter login sees no value (#674).
func mietet(t *testing.T, db *sql.DB, wohnungen ...int64) {
	t.Helper()
	for _, id := range wohnungen {
		setStatus(t, db, id, store.StatusVermietet)
		if _, err := store.SaveMietverhaeltnis(db, store.Mietverhaeltnis{ApartmentID: id, Einzug: "2000-01-01"}); err != nil {
			t.Fatalf("Mietverhältnis Wohnung %d: %v", id, err)
		}
	}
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

// berechtigtMit grants rechte and nothing else. Only a Mieter is ever asked
// for them, the role tells the reader who the test is about.
func berechtigtMit(_ store.Rolle, rechte ...store.Recht) store.Berechtigungen {
	b := store.Berechtigungen{}
	for _, r := range rechte {
		b[r] = true
	}
	return b
}

func farFuture() time.Time { return time.Now().Add(time.Hour) }
