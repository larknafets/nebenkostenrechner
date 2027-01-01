package web

import (
	"strings"
	"time"

	abr "github.com/larknafets/nebenkostenrechner/internal/abrechnung"
	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// anschreiben is the letter in front of the Abrechnung of one Mietverhältnis
// (#705), as far as the page does not have its values already.
type anschreiben struct {
	// Du addresses the tenants with "du" instead of "Sie", Name is whom the
	// salutation names.
	Du   bool
	Name string
	// Absender is the return line of the window, Objekt the address in the
	// subject block: the tenants', after a move-out the one of the house.
	Absender, Objekt string
	// Kosten are Betriebskosten, Strom and Wallbox together.
	Kosten float64
	// Aktuell is true for the last closed year: only it asks for a payment.
	Aktuell bool
}

// neuesAnschreiben is the letter to the tenants of m about ab, printed heute.
// letztesJahr is the last closed year. ab needs a Saldo.
func neuesAnschreiben(ab *abr.Jahresabrechnung, m store.Mietverhaeltnis, haus store.Haus, letztesJahr int, heute time.Time) *anschreiben {
	zeile := func(anschrift, trenner string) string { return strings.ReplaceAll(anschrift, "\n", trenner) }
	a := &anschreiben{
		Du:       m.Du,
		Name:     m.Name,
		Absender: haus.VermieterName + " · " + zeile(haus.VermieterAnschrift, " · "),
		Objekt:   zeile(m.Anschrift, ", "),
		Aktuell:  ab.Jahr == letztesJahr,
	}
	// "du" goes by the Vornamen, without any by the first word of the name.
	if worte := strings.Fields(m.Name); m.Du {
		if a.Name = m.Vornamen; a.Name == "" && len(worte) > 0 {
			a.Name = worte[0]
		}
	}
	if m.Auszug != "" && m.Auszug < heute.Format("2006-01")+"-01" {
		a.Objekt = zeile(haus.ObjektAnschrift, ", ")
	}
	kosten := ab.Betriebskosten
	if ab.Strom != nil {
		kosten += ab.Strom.Kosten
	}
	if ab.Wallbox != nil {
		kosten += ab.Wallbox.Kosten
	}
	a.Kosten = calc.Round2(kosten)
	return a
}
