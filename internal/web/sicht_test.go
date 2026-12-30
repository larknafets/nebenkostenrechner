package web

import (
	"slices"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Table test of the one place that hands the pages Ablesung,
// Fixkosteneingabe and Sonderkosten their data already trimmed to the
// Zugriff (sicht). The pages only render what they get.

type sichtErwartung struct {
	w1, w2 bool
	// wallboxen: the Zugriff has the right "Wallboxen" (#574).
	wallboxen bool
}

func TestSicht_BeschnitteneDatenJeRolle(t *testing.T) {
	ablesungen := []store.Recht{store.RechtAblesungenAnsehen}
	mit := func(r ...store.Recht) []store.Recht { return append(slices.Clone(ablesungen), r...) }
	vermieter := NewZugang(festeRolle{rolle: RolleVermieter, sitz: true}, matrixAus{})

	for _, tt := range []struct {
		name string
		z    *Zugang
		want sichtErwartung
	}{
		{"Vermieter:in", vermieter, sichtErwartung{true, true, true}},
		{"nur Wohnung 1, ohne Wallboxen", zugangBeziehung(store.RolleMieter, 1, mit(store.RechtWohnung1), nil), sichtErwartung{true, false, false}},
		{"nur Wohnung 1, mit Wallboxen", zugangBeziehung(store.RolleMieter, 1, mit(store.RechtWohnung1, store.RechtWallboxen), nil), sichtErwartung{true, false, true}},
		{"nur Wohnung 2, ohne Wallboxen", zugangBeziehung(store.RolleMieter, 2, mit(store.RechtWohnung2), nil), sichtErwartung{false, true, false}},
		{"nur Wohnung 2, mit Wallboxen", zugangBeziehung(store.RolleMieter, 2, mit(store.RechtWohnung2, store.RechtWallboxen), nil), sichtErwartung{false, true, true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := openTestDB(t)
			sichtbarkeitAblesungen(t, db)
			eingabeID := spaltenEingabe(t, db)
			for _, s := range []store.Sonderkosten{
				{Monat: "2026-03-01", Betreff: "Haus", Art: store.ArtWartung, Firma: "F", Betrag: 10, Objekt: store.ObjektHaus},
				{Monat: "2026-03-01", Betreff: "Eins", Art: store.ArtWartung, Firma: "F", Betrag: 20, Objekt: store.ObjektWohnung1},
				{Monat: "2026-03-01", Betreff: "Zwei", Art: store.ArtWartung, Firma: "F", Betrag: 300, Objekt: store.ObjektWohnung2},
			} {
				if _, err := store.CreateSonderkosten(db, s); err != nil {
					t.Fatalf("CreateSonderkosten: %v", err)
				}
			}
			ds, err := store.LadeDatenstand(db)
			if err != nil {
				t.Fatal(err)
			}
			s := sichtFuer(tt.z.Zugriff(neueAnfrage("GET", "/")), ds.Apartments, nil)

			t.Run("Ablesung", func(t *testing.T) {
				period := ds.Periods[len(ds.Periods)-1]
				vor := ds.Periods[len(ds.Periods)-2]
				ablesung, _ := calc.KostenAus(ds).Ablesung(period.ID)
				a := s.Ablesung(period, []store.PeriodReadings{{ID: vor.ID, ReadingDate: vor.ReadingDate, Readings: vor.Readings}}, period.Teilstand(), ablesung.Kosten.Strom, store.PVReihenfolgeStandard)

				if a.SiehtW1 != tt.want.w1 || a.SiehtW2 != tt.want.w2 {
					t.Errorf("SiehtW1/SiehtW2 = %v/%v, want %v/%v", a.SiehtW1, a.SiehtW2, tt.want.w1, tt.want.w2)
				}
				var labels []string
				for _, m := range a.Meters {
					labels = append(labels, m.Label)
				}
				for label, sichtbar := range map[string]bool{
					"Wärme Wohnung 1": tt.want.w1, "Wallbox Wohnung 1": tt.want.w1,
					"Strom Wohnung 1 (Rest)": tt.want.w1, "Wasser Wohnung 1 (Rest)": tt.want.w1,
					"Strom Wohnung 2": tt.want.w2, "Wärme Wohnung 2": tt.want.w2,
					"Wasser Wohnung 2": tt.want.w2, "Wallbox Wohnung 2": tt.want.w2,
					"Strom Netzbezug (1.8.0)": true,
					"Strom Wallboxen":         tt.want.wallboxen,
				} {
					if got := slices.Contains(labels, label); got != sichtbar {
						t.Errorf("Zähler %q = %v, want %v (Zeilen: %v)", label, got, sichtbar, labels)
					}
				}
				if got := len(a.Kaskade) > 0; got != (tt.want.w1 && tt.want.w2 && tt.want.wallboxen) {
					t.Errorf("Kaskade vorhanden = %v, want nur bei beiden Wohnungen und mit Wallboxen", got)
				}
				// The Wallbox rows: the house row "Wallboxen" and the notes only
				// with the right, the own share of a visible apartment always.
				var zeilen []string
				for _, z := range a.WallboxZeilen {
					zeilen = append(zeilen, z.Label)
				}
				var want []string
				if tt.want.wallboxen {
					want = append(want, "Wallboxen")
				}
				for _, n := range []struct {
					sieht bool
					nr    string
				}{{tt.want.w1, "1"}, {tt.want.w2, "2"}} {
					switch {
					case !n.sieht:
					case tt.want.wallboxen:
						want = append(want, "davon Wohnung "+n.nr)
					default:
						want = append(want, "Wallbox Wohnung "+n.nr)
					}
				}
				if !slices.Equal(zeilen, want) {
					t.Errorf("Wallbox-Zeilen = %v, want %v", zeilen, want)
				}
				if a.WallboxNichtZugeordnet != (tt.want.wallboxen && !wallboxVerteiltIn(ablesung.Kosten.Strom)) {
					t.Errorf("Hinweis nicht zugeordnet = %v", a.WallboxNichtZugeordnet)
				}
				if a.WallboxEinzelHinweis && (!tt.want.wallboxen || !tt.want.w1 || !tt.want.w2) {
					t.Errorf("Hinweis Einzelzähler ohne Recht oder Wohnungen")
				}
				if got := len(a.Apartments); got != btoi(tt.want.w1)+btoi(tt.want.w2) {
					t.Errorf("Wohnungen = %d", got)
				}
			})

			t.Run("Fixkosteneingabe", func(t *testing.T) {
				reihe := calc.FixkostenreiheAus(ds)
				var spalten []string
				var summen []float64
				var haekchen int
				if tt.want.w1 {
					spalten, summen, haekchen = append(spalten, "Wohnung 1"), append(summen, 397.25), 1
				}
				if tt.want.w2 {
					spalten, summen = append(spalten, "Wohnung 2"), append(summen, 386.14)
				}
				l := s.FixkostenListe(reihe)
				var zeile *fixkostenListItem
				for i := range l.Eingaben {
					if l.Eingaben[i].ID == eingabeID {
						zeile = &l.Eingaben[i]
					}
				}
				if !slices.Equal(l.Spalten, spalten) || zeile == nil || !slices.EqualFunc(zeile.Summen, summen, approx) {
					t.Errorf("Liste: Spalten %v, Summen %+v, want %v / %v", l.Spalten, l.Eingaben, spalten, summen)
				}
				m, _ := reihe.Eingabe(eingabeID)
				d := s.FixkostenDetail(m, nil)
				if !slices.Equal(d.Spalten, spalten) || !slices.EqualFunc(d.Summen, summen, approx) {
					t.Errorf("Detail: Spalten %v, Summen %v, want %v / %v", d.Spalten, d.Summen, spalten, summen)
				}
				if len(d.Wohnungen) != len(spalten) {
					t.Errorf("Detail: %d Wohnungszeilen, want %d", len(d.Wohnungen), len(spalten))
				}
				for _, p := range d.Positionen {
					if len(p.Kosten) != len(spalten) {
						t.Errorf("Position %q: %d Werte, want %d", p.Label, len(p.Kosten), len(spalten))
					}
				}
				// The Haekchen of Wohnung 1 (PV-Gutschrift) only with Wohnung 1.
				if len(d.Haekchen) != haekchen {
					t.Errorf("Detail: %d Häkchen, want %d", len(d.Haekchen), haekchen)
				}
			})

			t.Run("Sonderkosten", func(t *testing.T) {
				alle, err := store.AllSonderkosten(db)
				if err != nil {
					t.Fatal(err)
				}
				k := s.Sonderkosten(alle)
				want := []string{"Haus"}
				objekte := []string{store.ObjektHaus}
				erfassbar := []string{store.ObjektHaus}
				if tt.want.w1 {
					want, objekte = append(want, "Eins"), append(objekte, store.ObjektWohnung1)
				}
				if tt.want.w2 {
					want, objekte = append(want, "Zwei"), append(objekte, store.ObjektWohnung2)
				}
				switch {
				case tt.z.Zugriff(neueAnfrage("GET", "/")).Vermieter:
					erfassbar = objekte
				case tt.want.w1:
					erfassbar = append(erfassbar, store.ObjektWohnung1)
				case tt.want.w2:
					erfassbar = append(erfassbar, store.ObjektWohnung2)
				}
				var got []string
				for _, e := range k.Eintraege {
					got = append(got, e.Betreff)
				}
				if !slices.Equal(got, want) {
					t.Errorf("Einträge = %v, want %v", got, want)
				}
				if got := auswahlWerte(k.Objekte); !slices.Equal(got, objekte) {
					t.Errorf("Objekte = %v, want %v", got, objekte)
				}
				if got := auswahlWerte(k.ErfassbareObjekte); !slices.Equal(got, erfassbar) {
					t.Errorf("erfassbare Objekte = %v, want %v", got, erfassbar)
				}
				filter := sonderkostenFilterAus("alle", "", "", sonderkostenJahre(k.Eintraege, 2026), 2026)
				for _, b := range k.Aufstellung(filter).Bloecke {
					for _, z := range b.Zeilen {
						if len(z.Objekte) != len(objekte) {
							t.Errorf("Aufstellung: %d Objektspalten, want %d", len(z.Objekte), len(objekte))
						}
					}
				}
			})
		})
	}
}

func wallboxVerteiltIn(s *calc.StromErgebnis) bool { return s.WallboxVerteilt }

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func approx(a, b float64) bool { return a-b < 0.005 && b-a < 0.005 }

func auswahlWerte(as []store.Auswahl) []string {
	var out []string
	for _, a := range as {
		out = append(out, a.Wert)
	}
	return out
}
