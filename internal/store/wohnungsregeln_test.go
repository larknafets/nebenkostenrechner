package store

import "testing"

// TestWohnungsregeln_AnzeigeUndErfassung covers the display and capture
// questions per Wohnungsstatus.
func TestWohnungsregeln_AnzeigeUndErfassung(t *testing.T) {
	for _, status := range []string{StatusEigennutzung, StatusVermietet} {
		vermietet := status == StatusVermietet
		// Written out from the table, not from the rule.
		wantFormular := vermietet
		wantMieteinnahmen := vermietet
		wantDetailMiete := vermietet

		s := NewWohnungsregeln(
			Apartment{ID: 1, Status: status},
			Haus{},
		)
		if got := s.FixkostenAbschlagMiete(); got != wantFormular {
			t.Errorf("%s: FixkostenAbschlagMiete=%v, want %v", status, got, wantFormular)
		}
		if got := s.Mieteinnahmen(); got != wantMieteinnahmen {
			t.Errorf("%s: Mieteinnahmen=%v, want %v", status, got, wantMieteinnahmen)
		}
		if got := s.FixkostenDetailMiete(); got != wantDetailMiete {
			t.Errorf("%s: FixkostenDetailMiete=%v, want %v", status, got, wantDetailMiete)
		}
	}
}

// TestWohnungsregelnOhneHaus pins the questions that need no Haus flags: they
// answer from the Wohnungsstatus alone, and the flag-dependent ones refuse to
// answer instead of silently assuming "flag off".
func TestWohnungsregelnOhneHaus(t *testing.T) {
	for _, status := range []string{StatusEigennutzung, StatusVermietet} {
		for _, id := range []int64{1, 2} {
			vermietet := status == StatusVermietet
			s := NewWohnungsregelnOhneHaus(Apartment{ID: id, Status: status})
			if got := s.FixkostenAbschlagMiete(); got != vermietet {
				t.Errorf("%s W%d: FixkostenAbschlagMiete=%v, want %v", status, id, got, vermietet)
			}
			if got := s.FixkostenDetailMiete(); got != vermietet {
				t.Errorf("%s W%d: FixkostenDetailMiete=%v, want %v", status, id, got, vermietet)
			}
			if got := s.Mieteinnahmen(); got != vermietet {
				t.Errorf("%s W%d: Mieteinnahmen=%v, want %v", status, id, got, vermietet)
			}
			if got, want := s.AbrechnungPVGutschrift(), !vermietet && id == 1; got != want {
				t.Errorf("%s W%d: AbrechnungPVGutschrift=%v, want %v", status, id, got, want)
			}

			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("%s W%d: AbrechnungStrom without Haus did not panic", status, id)
					}
				}()
				s.AbrechnungStrom()
			}()
		}
	}
}

// TestWohnungsregeln_Abrechnung is the Wohnungsstatus table of GLOSSARY.md at
// the seam of Wohnungsregeln: status x flag x apartment.
func TestWohnungsregeln_Abrechnung(t *testing.T) {
	for _, status := range []string{StatusEigennutzung, StatusVermietet} {
		for _, id := range []int64{1, 2} {
			for _, strom := range []bool{false, true} {
				vermietet := status == StatusVermietet
				// Written out from the table, not from the rule.
				wantStrom := !vermietet || strom
				wantPV := !vermietet && id == 1

				s := NewWohnungsregeln(
					Apartment{ID: id, Status: status},
					Haus{StromWeiterberechnen: strom},
				)
				if got := s.AbrechnungStrom(); got != wantStrom {
					t.Errorf("%s W%d strom=%v: AbrechnungStrom=%v, want %v", status, id, strom, got, wantStrom)
				}
				if got := s.AbrechnungPVGutschrift(); got != wantPV {
					t.Errorf("%s W%d strom=%v: AbrechnungPVGutschrift=%v, want %v", status, id, strom, got, wantPV)
				}
			}
		}
	}
}
