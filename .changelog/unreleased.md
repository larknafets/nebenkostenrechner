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

Keep every section, an empty one included. Do not change the headings.
-->

## Vor dem Update

**Vor dem Update:** Das Ergebnis oben auf der Abrechnung enthält jetzt den Übertrag Vorjahre, bei jeder Abrechnung mit Übertrag ändert sich die angezeigte Zahl.

## Neue Funktionen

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

## Verbesserungen

- Abrechnung: „Anzeigen“ und „Drucken“ sind jetzt blau wie die übrigen Hauptbuttons.
- In der Fixkosteneingabe steht die Einspeisung jetzt direkt nach dem Strompreis: im Formular, auf der Detailseite und im Fixkosten-CSV-Export (Strompreis, Einspeisung, Frischwasser, Abwasser). Ältere CSV-Dateien mit der alten Spaltenreihenfolge lassen sich weiter importieren (#505, #507).

## Fehlerkorrekturen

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

## Wartung

- Anmeldung: Jede Wohnung hat jetzt ein eigenes Mieter:in-Login, das Haus-Login entfällt. Die Kennwörter heißen `MIETER_WOHNUNG1_PASSWORD` und `MIETER_WOHNUNG2_PASSWORD` (Home Assistant: `mieter_wohnung1_password`, `mieter_wohnung2_password`), `MIETER_PASSWORD` und `mieter_password` werden nicht mehr gelesen, beim Start steht eine Warnung im Log. Bestehende Mieter:innen können sich nicht mehr anmelden, bis die neuen Kennwörter gesetzt sind. Ein Kennwortwechsel meldet nur diese Wohnung ab, die Cookies gelten 30 Tage ohne Widerruf. Empfohlen ist ein eigenes Kennwort je Rolle (#530, #546).
- Sicherheitsupdate: Die App wird mit Go 1.27.5 gebaut. Es schließt eine Lücke in der Standardbibliothek (GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051, GO-2026-7052).
- CSV-Import: Zahlen in älteren CSV-Dateien werden anders gelesen. Ein Wert mit Tausenderpunkt ohne Komma, z. B. „1.200“, ergibt jetzt 1,2 statt 1200, und „12.50“ ergibt 12,5 statt 1250. Dateien aus älteren Versionen vor dem Import prüfen (#520, #539).
- Datenbank: Neue Tabelle `einmalzahlungen` für die Einmalzahlung je Wohnung und Fixkosteneingabe. Beim ersten Start sichert die App die Datenbank vorher, ein Weg zurück zur alten Version führt über diese Sicherung (#557).
- Abrechnung: Das angezeigte Ergebnis jeder Abrechnung mit Übertrag Vorjahre ändert sich, weil es jetzt den Übertrag enthält (vorher nur der Saldo des Zeitraums). Es gibt keine Migration (#558).
