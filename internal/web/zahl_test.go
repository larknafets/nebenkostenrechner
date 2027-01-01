package web

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

func TestParseZahlDE(t *testing.T) {
	cases := []struct {
		Raw           string
		PunktDezimal  bool
		want          float64
		wantNichtZahl bool
	}{
		{Raw: "25,33", want: 25.33},
		{Raw: "0", want: 0},
		{Raw: " 116,23 ", want: 116.23},
		{Raw: "2.345,43", want: 2345.43},
		{Raw: "20.678,984", PunktDezimal: true, want: 20678.984},
		{Raw: "1.234.567", PunktDezimal: true, want: 1234567},
		{Raw: ",5", want: 0.5},
		{Raw: "-1.000", want: -1000},
		// A single point: readings and prices.
		{Raw: "84.250", PunktDezimal: true, want: 84.25},
		{Raw: "1.234", PunktDezimal: true, want: 1.234},
		{Raw: "0.0786", PunktDezimal: true, want: 0.0786},
		// A single point: amounts and areas.
		{Raw: "1.436", want: 1436},
		{Raw: "1.000", want: 1000},
		{Raw: "-12.345", want: -12345},
		{Raw: "12.50", want: 12.5},
		{Raw: "0.500", want: 0.5},
		{Raw: "1234.567", PunktDezimal: true, want: 1234.567},
		// No numbers.
		{Raw: "", wantNichtZahl: true},
		{Raw: ".", wantNichtZahl: true},
		{Raw: ",", wantNichtZahl: true},
		{Raw: "abc", wantNichtZahl: true},
		{Raw: "NaN", wantNichtZahl: true},
		{Raw: "Inf", wantNichtZahl: true},
		{Raw: "1e5", wantNichtZahl: true},
		{Raw: "20,678.984", wantNichtZahl: true},
		{Raw: "1.23,4", wantNichtZahl: true},
		{Raw: "1.23.4", wantNichtZahl: true},
		{Raw: "1,2,3", wantNichtZahl: true},
		{Raw: "1234.567", wantNichtZahl: true},
		{Raw: strings.Repeat("9", 400), wantNichtZahl: true},
		{Raw: "012.500", PunktDezimal: true, want: 12.5},
	}
	for _, c := range cases {
		got, err := parseZahlDE(c.Raw, c.PunktDezimal)
		switch {
		case c.wantNichtZahl:
			if err == nil {
				t.Errorf("parseZahlDE(%q, %v): want error, got %v", c.Raw, c.PunktDezimal, got)
			}
		case err != nil || got != c.want:
			t.Errorf("parseZahlDE(%q, %v) = %v, %v, want %v", c.Raw, c.PunktDezimal, got, err, c.want)
		}
	}

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	cj, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	// JSON has no NaN, it comes back as null.
	script := zahlJS + "\nconsole.log(JSON.stringify(" + string(cj) + ".map(c => leseZahl(c.Raw, c.PunktDezimal))));\n"
	file := filepath.Join(t.TempDir(), "zahl.js")
	if err := os.WriteFile(file, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node, file).Output()
	if err != nil {
		t.Fatalf("node: %v", err)
	}
	var got []*float64
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("output %q: %v", out, err)
	}
	for i, c := range cases {
		switch {
		case c.wantNichtZahl:
			if got[i] != nil {
				t.Errorf("leseZahl(%q, %v) = %v, want NaN", c.Raw, c.PunktDezimal, *got[i])
			}
		case got[i] == nil || math.Abs(*got[i]-c.want) > 1e-9:
			t.Errorf("leseZahl(%q, %v) = %v, want %v", c.Raw, c.PunktDezimal, got[i], c.want)
		}
	}
}

// The forms take German numbers (#698).
func TestFormulare_DeutscheZahlen(t *testing.T) {
	t.Run("Ablesung", func(t *testing.T) {
		db := openTestDB(t)
		w := httptest.NewRecorder()
		form := teilFormular(map[string]string{"strom_gesamt": "20.678,984", "strom_einspeisung": "84.250"})
		handleCreateAblesung(vermieterZugang())(w, requestWithDB(formRequest(t, form), db))
		if w.Code != http.StatusFound {
			t.Fatalf("status = %d (body: %s)", w.Code, w.Body.String())
		}
		all, err := store.AllPeriodDetails(db)
		if err != nil || len(all) != 1 {
			t.Fatalf("Ablesungen = %d, err %v", len(all), err)
		}
		if got := all[0].Readings; got["strom_gesamt"] != 20678.984 || got["strom_einspeisung"] != 84.25 {
			t.Errorf("Readings = %v", got)
		}
	})
	t.Run("Betrag", func(t *testing.T) {
		for wert, want := range map[string]float64{"12.50": 12.5, "1.436": 1436} {
			db := openTestDB(t)
			if w := postFixkostenForm(t, db, "/fixkosten", einmalzahlungForm("2027-01", wert), ""); w.Code != http.StatusFound {
				t.Fatalf("%s: status %d (%s)", wert, w.Code, w.Body.String())
			}
			if got := gespeicherteEinmalzahlung(t, db); got[2] != want {
				t.Errorf("%s: Einmalzahlung = %v, want %v", wert, got[2], want)
			}
		}
	})
}

// Prefilled values carry a comma, so an unchanged save keeps them (#698).
func TestFixkostenFormular_WertVorbelegtMitKomma(t *testing.T) {
	db := openTestDB(t)
	in := seedFixkostenInput("2026-08-01")
	kp := store.KostenpositionDefaults[0]
	in.Werte[kp.ID] = store.FixkostenPositionWert{Logik: kp.Logik, Typ: kp.Typ, Wert: 1.234}
	id, err := store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	name := "wert_" + strconv.FormatInt(kp.ID, 10)
	if tag := inputTag(t, getFixkostenForm(t, db, strconv.FormatInt(id, 10)), name); !strings.Contains(tag, `value="1,234"`) {
		t.Errorf("%s: %s", name, tag)
	}

	form := fixkostenForm("2026-08")
	form.Set(name, "1,234")
	sid := strconv.FormatInt(id, 10)
	if w := postFixkostenForm(t, db, "/fixkosten/"+sid, form, sid); w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	got, err := store.GetFixkostenEingabeDetails(db, id)
	if err != nil {
		t.Fatalf("Details: %v", err)
	}
	if w := got.Werte[kp.ID].Wert; w != 1.234 {
		t.Errorf("gespeichert %v, want 1.234", w)
	}
}
