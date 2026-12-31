package web

import (
	"fmt"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/calc"
	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// The demo data has Kostenpositionen without "In der Abrechnung" with a share
// of both apartments, so the Dashboard agrees with the Abrechnung only if it
// leaves them out, and the electricity too while it is not weiterberechnet
// (#653).
func TestDashboard_WieAbrechnung(t *testing.T) {
	for _, weiterberechnen := range []bool{false, true} {
		db := demoDB(t)
		// The demo data credits no PV feed-in to Wohnung 1 on its own.
		if _, err := db.Exec(`UPDATE fixkosten_eingaben SET pv_gutschrift_w1 = 1`); err != nil {
			t.Fatal(err)
		}
		// An entry from before the start of recording counts in neither, also
		// with a move-in from before it.
		einzugAm(t, db, 1, "2019-01-01")
		einzugAm(t, db, 2, "2019-01-01")
		for _, objekt := range []string{store.ObjektWohnung1, store.ObjektWohnung2} {
			if _, err := store.CreateSonderkosten(db, store.Sonderkosten{Monat: "2019-05-01", Betreff: "Alt", Art: store.ArtReparatur, Betrag: 100, Objekt: objekt, Umlegbar: true}); err != nil {
				t.Fatal(err)
			}
		}
		kps, err := store.Kostenpositionen(db)
		if err != nil {
			t.Fatal(err)
		}
		saveStammdaten(t, db, func(s *store.StammdatenSave) {
			s.Flags.Umlagefaehig = map[int64]bool{}
			for _, kp := range kps {
				s.Flags.Umlagefaehig[kp.ID] = kp.Umlagefaehig
			}
			s.Flags.StromWeiterberechnen = weiterberechnen
		})
		dd := mustLoadDashboard(t, db)
		for _, apt := range dd.Apartments {
			for _, jahr := range []int{2023, 2024, 2025} {
				erg, err := berechneAbrechnungDB(db, jahr, apt.ID)
				if err != nil || erg.Abrechnung == nil {
					t.Fatalf("%s %d: err %v", apt.Name, jahr, err)
				}
				ab := erg.Abrechnung
				want := ab.Betriebskosten
				if ab.Strom != nil {
					want += ab.Strom.Kosten
				}
				if ab.Wallbox != nil {
					want += ab.Wallbox.Kosten
				}
				if ab.PVGutschrift != nil {
					want -= ab.PVGutschrift.Betrag
				}
				// Both are part of the comparison in the last year.
				if jahr == 2025 && (ab.Wallbox == nil || (apt.ID == 1) != (ab.PVGutschrift != nil)) {
					t.Fatalf("%s: Wallbox %v, PV-Gutschrift %v", apt.Name, ab.Wallbox, ab.PVGutschrift)
				}
				ddJahr, _, _, err := loadDashboardData(db, wunsch{jahr: jahr, bis: fmt.Sprintf("%d-12-01", jahr)}, 2026)
				if err != nil {
					t.Fatal(err)
				}
				card, _ := buildEntityView(ddJahr, nil, apt.ID)
				if calc.Round2(want) != card.GesamtEUR {
					t.Errorf("weiterberechnen=%v %s %d: Abrechnung %.2f, Karte %.2f", weiterberechnen, apt.Name, jahr, want, card.GesamtEUR)
				}
			}
		}
		// The balance, and with it every month of the Monatsübersicht.
		for _, d := range jahressaldoGegenDashboard(t, db) {
			t.Errorf("weiterberechnen=%v %s", weiterberechnen, d)
		}

		// Without Weiterberechnung the kWh stay, without an amount.
		_, verlauf := buildEntityView(dd, nil, 2)
		var strom *dashboardSegment
		for _, e := range verlauf.Eintraege {
			if e.Monat == nil || !e.Monat.HasVerbrauch {
				continue
			}
			for i, s := range e.Monat.VerbrauchSegmente {
				if s.Farbe == "strom" {
					strom = &e.Monat.VerbrauchSegmente[i]
				}
			}
		}
		if strom == nil || strom.Verbrauch == 0 || strom.NurMenge == weiterberechnen || (strom.Kosten == 0) == weiterberechnen {
			t.Errorf("weiterberechnen=%v: Strom = %+v", weiterberechnen, strom)
		}
	}
}

// The amount that does not count is shown to the Vermieter only, and only if
// the apartment has a share of it.
func TestDashboard_NichtVereinbartZeile(t *testing.T) {
	const zeile = "(nicht mitgerechnet)"
	db := demoDB(t)
	mux := vermieterMux(t, db, openTestDB(t), "", "")
	if n := strings.Count(getDashboard(t, mux, nil), zeile); n != 2 {
		t.Errorf("Vermieter: %d Zeilen, want 2", n)
	}
	mieter := dashboardHTMLUnter(t, db, zugangMit(store.RolleMieter), "")
	mustContain(t, mieter, "<strong>Wohnung 2</strong>")
	if strings.Contains(mieter, zeile) {
		t.Error("Mieter sieht die Zeile")
	}

	// No share: no line.
	if _, err := db.Exec(`UPDATE kostenpositionen SET umlagefaehig = 1`); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(getDashboard(t, mux, nil), zeile) {
		t.Error("Zeile ohne Anteil")
	}
}

// A rented apartment counts from the move-in, on the Dashboard as in the
// Abrechnung: the sums of the move-in year and of the balance agree, the years
// before it count nothing (#653).
func TestDashboard_AbEinzug(t *testing.T) {
	db := demoDB(t)
	einzugAm(t, db, 2, "2025-03-01")
	dd, _, _, err := loadDashboardData(db, wunsch{jahr: 2025, bis: "2025-12-01"}, 2026)
	if err != nil {
		t.Fatal(err)
	}
	erg, err := berechneAbrechnungDB(db, 2025, 2)
	if err != nil || erg.Abrechnung == nil {
		t.Fatalf("Abrechnung: err %v, %v", err, maengelTexte(erg.Pruefung))
	}
	ab := erg.Abrechnung
	if got := ab.Zeitraum.Titel(); got != "Nebenkostenabrechnung März 2025 bis Dezember 2025" {
		t.Errorf("Titel = %q", got)
	}
	card, verlauf := buildEntityView(dd, nil, 2)
	want := ab.Betriebskosten + ab.Wallbox.Kosten
	if ab.Strom != nil {
		want += ab.Strom.Kosten
	}
	if calc.Round2(want) != card.GesamtEUR {
		t.Errorf("Abrechnung %.2f, Karte %.2f", want, card.GesamtEUR)
	}
	if card.Saldo == nil || ab.Saldo == nil || calc.Round2(card.Saldo.Wert()) != calc.Round2(ab.Monatsverlauf.Endsaldo) {
		t.Errorf("Saldo: Karte %v, Abrechnung %v", card.Saldo, ab.Monatsverlauf.Endsaldo)
	}
	// The Monatsübersicht keeps the months before the move-in, they are a
	// Leerstand without a balance (#656).
	var erster string // the months run newest first
	var saldoSeit string
	for _, e := range verlauf.Eintraege {
		if e.Monat != nil {
			erster = e.Monat.Label
			if e.Monat.Saldo != nil {
				saldoSeit = e.Monat.Label
			}
		}
	}
	if erster != "Aug 2023" || saldoSeit != "Mär 2025" {
		t.Errorf("oldest month = %q, oldest balance = %q, want Aug 2023 and Mär 2025", erster, saldoSeit)
	}

	// The rent and the own costs of the Vermieter start at the move-in too.
	zeile := func() float64 {
		dd, miete, _, err := loadDashboardData(db, wunsch{jahr: 2025, bis: "2025-12-01"}, 2026)
		if err != nil {
			t.Fatal(err)
		}
		w, ok := sichtbareAnsicht(vermieterZugriff, dd, miete, nil).Wohnung(2)
		if !ok || w.Card.Mieteinnahmen == nil || w.Card.Sonderkosten == nil {
			t.Fatalf("Karte ohne Miete oder Sonderkosten: %+v", w.Card)
		}
		var ab2025 float64
		for _, m := range miete {
			if m.Monat >= "2025-03-01" && m.Monat <= "2025-12-01" {
				ab2025 += m.Miete[2]
			}
		}
		if got := *w.Card.Mieteinnahmen; got != ab2025 {
			t.Errorf("Miete = %.2f, want %.2f (ab März)", got, ab2025)
		}
		return w.Card.Sonderkosten.VermieterEUR
	}
	eigen := func(monat string, betrag float64) {
		if _, err := store.CreateSonderkosten(db, store.Sonderkosten{Monat: monat, Betreff: "Eigene", Art: store.ArtReparatur, Betrag: betrag, Objekt: store.ObjektWohnung2}); err != nil {
			t.Fatal(err)
		}
	}
	// One before the move-in, one after it: only the later one counts.
	eigen("2025-01-01", 50)
	eigen("2025-05-01", 20)
	if got := zeile(); got != 20 {
		t.Errorf("trägt Vermieter:in = %.2f, want 20", got)
	}

	// A year before the move-in counts nothing.
	alt, _, _, err := loadDashboardData(db, wunsch{jahr: 2024}, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if card, _ := buildEntityView(alt, nil, 2); card.GesamtEUR != 0 {
		t.Errorf("2024: GesamtEUR = %.2f, want 0", card.GesamtEUR)
	}
}
