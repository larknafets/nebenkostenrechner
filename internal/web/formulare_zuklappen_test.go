package web

import (
	"database/sql"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// formulare_zuklappen_test.go covers the collapsed sections of the
// Fixkosten, Sonderkosten and Stammdaten pages (#604).

var (
	reFeld    = regexp.MustCompile(`(?s)<(input)\b([^>]*)>|<(select)\b([^>]*)>(.*?)</select>|<(textarea)\b([^>]*)>(.*?)</textarea>`)
	reAttr    = regexp.MustCompile(`([a-zA-Z_-]+)(?:="([^"]*)")?`)
	reOption  = regexp.MustCompile(`<option\b([^>]*)>`)
	reTags    = regexp.MustCompile(`<[^>]*>`)
	reHilfe   = regexp.MustCompile(`(?s)<button[^>]*class="hilfe-knopf".*?</button>|<span class="hilfe-text".*?</span>`)
	reLeer    = regexp.MustCompile(`\s+`)
	reDetails = regexp.MustCompile(`<details class="([^"]*)"[^>]*>\s*<summary>`)
)

func attribute(tag string) map[string]string {
	m := map[string]string{}
	for _, a := range reAttr.FindAllStringSubmatch(tag, -1) {
		m[a[1]] = html.UnescapeString(a[2])
	}
	return m
}

// formularWerte is what a browser submits for the rendered form that starts
// with start, collapsed sections included.
func formularWerte(t *testing.T, body, start string) url.Values {
	t.Helper()
	_, rest, ok := strings.Cut(body, start)
	if !ok {
		t.Fatalf("Formular %q fehlt", start)
	}
	rest, _, _ = strings.Cut(rest, "</form>")
	felder := reFeld.FindAllStringSubmatch(rest, -1)
	// Some fields of the Stammdaten form stand outside of it.
	if strings.HasPrefix(start, `stammdaten-form"`) {
		for _, m := range reFeld.FindAllStringSubmatch(body, -1) {
			if attribute(m[2] + m[4] + m[7])["form"] == "stammdaten-form" {
				felder = append(felder, m)
			}
		}
	}
	werte := url.Values{}
	for _, m := range felder {
		a := attribute(m[2] + m[4] + m[7])
		if _, aus := a["disabled"]; aus || a["name"] == "" {
			continue
		}
		switch m[1] + m[3] + m[6] {
		case "input":
			if _, an := a["checked"]; !an && (a["type"] == "checkbox" || a["type"] == "radio") {
				continue
			}
			werte.Add(a["name"], a["value"])
		case "textarea":
			werte.Add(a["name"], html.UnescapeString(m[8]))
		case "select":
			var wahl string
			for i, o := range reOption.FindAllStringSubmatch(m[5], -1) {
				oa := attribute(o[1])
				if _, an := oa["selected"]; an || i == 0 {
					wahl = oa["value"]
				}
			}
			werte.Add(a["name"], wahl)
		}
	}
	return werte
}

// dbAbzug is every row of every table, so a test sees any change of the data.
// The rights are left out: saving writes the defaults as rows, so a test
// compares their effective values.
func dbAbzug(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' AND name <> 'berechtigungen'`)
	if err != nil {
		t.Fatal(err)
	}
	var tabellen []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		tabellen = append(tabellen, n)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, n := range tabellen {
		r, err := db.Query(`SELECT * FROM "` + n + `"`)
		if err != nil {
			t.Fatal(err)
		}
		spalten, err := r.Columns()
		if err != nil {
			t.Fatal(err)
		}
		for r.Next() {
			werte := make([]any, len(spalten))
			ziele := make([]any, len(spalten))
			for i := range werte {
				ziele[i] = &werte[i]
			}
			if err := r.Scan(ziele...); err != nil {
				t.Fatal(err)
			}
			out = append(out, fmt.Sprint(n, spalten, werte))
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(out)
	return out
}

func gleicherAbzug(t *testing.T, vorher, nachher []string) {
	t.Helper()
	for _, z := range vorher {
		if !slices.Contains(nachher, z) {
			t.Errorf("verschwunden oder geändert: %s", z)
		}
	}
	for _, z := range nachher {
		if !slices.Contains(vorher, z) {
			t.Errorf("neu oder geändert: %s", z)
		}
	}
}

// vermieterDemo is the demo data behind the login, with the Vermieter:in logged in.
func vermieterDemo(t *testing.T) (*http.ServeMux, *sql.DB, []*http.Cookie) {
	t.Helper()
	mux, db := rechteMux(t)
	return mux, db, loginCookies(t, mux, "vermieter", "geheim")
}

func seite(t *testing.T, mux *http.ServeMux, cookies []*http.Cookie, pfad string) string {
	t.Helper()
	w := getMitCookies(t, mux, pfad, cookies)
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s: %d: %s", pfad, w.Code, w.Body.String())
	}
	return w.Body.String()
}

// koepfe returns the summary text of every <details> with the given classes.
// A section that starts open does not match. A Fragezeichen (#632) and its
// text are not part of the summary text.
func koepfe(body, klassen string) []string {
	var out []string
	for _, m := range regexp.MustCompile(`(?s)<details class="`+klassen+`"(?: id="[^"]*")?(?: style="[^"]*")?>\s*<summary>(.*?)</summary>`).FindAllStringSubmatch(body, -1) {
		out = append(out, strings.TrimSpace(reLeer.ReplaceAllString(reTags.ReplaceAllString(reHilfe.ReplaceAllString(m[1], " "), " "), " ")))
	}
	return out
}

func neuesteFixkostenID(t *testing.T, db *sql.DB) string {
	t.Helper()
	latest, err := store.GetLatestFixkostenEingabe(db)
	if err != nil || latest == nil {
		t.Fatalf("latest: %v, %v", latest, err)
	}
	return strconv.FormatInt(latest.ID, 10)
}

func TestFixkostenForm_PositionenZugeklappt(t *testing.T) {
	mux, db, cookies := vermieterDemo(t)
	kps, err := store.Kostenpositionen(db)
	if err != nil {
		t.Fatal(err)
	}
	kps, _ = vereinbartZuerst(kps, inAbrechnung) // the order of the form (#641)
	for _, pfad := range []string{"/fixkosten/neu", "/fixkosten/" + neuesteFixkostenID(t, db) + "/bearbeiten"} {
		body := seite(t, mux, cookies, pfad)
		zeilen := koepfe(body, "klapp block position")
		if len(zeilen) != len(kps) {
			t.Fatalf("%s: %d zugeklappte Positionen, want %d", pfad, len(zeilen), len(kps))
		}
		for i, z := range zeilen {
			if ok, _ := regexp.MatchString(`^`+regexp.QuoteMeta(kps[i].Label)+` · [0-9.,]+\x{00a0}€ (jährlich|monatlich)$`, html.UnescapeString(z)); !ok {
				t.Errorf("%s: Zeile %q", pfad, z)
			}
		}
		mustContain(t, body, `class="btn-row speichern-leiste"`)
	}
}

func TestFixkostenSpeichern_UnveraendertAendertNichts(t *testing.T) {
	mux, db, cookies := vermieterDemo(t)
	id := neuesteFixkostenID(t, db)
	bearbeiten := func() url.Values {
		return formularWerte(t, seite(t, mux, cookies, "/fixkosten/"+id+"/bearbeiten"), `class="panel" data-fehler-overlay autocomplete="off">`)
	}
	speichern := func(form url.Values) {
		if w := postPfad(t, mux, cookies, "/fixkosten/"+id, form); w.Code != http.StatusFound {
			t.Fatalf("POST %d: %s", w.Code, w.Body.String())
		}
	}
	// The demo entry lacks a required Miete: complete it first.
	form := bearbeiten()
	form.Set("miete_1", "0")
	speichern(form)

	vorher := dbAbzug(t, db)
	speichern(bearbeiten())
	gleicherAbzug(t, vorher, dbAbzug(t, db))
}

// The overlay opens the collapsed position of the field the answer names.
func TestFixkostenSpeichern_FehlerNenntDasFeld(t *testing.T) {
	mux, db, cookies := vermieterDemo(t)
	id := neuesteFixkostenID(t, db)
	form := formularWerte(t, seite(t, mux, cookies, "/fixkosten/"+id+"/bearbeiten"), `class="panel" data-fehler-overlay autocomplete="off">`)
	form.Set("miete_1", "0")
	for feld, wert := range map[string]string{"wert_3": "x", "wert_4": "NaN", "typ_5": "nie", "logik_6": "egal"} {
		f := url.Values{}
		for k, v := range form {
			f[k] = v
		}
		f.Set(feld, wert)
		w := postPfad(t, mux, cookies, "/fixkosten/"+id, f)
		if w.Code != http.StatusBadRequest || w.Header().Get(fehlerFeldHeader) != feld {
			t.Errorf("%s=%s: %d, Feld %q: %s", feld, wert, w.Code, w.Header().Get(fehlerFeldHeader), w.Body.String())
		}
	}
}

func TestFixkostenListe_NurLaufendesJahrOffen(t *testing.T) {
	mux, _, cookies := vermieterDemo(t)
	body := seite(t, mux, cookies, "/fixkosten")
	jahre := regexp.MustCompile(`<details class="klapp liste-jahr"( open)?>\s*<summary><h2>Jahr (\d{4})`).FindAllStringSubmatch(body, -1)
	if len(jahre) != 4 {
		t.Fatalf("Jahre = %v, want 2023 bis 2026", jahre)
	}
	for _, j := range jahre {
		if offen := j[1] != ""; offen != (j[2] == "2026") {
			t.Errorf("Jahr %s offen = %v", j[2], offen)
		}
	}
}

func TestFixkostenDetail_LogikUnterDemNamen(t *testing.T) {
	mux, db, cookies := vermieterDemo(t)
	body := seite(t, mux, cookies, "/fixkosten/"+neuesteFixkostenID(t, db))
	mustNotContain(t, body, ">Logik</th>", `class="hide-mobil"`)
	mustContain(t, body, `<td>Grundsteuer<small class="muted unterzeile">`)
}

func TestStammdaten_AbschnitteZugeklappt(t *testing.T) {
	mux, _, cookies := vermieterDemo(t)
	body := seite(t, mux, cookies, "/stammdaten")
	want := []string{"Wohnung 1", "Wohnung 2", "Vermieter:innen und Objekt", "Mietverhältnisse", "Heizung und Warmwasser", "Jahresabrechnung", "Berechtigungen"}
	if got := koepfe(body, "klapp panel"); !slices.Equal(got, want) {
		t.Errorf("zugeklappte Abschnitte = %q, want %q", got, want)
	}
	for _, m := range reDetails.FindAllStringSubmatch(body, -1) {
		if strings.Contains(m[0], " open") {
			t.Errorf("offen: %s", m[0])
		}
	}
	// "Speichern" stands outside its form and reaches it by the id (#649).
	mustContain(t, body, `class="btn-row speichern-leiste"`, `data-richtung="hoch"`,
		`id="stammdaten-form"`, `<button type="submit" form="stammdaten-form" name="speichern" value="1" class="primary dirty-save" disabled>`)
	if strings.Index(body, `class="btn-row speichern-leiste"`) < strings.Index(body, `id="berechtigungen"`) {
		t.Error(`"Speichern" steht vor den Berechtigungen, nicht am Ende der Seite`)
	}
}

func TestStammdatenSpeichern_UnveraendertAendertNichts(t *testing.T) {
	mux, db, cookies := vermieterDemo(t)
	// Free text with line breaks and markup survives the round trip too.
	if _, err := db.Exec(`UPDATE haus SET vermieter_name = 'A & B "C"', vermieter_anschrift = 'Weg 1' || char(10) || '<12345> Ort', iban = 'DE00'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE apartments SET mieter_name = 'M' WHERE status = 'vermietet'`); err != nil {
		t.Fatal(err)
	}
	form := formularWerte(t, seite(t, mux, cookies, "/stammdaten"), `stammdaten-form" data-fehler-overlay autocomplete="off">`)
	// Without these the save would change nothing and prove nothing.
	if len(form["berechtigung_zelle"]) != 3 || form.Get("heizung_gewichtung") == "" {
		t.Fatalf("Felder außerhalb des Formulars fehlen: %v", form)
	}
	vorher := dbAbzug(t, db)
	rechte, err := store.GetBerechtigungen(db)
	if err != nil {
		t.Fatal(err)
	}
	if w := postPfad(t, mux, cookies, "/stammdaten", form); w.Code != http.StatusFound {
		t.Fatalf("POST %d: %s", w.Code, w.Body.String())
	}
	gleicherAbzug(t, vorher, dbAbzug(t, db))
	if nachher, err := store.GetBerechtigungen(db); err != nil || !reflect.DeepEqual(rechte, nachher) {
		t.Errorf("Berechtigungen geändert: %v, want %v (%v)", nachher, rechte, err)
	}
}

func TestStammdatenSpeichern_FehlerNenntDasFeld(t *testing.T) {
	mux, _, cookies := vermieterDemo(t)
	form := formularWerte(t, seite(t, mux, cookies, "/stammdaten"), `stammdaten-form" data-fehler-overlay autocomplete="off">`)
	for feld, wert := range map[string]string{
		"qm_2": "x", "flurstueck_groesse_1": "", "status_1": "leer",
		"heizung_gewichtung": "0.8", "steuer_3": "egal",
	} {
		f := url.Values{}
		for k, v := range form {
			f[k] = v
		}
		f.Set(feld, wert)
		w := postPfad(t, mux, cookies, "/stammdaten", f)
		if w.Code != http.StatusBadRequest || w.Header().Get(fehlerFeldHeader) != feld {
			t.Errorf("%s=%q: %d, Feld %q: %s", feld, wert, w.Code, w.Header().Get(fehlerFeldHeader), w.Body.String())
		}
	}
}

// Each entry has one section: the description and below it "Korrigieren" and
// "Löschen". Its label names what is inside.
func TestSonderkosten_EinmalAufklappen(t *testing.T) {
	mux, db, cookies := vermieterDemo(t)
	if _, err := db.Exec(`UPDATE sonderkosten SET beschreibung = CASE WHEN id = (SELECT MIN(id) FROM sonderkosten) THEN 'Dichtung getauscht' ELSE '' END`); err != nil {
		t.Fatalf("beschreibung: %v", err)
	}
	muster := regexp.MustCompile(`(?s)<details class="klapp sk-eintrag">\s*<summary[^>]*>(.*?)</summary>(.*?)</details>`)

	body := seite(t, mux, cookies, "/sonderkosten?jahr=alle")
	karten := strings.Count(body, `<div class="panel sk-karte">`)
	eintraege := muster.FindAllStringSubmatch(body, -1)
	if karten < 2 || len(eintraege) != karten {
		t.Fatalf("%d Einträge zum Aufklappen, want %d", len(eintraege), karten)
	}
	beschrieben := 0
	for _, e := range eintraege {
		label := "Aktionen"
		if strings.Contains(e[2], "Dichtung getauscht") {
			label = "Beschreibung / Aktionen"
		}
		if e[1] != label {
			t.Errorf("Beschriftung %q, want %q", e[1], label)
		}
		mustNotContain(t, e[2], "<summary")
		mustContain(t, e[2], "data-sk-korrigieren", "data-bestaetigen-titel=\"Sonderkosten löschen?\"")
		if i := strings.Index(e[2], "Dichtung getauscht"); i >= 0 {
			beschrieben++
			if i > strings.Index(e[2], "data-sk-korrigieren") {
				t.Error("Knöpfe stehen über der Beschreibung")
			}
		}
	}
	if beschrieben != 1 {
		t.Errorf("%d Einträge mit Beschreibung, want 1", beschrieben)
	}

	// Without the Vermieter:innen only an entry with a description opens.
	for _, z := range store.Zellen {
		setzeZelle(t, db, z, store.RechtSonderkostenAnsehen, true)
	}
	mieter := seite(t, mux, loginCookies(t, mux, "mieter_wohnung1", "mieter"), "/sonderkosten?jahr=alle")
	mustContain(t, mieter, `<div class="panel sk-karte">`)
	mustNotContain(t, mieter, "data-sk-korrigieren>", "/loeschen")
	offen := muster.FindAllStringSubmatch(mieter, -1)
	if len(offen) != 1 || offen[0][1] != "Beschreibung" || !strings.Contains(offen[0][2], "Dichtung getauscht") {
		t.Errorf("%d Einträge zum Aufklappen für die Mieter:in, want 1 mit Beschreibung", len(offen))
	}
}

// A field outside its form that does not name it is dropped by the browser:
// saving would silently reset the setting.
func TestStammdaten_FelderGehoerenZumFormular(t *testing.T) {
	mux, _, cookies := vermieterDemo(t)
	_, stapel, ok := strings.Cut(seite(t, mux, cookies, "/stammdaten"), `<div class="stammdaten-stapel">`)
	if !ok {
		t.Fatal("Stapel fehlt")
	}
	stapel, _, _ = strings.Cut(stapel, "<script>")
	ohneFormulare := regexp.MustCompile(`(?s)<form\b.*?</form>`).ReplaceAllString(stapel, "")
	felder := reFeld.FindAllStringSubmatch(ohneFormulare, -1)
	if len(felder) == 0 {
		t.Fatal("keine Felder außerhalb der Formulare gefunden")
	}
	for _, m := range felder {
		if a := attribute(m[2] + m[4] + m[7]); a["name"] != "" && a["form"] != "stammdaten-form" {
			t.Errorf("Feld %q ohne form=\"stammdaten-form\"", a["name"])
		}
	}
}
