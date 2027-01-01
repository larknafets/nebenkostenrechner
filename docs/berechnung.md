# Berechnung: Verteilung, Zähler, PV-Kaskade und Sonderfälle

Technische Ergänzung zur Seite "Wie wird gerechnet?" in der App, die sich an Mieter:innen richtet. Die Rechnung steht in `internal/calc`.

## Verteilung im Überblick

- **Strom:** Der Netzbezug wird nach der PV-Reihenfolge des Monats zugeteilt, siehe unten.
- **Wallboxen:** Je nach Wallbox-Zuordnung des Monats zahlt Wohnung 1 alles, jede Wohnung ihre Wallbox oder keine Wohnung.
- **Heizung/Warmwasser:** Die Stromkosten der Wärmepumpe werden nach Wärmemenge und Wohnfläche verteilt, in den Stammdaten wählbar 70/30 (Vorgabe), 60/40 oder 50/50.
- **Wasser:** Frisch- und Abwasser nach Zählern, das Warmwasser nach Personenzahl. Abwasser ist so viel wie Frischwasser.
- **Einspeisevergütung:** Sie kann je Monat Wohnung 1 gutgeschrieben werden.
- **Fixkosten:** Je Position nach Wohneinheit, Flurstück, Wohnungsgröße, Personenzahl oder fest auf eine Wohnung.
- **Sonderkosten:** Eine umlegbare Rechnung fällt voll in ihren Abrechnungsmonat, bei "Ganzes Haus" verteilt nach der beim Eintrag gewählten Berechnungslogik. Ein Eintrag mit "Schon in den Fixkosten enthalten" ist nur ein Beleg: Er zählt in den Summen der Seite Sonderkosten, aber nicht in Abrechnung, Monatsübersicht, Jahreskarte und Steuerübersicht.
- **Jahresabrechnung:** Jedes Mietverhältnis eines Jahres wird einzeln abgerechnet, mit den Regeln der Vermietung auch bei heutiger Eigennutzung. Ihr Zeitraum sind die Monate des Jahres, die im Mietverhältnis und in der Erfassung liegen. Die interne Übersicht bei Eigennutzung zählt die Monate außerhalb der Mietverhältnisse.
- **Dashboard:** Es zählt dieselben Posten wie die Jahresabrechnung: Kostenpositionen nur mit "In der Abrechnung", den Strom einer vermieteten Wohnung nur, wenn er weiterberechnet wird. Eine vermietete Wohnung zählt erst ab dem Einzugsmonat ihres Mietverhältnisses, auf dem Dashboard wie in der Abrechnung. Die Jahreskarte zählt die Monate des Mietverhältnisses zum gewählten, ohne Wahl zum neuesten Monat; gehört dieser Monat zu keinem, nennt sie das statt der Beträge. Vermieter:innen können stattdessen ein Mietverhältnis oder "Alle Monate zusammen" wählen (siehe **Kartenwahl** im [Glossar](../GLOSSARY.md)). Die Monatsübersicht behält alle Monate. Die Monate eines Mietverhältnisses zählen auch bei heutiger Eigennutzung mit den Regeln der Vermietung. Den nicht vereinbarten Betrag nennt die Jahreskarte nur den Vermieter:innen, nachrichtlich.
- **Steuerübersicht, Hinweise:** Fehlende Miete und fehlende Fixkosteneingabe nennt sie nur für Monate eines Mietverhältnisses, Leerstand zählt nicht. Miete oder Abschlag außerhalb eines Mietverhältnisses nennt sie eigens. Eine Wohnung ohne jedes Mietverhältnis zählt mit allen Monaten, wenn sie heute vermietet ist oder im Jahr vermietet war.
- **Saldo:** Abschläge minus Fixkosten, Verbrauch und umlegbare Sonderkosten, fortlaufend seit Erfassungsbeginn. Jedes Mietverhältnis hat seinen eigenen Saldo, der mit seinem ersten Monat bei 0 beginnt und mit seinem letzten endet. Leerstandsmonate haben keinen, die Monate der Eigennutzung außerhalb der Mietverhältnisse führen zusammen einen. Fixkosten, Abschlag und Verbrauch eines Monats zählen erst mit dessen Fixkosteneingabe. Die Jahresabrechnung übernimmt den Stand aus den Jahren davor als Übertrag.

