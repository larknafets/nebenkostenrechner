# Nebenkostenrechner

Web-App zur monatlichen Nebenkostenabrechnung für ein Zweifamilienhaus mit Wärmepumpe und PV-Anlage.
Sie berechnet Strom-, Heizung/Warmwasser- und Wasserkosten je Wohnung aus monatlich erfassten Zählerständen, dazu Fixkosten und Grundgebühren.
Nebenkostenabschläge werden gegengerechnet, so entsteht ein laufender Stand aus Guthaben oder Nachzahlung.
Vorausgesetzt werden Hauptzähler für die Gemeinschaft und Zwischenzähler für Wohnung 2, Wärmepumpe und Wallboxen.

<p align="center">
  <img src="docs/screenshots/hero.webp" alt="Dashboard im dunklen Design mit den Jahressummen je Wohnung und den Karten für Wärmepumpe, Wallboxen und PV-Anlage" width="480">
</p>

## Funktionen

- **Ablesungen:** Zählerstände monatlich in einem Wizard erfassen, auch als Teilstand, mit Warnungen bei negativem Verbrauch und Ausreißern.
  Zahlen dürfen in deutscher Schreibweise eingetragen werden (`20.678,984`).
- **Fixkosten:** Je Monat Kostenpositionen, Preise, Personenzahl, je Mietverhältnis Abschlag, Miete und Einmalzahlung, Wallbox-Zuordnung und PV-Reihenfolge.
  Positionen, die nicht im Mietvertrag vereinbart sind, stehen in einem eigenen Block.
- **Sonderkosten:** Einzelne Rechnungen wie Reparaturen, umlegbar oder von den Vermieter:innen getragen, auch als reiner Beleg.
- **Dashboard:** Jahreskarten je Wohnung, für Wärmepumpe, Wallboxen und PV-Anlage, dazu die Monatsübersicht mit Saldo. Vermieter:innen wählen auf den Jahreskarten auch frühere Mietverhältnisse.
- **Jahresabrechnung:** Je Wohnung und Mietverhältnis, auch für einen Teilzeitraum, mit Anlagen, druckbar als PDF. Für vermietete Wohnungen mit Anschreiben, Vorschlag für den neuen Nebenkostenabschlag, Verrechnung eines Guthabens und Zahlungsplan.
- **Steuerübersicht:** Arbeitshilfe zum Abtippen der Anlage V für Vermieter:innen, keine Steuerberatung.
- **Stammdaten:** Wohnungen, Mietverhältnisse je Wohnung, Namen, Anschriften, IBAN, Heizungsgewichtung, Kostenpositionen und Berechtigungen.
- **CSV:** Export und Import von Ablesungen, Fixkosten und Sonderkosten ([Regeln](docs/csv.md)).
- **Hilfe:** Fragezeichen erklären Auswahlen und berechnete Zahlen direkt an Ort und Stelle.

## Screenshots

