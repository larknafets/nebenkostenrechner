# 7. Mieter:in-Login je Wohnung, Matrix mit eigener und fremder Wohnung

## Status

Angenommen (2026-12-25). Ergänzt [ADR 0003](0003-rollen-und-logins.md): Das Mieter-Login für das ganze Haus entfällt.

## Kontext

ADR 0003 kennt ein Mieter-Login für das ganze Haus. Beide Mietparteien melden sich damit gleich an und sehen dasselbe, auch die Daten der anderen Wohnung (Zähler, Kosten, Personen, Sonderkosten). Die Berechtigungsmatrix kann das nicht trennen, weil ihr Häkchen für "Mieter" nur die Rolle kennt, nicht die Wohnung.

## Entscheidung

- Jede Mieter:in-Anmeldung gehört zu genau einer Wohnung ("Mieter:in Wohnung 1", "Mieter:in Wohnung 2"). Das Haus-Login entfällt.
- Kennwörter je Wohnung: `MIETER_WOHNUNG1_PASSWORD` und `MIETER_WOHNUNG2_PASSWORD` (Home Assistant: `mieter_wohnung1_password`, `mieter_wohnung2_password`). Ohne Kennwort fehlt die Wohnung in der Anmeldung. Wie bisher gelten sie nur zusammen mit `VERMIETER_PASSWORD`.
- Ein Browser hat genau eine Rolle, jede neue Anmeldung ersetzt die bisherige. Ein Kennwortwechsel meldet nur diese Wohnung ab, die Cookies gelten 30 Tage ohne Widerruf.
- Die Matrix unterscheidet bei **Wohnungs-Rechten** (Wohnung 1, Wohnung 2) drei Zellen: Nicht angemeldet, Angemeldet mit eigener Wohnung, Angemeldet mit fremder Wohnung. **Haus-Rechte** (alle übrigen) haben zwei Zellen: Nicht angemeldet und ein Häkchen für alle Angemeldeten, die Unterspalte "fremde Wohnung" ist ein Strich.
- Miete und Einmalzahlung sind Wohnungs-Rechte ohne Zelle "fremde Wohnung" (Owner-Entscheidung vom 25.12.2026): Geld zwischen Vermieter:innen und einer Mieterpartei geht die andere nicht an. Ein früher gespeichertes Häkchen wird nicht gelesen. "Eigene Wohnung" ist vorbelegt an.
- Daten, die genau einer Wohnung gehören, erscheinen nur, wenn die Rolle diese Wohnung sehen darf, auf jeder Seite und bei Schreibzugriffen. Die "fremde Wohnung" erweitert nur, was jemand sieht, nie, was er schreibt: Mieter:innen schreiben nur für das Haus und die eigene Wohnung.
- Die gespeicherten Häkchen der Rolle `mieter` gehen einmalig über: Haus-Rechte in "Angemeldet", Wohnungs-Rechte mit demselben Wert in "eigene" und "fremde Wohnung" (die Miete nur in "eigene"). Ohne gespeicherte Werte gilt neu: eigene Wohnung an, fremde aus.
- Es gibt keinen Alias für `MIETER_PASSWORD`. Die alte Variable wird nicht gelesen, beim Start steht eine Warnung im Log.

## Konsequenzen

- Bruch beim Update: Bestehende Mieter:innen können sich nicht mehr anmelden, bis die neuen Kennwörter gesetzt sind. Das steht im Changelog unter "Wartung" und in der Add-on-Dokumentation.
- Die Namen der Variablen und Optionen sind von außen sichtbar und nur mit einem weiteren Bruch änderbar, deshalb ein ADR. Die Optionen im Add-on (`ha-addons`) sind nachzuziehen.
- Empfohlen ist ein eigenes Kennwort je Rolle, damit ein Kennwortwechsel nur eine Rolle abmeldet und keine Mietpartei das Kennwort der anderen kennt.
- Der Zugriff (`Zugriff`) trägt die Wohnung des Logins, `Sichtbar` und `Darf` entscheiden je Beziehung zur Wohnung der Karte oder Zeile.
- Die Kennwörter bleiben einfache gemeinsame Geheimnisse je Wohnung ohne Benutzerkonten.

## Nachtrag: Anmeldepflicht

Die Zellen "Nicht angemeldet" und "fremde Wohnung" und die Bindung an `VERMIETER_PASSWORD` entfallen, siehe [ADR 0009](0009-anmeldepflicht.md).