Preise und Personenzahl werden je Monat bei den Fixkosten erfasst.

## Zählerverschachtelung

```
Zähler
├─ Strom
│  ├─ Netzbezug Gesamt (strom_gesamt)       ← vom Netz bezogen, NETTO nach PV-Eigenverbrauch
│  ├─ Wohnung 2 (strom_wohnung2)            ← Unterzähler, ROHER Verbrauch (vor PV-Abzug)
│  ├─ Wärmepumpe (strom_waermepumpe)        ← Unterzähler, ROHER Verbrauch (vor PV-Abzug)
│  ├─ Wallboxen (strom_wallbox)             ← Unterzähler, ROHER Verbrauch (vor PV-Abzug)
│  │  ├─ Wallbox Wohnung 1                  ← optional, nur zur Kontrolle
│  │  └─ Wallbox Wohnung 2                  ← optional, bestimmt bei "Je Wohnung eine" den Anteil von Wohnung 2
│  └─ Einspeisung (strom_einspeisung)       ← PV-Überschuss ins Netz
├─ Wärme
│  ├─ Wohnung 1 (waerme_wohnung1)           ← Wärmemengenzähler
│  └─ Wohnung 2 (waerme_wohnung2)           ← Wärmemengenzähler
└─ Wasser
   ├─ Gesamt (wasser_gesamt)
   ├─ Wohnung 2 (wasser_wohnung2)
   └─ Warmwasseraufbereitung (wasser_warmwasseraufbereitung)
```

Wohnung 1 hat beim Strom **keinen eigenen Zähler**, ihr Verbrauch ergibt sich als Rest der Zuteilungskaskade.
Beim Wasser bekommt sie den Gesamtzähler minus Wohnung 2 minus Warmwasseraufbereitung, dazu ihren Anteil am Warmwasser.

## PV-Verrechnungskaskade

Wer die PV zuerst bekommt, legt die **PV-Reihenfolge** der Fixkosteneingabe je Monat fest: eine Reihenfolge von Wallboxen, Wärmepumpe und Wohnung 2 (Vorgabe in dieser Folge, eine neue Eingabe übernimmt die der letzten). Wohnung 1 steht fest ganz oben. Der Netzbezug wird in umgekehrter PV-Reihenfolge zugeteilt: Stufe 1 ist, wer die PV zuletzt bekommt (P3), den Rest bekommt Wohnung 1.

```
Netzbezug Gesamt (netto)
        │
        ▼
   Stufe 1: P3 (bekommt die PV zuletzt)
   Anteil = min(Netzbezug, Verbrauch P3)        aus PV = max(0, Verbrauch P3 − Anteil)
        │  Rest1 = Netzbezug − Anteil
        ▼
   Stufe 2: P2
   Anteil = min(Rest1, Verbrauch P2)            aus PV = max(0, Verbrauch P2 − Anteil)
        │  Rest2 = Rest1 − Anteil
        ▼
   Stufe 3: P1 (bekommt die PV nach Wohnung 1 zuerst)
   Anteil = min(Rest2, Verbrauch P1)            aus PV = max(0, Verbrauch P1 − Anteil)
        │  Rest3 = Rest2 − Anteil
        ▼
   Wohnung 1 = Rest3
   (der verbleibende Netzbezug, kein eigener Zähler, ihre PV-Menge ist nicht sichtbar)
```

**Kernidee:** Jede Stufe bekommt ihren vollen Verbrauch abgerechnet, solange Netzbezug da ist. Reicht er nicht, deckt die PV die Lücke (angezeigt als "davon aus PV", kostet nichts). Was nach allen Stufen übrig bleibt, ist die Strom-Kostenposition von Wohnung 1. Wie viel PV sie bekommt, ist nicht messbar, ihr Wallbox-Anteil steht in der Wallbox-Position. Die PV-Reihenfolge gilt für alle Ablesungen des Monats.

Beispiel: Bei 400 kWh Netzbezug und den Verbräuchen Wallboxen 115, Wärmepumpe 250 und Wohnung 2 190 kWh bekommt die Wärmepumpe mit der Vorgabe (Wallboxen, Wärmepumpe, Wohnung 2) 210 kWh aus dem Netz, mit "Wärmepumpe, Wohnung 2, Wallboxen" nur 95 kWh.

## Wallboxen je Wohnung

