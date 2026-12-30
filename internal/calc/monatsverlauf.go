package calc

import "sort"

// The Monatsverlauf of one apartment: per Abrechnungsmonat the consumption
// costs of all Ablesungen of the month, the Fixkosten, the Nebenkostenabschlag
// and the PV-Gutschrift, accumulated to a running balance. The Dashboard and
// the Jahresabrechnung both read it with the same Posten, so what counts in the
// balance is decided here once.

// MonatsKosten is one Ablesung's Verbrauchskosten for its Abrechnungsmonat
// ("YYYY-MM-01"). Several Ablesungen may share a month.
type MonatsKosten struct {
	Monat  string
	Kosten Kosten
}

// MonatsFixkosten is the Fixkosteneingabe of an Abrechnungsmonat: its result
// and the Nebenkostenabschlag per apartment id (a missing entry is no value
// recorded, counts as 0).
type MonatsFixkosten struct {
	Monat    string
	Ergebnis *FixkostenErgebnis
	Abschlag map[int64]float64
	// Einmalzahlung is the one-off payment per apartment id, already reduced
	// to the effective ones (store.WirksameEinmalzahlung), nil for none.
	Einmalzahlung map[int64]float64
}

// Posten says which items count for the apartment: the passed-on electricity,
// the PV-Gutschrift and which Kostenpositionen of the Fixkosten. The Wallbox
// share always counts (#567). Dashboard and Jahresabrechnung count what the
// Abrechnung shows (Wohnungsstatus, Umlagefähig, #653).
type Posten struct {
	Strom, PVGutschrift bool
	// OhneStrom reports the months whose electricity does not count although
	// Strom is set, nil none.
	OhneStrom func(monat string) bool
	// Fixkosten reports whether the Kostenposition with the given key counts,
	// nil counts all.
	Fixkosten func(key string) bool
	// FixkostenJeLogik rounds the Fixkosten per Logik group to the cent before
	// summing, like the bars of the Dashboard show them. Otherwise the
	// unrounded positions are summed.
	FixkostenJeLogik bool
	// Sonderkosten are the amounts of the apartment (SonderkostenMonate) that
	// count: an extra item beside the Fixkosten, summed into the month's
	// Fixkosten. The Wohnungsstatus does not decide, nil counts none.
	Sonderkosten []MonatsSonderkosten
}

// ZaehltStrom reports whether the electricity of monat counts.
func (p Posten) ZaehltStrom(monat string) bool {
	return p.Strom && (p.OhneStrom == nil || !p.OhneStrom(monat))
}

// ZaehltFix reports whether the Kostenposition with the given key counts.
func (p Posten) ZaehltFix(key string) bool { return p.Fixkosten == nil || p.Fixkosten(key) }

// Monatswert is the value of one Abrechnungsmonat. The sums are not rounded.
type Monatswert struct {
	Monat string
	// Verbrauch is Heizung plus Wasser plus Wallbox plus, per Posten, Strom,
	// summed over the month's Ablesungen. HatVerbrauch is false for a month
	// without a computable Ablesung.
	Verbrauch    float64
	HatVerbrauch bool
	// Fixkosten and Abschlag come from the month's Fixkosteneingabe,
	// HatFixkosten is false for a month without one.
	Fixkosten, Abschlag float64
	HatFixkosten        bool
	// HatSonderkosten is true for a month with a counting Sonderkosten entry,
	// its amount is part of Fixkosten. A month with nothing else still has a
	// value.
	HatSonderkosten bool
	// Gutschrift is the PV-Gutschrift, 0 if it is not part of the Posten.
	Gutschrift float64
	// Einmalzahlung is the month's one-off payment, 0 for none.
	Einmalzahlung float64
}

