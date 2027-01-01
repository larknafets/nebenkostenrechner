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
- Die Jahresabrechnung einer vermieteten Wohnung lässt sich verschicken, mit Anschreiben, Verrechnung eines Guthabens und neuem Nebenkostenabschlag. Berechnete Kosten und Fixkosteneingabe bleiben unverändert (#705, #706, #707)
- Die Abrechnung beginnt mit einem Anschreiben fürs DIN-lang-Fensterkuvert in Sie oder du, gedruckt trägt jede Seite eine Seitenzahl (#705)
- Ein vorausgewähltes Häkchen auf der Seite Abrechnung kündigt den neuen Nebenkostenabschlag mit änderbarem Betrag und Startmonat an, dazu kommen die Anlagen "Hochrechnung der zwölf Monate" und "Zahlungsplan Nebenkostenabschlag". Gespeichert wird von der Auswahl nichts (#707)
- Ein Guthaben aus dem zuletzt abgeschlossenen Jahr wird mit den nächsten Abschlägen verrechnet: Das Anschreiben nennt die Monate mit 0 €, der Anhang bekommt die Anlage "Zahlungsplan Nebenkostenabschlag" über zwölf Monate. Nach einem Auszug bittet das Anschreiben stattdessen um die Kontoverbindung (#706)

## Verbesserungen
- Der Vorschlag Nebenkostenabschlag erklärt, warum der neue Betrag ab einem bestimmten Monat gilt: Unter der Auswahl steht die Rechnung, und sie zählt mit dem Ergebnis der Jahresabrechnung samt Übertrag Vorjahre (#700)

## Fehlerkorrekturen
- Die Abrechnung zeigt in Verbrauchsübersicht und Zählerständen nur noch die Zähler, die in die Rechnung der Wohnung eingehen, und fett nur die mit eigenen Kosten. Vorher standen dort auch fremde Zählerstände, und eine Wallbox erschien fett, die der Wohnung nie zugeordnet war (#701)

## Wartung
- Neue freiwillige Felder in den Stammdaten: Anrede und Vornamen je Mietverhältnis, Telefon und E-Mail der Vermieter:innen. Die Datenbank wird beim Start automatisch angepasst (#705)
