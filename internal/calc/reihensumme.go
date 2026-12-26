package calc

// Segmentsumme is one bar segment of a Wallbox/Wärmepumpe/PV series (EUR via
// Kosten, kWh via Verbrauch).
type Segmentsumme struct {
	Farbe, Label, Einheit string
	Kosten, Verbrauch     float64
}

// Reihensumme adds up the periods of one series (all periods of a year or of
// one month). The Dashboard picks the periods and shows the result; it adds
// nothing itself. The segments keep the order and labels of the first period
// added.
type Reihensumme struct {
	EUR      float64
	Segmente []Segmentsumme
	Hat      bool // at least one period was added
}

// Add counts one period: its EUR and its segments.
func (r *Reihensumme) Add(eur float64, segs []Segmentsumme) {
	r.Hat = true
	r.EUR += eur
	if r.Segmente == nil {
		r.Segmente = make([]Segmentsumme, len(segs))
		for i, s := range segs {
			r.Segmente[i] = Segmentsumme{Farbe: s.Farbe, Label: s.Label, Einheit: s.Einheit}
		}
	}
	for i, s := range segs {
		r.Segmente[i].Kosten += s.Kosten
		r.Segmente[i].Verbrauch += s.Verbrauch
	}
}

// VerbrauchGesamt is the unrounded sum of the Verbrauch of all segments, the
// base of the percent bar widths.
func (r Reihensumme) VerbrauchGesamt() float64 {
	var sum float64
	for _, s := range r.Segmente {
		sum += s.Verbrauch
	}
	return sum
}

// Gerundet is the sum rounded to the cent (EUR, Kosten and Verbrauch of every
// segment).
func (r Reihensumme) Gerundet() Reihensumme {
	out := Reihensumme{EUR: Round2(r.EUR), Hat: r.Hat}
	if r.Segmente != nil {
		out.Segmente = make([]Segmentsumme, len(r.Segmente))
		for i, s := range r.Segmente {
			s.Kosten, s.Verbrauch = Round2(s.Kosten), Round2(s.Verbrauch)
			out.Segmente[i] = s
		}
	}
	return out
}

// SummeGerundet adds already rounded amounts (for example the months of a
// year) and rounds the sum to the cent.
func SummeGerundet(werte ...float64) float64 {
	var sum float64
	for _, w := range werte {
		sum += w
	}
	return Round2(sum)
}
