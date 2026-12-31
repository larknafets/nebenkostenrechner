package web

import (
	"database/sql"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// mitStand adds the marker the correcting form would send along (#625),
// unless the test set one itself.
func mitStand(t *testing.T, db *sql.DB, art store.Eintragsart, id int64, form url.Values) url.Values {
	t.Helper()
	if form.Has("stand") {
		return form
	}
	marke, err := stand(db, art, id)
	if err != nil {
		t.Fatalf("stand: %v", err)
	}
	out := url.Values{}
	maps.Copy(out, form)
	out.Set("stand", marke)
	return out
}

// mitSeitenStand is mitStand for a test that only has the mux: the marker
// comes from the page that shows the form. No marker when the page or the
// form is not there for these cookies.
func mitSeitenStand(t *testing.T, mux *http.ServeMux, cookies []*http.Cookie, pfad string, form url.Values) url.Values {
	t.Helper()
	seitenPfad := pfad
	switch {
	case strings.HasPrefix(pfad, "/ablesungen/"), strings.HasPrefix(pfad, "/fixkosten/") && strings.HasSuffix(pfad, "/loeschen"):
		seitenPfad = strings.TrimSuffix(pfad, "/loeschen")
	case strings.HasPrefix(pfad, "/sonderkosten/"):
		seitenPfad = "/sonderkosten?jahr=alle"
	case strings.HasPrefix(pfad, "/fixkosten/"):
		seitenPfad = pfad + "/bearbeiten"
	case strings.HasPrefix(pfad, "/stammdaten/"):
		seitenPfad = "/stammdaten"
	}
	if form.Has("stand") {
		return form
	}
	_, rest, ok := strings.Cut(getMitCookies(t, mux, seitenPfad, cookies).Body.String(), `action="`+pfad+`"`)
	if !ok {
		return form
	}
	_, rest, ok = strings.Cut(rest, `name="stand" value="`)
	if !ok {
		return form
	}
	marke, _, _ := strings.Cut(rest, `"`)
	out := url.Values{}
	maps.Copy(out, form)
	out.Set("stand", marke)
	return out
}
