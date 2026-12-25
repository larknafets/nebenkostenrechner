package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// Every label belongs to a field: it wraps one, or its for= names one. A label
// with an id of its own heads a group (aria-labelledby).
func TestTemplates_LabelsVerbunden(t *testing.T) {
	label := regexp.MustCompile(`(?s)<label((?:\{\{.*?\}\}|[^>])*)>(.*?)</label>`)
	fuer := regexp.MustCompile(`\bfor="([^"]*)"`)
	feld := regexp.MustCompile(`<(input|select|textarea)`)
	namen, err := fs.Glob(templateFS, "templates/*.html")
	if err != nil || len(namen) == 0 {
		t.Fatalf("Vorlagen: %v, %v", namen, err)
	}
	for _, name := range namen {
		roh, err := fs.ReadFile(templateFS, name)
		if err != nil {
			t.Fatal(err)
		}
		s := string(roh)
		for _, m := range label.FindAllStringSubmatch(s, -1) {
			switch f := fuer.FindStringSubmatch(m[1]); {
			case f != nil:
				ziel := regexp.MustCompile(`<(input|select|textarea)\b(?:\{\{.*?\}\}|[^>])*\sid="` + regexp.QuoteMeta(f[1]) + `"`)
				if !ziel.MatchString(s) {
					t.Errorf("%s: kein Feld mit id %q", name, f[1])
				}
			case !strings.Contains(m[1], `id="`) && !feld.MatchString(m[2]):
				t.Errorf("%s: Label ohne Feld: %s", name, m[0])
			}
		}
	}
}
