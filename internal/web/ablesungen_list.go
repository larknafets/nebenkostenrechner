package web

import (
	"cmp"
	"fmt"
	"net/http"
	"strconv"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// periodListItem is one period's Abrechnungsmonat together with its
// reading date (Ablesedatum) in parentheses, as one label - the reading
// detail's "show other reading" dropdown.
type periodListItem struct {
	ID    int64
	Label string
}

// periodListItems builds one periodListItem per period.
func periodListItems(periods []store.PeriodSummary) []periodListItem {
	out := make([]periodListItem, len(periods))
	for i, p := range periods {
		out[i] = periodListItem{ID: p.ID, Label: fmt.Sprintf("%s (%s)", store.MonatLabel(p.Monat), formatDatumDE(p.ReadingDate))}
	}
	return out
}

// periodOverviewRow is one period's reading date and period (Ablesedatum/
// Zeitraum) as 2 separate values - the readings overview's table, which
// has room for its own column per field (unlike the dropdown's single-
// line option).
type periodOverviewRow struct {
	ID           int64
	ReadingDate  string
	Zeitraum     string
	IstTeilstand bool
	// FixkostenFehlen: the Fixkosteneingabe of the Abrechnungsmonat is
	// missing (calc.GrundFixkostenFehlen), a reason of its own besides the
	// Teilstand.
	FixkostenFehlen bool
}

// periodMonatGroup is every reading of one billing month (Monat, Issue
// #86), newest first - the readings overview's rowspan column (Ticket
// #83 variant B): a month with 1 reading renders a single row, a month
// with several (sub-monthly readings) spans the group under one month
// cell.
type periodMonatGroup struct {
	MonatLabel string
	Jahr       int
	Rows       []periodOverviewRow
}

// periodenJahre groups the months by year for the list's collapsible years.
func periodenJahre(gruppen []periodMonatGroup) []jahresGruppe[periodMonatGroup] {
	return gruppiereNachJahr(gruppen, func(g periodMonatGroup) int { return g.Jahr })
}

// periodOverviewGroups builds one periodMonatGroup per distinct month,
// newest first, same order/predecessor rule as periodListItems for each
// row's Zeitraum. periods must already be newest-first (store.AllPeriods'
// own order). teilstandID marks that one row IstTeilstand (Ticket #131,
// pass 0 when there's no open Teilstand) - only the newest period can
// ever be one (enforced at creation, Ticket #129), so the caller only
// needs to know that single id rather than checking every row's
// completeness.
func periodOverviewGroups(periods []store.PeriodSummary, teilstandID int64) []periodMonatGroup {
	var out []periodMonatGroup
	var currentMonat string
	for i, p := range periods {
		var zeitraum string
		if i+1 < len(periods) {
			zeitraum = fmt.Sprintf("%s–%s", formatDatumDE(periods[i+1].ReadingDate), formatDatumDE(p.ReadingDate))
		} else {
			zeitraum = "keine Vorperiode"
		}
		row := periodOverviewRow{ID: p.ID, ReadingDate: formatDatumDE(p.ReadingDate), Zeitraum: zeitraum, IstTeilstand: teilstandID != 0 && p.ID == teilstandID}

		if len(out) > 0 && p.Monat == currentMonat {
			out[len(out)-1].Rows = append(out[len(out)-1].Rows, row)
			continue
		}
		currentMonat = p.Monat
		// A Teilstand without Abrechnungsmonat belongs to the year of the
		// Ablesung before it, so it stays in the open year.
		var vorMonat string
		if i+1 < len(periods) {
			vorMonat = periods[i+1].Monat
		}
		jahr, _ := store.Abrechnungsmonat(cmp.Or(p.Monat, vorMonat, p.ReadingDate)).Jahr()
		out = append(out, periodMonatGroup{MonatLabel: store.MonatLabel(p.Monat), Jahr: jahr, Rows: []periodOverviewRow{row}})
	}
	return out
}

// markiereFixkostenFehlen sets FixkostenFehlen on the rows of the Ablesungen
// in ids: those without a (complete) Fixkosteneingabe (#359).
func markiereFixkostenFehlen(groups []periodMonatGroup, ids map[int64]bool) {
	for _, g := range groups {
		for i := range g.Rows {
			g.Rows[i].FixkostenFehlen = ids[g.Rows[i].ID]
		}
	}
}

// handleAblesungenListe lists every recorded period (Ticket #43), newest
// first, linking each to its detail view. ImportedCount/Warnings surface the
// CSV import's result (Ticket #54) - passed via query params since the app
// has no session/flash mechanism.
func handleAblesungenListe(z *Zugang) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		periods, err := store.AllPeriods(db)
		if err != nil {
			http.Error(w, "periods: "+err.Error(), http.StatusInternalServerError)
			return
		}
		teilstandID, hasOpenTeilstand, err := store.OffenerTeilstand(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !hasOpenTeilstand {
			teilstandID = 0
		}
		mietverhaeltnisse, err := store.Mietverhaeltnisse(db)
		if err != nil {
			http.Error(w, "mietverhaeltnisse: "+err.Error(), http.StatusInternalServerError)
			return
		}
		periods, ohneVorgaenger := z.Zugriff(r).sichtgrenze(mietverhaeltnisse).ablesungen(periods)

		kosten, err := calc.Load(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fixkostenFehlen := make(map[int64]bool)
		for _, p := range periods {
			if a, ok := kosten.Ablesung(p.ID); ok && a.Grund == calc.GrundFixkostenFehlen {
				fixkostenFehlen[p.ID] = true
			}
		}

		importedCount, _ := strconv.Atoi(r.URL.Query().Get("imported"))

		gruppen := periodOverviewGroups(periods, teilstandID)
		markiereFixkostenFehlen(gruppen, fixkostenFehlen)
		for _, g := range gruppen {
			for i, row := range g.Rows {
				if ohneVorgaenger[row.ID] {
					g.Rows[i].Zeitraum = "bis " + row.ReadingDate
				}
			}
		}

		data := struct {
			navData
			Aktuell       string
			Jahre         []jahresGruppe[periodMonatGroup]
			ImportedCount int
			Warnings      []string
			// Gespeichert: the saved Ablesung is one the viewer does not see.
			Gespeichert bool
		}{
			navData:       z.NavData(r),
			Aktuell:       "ablesungen",
			Jahre:         periodenJahre(gruppen),
			ImportedCount: importedCount,
			Warnings:      r.URL.Query()["warning"],
			Gespeichert:   r.URL.Query().Get(ablesungGespeichertParam) != "",
		}

		if err := ablesungenTemplate.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