Alle Bilder stammen aus dem [Demo-Modus](#demo-modus), die Daten sind erfunden.

| Seite | Ansichten |
|---|---|
| Dashboard | [Verbrauch](docs/screenshots/dashboard.webp), [Fixkosten](docs/screenshots/dashboard-fixkosten.webp), [Kombiniert](docs/screenshots/dashboard-kombiniert.webp), [Wohnung 2](docs/screenshots/dashboard-wohnung2.webp), [PV-Anlage](docs/screenshots/dashboard-pv-anlage.webp), [dunkles Design](docs/screenshots/dashboard-dunkel.webp) |
| Ablesungen | [Liste](docs/screenshots/ablesungen.webp), [Detail](docs/screenshots/ablesung-detail.webp), [Ablesung korrigieren](docs/screenshots/ablesung-bearbeiten.webp) |
| Fixkosten | [Liste](docs/screenshots/fixkosten.webp), [Detail](docs/screenshots/fixkosten-detail.webp), [neue Eingabe](docs/screenshots/fixkosten-neu.webp) |
| Sonderkosten | [Liste](docs/screenshots/sonderkosten.webp) |
| Stammdaten | [Stammdaten](docs/screenshots/stammdaten.webp) |
| Abrechnung | [Jahresabrechnung](docs/screenshots/abrechnung.webp), [Steuerübersicht](docs/screenshots/steuer.webp) |

## Installation

### Home Assistant Add-on

Das Add-on mit Ingress-Integration steht im Repository [`larknafets/ha-addons`](https://github.com/larknafets/ha-addons).
Es gibt **Nebenkosten** (Releases) und **Nebenkosten (Nightly)** (täglicher Stand von `main`), jeweils mit eigenen Daten.

### Docker

```bash
docker run -d \
  --name nebenkostenrechner \
  -p 8080:8080 \
  -v nebenkosten-data:/data \
  ghcr.io/larknafets/nebenkostenrechner:latest
```

Danach ist die App unter `http://localhost:8080` erreichbar, der Healthcheck unter `/healthz`.
Die Image-Tags folgen den [Releases](https://github.com/larknafets/nebenkostenrechner/releases), verfügbar für `linux/amd64`, `linux/arm64` und `linux/arm/v7`.

Der Container läuft als UID/GID 65532.
Gehört das Datenverzeichnis einem anderen Benutzer, hilft `docker run --rm -v nebenkosten-data:/data busybox chown -R 65532:65532 /data`.

| Umgebungsvariable | Default | Beschreibung |
|---|---|---|
| `DB_PATH` | `/data/nebenkosten.db` | Pfad zur SQLite-Datenbankdatei |
| `LISTEN_ADDR` | `:8080` | Listen-Adresse des HTTP-Servers |
| `VERMIETER_PASSWORD` | *(leer)* | Kennwort der Vermieter:innen. Leer: Jede Person, die die App erreicht, kann sich mit einem Klick als Vermieter:in anmelden. |
| `MIETER_WOHNUNG1_PASSWORD` | *(leer)* | Kennwort der Mieter:in von Wohnung 1. Leer: Jede Person, die die App erreicht, kann sich mit einem Klick als diese Mieter:in anmelden. Schützt nichts, solange `VERMIETER_PASSWORD` leer ist. |
| `MIETER_WOHNUNG2_PASSWORD` | *(leer)* | Kennwort der Mieter:in von Wohnung 2, sonst wie `MIETER_WOHNUNG1_PASSWORD`. |

## Anmeldung und Rollen

Die Rollen sind Vermieter:in und Mieter:in je Wohnung.
Ohne Anmeldung zeigt das Dashboard nur den Knopf "Anmelden", jede andere Seite und jedes Formular führt zur Anmeldung, auch wenn kein Kennwort gesetzt ist.
"Anmelden" öffnet die Wahl der Rolle, jede Rolle steht immer zur Wahl.
Mit gesetztem Kennwort braucht sie das Kennwort, ohne Kennwort genügt der Knopf "Anmelden".
Ohne Kennwort kann sich also jede Person, die die App erreicht, als diese Rolle anmelden, empfohlen ist ein eigenes Kennwort je Rolle.
Ein Mieter-Kennwort schützt nichts, solange die Vermieter-Rolle ohne Kennwort ist.
Eine Anmeldung hält 30 Tage und gilt nur, solange das Kennwort ihrer Rolle dasselbe ist.
Konnte das Add-on die Kennwörter nicht vom Home-Assistant-Supervisor lesen, gibt es bis zum Neustart keine Anmeldung ohne Kennwort.
Ist noch das alte, nicht mehr gelesene `MIETER_PASSWORD` gesetzt, gibt es keine Mieter-Anmeldung ohne Kennwort.

Vermieter:innen dürfen alles und stellen in den Stammdaten unter "Berechtigungen" ein, was angemeldete Mieter:innen sehen und tun dürfen.
Mieter:innen sehen nur ihre eigene Wohnung, von der anderen nichts.
Die eigene Wohnung und ihre Einmalzahlungen brauchen kein eigenes Recht: Sie stehen auf dem Dashboard und, wenn "Fixkosten sehen" angehakt ist, bei den Fixkosten.
Sonderkosten, Stammdaten und Abrechnung gibt es nur für Vermieter:innen.
Ihnen vorbehalten sind auch Fixkosten erfassen, ändern und löschen, vollständige Ablesungen korrigieren, Ablesungen löschen sowie CSV-Export und -Import.

Zusätzlich zu den Berechtigungen gilt eine Sichtgrenze:
Angemeldete Mieter:innen sehen nur das laufende Mietverhältnis ihrer Wohnung.
Aus Monaten vor dessen Einzugsmonat sehen sie nichts, weder von der Wohnung noch vom ganzen Haus, nach einem eingetragenen Auszug keine späteren Monate der Wohnung.
Hat ihre Wohnung kein laufendes Mietverhältnis, auch wenn nie eines eingetragen war, sehen sie keine Monatswerte.
Ablesungen erfassen geht auch ohne laufendes Mietverhältnis, wenn "Ablesungen erfassen" angehakt ist.

Die Sichtgrenze gilt auch für die Ablesungen, erfassen lässt sich aber weiter jeder Monat, etwa die Übergabeablesung.
Liegt die gespeicherte Ablesung vor der Grenze, erscheint danach die Liste mit der Meldung, dass gespeichert wurde.
Im Erfassungsformular stehen die vorigen Zählerstände als Vergleichswerte, auch die von vor dem Einzug.
Ein offener Teilstand von davor lässt sich mit dem Recht zum Ablesen fertig ausfüllen und zeigt dabei seine eingetragenen Zählerstände, sein Datum und seinen Abrechnungsmonat.

Die App gehört nicht direkt ins Internet, sondern hinter Home Assistant Ingress oder ins Heimnetz.

### Demo-Modus

Der Button **Demo** öffnet die gewählte Rolle ohne Kennwort mit 39 Monaten erfundener Daten.
Sie liegen in einer eigenen Datenbank (`demo.db` neben `DB_PATH`), jeder Demo-Login setzt sie zurück.

## Daten

Vor einer Umstellung der Datenbank beim Update sichert die App sie selbst, als Datei `nebenkosten.db.vor-schema-…` daneben.
Eine eigene Sicherung ersetzt das nicht.

Für den Update-Hinweis auf dem Dashboard fragt die App bei GitHub nach der neuesten Version.

## Berechnung

Alle Kosten werden bei jedem Aufruf aus den erfassten Daten berechnet und nicht gespeichert.
Mieter:innen erklärt die App die Rechnung auf der Seite "Wie wird gerechnet?".
Berechnungslogik, PV-Kaskade, Wallboxen und Sonderfälle stehen in [docs/berechnung.md](docs/berechnung.md).

## Technik

Go, SQLite (`modernc.org/sqlite`), serverseitig gerenderte `html/template` mit etwas Vanilla-JS.
Das Aussehen kommt von [Pico CSS](https://picocss.com) 2.1.1, eingebettet im Binary (kein CDN, kein Build-Schritt).

**Browser:** Chrome und Edge ab 105, Safari ab 15.4, Firefox ab 121.
