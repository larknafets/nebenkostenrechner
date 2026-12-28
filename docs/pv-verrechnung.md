# Zähler-Verschachtelung und PV-Verrechnung beim Strom

Ergänzt die Formeln in [README.md](../README.md#berechnung) und [Berechnungslogik](../internal/web/templates/berechnungslogik.html) um eine visuelle Übersicht.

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

Wohnung 1's Strom hat **keinen eigenen Zähler** - er ergibt sich implizit als Rest der Kaskade unten.

## PV-Verrechnungskaskade

Wer die PV zuerst bekommt, legt die **PV-Reihenfolge** der Fixkosteneingabe je Monat fest: eine Reihenfolge von Wallboxen, Wärmepumpe und Wohnung 2 (Vorgabe in dieser Folge). Wohnung 1 steht fest ganz oben. Der Netzbezug wird in umgekehrter PV-Reihenfolge zugeteilt: Stufe 1 ist, wer die PV zuletzt bekommt (P3), den Rest bekommt Wohnung 1.

```
Netzbezug Gesamt (netto)
        │
        ▼
   Stufe 1: P3 (bekommt die PV zuletzt)
   Anteil = min(Netzbezug, Verbrauch P3)        aus PV = Verbrauch P3 − Anteil
        │  Rest1 = Netzbezug − Anteil
        ▼
   Stufe 2: P2
   Anteil = min(Rest1, Verbrauch P2)            aus PV = Verbrauch P2 − Anteil
        │  Rest2 = Rest1 − Anteil
        ▼
   Stufe 3: P1 (bekommt die PV nach Wohnung 1 zuerst)
   Anteil = min(Rest2, Verbrauch P1)            aus PV = Verbrauch P1 − Anteil
        │  Rest3 = Rest2 − Anteil
        ▼
   Wohnung 1 = Rest3
   (kompletter verbleibender Netzbezug, kein eigener Zähler/PV-Anteil)
```

**Kernidee:** Jede Stufe bekommt zuerst ihren vollen eigenen Verbrauch abgerechnet, solange Netzbezug reicht. Reicht er nicht, deckt PV die Lücke (`PV-Anteil`, angezeigt als "nicht dem Netzbezug zugeordnet (PV)", kostet nichts). Was nach allen 3 Stufen an Netzbezug übrig bleibt, geht komplett an Wohnung 1 (als deren Strom-Kostenposition) - dort gibt es keinen eigenen Zähler, also auch keinen sichtbaren PV-Anteil für Wohnung 1 selbst (der steckt bereits unsichtbar im Unterschied zwischen Netzbezug Gesamt und der Summe aller Rohverbräuche).

## Wallboxen je Wohnung

Verbrauch Wallbox 2 ist, was ihr Zähler zeigt, mindestens 0 und höchstens der Zwischenzähler "Wallboxen", Wallbox 1 ist der Rest. Die Wahl "Welche Wallbox zuerst?" der Fixkosteneingabe legt je Monat fest, welche Box die PV zuerst bekommt (Vorgabe Wallbox 1), die andere bekommt den Netzstrom der Wallboxen zuerst, höchstens so viel, wie sie verbraucht hat. Läuft der Zwischenzähler rückwärts, geht sein negativer Netzbezug-Anteil an die Box, die den Netzstrom zuerst bekommt.

Wer zahlt, legt die "Zuordnung der Wallbox-Kosten" der Fixkosteneingabe je Monat fest:

- **Alle zu Wohnung 1:** Wohnung 1 zahlt alles, die Einzelzähler bestimmen die Kosten nicht.
- **Je Wohnung eine:** Wohnung 2 zahlt Wallbox 2, Wohnung 1 den Rest. Fehlt der Zählerstand von Wallbox 2, wird der Betrag keiner Wohnung berechnet.
- **Keiner Wohnung:** Der Betrag wird keiner Wohnung berechnet.

Die Formeln stehen in der App auf der Seite "Wie wird gerechnet?".

Siehe `internal/calc/strom.go` für die Implementierung.
