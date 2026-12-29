# Berechnung: Zähler, PV-Kaskade und Sonderfälle

Technische Ergänzung zur Seite "Wie wird gerechnet?" in der App, die sich an Mieter:innen richtet. Die Rechnung steht in `internal/calc`.

## Zähler-Verschachtelung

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

Wohnung 1 hat beim Strom **keinen eigenen Zähler**, ihr Verbrauch ergibt sich als Rest der Kaskade.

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
   (der verbleibende Netzbezug, kein eigener Zähler und kein sichtbarer PV-Anteil)
```

## Wallboxen je Wohnung

Verbrauch Wallbox 2 ist, was ihr Zähler zeigt, mindestens 0 und höchstens der Zwischenzähler "Wallboxen", Wallbox 1 ist der Rest. Die Wahl "Welche Wallbox zuerst?" der Fixkosteneingabe legt je Monat fest, welche Box die PV zuerst bekommt (Vorgabe Wallbox 1), die andere bekommt den Netzstrom der Wallboxen zuerst, höchstens so viel, wie sie verbraucht hat.

Wer zahlt, legt die "Zuordnung der Wallbox-Kosten" der Fixkosteneingabe je Monat fest, für Dashboard und Jahresabrechnung, egal ob die Wohnung vermietet ist: "Alle zu Wohnung 1", "Je Wohnung eine" (Vorgabe ohne frühere Eingabe) oder "Keiner Wohnung".

## Sonderfälle

**Strom**

- Kein Netzbezug (PV-Überschuss): Alle Stromkosten sind 0.
- Läuft ein Unterzähler rückwärts, ist sein Anteil negativ. Die App warnt bei der Eingabe, rechnet aber weiter.

**Wallboxen**

- Läuft der Zwischenzähler rückwärts, geht sein negativer Netzbezug-Anteil an die Box, die den Netzstrom zuerst bekommt.
- Für Wallbox 2 braucht es den Zählerstand in dieser und in der vorherigen Ablesung. Fehlt er bei "Je Wohnung eine", wird der Betrag dieser Ablesung keiner Wohnung berechnet, die Vermieter:innen sehen die Warnung "Zählerwert Wallbox 2 fehlt". Fehlt er nur in einzelnen Monaten einer Jahresabrechnung, nennt die Warnung über der Abrechnung diese Monate bei jeder Zuordnung, denn dort wirkt die Wahl, welche Wallbox die PV zuerst bekommt, nicht.
- Weicht die Summe beider Einzelzähler vom Zwischenzähler ab, gilt der Zwischenzähler, die Abweichung landet bei Wallbox 1. Ab mehr als 5 % oder 2 kWh (der größere Wert zählt) gibt es einen Hinweis.
- Bei "Alle zu Wohnung 1" zeigt die Karte von Wohnung 1 trotzdem beide Ladepunkte, wenn der Zählerstand von Wallbox 2 da ist.

**Verteilung**

- Sind beide Wärmemengen 0 (zum Beispiel Sommer, die Wärmepumpe lief nur für Warmwasser), wird der Wärme-Teil je zur Hälfte verteilt.
- Sind beide Personenzahlen 0 (leere Felder, Leerstand), wird nach Personen je zur Hälfte verteilt, beim Warmwasser wie bei den Fixkosten.
- Dasselbe gilt für Flurstück und Wohnungsgröße bei den Fixkosten, wenn beide Werte 0 sind.

**Sonderkosten**

- "Je Anzahl Personen" braucht die Fixkosteneingabe des Abrechnungsmonats, ohne sie zählt der Eintrag nirgends.
- Die Jahreskarte zeigt auch, was die Vermieter:in trägt, bei "Ganzes Haus" je Wohnung die Hälfte.

## Rundung und Nachkommastellen

- Jede Kostenposition wird einzeln je Wohnung kaufmännisch auf Cent gerundet, erst nach der Rechnung mit float-Genauigkeit. Es gibt keinen Ausgleich für die Cent-Abweichung der Summen.
- Zählerstände gehen mit allen Nachkommastellen in die Rechnung ein. Die Anzeige rundet Zählerstände auf höchstens 3 Stellen, Mengen je nach Stelle auf 0, 2 oder 3. Der CSV-Export schreibt alle Nachkommastellen.
