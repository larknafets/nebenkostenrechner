package web

import (
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// abrechnung_verbrauch_test.go covers the table "Verbrauchsabhängig" of the
// Jahresabrechnung page (#533): Heizung, Wasser, Strom and Wallbox as rows,
// read as the visible text of the table.

var htmlTag = regexp.MustCompile(`<[^>]*>`)

// sichtbar returns the visible text of an HTML fragment, one line per table
// row and cells separated by " | ".
func sichtbar(s string) []string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "</tr>", "\n")
	s = strings.ReplaceAll(s, "</td>", " | ")
	s = strings.ReplaceAll(s, "</th>", " | ")
	s = strings.ReplaceAll(s, "<br>", " ")
	s = html.UnescapeString(htmlTag.ReplaceAllString(s, ""))
	var zeilen []string
	for _, z := range strings.Split(s, "\n") {
		if z = strings.Join(strings.Fields(z), " "); z != "" {
			zeilen = append(zeilen, z)
		}
	}
	return zeilen
}

// verbrauchsTabelle returns the rows of the table "Verbrauchsabhängig".
func verbrauchsTabelle(t *testing.T, body string) []string {
	t.Helper()
	tab := between(body, "<h3>Verbrauchsabhängig</h3>", "</table>")
	if tab == "" {
		t.Fatal("no table Verbrauchsabhängig")
	}
	return sichtbar(tab)
}

func TestAbrechnungSeite_VerbrauchsabhaengigVermietet(t *testing.T) {
	mux, _ := demoDBMux(t)
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
	want := []string{
		"Position | Haus | Anteil / Verbrauch | Betrag |",
		"Heizung und Warmwasser 70 % Wärmeverbrauch, 30 % Wohnfläche | 1.578,64 € | 43 % | 672,03 € |",
		"Wasser und Abwasser Gemessener Verbrauch | | 65,400 m³ | 403,85 € |",
		"Strom Wohnung 2 Gemessener Verbrauch | | 2.110 kWh | 438,33 € |",
		"Wallbox Wohnung 2 Gemessener Verbrauch | | 54 kWh | 11,45 € |",
	}
	got := verbrauchsTabelle(t, body)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("Verbrauchsabhängig =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	mustContain(t, body, `data-l="Anteil / Verbrauch">`, `<th class="r">Anteil</th>`)
	mustNotContain(t, body, "(Wärmepumpe)", "(Verbrauch)", "laut Vereinbarung weiterberechnet", "<h3>Stromverbrauch", "<h3>Wallbox Wohnung")
}

func TestAbrechnungSeite_VerbrauchsabhaengigEigennutzung(t *testing.T) {
	mux, _ := demoDBMux(t)
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=1", nil)
	want := []string{
		"Position | Haus | Anteil / Verbrauch | Betrag |",
		"Heizung und Warmwasser 70 % Wärmeverbrauch, 30 % Wohnfläche | 1.578,64 € | 57 % | 906,61 € |",
		"Wasser und Abwasser Gemessener Verbrauch | | 119,160 m³ | 735,82 € |",
		"Strom Wohnung 1 Gemessener Verbrauch | | 2.317 kWh | 481,17 € |",
		"Wallbox Wohnung 1 Gemessener Verbrauch | | 81 kWh | 17,18 € |",
	}
	got := verbrauchsTabelle(t, body)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("Verbrauchsabhängig =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	mustNotContain(t, body, "<h3>Stromverbrauch", "<h3>Wallbox Wohnung")
}

func TestAbrechnungSeite_VerbrauchsabhaengigOhneStromUndWallbox(t *testing.T) {
	mux, speichere := demoDBMux(t)
	speichere(func(s *store.StammdatenSave) {
		s.Flags.StromWeiterberechnen = false
		s.Flags.WallboxWeiterberechnen = false
	})
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
	got := strings.Join(verbrauchsTabelle(t, body), "\n")
	if strings.Contains(got, "Strom") || strings.Contains(got, "Wallbox") || strings.Count(got, "Gemessener Verbrauch") != 1 {
		t.Errorf("Verbrauchsabhängig ohne Strom und Wallbox =\n%s", got)
	}
	mustNotContain(t, body, "<h3>Stromverbrauch", "<h3>Wallbox Wohnung", "laut Vereinbarung weiterberechnet")
}

func TestAbrechnungSeite_FussnoteOhneVereinbarung(t *testing.T) {
	mux, _ := demoDBMux(t)
	_, body := getAbrechnung(t, mux, "?jahr=2025&wohnung=2", nil)
	mustContain(t, body, "Heizung, Wasser und Abwasser sowie der Strom Wohnung 2 und die Wallbox.")
	mustNotContain(t, body, "weiterberechnete")
}
