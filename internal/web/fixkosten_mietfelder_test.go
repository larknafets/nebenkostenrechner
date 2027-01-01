package web

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// fixkosten_mietfelder_test.go covers the fields Abschlag, Miete and
// Einmalzahlung by Mietverhältnis instead of the Wohnungsstatus (#658), on the
// data of wechselDB.

// fixkostenEingabeVon is the stored Eingabe of monat.
func fixkostenEingabeVon(t *testing.T, db *sql.DB, monat string) *store.FixkostenEingabeDetails {
	t.Helper()
	alle, err := store.AllFixkostenEingabenDetails(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range alle {
		if e.Monat == monat {
			return e
		}
	}
	t.Fatalf("keine Fixkosteneingabe %s", monat)
	return nil
}

func fixkostenPfad(t *testing.T, db *sql.DB, monat string) string {
	t.Helper()
	return "/fixkosten/" + strconv.FormatInt(fixkostenEingabeVon(t, db, monat).ID, 10)
}

// fixkostenFormular is what the form of pfad submits, without the disabled
// fields. action is its target.
func fixkostenFormular(t *testing.T, mux *http.ServeMux, pfad, action string) url.Values {
	t.Helper()
	return formularWerte(t, seite(t, mux, nil, pfad), `action="`+action+`"`)
}

// wechselAuszugUndEigennutzung ends the running Mietverhältnis of wechselDB and
// puts Wohnung 2 on Eigennutzung.
func wechselAuszugUndEigennutzung(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`UPDATE mietverhaeltnisse SET auszug = '2025-04-01' WHERE auszug = ''`); err != nil {
		t.Fatal(err)
	}
	setStatus(t, db, 2, store.StatusEigennutzung)
}

// The fields are there for the months of a Mietverhältnis, also in
// Eigennutzung, and not in a Leerstand: what is stored there stays.
func TestFixkostenFelderJeMietverhaeltnis(t *testing.T) {
	mux, db := wechselDB(t)
	januar, februar := fixkostenPfad(t, db, "2025-01-01"), fixkostenPfad(t, db, wechselLeerstand)
	want := url.Values{"abschlag_2": {"619,23"}, "miete_2": {"1319,39"}, "einmalzahlung_2": {"173,71"}}
	pruefe := func(status string) {
		t.Helper()
		form := fixkostenFormular(t, mux, januar+"/bearbeiten", januar)
		leer := fixkostenFormular(t, mux, februar+"/bearbeiten", februar)
		for name, w := range want {
			if got := form.Get(name); got != w[0] {
				t.Errorf("%s, Januar %s = %q, want %q", status, name, got, w[0])
			}
			if leer.Has(name) {
				t.Errorf("%s: Feld %s im Leerstand", status, name)
			}
		}
		// Wohnung 1 is Eigennutzung without a Mietverhältnis.
		if form.Has("abschlag_1") || !leer.Has("personen_2") {
			t.Errorf("%s: abschlag_1 %v, personen_2 im Leerstand %v", status, form.Has("abschlag_1"), leer.Has("personen_2"))
		}
	}
	pruefe("Vermietung")

	form := fixkostenFormular(t, mux, februar+"/bearbeiten", februar)
	form.Set("abschlag_2", "999")
	form.Set("einmalzahlung_2", "999")
	if w := postPfad(t, mux, nil, februar, form); w.Code != http.StatusFound {
		t.Fatalf("Leerstand speichern: %d: %s", w.Code, w.Body.String())
	}
	if e := fixkostenEingabeVon(t, db, wechselLeerstand); e.Abschlag[2] != 627.27 || e.Miete[2] != 1327.27 || e.Einmalzahlung[2] != 0 {
		t.Errorf("Leerstand: Abschlag %v, Miete %v, Einmalzahlung %v", e.Abschlag[2], e.Miete[2], e.Einmalzahlung[2])
	}

	wechselAuszugUndEigennutzung(t, db)
	pruefe("Eigennutzung")
	form = fixkostenFormular(t, mux, januar+"/bearbeiten", januar)
	form.Set("abschlag_2", "700")
	if w := postPfad(t, mux, nil, januar, form); w.Code != http.StatusFound {
		t.Fatalf("Januar speichern: %d: %s", w.Code, w.Body.String())
	}
	if e := fixkostenEingabeVon(t, db, "2025-01-01"); e.Abschlag[2] != 700 {
		t.Errorf("Abschlag Januar = %v, want 700", e.Abschlag[2])
	}
	form.Del("abschlag_2")
	form.Del("stand")
	form = mitSeitenStand(t, mux, nil, januar, form)
	if w := postPfad(t, mux, nil, januar, form); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "ungültiger Abschlag für Wohnung 2") {
		t.Errorf("ohne Abschlag: %d: %s", w.Code, w.Body.String())
	}
	mustContain(t, seite(t, mux, nil, januar), "1.319,39")
}

