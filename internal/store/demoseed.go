package store

import (
	"database/sql"
	"fmt"
	"time"
)

// SeedDemoData fills an otherwise-empty DB with 39 months of realistic
// synthetic meter readings/fixed-cost entries, ending at now's month (Issue
// #117, part of the demo mode map #115). Dates are always relative to now
// rather than a fixed calendar range, so a demo reset always looks current
// instead of slowly going stale as real time passes.
//
// Called on every demo-session reset (Issue #116's "demo DB fully reset on
// every login") against the separate demo DB only - never against the real
// one. Not idempotent: callers must start from a fresh, empty-of-user-data
// DB (e.g. by deleting and recreating the demo DB file, which re-runs
// Open's schema/seed step) rather than calling this twice on the same DB.
func SeedDemoData(db *sql.DB, now time.Time) error {
	if err := seedDemoStammdaten(db, now); err != nil {
		return fmt.Errorf("stammdaten: %w", err)
	}
	if err := seedDemoPeriods(db, now); err != nil {
		return fmt.Errorf("periods: %w", err)
	}
	if err := seedDemoFixkosten(db, now); err != nil {
		return fmt.Errorf("fixkosten: %w", err)
	}
	if err := seedDemoSonderkosten(db, now); err != nil {
		return fmt.Errorf("sonderkosten: %w", err)
	}
	return nil
}

// seedDemoStammdaten sets plausible, non-zero apartment size/parcel size
// - a fresh real install seeds these at 0 (nobody's filled in /stammdaten
// yet), which would degrade the heating-split/parcel-fixed-cost logic to
// their 50/50 fallback and make the demo look broken.
//
// The tenant/landlord data is made up (Issue #164), so the demo's
// Jahresabrechnung is not blocked by missing mandatory Stammdaten. The demo
// database is always fresh, so the flags keep their starting values: only
// the Strom flag is written explicitly, SaveStammdaten always writes it.
func seedDemoStammdaten(db *sql.DB, now time.Time) error {
	if err := SaveStammdaten(db, StammdatenSave{
		Apartments: map[int64]StammdatenInput{
			1: {QM: 116.23, FlurstueckGroesse: 460},
			2: {QM: 86, FlurstueckGroesse: 340},
		},
		Flags:                   StammdatenFlags{StromWeiterberechnen: true},
		HeizungWaermeGewichtung: 0.7,
		Wohnungen: map[int64]WohnungDetails{
			1: {Status: StatusVermietet},
			2: {Status: StatusVermietet},
		},
		Haus: HausDetails{
			VermieterName:      "Max Mustermann",
			VermieterAnschrift: "Beispielweg 1\n12345 Musterstadt",
			ObjektAnschrift:    "Beispielweg 1\n12345 Musterstadt",
			IBAN:               "DE00 0000 0000 0000 0000 00",
			Kontoinhaber:       "Max Mustermann",
			Telefon:            "01234 567890",
			Email:              "vermieter@example.com",
		},
	}); err != nil {
		return err
	}
	// The tenants moved in with the first month of the demo data.
	einzug := demoMonth(now, 0).Format("2006-01") + "-01"
	for _, m := range []Mietverhaeltnis{
		{ApartmentID: 1, Name: "Max Mustermann", Du: true, Vornamen: "Max", Anschrift: "Beispielweg 1\n12345 Musterstadt", Einzug: einzug},
		{ApartmentID: 2, Name: "Erika Beispiel", Anschrift: "Beispielweg 1, Wohnung 2\n12345 Musterstadt", Einzug: einzug},
	} {
		if _, err := SaveMietverhaeltnis(db, m); err != nil {
			return err
		}
	}
	return nil
}

// demoMonth is month i of 39 (0 = oldest, 38 = current), first-of-month,
// relative to now.
func demoMonth(now time.Time, i int) time.Time {
	anchor := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	return anchor.AddDate(0, -(38 - i), 0)
}

