package web

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// mietverhaeltnisMaske is one form of the section "Mietverhältnisse".
type mietverhaeltnisMaske struct {
	store.Mietverhaeltnis
	P     string // id prefix of the fields, unique on the page
	Stand string // marker of the shown values (#625), "" for a new one
}

// mietverhaeltnisWohnung is one apartment of the section.
type mietverhaeltnisWohnung struct {
	Wohnung   string
	Eintraege []mietverhaeltnisMaske
	Neu       mietverhaeltnisMaske
}

// mietverhaeltnisAngelegt feeds the notice after a Mietverhältnis was created.
type mietverhaeltnisAngelegt struct {
	Wohnung string
	Einzug  string // "Juli 2025"
	// OhneKennwort: the Mieter of the apartment log in without a password.
	OhneKennwort bool
	ApartmentID  int64
}

func mietverhaeltnisStand(m store.Mietverhaeltnis) string {
	return marke("mietverhaeltnis", m.ID, fmt.Appendf(nil, "%#v", m))
}

// fixkostenPruefHinweis are the months to check after saving a Mietverhältnis,
// nil if the request follows no save or none has amounts.
func fixkostenPruefHinweis(db *sql.DB, alle []store.Mietverhaeltnis, q url.Values) ([]fixkostenListItem, error) {
	gespeichert := cmp.Or(q.Get("angelegt"), q.Get("geaendert"))
	for _, m := range alle {
		if strconv.FormatInt(m.ID, 10) != gespeichert {
			continue
		}
		eingaben, err := store.AllFixkostenEingabenDetails(db)
		if err != nil {
			return nil, err
		}
		vorher := store.Mietverhaeltnis{Einzug: q.Get("vorher_einzug"), Auszug: q.Get("vorher_auszug")}
		return fixkostenPruefMonate(eingaben, m, vorher), nil
	}
	return nil, nil
}

// mietverhaeltnisSeite builds the section per apartment. angelegt is the query
// parameter with the id of a just created one.
func mietverhaeltnisSeite(apartments []store.Apartment, alle []store.Mietverhaeltnis, angelegt string) ([]mietverhaeltnisWohnung, *mietverhaeltnisAngelegt) {
	var out []mietverhaeltnisWohnung
	var hinweis *mietverhaeltnisAngelegt
	for _, a := range apartments {
		w := mietverhaeltnisWohnung{Wohnung: a.Name, Neu: mietverhaeltnisMaske{
			Mietverhaeltnis: store.Mietverhaeltnis{ApartmentID: a.ID},
			P:               "neu" + strconv.FormatInt(a.ID, 10),
		}}
		for _, m := range alle {
			if m.ApartmentID != a.ID {
				continue
			}
			id := strconv.FormatInt(m.ID, 10)
			w.Eintraege = append(w.Eintraege, mietverhaeltnisMaske{Mietverhaeltnis: m, P: id, Stand: mietverhaeltnisStand(m)})
			if id == angelegt {
				hinweis = &mietverhaeltnisAngelegt{Wohnung: a.Name, Einzug: store.MonatLabel(m.Einzug), ApartmentID: a.ID}
			}
		}
		out = append(out, w)
	}
	return out, hinweis
}

// mietverhaeltnisFehler maps an error of saving or deleting to the HTTP status,
// the German text and the form field.
func mietverhaeltnisFehler(err error) (status int, text, feld string) {
	var e *store.MietverhaeltnisError
	switch {
	case errors.Is(err, store.ErrMietverhaeltnisNotFound):
		return http.StatusNotFound, "Mietverhältnis nicht gefunden", ""
	case !errors.As(err, &e):
		return http.StatusInternalServerError, "mietverhaeltnis: " + err.Error(), ""
	}
	anderes := func() string {
		return mietverhaeltnisName(e.Anderes) + ", " + e.Anderes.Zeitraum() + "."
	}
	switch e.Grund {
	case store.MietverhaeltnisEinzugFehlt:
		return http.StatusBadRequest, "Der Einzugsmonat ist ein Pflichtfeld.", "einzug"
	case store.MietverhaeltnisEinzugUngueltig:
		return http.StatusBadRequest, "Ungültiger Einzugsmonat.", "einzug"
	case store.MietverhaeltnisAuszugUngueltig:
		return http.StatusBadRequest, "Ungültiger Auszugsmonat.", "auszug"
	case store.MietverhaeltnisAuszugVorEinzug:
		return http.StatusBadRequest, "Der Auszugsmonat liegt vor dem Einzugsmonat.", "auszug"
	case store.MietverhaeltnisZweitesOhneEnde:
		return http.StatusBadRequest, "Es läuft schon ein Mietverhältnis: " + anderes() + " Trag dort zuerst den Auszugsmonat ein.", "auszug"
	case store.MietverhaeltnisUeberschneidung:
		return http.StatusBadRequest, "Überschneidet sich mit einem anderen Mietverhältnis: " + anderes() + " Jeder Monat gehört höchstens zu einem.", "einzug"
	case store.MietverhaeltnisBeiEigennutzung:
		return http.StatusBadRequest, "Die Wohnung steht auf Eigennutzung. Stell zuerst den Wohnungsstatus auf Vermietung und speichere.", "einzug"
	}
	return http.StatusBadRequest, "ungültige Wohnung", ""
}

