# CSV-Export und -Import

Ablesungen, Fixkosten und Sonderkosten lassen sich als CSV exportieren und importieren, nur von Vermieter:innen.
Sonderkosten lassen sich nur importieren, solange noch keine existieren.

## Zahlen

Der Export schreibt Zahlen ohne Tausenderpunkt, mit Komma und allen Nachkommastellen (`2345,4321`).
Der Import liest Punkt oder Komma als Dezimaltrenner: `12,50` und `12.50` ergeben 12,5.
Ein einzelner Punkt ist immer der Dezimaltrenner, `1.200` wird also als 1,2 gelesen.

Zahlen mit Tausenderpunkt und Komma (`1.234,50`), mehreren Trennern, Exponent (`1e3`), `NaN`, `Inf` oder Leerzeichen lehnt der Import mit Zeile, Feld und Wert ab.
Dann wird nichts importiert.

## Spalten

Der Fixkosten-CSV hat am Ende die Spalten `einmalzahlung_1` und `einmalzahlung_2`, der Sonderkosten-CSV die Spalten `rechnungsdatum`, `bezahlt_am`, `steuer` und `in_fixkosten`.
Eine Datei ohne diese Spalten lässt sich auch importieren.

Bei den Einmalzahlungen gilt: Fehlt die Spalte, bleibt der gespeicherte Wert.
Eine leere Zelle oder 0 löscht ihn.
Eine Einmalzahlung gibt es nur in den Monaten eines Mietverhältnisses, ohne jedes Mietverhältnis bei Vermietung. Für andere Monate lässt der Export die Zelle leer und lehnt der Import einen Wert ungleich 0 ab, Stammdaten und Mietverhältnisse sind also zuerst wiederherzustellen.
Abschlag und Miete stehen mit jedem gespeicherten Wert im Export und werden so importiert.
