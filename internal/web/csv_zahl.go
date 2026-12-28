package web

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// errCSVZahl is returned by parseCSVZahl for a cell that is not a plain
// number. Callers wrap it with line, field and value.
var errCSVZahl = errors.New("keine Zahl im CSV-Format")

// parseCSVZahl is the one number reader of all CSV imports (Ablesungen,
// Fixkosten, Sonderkosten). A number is an optional sign, digits and at most
// one decimal separator, "." or ",": "12,50" and "12.50" both read as 12.5.
// There is no thousands separator, so "1.234,50", "1.2.3", "1e3", "NaN",
// "Inf" and inner spaces are errors instead of a silently wrong value. Only
// the cell's outer spaces are trimmed. An empty cell is an error too, the
// caller decides first whether empty means "not recorded".
//
// A file from before this rule that grouped thousands with "." and wrote no
// comma ("1.200") is read as 1.2, nothing can tell it apart from "1.2".
// The web form and the display keep parseDecimalDE/formatDecimalDE.
func parseCSVZahl(s string) (float64, error) {
	s = strings.TrimSpace(s)
	body := strings.TrimLeft(s, "+-")
	if len(s)-len(body) > 1 {
		return 0, errCSVZahl
	}
	digits, seps := 0, 0
	for _, r := range body {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == '.' || r == ',':
			seps++
		default:
			return 0, errCSVZahl
		}
	}
	if digits == 0 || seps > 1 {
		return 0, errCSVZahl
	}
	v, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	if err != nil {
		return 0, errCSVZahl
	}
	return v, nil
}

// formatCSVZahl is the one number writer of all CSV exports and parseCSVZahl's
// inverse: rounded to at most 3 decimal places, what a meter reading needs,
// decimal comma, no thousands separator ("2345,433"). A value with more
// decimals (only the main water meter has a 4th) reads back rounded.
func formatCSVZahl(x float64) string {
	return strings.Replace(strconv.FormatFloat(math.Round(x*1000)/1000, 'f', -1, 64), ".", ",", 1)
}
