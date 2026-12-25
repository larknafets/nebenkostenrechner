package web

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #557: the Einmalzahlung is entered on the Fixkosteneingabe for a
// rented apartment, through the HTTP handlers.

// gespeicherteEinmalzahlung is what the store holds for the only Eingabe.
func gespeicherteEinmalzahlung(t *testing.T, db *sql.DB) map[int64]float64 {
	t.Helper()
	all, err := store.AllFixkostenEingabenDetails(db)
	if err != nil || len(all) != 1 {
		t.Fatalf("Eingaben = %d, err %v, want 1", len(all), err)
	}
	return all[0].Einmalzahlung
}

func einmalzahlungForm(monat, wert string) url.Values {
	f := fixkostenForm(monat)
	f.Set("einmalzahlung_2", wert)
	return f
}

func TestFixkostenFormular_EinmalzahlungNurBeiVermietung(t *testing.T) {
	db := openTestDB(t)

	body := getFixkostenForm(t, db, "")
	if !strings.Contains(body, `name="einmalzahlung_2"`) {
		t.Error("Formular ohne einmalzahlung_2 (Wohnung 2 ist vermietet)")
	}
	if strings.Contains(body, `name="einmalzahlung_1"`) {
		t.Error("Formular enthält einmalzahlung_1, obwohl Wohnung 1 Eigennutzung ist")
	}
	if feldPflicht(body, "einmalzahlung_2") {
		t.Error("einmalzahlung_2 ist ein Pflichtfeld, soll leer erlaubt sein")
	}

	setStatus(t, db, 2, store.StatusEigennutzung)
	if body := getFixkostenForm(t, db, ""); strings.Contains(body, "Einmalzahlung") {
		t.Error("beide Wohnungen Eigennutzung: Formular fragt trotzdem die Einmalzahlung")
	}
}

func TestFixkostenFormular_EinmalzahlungNeuLeerBearbeitenGespeichert(t *testing.T) {
	db := openTestDB(t)
	in := seedFixkostenInput("2026-08-01")
	in.Einmalzahlung = map[int64]float64{2: -12.5}
	id, err := store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if body := getFixkostenForm(t, db, ""); !strings.Contains(body, `name="einmalzahlung_2" value=""`) {
		t.Error("Neu-Formular belegt die Einmalzahlung vor")
	}
	if body := getFixkostenForm(t, db, strconv.FormatInt(id, 10)); !strings.Contains(body, `name="einmalzahlung_2" value="-12.5"`) {
		t.Error("Bearbeiten-Formular zeigt die gespeicherte Einmalzahlung nicht")
	}
}

func TestFixkostenSpeichern_EinmalzahlungRundetUndLaedt(t *testing.T) {
	db := openTestDB(t)
	if w := postFixkostenForm(t, db, "/fixkosten", einmalzahlungForm("2027-01", "240.126"), ""); w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	if got := gespeicherteEinmalzahlung(t, db); len(got) != 1 || got[2] != 240.13 {
		t.Errorf("Einmalzahlung = %v, want 2:240.13", got)
	}
}

func TestFixkostenSpeichern_EinmalzahlungNegativGespeichert(t *testing.T) {
	db := openTestDB(t)
	if w := postFixkostenForm(t, db, "/fixkosten", einmalzahlungForm("2027-01", "-75"), ""); w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	if got := gespeicherteEinmalzahlung(t, db); got[2] != -75 {
		t.Errorf("Einmalzahlung = %v, want 2:-75", got)
	}
}

func TestFixkostenBearbeiten_EinmalzahlungFehltLeerNullLoescht(t *testing.T) {
	db := openTestDB(t)
	in := seedFixkostenInput("2026-08-01")
	in.Einmalzahlung = map[int64]float64{2: 240}
	id, err := store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	sid := strconv.FormatInt(id, 10)
	save := func(f url.Values) {
		t.Helper()
		if w := postFixkostenForm(t, db, "/fixkosten/"+sid, f, sid); w.Code != http.StatusFound {
			t.Fatalf("status %d (%s)", w.Code, w.Body.String())
		}
	}

	// Field missing in the form: the stored value stays.
	save(fixkostenForm("2026-08"))
	if got := gespeicherteEinmalzahlung(t, db); got[2] != 240 {
		t.Fatalf("ohne Feld = %v, want unverändert 240", got)
	}
	for _, c := range []struct{ name, wert string }{{"leer", ""}, {"null", "0"}, {"gerundet null", "0.004"}} {
		// Put it back, then delete it with this input.
		save(einmalzahlungForm("2026-08", "240"))
		if got := gespeicherteEinmalzahlung(t, db); got[2] != 240 {
			t.Fatalf("%s: Wert nicht gesetzt: %v", c.name, got)
		}
		save(einmalzahlungForm("2026-08", c.wert))
		if got := gespeicherteEinmalzahlung(t, db); len(got) != 0 {
			t.Errorf("%s: Einmalzahlung = %v, want gelöscht", c.name, got)
		}
	}
}