// heizfaktor is how much of peak space-heating load a calendar month
// carries: 0 in summer (Jun-Aug, hot water only - see README
// "Heizung/Warmwasser"), 1 at the winter peak (Dec/Jan/Feb), ramping
// slowly up/down through autumn/spring in between.
func heizfaktor(m time.Month) float64 {
	switch m {
	case time.December, time.January, time.February:
		return 1.0
	case time.November, time.March:
		return 0.6
	case time.October, time.April:
		return 0.35
	case time.September, time.May:
		return 0.15
	default: // June, July, August
		return 0
	}
}

// pvFaktor is the inverse shape for PV feed-in - peak in midsummer, minimal
// in winter (short, low-sun days).
func pvFaktor(m time.Month) float64 {
	switch m {
	case time.June, time.July:
		return 1.0
	case time.May, time.August:
		return 0.85
	case time.April, time.September:
		return 0.55
	case time.March, time.October:
		return 0.25
	case time.February, time.November:
		return 0.08
	default: // December, January
		return 0.03
	}
}

// demoPreise are the prices of month i of monthCount: a slight increase over
// the months (electricity/water/wastewater - realistic), whereas the feed-in
// tariff (demoEinspeisungPreis) stays constant for the PV system's runtime,
// fixed by law (EEG).
func demoPreise(i, monthCount int) (strompreis, frischwasserPreis, abwasserPreis float64) {
	progress := float64(i) / float64(monthCount-1)
	return 0.19 + 0.03*progress, 1.35 + 0.11*progress, 4.60 + 0.27*progress
}

const demoEinspeisungPreis = 0.08

// seedDemoPeriods creates 39 monthly meter readings, oldest first
// (CreatePeriod enforces the Ablesungsreihe rules, see reihe.go), with cumulative meter readings that
// only ever go up and seasonal deltas per heizfaktor/pvFaktor.
func seedDemoPeriods(db *sql.DB, now time.Time) error {
	readings := map[string]float64{
		"strom_gesamt":                  38400,
		"strom_wohnung2":                9200,
		"strom_waermepumpe":             14600,
		"strom_wallbox":                 5100,
		"wasser_gesamt":                 612,
		"wasser_wohnung2":               168,
		"wasser_warmwasseraufbereitung": 94,
		"waerme_wohnung1":               52.4,
		"waerme_wohnung2":               38.1,
		"strom_einspeisung":             11200,
	}

	const monthCount = 39
	// einzelzaehlerMonate is how many of the youngest months carry the
	// Wallbox-Einzelzähler.
	const einzelzaehlerMonate = 12
	// pvEigenverbrauchKWh is the PV self-consumption in midsummer: the part of
	// the submeters' consumption that never passes the grid meter.
	const pvEigenverbrauchKWh = 520
	for i := 0; i < monthCount; i++ {
		date := demoMonth(now, i)
		hf := heizfaktor(date.Month())
		pf := pvFaktor(date.Month())

		wohnung2Delta := 165.0 + 25*hf
		wallboxDelta := 115.0 + 20*hf
		wpDelta := 250 + 900*hf // 250 kWh/month hot-water baseline + heating share
		wohnung1EigenerAnteil := 370.0 + 60*hf

		readings["strom_wohnung2"] += wohnung2Delta
		readings["strom_waermepumpe"] += wpDelta
		readings["strom_wallbox"] += wallboxDelta
		// The Wallbox-Einzelzähler (#224) exist only in the younger months,
		// as if introduced then: Wohnung 2 takes 40 % of the Zwischenzähler,
		// Wohnung 1 the rest. The first of those months has no Vorperiode
		// for them yet, so nothing is distributed there.
		if i >= monthCount-einzelzaehlerMonate {
			if i == monthCount-einzelzaehlerMonate {
				readings[MeterKeyWallboxWohnung1] = 800
				readings[MeterKeyWallboxWohnung2] = 300
			}
			readings[MeterKeyWallboxWohnung2] += 0.4 * wallboxDelta
			readings[MeterKeyWallboxWohnung1] += 0.6 * wallboxDelta
		}
		readings["strom_gesamt"] += wohnung2Delta + wpDelta + wallboxDelta + wohnung1EigenerAnteil - pvEigenverbrauchKWh*pf
		readings["strom_einspeisung"] += 80 + 670*pf

		readings["wasser_gesamt"] += 14 + 3*pf // a bit more in summer (garden)
		readings["wasser_wohnung2"] += 4.2
		readings["wasser_warmwasseraufbereitung"] += 2.5 // constant, independent of heating season

		readings["waerme_wohnung1"] += 1.25 * hf
		readings["waerme_wohnung2"] += 0.9 * hf

		readingsCopy := make(map[string]float64, len(readings))
		for k, v := range readings {
			readingsCopy[k] = v
		}

		monat := date.Format("2006-01") + "-01"
		in := PeriodInput{
			ReadingDate: date.Format("2006-01-02"),
			Monat:       monat,
			Readings:    readingsCopy,
		}
		if _, err := CreatePeriod(db, in); err != nil {
			return fmt.Errorf("monat %s: %w", monat, err)
		}
	}
	return nil
}