// Monatswerte folds the Ablesungen and Fixkosteneingaben into one value per
// Abrechnungsmonat for apartmentID, oldest month first. A month with neither
// has no value. If a month has several Fixkosteneingaben the first one given
// counts.
func Monatswerte(apartmentID int64, kosten []MonatsKosten, fixkosten []MonatsFixkosten, p Posten) []Monatswert {
	byMonat := map[string]*Monatswert{}
	wert := func(monat string) *Monatswert {
		w, ok := byMonat[monat]
		if !ok {
			w = &Monatswert{Monat: monat}
			byMonat[monat] = w
		}
		return w
	}

	for _, k := range kosten {
		w := wert(k.Monat)
		anteil := k.Kosten.Anteil(apartmentID)
		w.HatVerbrauch = true
		w.Verbrauch += anteil.HeizungKosten + anteil.WasserKosten + anteil.WallboxKosten
		if p.ZaehltStrom(k.Monat) {
			w.Verbrauch += anteil.StromKosten
		}
		if p.PVGutschrift {
			w.Gutschrift += anteil.PVGutschrift
		}
	}
	for _, f := range fixkosten {
		w := wert(f.Monat)
		if w.HatFixkosten {
			continue
		}
		w.HatFixkosten = true
		w.Abschlag = f.Abschlag[apartmentID]
		w.Einmalzahlung = f.Einmalzahlung[apartmentID]
		if f.Ergebnis != nil {
			jeLogik := map[string]float64{}
			for _, pos := range f.Ergebnis.Positionen {
				if p.ZaehltFix(pos.Key) {
					w.Fixkosten += pos.KostenFor(apartmentID)
					jeLogik[pos.Logik] += pos.KostenFor(apartmentID)
				}
			}
			if p.FixkostenJeLogik {
				w.Fixkosten = 0
				for _, kosten := range jeLogik {
					w.Fixkosten += Round2(kosten)
				}
			}
		}
	}

	// After the Fixkosten: FixkostenJeLogik recomputes the month's sum.
	for _, s := range p.Sonderkosten {
		w := wert(s.Monat)
		w.HatSonderkosten = true
		w.Fixkosten += s.Betrag
	}

	out := make([]Monatswert, 0, len(byMonat))
	for _, w := range byMonat {
		out = append(out, *w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Monat < out[j].Monat })
	return out
}

// Monatszeile is one month of a Verlauf: the values rounded to the cent and
// the running balance after the month.
type Monatszeile struct {
	Monat                                                     string
	Verbrauch, Fixkosten, Abschlag, Gutschrift, Einmalzahlung float64
	// Saldo is the running balance (Abschlag plus Einmalzahlung plus Gutschrift minus Verbrauch
	// and Fixkosten) from the first month, starting at the Übertrag.
	Saldo float64
}

// Verlauf accumulates the balance over werte (oldest first), starting at
// uebertrag. Every part is rounded to the cent first, then the months are
// accumulated with Saldoverlauf. It returns the lines and the Endsaldo, which
// is uebertrag for no months.
func Verlauf(uebertrag float64, werte []Monatswert) (zeilen []Monatszeile, endsaldo float64) {
	zeilen = make([]Monatszeile, len(werte))
	reihe := make([]SaldoMonat, len(werte))
	for i, w := range werte {
		z := Monatszeile{Monat: w.Monat, Verbrauch: Round2(w.Verbrauch), Fixkosten: Round2(w.Fixkosten), Abschlag: Round2(w.Abschlag), Gutschrift: Round2(w.Gutschrift), Einmalzahlung: Round2(w.Einmalzahlung)}
		zeilen[i] = z
		reihe[i] = SaldoMonat{Abschlag: z.Abschlag, Kosten: z.Fixkosten + z.Verbrauch, Gutschrift: z.Gutschrift, Einmalzahlung: z.Einmalzahlung}
	}
	saldi, endsaldo := Saldoverlauf(uebertrag, reihe)
	for i := range zeilen {
		zeilen[i].Saldo = saldi[i]
	}
	return zeilen, endsaldo
}
