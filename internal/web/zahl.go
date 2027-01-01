package web

import (
	_ "embed"
	"fmt"
	"html/template"
	"regexp"
	"strconv"
	"strings"
)

// zahlJS is the browser's copy of parseZahlDE, for the warnings of the forms.
//
//go:embed templates/zahl.js
var zahlJS string

func zahlScript() template.JS { return template.JS(zahlJS) }

var (
	zahlMitKomma = regexp.MustCompile(`^-?(\d*|[1-9]\d{0,2}(\.\d{3})+),\d*$`)
	zahlGruppen  = regexp.MustCompile(`^-?[1-9]\d{0,2}(\.\d{3})+$`)
	zahlOhne     = regexp.MustCompile(`^-?\d*\.?\d*$`)
	// Three digits behind a point whose integer part cannot head a group.
	zahlFalsch = regexp.MustCompile(`^-?(\d{4,}|0\d+)\.\d{3}$`)
)

// parseZahlDE reads a number typed into a form (#698). With a comma, the comma
// is the decimal separator and points group thousands. Two or more points
// without a comma group thousands too. A single point is the decimal separator
// with punktDezimal (readings, prices), else it groups thousands when exactly
// three digits follow it (amounts, areas), "1234.567" is then misplaced and
// no number. The CSV files use the strict
// parseCSVZahl (#539).
func parseZahlDE(s string, punktDezimal bool) (float64, error) {
	s = strings.TrimSpace(s)
	switch {
	case strings.Contains(s, ","):
		if !zahlMitKomma.MatchString(s) {
			return 0, fmt.Errorf("keine Zahl: %q", s)
		}
		s = strings.Replace(strings.ReplaceAll(s, ".", ""), ",", ".", 1)
	case zahlGruppen.MatchString(s) && (!punktDezimal || strings.Count(s, ".") > 1):
		s = strings.ReplaceAll(s, ".", "")
	case !zahlOhne.MatchString(s), !punktDezimal && zahlFalsch.MatchString(s):
		return 0, fmt.Errorf("keine Zahl: %q", s)
	}
	return strconv.ParseFloat(s, 64)
}
