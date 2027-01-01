# Changelog

## v0.30.1 - 2027-01-01

### Verbesserungen
- Der Vorschlag Nebenkostenabschlag erscheint schon am 31.12., wenn der Dezember erfasst ist, und erinnert an die Fixkosten für Januar, solange sie fehlen (#698)
- Eine Ablesung lässt sich auf jeder Seite speichern, nicht erst auf der letzten (#698)

### Fehlerkorrekturen
- Die Detailansicht der Fixkosten zeigt die Spalte „Miete“ nur noch denen, die die Miete einer der gezeigten Wohnungen sehen dürfen (#698)
- Beim Einzug im Monat der ersten Ablesung verlangt die Abrechnung jetzt die Fixkosteneingabe für diesen Monat. Bisher fiel der Monat ohne Eingabe stillschweigend weg (#698)
- Im ersten Erfassungsjahr nennt die Abrechnung richtig, ab welchem Monat Fixkosten und Vorauszahlungen zählen (#698)
- Auch nach dem ersten, angebrochenen Erfassungsjahr gibt es einen Vorschlag Nebenkostenabschlag: Der Monat der ersten Ablesung zählt, und ein September steht für den fehlenden August ein (#698)
- Die Badges (etwa „unvollständig“) sind überall gleich groß und sitzen mittig zum Text (#698)
- Zahlen in deutscher Schreibweise werden richtig gelesen: Bisher wurde in der Ablesung aus `20.678,984` still 20,678984 und bei den Sonderkosten aus `12.50` der Betrag 1.250 €. War ein Punkt vermutlich als Tausenderpunkt gemeint, fragt die Ablesung nach (#698)

### Wartung
- Beginnt ein Mietverhältnis im Monat der ersten Ablesung und fehlt dafür die Fixkosteneingabe, lässt sich das Jahr erst nach dem Nachtragen abrechnen (#698)
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.30.0...v0.30.1](https://github.com/larknafets/nebenkostenrechner/compare/v0.30.0...v0.30.1)

## v0.30.0 - 2026-12-31

### Die größten Neuerungen

- Mieterwechsel: je Wohnung mehrere Mietverhältnisse, jedes wird einzeln abgerechnet.
- Anmeldepflicht: Ohne Anmeldung ist nichts zu sehen, Mieter:innen sehen nur ihr laufendes Mietverhältnis.
- Dashboard: frühere und heutige Mietverhältnisse einer Wohnung einzeln oder zusammen ansehen.
- Abrechnung: Vorschlag für den neuen Nebenkostenabschlag.

> **Vor dem Update:** Die Datenbank wird auf Mietverhältnisse umgestellt, ein Zurück zur alten Version ist nicht möglich. Dashboard und Jahresabrechnung zeigen auch für vergangene Monate andere Werte und Salden. Alles braucht jetzt eine Anmeldung: Eine Rolle ohne Kennwort kann jede Person, die die App erreicht, mit einem Klick benutzen.

### Neue Funktionen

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

### Verbesserungen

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

### Fehlerkorrekturen

- Jahresabrechnung: Im Einzugsjahr zählten auch die Monate vor dem Einzug mit. Sie beginnt jetzt im Einzugsmonat. (#653)
- Dashboard: Einträge mit einem Monat vor der ersten Ablesung zählten in Kosten und Saldo mit, in der Jahresabrechnung nicht. Sie zählen dort jetzt nicht mehr mit. (#653)
- Anmelden und Abmelden: Eine präparierte Adresse konnte danach auf eine fremde Seite weiterleiten. Jetzt geht es nur noch auf Seiten der App. (#670)
- Abmelden: „Zurück“ im Browser konnte danach noch Seiten mit Daten zeigen. Der Browser speichert Seiten nach der Anmeldung jetzt nicht mehr. (#666)
- Meldungen im Protokoll und beim Import der Fixkosten sind jetzt durchgehend mit Umlauten geschrieben.
- Ablesung, Fixkosteneingabe und Sonderkosten: „Löschen“ auf einer alten Seite konnte einen inzwischen geänderten oder neu angelegten Eintrag entfernen. Die App lehnt das jetzt ab und bittet, die Seite neu zu laden. (#685)

### Wartung

- Anmeldepflicht: Vor dem Update `VERMIETER_PASSWORD`, `MIETER_WOHNUNG1_PASSWORD` und `MIETER_WOHNUNG2_PASSWORD` (Add-on: `vermieter_password`, `mieter_wohnung1_password`, `mieter_wohnung2_password`) prüfen. Ein leeres Kennwort heißt: Diese Rolle meldet sich mit einem Klick an. Gespeicherte Häkchen entfallener Rechte bleiben in der Datenbank und werden nicht gelesen. (#670, #671, #672, #673, #679, #680)
- Werte vergangener Jahre ändern sich rückwirkend: auf dem Dashboard alle Positionen ohne „In der Abrechnung“ und nicht weiterberechneter Strom, auf Dashboard und Abrechnung die Monate vor dem Einzug. (#653)
- Beim Update werden Name, Zustellanschrift und Einzugsmonat jeder vermieteten Wohnung zu ihrem laufenden Mietverhältnis, ohne Einzugsmonat beginnt es mit der Erfassung. Eine ältere Version zeigt diese Angaben danach nicht mehr. (#655)
- Guthaben und Nachzahlung vergangener Monate ändern sich, wo Mietverhältnisse eingetragen sind: Jedes beginnt bei 0, Leerstandsmonate haben keinen Saldo. Die Jahreskarte zählt nur die Monate des Mietverhältnisses zum gewählten Monat. (#656)
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.29.0...v0.30.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.29.0...v0.30.0)

## v0.29.0 - 2026-12-29

### Die größten Neuerungen

- **Hilfe zum Antippen:** Fragezeichen erklären Auswahlen und Zahlen direkt an Ort und Stelle
- **„Wie wird gerechnet?“** neu geschrieben für Mieter:innen

### Neue Funktionen

- Sonderkosten: Das neue Häkchen „Schon in den Fixkosten enthalten“ macht aus einem Eintrag einen reinen Beleg, etwa bei der Rechnung einer Wartung, die schon als Kostenposition auf die Monate verteilt ist. Er bleibt in der Liste und in den Summen der Seite Sonderkosten, zählt aber nicht in Abrechnung, Monatsübersicht, Jahreskarte und Steuerübersicht. Die CSV hat dafür am Ende die Spalte `in_fixkosten` (#630).
- Hilfe: Ein Fragezeichen an Auswahlen, Häkchen und berechneten Zahlen klappt beim Antippen eine kurze Erklärung auf, was sie bewirken oder wie die Zahl zustande kommt, in Fixkosteneingabe, Stammdaten, Sonderkosten, Dashboard, Ablesung und Abrechnung. Die langen Erklärtexte unter den Feldern stehen jetzt dahinter. Berechnet wird nichts anders, im Ausdruck erscheint keine Hilfe (#634, #635, #636, #637, #638).

### Verbesserungen

- Abrechnung: Die Anlage „Sonderkosten“ steht jetzt vor den „Zählerständen“, das spart im Druck meist eine Seite. Mit Sonderkosten sind sie Anlage 8 und die Zählerstände Anlage 9.
- Abrechnung: Der Satz „Rundungsdifferenzen von wenigen Cent sind möglich.“ steht nicht mehr darauf. Bei Eigennutzung entfällt damit der Abschnitt „Hinweise“.
- Fixkosten und Stammdaten: Kostenpositionen ohne das Häkchen „In der Abrechnung“ stehen jetzt in einem eigenen Block „Nicht im Mietvertrag vereinbart“ unter den übrigen, in der Fixkosteneingabe, in der Fixkosten-Ansicht und in den Stammdaten. Sortiert wird je Block. Berechnet wird nichts anders (#641).
- Wie wird gerechnet?: Die Seite richtet sich jetzt an Mieter:innen, mit kurzen Erklärungen, Beispielen und den Formeln eingeklappt unter „Rechenweg“. Die Regeln der Steuerübersicht stehen hinter den Fragezeichen der Steuerübersicht, die Warnungen zu Zählerständen bei der Ablesungs-Erfassung. Berechnet wird nichts anders (#633).

### Fehlerkorrekturen

- Stammdaten: Die Erklärung zu den Berechtigungen stimmt jetzt. Sie sagt, dass die Seite Sonderkosten Mieter:innen mit dem Recht für die andere Wohnung auch deren Einträge zeigt, dass einen Teilstand vervollständigt, wer Ablesungen erfassen darf, und dass nur Vermieter:innen Sonderkosten korrigieren und löschen. Bisher waren die ersten beiden Punkte falsch beschrieben und der dritte fehlte (#639).

### Wartung

- Beim ersten Start ergänzt die App die Datenbank (Schema 15) um das Häkchen „Schon in den Fixkosten enthalten“ der Sonderkosten. Vorhandene Einträge sind nicht angehakt, kein Betrag ändert sich, vor der Änderung entsteht eine Sicherung (#630).
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.28.0...v0.29.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.28.0...v0.29.0)

## v0.28.0 - 2026-12-28

### Die größten Neuerungen

- **Steuerübersicht** für Vermieter:innen: Arbeitshilfe zum Abtippen der Anlage V, als PDF druckbar
- **Wallbox-Kosten** je Monat zuordnen
- **PV-Verteilung** je Monat selbst festlegen
- **Am Handy** aufgeräumter, Zählerstände mit Zifferntastatur

> **Vor dem Update:** Beim ersten Start baut die App die Datenbank um, ein Zurück zur alten Version geht nur über die Sicherung, und je nach Vermietung ändern sich Beträge erfasster Monate (siehe Wartung).

### Neue Funktionen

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

### Verbesserungen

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

### Fehlerkorrekturen

- CSV-Export: Zählerstände behalten alle Nachkommastellen. Vorher rundete der Export auf 2, ein erneuter Import änderte sie.
- „Wie wird gerechnet?“: Die Seite beschreibt jetzt, wie die Wallbox-Kosten und die PV auf Wallbox 1 und 2 verteilt werden. Der Hinweis, die Wallboxen hätten keine Zuordnung zu den Wohnungen, ist entfallen.
- Handy: Die Tabellen in Stammdaten, Fixkosten, Ablesung und Sonderkosten sind ohne seitliches Wischen ganz sichtbar. Vorher waren rechte Spalten abgeschnitten (#602).
- Handy, Ablesung: Die Auswahl „Andere Ablesung anzeigen“ zeigt Monat und Datum vollständig. Vorher war das Datum abgeschnitten (#602).
- Handy, Anmeldung: „Abbrechen“ und „Anmelden“ stehen in einer Zeile, und das Menü schließt sich, wenn sich der Dialog öffnet. Vorher brachen die Knöpfe um und das Menü blieb offen (#602).
- Handy, Monatsübersicht: „Jahr 2025“ bleibt in einer Zeile. Vorher stand die Jahreszahl in der nächsten (#602).
- Speichern: Ein Formular, dessen gespeicherte Werte inzwischen geändert wurden, speichert nichts mehr und sagt „Inzwischen geändert“, bei Fixkosteneingabe, Ablesung, Sonderkosten und Stammdaten. Vorher überschrieb es die neueren Werte, in den Stammdaten auch entzogene Berechtigungen (#625).
- Ablesung: „Inf“ und „NaN“ werden als Zählerstand abgelehnt. Vorher nahm die App sie an (#625).
- Dashboard: Wer nur Ablesungen erfassen darf, sieht den Knopf „Neue Ablesung“ ohne den Hinweis, es sei noch nichts freigegeben. Vorher stand beides da (#609).

### Wartung

- Ist Wohnung 1 vermietet und in Monaten die Einspeisevergütung an sie angekreuzt, ändern sich ihre Jahresabrechnungen, auch für alte Jahre: Die Gutschrift zählt jetzt in Ergebnis und Übertrag.
- Beim ersten Start entfernt die App die Datenbankspalte für „Wallbox weiterberechnen“. War das Häkchen aus und nur Wohnung 2 vermietet, setzt sie alle Fixkosteneingaben auf „Alle zu Wohnung 1“: Wohnung 1 trägt dann in allen erfassten Monaten beide Wallboxen, ihre Abrechnung und der Dashboard-Saldo von Wohnung 2 ändern sich. War es aus und Wohnung 1 vermietet, steht die Wallbox künftig auch für alte Monate in den Abrechnungen. Eine ältere Version öffnet die Datenbank zwar, kennt die Wallbox-Zuordnung aber nicht und kann dann anders rechnen, zurück führt nur die Sicherung, die die App vorher anlegt (#567).
- Beim ersten Start ergänzt die App die Datenbank (Schema 12) um die Steuerauswahl der Kostenpositionen, das Zahlungsdatum und die Steuerauswahl der Sonderkosten. Bestehende Daten erhalten die Vorgaben, vor der Änderung entsteht eine Sicherung. „Für die Steuer“ je Kostenposition in den Stammdaten ist mit einem Vorschlag vorbelegt und muss geprüft werden: die vier Abfallpositionen „Wie in der Abrechnung“, „Wartungskosten PV-Anlage“ und „Streaming-Dienste“ „Nicht abziehbar“, alle anderen „Nach Wohnfläche“. Alle vorhandenen Sonderkosten stehen danach bei „Für die Steuer“ auf „Nicht abziehbar“: In der Steuerübersicht zählen sie erst, wenn beim Eintrag „Ganzes Haus“ oder die Wohnung gewählt ist, bis dahin stehen sie unter „Nicht berücksichtigt“ (#593).
- Beim ersten Start ersetzt die App das Häkchen „Wallboxen vollständig Wohnung 1“ durch die Wallbox-Zuordnung (Schema 13), vorher entsteht eine Sicherung: gesetzt wird „Alle zu Wohnung 1“, nicht gesetzt „Je Wohnung eine“, die Beträge bleiben gleich. Bitte nach dem Update die Zuordnung der Monate prüfen (#611).
- Beim ersten Start ergänzt die App die Datenbank (Schema 14) um die PV-Reihenfolge der Fixkosteneingaben, vorher entsteht eine Sicherung. Alle vorhandenen Eingaben erhalten die bisherige Reihenfolge (Wallboxen, Wärmepumpe, Wohnung 2, in den Wallboxen zuerst Wallbox 1), kein Betrag ändert sich (#619).
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung
- Aktualisierung der Abhängigkeiten

Alle Änderungen im Vergleich: [v0.27.0...v0.28.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.27.0...v0.28.0)

## v0.27.0 - 2026-12-25

> **Vor dem Update:** Das Ergebnis oben auf der Abrechnung enthält jetzt den Übertrag Vorjahre, bei jeder Abrechnung mit Übertrag ändert sich die angezeigte Zahl.

### Neue Funktionen

- Mieter:innen melden sich jetzt je Wohnung an („Mieter:in Wohnung 1“, „Mieter:in Wohnung 2“, je mit eigenem Kennwort), das Haus-Login entfällt. Die Berechtigungen unterscheiden bei Wohnung 1 und Wohnung 2 zwischen eigener und fremder Wohnung, Daten einer Wohnung zeigen und ändern Mieter:innen nur mit dem Recht für diese Wohnung, auf den Seiten Dashboard, Fixkosten, Ablesungen und Sonderkosten (#546 bis #553). Neue Namen: `MIETER_WOHNUNG1_PASSWORD` und `MIETER_WOHNUNG2_PASSWORD` (Home Assistant: `mieter_wohnung1_password`, `mieter_wohnung2_password`) ersetzen `MIETER_PASSWORD`. Bitte die Matrix in den Stammdaten prüfen und „fremde Wohnung“ bei Bedarf ausschalten. Bestehende Mieter:innen können sich nicht mehr anmelden, bis die neuen Kennwörter gesetzt sind. Ein Kennwortwechsel meldet nur diese Wohnung ab, die Cookies gelten 30 Tage ohne Widerruf. Empfohlen ist ein eigenes Kennwort je Rolle (#530).
- Der Versionspunkt im Seitenfuß zeigt jetzt den Stand der Version: rot und pulsierend bei einem verfügbaren Update (ohne Bewegung bei eingeschalteter Option „Bewegung reduzieren“), grün wenn die Version aktuell ist, kein Punkt wenn der Stand unbekannt ist (#501, #502).
- Demo: Im Anmeldeformular gibt es jetzt den Button „Demo“. Er öffnet ohne Kennwort die Rolle aus dem Auswahlfeld („Vermieter:in“, „Mieter:in Wohnung 1“ oder „Mieter:in Wohnung 2“) auf den Demodaten, das Auswahlfeld hat keine eigenen Demo-Einträge mehr. Nur die Demo als Vermieter:in setzt die Demodaten zurück. Ein Browser hat immer genau eine Rolle, jede neue Anmeldung ersetzt die bisherige (#548).
- Berechtigungen: Die Matrix unterscheidet jetzt bei „Wohnung 1“ und „Wohnung 2“, ob eine angemeldete Mieter:in ihre eigene oder eine fremde Wohnung betrachtet. Die Tabelle in den Stammdaten hat die Spalten „Nicht angemeldet“ und „Angemeldet“ (eigene Wohnung, fremde Wohnung), „Miete“ und „Einmalzahlung“ sehen Mieter:innen höchstens für die eigene Wohnung, bei den übrigen Rechten gilt ein Häkchen für alle Angemeldeten. Das Dashboard zeigt Karten, Verläufe und den Miete-Block je Beziehung zur Wohnung. Vorhandene Häkchen der Mieter:innen gehen einmalig in „Angemeldet“ über, bei den Wohnungen mit demselben Wert in „eigene“ und „fremde Wohnung“, bei der Miete nur in „eigene Wohnung“. Bitte die Matrix prüfen und „fremde Wohnung“ bei Bedarf ausschalten. Auch ein gespeichertes „Nein“ bleibt: Wer die Stammdaten schon einmal gespeichert hat und den Mieter:innen die eigene Miete zeigen will, hakt „Miete“ selbst an. Ein gespeichertes Häkchen „Wohnung N aus“ bei Mieter:innen geht dabei in „eigene Wohnung“ über, die Mieter:in sieht ihre eigene Wohnung dann nicht, bis du es änderst. Ohne gespeicherte Werte gilt neu: Mieter:innen sehen ihre eigene Wohnung samt Miete und Einmalzahlung, eine fremde nicht (#530, #549).
- Einmalzahlung: Ein Saldo aus einem Vorjahr lässt sich mit einer einmaligen Ein- oder Auszahlung ausgleichen. Sie wird je vermieteter Wohnung an der Fixkosteneingabe erfasst, steht im Monatsverlauf der Abrechnung und im CSV, zählt im Saldo der Abrechnung und des Dashboards und ist für Mieter:innen und Gäste nur mit dem neuen Recht „Einmalzahlung“ sichtbar. Das Ergebnis oben auf der Abrechnung ist jetzt der Endsaldo inklusive Übertrag Vorjahre. Nichts ändert sich am Abschlag und an der Miete (#557, #558, #559, #560, #561).
- Fixkosteneingabe: Je vermieteter Wohnung gibt es ein optionales Feld „Einmalzahlung“ (positiv eine Einzahlung der Mieter:in, negativ eine Auszahlung, leer oder 0 löscht den Wert). Bei Eigennutzung gibt es das Feld nicht, ein früher gespeicherter Wert bleibt erhalten. Wie der Betrag in der Abrechnung wirkt, steht in der Zeile zur Abrechnung (#557).
- Abrechnung: Die Einmalzahlung zählt im Saldo wie ein Abschlag (positiv erhöht, negativ senkt) und steht im Monatsverlauf in einer eigenen Spalte „Einmalzahlung“, die nur erscheint, wenn es eine gibt. Das Ergebnis oben (Guthaben, Nachzahlung, Ausgeglichen) ist jetzt der Endsaldo der Tabelle inklusive Übertrag Vorjahre, die Zeile „davon Jahressaldo“ entfällt und die Saldoberechnung zeigt Einmalzahlungen und Übertrag als Posten. Das Ergebnis ändert sich dadurch bei einem Übertrag: frühere bezahlte Abrechnungen bitte als Einmalzahlung erfassen, ein Hinweis neben dem Übertrag nennt den Startmonat. Ist der Übertrag nicht berechenbar, steht oben „nicht berechenbar“ mit dem Grund, ohne Zahlungsaufforderung (#558).
- Fixkosten-CSV: Export und Import enthalten die Einmalzahlung in zwei neuen Spalten am Ende (`einmalzahlung_1`, `einmalzahlung_2`). Eine ältere Datei ohne die Spalten lässt sich weiter importieren, eine leere Zelle oder 0 löscht einen gespeicherten Wert, bei Eigennutzung bleibt die Zelle im Export leer. Der Import lehnt einen Betrag für eine eigengenutzte Wohnung ab: Die Stammdaten müssen dann zuerst wiederhergestellt werden (#560).
- Berechtigungen: Neues Recht „Einmalzahlung“ in der Matrix der Stammdaten, für „Nicht angemeldet“ (vorbelegt aus) und die eigene Wohnung der Mieter:innen (vorbelegt an), für eine fremde Wohnung gibt es das Recht nicht. Die Detailseite der Fixkosten zeigt die Einmalzahlung einer vermieteten Wohnung Mieter:innen und Gästen nur mit diesem Recht und dem Recht für die Wohnung, die Vermieter:in sieht sie immer (#561).
- Dashboard: Der Saldo einer Wohnung zählt die Einmalzahlung der Monate wie einen Abschlag (positiv erhöht, negativ senkt), bei Eigennutzung zählt ein gespeicherter Wert nicht. Das Dashboard kennt weiterhin keinen Übertrag Vorjahre, der Saldo beginnt mit der ersten Fixkosteneingabe. In der Ansicht „Abschlag“ steht sie unter dem Monat als eigener Balken mit Betrag, sichtbar mit dem Recht „Einmalzahlung“ (#559).

### Verbesserungen

- Abrechnung: „Anzeigen“ und „Drucken“ sind jetzt blau wie die übrigen Hauptbuttons.
- In der Fixkosteneingabe steht die Einspeisung jetzt direkt nach dem Strompreis: im Formular, auf der Detailseite und im Fixkosten-CSV-Export (Strompreis, Einspeisung, Frischwasser, Abwasser). Ältere CSV-Dateien mit der alten Spaltenreihenfolge lassen sich weiter importieren (#505, #507).

### Fehlerkorrekturen

- Formulare: Ein Klick auf eine Beschriftung springt jetzt in ihr Feld, und Vorleseprogramme nennen beim Feld die Beschriftung. Vorher waren beide auf den meisten Seiten nicht verbunden (#529).
- Abrechnung: Die Saldoberechnung nennt die Zeile „Wallbox Wohnung 1“ bzw. „Wallbox Wohnung 2“. Vorher stand dort nur „Wallbox“ (#529).
- Stammdaten: Die Auswahlknöpfe der Heizung/Warmwasser-Gewichtung sind wieder rund. Vorher waren sie zu einem Oval und zu Strichen gequetscht.
- Abrechnung: Vorgewählt wird nicht mehr ein Zukunftsjahr, nur weil es einzelne Einträge hat (z. B. Fixkosten für Januar des nächsten Jahres). Vorher zeigte die Seite dann „Abrechnung nicht möglich“ mit lauter scheinbar fehlenden Daten (#510).
- Abrechnung: Die Wohnung wählst du jetzt in einem Auswahlfeld „Wohnung“ unter „Jahr“ und sie wirkt wie Jahr und Zeitraum erst mit „Anzeigen“. Vorher sahen die Wohnungs-Schaltflächen wie ein Umschalter aus und sendeten sofort ab. „Anzeigen“ und „Drucken“ stehen jetzt linksbündig (#512, #518).
- Abrechnung: Prozentwerte in der Spalte „Anteil“ stehen jetzt als ganze Zahl, kaufmännisch gerundet (z. B. „100 %“ statt „100,4 %“). Beträge, Summen und Saldo bleiben unverändert (#513, #531).
- Abrechnung: Strom und Wallbox stehen jetzt als Zeilen in der Tabelle „Verbrauchsabhängig“ statt in eigenen Abschnitten, in der Reihenfolge Heizung, Wasser, Strom, Wallbox. Die Klammerzusätze („(Wärmepumpe)“, „(Verbrauch)“, „laut Vereinbarung weiterberechnet“) entfallen, Wasser, Strom und Wallbox tragen „Gemessener Verbrauch“ darunter. Die Spalte heißt dort „Anteil / Verbrauch“ und zeigt Prozent bei Heizung, m³ bei Wasser, kWh bei Strom und Wallbox. Beträge, Summen und Saldo bleiben unverändert (#515, #533).
- Abrechnung: Die Anlagen stehen jetzt in der Reihenfolge Verteilerschlüssel (1), Bezugsgrößen der Verteilerschlüssel (2), Personenzahl je Monat (3), Monatsverlauf und Saldo (4), Heizung und Warmwasser je Monat (5), dann wie bisher Verbrauchsübersicht (6), Zählerstände (7) und Sonderkosten (8). Die Verteilerschlüssel stehen je in einer eigenen Zeile. Vorher standen Monatsverlauf und Heizung vor den Regeln, nach denen verteilt wird, und die Verteilerschlüssel liefen als ein Absatz zusammen. Inhalt und Beträge bleiben unverändert (#516, #535).
- Fixkosteneingabe: Zahlenfelder (Werte der Kostenpositionen, Personen, Preise, Abschlag, Miete) müssen jetzt eine endliche Zahl sein und dürfen höchstens 1.000.000 betragen, im Formular und im CSV-Import. Vorher wurden „Inf“ oder „1e308“ gespeichert und „NaN“ im Formular ergab einen Serverfehler, danach zeigten Dashboard und Salden „NaN €“ oder „+Inf €“. Jetzt kommt eine Meldung mit Feld und Wohnung (im Import mit Zeile), gespeichert wird nichts (#519, #537).
- CSV-Import und -Export (Ablesungen, Fixkosten, Sonderkosten): Zahlen haben jetzt kein Tausendertrennzeichen mehr, der Export schreibt „2345,43“ statt „2.345,43“. Der Import liest Punkt oder Komma als Dezimaltrenner („12,50“ und „12.50“ ergeben 12,5) und lehnt „1.234,50“, „1.2.3“, „1e3“, „NaN“, „Inf“ und Leerzeichen in der Zahl mit Zeile, Feld und Wert ab, importiert wird dann nichts. Vorher machte der Import aus „12.50“ still 1250 und las „1e3“ als 1000. Alte Dateien mit Tausenderpunkt ohne Komma, z. B. „1.200“, werden jetzt als 1,2 gelesen und sind vor dem Import zu prüfen (#520, #539).
- Fixkosten-Detailseite: Die Zeile einer Wohnung (Personen, Nebenkostenabschlag) erscheint nur noch mit dem Recht für diese Wohnung, die Miete nur mit dem Recht „Miete“. Die Spalte „Miete“ bleibt, die Zelle ist ohne Recht leer. Vorher sahen Mieter:innen und Gäste ohne Anmeldung beides auch ohne Recht. Die Vermieter:in sieht weiter alles (#521, #541).
- Fixkosten-Detailseite: Die Spalten „Wohnung 1“ und „Wohnung 2“ der Positionstabelle samt Summenzeile und die Einstellungen „Wallboxen vollständig Wohnung 1“ und „PV-Gutschrift Wohnung 1“ erscheinen nur noch mit dem Recht für diese Wohnung. Vorher sahen Mieter:innen und Gäste ohne Anmeldung alle Beträge beider Wohnungen auch ohne Recht (#521, #542).
- Fixkosten-Liste: Die Spalte „Summe“ einer Wohnung erscheint nur noch mit dem Recht für diese Wohnung. Vorher sahen Mieter:innen und Gäste ohne Anmeldung die Summen beider Wohnungen auch ohne Recht. Die Vermieter:in sieht weiter alle (#521, #543).
- Ablesung-Detail: Zähler, Kosten, Personen, Verbrauch, Heizung, die Zeile „Wohnung 1 (Rest)“ und die Einstellungen „Wallboxen vollständig Wohnung 1“ und „PV-Gutschrift Wohnung 1“ einer Wohnung erscheinen nur noch mit dem Recht für diese Wohnung. Die Stromverteilung (Kaskade) zeigt sich nur, wenn beide Wohnungen sichtbar sind. Vorher sahen Mieter:innen und Gäste ohne Anmeldung die Daten beider Wohnungen auch ohne Recht. Haus-Zähler und Haus-Kosten bleiben (#530, #551).
- Sonderkosten: Posten für „Wohnung 1“ oder „Wohnung 2“ erscheinen in Liste, Summen, Aufstellung, Objekt-Filter und Jahresauswahl nur noch, wenn die Wohnung für die Rolle sichtbar ist. „Neue Sonderkosten“ bietet Mieter:innen nur „Haus“ und die eigene Wohnung an, der Server lehnt das Erfassen für eine fremde Wohnung auch bei eingeschaltetem „fremde Wohnung“ ab. Vorher sahen Mieter:innen und Gäste ohne Anmeldung die Posten beider Wohnungen und konnten für jede erfassen. Korrigieren, Löschen und CSV bleiben bei der Vermieter:in (#530, #553).
- Anmeldung: Die Drosselung (10 Fehlversuche pro Minute) zählt jeden Versuch vor der Prüfung des Kennworts. Vorher konnten gleichzeitige Anfragen das Limit umgehen. Ein erfolgreicher Versuch nimmt nur sich selbst zurück und setzt den Zähler nicht zurück (#547).
- Ablesung anlegen und Teilstand vervollständigen: Mieter:innen können nur Zähler der eigenen Wohnung und des Hauses eintragen, auch wenn sie mit „fremde Wohnung“ die andere Wohnung sehen. Der Assistent bietet fremde Zähler nicht an, zeigt dafür keine Vorwerte oder Warnungen und das Wallbox-Häkchen samt Hinweis nur für sichtbare Wohnungen. Ein von Hand gesendetes Formular mit fremdem Zähler lehnt der Server ab, bestehende Stände der anderen Wohnung bleiben beim Speichern erhalten. Vorher durfte jede Person mit dem Recht alle Zähler beider Wohnungen schreiben (#530, #552).

### Wartung

- Anmeldung: Jede Wohnung hat jetzt ein eigenes Mieter:in-Login, das Haus-Login entfällt. Die Kennwörter heißen `MIETER_WOHNUNG1_PASSWORD` und `MIETER_WOHNUNG2_PASSWORD` (Home Assistant: `mieter_wohnung1_password`, `mieter_wohnung2_password`), `MIETER_PASSWORD` und `mieter_password` werden nicht mehr gelesen, beim Start steht eine Warnung im Log. Bestehende Mieter:innen können sich nicht mehr anmelden, bis die neuen Kennwörter gesetzt sind. Ein Kennwortwechsel meldet nur diese Wohnung ab, die Cookies gelten 30 Tage ohne Widerruf. Empfohlen ist ein eigenes Kennwort je Rolle (#530, #546).
- Sicherheitsupdate: Die App wird mit Go 1.27.5 gebaut. Es schließt eine Lücke in der Standardbibliothek (GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051, GO-2026-7052).
- CSV-Import: Zahlen in älteren CSV-Dateien werden anders gelesen. Ein Wert mit Tausenderpunkt ohne Komma, z. B. „1.200“, ergibt jetzt 1,2 statt 1200, und „12.50“ ergibt 12,5 statt 1250. Dateien aus älteren Versionen vor dem Import prüfen (#520, #539).
- Datenbank: Neue Tabelle `einmalzahlungen` für die Einmalzahlung je Wohnung und Fixkosteneingabe. Beim ersten Start sichert die App die Datenbank vorher, ein Weg zurück zur alten Version führt über diese Sicherung (#557).
- Abrechnung: Das angezeigte Ergebnis jeder Abrechnung mit Übertrag Vorjahre ändert sich, weil es jetzt den Übertrag enthält (vorher nur der Saldo des Zeitraums). Es gibt keine Migration (#558).
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung
- Aktualisierung der Abhängigkeiten

Alle Änderungen im Vergleich: [v0.26.0...v0.27.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.26.0...v0.27.0)

## v0.26.0 - 2026-11-28

### Verbesserungen

- Neuer Look auf Pico CSS: Kopfnavigation mit Menü am Handy, Hell/Dunkel-Umschalter als Symbol, Versionsnummer im Seitenfuß, Dashboard mit zwei Kartenreihen, kompaktere Formulare, Listen und Wizard, Abrechnung und Druck unverändert (#485, #486, #487, #488, #489, #490, #491)

### Wartung

- Interne Aufräumarbeiten am Code ohne sichtbare Änderung
- Aktualisierung der Abhängigkeiten

Alle Änderungen im Vergleich: [v0.25.1...v0.26.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.25.1...v0.26.0)

## v0.25.1 - 2026-11-12

### Wartung

- Sicherheitsupdate: Die App wird mit Go 1.27.4 gebaut. Es schließt eine Lücke in der Standardbibliothek (`net/http`, GO-2026-6859), die der CSV-Import erreicht

Alle Änderungen im Vergleich: [v0.25.0...v0.25.1](https://github.com/larknafets/nebenkostenrechner/compare/v0.25.0...v0.25.1)

## v0.25.0 - 2026-11-09

> **Vor dem Update:** Beim ersten Start baut die App die Datenbank um (bei den Sonderkosten heißt die Spalte `umsetzung` danach `objekt`, dazu kommt `rechnungsdatum`). Eine ältere Version der App kann diese Datenbank danach nicht mehr lesen, der Weg zurück führt nur über die Sicherung, die die App vor dem Umbau anlegt.

### Neue Funktionen

- Die Seite Sonderkosten lässt sich jetzt nach Objekt (Haus, Wohnung 1, Wohnung 2) filtern, zeigt die Summenkarten und eine Tabelle der Rechnungsbeträge nach Art und Objekt in einem Block "Summen", der zuerst eingeklappt ist, zeigt auf jeder Karte oben Objekt und Art und nimmt ein optionales Rechnungsdatum auf (#453, #454, #455, #456, #457). Der Filter wirkt auf Karten, Monatsüberschriften, Summenkarten und Tabelle. Die Jahresabrechnung bleibt unberührt, nur die Spalte "Objekt" in der Anlage 8 heißt jetzt so (vorher "Umsetzung")
- Auf der Seite Sonderkosten gibt es neben Jahr und Art einen Filter "Objekt" (Alle Objekte, Haus, Wohnung 1, Wohnung 2). Er wirkt auf die Karten, die Monatsüberschriften und die drei Summenkarten (#455)
- Sonderkosten haben ein optionales Rechnungsdatum: Es lässt sich beim Anlegen und Korrigieren eintragen oder löschen, steht auf der Karte in der Zeile mit Firma und Rechnungsnummer (TT.MM.JJJJ) und im CSV-Export als letzte Spalte `rechnungsdatum`. Beim Import ist die Spalte optional. Abrechnungsmonat, Reihenfolge, Summen und die Anlage der Jahresabrechnung bleiben unverändert (#454)
- Auf der Seite Sonderkosten steht unter den drei Summenkarten eine Tabelle der Rechnungsbeträge nach Art und Objekt (Haus, Wohnung 1, Wohnung 2), bei "Alle Jahre" ein Block je Jahr mit Zwischensumme. Sie folgt dem Filter und zeigt nur Arten mit Einträgen. Summenkarten und Tabelle stehen in einem Block "Summen", der zuerst eingeklappt ist (#456)

### Verbesserungen

- Auf den Sonderkosten-Karten stehen über dem Betreff Objekt und Art als Markierungen, in der Betreff-Zeile bleiben nur Betreff und Betrag (#457)

### Fehlerkorrekturen

- Der CSV-Import der Sonderkosten legt keine Einträge doppelt an, wenn zwei Importe oder ein Import und ein neuer Eintrag gleichzeitig ankommen. Vorher gingen beide durch, weil "noch keine Sonderkosten" und das Speichern getrennte Schritte waren

### Wartung

- Bei den Sonderkosten heißt "Umsetzung" jetzt "Objekt" (Haus, Wohnung 1, Wohnung 2), auch in der Anlage der Jahresabrechnung. Das Update benennt die Spalte `umsetzung` der Datenbank in `objekt` um (Schema-Version 7, vorher entsteht eine Sicherung) und der CSV-Export schreibt die Kopfzeile `objekt`. Der Import nimmt weiter auch alte Dateien mit `umsetzung` an, eigene Auswertungen auf die Datenbank oder den Export brauchen den neuen Namen (#453)
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung
- Aktualisierung der Abhängigkeiten

Alle Änderungen im Vergleich: [v0.24.0...v0.25.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.24.0...v0.25.0)

## v0.24.0 - 2026-11-03

### Neue Funktionen

- Neue Seite "Sonderkosten": Rechnungen erfassen, korrigieren und löschen, nach Abrechnungsmonat gruppiert mit Jahressummen sowie Art- und Jahresfilter, als CSV exportieren und importieren. Umlegbare Sonderkosten gehen in Monatssumme, Saldo, Dashboard und Jahresabrechnung ein (Zeile "Sonderkosten" in der Kostenübersicht und neue Anlage 8), nicht umlegbare trägt die Vermieter:in und sie ändern keine Abrechnung. Sichtbar mit den neuen Rechten "Sonderkosten ansehen" und "Sonderkosten erfassen", standardmäßig nur für Vermieter:in (#411, #408, #404, #405, #406, #409, #407, #410).

### Verbesserungen

- Die Zählerliste einer Ablesung zeigt den Rest von Wohnung 1 für Strom (wenn Netzbezug übrig bleibt) und Wasser.
- Löschen von Ablesung und Fixkosteneingabe fragt jetzt in einem eigenen Dialog nach statt im Browser-Fenster (#401).

### Fehlerkorrekturen

- Das Dashboard zeigt das Jahr des Abrechnungsmonats: Bei einer Ablesung vom 2. Januar für den Abrechnungsmonat Dezember zeigte es ein Jahr ohne Monat mit Daten und leere Jahreskarten (#433).
- Beim Korrigieren einer Ablesung wird die Reihenfolge jetzt in derselben Transaktion geprüft (#438).

### Wartung

- Schema-Version 6: Die neue Tabelle `sonderkosten` entsteht beim Start, bestehende Daten ändern sich nicht. Die App legt beim ersten Start mit der neuen Version eine Sicherung der Datenbank an (#403).
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.23.0...v0.24.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.23.0...v0.24.0)

## v0.23.0 - 2026-11-01

### Neue Funktionen

- Auf dem Dashboard lassen sich die Jahressummen über eine Zeitleiste mit den Monaten des Jahres nur bis zu einem bestimmten Abrechnungsmonat anzeigen, ohne Auswahl gilt wie bisher der letzte Monat. Mit den Pfeilen ‹ › neben der Überschrift lässt sich auch ein abgeschlossenes Jahr ansehen.

Alle Änderungen im Vergleich: [v0.22.0...v0.23.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.22.0...v0.23.0)

## v0.22.0 - 2026-11-01

### Verbesserungen

- Die Ablesungsansicht zeigt den Stromverbrauch als Tabelle in Rechenreihenfolge (Wohnung 2, Wärmepumpe, Wallboxen, Rest für Wohnung 1) mit Verbrauch, Netzbezug-Anteil, PV-Deckung und dem jeweils übrigen Netzbezug, die Stromkosten stehen gesammelt darunter.
- „Eingabe korrigieren“ steht in der Fixkosten- und Ablesungsanzeige oben rechts, der Button zum Löschen einer Fixkosteneingabe heißt „Fixkosteneingabe löschen“.

### Wartung

- Aktualisierung der Abhängigkeiten

Alle Änderungen im Vergleich: [v0.21.0...v0.22.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.21.0...v0.22.0)

## v0.21.0 - 2026-10-28

> **Vor dem Update:** Beim ersten Start migriert die App die Datenbank, ein Zurück auf die alte Version ist danach nicht mehr möglich. Zahlen alter Monate können sich ändern, weil Preise und Häkchen jetzt aus den Fixkosteneingaben kommen. Vorher legt die App eine Sicherung neben der Datenbank an.

### Verbesserungen

- Geschlechtergerechte Sprache: Rollen und Felder heißen jetzt Mieter:in/Mieter:innen und Vermieter:in/Vermieter:innen (Anmeldung, Stammdaten, Berechtigungen, Jahresabrechnung). Die Kennwort-Variablen `VERMIETER_PASSWORD` und `MIETER_PASSWORD` bleiben unverändert.

- Dashboard: Die Badges für Fläche, Flurstück und Personen bei den Jahressummen sind kleiner und passen häufiger in eine Zeile.

- Personenzahl, Preise und die Häkchen "Wallboxen vollständig Wohnung 1" und "PV-Gutschrift Wohnung 1" werden nur noch bei der Fixkosteneingabe des Monats erfasst, der Ablesungs-Wizard hat nur noch drei Schritte (Strom, Wärme, Wasser). Gibt es für den Monat keine Fixkosteneingabe, zeigen Dashboard, Monatsverlauf, Ablesungen und Jahreskarte "Fixkosten fehlen" statt falscher Zahlen. Das Fixkosten-CSV hat sechs neue Spalten für Preise und Häkchen, das Ablesungs-CSV nimmt ältere Dateien weiter an (#359)

### Fehlerkorrekturen

- Wenn zwei Personen gleichzeitig speichern, kommt nicht mehr sporadisch der Fehler "database is locked", die Datenbank wartet jetzt bis zu 5 Sekunden. Außerdem wurden Fremdschlüssel bisher nur auf einer der Datenbankverbindungen geprüft, jetzt auf allen.

- Die Abrechnungsprüfung meldet eine Fixkosteneingabe ohne vollständige Preise jetzt als eigenen Mangel "Fixkosteneingabe ist unvollständig" mit dem Link "Fixkosten ergänzen". Bisher bestand eine solche Eingabe die Prüfung, der Verbrauch dieses Monats fiel aber still aus der Jahresabrechnung (#381)

- Dashboard und Monatsverlauf zeigen den Hinweis "Fixkosten fehlen" jetzt auch für Monate mit Teilstand und für die erste Ablesung, bisher erschien er erst, sobald die Ablesung berechenbar war (#380)

- Ablesungsseite, Speichern und CSV-Import zeigen "Fixkosten fehlen" jetzt auch bei Teilstand, erster Ablesung und unvollständiger Fixkosteneingabe, der Link heißt dann "Fixkosten ergänzen" und führt zur Eingabe des Monats (#383)

- Die Anmeldung bremst Kennwort-Raten: Nach 10 falschen Kennwörtern innerhalb einer Minute lehnt die App weitere Kennwort-Anmeldungen bis zum Ende der Minute ab (auch das richtige Kennwort) und zeigt dazu im Anmelde-Fenster einen Hinweis. Die Demo-Anmeldung setzt die Demo-Daten höchstens alle 10 Sekunden zurück.

### Wartung

- Update: Preise und Häkchen wandern beim ersten Start aus den Ablesungen in die Fixkosteneingaben desselben Monats, die Berechnung alter Monate kann sich dadurch ändern (Abweichungen stehen im Log). Monate ohne Fixkosteneingabe zeigen "Fixkosten fehlen", Ablesungen ohne Preise gelten als vollständig. Die Spalten für Preise, Häkchen und Personenzahl der Ablesung und die Tabelle der Ablesungs-Personenzahlen entfallen. Die Sicherung `.vor-schema-<alte Version>-<UTC-Zeit>` entsteht vor dem Start (#359)
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.20.0...v0.21.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.20.0...v0.21.0)

## v0.20.0 - 2026-10-27

### Neue Funktionen

- Stammdaten: In der neuen Tabelle "Berechtigungen" stellt der Vermieter je Recht Häkchen für Nicht angemeldet und Mieter ein (Standard wie bisher, dazu die Wärmepumpe) (#310)
- Die Berechtigungen wirken: Dashboard-Karten und Monatsübersichten, Ablesungen, Fixkosten und Stammdaten sowie die Menüpunkte und Buttons zum Anlegen folgen den Häkchen. Ohne Recht landet ein nicht angemeldeter Besucher im Anmelde-Overlay, ein Mieter auf der Seite "Nicht freigegeben" (#311)
- Anmeldung mit zwei Rollen: Neben dem Vermieter gibt es einen Mieter-Login mit eigenem Kennwort, das Anmeldeformular hat ein Auswahlfeld (Mieter, Vermieter, Demo), die Demo braucht kein Kennwort mehr (#309)
- Dashboard: Die Wärmepumpe hat einen eigenen Monatsverlauf wie die Wallboxen, auch ohne Anmeldung sichtbar (#305)
- Dashboard: Die Jahreskarte jeder Wohnung zeigt die Wallbox in einem eigenen Block mit Stromkosten in EUR und kWh, statt im Hauptbalken (#304)
- Dashboard: neue Jahreskarte "Wärmepumpe" mit Stromkosten und PV-Anteil, auch ohne Anmeldung sichtbar (#296)

### Verbesserungen

- Dashboard: Die Zahlen der Jahreskarte stehen in zwei Zeilen (Strom, Heizung/Ww, Wasser, darunter Fixkosten und PV), der Wallbox-Block zeigt das Wallbox-Symbol
- Dashboard: Die Monatsübersicht wählst du jetzt in einem Dropdown statt über Buttons, bei nur einer Auswahl entfällt es (#306)
- Dashboard: Der Balken der Jahreskarte zeigt nur noch den Verbrauch, die Fixkosten stehen weiter als Zeile und im Gesamtbetrag (#302)
- Dashboard: Die Karte "Wallboxen" erscheint nur, wenn eine Wohnung die Wallbox in der Abrechnung trägt (Eigennutzung oder weiterberechnet) (#297)

### Wartung

- **Kennwort neu setzen:** `LOGIN_PASSWORD` (Home Assistant: `login_password`) heißt jetzt `VERMIETER_PASSWORD` (`vermieter_password`) und wird nicht mehr gelesen. Nach dem Update das Kennwort neu setzen, sonst ist die App offen und jeder Besucher ist Vermieter. Neu ist das optionale `MIETER_PASSWORD` (`mieter_password`) (#309)
- Die Widget-Routen und der zweite Port (`WIDGET_LISTEN_ADDR`, Host-Port 8081 beim Release, 8082 beim Nightly) entfallen, Lovelace-Karten mit Webpage-Card auf diese Routen funktionieren nicht mehr (#301)
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.19.0...v0.20.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.19.0...v0.20.0)

## v0.19.0 - 2026-10-26

### Neue Funktionen

- Miete: Je vermieteter Wohnung erfasst du die monatliche Miete in der Fixkosteneingabe (Pflichtfeld, 0 erlaubt). Sie erscheint als Mieteinnahmen auf der Jahreskarte (nur für angemeldete Nutzer) und auf der Detailseite der Eingabe. Sie geht in keine Berechnung, keinen Saldo und keine Abrechnung ein (#277, #278, #281)
- Die Fixkosteneingabe erfasst den Nebenkostenabschlag nur noch für vermietete Wohnungen (Pflichtfeld, 0 erlaubt), bei Eigennutzung gibt es kein Feld mehr. Bereits gespeicherte Abschläge zählen weiter (#277)
- Der CSV-Export der Fixkosten enthält jetzt `miete_1` und `miete_2`, ältere Dateien bleiben importierbar (#277)

### Verbesserungen

- Die Jahreskarte einer vermieteten Wohnung zeigt unter Guthaben / Nachzahlung die Mieteinnahmen des Jahres. Sie erscheinen nur für angemeldete Nutzer, die Widgets zeigen sie nicht (#278)
- Die Detailseite einer Fixkosteneingabe zeigt die Miete vermieteter Wohnungen neben dem Nebenkostenabschlag, auch ohne Login (#281)
- Jahreskarten: PV-Gutschrift (Wohnung 1) und PV-Anteil (Wohnung 2) stehen jetzt auch mit 0. Die Wallbox-Zeile einer vermieteten Wohnung entfällt, wenn "Wallbox weiterberechnen" aus ist und der Betrag 0 ist (#276)
- Strom von Wohnung 1: Der Rest des Netzbezugs nach Wohnung 2, Wärmepumpe und Wallboxen steht jetzt als Kategorie "Strom" in Jahreskarte, Monatsverlauf, Verbrauchswerten, Gesamt, Saldo und Widgets (#279)
- Jahresabrechnung: Der Strom einer Wohnung steht bei Eigennutzung immer in der Abrechnung, bei Vermietung nur mit "Stromverbrauch weiterberechnen" (jetzt für Wohnung 1 und 2). Der Jahressaldo zählt ihn mit und gleicht damit wieder der Änderung im Dashboard (#280)
- Die Ablesungsseite zeigt bei den Stromkosten jetzt auch die Zeile "Wohnung 1" (Anteil und Kosten) (#275)

### Wartung

- Neue Datenbanktabelle für die Miete (leer angelegt, bestehende Daten bleiben erhalten). Vor dem Start mit dem neuen Schema sichert die App die Datenbank wie gewohnt (#277)
- Die Salden von Wohnung 1 sinken rückwirkend um die bisher aufgelaufenen Stromkosten, weil der Strom von Wohnung 1 jetzt mitgerechnet wird (#279)
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.18.0...v0.19.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.18.0...v0.19.0)

## v0.18.0 - 2026-10-22

### Neue Funktionen

- Fixkosten: Neue Position "Wartungskosten PV-Anlage" direkt unter "Wartungskosten Wärmepumpe", auf der Fixkosteneingabe und in den Stammdaten. Vorbelegt mit Berechnungslogik "Wohnung 1", Typ "jährlich" und nicht umlagefähig. Bestehende Eingaben erhalten die Position automatisch mit dem Wert 0. Ein älterer Fixkosten-CSV-Export lässt sich nicht mehr importieren, weil die Spalten der neuen Position fehlen

### Verbesserungen

- Stammdaten: Die Reihenfolge der Kostenpositionen hat eine übersichtlichere Darstellung: nummerierte Liste mit Trennlinien und Pfeil-Symbolen statt einfacher Textpfeile, mit sichtbarem Fokus für die Tastaturbedienung (#255)

- Stammdaten: Die Reihenfolge der Kostenpositionen lässt sich mit Hoch/Runter-Buttons ändern. Sie gilt für Fixkosteneingabe, Fixkosten-Anzeige und Abrechnung. Neue Positionen erscheinen künftig am Ende der Liste

### Fehlerkorrekturen

- Ablesung: Eine neue Ablesung mit früherem Ablesedatum oder früherem Abrechnungsmonat als die neueste Ablesung ließ sich anlegen und verschob die Vorperioden aller anderen. Jetzt wird sie mit einer Meldung abgelehnt, auch ein zweiter offener Teilstand lässt sich nicht mehr anlegen. Das gilt auch für den CSV-Import, der die Zeile mit dem Ablesedatum nennt (#260)

- Ablesung: Die Warnung "Verbrauch über 1 Monate" erschien schon bei genau einem Monat Abstand zur letzten Ablesung (Zeitzonenfehler im Browser). Jetzt warnt sie erst bei mehr als einem Monat, nennt "1 Monat" in der Einzahl und zeigt das Datum der letzten Ablesung als 01.09.2026 (#257)

- Ablesung korrigieren: Zählerwerte und Preise erschienen in der Vorbelegung mit Gleitkommaresten (z. B. 26520,69999999999 statt 26520,7). Jetzt zeigen die Felder die eingegebenen Werte ohne diese Reste (#254)

- Dashboard: Der Update-Hinweis (Punkt neben der Version unten rechts) erschien im Nightly-Kanal nie, weil nur Release-Versionen verglichen wurden. Jetzt zeigt ein Nightly-Stand den Punkt, sobald ein neueres Nightly vorliegt, der Link führt zum zugehörigen Commit. Nightlys vom selben Tag lassen sich nicht unterscheiden und lösen keinen Hinweis aus

- Eingaben: Eine Fehlermeldung (z. B. "Für September 2026 gibt es bereits eine Fixkosteneingabe") führte auf eine leere Fehlerseite, man musste zurückgehen und die Eingaben waren weg. Jetzt erscheint sie als Dialog über der Seite, die Eingaben bleiben stehen, das betroffene Feld ist rot markiert und nach dem Schließen aktiv. Gilt für Fixkosten, Ablesung, Stammdaten und die beiden CSV-Importe

### Wartung

- Go auf 1.27.3 angehoben (Sicherheitsupdate für `crypto/x509`, GO-2026-6809)

- Datenbank: Vor einer Schema-Änderung sichert die App die Datenbank neben der Datei als `<Datenbank>.vor-schema-<Version>-<Zeitstempel>`, die letzten drei Sicherungen bleiben. Beim ersten Start nach diesem Update entsteht einmalig eine Sicherung der bestehenden Datenbank. Zum Zurückspielen die App stoppen und die Sicherung auf den Namen der Datenbank kopieren. Scheitert die Sicherung, startet die App nicht und die Datenbank bleibt unverändert (#266)
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.17.0...v0.18.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.17.0...v0.18.0)

## v0.17.0 - 2026-10-18

### Verbesserungen

- Ablesung: Die Auswahl "Andere Ablesung anzeigen" zeigt jetzt den zugeordneten Monat und in Klammern das Ablesedatum (z. B. "August 2026 (15.08.2026)")

### Fehlerkorrekturen

- Dashboard: Der Personen-Schnitt der Jahressumme ist jetzt das Mittel der Personenzahlen aller Fixkosteneingaben des Jahres (ein Wert je Monat, z. B. 1,25). Vorher kam er aus den Ablesungen und zählte jede Ablesung gleich, auch mehrere im selben Monat

Alle Änderungen im Vergleich: [v0.16.0...v0.17.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.16.0...v0.17.0)

## v0.16.0 - 2026-10-14

### Neue Funktionen

- Ablesung: Unter "Wallboxen" lassen sich die Zählerstände von Wallbox Wohnung 1 und Wallbox Wohnung 2 optional eintragen (nur nachrichtlich, auch nur einer von beiden). Leere Felder gelten als "nicht erfasst" und machen die Ablesung nicht unvollständig; die Ablesungsseite zeigt sie mit Verbrauch, CSV-Export und -Import führen sie als zwei neue letzte Spalten (ältere Dateien bleiben importierbar). Im Formular steht die Wärmepumpe jetzt vor den Wallboxen (#224)
- Ablesung: Neuer Schalter "Wallboxen vollständig Wohnung 1" (aus der letzten Ablesung vorbelegt). Damit liegen alle Wallbox-Kosten bei Wohnung 1; ohne Schalter zahlt Wohnung 2 ihren Verbrauch laut Einzelzähler (gedeckelt auf den Netzbezug-Anteil) und Wohnung 1 den Rest. Die Ablesungsseite zeigt die Kosten je Wohnung und einen Hinweis, wenn die Einzelzähler um mehr als 5 % oder 2 kWh vom Zwischenzähler abweichen; der CSV-Export hat dafür eine neue letzte Spalte (#225)
- Ablesung: Neuer Schalter "PV-Gutschrift Wohnung 1" (Formular Schritt 4 beim Einspeisepreis, aus der letzten Ablesung vorbelegt). Ist er an, geht die Einspeisevergütung der Ablesung als Gutschrift an Wohnung 1 und erhöht deren Guthaben im Saldo ohne Deckel; ohne Schalter bleibt die Einspeisung haus-weit und informativ. Die Ablesungsseite zeigt den Schalter als Ja/Nein, der CSV-Export hat dafür eine neue letzte Spalte (#226)
- Dashboard und Widgets: Neue Kategorie "Wallbox" bei Wohnung 1 und 2 (Jahreskarte, Monatsverlauf, Saldo, immer sichtbar), in "Verbrauchswerte" mit den zugeordneten Netzbezug-kWh. Wohnung 1 zeigt die PV-Gutschrift als negative Zeile: Sie senkt die Gesamtkosten und erhöht das Guthaben im Saldo, steht im Monatsverlauf aber nur in "Kombiniert". Die Karten "Wallboxen" und "PV-Anlage" bleiben unverändert (#227)
- Jahresabrechnung: Neuer eigener Block "Wallbox" neben dem Stromverbrauch und bei Wohnung 1 ein Block "PV-Gutschrift". Welche Posten in der Abrechnung einer Wohnung stehen, hängt vom Wohnungsstatus ab: Eigennutzung zeigt Wallbox und PV-Gutschrift immer, Vermietung die Wallbox nur mit dem neuen Stammdaten-Schalter "Wallbox weiterberechnen" und die PV-Gutschrift nie. Jahressaldo und Übertrag Vorjahre zählen genau diese Posten. Die Anlagen Verbrauchsübersicht und Zählerstände führen die Wallbox-Einzelzähler (fehlende Stände als "-", ohne jeden Stand im Zeitraum entfallen sie), fehlende Einzelzähler sind nie ein Mangel (#228)

### Verbesserungen

- Ablesung und Fixkosteneingabe: Die Personenzahl lässt sich mit bis zu 2 Nachkommastellen eintragen (z. B. 1,25), sie fließt in die Warmwasser-Aufteilung und den Schlüssel "Personen" ein; negative Werte und mehr als 2 Nachkommastellen lehnt das Formular ab. Angezeigt wird sie überall ohne Auffüllen ("2", "1,25"), auch im Personen-Schnitt des Dashboards. Der CSV-Import beider Dateien nimmt Personenzahlen mit Komma an (ältere ganzzahlige CSVs bleiben gültig) und bricht bei negativen Werten oder mehr als 2 Nachkommastellen mit der Zeilennummer ab, ohne etwas zu importieren (#242, #243)

### Wartung

- Beim ersten Start nach dem Update legt die Datenbank automatisch zwei neue Zähler für die Wallbox-Einzelzähler an; bestehende Ablesungen, Kosten und Salden bleiben unverändert (#224)
- Beim ersten Start nach dem Update ergänzt die Datenbank eine Spalte für den Schalter "Wallboxen vollständig Wohnung 1"; bestehende Ablesungen bekommen "Nein", ihre Kosten und Salden ändern sich nicht (#225)
- Beim ersten Start nach dem Update ergänzt die Datenbank eine Spalte für den Schalter "PV-Gutschrift Wohnung 1"; bestehende Ablesungen bekommen "Nein", ihre Kosten und Salden ändern sich nicht (#226)
- Beim ersten Start nach dem Update ergänzt die Datenbank eine Spalte für den Stammdaten-Schalter "Wallbox weiterberechnen"; bestehende Datenbanken bekommen "Ja", an bestehenden Ablesungen und am Dashboard ändert sich nichts (#228)
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.15.1...v0.16.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.15.1...v0.16.0)

## v0.15.1 - 2026-10-10

### Wartung

- Go-Version auf 1.27.2 angehoben, behebt Sicherheitslücken in der Go-Standardbibliothek (net/http, net/textproto, crypto/tls)

Alle Änderungen im Vergleich: [v0.15.0...v0.15.1](https://github.com/larknafets/nebenkostenrechner/compare/v0.15.0...v0.15.1)

## v0.15.0 - 2026-10-07

### Neue Funktionen

- Neue Anlage "Zählerstände" als letzte Seite der Abrechnung im Querformat: alle Zählerstände je Ablesung mit Ablesedatum, zugeordnetem Abrechnungsmonat und dem Ausgangsstand (#206)

- Neue Anlage "Monatsverlauf und Saldo" im Anhang der Abrechnung: je Monat Fixkosten, Verbrauchskosten und Nebenkostenabschlag mit kumuliertem Saldo, damit der Verlauf von Guthaben oder Nachzahlung nachvollziehbar ist (#205)

- Neues Feld "Mieter seit" in den Stammdaten für vermietete Wohnungen: der Einzugsmonat des aktuellen Mieters, nur für angemeldete Nutzer sichtbar (#204)

### Verbesserungen

- Die Monatstabelle der Abrechnung (Anlage 1) zeigt oben den Übertrag Vorjahre und rechnet den Saldo darauf weiter. Er zählt ab "Mieter seit" bzw. dem Beginn der Erfassung. Hat ein Vormonat einen Mangel, steht stattdessen der Hinweis "Übertrag nicht berechenbar". Beim Einzug eines neuen Mieters (Mieter seit gleich Beginn des Zeitraums) startet der Saldo bei 0 (#207)

- Der Anhang der Abrechnung ist in nummerierte Anlagen gegliedert, auf Seite 1 steht eine Anlagenliste, und keine Anlage bricht im Druck mitten in der Tabelle um. Die Verbrauchsübersicht steht jetzt als Anlage 6 am Ende des Anhangs (#203)

### Wartung

- Die Datenbank bekommt beim Start automatisch die neue Spalte "Mieter seit" für Wohnungen, bestehende Daten bleiben unverändert (#204)
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung
- Aktualisierung der Abhängigkeiten

Alle Änderungen im Vergleich: [v0.14.2...v0.15.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.14.2...v0.15.0)

## v0.14.2 - 2026-10-02

### Fehlerkorrekturen

- Ablesungen und Fixkosten-Details passen jetzt aufs Handy: der Zeitraum entfällt, die Logik steht unter der Position, das Badge "unvollständig" bricht um.

Alle Änderungen im Vergleich: [v0.14.1...v0.14.2](https://github.com/larknafets/nebenkostenrechner/compare/v0.14.1...v0.14.2)

## v0.14.1 - 2026-10-02

### Verbesserungen

- Die App fragt beim Start einmal nach dem neuesten Release. Der Update-Punkt zeigt ein neues Release dadurch schon beim ersten Aufruf der Seite an

Alle Änderungen im Vergleich: [v0.14.0...v0.14.1](https://github.com/larknafets/nebenkostenrechner/compare/v0.14.0...v0.14.1)

## v0.14.0 - 2026-10-02

### Neue Funktionen

- Die Abrechnung lässt sich auf volle Monate eines Jahres eingrenzen, zum Beispiel für einen Mieterwechsel mitten im Jahr. Ein Häkchen "Abweichender Zeitraum" blendet Von- und Bis-Monat ein, der Standard bleibt das Kalenderjahr. Die Frist nach § 556 Abs. 3 BGB richtet sich nach dem Ende des gewählten Zeitraums (#189)

### Verbesserungen

- Von- und Bis-Monat stehen in der Abrechnung nebeneinander

Alle Änderungen im Vergleich: [v0.13.1...v0.14.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.13.1...v0.14.0)

## v0.13.1 - 2026-10-01

### Verbesserungen

- In der Navigation steht "Stammdaten" jetzt vor "Abrechnung"
- Der Hinweis "– keine Ablesung –" bzw. "– keine Fixkosteneingabe –" im Monatsverlauf steht mittig und endet mit einem Strich

### Fehlerkorrekturen

- Der Update-Punkt in der Fußzeile war immer zu sehen, auch ohne neues Release. Jetzt erscheint er nur noch, wenn ein Update bekannt ist
- Das Add-on in Home Assistant zeigte nach einem Release teils die Version "main". Es zeigt wieder die richtige Versionsnummer

Alle Änderungen im Vergleich: [v0.13.0...v0.13.1](https://github.com/larknafets/nebenkostenrechner/compare/v0.13.0...v0.13.1)

## v0.13.0 - 2026-10-01

### Neue Funktionen

- Neue Seite "Abrechnung": Jahresabrechnung je Wohnung mit Auswahl von Jahr und Wohnung, Ergebnis als Guthaben oder Nachzahlung, Hinweisen zur Frist, Anhang (Verbrauch, Heizung je Monat, Bezugsgrößen, Personen), A4-Druck und Mobilansicht (#175, #176, #177)
- Vor der Abrechnung prüft die App, ob alle Daten da sind, und nennt bei Lücken jeden Mangel mit Link zum Beheben (#174)
- Stammdaten: Wohnungsstatus ("Vermietung" oder "Eigennutzung"), Mieter- und Vermieter-Angaben, IBAN und Kontoinhaber (#170, #178)
- Stammdaten: je Kostenposition das Flag "Umlagefähig", dazu "Stromverbrauch weiterberechnen" für Wohnung 2 (#169)
- Die Heizungs-Gewichtung ist ein zentraler Wert in den Stammdaten statt je Ablesung (#172)

### Verbesserungen

- Der Ablesungs-Assistent hat eine neue Reihenfolge: Strom, Wärme, Wasser, bei Strom Netzbezug (1.8.0), Einspeisung (2.8.0), Wohnung 2, Wallboxen, Wärmepumpe. Alle Einheiten stehen in Klammern (#178)
- Die Boxen der Stammdaten haben gleiche Abstände, das IBAN-Feld ist größer
- Es gibt je Monat genau eine Fixkosteneingabe, ein doppelter Monat wird beim Speichern abgelehnt (#173)

### Fehlerkorrekturen

- Die Zählernamen sind überall einheitlich (#179)

### Wartung

- Beim ersten Start nach dem Update erweitert die App die Datenbank um die neuen Felder für Stammdaten und Abrechnung. Vorher eine Sicherung der Datenbank anlegen
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.12.0...v0.13.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.12.0...v0.13.0)

## v0.12.0 - 2026-09-18

### Neue Funktionen

- Neue Kostenpositionen "Streaming-Dienste" und "Sonstige Kosten", dazu die Berechnungslogik "Wohnung 1" und "Wohnung 2" (Kosten vollständig einer Wohnung zugerechnet)

### Verbesserungen

- Der Update-Hinweis wird auch bei Bedienung des Dashboards geprüft, nicht nur beim Laden der Seite
- Der Umschalter für das Farbschema ist ein einzelnes Symbol, das bei jedem Klick durch System, Hell und Dunkel wechselt

Alle Änderungen im Vergleich: [v0.11.2...v0.12.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.11.2...v0.12.0)

## v0.11.2 - 2026-09-11

### Fehlerkorrekturen

- Die Abschlag-Balken im Monatsverlauf brechen auf dem Smartphone jetzt um, statt über den Rand zu laufen

Alle Änderungen im Vergleich: [v0.11.1...v0.11.2](https://github.com/larknafets/nebenkostenrechner/compare/v0.11.1...v0.11.2)

## v0.11.1 - 2026-09-10

### Wartung

- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.11.0...v0.11.1](https://github.com/larknafets/nebenkostenrechner/compare/v0.11.0...v0.11.1)

## v0.11.0 - 2026-09-09

### Neue Funktionen

- CSV-Export und CSV-Import für die Fixkosteneingaben (#132, #133)

Alle Änderungen im Vergleich: [v0.10.2...v0.11.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.10.2...v0.11.0)

## v0.10.2 - 2026-09-09

### Fehlerkorrekturen

- Das Login-Kennwort aus den Add-on-Optionen wird jetzt über die Supervisor-Schnittstelle gelesen. Vorher wurde es im Add-on nicht erkannt

Alle Änderungen im Vergleich: [v0.10.1...v0.10.2](https://github.com/larknafets/nebenkostenrechner/compare/v0.10.1...v0.10.2)

## v0.10.1 - 2026-09-09

### Verbesserungen

- Zählerstände werden mit drei Nachkommastellen angezeigt

Alle Änderungen im Vergleich: [v0.10.0...v0.10.1](https://github.com/larknafets/nebenkostenrechner/compare/v0.10.0...v0.10.1)

## v0.10.0 - 2026-09-07

### Neue Funktionen

- Teilstand: Eine Ablesung lässt sich unvollständig speichern und später vervollständigen, auch ohne Anmeldung. Ein geführter Assistent zeigt, was noch fehlt
- Optionales Login-Kennwort (`LOGIN_PASSWORD`): Ohne Anmeldung bleiben Ansehen und Erfassen von Ablesungen möglich, geschützt sind persönliche Angaben und Änderungen
- Demo-Modus: Ein Login ohne Kennwort führt auf eine eigene Demo-Datenbank mit 39 Monaten Testdaten, mit Banner. Sie wird bei jedem Demo-Login zurückgesetzt

### Fehlerkorrekturen

- Der Link "Abmelden" erschien bei leerem Kennwort neben "Anmelden". Er erscheint nur noch, wenn man angemeldet ist
- Rechte im Dashboard stimmen wieder: Eine Ablesung lässt sich auch ohne Anmeldung erfassen
- Das leere Dashboard zeigt den Update-Hinweis wieder
- Beim Anmelden wird der jeweils andere Sitzungs-Cookie sauber entfernt

### Wartung

- Die Preise einer Ablesung dürfen in der Datenbank leer sein, damit ein Teilstand gespeichert werden kann
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.9.0...v0.10.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.9.0...v0.10.0)

## v0.9.0 - 2026-09-06

### Neue Funktionen

- Fixkosten-Formular: alle Positionen sind bearbeitbar mit Logik und Typ, die Werte kommen vom Vormonat
- Nebenkostenabschlag mit Guthaben- und Nachzahlung-Anzeige im Dashboard und im Reiter "Abschlag" der Home-Assistant-Widgets
- Auf der Karte von Wohnung 2 steht die Zeile "Nicht dem Netzbezug zugeordnet" (PV-kWh)

### Verbesserungen

- Die Speichern-Buttons der Stammdaten sind erst nach einer Änderung aktiv

### Fehlerkorrekturen

- Zwischen Wert und Einheit (kWh, m², m³, MWh) sowie vor dem Euro-Zeichen entsteht kein Zeilenumbruch mehr
- Der Nebenkostenabschlag erscheint auf der Detailseite einer Fixkosteneingabe
- Das Guthaben ignoriert Monate ohne Fixkosteneingabe und rechnet bei Lücken korrekt

### Wartung

- Die Fixkosten-Werte tragen jetzt Logik und Typ in der Datenbank. Bisherige Jahreswerte werden beim Start übernommen. Vorher eine Sicherung anlegen
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.8.1...v0.9.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.8.1...v0.9.0)

## v0.8.1 - 2026-09-05

### Wartung

- Das Home-Assistant-Add-on legt die Datenbank jetzt unter `addon_configs` ab. Eine vorhandene Datenbank wird beim Start dorthin übernommen

Alle Änderungen im Vergleich: [v0.8.0...v0.8.1](https://github.com/larknafets/nebenkostenrechner/compare/v0.8.0...v0.8.1)

## v0.8.0 - 2026-09-05

### Neue Funktionen

- Ein Hinweis in der Fußzeile des Dashboards zeigt ein neues Release auf GitHub
- Jede Ablesung lässt sich einem Abrechnungsmonat zuordnen (#86)
- Kombinierte Widget-Übersicht für Home Assistant mit Jahressumme und Verbrauchswerten

### Fehlerkorrekturen

- Die Balken im Monatsverlauf überschreiten nie 100 %
- Der Rücklink erscheint nur noch auf Detailseiten
- Ein Tausenderpunkt wird beim CSV-Import richtig gelesen (#87)

### Wartung

- Der Container läuft als nonroot-Benutzer statt als root
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.7.0...v0.8.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.7.0...v0.8.0)

## v0.7.0 - 2026-09-04

### Neue Funktionen

- Widget-Routen ohne Ingress, zum Einbinden in Home-Assistant-Dashboards
- In der Zählertabelle steht die absolute Differenz zur vorherigen Ablesung

### Verbesserungen

- Icon-Badges für Wohnungsgröße, Flurstück und Personen sowie das deutsche Tausendertrennzeichen
- Verbrauchswerte stehen immer mit genau zwei Nachkommastellen
- Die Jahressummen-Karte zeigt Flurstücksgröße und Personen-Schnitt
- Die Legende folgt dem aktiven Modus des Monatsverlaufs, die Verbrauchswerte sind farbig

### Fehlerkorrekturen

- Die Verbrauchswerte im Dashboard zeigen die tatsächlichen kWh statt des durch PV gedeckelten, abgerechneten Anteils

Alle Änderungen im Vergleich: [v0.6.0...v0.7.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.6.0...v0.7.0)

## v0.6.0 - 2026-09-03

### Verbesserungen

- Der PV-Anteil steht in der Jahressummen-Karte der Wallboxen
- Verbrauchswerte und Wallbox zeigen die tatsächlichen kWh, nicht nur die abgerechneten Werte
- Doppelte Kennzahlen-Boxen in den Tab-Ansichten des Dashboards sind entfernt

### Wartung

- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.5.1...v0.6.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.5.1...v0.6.0)

## v0.5.1 - 2026-09-03

### Fehlerkorrekturen

- Jährliche Fixkosten-Werte blieben leer, wenn das Zahlenfeld einen ungültigen Wert enthielt. Die Bezeichnungen der Kostenpositionen sind abgeglichen

Alle Änderungen im Vergleich: [v0.5.0...v0.5.1](https://github.com/larknafets/nebenkostenrechner/compare/v0.5.0...v0.5.1)

## v0.5.0 - 2026-09-03

### Neue Funktionen

- Wallbox und PV-Anlage erscheinen im Dashboard, die Seiten-Navigation ist vereinheitlicht (#67)

### Wartung

- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.4.0...v0.5.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.4.0...v0.5.0)

## v0.4.0 - 2026-09-03

### Neue Funktionen

- Neues Dashboard mit Jahressummen und einem Monatsverlauf in vier Modi (#60)
- Fixkosten: Seite `/fixkosten` zum Anlegen, Ändern und Löschen, mit Aufteilung der Kosten auf beide Wohnungen (#60)
- Neue Stammdaten-Seite für Wohnungsgröße und Flurstücksgröße (#61)
- Einheitliche obere Navigation auf jeder Seite

### Verbesserungen

- Der Strom der Wärmepumpe wird in der Heizungskosten-Tabelle je Wohnung aufgeteilt

### Wartung

- Neue Tabellen in der Datenbank für die Fixkosten
- Interne Aufräumarbeiten am Code ohne sichtbare Änderung

Alle Änderungen im Vergleich: [v0.3.0...v0.4.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.3.0...v0.4.0)

## v0.3.0 - 2026-09-01

### Wartung

- Das Projekt heißt jetzt "nebenkostenrechner" (vorher "nebenkosten-energierechner"). Das Home-Assistant-Add-on bekam dabei einen neuen Slug (#51, #52)

Alle Änderungen im Vergleich: [v0.2.2...v0.3.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.2.2...v0.3.0)

## v0.2.2 - 2026-09-01

### Neue Funktionen

- CSV-Export (#53) und CSV-Import zum Start (#54) für Ablesungen

### Verbesserungen

- Der Zeitraum steht neben dem Ablesedatum in der Übersicht und in der Auswahl der Detailseite
- Die Heizungskosten zeigen den Wärmepumpen-Strom in kWh, die Stromkosten den PV-Anteil (#50)

Alle Änderungen im Vergleich: [v0.2.1...v0.2.2](https://github.com/larknafets/nebenkostenrechner/compare/v0.2.1...v0.2.2)

## v0.2.1 - 2026-09-01

### Fehlerkorrekturen

- Beim Korrigieren einer Ablesung gingen bei Lücken stillschweigend Zählerstände und Belegung verloren

Alle Änderungen im Vergleich: [v0.2.0...v0.2.1](https://github.com/larknafets/nebenkostenrechner/compare/v0.2.0...v0.2.1)

## v0.2.0 - 2026-09-01

### Neue Funktionen

- Der Umschalter für das Farbschema bietet System, Hell und Dunkel, im Dashboard steht ein Versions-Badge (#48, #49)

### Verbesserungen

- Die Seite "Wie wird gerechnet?" erklärt die PV-Einspeisung

Alle Änderungen im Vergleich: [v0.1.5...v0.2.0](https://github.com/larknafets/nebenkostenrechner/compare/v0.1.5...v0.2.0)

## v0.1.5 - 2026-09-01

### Neue Funktionen

- Die Einspeisung ins Netz wird erfasst (#47)

### Fehlerkorrekturen

- Beim Korrigieren der ältesten Ablesung fehlten Preise und Personenzahl in der Vorbelegung (#47)

Alle Änderungen im Vergleich: [v0.1.4...v0.1.5](https://github.com/larknafets/nebenkostenrechner/compare/v0.1.4...v0.1.5)

## v0.1.4 - 2026-09-01

### Neue Funktionen

- Jede Ablesung lässt sich bearbeiten und löschen, eine Übersicht listet alle Ablesungen (#41, #43, #44, #45)

### Verbesserungen

- "Neue Ablesung erfassen" und "Korrigieren" sind Buttons, "Wie wird gerechnet?" steht nur noch im Dashboard (#46)
- Die Detailansicht zeigt den Zeitraum, die Navigations-Links sind einheitlich groß

Alle Änderungen im Vergleich: [v0.1.3...v0.1.4](https://github.com/larknafets/nebenkostenrechner/compare/v0.1.3...v0.1.4)

## v0.1.3 - 2026-09-01

### Verbesserungen

- Die Formularfelder der Ablesung erlauben beliebig viele Nachkommastellen

Alle Änderungen im Vergleich: [v0.1.2...v0.1.3](https://github.com/larknafets/nebenkostenrechner/compare/v0.1.2...v0.1.3)

## v0.1.2 - 2026-09-01

### Neue Funktionen

- Der Verlauf lässt sich zwischen Euro und Verbrauch umschalten (#39)
- Ablesungen lassen sich korrigieren, das Dashboard hat einen Link, Zahlen erscheinen im deutschen Format (#34, #35, #36)

### Verbesserungen

- Der Verbrauch wird auf höchstens zwei Nachkommastellen gerundet, Euro-Beträge haben immer zwei (#37, #38, #40)
- Die Wohnungsgröße ist nicht mehr fest einprogrammiert
- Ein fester Tooltip erscheint bei Balkenstücken, die zu schmal für den Euro-Text sind

### Wartung

- Der Container läuft als root statt als nonroot-Benutzer der Distroless-Basis

Alle Änderungen im Vergleich: [v0.1.1...v0.1.2](https://github.com/larknafets/nebenkostenrechner/compare/v0.1.1...v0.1.2)

## v0.1.1 - 2026-08-29

### Neue Funktionen

- Erste veröffentlichte Version: monatliche Ablesungen erfassen und die Kosten für Strom, Heizung und Wasser auf zwei Wohnungen verteilen, als Home-Assistant-Add-on

### Wartung

- Das Add-on-Repository `larknafets/ha-addons` wird bei jedem Release automatisch aktualisiert

Alle Änderungen im Vergleich: [v0.1.0...v0.1.1](https://github.com/larknafets/nebenkostenrechner/compare/v0.1.0...v0.1.1)
