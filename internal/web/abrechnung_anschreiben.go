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
	// Aktuell is true for the last closed year: only it asks for a payment and
	// settles a Guthaben.
	Aktuell bool

	// Auszahlung: a Guthaben after a move-out is paid out (#706).
	Auszahlung bool
	// Plan is the Zahlungsplan of the Anhang, nil without one. NullMonate names
	// its months of 0 € ("Januar und Februar 2027"), Ab the first month after
	// them ("" without one), in which Bisher is paid again.
	Plan           *abr.Zahlungsplan
	NullMonate, Ab string
	Bisher         float64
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
	if a.Aktuell && ab.Saldo.Guthaben() {
		a.verrechne(ab, m.Auszug, heute)
	}
	return a
}

// verrechne sets the Guthaben of ab off against the next Abschläge.
func (a *anschreiben) verrechne(ab *abr.Jahresabrechnung, auszug string, heute time.Time) {
	a.Bisher = ab.BisherigerAbschlag()
	p := abr.BerechneZahlungsplan(abr.ZahlungsplanVorgabe{
		Jahr: ab.Jahr, Heute: heute, Guthaben: ab.Saldo.Betrag(), Bisher: a.Bisher, Auszug: auszug,
	})
	a.Auszahlung = p.Ausgezogen
	if p.Verrechnet == 0 {
		return
	}
	a.Plan = &p
	// The months of 0 € are the first ones.
	n := 1
	for n < len(p.Monate) && p.Monate[n].Betrag == 0 {
		n++
	}
	a.NullMonate = monatsSpanne(p.Monate[0].Monat, p.Monate[n-1].Monat)
	if n < len(p.Monate) {
		a.Ab = store.MonatLabel(p.Monate[n].Monat)
	}
}

// monatsSpanne names the months from von to bis ("YYYY-MM-01"): "Januar 2027",
// "Januar und Februar 2027", "Dezember 2027 bis Februar 2028".
func monatsSpanne(von, bis string) string {
	if von == bis {
		return store.MonatLabel(von)
	}
	wort := " bis "
	if t, err := time.Parse("2006-01-02", von); err == nil && t.AddDate(0, 1, 0).Format("2006-01-02") == bis {
		wort = " und "
	}
	erster := store.MonatLabel(von)
	if von[:4] == bis[:4] {
		erster = strings.TrimSuffix(erster, " "+von[:4])
	}
	return erster + wort + store.MonatLabel(bis)
}
