package web

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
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
	// Wahl is the choice of a new Abschlag, nil while it is not offered (#707).
	// Neu is the chosen amount, 0 without the Häkchen.
	Wahl *abschlagWahl
	Neu  float64
	// Plan is the Zahlungsplan of the Anhang, nil without one. Spannen are its
	// months by amount while a Guthaben is set off, Bisher the Abschlag paid so
	// far.
	Plan    *abr.Zahlungsplan
	Spannen []planSpanne
	Bisher  float64
}

// abschlagWahl is the choice of a new Abschlag above the Abrechnung. It stands
// in the address of the page (neu, betrag, ab) and is not stored.
type abschlagWahl struct {
	// Mit is the Häkchen, Betrag and Starts are only set with it.
	Mit      bool
	Betrag   int
	Starts   []startMonat
	Rechnung string
}

// startMonat is one month the new Abschlag can apply from. Wert is "" for the
// earliest, so that a new Betrag moves the start along until a later one is
// chosen.
type startMonat struct {
	Wert, Monat string
	Gewaehlt    bool
}

// neuesAnschreiben is the letter to the tenants of m about ab, printed heute.
// letztesJahr is the last closed year, v the Vorschlag of the page or nil, wahl
// the query with the choice of a new Abschlag. ab needs a Saldo.
func neuesAnschreiben(ab *abr.Jahresabrechnung, m store.Mietverhaeltnis, haus store.Haus, v *abr.Vorschlag, wahl url.Values, letztesJahr int, heute time.Time) *anschreiben {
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
	if a.Aktuell {
		a.plane(ab, m, v, wahl, heute)
	}
	return a
}

// plane sets the Guthaben of ab off against the next Abschläge, and announces a
// new one if the page offers it and the Häkchen is set.
func (a *anschreiben) plane(ab *abr.Jahresabrechnung, m store.Mietverhaeltnis, v *abr.Vorschlag, wahl url.Values, heute time.Time) {
	a.Bisher = ab.BisherigerAbschlag()
	vorgabe := abr.ZahlungsplanVorgabe{Jahr: ab.Jahr, Heute: heute, Bisher: a.Bisher, Auszug: m.Auszug}
	if ab.Saldo.Guthaben() {
		vorgabe.Guthaben = ab.Saldo.Betrag()
	}
	// A new Abschlag needs a Vorschlag and a running tenancy.
	angeboten := v != nil && v.Betrag >= 1 && m.Enthaelt(heute.Format("2006-01")+"-01")
	mit := angeboten && wahl.Get("neu") != "0"
	betrag := 0
	if mit {
		var err error
		if betrag, err = strconv.Atoi(wahl.Get("betrag")); err != nil || betrag < 1 {
			betrag = int(v.Betrag)
		}
		vorgabe.Neu, vorgabe.Start = float64(betrag), wahl.Get("ab")
	}
	p := abr.BerechneZahlungsplan(vorgabe)
	if a.Auszahlung = p.Ausgezogen; p.Ausgezogen {
		return
	}
	a.Neu = vorgabe.Neu
	if angeboten {
		a.Wahl = &abschlagWahl{Mit: mit, Betrag: betrag, Rechnung: rechnung(vorgabe, p)}
		for _, pm := range p.Monate {
			if !mit || pm.Monat < p.Fruehester {
				continue
			}
			start := startMonat{Wert: pm.Monat, Monat: pm.Monat, Gewaehlt: pm.Monat == p.Start}
			if pm.Monat == p.Fruehester {
				start.Wert = ""
			}
			a.Wahl.Starts = append(a.Wahl.Starts, start)
		}
	}
	if mit || p.Verrechnet > 0 {
		a.Plan = &p
	}
	if p.Verrechnet > 0 {
		a.Spannen = planSpannen(p.Monate)
	}
}

// planSpanne is a run of months of a Zahlungsplan with the same amount. Offen
// marks the last one if something is paid in it: it goes on.
type planSpanne struct {
	Von, Bis string
	Betrag   float64
	Offen    bool
}

// Monate names the months of the run with their year.
func (s planSpanne) Monate() string { return monatsSpanne(s.Von, s.Bis, true) }

func planSpannen(monate []abr.PlanMonat) []planSpanne {
	var out []planSpanne
	for _, m := range monate {
		if n := len(out); n > 0 && out[n-1].Betrag == m.Betrag {
			out[n-1].Bis = m.Monat
			continue
		}
		out = append(out, planSpanne{Von: m.Monat, Bis: m.Monat, Betrag: m.Betrag})
	}
	if n := len(out); n > 0 {
		out[n-1].Offen = out[n-1].Betrag > 0
	}
	return out
}

