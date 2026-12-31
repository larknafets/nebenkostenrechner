package web

import (
	"net/http"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The right "Wohnung anzeigen" is gone (#680): a Mieter with a running
// Mietverhaeltnis sees the own apartment whatever an older version saved, and
// nothing of the other one.
func TestMieter_SiehtEigeneWohnungOhneRecht(t *testing.T) {
	for wohnung, k := range map[int64]struct{ rolle, kennwort string }{
		1: {"mieter_wohnung1", "mieter1"},
		2: {"mieter_wohnung2", "mieter2"},
	} {
		t.Run(k.rolle, func(t *testing.T) {
			t.Setenv("MIETER_WOHNUNG1_PASSWORD", "mieter1")
			t.Setenv("MIETER_WOHNUNG2_PASSWORD", "mieter2")
			db := openTestDB(t)
			offeneMonateSetup(t, db)
			mietet(t, db, wohnung)
			for _, recht := range []string{"wohnung1", "wohnung2"} {
				if _, err := db.Exec(`INSERT OR REPLACE INTO berechtigungen (recht, rolle, erlaubt) VALUES (?, 'angemeldet_eigene', 0)`, recht); err != nil {
					t.Fatal(err)
				}
			}
			mux := NewMux(db, openTestDB(t), "", "")
			cookies := loginCookies(t, mux, k.rolle, k.kennwort)
			eigene, andere := "1", "2"
			if wohnung == 2 {
				eigene, andere = andere, eigene
			}

			for pfad, feld := range map[string]string{"/dashboard": `<strong>Wohnung %</strong>`, "/ablesungen/neu": `name="waerme_wohnung%"`} {
				w := getMitCookies(t, mux, pfad, cookies)
				if w.Code != http.StatusOK {
					t.Fatalf("GET %s: status %d", pfad, w.Code)
				}
				mustContain(t, w.Body.String(), strings.ReplaceAll(feld, "%", eigene))
				mustNotContain(t, w.Body.String(), strings.ReplaceAll(feld, "%", andere))
			}
		})
	}
}

const keinMietverhaeltnis = "Für deine Wohnung ist kein laufendes Mietverhältnis eingetragen."

// Without a running Mietverhaeltnis the Mieter reads why there is nothing, with
// and without the right to record readings.
func TestMieter_OhneLaufendesMietverhaeltnisDerSatz(t *testing.T) {
	for _, erfassen := range []bool{true, false} {
		db := openTestDB(t)
		offeneMonateSetup(t, db)
		rechte := []store.Recht{store.RechtFixkostenAnsehen}
		if erfassen {
			rechte = append(rechte, store.RechtAblesungAnlegen)
		}
		body := dashboardHTMLMitAuth(t, db, zugangBeziehung(1, rechte))
		mustContain(t, body, "<h1>Dashboard</h1>", keinMietverhaeltnis)
		mustNotContain(t, body, "<strong>Wohnung", "Jahressummen", "noch nichts freigegeben")
		if got := strings.Contains(body, ">Neue Ablesung</a>"); got != erfassen {
			t.Errorf("Knopf Neue Ablesung = %v, want %v", got, erfassen)
		}
	}
}
