package web

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// wallbox_zuordnung_eingabe_test.go covers the choice "Wallbox-Zuordnung" of
// the Fixkosteneingabe (#611) through the form and the CSV.

// gewaehlt returns the value of the preselected option of the Wallbox-Zuordnung.
func gewaehlt(t *testing.T, body string) string {
	t.Helper()
	i := strings.Index(body, `name="wallbox_zuordnung"`)
	if i < 0 {
		t.Fatal("keine Auswahl Wallbox-Zuordnung im Formular")
	}
	sel := body[i : i+strings.Index(body[i:], "</select>")]
	for _, z := range store.WallboxZuordnungen {
		if !strings.Contains(sel, `value="`+string(z)+`"`) || !strings.Contains(sel, ">"+z.Label()+"</option>") {
			t.Errorf("Auswahl ohne %q: %s", z, sel)
		}
	}
	for _, opt := range strings.Split(sel, "<option")[1:] {
		if strings.Contains(opt, "selected") {
			_, rest, _ := strings.Cut(opt, `value="`)
			wert, _, _ := strings.Cut(rest, `"`)
			return wert
		}
	}
	return ""
}

func TestFixkostenFormular_WallboxZuordnungVorbelegt(t *testing.T) {
	db := openTestDB(t)
	if got := gewaehlt(t, getFixkostenForm(t, db, "")); got != "je_wohnung" {
		t.Errorf("ohne Vorgänger = %q, want je_wohnung", got)
	}
	in := seedFixkostenInput("2026-05-01")
	in.WallboxZuordnung = store.WallboxGetrennt
	id, err := store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatal(err)
	}
	for name, form := range map[string]string{"neu": getFixkostenForm(t, db, ""), "korrigieren": getFixkostenForm(t, db, strconv.FormatInt(id, 10))} {
		if got := gewaehlt(t, form); got != "getrennt" {
			t.Errorf("%s = %q, want getrennt", name, got)
		}
	}
}

func TestFixkostenFormular_WallboxZuordnungSpeichern(t *testing.T) {
	for _, z := range store.WallboxZuordnungen {
		db := openTestDB(t)
		f := fixkostenForm("2026-06")
		f.Set("wallbox_zuordnung", string(z))
		if w := postFixkosten(t, db, f); w.Code != http.StatusFound {
			t.Fatalf("%s: status %d (%s)", z, w.Code, w.Body.String())
		}
		all, err := store.AllFixkostenEingabenDetails(db)
		if err != nil || len(all) != 1 || all[0].WallboxZuordnung != z {
			t.Errorf("%s: gespeichert %+v, %v", z, all, err)
		}
	}
	for _, bad := range []string{"", "x"} {
		db := openTestDB(t)
		f := fixkostenForm("2026-06")
		f.Set("wallbox_zuordnung", bad)
		w := postFixkosten(t, db, f)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Zuordnung der Wallbox-Kosten") {
			t.Errorf("%q: status %d (%s), want 400", bad, w.Code, w.Body.String())
		}
		if all, _ := store.AllFixkostenEingaben(db); len(all) != 0 {
			t.Errorf("%q: trotzdem gespeichert", bad)
		}
	}
}

