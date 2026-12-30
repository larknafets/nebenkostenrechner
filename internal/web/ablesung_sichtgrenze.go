package web

import (
	"database/sql"
	"slices"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// ablesung_sichtgrenze.go applies the Sichtgrenze (#647) to the Ablesungen.

// ablesungsMonat is the month alle[i] counts with in the Sichtgrenze.
func ablesungsMonat(alle []store.PeriodSummary, i int) string {
	if alle[i].Monat != "" {
		return alle[i].Monat
	}
	var vor string
	if i+1 < len(alle) {
		vor = alle[i+1].Monat
	}
	datum, _ := time.Parse("2006-01-02", alle[i].ReadingDate) // unreadable: the oldest month
	return string(store.VorbelegterMonat(datum, store.Abrechnungsmonat(vor)))
}

// ablesungen trims alle (newest first, as store.AllPeriods) to what g shows.
// ohneVorgaenger marks those whose Vorperiode is hidden: not even its date may
// be named. A Teilstand without Abrechnungsmonat counts with the month the
// form would preassign, so a handover reading belongs to the former tenants.
func (g sichtgrenze) ablesungen(alle []store.PeriodSummary) (sichtbar []store.PeriodSummary, ohneVorgaenger map[int64]bool) {
	ohneVorgaenger = map[int64]bool{}
	for i, p := range alle {
		if !g.zeigt(ablesungsMonat(alle, i)) {
			continue
		}
		sichtbar = append(sichtbar, p)
		ohneVorgaenger[p.ID] = i+1 < len(alle) && !g.zeigt(ablesungsMonat(alle, i+1))
	}
	return sichtbar, ohneVorgaenger
}

// ablesungVerborgen reports whether the Ablesung id is hidden from z.
func ablesungVerborgen(db *sql.DB, z Zugriff, id int64) (bool, error) {
	mietverhaeltnisse, err := store.Mietverhaeltnisse(db)
	if err != nil {
		return false, err
	}
	alle, err := store.AllPeriods(db)
	if err != nil {
		return false, err
	}
	sichtbar, _ := z.sichtgrenze(mietverhaeltnisse).ablesungen(alle)
	return !slices.ContainsFunc(sichtbar, func(p store.PeriodSummary) bool { return p.ID == id }), nil
}
