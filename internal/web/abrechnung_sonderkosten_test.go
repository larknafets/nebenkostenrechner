package web

import (
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// TestAbrechnungSeite_Sonderkosten: the line in the Kostenübersicht and the
// The Anlage Sonderkosten stands before the Zählerstände, only with umlegbar
// entries in the period (#407). Without them the page has no trace of it.
func TestAbrechnungSeite_Sonderkosten(t *testing.T) {
	db := openTestDB(t)
	if err := store.SeedDemoData(db, time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SeedDemoData: %v", err)
	}
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	_, ohne := getAbrechnung(t, mux, "?jahr=2025&wohnung=2&neu=0", nil)
	mustNotContain(t, ohne, "Nach Eintrag", "Anlage 9")

	for _, s := range []store.Sonderkosten{
		{Monat: "2025-06-01", Betreff: "Pumpe", Beschreibung: "nur intern", Art: store.ArtReparatur, Firma: "Fa. Müller", Rechnungsnummer: "R-17", Betrag: 100, Objekt: store.ObjektHaus, Umlegbar: true, Logik: store.LogikWohneinheit},
		{Monat: "2025-07-01", Betreff: "Privat", Art: store.ArtSonstiges, Betrag: 55, Objekt: store.ObjektWohnung2},
	} {
		if _, err := store.CreateSonderkosten(db, s); err != nil {
			t.Fatal(err)
		}
	}
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2&neu=0", nil)
	mustContain(t, body,
		"Nach Eintrag", "<h3>Anlage 8: Sonderkosten</h3>", `<li value="8">Sonderkosten</li>`,
		"<h3>Anlage 9: Zählerstände</h3>", `<li value="9">Zählerstände</li>`,
		"Pumpe", "Reparatur", "Fa. Müller", "R-17", "Haus", "Je Wohneinheit", `data-l="Rechnungsbetrag"`, `data-l="Anteil"`,
		"<th>Objekt</th>", `data-l="Objekt"`)
	mustNotContain(t, body, "nur intern", "Privat", "Umsetzung")
	if strings.Index(body, `id="anlage-sonderkosten"`) > strings.Index(body, `id="anlage-zaehlerstaende"`) {
		t.Error("Sonderkosten steht nicht vor den Zählerständen")
	}
	_, w1 := getAbrechnung(t, mux, "?jahr=2025&wohnung=1", nil)
	mustContain(t, w1, "Anlage 8: Sonderkosten")
}
