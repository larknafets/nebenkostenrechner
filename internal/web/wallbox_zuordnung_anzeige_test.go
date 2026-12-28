package web

import (
	"database/sql"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// wallbox_zuordnung_anzeige_test.go: Fixkosten detail, Ablesung detail and the
// wizard name the Wallbox-Zuordnung of the month, only with the right
// "Wallboxen" (#612).

// anzeigeDB stores one Ablesung in November 2026 whose Fixkosteneingabe has the
// Zuordnung z and returns the ids of both.
func anzeigeDB(t *testing.T, z store.WallboxZuordnung) (db *sql.DB, ablesungID, eingabeID int64) {
	t.Helper()
	db = openTestDB(t)
	ablesungID, err := store.CreatePeriod(db, seedPeriodInputAt("2026-11-01"))
	if err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	in := fixkostenMitPreisen("2026-11-01")
	in.WallboxZuordnung = z
	eingabeID, err = store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatalf("CreateFixkostenEingabe: %v", err)
	}
	return db, ablesungID, eingabeID
}

// anzeigeZugang is a Mieter of Wohnung 1 who sees both apartments, with or
// without the right "Wallboxen".
func anzeigeZugang(wallboxen bool) *Zugang {
	rechte := []store.Recht{store.RechtWohnung1, store.RechtAblesungAnlegen}
	if wallboxen {
		rechte = append(rechte, store.RechtWallboxen)
	}
	return zugangBeziehung(store.RolleMieter, 1, rechte, []store.Recht{store.RechtWohnung2})
}

func TestFixkostenDetail_WallboxZuordnung(t *testing.T) {
	for _, z := range store.WallboxZuordnungen {
		db, _, id := anzeigeDB(t, z)
		pfad := strconv.FormatInt(id, 10)
		body := ablesungGet(t, anzeigeZugang(true), db, "/fixkosten/"+pfad, pfad, handleFixkostenDetail)
		if want := "<td>Wallbox-Zuordnung</td><td>" + z.Label() + "</td>"; !strings.Contains(body, want) {
			t.Errorf("%s: Detail ohne %q", z, want)
		}
		if strings.Contains(body, "vollständig Wohnung 1") {
			t.Errorf("%s: Detail nennt noch das Häkchen", z)
		}
		ohne := ablesungGet(t, anzeigeZugang(false), db, "/fixkosten/"+pfad, pfad, handleFixkostenDetail)
		if strings.Contains(ohne, "Wallbox-Zuordnung") || strings.Contains(ohne, z.Label()) {
			t.Errorf("%s: Zuordnung ohne Recht Wallboxen sichtbar", z)
		}
	}
}
