package abrechnung

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// vollePeriode is a complete Ablesung (every meter, prices, Personen).
func vollePeriode(id int64, datum, monat string) *store.LatestPeriod {
	readings := make(map[string]float64, len(store.MeterKeys))
	for _, k := range store.MeterKeys {
		readings[k] = 0
	}
	return &store.LatestPeriod{
		ID: id, ReadingDate: datum, Monat: monat,
		Readings: readings,
	}
}

// teilstandPeriode is an Ablesung with only the date and Abrechnungsmonat.
func teilstandPeriode(id int64, datum, monat string) *store.LatestPeriod {
	return &store.LatestPeriod{ID: id, ReadingDate: datum, Monat: monat, Readings: map[string]float64{}}
}

func monatKey(jahr int, m time.Month) string {
	return time.Date(jahr, m, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}

// monatlichePerioden returns one complete Ablesung per month from von to
// bis (inclusive, first of month), reading date the 28th, ids from startID.
func monatlichePerioden(startID int64, vonJahr int, vonMonat time.Month, bisJahr int, bisMonat time.Month) []*store.LatestPeriod {
	var out []*store.LatestPeriod
	id := startID
	for m := time.Date(vonJahr, vonMonat, 1, 0, 0, 0, 0, time.UTC); !m.After(time.Date(bisJahr, bisMonat, 1, 0, 0, 0, 0, time.UTC)); m = m.AddDate(0, 1, 0) {
		out = append(out, vollePeriode(id, m.Format("2006-01")+"-28", m.Format("2006-01-02")))
		id++
	}
	return out
}

// volleEingabe is a Fixkosteneingabe with all four prices.
func volleEingabe(id int64, monat string) *store.FixkostenEingabeDetails {
	return &store.FixkostenEingabeDetails{
		ID: id, Monat: monat,
		Strompreis: store.Float64(0.22), FrischwasserPreis: store.Float64(1.46),
		AbwasserPreis: store.Float64(4.87), EinspeisungPreis: store.Float64(0.08),
	}
}

func eingabenFuer(jahr int, von, bis time.Month) []*store.FixkostenEingabeDetails {
	var out []*store.FixkostenEingabeDetails
	for m := von; m <= bis; m++ {
		out = append(out, volleEingabe(int64(jahr*100)+int64(m), monatKey(jahr, m)))
	}
	return out
}

func stammdatenOK() ([]store.Apartment, store.Haus) {
	return []store.Apartment{
		{ID: 1, Name: "Wohnung 1", QM: 88, FlurstueckGroesse: 600, Status: store.StatusEigennutzung},
		{ID: 2, Name: "Wohnung 2", QM: 42, FlurstueckGroesse: 400, Status: store.StatusVermietet, MieterName: "Erika Beispiel", MieterAnschrift: "Beispielweg 1\n12345 Musterstadt"},
	}, store.Haus{
		StromWeiterberechnen: true, HeizungWaermeGewichtung: 0.7,
		VermieterName: "Max Mustermann", VermieterAnschrift: "Hauptstraße 5", ObjektAnschrift: "Beispielweg 1",
	}
}

func maengelTexte(p Pruefung) []string {
	out := make([]string, len(p.Maengel))
	for i, m := range p.Maengel {
		out[i] = m.Text
	}
	return out
}

func arten(p Pruefung) []MangelArt {
	out := make([]MangelArt, len(p.Maengel))
	for i, m := range p.Maengel {
		out[i] = m.Art
	}
	return out
}

// vollesJahrDaten is a complete 2027 with the Ausgangsstand at 2026-12-28.
func vollesJahrDaten() Daten {
	apartments, haus := stammdatenOK()
	periods := monatlichePerioden(1, 2026, time.December, 2027, time.December)
	return Daten{Periods: periods, Eingaben: eingabenFuer(2027, time.January, time.December), Apartments: apartments, Haus: haus}
}

func TestPruefeAbrechnung_VollesJahrAbrechenbar(t *testing.T) {
	got, err := Pruefe(vollesJahrDaten(), 2027, GanzesJahr, 2)
	if err != nil {
		t.Fatalf("Pruefe: %v", err)
	}
	if !got.Abrechenbar() {
		t.Fatalf("Maengel = %v, want none", maengelTexte(got))
	}
	z := got.Zeitraum
	if z == nil || z.TeilJahr || z.Zusatz != "" {
		t.Fatalf("Zeitraum = %+v, want a full year without Zusatz", z)
	}
	if z.Von.Format("2006-01-02") != "2027-01-01" || z.Bis.Format("2006-01-02") != "2027-12-31" {
		t.Errorf("Zeitraum = %s bis %s, want 2027-01-01 bis 2027-12-31", z.Von.Format("2006-01-02"), z.Bis.Format("2006-01-02"))
	}
}

// A missing Nebenkostenabschlag is not part of the data the check reads at
// all (it counts as 0), so a year without any Abschlag is still abrechenbar:
// vollesJahrDaten carries no Abschläge.
func TestPruefeAbrechnung_FehlenderAbschlagIstKeinMangel(t *testing.T) {
	got, _ := Pruefe(vollesJahrDaten(), 2027, GanzesJahr, 2)
	for _, m := range got.Maengel {
		if strings.Contains(strings.ToLower(m.Text), "abschlag") {
			t.Errorf("unexpected finding about the Abschlag: %q", m.Text)
		}
	}
}

func TestPruefeAbrechnung_AblesungUndFixkosten(t *testing.T) {
	d := vollesJahrDaten()
	// Juni: no Ablesung. Dezember: only a Teilstand (replace the complete one).
	var periods []*store.LatestPeriod
	for _, p := range d.Periods {
		switch p.Monat {
		case "2027-06-01":
			continue
		case "2027-12-01":
			p = teilstandPeriode(p.ID, p.ReadingDate, p.Monat)
		}
		periods = append(periods, p)
	}
	d.Periods = periods
	// November: no Fixkosteneingabe. Februar: two.
	var eingaben []*store.FixkostenEingabeDetails
	for _, e := range d.Eingaben {
		if e.Monat == "2027-11-01" {
			continue
		}
		eingaben = append(eingaben, e)
	}
	eingaben = append(eingaben, volleEingabe(999, "2027-02-01"))
	d.Eingaben = eingaben

	got, err := Pruefe(d, 2027, GanzesJahr, 2)
	if err != nil {
		t.Fatalf("Pruefe: %v", err)
	}
	want := []string{
		"Ablesung fehlt: Juni 2027",
		"Ablesung ist ein Teilstand: Dezember 2027",
		"Mehr als eine Fixkosteneingabe: Februar 2027",
		"Fixkosteneingabe fehlt: November 2027",
	}
	if fmt.Sprint(maengelTexte(got)) != fmt.Sprint(want) {
		t.Fatalf("Maengel = %v, want %v", maengelTexte(got), want)
	}
	wantArten := []MangelArt{MangelAblesungFehlt, MangelAblesungTeilstand, MangelFixkostenMehrfach, MangelFixkostenFehlt}
	if fmt.Sprint(arten(got)) != fmt.Sprint(wantArten) {
		t.Errorf("Arten = %v, want %v", arten(got), wantArten)
	}

	// Each finding links to where it is fixed.
	wantPfade := []string{"/ablesungen/neu", "/ablesungen/" + fmt.Sprint(d.Periods[len(d.Periods)-1].ID) + "/bearbeiten", "/fixkosten", "/fixkosten/neu"}
	for i, m := range got.Maengel {
		if m.Pfad != wantPfade[i] || m.Aktion == "" {
			t.Errorf("Mangel %d (%s): Pfad=%q Aktion=%q, want Pfad %q and an Aktion", i, m.Text, m.Pfad, m.Aktion, wantPfade[i])
		}
	}
}

// A Teilstand next to a complete Ablesung of the same month is no finding:
// the complete one counts, the Teilstand never does.
func TestPruefeAbrechnung_TeilstandNebenVollstaendigerAblesungIstKeinMangel(t *testing.T) {
	d := vollesJahrDaten()
	d.Periods = append(d.Periods, teilstandPeriode(500, "2027-12-30", "2027-12-01"))
	got, _ := Pruefe(d, 2027, GanzesJahr, 2)
	if !got.Abrechenbar() {
		t.Errorf("Maengel = %v, want none", maengelTexte(got))
	}
}

// Einzug im September: the first Ablesung (15 Sep) is the Ausgangsstand.
func ersteJahrDaten() Daten {
	apartments, haus := stammdatenOK()
	periods := []*store.LatestPeriod{vollePeriode(1, "2026-09-15", "2026-09-01")}
	periods = append(periods, monatlichePerioden(2, 2026, time.October, 2026, time.December)...)
	return Daten{Periods: periods, Eingaben: eingabenFuer(2026, time.October, time.December), Apartments: apartments, Haus: haus}
}

func TestPruefeAbrechnung_ErstesErfassungsjahr(t *testing.T) {
	got, err := Pruefe(ersteJahrDaten(), 2026, GanzesJahr, 2)
	if err != nil {
		t.Fatalf("Pruefe: %v", err)
	}
	if !got.Abrechenbar() {
		t.Fatalf("Maengel = %v, want none: no Fixkosteneingabe is needed in September, the month of the first Ablesung", maengelTexte(got))
	}
	z := got.Zeitraum
	if !z.TeilJahr || z.Von.Format("2006-01-02") != "2026-09-15" || z.Bis.Format("2006-01-02") != "2026-12-31" {
		t.Errorf("Zeitraum = %+v, want a Teiljahr from 2026-09-15 to 2026-12-31", z)
	}
	if !strings.Contains(z.Zusatz, "Fixkosten und Vorauszahlungen ab Oktober 2026") {
		t.Errorf("Zusatz = %q, want it to say Fixkosten und Vorauszahlungen ab Oktober 2026", z.Zusatz)
	}

	t.Run("Fixkosteneingabe im ersten Monat ist erlaubt", func(t *testing.T) {
		d := ersteJahrDaten()
		d.Eingaben = append(d.Eingaben, volleEingabe(1, "2026-09-01"))
		got, _ := Pruefe(d, 2026, GanzesJahr, 2)
		if !got.Abrechenbar() {
			t.Errorf("Maengel = %v, want none", maengelTexte(got))
		}
		// It counts, so the sentence names September (#698).
		if !strings.Contains(got.Zeitraum.Zusatz, "Fixkosten und Vorauszahlungen ab September 2026") {
			t.Errorf("Zusatz = %q", got.Zeitraum.Zusatz)
		}
	})
	t.Run("beim Einzug im ersten Monat ist die Eingabe Pflicht", func(t *testing.T) {
		d := ersteJahrDaten()
		d.Apartments[1].MieterSeit = "2026-09-01"
		got, _ := Pruefe(d, 2026, GanzesJahr, 2)
		if fmt.Sprint(maengelTexte(got)) != "[Fixkosteneingabe fehlt: September 2026]" {
			t.Errorf("Maengel = %v, want Fixkosteneingabe fehlt: September 2026", maengelTexte(got))
		}
		if !strings.Contains(got.Zeitraum.Zusatz, "ab September 2026") {
			t.Errorf("Zusatz = %q", got.Zeitraum.Zusatz)
		}
	})
	t.Run("zwei Eingaben im ersten Monat sind mehrdeutig", func(t *testing.T) {
		d := ersteJahrDaten()
		d.Eingaben = append(d.Eingaben, volleEingabe(1, "2026-09-01"), volleEingabe(2, "2026-09-01"))
		got, _ := Pruefe(d, 2026, GanzesJahr, 2)
		if fmt.Sprint(maengelTexte(got)) != "[Mehr als eine Fixkosteneingabe: September 2026]" {
			t.Errorf("Maengel = %v, want the duplicate September entry", maengelTexte(got))
		}
	})
	t.Run("ab dem Folgemonat ist die Eingabe Pflicht", func(t *testing.T) {
		d := ersteJahrDaten()
		d.Eingaben = d.Eingaben[1:] // drop October
		got, _ := Pruefe(d, 2026, GanzesJahr, 2)
		if fmt.Sprint(maengelTexte(got)) != "[Fixkosteneingabe fehlt: Oktober 2026]" {
			t.Errorf("Maengel = %v, want Fixkosteneingabe fehlt: Oktober 2026", maengelTexte(got))
		}
	})
	t.Run("die erste Ablesung muss vollstaendig sein", func(t *testing.T) {
		d := ersteJahrDaten()
		d.Periods[0] = teilstandPeriode(1, "2026-09-15", "2026-09-01")
		got, _ := Pruefe(d, 2026, GanzesJahr, 2)
		if fmt.Sprint(maengelTexte(got)) != "[Ablesung ist ein Teilstand: September 2026]" {
			t.Errorf("Maengel = %v, want the Teilstand in September", maengelTexte(got))
		}
	})
	t.Run("Folgejahr ist wieder ein volles Jahr", func(t *testing.T) {
		d := ersteJahrDaten()
		d.Periods = append(d.Periods, monatlichePerioden(10, 2027, time.January, 2027, time.December)...)
		d.Eingaben = append(d.Eingaben, eingabenFuer(2027, time.January, time.December)...)
		got, _ := Pruefe(d, 2027, GanzesJahr, 2)
		if !got.Abrechenbar() || got.Zeitraum.TeilJahr || got.Zeitraum.Von.Format("2006-01-02") != "2027-01-01" {
			t.Errorf("2027: Maengel %v, Zeitraum %+v, want abrechenbar and a full year", maengelTexte(got), got.Zeitraum)
		}
	})
}

func TestPruefeAbrechnung_KeinZeitraum(t *testing.T) {
	apartments, haus := stammdatenOK()

	t.Run("noch keine Ablesung", func(t *testing.T) {
		got, _ := Pruefe(Daten{Apartments: apartments, Haus: haus}, 2027, GanzesJahr, 2)
		if got.Zeitraum != nil || fmt.Sprint(arten(got)) != fmt.Sprint([]MangelArt{MangelKeinZeitraum}) {
			t.Fatalf("got Zeitraum %+v, Arten %v, want no Zeitraum and one kein_zeitraum", got.Zeitraum, arten(got))
		}
		if m := got.Maengel[0]; !m.HatZiel() || m.Pfad != "/ablesungen/neu" {
			t.Errorf("finding: Pfad %q, want a link to /ablesungen/neu (the first Ablesung can be entered)", m.Pfad)
		}
	})
	t.Run("Jahr vor der ersten Ablesung", func(t *testing.T) {
		d := ersteJahrDaten()
		got, _ := Pruefe(d, 2025, GanzesJahr, 2)
		if got.Zeitraum != nil || len(got.Maengel) != 1 || !strings.Contains(got.Maengel[0].Text, "Für 2025 gibt es keine Daten") {
			t.Fatalf("got Zeitraum %+v, Maengel %v, want no Zeitraum and the 2025 message", got.Zeitraum, maengelTexte(got))
		}
		// Nothing can be entered or corrected for such a year, so there is
		// deliberately no link (PR #174 review).
		if m := got.Maengel[0]; m.HatZiel() || m.Aktion != "" {
			t.Errorf("finding %q has Pfad %q and Aktion %q, want none: it is not fixable in the app", m.Text, m.Pfad, m.Aktion)
		}
	})
	t.Run("ungueltiges Datum der ersten Ablesung verlinkt die Ablesung", func(t *testing.T) {
		d := ersteJahrDaten()
		d.Periods[0].ReadingDate = "kaputt"
		got, _ := Pruefe(d, 2026, GanzesJahr, 2)
		if got.Zeitraum != nil || len(got.Maengel) != 1 || !strings.Contains(got.Maengel[0].Text, "kaputt") {
			t.Fatalf("got Zeitraum %+v, Maengel %v, want no Zeitraum and the invalid-date message", got.Zeitraum, maengelTexte(got))
		}
		m := got.Maengel[0]
		if !m.HatZiel() || m.Pfad != "/ablesungen/1/bearbeiten" || m.Aktion != "Eingabe korrigieren" {
			t.Errorf("finding: Pfad %q Aktion %q, want a link to /ablesungen/1/bearbeiten labelled Eingabe korrigieren", m.Pfad, m.Aktion)
		}
	})
	t.Run("laufendes Jahr nennt die fehlenden Monate", func(t *testing.T) {
		d := ersteJahrDaten()
		got, _ := Pruefe(d, 2027, GanzesJahr, 2)
		if got.Abrechenbar() {
			t.Fatal("2027 without any data is abrechenbar, want findings")
		}
		if got.Maengel[0].Text != "Ablesung fehlt: Januar 2027" {
			t.Errorf("first finding = %q, want Ablesung fehlt: Januar 2027", got.Maengel[0].Text)
		}
	})
}

func TestPruefeAbrechnung_Stammdaten(t *testing.T) {
	run := func(mut func(a []store.Apartment, h *store.Haus), apartmentID int64) []string {
		d := vollesJahrDaten()
		mut(d.Apartments, &d.Haus)
		got, err := Pruefe(d, 2027, GanzesJahr, apartmentID)
		if err != nil {
			t.Fatalf("Pruefe: %v", err)
		}
		for _, m := range got.Maengel {
			if m.Art != MangelStammdaten || m.Pfad != "/stammdaten" {
				t.Errorf("finding %q: Art %q Pfad %q, want a Stammdaten finding linking /stammdaten", m.Text, m.Art, m.Pfad)
			}
		}
		return maengelTexte(got)
	}

	t.Run("alles leer bei vermieteter Wohnung", func(t *testing.T) {
		got := run(func(a []store.Apartment, h *store.Haus) {
			*h = store.Haus{}
			a[0].QM, a[1].QM = 0, 0
			a[1].MieterName, a[1].MieterAnschrift = "", ""
		}, 2)
		want := []string{
			"Name der Vermieter:innen fehlt", "Anschrift der Vermieter:innen fehlt", "Anschrift des Objekts fehlt",
			"Wohnungsgröße von Wohnung 1 fehlt (muss größer als 0 sein)", "Wohnungsgröße von Wohnung 2 fehlt (muss größer als 0 sein)",
			"Name der Mieter:innen von Wohnung 2 fehlt", "Zustellanschrift der Mieter:innen von Wohnung 2 fehlt",
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("Maengel = %v, want %v", got, want)
		}
	})
	t.Run("nur Leerzeichen zaehlt als leer", func(t *testing.T) {
		got := run(func(a []store.Apartment, h *store.Haus) { h.VermieterName = "   \n " }, 2)
		if fmt.Sprint(got) != "[Name der Vermieter:innen fehlt]" {
			t.Errorf("Maengel = %v, want only the Vermieter name", got)
		}
	})
	t.Run("Eigennutzung braucht keinen Mieter", func(t *testing.T) {
		got := run(func(a []store.Apartment, h *store.Haus) {
			a[0].MieterName, a[0].MieterAnschrift = "", ""
		}, 1)
		if len(got) != 0 {
			t.Errorf("Maengel = %v, want none for the Eigennutzung apartment", got)
		}
	})
	t.Run("Mieter der anderen Wohnung ist egal, IBAN ist optional", func(t *testing.T) {
		got := run(func(a []store.Apartment, h *store.Haus) {
			a[1].MieterName = ""
			h.IBAN = ""
		}, 1)
		if len(got) != 0 {
			t.Errorf("Maengel = %v, want none: Wohnung 1 is checked, and the IBAN is optional", got)
		}
	})
}

func TestPruefeAbrechnung_UnbekannteWohnung(t *testing.T) {
	if _, err := Pruefe(vollesJahrDaten(), 2027, GanzesJahr, 3); err == nil {
		t.Error("unknown apartment: err = nil, want an error")
	}
}

// ohnePreis drops the Strompreis of the Eingabe of monat: it becomes
// unvollständig.
func ohnePreis(d Daten, monat string) {
	for _, e := range d.Eingaben {
		if e.Monat == monat {
			e.Strompreis = nil
		}
	}
}

func TestPruefeAbrechnung_FixkostenUnvollstaendig(t *testing.T) {
	t.Run("Monat im Bereich: Mangel mit Aktion und Link", func(t *testing.T) {
		d := vollesJahrDaten()
		ohnePreis(d, "2027-03-01")
		got, _ := Pruefe(d, 2027, GanzesJahr, 2)
		if fmt.Sprint(maengelTexte(got)) != "[Fixkosteneingabe ist unvollständig: März 2027]" {
			t.Fatalf("Maengel = %v", maengelTexte(got))
		}
		m := got.Maengel[0]
		if m.Art != MangelFixkostenUnvollstaendig || m.Aktion != "Fixkosten ergänzen" || m.Pfad != "/fixkosten/202703/bearbeiten" {
			t.Errorf("Mangel = %+v, want Art, Aktion and the edit page of the Eingabe", m)
		}
	})
	t.Run("Monat der ersten Ablesung ist ausgenommen", func(t *testing.T) {
		d := ersteJahrDaten()
		d.Eingaben = append(d.Eingaben, &store.FixkostenEingabeDetails{ID: 1, Monat: "2026-09-01"})
		if got, _ := Pruefe(d, 2026, GanzesJahr, 2); !got.Abrechenbar() {
			t.Errorf("Maengel = %v, want none", maengelTexte(got))
		}
	})
	t.Run("zwei Eingaben melden nur mehrfach", func(t *testing.T) {
		d := vollesJahrDaten()
		d.Eingaben = append(d.Eingaben, &store.FixkostenEingabeDetails{ID: 999, Monat: "2027-02-01"})
		ohnePreis(d, "2027-02-01")
		got, _ := Pruefe(d, 2027, GanzesJahr, 2)
		if fmt.Sprint(arten(got)) != fmt.Sprint([]MangelArt{MangelFixkostenMehrfach}) {
			t.Errorf("Arten = %v, want only fixkosten_mehrfach", arten(got))
		}
	})
	t.Run("ausserhalb des Bereichs kein Mangel", func(t *testing.T) {
		d := vollesJahrDaten()
		ohnePreis(d, "2027-03-01")
		got, _ := Pruefe(d, 2027, Monatsbereich{Von: 6, Bis: 12}, 2)
		if !got.Abrechenbar() {
			t.Errorf("Maengel = %v, want none outside the range", maengelTexte(got))
		}
	})
}

// Invariant: if the Prüfung passes, no Ablesung of the range waits for its
// Fixkosten (GrundFixkostenFehlen), except the first month without a need.
func TestPruefeAbrechnung_AbrechenbarHeisstKeineOffeneAblesung(t *testing.T) {
	unvollstaendig := vollesJahrDaten()
	ohnePreis(unvollstaendig, "2027-05-01")
	for name, tc := range map[string]struct {
		d    Daten
		jahr int
	}{"voll": {vollesJahrDaten(), 2027}, "unvollstaendig": {unvollstaendig, 2027}, "erstes Jahr": {ersteJahrDaten(), 2026}} {
		got, _ := Pruefe(tc.d, tc.jahr, GanzesJahr, 2)
		if (name == "unvollstaendig") == got.Abrechenbar() {
			t.Fatalf("%s: Abrechenbar = %v, Maengel %v", name, got.Abrechenbar(), maengelTexte(got))
		}
		if !got.Abrechenbar() {
			continue
		}
		_, ersterMonat, _ := Erfassungsbeginn(tc.d.Periods[0])
		von := FixkostenBeginn(ersterMonat, got.Zeitraum.ErsterMonat, "").Format("2006-01-02")
		bis := got.Zeitraum.LetzterMonat.Format("2006-01-02")
		kosten := calc.New(calc.Daten{Periods: tc.d.Periods, Eingaben: tc.d.Eingaben, Apartments: tc.d.Apartments, Haus: tc.d.Haus})
		for _, p := range tc.d.Periods {
			a, ok := kosten.Ablesung(p.ID)
			if ok && a.Grund == calc.GrundFixkostenFehlen && a.Period.Monat >= von && a.Period.Monat <= bis {
				t.Errorf("%s: abrechenbar, but Ablesung %d (%s) has GrundFixkostenFehlen", name, a.Period.ID, a.Period.Monat)
			}
		}
	}
}
