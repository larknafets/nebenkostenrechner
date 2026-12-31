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

- Mieterwechsel: je Wohnung mehrere Mietverhältnisse, jedes wird einzeln abgerechnet.
- Anmeldepflicht: Ohne Anmeldung ist nichts zu sehen, Mieter:innen sehen nur ihr laufendes Mietverhältnis.
- Dashboard: frühere und heutige Mietverhältnisse einer Wohnung einzeln oder zusammen ansehen.
- Abrechnung: Vorschlag für den neuen Nebenkostenabschlag.

## Vor dem Update

**Vor dem Update:** Die Datenbank wird auf Mietverhältnisse umgestellt, das lässt sich nicht rückgängig machen: Eine ältere Version zeigt Name, Zustellanschrift und Einzugsmonat vermieteter Wohnungen danach nicht mehr. Das Dashboard zeigt auch für vergangene Monate andere Werte: Es zählt nur noch, was in der Jahresabrechnung steht, bei Vermietung erst ab dem Einzugsmonat der Mieter:innen. Auch die Abrechnung eines Einzugsjahres ändert sich. Guthaben und Nachzahlung laufen je Mietverhältnis ab 0, Monate im Leerstand haben keinen Saldo. Neu braucht alles eine Anmeldung, auch das Ablesen. Ohne Kennwort kann sich jede Person, die die App erreicht, als diese Rolle anmelden, auch als Mieter:in, deren Daten sehen und Ablesungen erfassen: Wer das nicht will, setzt die Kennwörter vor dem Update. Ein Mieter-Kennwort schützt nichts, solange die Vermieter-Rolle ohne Kennwort ist, das alte Mieter-Kennwort wird nicht gelesen. Ohne eingetragenes Mietverhältnis sehen Mieter:innen keine Werte, also in den Stammdaten eintragen. Die Häkchen für Sonderkosten, Stammdaten, „Nicht angemeldet“ und „fremde Wohnung“ wirken nicht mehr. Die Einmalzahlung ihrer Wohnung sehen Mieter:innen jetzt immer, auch wenn das Häkchen dafür abgewählt war. Ebenso sehen sie ihre Wohnung jetzt immer, auch wenn „Wohnung anzeigen“ abgewählt war. (#653, #656, #670, #671, #672, #673, #674, #679, #680)

## Neue Funktionen

- Abrechnung: Für vermietete Wohnungen schlägt die Seite aus dem letzten abgeschlossenen Jahr den neuen Nebenkostenabschlag vor, auch bei Einzug im Lauf des Jahres, und nennt den Monat, ab dem er gilt, bei Guthaben entsprechend später. Nur am Bildschirm, gespeichert oder geändert wird nichts. Die Überschrift nennt die Mieter:innen, für die der Betrag gilt. (#651)
- Stammdaten: Je Wohnung lassen sich mehrere Mietverhältnisse mit Name, Zustellanschrift, Einzugs- und Auszugsmonat anlegen, ändern und löschen. Name und Anschrift einer vermieteten Wohnung stehen dort, nach dem Anlegen erinnert die Seite an das Kennwort der Mieter:innen. Bevor „Speichern“ eine Eingabe bei den Mietverhältnissen verwirft, fragt die Seite nach. (#655)
- Abrechnung: Jedes Mietverhältnis eines Jahres wird einzeln gewählt und abgerechnet, mit eigenem Namen, Zeitraum und Übertrag, auch nach dem Auszug und wenn die Wohnung heute auf „Eigennutzung“ steht. (#657)
- Fixkosten: Ob es Nebenkostenabschlag, Miete und Einmalzahlung gibt, entscheiden je Monat die Mietverhältnisse, auch bei heutiger Eigennutzung, im Leerstand fehlen die Felder. Vorbelegt wird nur aus demselben Mietverhältnis. Im CSV folgt die Einmalzahlung derselben Regel. Nach dem Speichern eines Mietverhältnisses nennt die Seite die Monate mit schon gespeicherten Beträgen, die ihm neu zufallen, geändert wird daran nichts. (#658)
- Steuerübersicht: Die Hinweise richten sich nach den Mietverhältnissen, Leerstand gilt nicht mehr als fehlende Miete. Miete oder Abschlag außerhalb eines Mietverhältnisses wird eigens genannt. (#659)
- Angemeldete Mieter:innen sehen auf dem Dashboard und bei den Fixkosten nichts aus Monaten vor dem Einzug ihres laufenden Mietverhältnisses, weder von der eigenen Wohnung noch vom ganzen Haus. Ist der Auszug schon eingetragen, sehen sie von der eigenen Wohnung auch nichts aus Monaten danach. Salden und Jahressummen beginnen für sie mit diesem Monat. (#660)
- Auch bei den Ablesungen sehen angemeldete Mieter:innen nichts von vor dem Einzug. Erfassen lässt sich weiter jeder Monat: Das Formular zeigt die vorigen Zählerstände, eine offene Übergabeablesung lässt sich fertig ausfüllen, danach bestätigt die Liste das Speichern. (#661)
- Mieterwechsel: Je Wohnung stehen die Mietverhältnisse in den Stammdaten. Abrechnung, Fixkosten, Steuerübersicht und die Salden richten sich nach ihnen, und neu Eingezogene sehen keine Werte von vor ihrem Mietverhältnis. Gespeicherte Beträge bleiben unverändert. (#655, #656, #657, #658, #659, #660, #661)
- Kopfzeile: Wer angemeldet ist, sieht neben „Nebenkostenrechner“ die Rolle, am Telefon darunter. (#665)
- Anmeldepflicht: Man ist entweder ausgeloggt und sieht nur „Anmelden“, oder mit einer Rolle angemeldet und sieht nur, was die Rolle darf. Mieter:innen sehen ihre eigene Wohnung im laufenden Mietverhältnis, was sie davon sehen und tun dürfen, stellen die Vermieter:innen mit einem Häkchen je Recht ein. Ohne Kennwort genügt zum Anmelden ein Klick, gerechnet wird nichts anders. (#669, #670, #671, #672, #673, #674, #679, #680)
- Anmeldung: Jede Rolle steht zur Wahl. Ohne Kennwort genügt der Knopf „Anmelden“, ein Kennwortfeld gibt es dann nicht, und die Sperre nach Fehlversuchen gilt dafür nicht. Ein Mieter-Kennwort wirkt auch ohne Vermieter-Kennwort, schützt aber nichts, solange die Vermieter-Rolle ohne Kennwort ist. Konnte die App die Kennwörter nicht vom Supervisor lesen, gibt es bis zum Neustart keine Anmeldung ohne Kennwort, mit gesetztem altem Mieter-Kennwort keine für Mieter:innen. Nach dem Anlegen eines Mietverhältnisses warnt die Seite, wenn die Mieter-Rolle kein Kennwort hat. (#670)
- Anmeldung: Ohne Anmeldung sieht und ändert niemand mehr etwas, auch wenn kein Kennwort gesetzt ist. Das Dashboard zeigt dann nur den Knopf „Anmelden“, jede andere Seite und jedes Formular führt zur Anmeldung, auch „Neue Ablesung“ und „Wie wird gerechnet?“. (#671)
- Sonderkosten und Stammdaten: Beide Seiten sehen und ändern nur noch die Vermieter:innen. Die Berechtigungen „Sonderkosten ansehen“, „Sonderkosten erfassen“ und „Stammdaten ansehen“ entfallen, gesetzte Häkchen wirken nicht mehr. (#672)
- Berechtigungen: Sie gelten nur noch für angemeldete Mieter:innen und stehen als kurze Liste nach „Eigene Wohnung“, „Ganzes Haus“ und „Ablesungen und Fixkosten“ da, jeder Name sagt, was man darf, zum Beispiel „Miete sehen“, auch am Telefon ohne seitliches Schieben. Die Spalten „Nicht angemeldet“ und „fremde Wohnung“ entfallen, von der anderen Wohnung sehen Mieter:innen nichts mehr. (#673)
- Mieter:innen sehen nur das laufende Mietverhältnis ihrer Wohnung. Läuft keines, auch wenn nie eines eingetragen war, sehen sie keine Werte, Ablesungen erfassen geht weiter. Wo auf dem Dashboard keine Karte steht, fehlen auch der Hinweis auf fehlende Fixkosten und die Zeitleiste. (#674)
- Berechtigungen: Das Recht „Einmalzahlung“ entfällt. Mieter:innen sehen die Einmalzahlung ihrer Wohnung jetzt immer, auf dem Dashboard und bei den Fixkosten, auch wenn das Häkchen dafür abgewählt war. (#679)
- Berechtigungen: Das Recht „Wohnung anzeigen“ entfällt, die Hilfe der Seite ist kürzer. Mieter:innen mit laufendem Mietverhältnis sehen ihre Wohnung immer. Ohne eines steht auf dem Dashboard „Für deine Wohnung ist kein laufendes Mietverhältnis eingetragen.“ (#680)
- Dashboard: Vermieter:innen wählen auf der Jahreskarte je Wohnung „Mieter:in im gewählten Monat“ (wie bisher, bei Eigennutzung „Eigennutzung, bis zum gewählten Monat“) oder ein Mietverhältnis, auch ein beendetes, und sehen es außerhalb des gezeigten Zeitraums mit seinem letzten Jahr. Die andere Wohnung und die Monatsübersicht bleiben, gespeichert wird die Wahl nicht. (#676)
- Dashboard: In der Auswahl auf der Jahreskarte zählt „Alle Monate zusammen“ jeden Monat des Jahres, Guthaben oder Nachzahlung nur die Mietverhältnisse. (#677)
- Dashboard: In der Monatsübersicht einer Wohnung sehen Vermieter:innen Trennzeilen mit Namen für Einzug, Auszug und Mieterwechsel. (#678)
- Dashboard: Vermieter:innen sehen frühere und heutige Mietverhältnisse nebeneinander: je Wohnung wählen sie auf der Jahreskarte „Alle Monate zusammen“ oder ein Mietverhältnis, und die Monatsübersicht kennzeichnet Einzug, Auszug und Mieterwechsel. Ohne Wahl bleiben die Karten wie bisher, für Mieter:innen ändert sich nichts. (#676, #677, #678)

## Verbesserungen

- Wie wird gerechnet?: Die Seite erklärt jetzt Guthaben und Nachzahlung. Überschrift und Menüpunkt heißen gleich, der Rechenweg der Sonderkosten steht in Worten statt in Kürzeln aus dem Code, und die Erklärung zur Rundung nennt, wo die Summe auf den Cent stimmt. Berechnet wird nichts anders.
- Die Erklärungen hinter den Fragezeichen sind kürzer und klarer, etwa zur Zuordnung der Wallbox-Kosten und zu den Hinweisen der Steuerübersicht.
- Aufklappbare Blöcke sind auf allen Seiten gleich und besser erkennbar: ein Pfeil im Kreis links, ein offener Block hat eine Linie an der Seite. Bei den Sonderkosten steht die Gesamtsumme schon beim zugeklappten Block „Summen“. (#649)
- Ein Klick auf „Nebenkostenrechner“ führt von jeder Seite zum Dashboard. (#649)
- Dashboard: „Monatsübersicht“ ist eine Überschrift wie „Jahressummen“, die Pfeile zum Wechsel des Jahres stehen mittig daneben. (#649)
- Stammdaten: Die Erklärung zum Wohnungsstatus steht direkt am Feld, „Speichern“ steht am Ende der Seite. (#649)
- Dashboard: Summen, Guthaben und Nachzahlung zählen dieselben Posten wie die Jahresabrechnung, bei Vermietung wie diese erst ab dem Einzugsmonat. Den nicht vereinbarten Betrag nennt die Jahreskarte nur den Vermieter:innen. (#653)
- Stammdaten: Die Abschnitte stehen in neuer Reihenfolge: Wohnungen, Vermieter:innen und Objekt, Mietverhältnisse, Heizung und Warmwasser, Kosten und Abrechnung, Berechtigungen. (#647)
- Stammdaten: Der Abschnitt „Jahresabrechnung“ heißt jetzt „Kosten und Abrechnung“, seine Einstellungen gelten auch für das Dashboard.
- Navigation: Wer angemeldet ist, sieht nur noch „Abmelden“, auch als Mieter:in. Als Vermieter:in weiterarbeiten heißt erst abmelden, dann neu anmelden, auch auf der Seite ohne Berechtigung. (#647)
- Abrechnung: Ein Wechsel von Art, Jahr, Wohnung oder Mietverhältnis zeigt die Seite sofort neu an. „Anzeigen“ braucht es nur noch für den abweichenden Zeitraum. (#647)
- Stammdaten: Die Reihenfolge der Kostenpositionen änderst du mit Pfeilen in der Tabelle unter „Kosten und Abrechnung“, der eigene Abschnitt entfällt. Gespeichert wird sie mit „Speichern“ statt bei jedem Klick. (#663)

## Fehlerkorrekturen

- Jahresabrechnung: Im Einzugsjahr zählten auch die Monate vor dem Einzug mit. Sie beginnt jetzt im Einzugsmonat. (#653)
- Dashboard: Einträge mit einem Monat vor der ersten Ablesung zählten in Kosten und Saldo mit, in der Jahresabrechnung nicht. Sie zählen dort jetzt nicht mehr mit. (#653)
- Anmelden und Abmelden: Eine präparierte Adresse konnte danach auf eine fremde Seite weiterleiten. Jetzt geht es nur noch auf Seiten der App. (#670)
- Abmelden: „Zurück“ im Browser konnte danach noch Seiten mit Daten zeigen. Der Browser speichert Seiten nach der Anmeldung jetzt nicht mehr. (#666)
- Meldungen im Protokoll und beim Import der Fixkosten sind jetzt durchgehend mit Umlauten geschrieben.
- Ablesung, Fixkosteneingabe und Sonderkosten: „Löschen“ auf einer alten Seite konnte einen inzwischen geänderten oder neu angelegten Eintrag entfernen. Die App lehnt das jetzt ab und bittet, die Seite neu zu laden. (#685)

## Wartung

- Anmeldepflicht: Vor dem Update `VERMIETER_PASSWORD`, `MIETER_WOHNUNG1_PASSWORD` und `MIETER_WOHNUNG2_PASSWORD` (Add-on: `vermieter_password`, `mieter_wohnung1_password`, `mieter_wohnung2_password`) prüfen. Ein leeres Kennwort heißt: Diese Rolle meldet sich mit einem Klick an. Gespeicherte Häkchen entfallener Rechte bleiben in der Datenbank und werden nicht gelesen. (#670, #671, #672, #673, #679, #680)
- Werte vergangener Jahre ändern sich rückwirkend: auf dem Dashboard alle Positionen ohne „In der Abrechnung“ und nicht weiterberechneter Strom, auf Dashboard und Abrechnung die Monate vor dem Einzug. (#653)
- Beim Update werden Name, Zustellanschrift und Einzugsmonat jeder vermieteten Wohnung zu ihrem laufenden Mietverhältnis, ohne Einzugsmonat beginnt es mit der Erfassung. Eine ältere Version zeigt diese Angaben danach nicht mehr. (#655)
- Guthaben und Nachzahlung vergangener Monate ändern sich, wo Mietverhältnisse eingetragen sind: Jedes beginnt bei 0, Leerstandsmonate haben keinen Saldo. Die Jahreskarte zählt nur die Monate des Mietverhältnisses zum gewählten Monat. (#656)
