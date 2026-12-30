package store

// WirksameEinmalzahlung is the one place of the rule when an Einmalzahlung
// counts: it returns the stored Einmalzahlungen of the Eingabe for the
// apartments that have the field in its month (FixkostenMietfelder). Every path
// that counts or shows the amount (Saldo, Monatsverlauf, Dashboard, export)
// reads it through here and never f.Einmalzahlung directly. The stored value
// stays untouched.
func WirksameEinmalzahlung(f *FixkostenEingabeDetails, apartments []Apartment, mietverhaeltnisse []Mietverhaeltnis) map[int64]float64 {
	out := map[int64]float64{}
	for _, a := range apartments {
		if !FixkostenMietfelder(mietverhaeltnisse, a, f.Monat) {
			continue
		}
		if v, ok := f.Einmalzahlung[a.ID]; ok {
			out[a.ID] = v
		}
	}
	return out
}
