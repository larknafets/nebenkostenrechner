package web

import (
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// pv_reihenfolge_test.go covers the PV order of the month (#619): form,
// detail view and the cascade of the Ablesung detail view.

var pvUmgekehrt = store.NeuePVReihenfolge(store.PVWohnung2, store.PVWaermepumpe, store.PVWallboxen)

// pvPlaetze returns the preselected value of each of the three places.
func pvPlaetze(t *testing.T, body string) (out []string) {
	t.Helper()
	if !strings.Contains(body, "Wer bekommt den PV-Strom zuerst?") {
		t.Fatal("keine Frage nach der PV-Reihenfolge im Formular")
	}
	for _, name := range []string{"pv_platz_1", "pv_platz_2", "pv_platz_3"} {
		i := strings.Index(body, `name="`+name+`"`)
		if i < 0 {
			t.Fatalf("keine Auswahl %s", name)
		}
		sel := body[i : i+strings.Index(body[i:], "</select>")]
		for _, v := range store.PVVerbraucherAlle {
			if !strings.Contains(sel, `value="`+string(v)+`"`) || !strings.Contains(sel, ">"+v.Label()+"</option>") {
				t.Errorf("%s ohne %q: %s", name, v, sel)
			}
		}
		if m := regexp.MustCompile(`value="(\w+)"\s+selected`).FindStringSubmatch(sel); m != nil {
			out = append(out, m[1])
		}
	}
	return out
}

func TestFixkostenFormular_PVReihenfolgeVorbelegt(t *testing.T) {
	db := openTestDB(t)
	body := getFixkostenForm(t, db, "")
	if got, want := pvPlaetze(t, body), []string{"wallboxen", "waermepumpe", "wohnung2"}; !slices.Equal(got, want) {
		t.Errorf("ohne Vorgänger = %v, want %v", got, want)
	}
	if !strings.Contains(body, "Wohnung 1 steht fest ganz oben") {
		t.Error("Formular sagt nicht, dass Wohnung 1 fest ganz oben steht")
	}
	in := seedFixkostenInput("2026-05-01")
	in.PVReihenfolge = pvUmgekehrt
	id, err := store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatal(err)
	}
	for name, form := range map[string]string{"neu": getFixkostenForm(t, db, ""), "korrigieren": getFixkostenForm(t, db, strconv.FormatInt(id, 10))} {
		if got, want := pvPlaetze(t, form), []string{"wohnung2", "waermepumpe", "wallboxen"}; !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
}

func TestFixkostenFormular_PVReihenfolgeSpeichern(t *testing.T) {
	db := openTestDB(t)
	f := fixkostenForm("2026-06")
	f.Set("pv_platz_1", "wohnung2")
	f.Set("pv_platz_3", "wallboxen")
	if w := postFixkosten(t, db, f); w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	all, err := store.AllFixkostenEingabenDetails(db)
	if err != nil || len(all) != 1 || all[0].PVReihenfolge != pvUmgekehrt {
		t.Fatalf("gespeichert %+v, %v", all, err)
	}

	for name, wert := range map[string]string{"fehlt": "", "doppelt": "wallboxen", "unbekannt": "wohnung1"} {
		db := openTestDB(t)
		f := fixkostenForm("2026-06")
		f.Set("pv_platz_2", wert)
		w := postFixkosten(t, db, f)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "PV-Reihenfolge") {
			t.Errorf("%s: status %d (%s), want 400", name, w.Code, w.Body.String())
		}
		if all, _ := store.AllFixkostenEingaben(db); len(all) != 0 {
			t.Errorf("%s: trotzdem gespeichert", name)
		}
	}
}

func TestFixkostenDetail_PVReihenfolge(t *testing.T) {
	db := openTestDB(t)
	mietet(t, db, 1)
	in := fixkostenMitPreisen("2026-11-01")
	in.PVReihenfolge = pvUmgekehrt
	id, err := store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatal(err)
	}
	pfad := strconv.FormatInt(id, 10)
	for _, wallboxen := range []bool{true, false} {
		body := ablesungGet(t, anzeigeZugang(wallboxen), db, "/fixkosten/"+pfad, pfad, handleFixkostenDetail)
		if want := "<td>PV-Reihenfolge</td><td>Wohnung 1, Wohnung 2, Wärmepumpe, Wallboxen</td>"; !strings.Contains(body, want) {
			t.Errorf("Recht Wallboxen %v: Detail ohne %q", wallboxen, want)
		}
	}
}

// kaskadeStufen returns the first cell of every row of the cascade.
func kaskadeStufen(body string) (out []string) {
	i := strings.Index(body, `class="letzte kaskade"`)
	if i < 0 {
		return nil
	}
	tabelle := body[i : i+strings.Index(body[i:], "</table>")]
	for _, m := range regexp.MustCompile(`<tr role="row"><td role="cell">([^<]*)</td>`).FindAllStringSubmatch(tabelle, -1) {
		out = append(out, m[1])
	}
	return out
}