func mietverhaeltnisAntwort(w http.ResponseWriter, err error) {
	status, text, feld := mietverhaeltnisFehler(err)
	if feld != "" {
		w.Header().Set(fehlerFeldHeader, feld)
	}
	http.Error(w, text, status)
}

// handleMietverhaeltnisSpeichern creates a Mietverhältnis, or changes the one
// named by {id}. After creating, the page reminds of the password.
func handleMietverhaeltnisSpeichern() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form: "+err.Error(), http.StatusBadRequest)
			return
		}
		m := store.Mietverhaeltnis{
			Name:      formText(r.Form, "name"),
			Anschrift: formText(r.Form, "anschrift"),
			Du:        r.Form.Get("anrede") == "du",
			Vornamen:  formText(r.Form, "vornamen"),
			Einzug:    monatInput(r.Form.Get("einzug")).toStored(),
			Auszug:    monatInput(r.Form.Get("auszug")).toStored(),
		}
		speicherSperre.Lock()
		defer speicherSperre.Unlock()
		var vorher store.Mietverhaeltnis // zero for a new one
		if r.PathValue("id") != "" {
			var ok bool
			if vorher, ok = mietverhaeltnisAusFormular(w, r, db); !ok {
				return
			}
			m.ID = vorher.ID
		} else {
			// An unparsable id stays 0, which the store refuses.
			m.ApartmentID, _ = strconv.ParseInt(r.Form.Get("wohnung"), 10, 64)
		}
		id, err := store.SaveMietverhaeltnis(db, m)
		if err != nil {
			mietverhaeltnisAntwort(w, err)
			return
		}
		// The target page lists the months that fell to it, see
		// fixkostenPruefHinweis.
		query := url.Values{"angelegt": {strconv.FormatInt(id, 10)}}
		if m.ID != 0 {
			query = url.Values{"geaendert": {strconv.FormatInt(id, 10)}, "vorher_einzug": {vorher.Einzug}, "vorher_auszug": {vorher.Auszug}}
		}
		http.Redirect(w, r, requestBase(r)+"/stammdaten?"+query.Encode()+"#mietverhaeltnisse", http.StatusFound)
	}
}

// mietverhaeltnisAusFormular is the Mietverhältnis {id}, if the posted form
// still shows it (#625), else the request is answered. The caller holds
// speicherSperre until it has written.
func mietverhaeltnisAusFormular(w http.ResponseWriter, r *http.Request, db *sql.DB) (store.Mietverhaeltnis, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ungültiges Mietverhältnis", http.StatusBadRequest)
		return store.Mietverhaeltnis{}, false
	}
	alle, err := store.Mietverhaeltnisse(db)
	if err != nil {
		mietverhaeltnisAntwort(w, err)
		return store.Mietverhaeltnis{}, false
	}
	i := slices.IndexFunc(alle, func(m store.Mietverhaeltnis) bool { return m.ID == id })
	if i < 0 {
		mietverhaeltnisAntwort(w, store.ErrMietverhaeltnisNotFound)
		return store.Mietverhaeltnis{}, false
	}
	return alle[i], passtStand(w, r, mietverhaeltnisStand(alle[i]), nil)
}

func handleMietverhaeltnisLoeschen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := dbFromContext(r.Context())
		// Read before the lock: a slow upload must not block other saves.
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form: "+err.Error(), http.StatusBadRequest)
			return
		}
		speicherSperre.Lock()
		defer speicherSperre.Unlock()
		m, ok := mietverhaeltnisAusFormular(w, r, db)
		if !ok {
			return
		}
		if err := store.DeleteMietverhaeltnis(db, m.ID); err != nil {
			mietverhaeltnisAntwort(w, err)
			return
		}
		http.Redirect(w, r, requestBase(r)+"/stammdaten#mietverhaeltnisse", http.StatusFound)
	}
}
