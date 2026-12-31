package web

import (
	_ "embed"
	"encoding/json"
	"html/template"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The fields Abschlag, Miete and Einmalzahlung follow the Mietverhaeltnisse
// (store.FixkostenMietfelder, #658).

//go:embed templates/fixkosten_mietfelder.js
var fixkostenMietfelderJS string

func fixkostenMietfelderScript() template.JS { return template.JS(fixkostenMietfelderJS) }

// fixkostenMietzeit are the months of one Mietverhaeltnis for the form's
// script, "YYYY-MM", Bis "" = no end. Werte is the prefill by
// Wohnungsfeld.Spalte, nil leaves the fields as they are.
type fixkostenMietzeit struct {
	Von   string            `json:"von"`
	Bis   string            `json:"bis"`
	Werte map[string]string `json:"werte"`
}

// fixkostenFeldWerte are the values of one apartment from vorlage, ready for
// value=. A value never recorded stays empty, so the required field asks for
// it, except for a field with FehltAlsNull (the Abschlag), which shows 0. The
// form "Neu" never prefills the Einmalzahlung (#557).
func fixkostenFeldWerte(vorlage *store.FixkostenEingabeDetails, apartmentID int64, neu bool) map[string]string {
	werte := map[string]string{}
	if vorlage == nil {
		return werte
	}
	for _, f := range store.Wohnungsfelder {
		if f.Leer == store.LeerPflicht || neu && f.Feld == store.FeldEinmalzahlung {
			continue
		}
		if v, ok := f.FixkostenDetail(vorlage)[apartmentID]; ok {
			werte[f.Spalte] = inputNumber(v)
		} else if f.FehltAlsNull {
			werte[f.Spalte] = inputNumber(0)
		}
	}
	return werte
}

// fixkostenMietzeiten returns the months of the apartment's Mietverhaeltnisse
// as JSON, "" without any, and the values the fields show for monat
// ("YYYY-MM"). eingaben (oldest first) prefill the form "Neu": each
// Mietverhaeltnis from its own newest one, its first month stays empty. The
// form "bearbeiten" (and "Neu" without any entry) has nil and keeps werte.
func fixkostenMietzeiten(alle []store.Mietverhaeltnis, apartmentID int64, monat string, eingaben []*store.FixkostenEingabeDetails, werte map[string]string) (string, map[string]string) {
	var zeiten []fixkostenMietzeit
	for _, m := range alle {
		if m.ApartmentID != apartmentID {
			continue
		}
		z := fixkostenMietzeit{Von: monatForInput(m.Einzug), Bis: monatForInput(m.Auszug)}
		if eingaben != nil {
			// The first match counts: the first month goes before the rest.
			zeiten = append(zeiten, fixkostenMietzeit{Von: z.Von, Bis: z.Von, Werte: map[string]string{}})
			var vorlage *store.FixkostenEingabeDetails
			for _, e := range eingaben {
				if m.Enthaelt(e.Monat) {
					vorlage = e
				}
			}
			z.Werte = fixkostenFeldWerte(vorlage, apartmentID, true)
		}
		zeiten = append(zeiten, z)
	}
	if zeiten == nil {
		return "", werte
	}
	if eingaben != nil {
		werte = map[string]string{}
		for _, z := range zeiten {
			if monat >= z.Von && (z.Bis == "" || monat <= z.Bis) {
				werte = z.Werte
				break
			}
		}
	}
	j, _ := json.Marshal(zeiten) // strings only, cannot fail
	return string(j), werte
}

// fixkostenPruefMonate are the months with a stored Abschlag, Miete or
// Einmalzahlung that fell to m with its save (#658). vorher is m before it,
// zero for a new one. eingaben are oldest first.
func fixkostenPruefMonate(eingaben []*store.FixkostenEingabeDetails, m, vorher store.Mietverhaeltnis) []fixkostenListItem {
	var out []fixkostenListItem
	for _, e := range eingaben {
		if !m.Enthaelt(e.Monat) || vorher.Einzug != "" && vorher.Enthaelt(e.Monat) {
			continue
		}
		for _, f := range store.Wohnungsfelder {
			if f.Leer == store.LeerPflicht {
				continue
			}
			if _, ok := f.FixkostenDetail(e)[m.ApartmentID]; ok {
				out = append(out, fixkostenListItem{ID: e.ID, Label: store.MonatLabel(e.Monat)})
				break
			}
		}
	}
	return out
}