Verbrauch Wallbox 2 ist, was ihr Zähler zeigt, mindestens 0 und höchstens der Zwischenzähler "Wallboxen", Wallbox 1 ist der Rest. Die Wahl "Welche Wallbox zuerst?" der Fixkosteneingabe legt je Monat fest, welche Box die PV zuerst bekommt (Vorgabe Wallbox 1), die andere bekommt den Netzstrom der Wallboxen zuerst, höchstens so viel, wie sie verbraucht hat.

Wer zahlt, legt die "Zuordnung der Wallbox-Kosten" der Fixkosteneingabe je Monat fest, für Dashboard und Jahresabrechnung, egal ob die Wohnung vermietet ist: "Alle zu Wohnung 1" (die Einzelzähler bestimmen die Kosten dann nicht), "Je Wohnung eine" (Vorgabe ohne frühere Eingabe) oder "Keiner Wohnung".

```
PV_Wallboxen = Verbrauch(strom_wallbox) - Wallbox_Anteil_kWh

Wallbox 1 bekommt die PV zuerst:
W2_Netz = min(max(Verbrauch(Wallbox 2), 0), Wallbox_Anteil_kWh)
W2_PV   = min(PV_Wallboxen, max(Verbrauch(Wallbox 2) - W2_Netz, 0))
W1_Netz = Wallbox_Anteil_kWh - W2_Netz
W1_PV   = PV_Wallboxen - W2_PV

Wallbox 2 bekommt die PV zuerst:
W2      = min(max(Verbrauch(Wallbox 2), 0), max(Verbrauch(strom_wallbox), 0))
W1      = Verbrauch(strom_wallbox) - W2
W1_Netz = min(W1, Wallbox_Anteil_kWh)
W1_PV   = max(W1 - W1_Netz, 0)
W2_Netz = Wallbox_Anteil_kWh - W1_Netz
W2_PV   = PV_Wallboxen - W1_PV
```

Beispiel: 115 kWh an den Wallboxen, davon 43 kWh aus dem Netz, Wallbox 2 zeigt 46 kWh. "Wallbox 1 zuerst": Wallbox 2 hat 43 kWh Netz und 3 kWh PV, Wallbox 1 0 kWh Netz und 69 kWh PV. "Wallbox 2 zuerst": Wallbox 1 hat 43 kWh Netz und 26 kWh PV, Wallbox 2 0 kWh Netz und 46 kWh PV.

## Zählerstände in der Jahresabrechnung

Verbrauchsübersicht und Anlage "Zählerstände" einer vermieteten Wohnung zeigen nur die Zähler, die in mindestens einem Monat des Zeitraums in einen Betrag dieser Wohnung eingehen: direkt, über einen Anteil oder über die PV-Verrechnungskaskade.

- Immer: Strom gesamt, Wärmepumpe, Warmwasser, die Wärmemengenzähler beider Wohnungen und der Wasserzähler Wohnung 2. "Wasser gesamt" nur bei Wohnung 1.
- Der Einspeisezähler nur, wenn die Abrechnung eine PV-Gutschrift enthält.
- Zwischenstromzähler Wohnung 2 und Wallboxen: wenn die Wohnung sie zahlt, oder wenn sie in der Kaskade vor etwas stehen, das sie zahlt. Das hängt von der PV-Reihenfolge und von "Stromverbrauch weiterberechnen" ab.
- Einzelzähler der Wallboxen nach der "Zuordnung der Wallbox-Kosten":

| Zuordnung | Abrechnung Wohnung 1 | Abrechnung Wohnung 2 |
|---|---|---|
| Alle zu Wohnung 1 | Wallbox 1 und 2, beide fett | keine |
| Je Wohnung eine | Wallbox 1 fett, Wallbox 2 normal | nur Wallbox 2, fett |
| Keiner Wohnung | keine | keine |

Fehlt bei "Je Wohnung eine" der Stand von Wallbox 2, zählt der Monat wie "Keiner Wohnung". Wechselt die Zuordnung, genügt ein Monat.

Fett ist ein Zähler nur, wenn sein Verbrauch der Wohnung eigene Kosten zuordnet. Die interne Übersicht bei Eigennutzung zeigt alle Zähler.

## Sonderfälle

**Strom**

