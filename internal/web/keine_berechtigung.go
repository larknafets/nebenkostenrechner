package web

import (
	"log"
	"net/http"
)

// keineBerechtigungSeite answers a logged-in Mieter who asked for a page
// reserved for the Vermieter or not granted to him with a 403.
func (z *Zugang) keineBerechtigungSeite(w http.ResponseWriter, r *http.Request, titel, text string) {
	data := struct {
		navData
		Aktuell string
		Titel   string
		Text    string
	}{navData: z.NavData(r), Titel: titel, Text: text}
	w.WriteHeader(http.StatusForbidden)
	if err := keineBerechtigungTemplate.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("keine berechtigung: %v", err)
	}
}
