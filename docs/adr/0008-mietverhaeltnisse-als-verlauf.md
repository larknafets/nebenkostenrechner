# 8. Mietverhältnisse als Verlauf je Wohnung

## Status

Angenommen (2026-12-30)

## Kontext

Je Wohnung gab es nur die aktuellen Mieter:innen: Name, Zustellanschrift und "Mieter:innen seit" an der Wohnung. Beim Mieterwechsel überschrieb die neue Angabe die alte: Der Saldo lief weiter, eine Abrechnung für die Vormieter:innen trug den neuen Namen, und die neue Mieter:in sah Zeiten von vor ihrem Einzug.

## Entscheidung

Je Wohnung steht eine Liste von Mietverhältnissen in der Tabelle `mietverhaeltnisse` (Schema-Version 16): Name, Zustellanschrift, Einzugsmonat, Auszugsmonat. Ganze Monate, ein Monat gehört höchstens zu einem Mietverhältnis. Die Regeln prüft der Store in der Transaktion, die speichert. Name und Anschrift an der Wohnung gelten nur noch für die Bewohner:innen bei Eigennutzung.

Verworfen: ein Archiv der Vormieter:innen neben dem aktuellen Wert (zwei Orte für dieselbe Sache, Regeln über Zeiträume ginge nur über beide) und ein Verlauf auch des Wohnungsstatus (ein Leerstand oder eine Eigennutzung ergibt sich aus den Monaten ohne Mietverhältnis und dem heutigen Status).

## Konsequenzen

- Wer Name, Anschrift oder Einzug braucht, fragt nach einem Mietverhältnis, nicht nach der Wohnung. `store.Apartment` trägt die Werte des laufenden.
- Beim Update wird der bisherige Eintrag einer vermieteten Wohnung zum ersten Mietverhältnis, die alten Spalten werden geleert. Die Spalte `apartments.mieter_seit` bleibt und wird nur von dieser Migration gelesen.
- Ein Mietverhältnis zu löschen entfernt die Angaben der Person, gespeicherte Beträge bleiben.
- Revisit-Kriterium: Wird ein Wechsel mitten im Monat anteilig abzurechnen, reichen Monate nicht mehr.
