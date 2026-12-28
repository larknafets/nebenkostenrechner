<!--
Release notes for the next release. Add a line in the SAME commit that makes the
change. At a release the line moves into CHANGELOG.md and this file is emptied
again (docs/agents/releases.md).

What goes in: a change a user or the operator of the Home Assistant app can see
or feel. Not tests, CI, scripts, docs, lint fixes.
Reverted before the release? Delete the line. A bug that arose after the last
release gets no line, because no user has seen it. To tell the two apart, run
`git tag --contains <sha>` on the commit that caused the bug: an empty result
means no release carries it.

How to write it: one line, German, in the words of the user interface. Name what
changed for the user, not how it was built. Add "(#123)" when an issue drove the
change. Under "Fehlerkorrekturen" write what works now and name what went wrong
before, so a reader knows the bug.

Sections:
- Neue Funktionen: something that did not exist before.
- Verbesserungen: something existing gets better or more convenient.
- Fehlerkorrekturen: something went wrong and works now.
- Wartung: what the operator must know when updating: Go version, base image,
  environment variables, ports, data paths, migrations, security updates. The
  dependency updates of Dependabot are ONE line, added at the release, not one
  per update. The same for refactorings: if the release has any, ONE line
  "Interne Aufräumarbeiten am Code ohne sichtbare Änderung", added at the
  release, never one line per refactoring.

Optional first section "Vor dem Update": ONE short notice for the top of the
release notes, written as plain text starting with "**Vor dem Update:**" (the
release script turns it into a quote block). Only when a migration cannot be
undone (no way back to the old version) or when numbers of months already
recorded change (balance, settlement, calculation). Say what happens and what
changes, not what the user must do. Leave it empty otherwise, the Wartung line
stays as the detail.

Optional top section "Die größten Neuerungen": filled only at the release, only
for really big news, at most five short lines without issue numbers
(docs/agents/changelog.md). Leave it empty otherwise.

Keep every section, an empty one included. Do not change the headings.
-->

## Die größten Neuerungen

- **Steuerübersicht** für Vermieter:innen: Arbeitshilfe zum Abtippen der Anlage V, als PDF druckbar
- **Wallbox-Kosten** je Monat zuordnen
- **PV-Verteilung** je Monat selbst festlegen
- **Am Handy** aufgeräumter, Zählerstände mit Zifferntastatur

## Vor dem Update

**Vor dem Update:** Beim ersten Start baut die App die Datenbank um, ein Zurück zur alten Version geht nur über die Sicherung, und je nach Vermietung ändern sich Beträge erfasster Monate (siehe Wartung).

## Neue Funktionen

