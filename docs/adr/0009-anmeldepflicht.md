# 9. Anmeldepflicht: ausgeloggt sieht niemand etwas, Rechte nur für Mieter:innen

## Status

Angenommen (2026-12-31). Ersetzt aus [ADR 0003](0003-rollen-und-logins.md) die offene App und die Rechte für Nicht angemeldete, aus [ADR 0007](0007-mieter-login-je-wohnung.md) die Zellen "Nicht angemeldet" und "fremde Wohnung".

## Kontext

Wer die App erreichte, sah ohne Anmeldung alles, was für "Nicht angemeldet" freigegeben war, in einer neuen Installation unter anderem eine Wohnung, die Wärmepumpe, Ablesungen und Fixkosten, und durfte Ablesungen erfassen.
Ohne Kennwort der Vermieter:innen galt jede Person als Vermieter:in.
Eine Rolle ohne Kennwort ließ sich nicht anmelden.
Und es gab mehr Rechte als nötig.

## Entscheidung

- Die Rolle ergibt sich allein aus einer gültigen Sitzung. Ohne Sitzung gibt es keine Daten der Installation und keine Änderung, auch wenn kein Kennwort gesetzt ist.
- Jede Rolle steht immer zur Wahl: mit Kennwort braucht sie das Kennwort, ohne Kennwort genügt der Knopf "Anmelden". Ein Mieter-Kennwort wirkt auch ohne das der Vermieter:innen.
- Wo ein fehlendes Kennwort kein gewolltes sein muss (die App konnte die Kennwörter nicht lesen, oder das alte `MIETER_PASSWORD` ist noch gesetzt), gibt es die betroffenen Anmeldungen ohne Kennwort nicht.
- Rechte gelten nur für angemeldete Mieter:innen, ein Häkchen je Recht. Mieter:innen sehen nur ihre eigene Wohnung und davon nur das laufende Mietverhältnis.
- "Sonderkosten ansehen", "Sonderkosten erfassen" und "Stammdaten ansehen" entfallen, beide Seiten sind den Vermieter:innen vorbehalten.
- Das Recht "Einmalzahlung" entfällt, Mieter:innen sehen die ihrer Wohnung immer.
- Das Recht "Wohnung anzeigen" entfällt: Wer als Mieter:in angemeldet ist, will die eigene Wohnung sehen. Was davon sichtbar ist, entscheidet das laufende Mietverhältnis.

## Konsequenzen

- Bruch beim Update: Wer die offene App nutzte oder ohne Anmeldung ablas, meldet sich jetzt an. Das steht im Changelog unter "Vor dem Update".
- Ohne Kennwort sind die Anmeldungen als Mieter:in für jede Person offen, die die App erreicht, auch für ehemalige Mieter:innen. Sie sehen dann das laufende Mietverhältnis. Bewusst in Kauf genommen.
- Kein neues Datenbankschema: Die gespeicherten Häkchen der entfallenen Rechte und Zellen bleiben in der Datenbank und werden nicht gelesen.
- Die Beschreibungen der Kennwörter im Home-Assistant-Add-on (`ha-addons`) sind nachzuziehen.
