package web

import (
	"database/sql"
	"net/http"
	"slices"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The Fragezeichen of the Dashboard (#637), one per term and page.

var dashboardHilfen = []string{"Saldo", "Fixkosten", "Verbrauchsabhängige Kosten", "PV-Anteil"}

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
	for label, want := range map[string]string{
		"Saldo": "Guthaben oder Nachzahlung: die Nebenkostenabschläge und Einmalzahlungen seit Beginn der Erfassung minus Fixkosten und verbrauchsabhängige Kosten, bis zum neuesten oder gewählten Monat. " +
			"Die PV-Gutschrift von Wohnung 1 zählt dazu, in den Monaten mit dem Häkchen in der Fixkosteneingabe. " +
			"Monate ohne Fixkosteneingabe zählen noch nicht, nur umgelegte Sonderkosten daraus. " +
			"Die Jahresabrechnung zählt nur, was in ihr steht, und kann deshalb abweichen.",
		"Fixkosten": "Die Kostenpositionen aus den Fixkosteneingaben des Jahres bis zum gewählten Monat, samt umgelegter Sonderkosten. " +
			"Jede Position wird nach ihrer Berechnungslogik auf die beiden Wohnungen aufgeteilt, bei „Jährlich“ zählt je Monat ein Zwölftel.",
		"Verbrauchsabhängige Kosten": "Strom, Heizung/Warmwasser und Wasser mit Abwasser: aus den Zählerständen und den Preisen des jeweiligen Monats, bis zum gewählten Monat. " +
			"Zugeordnete Wallbox-Kosten gehören dazu. " +
			"Die große Zahl der Karte ist diese Summe plus Fixkosten. " +
			"Die PV-Gutschrift geht davon ab.",
		"PV-Anteil": "Verbrauch, den ein Zähler gemessen hat, der aber nicht dem Netzbezug zugeordnet wurde: Diesen Teil deckte die PV. " +
			"Er kostet nichts und zählt in keine Summe.",
	} {
		if got := hilfen(t, body, label); len(got) != 1 || got[0] != want {
			t.Errorf("Hilfe %q = %q, want %q", label, got, want)
		}
	}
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
		{"Wohnung 2", mieter(2, []store.Recht{store.RechtWohnung2}, nil), dashboardHilfen},
		{"fremde Wohnung ohne Recht", mieter(1, nil, []store.Recht{store.RechtAblesungenAnsehen}), nil},
	} {
		pruefeHilfen(t, f.fall, dashboardSeite(t, f.z, db), dashboardHilfen, f.da...)
	}

	// Without Wohnung 1 and without assigned Wallbox costs neither is named.
	nurW2 := dashboardSeite(t, mieter(2, []store.Recht{store.RechtWohnung2}, nil), db)
	for _, label := range []string{"Saldo", "Verbrauchsabhängige Kosten"} {
		for _, text := range hilfen(t, nurW2, label) {
			mustNotContain(t, text, "PV-Gutschrift")
		}
	}

	// Eigennutzung has no Saldo on its card, the view "Abschlag" of the
	// Monatsübersicht still shows one.
	setStatus(t, db, 1, store.StatusEigennutzung)
	setStatus(t, db, 2, store.StatusEigennutzung)
	pruefeHilfen(t, "Eigennutzung", dashboardSeite(t, newZugang("", nil), db), dashboardHilfen, dashboardHilfen...)
}
