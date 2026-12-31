package web

import (
	"github.com/larknafets/nebenkostenrechner/internal/store"
	"strings"
	"testing"
)

// Tests for #290: pin the restricted Dashboard. Without a login there is none
// any more (#671): the Mieter of Wohnung 2 without the right Miete sees what
// the anonymous view showed. Wohnung 1, Wallboxen, PV-Anlage and
// Mieteinnahmen stay out.

// mieterOhneMiete is the Mieter of Wohnung 2 with the default rights, the
// right Miete taken away.
func mieterOhneMiete() *Zugang {
	b := store.DefaultBerechtigungen()
	b[store.ZelleEigene][store.RechtMiete] = false
	return NewZugang(festeRolle{rolle: store.RolleMieter, wohnung: 2, sitz: true}, matrixAus{b: b})
}

func eingeschraenktesDashboardSetup(t *testing.T) (mieter, vermieter string) {
	t.Helper()
	db := openTestDB(t)
	wallboxPVAblesungen(t, db, true)
	wallboxMonat(t, db, 2, nil, store.WallboxGetrennt)
	mieteEingabe(t, db, "2026-11-01", map[int64]float64{1: 300, 2: 712.34})

	mieter = dashboardHTMLMitAuth(t, db, mieterOhneMiete())
	vermieter = dashboardHTMLMitAuth(t, db, vermieterZugang())
	return mieter, vermieter
}

func TestDashboard_MieterNurEigeneWohnung(t *testing.T) {
	mieter, _ := eingeschraenktesDashboardSetup(t)

	if !strings.Contains(mieter, "<strong>Wohnung 2</strong>") {
		t.Fatal("Wohnung 2 fehlt für die Mieter:in")
	}
	if !strings.Contains(mieter, "<strong>Wärmepumpe</strong>") {
		t.Error("Wärmepumpe fehlt für die Mieter:in")
	}
	// The Wärmepumpe has a tab and a Monatsverlauf panel, too (#305).
	for _, s := range []string{`<option value="waermepumpe">Wärmepumpe</option>`, `<div class="wohnung-panel" data-wohnung="waermepumpe">`} {
		if !strings.Contains(mieter, s) {
			t.Errorf("%q fehlt für die Mieter:in", s)
		}
	}
	// The bare text "Wohnung 1" also occurs in the static Fixkosten legend,
	// so the check targets the card and the tab of Wohnung 1.
	for _, s := range []string{
		"<strong>Wohnung 1</strong>", `data-wohnung="1"`, `<option value="1">`,
		"Wallboxen", "PV-Anlage", labelMiete, "712,34",
	} {
		if strings.Contains(mieter, s) {
			t.Errorf("%q im HTML der Mieter:in", s)
		}
	}
}

func TestDashboard_EingeloggtZeigtAlles(t *testing.T) {
	_, voll := eingeschraenktesDashboardSetup(t)

	for _, s := range []string{
		"<strong>Wohnung 1</strong>", "<strong>Wohnung 2</strong>",
		`data-wohnung="1"`, `<option value="1">Wohnung 1</option>`,
		"<strong>Wallboxen</strong>", "<strong>Wärmepumpe</strong>", "<strong>PV-Anlage</strong>",
		`<option value="waermepumpe">Wärmepumpe</option>`, `data-wohnung="waermepumpe"`,
		labelMiete, "712,34",
	} {
		if !strings.Contains(voll, s) {
			t.Errorf("%q fehlt im HTML mit Login", s)
		}
	}
}
