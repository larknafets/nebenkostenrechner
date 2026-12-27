package web

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// Tests for #591: the row Sonderkosten on the Jahreskarte of an apartment
// ("X € bereits umgelegt · Y € trägt Vermieter:in"), through the HTTP seam.

var sonderkostenZeileRegexp = regexp.MustCompile(`<div class="[^"]*stat-sonderkosten[^"]*"[^>]*>(.*?)</div>`)
var htmlTagRegexp = regexp.MustCompile(`<[^>]*>`)

// zeilen returns the text of every Sonderkosten row of the page, in the order
// of the cards: tags dropped, &nbsp; as a plain space.
func sonderkostenZeilen(body string) []string {
	var out []string
	for _, m := range sonderkostenZeileRegexp.FindAllStringSubmatch(body, -1) {
		text := htmlTagRegexp.ReplaceAllString(m[1], "")
		out = append(out, strings.ReplaceAll(text, "&nbsp;", " "))
	}
	return out
}

func sonderkostenJahreskarteDB(t *testing.T, eintraege ...store.Sonderkosten) *sql.DB {
	t.Helper()
	db := openTestDB(t)
	for i, monat := range []string{"2026-10-01", "2026-11-01"} {
		in := seedPeriodInputAt(monat)
		in.Readings["strom_gesamt"] = float64(100 * i)
		if _, err := createPeriod(db, in); err != nil {
			t.Fatalf("createPeriod %s: %v", monat, err)
		}
	}
	for _, s := range eintraege {
		if _, err := store.CreateSonderkosten(db, s); err != nil {
			t.Fatalf("CreateSonderkosten %q: %v", s.Betreff, err)
		}
	}
	return db
}

func dashboardHTMLUnter(t *testing.T, db *sql.DB, a *Zugang, query string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/"+query, nil)
	w := httptest.NewRecorder()
	handleDashboard("v0", "", a)(w, requestWithDB(req, db))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	return w.Body.String()
}

// All four kinds of entries: umlegbar (Haus, Wohnung 2), not umlegbar for
// Wohnung 1, Wohnung 2 and Haus. The Haus halves add up to the Rechnungsbetrag.
func vierArtenSonderkosten() []store.Sonderkosten {
	return []store.Sonderkosten{
		{Monat: "2026-11-01", Betreff: "Pumpe", Art: store.ArtReparatur, Betrag: 100, Objekt: store.ObjektHaus, Umlegbar: true, Logik: store.LogikWohneinheit},
		{Monat: "2026-11-01", Betreff: "Spülmaschine", Art: store.ArtNeuanschaffung, Betrag: 40, Objekt: store.ObjektWohnung2, Umlegbar: true},
		{Monat: "2026-10-01", Betreff: "Wasserhahn", Art: store.ArtReparatur, Betrag: 25.5, Objekt: store.ObjektWohnung1},
		{Monat: "2026-11-01", Betreff: "Dach", Art: store.ArtReparatur, Betrag: 999, Objekt: store.ObjektWohnung2},
		{Monat: "2026-11-01", Betreff: "Rauchmelder", Art: store.ArtWartung, Betrag: 33.33, Objekt: store.ObjektHaus},
	}
}

func TestDashboard_SonderkostenZeileVierArten(t *testing.T) {
	db := sonderkostenJahreskarteDB(t, vierArtenSonderkosten()...)
	body := dashboardHTMLUnter(t, db, newZugang("", nil), "")
	got := sonderkostenZeilen(body)
	// Wohnung 1: 50 of the Pumpe, 25,50 own + 16,67 of the Rauchmelder.
	// Wohnung 2: 50 + 40 umgelegt, 999 own + 16,66 of the Rauchmelder (16,67 + 16,66 = 33,33).
	want := []string{
		"Sonderkosten 50,00 € bereits umgelegt · 42,17 € trägt Vermieter:in",
		"Sonderkosten 90,00 € bereits umgelegt · 1.015,66 € trägt Vermieter:in",
	}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("Zeilen = %q, want %q", got, want)
	}
	// Styled like the other values of the card (#602), not like a hint.
	for _, want := range []string{
		`<div class="abschlag-value stat-sonderkosten"><span class="label">Sonderkosten</span>`,
		`<span class="amount">50,00&nbsp;€</span> bereits umgelegt`,
		`<span class="amount">42,17&nbsp;€</span> trägt Vermieter:in`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("Jahreskarte ohne %q", want)
		}
	}
}

func TestDashboard_SonderkostenZeileNurMitEintrag(t *testing.T) {
	// Only Wohnung 1 has an entry, not umlegbar: Wohnung 2 gets no row.
	db := sonderkostenJahreskarteDB(t, store.Sonderkosten{Monat: "2026-10-01", Betreff: "Wasserhahn", Art: store.ArtReparatur, Betrag: 25.5, Objekt: store.ObjektWohnung1})
	got := sonderkostenZeilen(dashboardHTMLUnter(t, db, newZugang("", nil), ""))
	if len(got) != 1 || got[0] != "Sonderkosten 0,00 € bereits umgelegt · 25,50 € trägt Vermieter:in" {
		t.Errorf("Zeilen = %q", got)
	}
	if got := sonderkostenZeilen(dashboardHTMLUnter(t, sonderkostenJahreskarteDB(t), newZugang("", nil), "")); len(got) != 0 {
		t.Errorf("ohne Eintrag Zeilen = %q, want keine", got)
	}
}

