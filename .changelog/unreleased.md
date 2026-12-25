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

## Neue Funktionen

- Dashboard: Die Jahreskarte zeigt je Wohnung als Bubble, ob sie „Vermietet“ ist oder in „Eigennutzung“.

## Verbesserungen

- Dashboard: Die Jahreskarte zeigt „Wallbox 1“ und „Wallbox 2“ getrennt, auch wenn Wohnung 1 beide trägt. Jeder Block zeigt auch den PV-Anteil, und Monate ohne Zuordnung stehen bei der selbst genutzten Wohnung. Fehlt dafür der Zählerwert von Wallbox 2, steht der Betrag als „Wallboxen“ oder „Nicht aufgeteilt“ mit Hinweis auf die Monate. Ist „Wallbox weiterberechnen“ aus, steht die Wallbox der vermieteten Wohnung bei der selbst genutzten. Werte, die nicht zur eigenen Karte gehören, sieht nur, wer das Recht „Wallboxen“ hat, bei der Wallbox der anderen Wohnung reicht auch das Recht für diese Wohnung.
- Dashboard: Guthaben oder Nachzahlung steht in der Jahreskarte nur noch bei Vermietung. Der Reiter „Abschlag“ im Monatsverlauf zeigt den Saldo weiter für jede Wohnung.

## Fehlerkorrekturen

- „Wie wird gerechnet?“: Die Seite beschreibt jetzt, wie die Wallbox-Kosten und die PV auf Wallbox 1 und 2 verteilt werden. Der Hinweis, die Wallboxen hätten keine Zuordnung zu den Wohnungen, ist entfallen.

## Wartung
