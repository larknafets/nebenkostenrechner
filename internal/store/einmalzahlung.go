package store

// WirksameEinmalzahlung is the one place of the rule "an Einmalzahlung does
// not count for an owner-occupied apartment": it returns the stored
// Einmalzahlungen of the Eingabe for the rented apartments only. Every path
// that counts or shows the amount (Saldo, Monatsverlauf, Dashboard, export)
// reads it through here and never f.Einmalzahlung directly. The stored value
// stays untouched.
func WirksameEinmalzahlung(f *FixkostenEingabeDetails, apartments []Apartment) map[int64]float64 {
	out := map[int64]float64{}
	for _, a := range apartments {
		if !NewWohnungsregelnOhneHaus(a).Vermietung() {
			continue
		}
		if v, ok := f.Einmalzahlung[a.ID]; ok {
			out[a.ID] = v
		}
	}
	return out
}
