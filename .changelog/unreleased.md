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

## Verbesserungen
- Der Vorschlag Nebenkostenabschlag erscheint schon am 31.12., wenn der Dezember erfasst ist, und erinnert an die Fixkosten für Januar, solange sie fehlen (#698)
- Eine Ablesung lässt sich auf jeder Seite speichern, nicht erst auf der letzten (#698)

## Fehlerkorrekturen
- Die Detailansicht der Fixkosten zeigt die Spalte „Miete“ nur noch denen, die die Miete einer der gezeigten Wohnungen sehen dürfen (#698)
- Beim Einzug im Monat der ersten Ablesung verlangt die Abrechnung jetzt die Fixkosteneingabe für diesen Monat. Bisher fiel der Monat ohne Eingabe stillschweigend weg (#698)
- Im ersten Erfassungsjahr nennt die Abrechnung richtig, ab welchem Monat Fixkosten und Vorauszahlungen zählen (#698)
- Auch nach dem ersten, angebrochenen Erfassungsjahr gibt es einen Vorschlag Nebenkostenabschlag: Der Monat der ersten Ablesung zählt, und ein September steht für den fehlenden August ein (#698)
- Die Badges (etwa „unvollständig“) sind überall gleich groß und sitzen mittig zum Text (#698)
- Zahlen in deutscher Schreibweise werden richtig gelesen: Bisher wurde in der Ablesung aus `20.678,984` still 20,678984 und bei den Sonderkosten aus `12.50` der Betrag 1.250 €. War ein Punkt vermutlich als Tausenderpunkt gemeint, fragt die Ablesung nach (#698)

## Wartung
- Beginnt ein Mietverhältnis im Monat der ersten Ablesung und fehlt dafür die Fixkosteneingabe, lässt sich das Jahr erst nach dem Nachtragen abrechnen (#698)
