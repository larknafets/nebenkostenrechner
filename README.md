# Nebenkostenrechner

Web-App zur monatlichen Nebenkostenabrechnung für ein Zweifamilienhaus mit Wärmepumpe und PV-Anlage.
Sie berechnet Strom-, Heizung/Warmwasser- und Wasserkosten je Wohnung aus monatlich erfassten Zählerständen, dazu Fixkosten und Grundgebühren.
Nebenkostenabschläge werden gegengerechnet, so entsteht ein laufender Stand aus Guthaben oder Nachzahlung.
Vorausgesetzt werden Hauptzähler für die Gemeinschaft und Zwischenzähler für Wohnung 2, Wärmepumpe und Wallboxen.

<p align="center">
  <img src="docs/screenshots/hero.webp" alt="Dashboard im dunklen Design mit Jahressummen je Wohnung, Wallboxen, PV-Anlage und den Monatskosten von Wohnung 2" width="480">
</p>

## Inhalt

- [Screenshots](#screenshots)
- [Funktionen](#funktionen)
- [Berechnung](#berechnung)
- [Tech-Stack](#tech-stack)
- [Installation](#installation)
  - [Docker](#docker)
  - [Anmeldung und Rollen](#anmeldung-und-rollen)
  - [Demo-Modus](#demo-modus)
  - [Home Assistant Add-on](#home-assistant-add-on)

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

## Funktionen

- **Ablesungen:** Zählerstände einmal im Monat in einem Wizard (Strom, Wärme, Wasser) erfassen. Auch ein Teilstand ist möglich und wird später vervollständigt. Warnungen bei negativem Verbrauch und bei Ausreißern.
- **Fixkosten:** Je Monat eine Eingabe mit Kostenpositionen (Grundsteuer, Versicherung, Abfall, Grundgebühren, Wartung u. a.), Preisen, Personenzahl, Nebenkostenabschlag, Miete, Wallbox-Zuordnung, PV-Reihenfolge und optionaler Einmalzahlung.
  Die PV-Reihenfolge legt je Monat fest, wer die PV nach Wohnung 1 zuerst bekommt: Wallboxen, Wärmepumpe und Wohnung 2 in beliebiger Folge, dazu Wallbox 1 oder 2 zuerst.
  Die Jahresabrechnung nennt sie.
  Die "Zuordnung der Wallbox-Kosten" legt je Monat fest, wer die Wallboxen zahlt: "Alle zu Wohnung 1", "Je Wohnung eine" oder "Keiner Wohnung".
  Die Einmalzahlung ist ein Betrag je vermieteter Wohnung für den Monat, in dem sie gezahlt wurde (positiv eine Einzahlung der Mieter:in, negativ eine Auszahlung, leer oder 0 löscht sie), z. B. um einen Saldo aus dem Vorjahr auszugleichen.
- **Dashboard:** Jahreskarten je Wohnung (mit Wohnungsstatus, Guthaben oder Nachzahlung nur bei Vermietung, mit dem Wallbox-Anteil der Wohnung je Ladepunkt (ohne Recht für Wohnung 2 auf der Karte von Wohnung 1 als gemeinsamer Block) und, mit dem Recht "Sonderkosten (Jahreskarte)", der Zeile "Sonderkosten"), Karten für Wärmepumpe, Wallboxen (nur Kosten, die keiner Wohnung zugeordnet sind) und PV-Anlage, Monatsverlauf mit Saldo.
- **Sonderkosten:** Einzelne Rechnungen, die in keine Kostenposition passen (Reparatur, Neuanschaffung, Wartung u. a.), mit Abrechnungsmonat, Art, Betreff, Betrag und Objekt (Ganzes Haus, Wohnung 1 oder Wohnung 2), optional mit Firma, Kurzbeschreibung, Rechnungsnummer und Rechnungsdatum.
  Vermieter:innen tragen dazu "Bezahlt am" und "Für die Steuer" ein.
  Die Seite lässt sich nach Jahr, Art und Objekt filtern, ein einklappbarer Block "Summen" (zuerst eingeklappt) zeigt die Summenkarten und eine Tabelle der Rechnungsbeträge nach Art und Objekt.
  Umlegbare Einträge gehen voll in den Abrechnungsmonat ein, in Monatssumme, Jahreskarten, Saldo und Jahresabrechnung, die übrigen trägt die Vermieter:in und sie stehen nur in der Übersicht.
  Ein Eintrag mit "Schon in den Fixkosten enthalten" ist nur ein Beleg und zählt allein in der Liste und den Summen der Sonderkosten-Seite.
  Das Rechnungsdatum ändert den Abrechnungsmonat nicht.
- **Jahresabrechnung:** Nebenkostenabrechnung je Wohnung und Jahr (auch für einen Teilzeitraum), druckbar als PDF mit Anlagen.
  Umlegbare Sonderkosten stehen als Zeile "Sonderkosten" in der Kostenübersicht und als eigene Anlage 9 mit allen Einträgen der Wohnung.
- **Steuerübersicht:** Unter "Abrechnung" je Jahr, nur für Vermieter:innen: eine Arbeitshilfe zum Abtippen der Anlage V mit Einnahmen, abziehbaren Kosten und Hinweisen zu Lücken, druckbar als PDF. Sie ist keine Steuerberatung.
  Was zählt, legt "Für die Steuer" fest: je Kostenposition in den Stammdaten (mit einem Vorschlag vorbelegt, bitte prüfen) und je Sonderkosten-Eintrag (Vorgabe "Nicht abziehbar").
- **Stammdaten:** Wohnungsgrößen, Wohnungsstatus (Vermietung oder Eigennutzung), Namen und Anschriften, Heizungsgewichtung, Reihenfolge, Umlagefähigkeit und "Für die Steuer" der Kostenpositionen.
- **CSV:** Export und Import von Ablesungen, Fixkosten und Sonderkosten (Sonderkosten nur für Vermieter:innen, der Import nur, solange noch keine Sonderkosten existieren).
  Zahlen im CSV haben keinen Tausenderpunkt: Der Export schreibt sie mit Komma und allen Nachkommastellen (`2345,4321`), der Import liest Punkt oder Komma als Dezimaltrenner (`12,50` und `12.50` ergeben 12,5).
  Der Fixkosten-CSV hat am Ende die Spalten `einmalzahlung_1` und `einmalzahlung_2`, der Sonderkosten-CSV die Spalten `rechnungsdatum`, `bezahlt_am`, `steuer` und `in_fixkosten`.
  Eine ältere Datei ohne sie lässt sich weiter importieren (gespeicherte Werte bleiben), eine leere Zelle oder 0 löscht einen Wert, für eine eigengenutzte Wohnung lehnt der Import einen Wert ungleich 0 ab (Stammdaten zuerst wiederherstellen).
  Zahlen mit Tausenderpunkt (`1.234,50`), mehreren Trennern, Exponent (`1e3`), `NaN`, `Inf` oder Leerzeichen in der Zahl werden mit Zeile, Feld und Wert abgelehnt, dann wird nichts importiert.
  Alte Dateien mit Tausenderpunkt ohne Komma (`1.200`) werden als 1,2 gelesen und sind vor dem Import zu prüfen.
- **Hilfe:** Ein Fragezeichen an Auswahlen, Häkchen und berechneten Zahlen klappt beim Antippen eine kurze Erklärung auf, was sie bewirken oder wie die Zahl zustande kommt.
  Im Ausdruck erscheint keine Hilfe.
- **Rollen:** Vermieter:in, Mieter:in und nicht angemeldet mit einstellbaren Berechtigungen.
- **Demo-Modus:** Eigene Datenbank mit erfundenen Daten zum Ausprobieren.

## Berechnung

Alle Kosten werden bei jedem Aufruf live aus den Rohdaten berechnet und nicht gespeichert.
Die App erklärt die Rechnung Mieter:innen auf der Seite "Wie wird gerechnet?", die Formeln stehen dort unter "Rechenweg".

- **Strom:** Wer die PV zuerst bekommt, legt die PV-Reihenfolge des Monats fest.
  Der Netzbezug wird in umgekehrter Reihenfolge zugeteilt, der Rest geht an Wohnung 1.
  Beispiel: Bei 400 kWh Netzbezug und den Verbräuchen Wallboxen 115, Wärmepumpe 250 und Wohnung 2 190 kWh bekommt die Wärmepumpe mit der Vorgabe (Wallboxen, Wärmepumpe, Wohnung 2) 210 kWh aus dem Netz, mit "Wärmepumpe, Wohnung 2, Wallboxen" nur 95 kWh.
- **Wallboxen:** Je nach Wallbox-Zuordnung des Monats zahlt Wohnung 1 alles, jede Wohnung ihre Wallbox oder keine Wohnung.
- **Heizung/Warmwasser:** Die Wärmepumpenkosten werden nach Wärmemenge und Wohnfläche auf beide Wohnungen verteilt.
- **Wasser:** Frisch- und Abwasser nach Zählern, das Warmwasser nach Personenzahl.
- **PV:** Die Einspeisevergütung kann Wohnung 1 gutgeschrieben werden.
- **Fixkosten:** Verteilung je Position nach Wohneinheit, Flurstück, Wohnungsgröße, Personenzahl oder fest auf eine Wohnung.
- **Sonderkosten:** Eine umlegbare Rechnung fällt voll in ihren Abrechnungsmonat, bei "Ganzes Haus" verteilt nach der Berechnungslogik des Eintrags.
  Ein Eintrag mit "Schon in den Fixkosten enthalten" ist nur ein Beleg, etwa die Rechnung einer Wartung, die als Kostenposition auf die Monate verteilt ist.
  Er zählt in den Summen der Seite Sonderkosten, aber nicht in Abrechnung, Monatsübersicht, Jahreskarte und Steuerübersicht.
- **Saldo:** Abschläge minus Fixkosten, Verbrauch und umlegbare Sonderkosten, fortlaufend seit Erfassungsbeginn.

Preise und Personenzahl werden je Monat bei den Fixkosten erfasst.
Die Zählerverschachtelung, die PV-Verrechnung, die Aufteilung der Wallboxen und die Sonderfälle stehen in [docs/berechnung.md](docs/berechnung.md).

## Tech-Stack

Go, SQLite (`modernc.org/sqlite`, `database/sql`) und serverseitig gerenderte `html/template` mit etwas Vanilla-JS.
Multi-Arch-Docker-Image (`linux/amd64`, `linux/arm64`, `linux/arm/v7`), die Datenbank liegt unter `/data`.
Das Aussehen kommt von [Pico CSS](https://picocss.com) 2.1.1, eingebettet im Binary (kein CDN, kein Build-Schritt).

**Browser:** Chrome und Edge ab 105, Safari ab 15.4, Firefox ab 121 (Pico nutzt `:has()`).

## Installation

### Docker

```bash
docker run -d \
  --name nebenkostenrechner \
  -p 8080:8080 \
  -v nebenkosten-data:/data \
  ghcr.io/larknafets/nebenkostenrechner:latest
```

Danach erreichbar unter `http://localhost:8080`, Health-Check unter `/healthz`.
Die Image-Tags folgen den [Releases](https://github.com/larknafets/nebenkostenrechner/releases).

> **Hinweis:** Der Container läuft als UID/GID 65532. Ein bestehendes Volume aus einer älteren Version muss einmalig angepasst werden:
> ```bash
> docker run --rm -v nebenkosten-data:/data busybox chown -R 65532:65532 /data
> ```

| Umgebungsvariable | Default | Beschreibung |
|---|---|---|
| `DB_PATH` | `/data/nebenkosten.db` | Pfad zur SQLite-Datenbankdatei |
| `LISTEN_ADDR` | `:8080` | Listen-Adresse des HTTP-Servers |
| `VERMIETER_PASSWORD` | *(leer)* | Kennwort der Vermieter:innen. Leer = alles offen, alle sind Vermieter:innen. |
| `MIETER_WOHNUNG1_PASSWORD` | *(leer)* | Kennwort der Mieter:in von Wohnung 1. Wirkt nur zusammen mit `VERMIETER_PASSWORD`. Ohne Kennwort bietet die Anmeldung für diese Wohnung nur die Demo an. |
| `MIETER_WOHNUNG2_PASSWORD` | *(leer)* | Kennwort der Mieter:in von Wohnung 2, sonst wie `MIETER_WOHNUNG1_PASSWORD`. |

### Anmeldung und Rollen

Jede Wohnung hat ein eigenes Kennwort, ein Haus-Login gibt es nicht. `MIETER_PASSWORD` (Home Assistant: `mieter_password`) entfällt und wird nicht mehr gelesen, beim Start steht eine Warnung im Log. Bestehende Mieter:innen melden sich erst wieder an, wenn die Kennwörter je Wohnung gesetzt sind. Empfohlen ist ein eigenes Kennwort je Rolle.

"Anmelden" öffnet ein Overlay mit der Wahl der Rolle (**Mieter:in Wohnung 1**, **Mieter:in Wohnung 2**, **Vermieter:in**) und einem Kennwort.
Der Button **Demo** öffnet die gewählte Rolle ohne Kennwort auf den Demodaten.
Die Vermieter:innen dürfen alles, was nicht angemeldete Personen und Mieter:innen sehen und tun dürfen, stellen sie auf der Stammdaten-Seite unter "Berechtigungen" ein.
Die Tabelle hat die Spalten "Nicht angemeldet" und "Angemeldet" (eigene Wohnung, fremde Wohnung) und drei Gruppen: Dashboard, Beträge je Wohnung und Seiten.
Bei Wohnung 1 und Wohnung 2 gilt für Mieter:innen, ob sie ihre eigene oder eine fremde Wohnung betrachten.
Miete, Einmalzahlung und "Sonderkosten (Jahreskarte)" sehen sie höchstens für die eigene Wohnung, bei den übrigen Rechten gilt ein Häkchen für alle Angemeldeten.
Zu den Berechtigungen gehören auch "Sonderkosten ansehen" (die Seite) und "Sonderkosten erfassen" (neue Einträge anlegen), beide standardmäßig aus.
Korrigieren, Löschen sowie CSV-Export und -Import der Sonderkosten bleiben den Vermieter:innen vorbehalten.
Die App gehört nicht direkt ins Internet, sondern hinter Home Assistant Ingress oder ins Heimnetz.

### Demo-Modus

Die Rolle **Demo** braucht kein Kennwort und arbeitet in einer eigenen Datenbank (`demo.db` neben `DB_PATH`) mit 39 Monaten erfundener Daten.
Jeder Demo-Login setzt sie zurück, die echten Daten bleiben unberührt.

### Home Assistant Add-on

Das Add-on mit Ingress-Integration steht im Repository [`larknafets/ha-addons`](https://github.com/larknafets/ha-addons).
Es gibt eine Release-Variante (**Nebenkosten**) und eine **Nebenkosten (Nightly)** mit dem täglichen Stand von `main`, mit eigenen Daten.