// The form "Neu" prefills Abschlag and Miete from the same Mietverhältnis only,
// its first month stays empty.
func TestFixkostenVorbelegungJeMietverhaeltnis(t *testing.T) {
	mux, _ := wechselDB(t)
	for _, c := range []struct {
		name, datum, abschlag, miete string
		da                           bool
	}{
		{"erster Monat", "2025-03-20", "", "", true},
		{"laufendes", "2025-05-20", "250", "900", true},
		// Not the newest Eingabe of all, but the newest of this Mietverhältnis.
		{"früheres", "2024-12-20", "619,23", "1319,39", true},
		{"Leerstand", "2025-02-20", "", "", false},
		{"vor dem ersten", "2024-09-20", "", "", false},
	} {
		mitUhr(t, c.datum)
		form := fixkostenFormular(t, mux, "/fixkosten/neu", "/fixkosten")
		if form.Has("abschlag_2") != c.da || form.Get("abschlag_2") != c.abschlag || form.Get("miete_2") != c.miete {
			t.Errorf("%s: abschlag_2 %q (da %v), miete_2 %q", c.name, form.Get("abschlag_2"), form.Has("abschlag_2"), form.Get("miete_2"))
		}
		if form.Get("einmalzahlung_2") != "" {
			t.Errorf("%s: einmalzahlung_2 %q vorbelegt", c.name, form.Get("einmalzahlung_2"))
		}
	}
}

// The script follows the month of the form with the data of the page: it hides
// the fields outside the Mietverhältnisse and prefills untouched ones.
func TestFixkostenMietfelderScript(t *testing.T) {
	mux, _ := wechselDB(t)
	mitUhr(t, "2025-05-20")
	body := seite(t, mux, nil, "/fixkosten/neu")
	zeiten := html.UnescapeString(between(body, `data-zeiten="`, `"`))
	mustContain(t, body, "function fixkostenMietfelder(", `id="f-abschlag_2"`, `data-vor="250"`)

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	cj, err := json.Marshal(zeiten)
	if err != nil {
		t.Fatal(err)
	}
	script := fixkostenMietfelderJS + `
const inp = {value: "250", disabled: false, dataset: {feld: "abschlag", vor: "250"}};
const fs = {hidden: false, dataset: {zeiten: ` + string(cj) + `}, querySelectorAll: () => [inp]};
const out = [];
for (const m of ["2025-02", "2024-12", "2025-03", "2025-05", "2024-12", "2025-05"]) {
  if (out.length === 4) inp.value = "77"; // typed by hand
  fixkostenMietfelder(m, [fs]);
  out.push([m, fs.hidden, inp.disabled, inp.value].join(" "));
}
console.log(JSON.stringify(out));
`
	file := filepath.Join(t.TempDir(), "mietfelder.js")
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
	want := []string{
		"2025-02 true true 250",
		"2024-12 false false 619,23",
		"2025-03 false false ",
		"2025-05 false false 250",
		"2024-12 false false 77",
		"2025-05 false false 77",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("Skript:\n got %q\nwant %q", got, want)
	}
}

