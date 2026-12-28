package web

import "testing"

// Every step of the Ablesung says how many decimal places to enter.
func TestWizard_HinweisNachkommastellen(t *testing.T) {
	mustContain(t, wizardBody(t, openTestDB(t)),
		"Alle Nachkommastellen eintragen, die der Zähler zeigt, möglichst 2.",
		"Bitte 3 Nachkommastellen eintragen. Zeigt der Zähler weniger, alle, die er hat.",
		"Bitte 3 Nachkommastellen eintragen, beim Hauptwasserzähler (Gesamt) 4. Zeigt der Zähler weniger, alle, die er hat.")
}
