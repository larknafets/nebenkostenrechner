package web

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// blockKoepfe returns the text of every collapsed calculation block's heading.
func blockKoepfe(body string) string {
	var out []string
	for _, m := range regexp.MustCompile(`(?s)<details class="klapp block">\s*<summary>(.*?)</summary>`).FindAllStringSubmatch(body, -1) {
		// The help of the heading (#637) is not part of it.
		kopf := regexp.MustCompile(`(?s)<span class="hilfe-text".*?</span>|<button.*?</button>`).ReplaceAllString(m[1], "")
		out = append(out, regexp.MustCompile(`<[^>]*>|\s+`).ReplaceAllString(kopf, " "))
	}
	return regexp.MustCompile(` +`).ReplaceAllString(strings.Join(out, "|"), " ")
}

func TestAblesungDetail_RechenbloeckeZugeklapptMitErgebnis(t *testing.T) {
	db := openTestDB(t)
	id := strconv.FormatInt(sichtbarkeitAblesungen(t, db), 10)
	get := func(z *Zugang) string {
		return ablesungGet(t, z, db, "/ablesungen/"+id, id, handleAblesungDetail)
	}
	rechte := []store.Recht{store.RechtAblesungenAnsehen, store.RechtWohnung1}

	alles := get(zugangBeziehung(store.RolleMieter, 1, append([]store.Recht{store.RechtWallboxen}, rechte...), []store.Recht{store.RechtWohnung2}))
	koepfe := blockKoepfe(alles)
	for _, want := range []string{
		"Stromverbrauch und PV-Zuteilung PV ", "Stromkosten Wohnung 1: ", "Wasserkosten Wohnung 1: ",
		"Heizungskosten (70/30-Split) Wohnung 1: ", "Einspeisevergütung (PV) ", "Wohnung 2: ", "&nbsp;EUR",
	} {
		if !strings.Contains(koepfe, want) {
			t.Errorf("Überschriften %q ohne %q", koepfe, want)
		}
	}
	// Each result is a number, not only its label and unit.
	for _, muster := range []string{
		`PV gedeckt: [\d.,]+&nbsp;kWh`, `Stromkosten Wohnung 1: [\d.,]+&nbsp;EUR`, `Wasserkosten Wohnung 1: [\d.,]+&nbsp;EUR`,
		`Heizungskosten \(70/30-Split\) Wohnung 1: [\d.,]+&nbsp;EUR`, `Einspeisevergütung \(PV\) [^|]*[\d.,]+&nbsp;EUR`,
	} {
		if !regexp.MustCompile(muster).MatchString(koepfe) {
			t.Errorf("Überschriften %q ohne Zahl %q", koepfe, muster)
		}
	}
	// The meters stay open, in front of the first block.
	vorBloecken, _, _ := strings.Cut(alles, `<details class="klapp block">`)
	mustContain(t, vorBloecken, "<th>Zähler</th>")

	nurW1 := blockKoepfe(get(zugangBeziehung(store.RolleMieter, 1, rechte, nil)))
	if nurW1 == "" || strings.Contains(nurW1, "Wohnung 2") {
		t.Errorf("Überschriften für Wohnung 1: %q", nurW1)
	}
}
