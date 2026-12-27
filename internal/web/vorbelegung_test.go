package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// vorbelegung_test.go covers the preassigned Abrechnungsmonat of a new
// Ablesung and Fixkosteneingabe (#604).

// TestVorbelegterMonat runs one table through the Go rule and, under Node,
// through the copy the reading form runs when the date changes.
func TestVorbelegterMonat(t *testing.T) {
	cases := []struct{ datum, letzter, want string }{
		{"2026-12-01", "", "2026-11"},
		{"2026-12-10", "", "2026-11"},
		{"2026-12-11", "", "2026-12"},
		{"2027-01-01", "", "2026-12"},
		{"2026-03-10", "", "2026-02"},
		{"2026-05-31", "", "2026-05"},
		{"2026-12-05", "2026-10", "2026-11"},
		{"2026-12-05", "2026-12", "2026-12"}, // the last reading is in the running month already
		{"2027-01-05", "2027-01", "2027-01"},
		{"2026-12-20", "2027-01", "2027-01"},
	}

	for _, c := range cases {
		datum, err := time.Parse("2006-01-02", c.datum)
		if err != nil {
			t.Fatal(err)
		}
		var letzter store.Abrechnungsmonat
		if c.letzter != "" {
			letzter = store.Abrechnungsmonat(c.letzter + "-01")
		}
		if got := string(store.VorbelegterMonat(datum, letzter)); got != c.want+"-01" {
			t.Errorf("VorbelegterMonat(%s, %q) = %s, want %s-01", c.datum, letzter, got, c.want)
		}
	}

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	args := make([][2]string, len(cases))
	for i, c := range cases {
		args[i] = [2]string{c.datum, c.letzter}
	}
	cj, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	script := vorbelegungJS + "\nconsole.log(JSON.stringify(" + string(cj) + ".map(([d, l]) => vorbelegterMonat(d, l))));\n"
	file := filepath.Join(t.TempDir(), "vorbelegung.js")
	if err := os.WriteFile(file, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node, file).Output()
	if err != nil {
		t.Fatalf("node: %v", err)
	}
	var got []string
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("output %q: %v", out, err)
	}
	for i, c := range cases {
		if got[i] != c.want {
			t.Errorf("vorbelegterMonat(%q, %q) = %q, want %q", c.datum, c.letzter, got[i], c.want)
		}
	}
}

// mitUhr sets the clock of the forms to datum for one test.
func mitUhr(t *testing.T, datum string) {
	t.Helper()
	d, err := time.Parse("2006-01-02", datum)
	if err != nil {
		t.Fatal(err)
	}
	uhr = func() time.Time { return d }
	t.Cleanup(func() { uhr = time.Now })
}

func TestWizard_MonatVorbelegung(t *testing.T) {
	for datum, want := range map[string]string{
		"2026-12-01": "2026-11",
		"2026-12-10": "2026-11",
		"2026-12-11": "2026-12",
		"2027-01-01": "2026-12",
	} {
		t.Run(datum, func(t *testing.T) {
			mitUhr(t, datum)
			body := wizardBody(t, openTestDB(t))
			if tag := inputTag(t, body, "reading_date"); !strings.Contains(tag, `value="`+datum+`"`) {
				t.Errorf("Ablesedatum: %s", tag)
			}
			if tag := inputTag(t, body, "monat"); !strings.Contains(tag, `value="`+want+`"`) {
				t.Errorf("Abrechnungsmonat, want %s: %s", want, tag)
			}
		})
	}
}

func TestWizard_MonatNieVorDerLetztenAblesung(t *testing.T) {
	db := openTestDB(t)
	in := seedPeriodInputAt("2026-12-02")
	in.Monat = "2026-12-01"
	if _, err := createPeriod(db, in); err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	mitUhr(t, "2026-12-05")

	tag := inputTag(t, wizardBody(t, db), "monat")
	for _, want := range []string{`value="2026-12"`, `data-fruehestens="2026-12"`} {
		if !strings.Contains(tag, want) {
			t.Errorf("Abrechnungsmonat ohne %s: %s", want, tag)
		}
	}
}

func TestFixkostenForm_MonatVorbelegung(t *testing.T) {
	for datum, want := range map[string]string{
		"2027-01-10": "2026-12",
		"2027-01-11": "2027-01",
	} {
		t.Run(datum, func(t *testing.T) {
			mitUhr(t, datum)
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/fixkosten/neu", nil)
			handleFixkostenForm(newZugang("", nil))(w, requestWithDB(req, openTestDB(t)))
			if tag := inputTag(t, w.Body.String(), "monat"); !strings.Contains(tag, `value="`+want+`"`) {
				t.Errorf("Monat, want %s: %s", want, tag)
			}
		})
	}
}
