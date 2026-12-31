package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/http"
	"sync"

	"github.com/larknafets/nebenkostenrechner/internal/store"
)

// veraltetText answers the save of a stale form (#625).
const veraltetText = "Inzwischen geändert, nichts gespeichert. Bitte die Seite neu laden."

// standSchluessel is new with every start: the marker of a form reveals
// nothing about the values behind it, and no password.
var standSchluessel = func() []byte {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never fails
	return b
}()

// speicherSperre makes comparing the marker and writing one step: every save
// of a correcting form and every delete of an entry holds it.
// CSV imports and moving a Kostenposition don't need it: imports only add
// entries, and a Stammdaten save writes no order.
var speicherSperre sync.Mutex

// marke is the marker of the content of an entry.
func marke(art string, id int64, inhalt []byte) string {
	mac := hmac.New(sha256.New, standSchluessel)
	mac.Write(fmt.Appendf(nil, "%s %d\n", art, id))
	mac.Write(inhalt)
	return hex.EncodeToString(mac.Sum(nil))
}

// stand is the marker of the stored entry. A form reads it before its values,
// so a save in between makes the form stale, never old values current.
func stand(db *sql.DB, art store.Eintragsart, id int64) (string, error) {
	inhalt, err := store.Inhalt(db, art, id)
	if err != nil {
		return "", err
	}
	return marke(string(art), id, inhalt), nil
}

// sonderkostenStand is the marker of one entry, from the values themselves.
func sonderkostenStand(s store.Sonderkosten) string {
	return marke("sonderkosten", s.ID, fmt.Appendf(nil, "%#v", s))
}

// passtStand answers the request itself unless the posted form still shows
// the current entry. The caller holds speicherSperre until it has written.
func passtStand(w http.ResponseWriter, r *http.Request, aktuell string, err error) bool {
	if err != nil {
		http.Error(w, "stand: "+err.Error(), http.StatusInternalServerError)
		return false
	}
	if !hmac.Equal([]byte(r.PostFormValue("stand")), []byte(aktuell)) {
		http.Error(w, veraltetText, http.StatusBadRequest)
		return false
	}
	return true
}
