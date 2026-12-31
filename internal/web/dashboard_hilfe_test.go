package web

import (
	"database/sql"
	"net/http"
	"slices"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Fragezeichen of the Dashboard (#637), at the number on each card.

var dashboardHilfen = []string{"Summe Wohnung 1", "Saldo Wohnung 1", "Summe Wohnung 2", "Saldo Wohnung 2", "PV-Anteil"}

func dashboardSeite(t *testing.T, z *Zugang, db *sql.DB) string {
	t.Helper()
	return ablesungGet(t, z, db, "/dashboard", "", func(z *Zugang) http.HandlerFunc { return handleDashboard("", "", z) })
}

func pruefeHilfen(t *testing.T, fall, body string, alle []string, da ...string) {
	t.Helper()
	for _, label := range alle {
		want := 0
		if slices.Contains(da, label) {
			want = 1
		}
		if got := hilfen(t, body, label); len(got) != want {
			t.Errorf("%s: %d Hilfen %q, want %d", fall, len(got), label, want)
		}
	}
}

func TestDashboard_Hilfen(t *testing.T) {
	db := demoDB(t)
	body := dashboardSeite(t, newZugang("", nil), db)
	const (
		fix = "Fixkosten (lila): die Kostenpositionen mit \"In der Abrechnung\" aus den Fixkosteneingaben des Jahres bis zum gewählten Monat. Bei Vermietung mit Mietverhältnissen zählen nur die Monate des Mietverhältnisses zum gewählten Monat. " +
			"Jede Position wird nach ihrer Berechnungslogik auf die beiden Wohnungen aufgeteilt. " +
			"Dazu Strom (orange, bei Vermietung nur, wenn er weiterberechnet wird), Heizung und Warmwasser (rot) und Wasser mit Abwasser (blau): aus den Zählerständen und den Preisen des jeweiligen Monats. " +
			"Zugeordnete Wallbox-Kosten gehören dazu. "
		pv    = "PV-Anteil (grüne kWh): gemessener Verbrauch, der nicht dem Netzbezug zugeordnet wurde. Diesen Teil deckte die PV, er kostet nichts."
		saldo = "Nebenkostenabschläge und Einmalzahlungen minus Kosten, seit Beginn der Erfassung bis zum neuesten oder gewählten Monat. Jedes Mietverhältnis beginnt mit seinem ersten Monat bei 0 und endet mit seinem letzten. Ein Leerstand hat keinen Saldo. "
		rest  = "Abschlag und Verbrauch eines Monats zählen erst mit dessen Fixkosteneingabe. " +
			"Es zählen dieselben Posten wie in der Jahresabrechnung."
	)
	for label, want := range map[string]string{
		"Summe Wohnung 1": fix + "Die PV-Gutschrift (grün) geht davon ab. " + pv,
		"Summe Wohnung 2": fix + pv,
		"Saldo Wohnung 1": saldo + "Die PV-Gutschrift von Wohnung 1 zählt dazu, in den Monaten mit dem Häkchen in der Fixkosteneingabe. " + rest,
		"Saldo Wohnung 2": saldo + rest,
	} {
		if got := hilfen(t, body, label); len(got) != 1 || got[0] != want {
			t.Errorf("Hilfe %q = %q, want %q", label, got, want)
		}
	}
	// With apartment cards their sum explains the PV-Anteil, not the house cards.
	pruefeHilfen(t, "alles sichtbar", body, []string{"PV-Anteil"})
}

// The help stands where its number stands.
func TestDashboard_HilfeNurZurSichtbarenZahl(t *testing.T) {
	db := demoDB(t)
	gast := func(rechte ...store.Recht) *Zugang {
		return zugangBeziehung(store.RolleNichtAngemeldet, 0, rechte, nil)
	}
	mieter := func(wohnung int64, eigene, fremde []store.Recht) *Zugang {
		return zugangBeziehung(store.RolleMieter, wohnung, eigene, fremde)
	}
	for _, f := range []struct {
		fall string
		z    *Zugang
		da   []string
	}{
		{"nicht angemeldet ohne Rechte", gast(), nil},
		{"nur Wärmepumpe", gast(store.RechtWaermepumpe), []string{"PV-Anteil"}},
		{"nur PV-Anlage", gast(store.RechtPVAnlage), nil},
		{"Wohnung 2", mieter(2, []store.Recht{store.RechtWohnung2}, nil), []string{"Summe Wohnung 2", "Saldo Wohnung 2"}},
		{"fremde Wohnung ohne Recht", mieter(1, nil, []store.Recht{store.RechtAblesungenAnsehen}), nil},
	} {
		pruefeHilfen(t, f.fall, dashboardSeite(t, f.z, db), dashboardHilfen, f.da...)
	}

	// Eigennutzung has no Saldo on its card, the view "Abschlag" of the
	// Monatsübersicht still shows one and carries the help.
	setStatus(t, db, 1, store.StatusEigennutzung)
	setStatus(t, db, 2, store.StatusEigennutzung)
	pruefeHilfen(t, "Eigennutzung", dashboardSeite(t, newZugang("", nil), db), dashboardHilfen,
		"Summe Wohnung 1", "Saldo Wohnung 1", "Summe Wohnung 2", "Saldo Wohnung 2")
}