// The CSV follows the same rule for the Einmalzahlung, Abschlag and Miete keep
// every stored value.
func TestFixkostenCSVJeMietverhaeltnis(t *testing.T) {
	_, db := wechselDB(t)
	wechselAuszugUndEigennutzung(t, db)
	if _, err := db.Exec(`INSERT INTO einmalzahlungen (fixkosten_eingabe_id, apartment_id, wert) VALUES (?, 2, 55.55)`, fixkostenEingabeVon(t, db, wechselLeerstand).ID); err != nil {
		t.Fatal(err)
	}
	csv := exportFixkostenCSV(db)
	mustContain(t, csv, "173,71", "627,27", "1327,27")
	mustNotContain(t, csv, "55,55")

	alle, err := store.AllFixkostenEingaben(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range alle {
		if err := store.DeleteFixkostenEingabe(db, e.ID); err != nil {
			t.Fatal(err)
		}
	}
	// Give the vacant month an Einmalzahlung for Wohnung 2, the last column.
	zeilen := strings.Split(csv, "\n")
	for i, z := range zeilen {
		if strings.HasPrefix(z, wechselLeerstand) {
			zeilen[i] = strings.TrimSuffix(strings.TrimSuffix(z, "\r"), ";") + ";55"
		}
	}
	w := importFixkostenCSV(t, db, strings.Join(zeilen, "\n"))
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Februar 2025 hat die Wohnung kein Mietverhältnis") {
		t.Fatalf("Einmalzahlung im Leerstand: %d: %s", w.Code, w.Body.String())
	}
	if w := importFixkostenCSV(t, db, csv); w.Code != http.StatusFound {
		t.Fatalf("Import: %d: %s", w.Code, w.Body.String())
	}
	if e := fixkostenEingabeVon(t, db, "2025-01-01"); e.Einmalzahlung[2] != 173.71 || e.Personen[2] != 2 {
		t.Errorf("Januar: %+v", e)
	}
}

// Saving a Mietverhältnis lists the months with stored amounts that newly fall
// to it, and changes none. A late Auszug leaves the old amounts to the new
// tenants, they are listed.
func TestMietverhaeltnisFixkostenPruefen(t *testing.T) {
	mux, db := wechselDB(t)
	betraege := func() string {
		t.Helper()
		alle, err := store.AllFixkostenEingabenDetails(db)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, e := range alle {
			fmt.Fprint(&b, e.Monat, e.Abschlag, e.Miete, e.Einmalzahlung)
		}
		return b.String()
	}
	vorher := betraege()
	// hinweis saves and returns the list of the page it leads to.
	hinweis := func(pfad string, form url.Values) string {
		t.Helper()
		form = mitSeitenStand(t, mux, nil, pfad, form)
		w := postPfad(t, mux, nil, pfad, form)
		if w.Code != http.StatusFound {
			t.Fatalf("%s: %d: %s", pfad, w.Code, w.Body.String())
		}
		ziel := strings.TrimSuffix(w.Header().Get("Location"), "#mietverhaeltnisse")
		return between(seite(t, mux, nil, ziel), `id="fixkosten-pruefen"`, "</p>")
	}
	monat := func(m, label string) string { return `<a href="` + fixkostenPfad(t, db, m) + `">` + label + `</a>` }
	aendern := func(name string) string { return "/stammdaten/mietverhaeltnisse/" + abrechnungMvID(t, db, name) }

	// The late Auszug: Nora Neu loses April, she gains nothing.
	if h := hinweis(aendern("Nora Neu"), mvForm("2", "Nora Neu", "2025-03", "2025-03")); h != "" {
		t.Errorf("Auszug eingetragen: %s", h)
	}
	h := hinweis("/stammdaten/mietverhaeltnisse", mvForm("2", "Karl Kommt", "2025-04", ""))
	mustContain(t, h, "Fixkosten", "die App ändert und löscht keine Beträge", monat("2025-04-01", "April 2025"))
	mustNotContain(t, h, "März 2025")

	// An extended one lists the months it gains only.
	h = hinweis(aendern("Viktoria Vorzeit"), mvForm("2", "Viktoria Vorzeit", "2024-10", "2025-02"))
	mustContain(t, h, monat(wechselLeerstand, "Februar 2025"))
	mustNotContain(t, h, "Januar 2025")

	if h := hinweis(aendern("Viktoria Vorzeit"), mvForm("2", "Umbenannt", "2024-10", "2025-02")); h != "" {
		t.Errorf("nur der Name: %s", h)
	}
	// Nothing is stored for Wohnung 1.
	if h := hinweis("/stammdaten/mietverhaeltnisse", mvForm("1", "Ohne Beträge", "2024-10", "2024-12")); h != "" {
		t.Errorf("Wohnung 1: %s", h)
	}
	if nachher := betraege(); nachher != vorher {
		t.Errorf("Beträge geändert:\n%s\n%s", vorher, nachher)
	}
}
