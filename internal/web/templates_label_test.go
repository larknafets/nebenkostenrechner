package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// Every label belongs to a field: it wraps one, or its for= names one. A label
// with an id of its own heads a group, which an aria reference has to name.
func TestTemplates_LabelsVerbunden(t *testing.T) {
	label := regexp.MustCompile(`(?s)<label((?:\{\{.*?\}\}|[^>])*)>(.*?)</label>`)
	fuer := regexp.MustCompile(`\bfor="([^"]*)"`)
	feld := regexp.MustCompile(`<(input|select|textarea)`)
	eigene := regexp.MustCompile(`\sid="([^"]*)"`)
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
		// Counted per id: the same "f-{{$key}}" may stand in two loops.
		labelsJeID := map[string]int{}
		for _, m := range label.FindAllStringSubmatch(s, -1) {
			switch f := fuer.FindStringSubmatch(m[1]); {
			case f != nil:
				labelsJeID[f[1]]++
			case eigene.MatchString(m[1]):
				id := eigene.FindStringSubmatch(m[1])[1]
				if !strings.Contains(s, `aria-labelledby="`+id+`"`) && !strings.Contains(s, `aria-describedby="`+id+`"`) {
					t.Errorf("%s: kein aria-Verweis auf %q", name, id)
				}
			case !feld.MatchString(m[2]):
				t.Errorf("%s: Label ohne Feld: %s", name, m[0])
			}
		}
		for id, labels := range labelsJeID {
			ziel := regexp.MustCompile(`<(input|select|textarea)\b(?:\{\{.*?\}\}|[^>])*\sid="` + regexp.QuoteMeta(id) + `"`)
			if felder := len(ziel.FindAllString(s, -1)); felder < labels {
				t.Errorf("%s: %d Labels, aber %d Felder mit id %q", name, labels, felder, id)
			}
		}
	}
}
