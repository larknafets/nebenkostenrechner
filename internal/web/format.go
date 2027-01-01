package web

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

var germanMonthsShort = [...]string{
	"Jan", "Feb", "Mär", "Apr", "Mai", "Jun",
	"Jul", "Aug", "Sep", "Okt", "Nov", "Dez",
}

// germanPeriodLabelShort is store.MonatLabel's abbreviated form (e.g. "Nov
// 2026"), for the Verlauf (history) month labels (Ticket #19) where every
// row needs to fit next to a bar.
func germanPeriodLabelShort(readingDate string) string {
	t, err := time.Parse("2006-01-02", readingDate)
	if err != nil {
		return readingDate
	}
	return fmt.Sprintf("%s %d", germanMonthsShort[t.Month()-1], t.Year())
}

// groupThousandsDE inserts "." as the German thousands separator into a
// German-formatted decimal string's integer part (comma already the
// decimal separator, e.g. "2345,43" -> "2.345,43"; "-12345" -> "-12.345").
// Shared by every formatDecimalDE*/formatEuroDE variant below.
func groupThousandsDE(s string) string {
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	intPart, dec, hasDec := strings.Cut(s, ",")

	var grouped strings.Builder
	n := len(intPart)
	for i := 0; i < n; i++ {
		if i > 0 && (n-i)%3 == 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteByte(intPart[i])
	}

	out := grouped.String()
	if hasDec {
		out += "," + dec
	}
	if neg {
		out = "-" + out
	}
	return out
}

// formatDecimalDE renders a float64 the way store.MonatLabel renders a
// date: German convention, decimal comma instead of point (Ticket #36),
// rounded to at most 2 decimal places (Ticket #37 - raw calc.go values
// like WWAnteil/WaermeMWh carry floating-point noise past 2 places, e.g.
// "25,333333333333332"). Not padded - 'f'/-1 on the rounded value keeps
// "0,7" as "0,7", not "0,70"; use formatEuroDE where padding to exactly 2
// places is wanted (EUR amounts). Thousands grouped with "." (e.g.
// "2.345,43").
func formatDecimalDE(x float64) string {
	return groupThousandsDE(strings.Replace(strconv.FormatFloat(math.Round(x*100)/100, 'f', -1, 64), ".", ",", 1))
}

// inputNumber renders a prefilled value for the value= of a number field:
// decimal comma and no thousands separator, so parseZahlDE reads it back
// unchanged whatever the field, without trailing zeros. Rounding to 6 decimals
// removes the float residue of summed or divided values (about 1e-12,
// "26520.69999999999" shows as "26520,7") and keeps every decimal a user can
// enter, prices have up to 4.
func inputNumber(x float64) string {
	return strings.Replace(strconv.FormatFloat(math.Round(x*1e6)/1e6, 'f', -1, 64), ".", ",", 1)
}

// formatPreisDE renders a unit price German-formatted: at least 2 and at most
// 4 decimal places ("0,31", "0,0786"), a price has up to 4 (see inputNumber).
func formatPreisDE(x float64) string {
	s := strconv.FormatFloat(math.Round(x*1e4)/1e4, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i < 0 {
		s += ".00"
	} else if len(s)-i-1 < 2 {
		s += "0"
	}
	return groupThousandsDE(strings.ReplaceAll(s, ".", ","))
}

// formatEuroDE renders a float64 as a German-formatted EUR amount, always
// padded to exactly 2 decimal places (Ticket #40 - a currency amount reads
// as "45,00", not "45"). EUR amounts are already Round2'd (commercial
// rounding, Issue #8) before reaching here, so the fixed 2-place formatting
// doesn't change the value, only pads its display. Thousands grouped with
// "." (e.g. "2.345,00").
func formatEuroDE(x float64) string {
	return groupThousandsDE(strings.ReplaceAll(strconv.FormatFloat(x, 'f', 2, 64), ".", ","))
}

// formatAbzugDE renders an amount that reduces what the tenant owes (a payment
// or a credit) in the cost-minus-payment lines of the Saldoberechnung: a
// positive amount with a leading "- ", a negative one (a payout or a debt)
// without sign.
func formatAbzugDE(x float64) string {
	if x > 0 {
		return "- " + formatEuroDE(x)
	}
	return formatEuroDE(-x)
}

// formatDecimalDE0 renders a float64 rounded to a whole number, no decimal
// places at all (preview: the yearly-totals card's apartment-size/
// property-size badges). Thousands grouped with "." (e.g. "2.345").
func formatDecimalDE0(x float64) string {
	return groupThousandsDE(strconv.FormatFloat(math.Round(x), 'f', 0, 64))
}

// formatKurzDE renders an amount of money without Cent if it has none: the
// Abschläge of the Anschreiben and the Zahlungsplan.
func formatKurzDE(x float64) string {
	if x == math.Trunc(x) {
		return formatDecimalDE0(x)
	}
	return formatEuroDE(x)
}

// formatDecimalDE2 renders a float64 German-formatted, always padded to
// exactly 2 decimal places (Ticket #76 - a displayed consumption value
// reads as "0,70"/"107,00", not "0,7"/"107", analogous to formatEuroDE but
// without a currency unit). Thousands grouped with "." (e.g. "2.345,43").
func formatDecimalDE2(x float64) string {
	return groupThousandsDE(strings.ReplaceAll(strconv.FormatFloat(x, 'f', 2, 64), ".", ","))
}

// formatDecimalDE3 renders a float64 German-formatted, always padded to
// exactly 3 decimal places. Used for raw meter readings, which are
// entered with up to 3 decimal places of precision - formatDecimalDE2
// would round/truncate that third digit away. Thousands grouped with "."
// (e.g. "2.345,433").
func formatDecimalDE3(x float64) string {
	return groupThousandsDE(strings.ReplaceAll(strconv.FormatFloat(x, 'f', 3, 64), ".", ","))
}

// formatDatumDE renders a period's ReadingDate ("YYYY-MM-DD") in the German
// DD.MM.YYYY form (Ticket #36). Falls back to the raw string if it isn't a
// parseable date, same convention as store.MonatLabel.
func formatDatumDE(readingDate string) string {
	t, err := time.Parse("2006-01-02", readingDate)
	if err != nil {
		return readingDate
	}
	return t.Format("02.01.2006")
}

// formatDatumZeitDE renders a build timestamp (RFC3339, as set via -ldflags
// at build time - Ticket #48) in the German DD.MM.YYYY, HH:MM form. Falls
// back to the raw string if it isn't a parseable RFC3339 timestamp.
func formatDatumZeitDE(buildDate string) string {
	t, err := time.Parse(time.RFC3339, buildDate)
	if err != nil {
		return buildDate
	}
	return t.Local().Format("02.01.2006, 15:04")
}