- Kein Netzbezug (PV-Überschuss): Alle Stromkosten sind 0, solange kein Unterzähler rückwärts läuft.
- Läuft ein Unterzähler rückwärts, ist sein Anteil negativ. Die App warnt bei der Eingabe, rechnet aber weiter.

**Wallboxen**

- Läuft der Zwischenzähler rückwärts, geht sein negativer Netzbezug-Anteil an die Box, die den Netzstrom zuerst bekommt.
- Für Wallbox 2 braucht es den Zählerstand in dieser und in der vorherigen Ablesung. Fehlt er bei "Je Wohnung eine", wird der Betrag dieser Ablesung keiner Wohnung berechnet, die Vermieter:innen sehen die Warnung "Zählerwert Wallbox 2 fehlt". Fehlt er nur in einzelnen Monaten einer Jahresabrechnung, nennt die Warnung über der Abrechnung diese Monate bei jeder Zuordnung, denn dort wirkt die Wahl, welche Wallbox die PV zuerst bekommt, nicht.
- Weicht die Summe beider Einzelzähler vom Zwischenzähler ab, gilt der Zwischenzähler, die Abweichung landet bei Wallbox 1. Ab mehr als 5 % oder 2 kWh (der größere Wert zählt) gibt es einen Hinweis.
- Bei "Alle zu Wohnung 1" zeigt die Karte von Wohnung 1 trotzdem beide Ladepunkte, wenn der Zählerstand von Wallbox 2 da ist, Mieter:innen von Wohnung 1 sehen sie nur gemeinsam als "Wallboxen".

**Verteilung**

- Sind beide Wärmemengen 0 (zum Beispiel Sommer, die Wärmepumpe lief nur für Warmwasser), wird der Wärme-Teil je zur Hälfte verteilt.
- Sind beide Personenzahlen 0 (leere Felder, Leerstand), wird nach Personen je zur Hälfte verteilt, beim Warmwasser wie bei den Fixkosten.
- Dasselbe gilt für Flurstück und Wohnungsgröße bei den Fixkosten, wenn beide Werte 0 sind.

**Sonderkosten**

- "Je Anzahl Personen" braucht die Fixkosteneingabe des Abrechnungsmonats, ohne sie zählt der Eintrag nirgends.
- Für Vermieter:innen und mit dem Recht "Sonderkosten sehen" zeigt die Jahreskarte auch, was die Vermieter:in trägt, bei "Ganzes Haus" je Wohnung die Hälfte.

## Vorschlag Nebenkostenabschlag

Die Seite Abrechnung schlägt der Vermieter:in für eine vermietete Wohnung den monatlichen Nebenkostenabschlag vor. Grundlage ist das letzte abgeschlossene Jahr: Ein Jahr zählt ab seinem 31.12. als abgeschlossen, und für seinen Dezember sind Ablesung und Fixkosteneingabe erfasst.

**Monate vor dem Einzug.** Sind die Mieter:innen erst im Lauf des Jahres eingezogen, zählt für die fehlenden Monate der Verbrauch eines passenden Monats desselben Jahres:

| fehlt | genommen wird |
|---|---|
| Januar, Februar | Dezember |
| März | November |
| April | Oktober |
| Mai | September |
| Juni, Juli | August |

Liegt auch dieser Monat vor dem Einzug, zählt, was in ihm im Haus gemessen wurde. Fehlt August, September, Oktober oder November, gilt das für denselben Monat. Die Tabelle auf der Seite kennzeichnet beides.

**Erstes Erfassungsjahr.** Der Monat der ersten Ablesung zählt als eigener Monat, wenn spätere Ablesungen in ihm einen Verbrauch messen. Hat der August keinen Verbrauch, weil er vor der Erfassung liegt oder nur die erste Ablesung enthält, steht der September für Juni, Juli und August ein, auch wenn er dann mehr als einen Monat umfasst.

**Hinweise.** Stammen Monate von vor dem Einzug, nennt die Seite sie. Waren für diese Monate 0 Personen erfasst, fällt der Vorschlag zu niedrig aus. Waren es weniger oder mehr Personen als heute, kann er zu niedrig oder zu hoch ausfallen.

**Was ein Monat kostet.** Die gemessenen Mengen des Monats, gerechnet mit Preisen, Fixkosten und Personenzahl aus der Fixkosteneingabe für Januar des Folgejahres, falls es sie gibt, sonst aus der neuesten, dann weist die Seite darauf hin. Es zählt, was die Jahresabrechnung zählt, aber ohne Sonderkosten.