func TestFixkostenSpeichern_EinmalzahlungNullLegtKeineZeileAn(t *testing.T) {
	db := openTestDB(t)
	for _, wert := range []string{"", "0", "0.004", "-0.004"} {
		if w := postFixkostenForm(t, db, "/fixkosten", einmalzahlungForm("2027-01", wert), ""); w.Code != http.StatusFound {
			t.Fatalf("%q: status %d (%s)", wert, w.Code, w.Body.String())
		}
		if got := gespeicherteEinmalzahlung(t, db); len(got) != 0 {
			t.Errorf("%q: Einmalzahlung = %v, want keine Zeile", wert, got)
		}
		all, _ := store.AllFixkostenEingabenDetails(db)
		if err := store.DeleteFixkostenEingabe(db, all[0].ID); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFixkostenSpeichern_EinmalzahlungUngueltigWirdAbgelehnt(t *testing.T) {
	for _, wert := range []string{"NaN", "Inf", "-Inf", "1e308", "1000000.01", "-1000001", "abc"} {
		t.Run(wert, func(t *testing.T) {
			db := openTestDB(t)
			w := postFixkostenForm(t, db, "/fixkosten", einmalzahlungForm("2027-01", wert), "")
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Einmalzahlung") {
				t.Errorf("status %d body %q, want 400 mit Hinweis auf die Einmalzahlung", w.Code, w.Body.String())
			}
			if all, _ := store.AllFixkostenEingabenDetails(db); len(all) != 0 {
				t.Errorf("Eingaben = %d, want nichts gespeichert", len(all))
			}
		})
	}
}

func TestFixkostenBearbeiten_UngueltigeEinmalzahlungLaesstWertStehen(t *testing.T) {
	db := openTestDB(t)
	in := seedFixkostenInput("2026-08-01")
	in.Einmalzahlung = map[int64]float64{2: 240}
	id, _ := store.CreateFixkostenEingabe(db, in)
	sid := strconv.FormatInt(id, 10)
	if w := postFixkostenForm(t, db, "/fixkosten/"+sid, einmalzahlungForm("2026-08", "NaN"), sid); w.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", w.Code)
	}
	if got := gespeicherteEinmalzahlung(t, db); got[2] != 240 {
		t.Errorf("Einmalzahlung = %v, want unverändert 240", got)
	}
}

func TestFixkostenFormular_EinmalzahlungEigennutzungBleibtUnberuehrt(t *testing.T) {
	db := openTestDB(t)
	in := seedFixkostenInput("2026-08-01")
	in.Einmalzahlung = map[int64]float64{2: 240}
	id, _ := store.CreateFixkostenEingabe(db, in)
	sid := strconv.FormatInt(id, 10)

	setStatus(t, db, 2, store.StatusEigennutzung)
	if body := getFixkostenForm(t, db, sid); strings.Contains(body, `name="einmalzahlung_2"`) {
		t.Error("Bearbeiten zeigt ein Feld für die Einmalzahlung der Eigennutzung")
	}
	f := fixkostenForm("2026-08")
	f.Set("einmalzahlung_2", "999") // a stale client must not overwrite it
	if w := postFixkostenForm(t, db, "/fixkosten/"+sid, f, sid); w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	if got := gespeicherteEinmalzahlung(t, db); got[2] != 240 {
		t.Errorf("Einmalzahlung = %v, want unverändert 240", got)
	}

	// Rented again: the stored value is back in the form.
	setStatus(t, db, 2, store.StatusVermietet)
	if body := getFixkostenForm(t, db, sid); !strings.Contains(body, `name="einmalzahlung_2" value="240"`) {
		t.Error("nach Wiedervermietung zeigt das Formular den gespeicherten Wert nicht")
	}
}

func TestFixkostenLoeschen_MitEinmalzahlung(t *testing.T) {
	db := openTestDB(t)
	in := seedFixkostenInput("2026-08-01")
	in.Einmalzahlung = map[int64]float64{2: 240}
	id, _ := store.CreateFixkostenEingabe(db, in)
	sid := strconv.FormatInt(id, 10)

	req := httptest.NewRequest(http.MethodPost, "/fixkosten/"+sid+"/loeschen", nil)
	req.SetPathValue("id", sid)
	w := httptest.NewRecorder()
	handleDeleteFixkosten()(w, requestWithDB(req, db))
	if w.Code != http.StatusFound {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM einmalzahlungen`).Scan(&n); err != nil || n != 0 {
		t.Errorf("Einmalzahlungen = %d (%v), want 0", n, err)
	}
}
