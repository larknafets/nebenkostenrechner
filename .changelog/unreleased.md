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

## Vor dem Update

## Neue Funktionen

- Sonderkosten: Das neue Häkchen „Schon in den Fixkosten enthalten“ macht aus einem Eintrag einen reinen Beleg, etwa bei der Rechnung einer Wartung, die schon als Kostenposition auf die Monate verteilt ist. Er bleibt in der Liste und in den Summen der Seite Sonderkosten, zählt aber nicht in Abrechnung, Monatsübersicht, Jahreskarte und Steuerübersicht. Die CSV hat dafür am Ende die Spalte `in_fixkosten` (#630).
- Hilfe: Ein Fragezeichen an Auswahlen, Häkchen und berechneten Zahlen klappt beim Antippen eine kurze Erklärung auf, was sie bewirken oder wie die Zahl zustande kommt, in Fixkosteneingabe, Stammdaten, Sonderkosten, Dashboard, Ablesung und Abrechnung. Die langen Erklärtexte unter den Feldern stehen jetzt dahinter. Berechnet wird nichts anders, im Ausdruck erscheint keine Hilfe (#634, #635, #636, #637, #638).

## Verbesserungen

- Abrechnung: Die Anlage „Sonderkosten“ steht jetzt vor den „Zählerständen“, das spart im Druck meist eine Seite. Mit Sonderkosten sind sie Anlage 8 und die Zählerstände Anlage 9.
- Abrechnung: Der Satz „Rundungsdifferenzen von wenigen Cent sind möglich.“ steht nicht mehr darauf. Bei Eigennutzung entfällt damit der Abschnitt „Hinweise“.
- Ablesung: „Stromkosten“ und „Einspeisevergütung (PV)“ haben jetzt auch ein Fragezeichen.
- Die Fragezeichen sind ein Drittel kleiner gezeichnet, die Fläche zum Antippen bleibt gleich.
- Fixkosten und Stammdaten: Kostenpositionen ohne das Häkchen „In der Abrechnung“ stehen jetzt in einem eigenen Block „Nicht im Mietvertrag vereinbart“ unter den übrigen, in der Fixkosteneingabe, in der Fixkosten-Ansicht und in den Stammdaten. Sortiert wird je Block. Berechnet wird nichts anders (#641).
- Wie wird gerechnet?: Die Seite richtet sich jetzt an Mieter:innen, mit kurzen Erklärungen, Beispielen und den Formeln eingeklappt unter „Rechenweg“. Die Regeln der Steuerübersicht stehen hinter den Fragezeichen der Steuerübersicht, die Warnungen zu Zählerständen bei der Ablesungs-Erfassung. Berechnet wird nichts anders (#633).

## Fehlerkorrekturen

- Stammdaten: Die Erklärung zu den Berechtigungen stimmt jetzt. Sie sagt, dass die Seite Sonderkosten Mieter:innen mit dem Recht für die andere Wohnung auch deren Einträge zeigt, dass einen Teilstand vervollständigt, wer Ablesungen erfassen darf, und dass nur Vermieter:innen Sonderkosten korrigieren und löschen. Bisher waren die ersten beiden Punkte falsch beschrieben und der dritte fehlte (#639).

## Wartung

- Beim ersten Start ergänzt die App die Datenbank (Schema 15) um das Häkchen „Schon in den Fixkosten enthalten“ der Sonderkosten. Vorhandene Einträge sind nicht angehakt, kein Betrag ändert sich, vor der Änderung entsteht eine Sicherung (#630).
