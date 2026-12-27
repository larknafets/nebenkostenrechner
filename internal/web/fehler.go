package web

import (
	"errors"
	"net/http"
)

// fehlerFeldHeader names the form field a 400 response is about. The
// Fehler-Overlay (layout.html) marks that field and puts the focus back on
// it after the dialog closes. Optional: without it the overlay shows only
// the message.
const fehlerFeldHeader = "X-Fehler-Feld"

// badRequestFeld answers 400 with a user-facing message and the name of the
// offending form field.
func badRequestFeld(w http.ResponseWriter, msg, feld string) {
	w.Header().Set(fehlerFeldHeader, feld)
	http.Error(w, msg, http.StatusBadRequest)
}

// feldFehler is a form error that names the form field it is about.
type feldFehler struct{ msg, feld string }

func (e *feldFehler) Error() string { return e.msg }

// badRequestParse answers a form parse error with 400, with the field name if
// the error carries one.
func badRequestParse(w http.ResponseWriter, err error) {
	var f *feldFehler
	if errors.As(err, &f) {
		badRequestFeld(w, f.msg, f.feld)
		return
	}
	http.Error(w, err.Error(), http.StatusBadRequest)
}