// ResetDemoData wipes every meter reading/fixed-cost entry/Personenzahl/
// installment row and calls SeedDemoData again (Issue #121: every new demo
// login fully resets the demo database back to its fresh 39-month starting
// state, with the current month as the newest). Master data (apartments,
// meters, kostenpositionen) stays untouched - SeedDemoData overwrites
// apartments' qm/flurstueck_groesse itself anyway.
func ResetDemoData(db *sql.DB, now time.Time) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Child tables first - PRAGMA foreign_keys=ON (store.Open) otherwise
	// forbids deleting a still-referenced periods/fixkosten_eingaben row.
	// Each statement is a complete literal (no concatenation with the table
	// name), so static SQL-injection checks have nothing to flag.
	for _, stmt := range []string{
		`DELETE FROM meter_readings`,
		`DELETE FROM fixkosten_werte`,
		`DELETE FROM fixkosten_personen`,
		`DELETE FROM nebenkosten_abschlaege`,
		`DELETE FROM mieten`,
		`DELETE FROM einmalzahlungen`,
		`DELETE FROM sonderkosten`,
		`DELETE FROM mietverhaeltnisse`,
		// The Berechtigungen: no row means the Standard-Matrix (#549).
		`DELETE FROM berechtigungen`,
		`DELETE FROM periods`,
		`DELETE FROM fixkosten_eingaben`,
	} {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("reset demo data (%s): %w", stmt, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return SeedDemoData(db, now)
}

// demoKostenpositionWerte are plausible EUR values per cost item (Issue
// #117) - constant across all 39 months, the way property tax, insurance
// & base fees mostly stay unchanged for years in real life. Order/logic/
// type come from KostenpositionDefaults, this only supplies the missing
// value per cost-item key.
var demoKostenpositionWerte = map[string]float64{
	"grundsteuer":      620,   // annual
	"gebaeudevers":     455,   // annual
	"deich_grund":      58,    // annual
	"deich_bau":        92,    // annual
	"kreisverband":     41,    // annual
	"abfall_haushalt":  118,   // annual
	"abfall_personen":  176,   // annual
	"abfall_biomuell":  52,    // annual
	"abfall_restmuell": 184,   // annual
	"strom_grundpreis": 12.40, // monthly
	"trinkwasser":      8.20,  // monthly
	"abwasser":         9.80,  // monthly
	"internet":         39.90, // monthly
	"wp_wartung":       14.50, // monthly
	"pv_wartung":       0,     // annual, nicht umlagefähig
	"streaming":        0,     // monthly, keine historischen Daten (Issue #143)
	"sonstige":         0,     // monthly, keine historischen Daten (Issue #143)
}

// demoAbschlag is the monthly Nebenkostenabschlag (utility installment)
// per apartment - constant, the way it's only adjusted after an annual
// statement in real life.
var demoAbschlag = map[int64]float64{1: 260, 2: 190}

// demoMiete is the monthly rent of the rented demo apartment (Wohnung 2),
// the owner-occupied one has none.
var demoMiete = map[int64]float64{2: 720}

// seedDemoFixkosten creates 39 monthly fixed-cost entries covering the same
// range as seedDemoPeriods, so Dashboard/history show a complete record
// instead of meter readings without a matching fixed-cost entry. The current
// month has the Wallbox-Zuordnung "getrennt", all others "je Wohnung eine", so
// the current year shows both and the card "Wallboxen" (#616). From July of
// the previous year on the PV order is another one, so that year shows a change
// within it (#623).
func seedDemoFixkosten(db *sql.DB, now time.Time) error {
	werte := make(map[int64]FixkostenPositionWert, len(KostenpositionDefaults))
	for _, kd := range KostenpositionDefaults {
		werte[kd.ID] = FixkostenPositionWert{
			Logik: kd.Logik,
			Typ:   kd.Typ,
			Wert:  demoKostenpositionWerte[kd.Key],
		}
	}

	const monthCount = 39
	pvWechsel := time.Date(now.Year()-1, time.July, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < monthCount; i++ {
		date := demoMonth(now, i)
		strompreis, frischwasserPreis, abwasserPreis := demoPreise(i, monthCount)
		in := FixkostenInput{
			Monat:             date.Format("2006-01") + "-01",
			Personen:          map[int64]float64{1: 2, 2: 2},
			Werte:             werte,
			Abschlag:          demoAbschlag,
			Miete:             demoMiete,
			Strompreis:        Float64(strompreis),
			FrischwasserPreis: Float64(frischwasserPreis),
			AbwasserPreis:     Float64(abwasserPreis),
			EinspeisungPreis:  Float64(demoEinspeisungPreis),
		}
		if i == monthCount-1 {
			in.WallboxZuordnung = WallboxGetrennt
		}
		if !date.Before(pvWechsel) {
			in.PVReihenfolge = NeuePVReihenfolge(PVWaermepumpe, PVWohnung2, PVWallboxen)
		}
		if _, err := CreateFixkostenEingabe(db, in); err != nil {
			return fmt.Errorf("fixkosten monat %s: %w", in.Monat, err)
		}
	}
	return nil
}

// seedDemoSonderkosten adds a few example Sonderkosten in the last months,
// each demo month has a Fixkosteneingabe, so every Logik is calculable.
func seedDemoSonderkosten(db *sql.DB, now time.Time) error {
	monat := func(i int) string { return demoMonth(now, i).Format("2006-01") + "-01" }
	// A Rechnungsdatum inside the Abrechnungsmonat, only on some entries so the page shows both cases.
	datum := func(i, tag int) string { return demoMonth(now, i).Format("2006-01") + fmt.Sprintf("-%02d", tag) }
	for _, s := range []Sonderkosten{
		{Monat: monat(37), Betreff: "Heizungspumpe getauscht", Beschreibung: "Umwälzpumpe Heizkreis 2 defekt, Austausch inkl. Anfahrt.", Art: ArtReparatur, Firma: "Haustechnik Meier GmbH", Rechnungsnummer: "RE-2026-0412", Rechnungsdatum: datum(37, 14), Betrag: 1428.50, Objekt: ObjektHaus, Umlegbar: true, Logik: LogikWohneinheit, Steuer: ObjektHaus},
		{Monat: monat(37), Betreff: "Rauchmelder Wartung", Beschreibung: "Jährliche Wartung aller Rauchmelder.", Art: ArtWartung, Firma: "Brandschutz Nord", Rechnungsnummer: "2026/889", Betrag: 96, Objekt: ObjektHaus, Umlegbar: true, Logik: LogikQM, Steuer: ObjektHaus},
		{Monat: monat(36), Betreff: "Neue Spülmaschine", Beschreibung: "Einbaugerät Küche Wohnung 2.", Art: ArtNeuanschaffung, Firma: "Elektro Schmitt", Betrag: 649, Objekt: ObjektWohnung2, Steuer: ObjektWohnung2},
		{Monat: monat(30), Betreff: "Wasserhahn Bad", Beschreibung: "Dichtung und Kartusche.", Art: ArtReparatur, Firma: "Sanitär Lehmann", Rechnungsnummer: "L-77", Rechnungsdatum: datum(30, 9), Betrag: 184.30, Objekt: ObjektWohnung1, Umlegbar: true, Steuer: ObjektWohnung1},
	} {
		if _, err := CreateSonderkosten(db, s); err != nil {
			return fmt.Errorf("sonderkosten %s: %w", s.Betreff, err)
		}
	}
	return nil
}