func TestDashboard_SonderkostenZeileEigennutzung(t *testing.T) {
	db := sonderkostenJahreskarteDB(t, vierArtenSonderkosten()...)
	setStatus(t, db, 2, store.StatusEigennutzung)
	got := sonderkostenZeilen(dashboardHTMLUnter(t, db, newZugang("", nil), ""))
	if len(got) != 2 || got[1] != "Sonderkosten 90,00 € bereits umgelegt · 1.015,66 € trägt Vermieter:in" {
		t.Errorf("Zeilen = %q", got)
	}
}

func TestDashboard_SonderkostenZeileBisMonat(t *testing.T) {
	db := sonderkostenJahreskarteDB(t, vierArtenSonderkosten()...)
	got := sonderkostenZeilen(dashboardHTMLUnter(t, db, newZugang("", nil), "?bis=2026-10-01"))
	if len(got) != 1 || got[0] != "Sonderkosten 0,00 € bereits umgelegt · 25,50 € trägt Vermieter:in" {
		t.Errorf("Zeilen bis Oktober = %q", got)
	}
}

// A not umlegbar entry creates neither a month nor a year, and counts only once
// its month is selectable.
func TestDashboard_NichtUmlegbarLegtKeinenMonatAn(t *testing.T) {
	db := sonderkostenJahreskarteDB(t,
		store.Sonderkosten{Monat: "2027-03-01", Betreff: "Zaun", Art: store.ArtReparatur, Betrag: 777, Objekt: store.ObjektWohnung1},
		store.Sonderkosten{Monat: "2026-12-01", Betreff: "Tor", Art: store.ArtReparatur, Betrag: 555, Objekt: store.ObjektWohnung1},
	)
	dd := mustLoadDashboard(t, db)
	if dd.Jahr != 2026 || len(dd.BisMonate) != 2 {
		t.Errorf("Jahr %d, BisMonate %v, want 2026 mit zwei Monaten", dd.Jahr, dd.BisMonate)
	}
	body := dashboardHTMLUnter(t, db, newZugang("", nil), "")
	if got := sonderkostenZeilen(body); len(got) != 0 {
		t.Errorf("Zeilen = %q, want keine (Monate nicht wählbar)", got)
	}
	if strings.Contains(body, "777,00") || strings.Contains(body, "555,00") {
		t.Error("Betrag eines nicht wählbaren Monats im HTML")
	}
}

func TestDashboard_SonderkostenZeileJeRolle(t *testing.T) {
	const nichtUmlegbar = "1.015,66"
	for _, tt := range []struct {
		name  string
		rolle store.Rolle
		wohn  []store.Recht
		zeile int // number of rows
	}{
		{"Mieter Wohnung 2 ohne Recht", store.RolleMieter, []store.Recht{store.RechtWohnung1, store.RechtWohnung2}, 0},
		{"Mieter Wohnung 2 mit Recht sieht nur die eigene", store.RolleMieter, []store.Recht{store.RechtWohnung1, store.RechtWohnung2, store.RechtSonderkostenJahreskarte}, 1},
		{"Nicht angemeldet ohne Recht", store.RolleNichtAngemeldet, []store.Recht{store.RechtWohnung1, store.RechtWohnung2}, 0},
		{"Nicht angemeldet mit Recht sieht jede sichtbare", store.RolleNichtAngemeldet, []store.Recht{store.RechtWohnung1, store.RechtWohnung2, store.RechtSonderkostenJahreskarte}, 2},
		{"Nicht angemeldet mit Recht, nur Wohnung 2 sichtbar", store.RolleNichtAngemeldet, []store.Recht{store.RechtWohnung2, store.RechtSonderkostenJahreskarte}, 1},
		{"Recht ohne sichtbare Wohnung", store.RolleNichtAngemeldet, []store.Recht{store.RechtSonderkostenJahreskarte}, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := sonderkostenJahreskarteDB(t, vierArtenSonderkosten()...)
			body := dashboardHTMLUnter(t, db, zugangMit(tt.rolle, tt.wohn...), "")
			if got := sonderkostenZeilen(body); len(got) != tt.zeile {
				t.Errorf("Zeilen = %q, want %d", got, tt.zeile)
			}
			if tt.zeile == 0 {
				// Without the right no amount of the entries stands anywhere.
				for _, betrag := range []string{nichtUmlegbar, "999,00", "25,50", "16,67", "16,66", "42,17", "bereits umgelegt", "trägt Vermieter"} {
					if strings.Contains(body, betrag) {
						t.Errorf("%q ohne Recht im HTML", betrag)
					}
				}
			}
		})
	}
}

// The row changes no sum: the Jahreskarte total and Saldo equal those without
// the not umlegbar entries.
func TestDashboard_SonderkostenZeileAendertKeineSumme(t *testing.T) {
	alle := vierArtenSonderkosten()
	var nurUmlegbar []store.Sonderkosten
	for _, s := range alle {
		if s.Umlegbar {
			nurUmlegbar = append(nurUmlegbar, s)
		}
	}
	mit, _ := buildEntityView(mustLoadDashboard(t, sonderkostenJahreskarteDB(t, alle...)), nil, 2)
	ohne, _ := buildEntityView(mustLoadDashboard(t, sonderkostenJahreskarteDB(t, nurUmlegbar...)), nil, 2)
	if mit.GesamtEUR != ohne.GesamtEUR || mit.FixkostenEUR != ohne.FixkostenEUR || mit.Saldo.Wert() != ohne.Saldo.Wert() {
		t.Errorf("mit %+v, ohne %+v", mit, ohne)
	}
}
