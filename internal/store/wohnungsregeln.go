package store

// Wohnungsregeln answers which items are visible for one apartment, given its
// Wohnungsstatus and the flags of the Haus. It is the single place of the
// Wohnungsstatus table (GLOSSARY.md); callers ask a named question instead of
// reading Status or the flags themselves.
type Wohnungsregeln struct {
	apartment Apartment
	haus      Haus
	// hatHaus is false for rules built without a Haus: the flag-dependent
	// questions then panic instead of answering as if every flag were off.
	hatHaus bool
}

// NewWohnungsregeln builds the rules for one apartment with the flags of the
// Haus. Use it whenever the caller has the Haus.
func NewWohnungsregeln(a Apartment, h Haus) Wohnungsregeln {
	return Wohnungsregeln{apartment: a, haus: h, hatHaus: true}
}

// NewWohnungsregelnOhneHaus builds the rules for callers that have no Haus
// at hand and only ask Haus-free questions (Vermietung,
// AbrechnungPVGutschrift). A question that depends on a Haus flag (AbrechnungStrom)
// panics on these rules: a programming error, not a silent "flag off".
func NewWohnungsregelnOhneHaus(a Apartment) Wohnungsregeln {
	return Wohnungsregeln{apartment: a}
}

// flags returns the Haus flags and panics if the rules were built without
// a Haus.
func (s Wohnungsregeln) flags() Haus {
	if !s.hatHaus {
		panic("store: Wohnungsregeln ohne Haus: Frage braucht die Haus-Flags")
	}
	return s.haus
}

// AbrechnungStrom reports whether the electricity of the apartment stands
// in its Jahresabrechnung. Eigennutzung: always. Vermietung: only with the
// flag "Stromverbrauch weiterberechnen", which applies to Wohnung 1 and 2 alike.
func (s Wohnungsregeln) AbrechnungStrom() bool {
	h := s.flags()
	return !s.apartment.Vermietet() || h.StromWeiterberechnen
}

// Vermietung reports whether the apartment is rented out (Wohnungsstatus
// Vermietung). It is the one question behind everything that exists for rented
// apartments only: the Abschlag and Miete in the Fixkosten form, the Miete in
// the Fixkosten detail page, the Mieteinnahmen, the Guthaben/Nachzahlung of
// the yearly card of the Dashboard (the Monatsverlauf keeps the Saldo for both)
// and the Einmalzahlung (form field, Saldo, Monatsverlauf, Dashboard, export).
// A value stored for an owner-occupied apartment stays in the database and
// counts again once the apartment is rented.
func (s Wohnungsregeln) Vermietung() bool {
	return s.apartment.Vermietet()
}

// AbrechnungPVGutschrift reports whether the PV-Gutschrift stands in the
// Jahresabrechnung: Wohnung 1 in Eigennutzung only (the Gutschrift follows its
// assignment to Wohnung 1).
func (s Wohnungsregeln) AbrechnungPVGutschrift() bool {
	return s.apartment.ID == 1 && !s.apartment.Vermietet()
}