**Betrag.** Die Summe der zwölf Monate geteilt durch 12, aufgerundet auf volle Euro.

**Ab wann.** Der Startmonat folgt aus dem Zahlungsplan (unten), also aus dem Ergebnis der Jahresabrechnung samt Übertrag Vorjahre, nicht aus einem Saldo bis zum neuesten erfassten Monat. Wählbar ist er bei der Abrechnung des laufenden Mietverhältnisses, sonst nennt die Seite nur den Betrag. Eine Nachzahlung ist in den Betrag nicht eingerechnet.

Fehlt ein benötigter Monat, nennt die Seite ihn und zeigt keine Zahl. Benötigt wird auch die Ablesung des Monats davor, sonst enthielte ein Monat den Verbrauch von zweien. Gespeichert oder geändert wird nichts.

## Verrechnung und Zahlungsplan

Ein Guthaben aus dem zuletzt abgeschlossenen Jahr wird mit den nächsten Nebenkostenabschlägen verrechnet. Das gilt nur für die Jahresabrechnung eines Mietverhältnisses über seinen ganzen Zeitraum. Verrechnet wird das Ergebnis samt Übertrag Vorjahre.

**Bisheriger Abschlag.** Der letzte im Abrechnungszeitraum erfasste Nebenkostenabschlag über 0 €. Einträge des Folgejahres zählen nicht. Gibt es keinen, wird nichts verrechnet.

**Zeitraum.** Zwölf Monate ab dem Monat nach dem Druckdatum. Wird im Januar nach dem Abrechnungsjahr gedruckt, schon ab diesem Januar.

**Monate mit 0 €.** Solange das Guthaben einen ganzen Monat des bisherigen Abschlags deckt, ist in diesem Monat nichts zu zahlen. Danach gilt der bisherige Abschlag, der Rest geht mit dem Übertrag in die nächste Abrechnung. Deckt das Guthaben alle zwölf Monate, sind alle zwölf 0 €. Deckt es keinen, gibt es ohne neuen Abschlag keinen Zahlungsplan.

**Neuer Abschlag.** Mit dem Häkchen (nur mit Vorschlag und laufendem Mietverhältnis, Betrag in ganzen Euro) ist der früheste Startmonat der erste Planmonat plus n, wobei n das Guthaben geteilt durch den neuen Betrag ist, abgerundet. Bis dahin sind 0 € zu zahlen. Bei einem später gewählten Startmonat gilt davor der bisherige Abschlag: 0 €, solange das Guthaben einen ganzen Monat davon deckt, danach der bisherige Betrag. Deckt das Guthaben alle Planmonate, ist der Startmonat der letzte.

| Guthaben | bisher | Druck | Zahlungen | Rest |
|---|---|---|---|---|
| 450 € | 300 € | Januar | Januar 0 €, ab Februar 300 € | 150 € |
| 450 € | 300 €, neu 200 € | Januar | Januar und Februar 0 €, ab März 200 € | 50 € |
| 450 € | 300 €, neu 200 € ab April | Januar | Januar 0 €, Februar und März 300 €, ab April 200 € | 150 € |

**Auszug.** Endet das Mietverhältnis vor dem ersten Planmonat, wird das Guthaben ausgezahlt. Endet es später, endet der Plan mit dem Auszugsmonat.

## Rundung und Nachkommastellen

- Jede Kostenposition wird einzeln je Wohnung kaufmännisch auf Cent gerundet, erst nach der Rechnung mit float-Genauigkeit. Summen können deshalb um Cent abweichen.
- Zwei Aufteilungen gehen auf den Cent auf: Bei den Wallboxen ("Je Wohnung eine") bekommt Wohnung 1 den Betrag beider Boxen minus den von Wohnung 2, bei Sonderkosten für "Ganzes Haus" bekommt Wohnung 2 den Betrag minus den von Wohnung 1.
- Zählerstände gehen mit allen Nachkommastellen in die Rechnung ein. Die Anzeige rundet Zählerstände auf höchstens 3 Stellen, Mengen je nach Stelle auf 0, 2 oder 3. Der CSV-Export schreibt alle Nachkommastellen.
