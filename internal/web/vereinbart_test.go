package web

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The positions without "In der Abrechnung" stand below the divider (#641).

const trennerText = "Nicht im Mietvertrag vereinbart"

// obenUnten checks that oben stands above the divider and unten below it.
func obenUnten(t *testing.T, seite, body, oben, unten string) {
	t.Helper()
	vor, nach, ok := strings.Cut(body, trennerText)
	if !ok || strings.Contains(nach, trennerText) {
		t.Fatalf("%s: Trenner nicht genau einmal", seite)
	}
	if !strings.Contains(vor, oben) || !strings.Contains(nach, unten) || strings.Contains(nach, oben) {
		t.Errorf("%s: %q gehört über, %q unter den Trenner", seite, oben, unten)
	}
	if !strings.Contains(nach, "Diese Positionen stehen nicht in der Jahresabrechnung.") {
		t.Errorf("%s: Satz unter der Überschrift fehlt", seite)
	}
}

func TestVereinbartZuerst_ReihenfolgeJeBlock(t *testing.T) {
	kps := []store.Kostenposition{{ID: 1}, {ID: 2, Umlagefaehig: true}, {ID: 3}, {ID: 4, Umlagefaehig: true}}
	got, ab := vereinbartZuerst(kps, inAbrechnung)
	var ids []int64
	for _, kp := range got {
		ids = append(ids, kp.ID)
	}
	if ab != 2 || len(ids) != 4 || ids[0] != 2 || ids[1] != 4 || ids[2] != 1 || ids[3] != 3 {
		t.Errorf("ids = %v, ab = %d", ids, ab)
	}
}

func TestVereinbart_TrennerAufAllenSeiten(t *testing.T) {
	db := openTestDB(t)
	a := newZugang("", nil)
	id := mieteDetailEingabe(t, db, "2026-01-01", nil)
	seite := func(h http.HandlerFunc, path string) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.SetPathValue("id", strconv.FormatInt(id, 10))
		w := httptest.NewRecorder()
		h(w, requestWithDB(req, db))
		return w.Body.String()
	}
	seiten := func() map[string]string {
		stamm := seite(handleStammdatenForm(a), "/stammdaten")
		tabelle, liste, _ := strings.Cut(stamm, `id="reihenfolge"`)
		return map[string]string{
			"neu":         seite(handleFixkostenForm(a), "/fixkosten/neu"),
			"bearbeiten":  seite(handleFixkostenEditForm(a), "/fixkosten/x/bearbeiten"),
			"Ansicht":     seite(handleFixkostenDetail(a), "/fixkosten/x"),
			"Stammdaten":  tabelle,
			"Reihenfolge": liste,
		}
	}
	for name, body := range seiten() {
		// Out of the box Sonstige stands last, Wärmepumpe after Internet.
		obenUnten(t, name, body, "Wartungskosten Wärmepumpe", "Grundgebühr Internet")
	}

	// The sum of all positions is no part of the second block.
	_, nach, _ := strings.Cut(seiten()["Ansicht"], trennerText)
	if block, _, ok := strings.Cut(nach, "</tbody>"); !ok || strings.Contains(block, "Summe") {
		t.Error("Ansicht: Summe steht im Block unter dem Trenner")
	}
	if !strings.Contains(nach, "<strong>Summe aller Positionen</strong>") {
		t.Error("Ansicht: die Summe sagt nicht, dass sie alle Positionen meint")
	}

	// Without a position outside the lease there is no divider.
	if _, err := db.Exec(`UPDATE kostenpositionen SET umlagefaehig = 1`); err != nil {
		t.Fatal(err)
	}
	for name, body := range seiten() {
		if strings.Contains(body, trennerText) {
			t.Errorf("%s: Trenner ohne Position ohne Häkchen", name)
		}
		if name == "Ansicht" && !strings.Contains(body, "<strong>Summe</strong>") {
			t.Error("Ansicht: ohne Trenner heißt die Zeile Summe")
		}
	}
}

// An arrow is off at the edge of its block.
func TestVereinbart_PfeileAmBlockrand(t *testing.T) {
	db := openTestDB(t)
	w := httptest.NewRecorder()
	handleStammdatenForm(newZugang("", nil))(w, requestWithDB(httptest.NewRequest(http.MethodGet, "/stammdaten", nil), db))
	body := w.Body.String()
	for label, aus := range map[string]bool{
		"Wartungskosten Wärmepumpe nach unten": true, // last above
		"Grundgebühr Internet nach oben":       true, // first below
		"Grundgebühr Internet nach unten":      false,
		"Wartungskosten Wärmepumpe nach oben":  false,
	} {
		_, rest, ok := strings.Cut(body, `aria-label="`+label+`"`)
		tag, _, _ := strings.Cut(rest, ">")
		if !ok || strings.Contains(tag, "disabled") != aus {
			t.Errorf("%q: disabled = %v, want %v", label, !aus, aus)
		}
	}
}
