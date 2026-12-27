package web

import (
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #604: shorter Dashboard.

func demoSeedDB(t *testing.T) *sql.DB {
	t.Helper()
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	return db
}

func TestDashboard_KnoepfeUnterUeberschrift(t *testing.T) {
	body := dashboardHTML(t, demoSeedDB(t))
	kopf := between(body, "<h1>Dashboard</h1>", `class="jahr-kopf"`)
	mustContain(t, kopf, "Neue Ablesung", "Neue Fixkosteneingabe")
}

func TestDashboard_MonatsuebersichtNurLaufendesJahrOffen(t *testing.T) {
	body := dashboardHTML(t, demoSeedDB(t))

	jahre := regexp.MustCompile(`<details class="klapp verlauf-jahr"( open)?>\s*<summary class="verlauf-year-row"><span>Jahr (\d{4})`).FindAllStringSubmatch(body, -1)
	if len(jahre) < 2 {
		t.Fatalf("Jahre zum Aufklappen = %d, want mehrere", len(jahre))
	}
	for _, j := range jahre {
		if offen := j[1] != ""; offen != (j[2] == "2026") {
			t.Errorf("Jahr %s offen = %v", j[2], offen)
		}
	}
}

func TestDashboard_AnsichtAlsAuswahlfeld(t *testing.T) {
	body := dashboardHTML(t, demoSeedDB(t))
	auswahl := between(body, "data-modus-select", "</select>")
	for _, m := range []string{"verbrauch", "verbrauchswerte", "fixkosten", "kombiniert", "abschlag"} {
		mustContain(t, auswahl, `<option value="`+m+`">`)
		mustContain(t, body, `data-modus-btn="`+m+`"`)
	}
}
