package web

import (
	"database/sql"
	"strconv"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// wallbox_zuordnung_anzeige_test.go: Fixkosten detail, Ablesung detail and the
// wizard name the Wallbox-Zuordnung of the month, only with the right
// "Wallboxen" (#612).

// anzeigeDB stores one Ablesung in November 2026 whose Fixkosteneingabe has the
// Zuordnung z and returns the ids of both.
func anzeigeDB(t *testing.T, z store.WallboxZuordnung) (db *sql.DB, ablesungID, eingabeID int64) {
	t.Helper()
	db = openTestDB(t)
	ablesungID, err := store.CreatePeriod(db, seedPeriodInputAt("2026-11-01"))
	if err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	in := fixkostenMitPreisen("2026-11-01")
	in.WallboxZuordnung = z
	eingabeID, err = store.CreateFixkostenEingabe(db, in)
	if err != nil {
		t.Fatalf("CreateFixkostenEingabe: %v", err)
	}
	return db, ablesungID, eingabeID
}

// anzeigeZugang is a Mieter of Wohnung 1 who sees both apartments, with or
// without the right "Wallboxen".
func anzeigeZugang(wallboxen bool) *Zugang {
	rechte := []store.Recht{store.RechtWohnung1, store.RechtAblesungAnlegen}
	if wallboxen {
		rechte = append(rechte, store.RechtWallboxen)
	}
	return zugangBeziehung(store.RolleMieter, 1, rechte, []store.Recht{store.RechtWohnung2})
}

func TestFixkostenDetail_WallboxZuordnung(t *testing.T) {
	for _, z := range store.WallboxZuordnungen {
		db, _, id := anzeigeDB(t, z)
		pfad := strconv.FormatInt(id, 10)
		body := ablesungGet(t, anzeigeZugang(true), db, "/fixkosten/"+pfad, pfad, handleFixkostenDetail)
		if want := "<td>Zuordnung der Wallbox-Kosten</td><td>" + z.Label() + "</td>"; !strings.Contains(body, want) {
			t.Errorf("%s: Detail ohne %q", z, want)
		}
		if strings.Contains(body, "vollständig Wohnung 1") {
			t.Errorf("%s: Detail nennt noch das Häkchen", z)
		}
		ohne := ablesungGet(t, anzeigeZugang(false), db, "/fixkosten/"+pfad, pfad, handleFixkostenDetail)
		if strings.Contains(ohne, "Zuordnung der Wallbox-Kosten") || strings.Contains(ohne, z.Label()) {
			t.Errorf("%s: Zuordnung ohne Recht Wallboxen sichtbar", z)
		}
	}
}

// zuordnungsHinweise is the note of each choice in the wizard and the Ablesung
// detail.
var zuordnungsHinweise = map[store.WallboxZuordnung]string{
	store.WallboxWohnung1:  "Alle zu Wohnung 1",
	store.WallboxJeWohnung: "Je Wohnung eine, dafür ist der Wert für Wallbox 2 nötig",
	store.WallboxGetrennt:  "Keiner Wohnung",
}

func TestAblesungDetail_WallboxZuordnung(t *testing.T) {
	for z, hinweis := range zuordnungsHinweise {
		db, id, _ := anzeigeDB(t, z)
		body := detailBodyMit(t, anzeigeZugang(true), db, id, "")
		if got, want := absatz(body, "Zuordnung der Wallbox-Kosten"), "<strong>Zuordnung der Wallbox-Kosten:</strong> "+hinweis; got != want {
			t.Errorf("%s: Zeile = %q, want %q", z, got, want)
		}
		if strings.Contains(body, "vollständig Wohnung 1") {
			t.Errorf("%s: Detail nennt noch das Häkchen", z)
		}
		ohne := detailBodyMit(t, anzeigeZugang(false), db, id, "")
		if strings.Contains(ohne, "Zuordnung der Wallbox-Kosten") || strings.Contains(ohne, hinweis) {
			t.Errorf("%s: Zuordnung ohne Recht Wallboxen sichtbar", z)
		}
	}
}

// TestAblesungDetail_WallboxNichtZugeordnetNenntZuordnung: the note on costs
// that go to no apartment names the choice of the month.
func TestAblesungDetail_WallboxNichtZugeordnetNenntZuordnung(t *testing.T) {
	for z, want := range map[store.WallboxZuordnung]string{
		store.WallboxJeWohnung: "(Zuordnung der Wallbox-Kosten: Je Wohnung eine, dafür ist der Wert für Wallbox 2 nötig)",
		store.WallboxGetrennt:  "(Zuordnung der Wallbox-Kosten: Keiner Wohnung)",
	} {
		db := openTestDB(t)
		id := wallboxAblesungen(t, db, nil, nil, false)
		in := fixkostenMitPreisen("2026-11-01")
		in.WallboxZuordnung = z
		eingaben, err := store.AllFixkostenEingabenDetails(db)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range eingaben {
			if e.Monat == in.Monat {
				if err := store.UpdateFixkostenEingabe(db, e.ID, in); err != nil {
					t.Fatal(err)
				}
			}
		}
		body := detailBody(t, db, id)
		if !strings.Contains(body, "keiner Wohnung zugeordnet "+want) {
			t.Errorf("%s: Hinweis ohne %q", z, want)
		}
	}
}

// Without Fixkosten the page says only that they are missing (ADR 0004).
func TestAblesungDetail_WallboxZuordnungOhneFixkosten(t *testing.T) {
	db := openTestDB(t)
	if _, err := store.CreatePeriod(db, seedPeriodInputAt("2026-10-01")); err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	id, err := store.CreatePeriod(db, seedPeriodInputAt("2026-11-01"))
	if err != nil {
		t.Fatalf("CreatePeriod: %v", err)
	}
	body := detailBodyMit(t, anzeigeZugang(true), db, id, "")
	if got := absatz(body, "Zuordnung der Wallbox-Kosten"); !strings.Contains(got, "Fixkosten fehlen") {
		t.Errorf("Zeile = %q, want Fixkosten fehlen", got)
	}
	for _, weg := range []string{"Häkchen", "vollständig Wohnung 1", "Wert für Wallbox 2", "Aufteilung der Wallbox"} {
		if strings.Contains(body, weg) {
			t.Errorf("Detail ohne Fixkosten zeigt %q", weg)
		}
	}
}

func TestAblesungDetail_HaushaltJeWohnung(t *testing.T) {
	db := openTestDB(t)
	body := detailBody(t, db, wallboxAblesungen(t, db, nil, nil, false))
	for _, want := range []string{"<tr><td>Haushalt Wohnung 1</td>", "<tr><td>Haushalt Wohnung 2</td>"} {
		if !strings.Contains(body, want) {
			t.Errorf("Stromkosten ohne %q", want)
		}
	}
}

// TestWizard_WallboxZuordnungNurMitRechtWallboxen: note and script data only
// with the right "Wallboxen", whatever apartments the viewer sees.
func TestWizard_WallboxZuordnungNurMitRechtWallboxen(t *testing.T) {
	for z, hinweis := range zuordnungsHinweise {
		db, id, _ := anzeigeDB(t, z)
		pfad := strconv.FormatInt(id, 10)
		body := ablesungGet(t, anzeigeZugang(true), db, "/ablesungen/"+pfad+"/bearbeiten", pfad, handleEditWizardForm)
		if got, want := hinweisText(t, body), "Zuordnung der Wallbox-Kosten: "+hinweis; got != want {
			t.Errorf("%s: Hinweis = %q, want %q", z, got, want)
		}
		ohne := ablesungGet(t, anzeigeZugang(false), db, "/ablesungen/"+pfad+"/bearbeiten", pfad, handleEditWizardForm)
		for _, weg := range []string{`id="wallbox-hinweis"`, "data-hinweise", "Zuordnung der Wallbox-Kosten", hinweis} {
			if strings.Contains(ohne, weg) {
				t.Errorf("%s: %q ohne Recht Wallboxen im Formular", z, weg)
			}
		}
	}
}