- Wallbox-Zuordnung: In der Fixkosteneingabe wählst du je Monat unter „Zuordnung der Wallbox-Kosten“ zwischen „Alle zu Wohnung 1“, „Je Wohnung eine“ und „Keiner Wohnung“. Die Wahl gilt für Dashboard und Jahresabrechnung. Was keiner Wohnung zugeordnet ist, steht auf der Karte „Wallboxen“ und in der Steuerübersicht, und bei fehlendem Zählerwert von Wallbox 2 warnt die App die Vermieter:innen. „Wie wird gerechnet?“ erklärt die drei Wege, die Demo zeigt „Je Wohnung eine“ und „Keiner Wohnung“. Die Umstellung des bisherigen Häkchens ändert keine Beträge (#611, #612, #613, #614, #615, #616).
- Dashboard: Die Jahreskarte zeigt je Wohnung als Bubble, ob sie „Vermietet“ ist oder in „Eigennutzung“.
- Sonderkosten in der Jahreskarte: Jede Wohnungskarte zeigt unter „Miete“ die Zeile „Sonderkosten“ mit dem bereits umgelegten Betrag und dem, was Vermieter:in trägt. Sie erscheint nur mit dem neuen Recht „Sonderkosten (Jahreskarte)“ und nur für die eigene Wohnung, und die Berechtigungen in den Stammdaten stehen dazu in drei Gruppen. Summe, Guthaben/Nachzahlung, Monatsübersicht und Abrechnung bleiben unverändert (#590, #591).
- Dashboard: Die Jahreskarte zeigt je Wohnung mit Sonderkosten die Zeile „Sonderkosten“: „X € bereits umgelegt · Y € trägt Vermieter:in“, für das Jahr bis zum gewählten Monat. Sie steht nur mit dem Recht „Sonderkosten (Jahreskarte)“ und ändert Summe, Guthaben/Nachzahlung, Monatsübersicht und Abrechnung nicht (#591).
- Steuerübersicht: Unter „Abrechnung“ wählen Vermieter:innen die Art „Steuerübersicht“ und ein Jahr und sehen Anschrift, Wohnfläche, Anteil, vermietete Monate je Wohnung, Einnahmen (Kaltmiete, Nebenkostenabschläge, Einmalzahlungen), Reparaturen und Instandhaltung, umgelegte und nicht umgelegte Kosten, „abziehbare Kosten gesamt“, „Nicht berücksichtigt“ und „Hinweise“ zu Lücken und zu dem, was die Übersicht nicht enthält, auch zu jedem vergangenen Monat ohne Fixkosteneingabe, in dem eine Mietwohnung vermietet sein müsste. Kostenpositionen mit Kosten, aber nichts Abziehbarem, stehen mit 0,00 € unter den nicht umgelegten Kosten. Dazu tragen sie bei Sonderkosten je Eintrag „Bezahlt am“ und „Für die Steuer“ ein, auch in der CSV (zwei neue Spalten am Ende), und je Kostenposition in den Stammdaten „Für die Steuer“. Sonderkosten zählen erst, wenn beim Eintrag „Ganzes Haus“ oder eine Wohnung gewählt ist, Vorgabe ist „Nicht abziehbar“. Mieter:innen sehen nichts davon. „Drucken“ ergibt ein A4-PDF. Abrechnung, Dashboard und Saldo bleiben unverändert (#594, #595, #596, #597, #598, #628).
- PV-Reihenfolge: Du kannst jetzt je Monat festlegen, wer die PV nach Wohnung 1 zuerst bekommt: in der Fixkosteneingabe unter „Wer bekommt den PV-Strom zuerst?“. Die Wahl erscheint im Fixkosten-Detail, in der Zuteilung im Ablesungs-Detail, in der Jahresabrechnung und im CSV der Fixkosten, „Wie wird gerechnet?“ erklärt sie mit einem Beispiel, und die Demo zeigt ab Juli des Vorjahres eine andere Reihenfolge. Die Wahl, wer die Wallboxen zahlt, und die Einspeisevergütung an Wohnung 1 bleiben unberührt (#619, #620, #621, #622, #623).
- PV-Reihenfolge: In der Fixkosteneingabe legst du je Monat unter „Wer bekommt den PV-Strom zuerst?“ die Reihenfolge von Wallboxen, Wärmepumpe und Wohnung 2 fest, Wohnung 1 bleibt fest ganz oben. Berechnung, Anzeigen und die Zuteilung im Ablesungs-Detail folgen der Wahl, das Fixkosten-Detail nennt sie. Ohne Fixkosten des Monats zeigt das Ablesungs-Detail die Standardreihenfolge als vorläufig (#619).
- PV-Reihenfolge: In der Fixkosteneingabe wählst du unter „Welche Wallbox zuerst?“ Wallbox 1 oder Wallbox 2. Die andere Box bekommt den Netzstrom der Wallboxen zuerst, alle Werte je Box folgen der Wahl des Monats, und das Fixkosten-Detail nennt sie (#620).
- PV-Reihenfolge: Das CSV der Fixkosten hat dafür die Spalten `pv_reihenfolge` und `pv_wallbox_zuerst`. Fehlen sie oder sind die Zellen leer, gilt der Standard, ältere Dateien lassen sich weiter importieren (#621).
- PV-Reihenfolge: Die Jahresabrechnung nennt in der neuen „Anlage 1: Verteilung des PV-Stroms“, in welcher Reihenfolge ab Wohnung 1 die PV verteilt wurde, auch im Ausdruck, und bei einem Wechsel im Jahr je Reihenfolge mit den Monaten. Die übrigen Anlagen zählen dadurch ab 2, die Sonderkosten sind Anlage 9. Wechselt die Reihenfolge im Jahr oder fehlt nur in einzelnen Monaten der Zählerwert von Wallbox 2, weist die App die Vermieter:innen auf dem Bildschirm darauf hin (#622).

## Verbesserungen

- Jahresabrechnung: Die Einspeisevergütung an Wohnung 1 steht mit dem Häkchen „Einspeisevergütung an Wohnung 1 gutschreiben“ jetzt auch bei Vermietung in der Abrechnung und zählt in Ergebnis und Übertrag, wie schon im Dashboard. Vorher galt das nur bei Eigennutzung.
- Abrechnung: Der Hinweis bei Eigennutzung spricht wie die Auswahl von der „Nebenkostenabrechnung“.
- Fixkosteneingabe und Ablesung: „PV-Gutschrift Wohnung 1“ heißt jetzt „Einspeisevergütung an Wohnung 1 gutschreiben“.
- Fixkosteneingabe: Die Auswahl „Jährlich“ oder „Monatlich“ je Position beginnt jetzt groß.
- Ablesung erfassen und korrigieren: Jeder Schritt sagt, mit wie vielen Nachkommastellen du die Zählerstände eintragen sollst.
- „Wie wird gerechnet?“: Die Seite erklärt jetzt die Sonderkosten und, für Vermieter:innen, die Steuerübersicht (#578).
- Sonderkosten: Die Eingabemaske ist in „Rechnung“, „Nebenkostenabrechnung (Mieter:innen)“ und „Steuer (Vermieter:innen)“ gegliedert, „Objekt“ steht bei der Umlage, freiwillige Felder sind als „optional“ markiert. „Objekt“ heißt „Ganzes Haus“ statt „Haus“ und zeigt je Wohnung, ob sie vermietet ist oder selbst genutzt wird (#578).
- Wallbox: Nur noch die „Zuordnung der Wallbox-Kosten“ der Fixkosteneingabe entscheidet je Monat, wer zahlt, in Dashboard und Jahresabrechnung gleich, auch bei Vermietung. „Wallbox weiterberechnen“ in den Stammdaten entfällt, ohne Anteil zeigt die Abrechnung keinen Wallbox-Block (#567).
- Dashboard: Die Jahreskarte zeigt „Wallbox 1“ und „Wallbox 2“ getrennt, auch wenn Wohnung 1 beide trägt; ohne das Recht für Wohnung 2 steht dort ein gemeinsamer Block „Wallboxen“. Jeder Block zeigt auch den PV-Anteil. Fehlt dafür der Zählerwert von Wallbox 2, steht der Betrag als „Wallboxen“ oder „Nicht aufgeteilt“ mit Hinweis auf die Monate.
- Dashboard: Guthaben oder Nachzahlung steht in der Jahreskarte nur noch bei Vermietung. Der Reiter „Abschlag“ im Monatsverlauf zeigt den Saldo weiter für jede Wohnung.
- Ablesung: Ohne das Recht „Wallboxen“ fehlen der Zwischenzähler „Wallboxen“, die Kostenzeile „Wallboxen“, die Aufteilungskaskade und die Hinweise zu Wallbox-Mengen. Der eigene Anteil einer sichtbaren Wohnung bleibt als „Wallbox Wohnung N“ (#574).
- Stammdaten: Die Berechtigungen stehen in drei Gruppen (Dashboard, Beträge je Wohnung, Seiten) mit neuen Namen. Neu ist das Recht „Sonderkosten (Jahreskarte)“, höchstens für die eigene Wohnung und zu Beginn für alle außer Vermieter:innen aus. Gesetzte Häkchen bleiben (#590).
- Handy, Ablesung korrigieren: Die drei Schritt-Knöpfe stehen jetzt in einer Zeile statt in zweien (#602).
- Ablesung erfassen und Teilstand vervollständigen: Am Handy öffnet sich die Zifferntastatur mit Komma, und unter jedem Zählerfeld steht der letzte Stand („zuletzt: …“). Beim Erfassen steht vor den Feldern weniger: Der Abrechnungsmonat ist eine Zeile unter dem Ablesedatum mit „ändern“, und statt Fortschrittstext und Balken zeigt eine schmale Leiste die Schritte, etwa „Strom 0/5“ (#604).
- Ablesung und Fixkosteneingabe erfassen: Vom 1. bis 10. eines Monats ist der Vormonat vorbelegt, sonst der laufende Monat. Bei der Ablesung zählt dafür das Ablesedatum, und der Abrechnungsmonat liegt nie vor dem der letzten Ablesung (#604).
- Dashboard: „Neue Ablesung“ und „Neue Fixkosteneingabe“ stehen direkt unter der Überschrift. In der Monatsübersicht ist nur das laufende Jahr offen, die Jahreszeile steht jetzt über ihren Monaten und klappt frühere Jahre auf. Am Handy stehen Wärmepumpe, Wallboxen und PV-Anlage in einer Karte mit je einer Zeile, und die Ansicht der Monatsübersicht wählt man in einem Auswahlfeld (#604).
- Ablesungen: In der Liste ist nur das laufende Jahr offen, frühere Jahre lassen sich aufklappen. Der Zeitraum steht klein unter dem Ablesedatum, auch am Handy (#604).
- Ablesung, Detail: Die Rechenblöcke sind zugeklappt und zeigen ihr Ergebnis in der Überschrift, die Zählerstände bleiben offen (#604).
- Fixkosten: In der Eingabe ist jede Kostenposition eine Zeile mit Name und Betrag, Berechnungslogik, Typ und Wert erscheinen erst beim Klick, und „Speichern“ bleibt beim Scrollen sichtbar. In der Liste ist nur das laufende Jahr offen, im Detail steht die Berechnungslogik unter dem Namen der Position (#604).
- Sonderkosten: „Beschreibung / Aktionen“ klappt je Eintrag die Beschreibung und darunter „Korrigieren“ und „Löschen“ auf. Am Handy stehen die Filter Jahr, Art und Objekt in einer Zeile (#604).
- Stammdaten: Alle Abschnitte sind zugeklappt, und „Speichern“ bleibt beim Scrollen sichtbar. Vor dem Verschieben einer Kostenposition warnt die App, wenn im Formular etwas ungespeichert ist (#604).
- Handy: Die Karten haben links und rechts weniger Innenabstand, Menü und Umschalter für hell und dunkel sind größer zum Antippen (#604).
- Fixkosteneingabe: Statt des Häkchens „Wallboxen vollständig Wohnung 1“ wählst du je Monat die „Zuordnung der Wallbox-Kosten“: „Alle zu Wohnung 1“, „Je Wohnung eine“ oder „Keiner Wohnung“. Das CSV der Fixkosten hat dafür die Spalte `wallbox_zuordnung`, ältere Dateien lassen sich weiter importieren (#611).
- Wallbox-Zuordnung: Fixkosten-Detail, Ablesungs-Detail und Ablesungs-Assistent nennen statt des alten Häkchens die Zuordnung des Monats, nur mit dem Recht „Wallboxen“. Unter „Stromkosten“ heißen die Zeilen der Wohnungen „Haushalt Wohnung 1“ und „Haushalt Wohnung 2“ (#612).
- Dashboard: Karte und Monatsübersicht „Wallboxen“ zeigen nur noch Kosten, die keiner Wohnung zugeordnet sind, ohne solche Kosten fehlen sie. Sie stehen nicht mehr auf der Karte der selbst genutzten Wohnung. Wallbox 1 und 2 einzeln sieht nur, wer beide Wohnungen sehen darf (#613).
- Dashboard: Die Monatsübersicht einer Wohnung nennt unter „Verbrauchswerte“ den PV-Anteil ihrer Wallbox in kWh (#613).
- Steuerübersicht: Wallbox-Kosten, die keiner Wohnung zugeordnet sind, stehen aus Monaten mit mindestens einer vermieteten Wohnung mit ihrem Betrag unter „Nicht berücksichtigt“ (#615).
- Wallbox-Zuordnung „Je Wohnung eine“: Fehlt der Zählerwert von Wallbox 2, warnt die App die Vermieter:innen im Ablesungs-Detail und auf dem Bildschirm über der Jahresabrechnung mit den Monaten, nicht im Ausdruck. Mieter:innen und Gäste sehen diese Warnung nicht (#614).
- Ablesung erfassen und korrigieren: Die Warnung zum fehlenden Zählerwert von Wallbox 2 steht bei „Je Wohnung eine“ ab der zweiten Ablesung für Vermieter:innen schon unter dem Feld, sobald die Fixkosten des Monats erfasst sind, ohne das Speichern zu verhindern (#614).

## Fehlerkorrekturen

- CSV-Export: Zählerstände behalten alle Nachkommastellen. Vorher rundete der Export auf 2, ein erneuter Import änderte sie.
- „Wie wird gerechnet?“: Die Seite beschreibt jetzt, wie die Wallbox-Kosten und die PV auf Wallbox 1 und 2 verteilt werden. Der Hinweis, die Wallboxen hätten keine Zuordnung zu den Wohnungen, ist entfallen.
- Handy: Die Tabellen in Stammdaten, Fixkosten, Ablesung und Sonderkosten sind ohne seitliches Wischen ganz sichtbar. Vorher waren rechte Spalten abgeschnitten (#602).
- Handy, Ablesung: Die Auswahl „Andere Ablesung anzeigen“ zeigt Monat und Datum vollständig. Vorher war das Datum abgeschnitten (#602).
- Handy, Anmeldung: „Abbrechen“ und „Anmelden“ stehen in einer Zeile, und das Menü schließt sich, wenn sich der Dialog öffnet. Vorher brachen die Knöpfe um und das Menü blieb offen (#602).
- Handy, Monatsübersicht: „Jahr 2025“ bleibt in einer Zeile. Vorher stand die Jahreszahl in der nächsten (#602).
- Speichern: Ein Formular, dessen gespeicherte Werte inzwischen geändert wurden, speichert nichts mehr und sagt „Inzwischen geändert“, bei Fixkosteneingabe, Ablesung, Sonderkosten und Stammdaten. Vorher überschrieb es die neueren Werte, in den Stammdaten auch entzogene Berechtigungen (#625).
- Ablesung: „Inf“ und „NaN“ werden als Zählerstand abgelehnt. Vorher nahm die App sie an (#625).
- Dashboard: Wer nur Ablesungen erfassen darf, sieht den Knopf „Neue Ablesung“ ohne den Hinweis, es sei noch nichts freigegeben. Vorher stand beides da (#609).

## Wartung

- Ist Wohnung 1 vermietet und in Monaten die Einspeisevergütung an sie angekreuzt, ändern sich ihre Jahresabrechnungen, auch für alte Jahre: Die Gutschrift zählt jetzt in Ergebnis und Übertrag.
- Beim ersten Start entfernt die App die Datenbankspalte für „Wallbox weiterberechnen“. War das Häkchen aus und nur Wohnung 2 vermietet, setzt sie alle Fixkosteneingaben auf „Alle zu Wohnung 1“: Wohnung 1 trägt dann in allen erfassten Monaten beide Wallboxen, ihre Abrechnung und der Dashboard-Saldo von Wohnung 2 ändern sich. War es aus und Wohnung 1 vermietet, steht die Wallbox künftig auch für alte Monate in den Abrechnungen. Eine ältere Version öffnet die Datenbank zwar, kennt die Wallbox-Zuordnung aber nicht und kann dann anders rechnen, zurück führt nur die Sicherung, die die App vorher anlegt (#567).
- Beim ersten Start ergänzt die App die Datenbank (Schema 12) um die Steuerauswahl der Kostenpositionen, das Zahlungsdatum und die Steuerauswahl der Sonderkosten. Bestehende Daten erhalten die Vorgaben, vor der Änderung entsteht eine Sicherung. „Für die Steuer“ je Kostenposition in den Stammdaten ist mit einem Vorschlag vorbelegt und muss geprüft werden: die vier Abfallpositionen „Wie in der Abrechnung“, „Wartungskosten PV-Anlage“ und „Streaming-Dienste“ „Nicht abziehbar“, alle anderen „Nach Wohnfläche“. Alle vorhandenen Sonderkosten stehen danach bei „Für die Steuer“ auf „Nicht abziehbar“: In der Steuerübersicht zählen sie erst, wenn beim Eintrag „Ganzes Haus“ oder die Wohnung gewählt ist, bis dahin stehen sie unter „Nicht berücksichtigt“ (#593).
- Beim ersten Start ersetzt die App das Häkchen „Wallboxen vollständig Wohnung 1“ durch die Wallbox-Zuordnung (Schema 13), vorher entsteht eine Sicherung: gesetzt wird „Alle zu Wohnung 1“, nicht gesetzt „Je Wohnung eine“, die Beträge bleiben gleich. Bitte nach dem Update die Zuordnung der Monate prüfen (#611).
- Beim ersten Start ergänzt die App die Datenbank (Schema 14) um die PV-Reihenfolge der Fixkosteneingaben, vorher entsteht eine Sicherung. Alle vorhandenen Eingaben erhalten die bisherige Reihenfolge (Wallboxen, Wärmepumpe, Wohnung 2, in den Wallboxen zuerst Wallbox 1), kein Betrag ändert sich (#619).