func TestAblesungDetail_KaskadeFolgtDerPVReihenfolge(t *testing.T) {
	const vorlaeufig = "Vorläufig: Für diesen Monat fehlt die Fixkosteneingabe"
	db := openTestDB(t)
	var id int64
	for i, datum := range []string{"2026-10-01", "2026-11-01"} {
		in := seedPeriodInputAt(datum)
		in.Readings["strom_gesamt"] = float64(100 * i)
		var err error
		if id, err = store.CreatePeriod(db, in); err != nil {
			t.Fatal(err)
		}
	}
	// The cascade needs both apartments, so the Vermieter.
	zugang := vermieterZugang()

	body := detailBodyMit(t, zugang, db, id, "")
	want := []string{"Netzbezug Gesamt", "1. Wohnung 2", "2. Wärmepumpe", "3. Wallboxen", "4. Wohnung 1 (Rest)"}
	if got := kaskadeStufen(body); !slices.Equal(got, want) {
		t.Errorf("ohne Fixkosten: %v, want %v", got, want)
	}
	if !strings.Contains(body, vorlaeufig) {
		t.Error("ohne Fixkosten: Kaskade nicht als vorläufig gekennzeichnet")
	}

	in := fixkostenMitPreisen("2026-11-01")
	in.PVReihenfolge = pvUmgekehrt
	if _, err := store.CreateFixkostenEingabe(db, in); err != nil {
		t.Fatal(err)
	}
	body = detailBodyMit(t, zugang, db, id, "")
	want = []string{"Netzbezug Gesamt", "1. Wallboxen", "2. Wärmepumpe", "3. Wohnung 2", "4. Wohnung 1 (Rest)"}
	if got := kaskadeStufen(body); !slices.Equal(got, want) {
		t.Errorf("mit Reihenfolge: %v, want %v", got, want)
	}
	if strings.Contains(body, vorlaeufig) {
		t.Error("mit Fixkosten: Kaskade als vorläufig gekennzeichnet")
	}
}

// With a falling meter the rest of Wohnung 1 depends on the order, the rest
// row follows the one of the month.
func TestWohnung1RestZeile_PVReihenfolge(t *testing.T) {
	cur, vor := map[string]float64{}, map[string]float64{}
	for _, key := range store.MeterKeys {
		cur[key], vor[key] = 100, 100
	}
	cur["strom_gesamt"], cur["strom_wohnung2"], cur["strom_waermepumpe"] = 110, 95, 120
	if z := wohnung1RestZeile(store.MeterKeyWallboxWohnung2, "kWh", cur, vor, store.PVReihenfolgeStandard); z != nil {
		t.Errorf("Standard: Rest-Zeile %+v, want keine", z)
	}
	if z := wohnung1RestZeile(store.MeterKeyWallboxWohnung2, "kWh", cur, vor, pvUmgekehrt); z == nil {
		t.Error("umgekehrt: keine Rest-Zeile")
	}
}

// pvWallboxZuerst returns the preselected box of the choice inside the
// Wallboxen (#620).
func pvWallboxZuerst(t *testing.T, body string) string {
	t.Helper()
	i := strings.Index(body, `name="pv_wallbox_zuerst"`)
	if i < 0 || !strings.Contains(body, "Welche Wallbox zuerst?") {
		t.Fatal("keine Auswahl für die Wallboxen")
	}
	sel := body[i : i+strings.Index(body[i:], "</select>")]
	for _, want := range []string{`value="wallbox1"`, ">Wallbox 1</option>", `value="wallbox2"`, ">Wallbox 2</option>"} {
		if !strings.Contains(sel, want) {
			t.Errorf("Auswahl ohne %q: %s", want, sel)
		}
	}
	m := regexp.MustCompile(`value="(\w+)"\s+selected`).FindStringSubmatch(sel)
	if m == nil {
		return ""
	}
	return m[1]
}

func TestFixkostenFormular_WallboxZuerstVorbelegt(t *testing.T) {
	db := openTestDB(t)
	if got := pvWallboxZuerst(t, getFixkostenForm(t, db, "")); got != "wallbox1" {
		t.Errorf("ohne Vorgänger = %q, want wallbox1", got)
	}
	f := fixkostenForm("2026-05")
	f.Set("pv_wallbox_zuerst", "wallbox2")
	if w := postFixkosten(t, db, f); w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	all, err := store.AllFixkostenEingabenDetails(db)
	if err != nil || len(all) != 1 || all[0].PVWallboxZuerst != store.PVWallbox2 {
		t.Fatalf("gespeichert %+v, %v", all, err)
	}
	for name, id := range map[string]string{"neu": "", "korrigieren": strconv.FormatInt(all[0].ID, 10)} {
		if got := pvWallboxZuerst(t, getFixkostenForm(t, db, id)); got != "wallbox2" {
			t.Errorf("%s = %q, want wallbox2", name, got)
		}
	}
}

func TestFixkostenFormular_WallboxZuerstAbgelehnt(t *testing.T) {
	for name, wert := range map[string]string{"fehlt": "", "unbekannt": "wallbox3"} {
		db := openTestDB(t)
		f := fixkostenForm("2026-06")
		f.Set("pv_wallbox_zuerst", wert)
		w := postFixkosten(t, db, f)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Welche Wallbox zuerst?") {
			t.Errorf("%s: status %d (%s), want 400", name, w.Code, w.Body.String())
		}
		if all, _ := store.AllFixkostenEingaben(db); len(all) != 0 {
			t.Errorf("%s: trotzdem gespeichert", name)
		}
	}
}

// The choice is shown to the same viewers as the other settings.
func TestFixkostenDetail_WallboxZuerst(t *testing.T) {
	db := openTestDB(t)
	mietet(t, db, 1)
	in := fixkostenMitPreisen("2026-11-01")
	in.PVWallboxZuerst = store.PVWallbox2
	id, err := store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatal(err)
	}
	pfad := strconv.FormatInt(id, 10)
	for _, wallboxen := range []bool{true, false} {
		body := ablesungGet(t, anzeigeZugang(wallboxen), db, "/fixkosten/"+pfad, pfad, handleFixkostenDetail)
		if want := "<td>Wallbox zuerst</td><td>Wallbox 2</td>"; !strings.Contains(body, want) {
			t.Errorf("Recht Wallboxen %v: Detail ohne %q", wallboxen, want)
		}
	}
}