func TestFixkostenCSV_WallboxZuordnung(t *testing.T) {
	const neu, alt = "wallbox_zuordnung", "wallbox_komplett_wohnung1"
	// csvMit builds a one-row file whose Wallbox columns are exactly spalten.
	csvMit := func(spalten, zellen []string) string {
		header := append([]string(nil), fixkostenCsvHeader...)
		row := strings.Split(fixkostenCSVRow("2026-06-01", "100"), ";")
		var h, r []string
		for i, col := range header {
			if col != neu {
				h, r = append(h, col), append(r, row[i])
			}
		}
		return strings.Join(append(h, spalten...), ";") + "\n" + strings.Join(append(r, zellen...), ";") + "\n"
	}
	for _, c := range []struct {
		name            string
		spalten, zellen []string
		want            store.WallboxZuordnung // "" = rejected
		meldung         string
	}{
		{"neue Spalte", []string{neu}, []string{"getrennt"}, store.WallboxGetrennt, ""},
		{"neue Spalte, wohnung1", []string{neu}, []string{"wohnung1"}, store.WallboxWohnung1, ""},
		{"alte Spalte an", []string{alt}, []string{"1"}, store.WallboxWohnung1, ""},
		{"alte Spalte aus", []string{alt}, []string{"0"}, store.WallboxJeWohnung, ""},
		{"beide, die neue gilt", []string{alt, neu}, []string{"1", "getrennt"}, store.WallboxGetrennt, ""},
		{"beide, neue leer", []string{alt, neu}, []string{"1", ""}, store.WallboxJeWohnung, ""},
		{"ohne beide", nil, nil, store.WallboxJeWohnung, ""},
		{"leere Zelle", []string{neu}, []string{""}, store.WallboxJeWohnung, ""},
		{"ungültig", []string{neu}, []string{"x"}, "", `Zeile 2: ungültiger Wert für wallbox_zuordnung: "x" (erlaubt: wohnung1, je_wohnung oder getrennt)`},
		{"ungültig alt", []string{alt}, []string{"2"}, "", `Zeile 2: ungültiger Wert für wallbox_komplett_wohnung1: "2" (erlaubt: 0 oder 1)`},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := openTestDB(t)
			w := importFixkostenCSV(t, db, csvMit(c.spalten, c.zellen))
			all, err := store.AllFixkostenEingabenDetails(db)
			if err != nil {
				t.Fatal(err)
			}
			if c.want == "" {
				if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), c.meldung) || len(all) != 0 {
					t.Errorf("status %d body %q, %d Eingaben", w.Code, w.Body.String(), len(all))
				}
				return
			}
			if w.Code != http.StatusFound || len(all) != 1 || all[0].WallboxZuordnung != c.want {
				t.Errorf("status %d body %q, Eingaben %+v, want %q", w.Code, w.Body.String(), all, c.want)
			}
		})
	}

	t.Run("Export wieder einlesen", func(t *testing.T) {
		db := openTestDB(t)
		for i, z := range store.WallboxZuordnungen {
			in := seedFixkostenInput("2026-0" + strconv.Itoa(i+1) + "-01")
			in.WallboxZuordnung = z
			if _, err := store.CreateFixkostenEingabe(db, in); err != nil {
				t.Fatal(err)
			}
		}
		ex := httptest.NewRecorder()
		handleExportFixkostenCSV()(ex, requestWithDB(httptest.NewRequest(http.MethodGet, "/fixkosten/export.csv", nil), db))
		kopf, _, _ := strings.Cut(ex.Body.String(), "\n")
		if !strings.Contains(kopf, ";"+neu+";") || strings.Contains(kopf, alt) {
			t.Errorf("Kopfzeile: %s", kopf)
		}
		ziel := openTestDB(t)
		if w := importFixkostenCSV(t, ziel, strings.TrimPrefix(ex.Body.String(), "\xEF\xBB\xBF")); w.Code != http.StatusFound {
			t.Fatalf("Import: status %d (%s)", w.Code, w.Body.String())
		}
		all, err := store.AllFixkostenEingabenDetails(ziel)
		if err != nil || len(all) != 3 {
			t.Fatalf("Eingaben %d, %v", len(all), err)
		}
		for i, z := range store.WallboxZuordnungen {
			if all[i].WallboxZuordnung != z {
				t.Errorf("Monat %s = %q, want %q", all[i].Monat, all[i].WallboxZuordnung, z)
			}
		}
	})
}

// With "alle zu Wohnung 1" the meter of Wallbox 2 does not decide the costs,
// but the card of Wohnung 1 splits by it: the form must not call it unused.
func TestFixkostenFormular_HinweisAlleZuWohnung1(t *testing.T) {
	db := openTestDB(t)
	mustContain(t, getFixkostenForm(t, db, ""),
		"Alle zu Wohnung 1: Wohnung 1 zahlt beide Wallboxen, die Einzelzähler ändern daran nichts.")

	w2 := 15.0
	wallboxAblesungen(t, db, nil, &w2, true)
	wallboxMonat(t, db, 2, nil, store.WallboxWohnung1)
	w, _ := ansichtFuer(t, db, vermieterZugriff).Wohnung(1)
	if want := "Zählerwert Wallbox 2 fehlt: Dezember"; w.Card.WallboxHinweis != want {
		t.Errorf("Hinweis der Karte = %q, want %q", w.Card.WallboxHinweis, want)
	}
}
