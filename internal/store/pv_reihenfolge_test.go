package store

import (
	"errors"
	"testing"
)

// pv_reihenfolge_test.go covers the PV order of a Fixkosteneingabe (#619).

// pvEinstellungen reads both PV settings of every Fixkosteneingabe by month.
func pvEinstellungen(t *testing.T, path string) map[string]string {
	t.Helper()
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open (existing database): %v", err)
	}
	defer db.Close()
	eingaben, err := AllFixkostenEingabenDetails(db)
	if err != nil {
		t.Fatalf("AllFixkostenEingabenDetails: %v", err)
	}
	out := map[string]string{}
	for _, e := range eingaben {
		out[e.Monat] = string(e.PVReihenfolge) + " " + string(e.PVWallboxZuerst)
	}
	return out
}

func TestOpen_PVReihenfolgeSetztStandardMitSicherung(t *testing.T) {
	path := altDatenbank(t,
		`ALTER TABLE fixkosten_eingaben DROP COLUMN pv_reihenfolge`,
		`ALTER TABLE fixkosten_eingaben DROP COLUMN pv_wallbox_zuerst`,
		`INSERT INTO fixkosten_eingaben (monat) VALUES ('2026-01-01'), ('2026-02-01')`,
		`PRAGMA user_version = 13`,
	)
	const standard = "wallboxen|waermepumpe|wohnung2 wallbox1"
	for lauf := 1; lauf <= 2; lauf++ {
		got := pvEinstellungen(t, path)
		if len(got) != 2 || got["2026-01-01"] != standard || got["2026-02-01"] != standard {
			t.Errorf("Lauf %d: %v, want überall %q", lauf, got, standard)
		}
	}
	if alle := sicherungsDateien(t, path); len(alle) != 1 {
		t.Errorf("Sicherungen = %v, want eine vor der Umstellung", alle)
	}
}

func TestFixkostenEingabe_PVReihenfolge(t *testing.T) {
	db := openTestDB(t)
	in := FixkostenInput{Monat: "2026-01-01"}
	id, err := CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatal(err)
	}
	lies := func() *FixkostenEingabeDetails {
		t.Helper()
		all, err := AllFixkostenEingabenDetails(db)
		if err != nil || len(all) != 1 {
			t.Fatalf("Details = %v, %v", all, err)
		}
		return all[0]
	}
	if d := lies(); d.PVReihenfolge != PVReihenfolgeStandard || d.PVWallboxZuerst != PVWallbox1 {
		t.Errorf("leer = %q %q, want Standard", d.PVReihenfolge, d.PVWallboxZuerst)
	}
	in.PVReihenfolge = NeuePVReihenfolge(PVWohnung2, PVWallboxen, PVWaermepumpe)
	in.PVWallboxZuerst = PVWallbox2
	if err := UpdateFixkostenEingabe(db, id, in); err != nil {
		t.Fatal(err)
	}
	if d := lies(); d.PVReihenfolge != "wohnung2|wallboxen|waermepumpe" || d.PVWallboxZuerst != PVWallbox2 {
		t.Errorf("gespeichert = %q %q", d.PVReihenfolge, d.PVWallboxZuerst)
	}

	for _, c := range []struct {
		feld Feldart
		in   FixkostenInput
	}{
		{FeldPVReihenfolge, FixkostenInput{Monat: "2026-02-01", PVReihenfolge: "wallboxen|wallboxen|wohnung2"}},
		{FeldPVReihenfolge, FixkostenInput{Monat: "2026-02-01", PVReihenfolge: "wallboxen|wohnung2"}},
		{FeldPVWallboxZuerst, FixkostenInput{Monat: "2026-02-01", PVWallboxZuerst: "wallbox3"}},
	} {
		var fehler *EingabeFehler
		if err := c.in.Validate(); !errors.As(err, &fehler) || fehler.Feld != c.feld {
			t.Errorf("Validate(%q %q) = %v, want Feld %d", c.in.PVReihenfolge, c.in.PVWallboxZuerst, err, c.feld)
		}
	}
}