// rechnung says under the choice which amount is paid when and why. The months
// stand without their year: the plan has twelve at most.
func rechnung(v abr.ZahlungsplanVorgabe, p abr.Zahlungsplan) string {
	nullMonate := func(monate []abr.PlanMonat) (n int) {
		for _, m := range monate {
			if m.Betrag == 0 {
				n++
			}
		}
		return n
	}
	anzahl := func(n int) string {
		if n == 1 {
			return "1 Monat"
		}
		return fmt.Sprintf("%d Monate", n)
	}
	frei := nullMonate(p.Monate)
	// teiler is the amount the Guthaben is divided by.
	teiler := v.Bisher
	if v.Neu > 0 {
		teiler = v.Neu
	}
	var saetze []string
	switch spaeter := p.Start > p.Fruehester; {
	case v.Guthaben <= 0 || teiler <= 0:
	// More than the months of the plan take: their number is no quotient.
	case !spaeter && p.Rest >= teiler:
		saetze = append(saetze, fmt.Sprintf("%s € Guthaben decken alle Monate des Plans (%d × %s € = %s €).",
			formatKurzDE(v.Guthaben), frei, formatKurzDE(teiler), formatKurzDE(p.Verrechnet)))
	case !spaeter:
		wort := "volle Monate"
		if frei == 1 {
			wort = "voller Monat"
		}
		saetze = append(saetze, fmt.Sprintf("%s € Guthaben ÷ %s € = %d %s (%s €).",
			formatKurzDE(v.Guthaben), formatKurzDE(teiler), frei, wort, formatKurzDE(p.Verrechnet)))
	default:
		start := slices.IndexFunc(p.Monate, func(m abr.PlanMonat) bool { return m.Monat == p.Start })
		davor := p.Monate[start-1].Monat
		vorher := nullMonate(p.Monate[:start])
		danach := frei - vorher
		ab := monatsSpanne(p.Start, p.Start, false)
		betrag := formatKurzDE(calc.Round2(float64(danach) * v.Neu))
		switch v.Bisher {
		// Without a bisheriger Abschlag the months before use nothing up.
		case 0:
			if danach > 0 {
				saetze = append(saetze, fmt.Sprintf("Ab %s deckt das Guthaben %s mit %s € (%s €).", ab, anzahl(danach), formatKurzDE(v.Neu), betrag))
			}
		default:
			satz := fmt.Sprintf("Bis %s gilt noch %s €, davon deckt das Guthaben %s (%s €)",
				monatsSpanne(davor, davor, false), formatKurzDE(v.Bisher), anzahl(vorher), formatKurzDE(calc.Round2(float64(vorher)*v.Bisher)))
			if danach > 0 {
				satz += fmt.Sprintf(", ab %s mit %s € noch %s (%s €)", ab, formatKurzDE(v.Neu), anzahl(danach), betrag)
			}
			saetze = append(saetze, satz+".")
		}
	}
	var teile []string
	for _, s := range planSpannen(p.Monate) {
		monate := monatsSpanne(s.Von, s.Bis, false)
		if s.Offen {
			monate = "ab " + monatsSpanne(s.Von, s.Von, false)
		}
		teile = append(teile, monate+" "+formatKurzDE(s.Betrag)+" €")
	}
	kette := strings.Join(teile, ", ") + "."
	if rest, ok := strings.CutPrefix(kette, "ab "); ok {
		kette = "Ab " + rest
	}
	saetze = append(saetze, kette)
	if v.Guthaben > 0 && p.Rest > 0 {
		saetze = append(saetze, "Rest "+formatKurzDE(p.Rest)+" € geht in die nächste Abrechnung.")
	}
	return strings.Join(saetze, " ")
}

// monatsSpanne names the months from von to bis ("YYYY-MM-01"): "Januar 2027",
// "Januar und Februar 2027", "Dezember 2027 bis Februar 2028", without mitJahr
// "Januar und Februar".
func monatsSpanne(von, bis string, mitJahr bool) string {
	name := func(monat string, mitJahr bool) string {
		if mitJahr {
			return store.MonatLabel(monat)
		}
		return strings.TrimSuffix(store.MonatLabel(monat), " "+monat[:4])
	}
	if von == bis {
		return name(von, mitJahr)
	}
	wort := " bis "
	if t, err := time.Parse("2006-01-02", von); err == nil && t.AddDate(0, 1, 0).Format("2006-01-02") == bis {
		wort = " und "
	}
	return name(von, mitJahr && von[:4] != bis[:4]) + wort + name(bis, mitJahr)
}
