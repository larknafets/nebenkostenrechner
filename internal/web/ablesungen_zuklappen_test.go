package web

import (
	"regexp"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

func TestAblesungenListe_JahreUndZeitraumUnterDemDatum(t *testing.T) {
	db := demoSeedDB(t)
	body := ablesungGet(t, zugangBeziehung(store.RolleNichtAngemeldet, 0, []store.Recht{store.RechtAblesungenAnsehen}, nil), db, "/ablesungen", "", handleAblesungenListe)

	mustNotContain(t, body, ">Zeitraum</th>")
	mustContain(t, body, `<small class="muted zeitraum">`, "keine Vorperiode")
	jahre := regexp.MustCompile(`<details class="klapp liste-jahr"( open)?>\s*<summary><h2>Jahr (\d{4})`).FindAllStringSubmatch(body, -1)
	if len(jahre) != 4 {
		t.Fatalf("Jahre = %v, want 2023 bis 2026", jahre)
	}
	for _, j := range jahre {
		if offen := j[1] != ""; offen != (j[2] == "2026") {
			t.Errorf("Jahr %s offen = %v", j[2], offen)
		}
	}
}

// A Teilstand without Abrechnungsmonat stays visible: it belongs to the year
// of the Ablesung before it, also when its own date is in the next year.
func TestPeriodenJahre_TeilstandOhneMonat(t *testing.T) {
	jahre := periodenJahre(periodOverviewGroups([]store.PeriodSummary{
		{ID: 2, ReadingDate: "2027-01-05"},
		{ID: 1, ReadingDate: "2026-12-01", Monat: "2026-11-01"},
	}, 2))
	if len(jahre) != 1 || jahre[0].Jahr != 2026 || !jahre[0].IstLaufend || len(jahre[0].Items) != 2 {
		t.Errorf("jahre = %+v, want ein offenes Jahr 2026 mit beiden Zeilen", jahre)
	}
}
