package web

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// A CSV export of Eingaben with every field imports into an empty database to
// the same state: Personen, Abschlag, Miete, Einmalzahlung, prices, PV order,
// switches and the Kostenpositionen (#587). Both Wohnungen are rented, so the
// Einmalzahlung of both counts.
func TestFixkostenCSV_RoundtripAlleFelder(t *testing.T) {
	db := openTestDB(t)
	setStatus(t, db, 1, store.StatusVermietet)
	strom, frisch, abwasser, einsp := 0.3125, 4.5, 3.25, 0.0815
	in := seedFixkostenInput("2026-06-01")
	in.Personen = map[int64]float64{1: 2.5, 2: 1}
	in.Abschlag = map[int64]float64{1: 150.5, 2: 90}
	in.Miete = map[int64]float64{1: 700, 2: 520.25}
	in.Einmalzahlung = map[int64]float64{1: -240.5, 2: 80}
	in.Strompreis, in.FrischwasserPreis, in.AbwasserPreis, in.EinspeisungPreis = &strom, &frisch, &abwasser, &einsp
	in.WallboxZuordnung, in.PVGutschriftW1 = store.WallboxGetrennt, true
	in.PVReihenfolge, in.PVWallboxZuerst = "wohnung2|waermepumpe|wallboxen", store.PVWallbox2
	// Second month: only the required fields, the optional ones stay empty.
	in2 := seedFixkostenInput("2026-07-01")
	for _, i := range []store.FixkostenInput{in, in2} {
		if _, err := store.CreateFixkostenEingabe(db, i); err != nil {
			t.Fatal(err)
		}
	}
	want, err := store.AllFixkostenEingabenDetails(db)
	if err != nil {
		t.Fatal(err)
	}

	db2 := openTestDB(t)
	setStatus(t, db2, 1, store.StatusVermietet)
	if w := importFixkostenCSV(t, db2, exportFixkostenCSV(db)); w.Code != http.StatusFound {
		t.Fatalf("Import status %d (%s)", w.Code, w.Body.String())
	}
	got, err := store.AllFixkostenEingabenDetails(db2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("%d Eingaben, want %d", len(got), len(want))
	}
	for i := range want {
		want[i].ID, got[i].ID = 0, 0
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("Eingabe %s nach Roundtrip:\n got %+v\nwant %+v", want[i].Monat, got[i], want[i])
		}
	}
}
