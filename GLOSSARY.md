# Nebenkostenrechner

Monatliche Nebenkostenabrechnung für ein Zweifamilienhaus mit Wärmepumpe und PV-Anlage: Strom-, Heizungs- und Wasserkosten werden aus monatlich erfassten Zählerständen berechnet und auf Wohnung 1/Wohnung 2 verteilt.

## Language

**Ablesung**:
Eine Erfassung der Zählerstände zu einem Ablesedatum, einem Abrechnungsmonat zugeordnet. Personenzahl, Preise, Wallbox-Zuordnung und PV-Gutschrift gehören nicht dazu, sie stehen bei der **Fixkosteneingabe** des Abrechnungsmonats. Im Code auch "Periode" genannt.
_Avoid_: Eintrag, Datensatz

**Teilstand**:
Eine Ablesung, bei der nicht alle Felder gefüllt sind (Pflicht-Zählerstände oder Abrechnungsmonat - nur das Ablesedatum ist immer zwingend). Fehlende Preise oder Personenzahlen machen keinen Teilstand, dafür gibt es den Zustand **Fixkosten fehlen**. Fließt nicht in die Berechnung ein - erst nach Vervollständigung wird sie zur regulären Ablesung. Nur die neueste Ablesung darf ein Teilstand sein.
_Avoid_: unvollständige Ablesung (funktioniert, aber "Teilstand" ist der feste Begriff)

**Ablesungsreihe**:
Alle Ablesungen des Hauses in der Reihenfolge ihres Ablesedatums.
Drei Regeln gelten für jede Änderung der Reihe (Anlegen, Korrigieren, Import): das Ablesedatum steigt strikt, der Abrechnungsmonat fällt nie, und nur die neueste Ablesung darf ein Teilstand sein.
Beim Korrigieren überschreibt ein leeres Feld nichts, eine vollständige Ablesung wird dort also nie zum Teilstand.
Die Vorperiode einer Ablesung ist die nächst-ältere der Reihe.
Löschen kann keine der Regeln verletzen.
Bestehende Daten werden nicht nachgeprüft, geprüft wird nur beim Schreiben.

**Zählerstand**:
Der am Ablesedatum abgelesene Wert eines Zählers - ein kumulativer Punktwert, kein Verbrauch.
_Avoid_: Messwert, Reading

**Wallbox Wohnung 1 / Wallbox Wohnung 2**:
Die zwei optionalen Einzelzähler (kWh) hinter dem Zwischenzähler "Wallboxen", vom Wallbox-Display abgelesen (`strom_wallbox_wohnung1`, `strom_wallbox_wohnung2`).
Fehlt ein Stand, ist er "nicht erfasst" (nie 0) und die Ablesung bleibt vollständig, also kein Teilstand.
Ihr Verbrauch ist nur mit Stand in der Ablesung und in der direkten Vorperiode berechenbar, sonst "nicht berechenbar".
Wallbox Wohnung 2 bestimmt (samt Vorperiode) nur bei der **Wallbox-Zuordnung** "Je Wohnung eine" die Kosten von Wohnung 2.
Wallbox Wohnung 1 dient nur der Plausibilität.
_Avoid_: Wallbox-Zähler (unklar gegenüber dem Zwischenzähler "Wallboxen")

**Wallbox-Zuordnung**:
Die Wahl je Fixkosteneingabe (nicht je Ablesung), wer die Wallboxen in ihrem Monat zahlt: **Alle zu Wohnung 1** (alle Wallbox-Kosten, kWh und EUR inkl. Solarzuteilung, auf Wohnung 1, die Einzelzähler bestimmen die Kosten nicht), **Je Wohnung eine** (jede Wohnung zahlt ihre Wallbox) oder **Keiner Wohnung** (nicht zugeordnet, im CSV `getrennt`).
In der Oberfläche heißt die Wahl "Zuordnung der Wallbox-Kosten".
Neue Eingaben belegen sie aus der letzten vor, ohne Vorgänger gilt "Je Wohnung eine".
Alle Ablesungen eines Abrechnungsmonats nutzen die Wahl dieser Eingabe.
_Avoid_: Wallbox-Schalter, Wallbox-Häkchen

**Wallbox-Block**:
Der eigene Abschnitt der Jahreskarte einer Wohnung auf dem Dashboard mit einem Balken "Stromkosten" (EUR und kWh der Wohnung aus der Wallbox-Kostenposition), einer je Ladepunkt: "Wallbox 1" und "Wallbox 2".
Er erscheint, wenn der Wohnung Wallbox-Kosten zugeordnet sind.
Jeder Block zeigt auch den PV-Anteil in kWh.
Welche Box die PV zuerst bekommt, sagt die **PV-Reihenfolge** des Monats: Die andere erhält den Netzbezug-Anteil des Zwischenzählers "Wallboxen" zuerst, was ihr Verbrauch darüber hinaus zeigt, ist PV-Anteil.
Was keiner Wohnung zugeordnet ist, steht auf keiner Wohnungskarte, sondern nur auf der haus-weiten Karte "Wallboxen" (mit dem Recht "Wallboxen sehen"); ohne solche Kosten gibt es Karte und Monatsübersicht "Wallboxen" nicht.
Deren Einzelwerte "Wallbox 1" und "Wallbox 2" sehen nur die Vermieter:innen, weil Mieter:innen nur ihre eigene Wohnung sehen.
Wohnung 2 hat nur "Wallbox 2", Monate mit der **Wallbox-Zuordnung** "Alle zu Wohnung 1" zählen bei ihr nicht.
In diesen Monaten ist bei Wohnung 1 "Wallbox 2" ihr Netzbezug-Anteil nach dieser Aufteilung und "Wallbox 1" der Rest; für Mieter:innen von Wohnung 1 bleibt dafür ein gemeinsamer Block "Wallboxen".
Fehlt der Wert, ist der Betrag nicht aufteilbar: ohne jede Aufteilung heißt der Block "Wallboxen", neben aufgeteilten Monaten "Nicht aufgeteilt" mit einem Hinweis auf die Monate.
Die Wallbox steht dann nicht mehr im Hauptbalken und bei den Chips der Jahreskarte, Gesamt und Saldo enthalten sie weiter.
Der PV-Anteil kostet nichts und zählt in keine Summe.
_Avoid_: Wallbox-Zeile

**Wallbox (Kostenposition)**:
Die Kosten des Zwischenzählers "Wallboxen" (Netzbezug-Anteil mal Strompreis), je Ablesung (mit den Werten der Fixkosteneingabe ihres Monats) auf Wohnung 1 und Wohnung 2 verteilt, je nach **Wallbox-Zuordnung**: bei "Alle zu Wohnung 1" alles Wohnung 1, bei "Je Wohnung eine" zahlt Wohnung 2 den Netzbezug-Anteil ihrer Wallbox mal Strompreis (gerundet) und Wohnung 1 den Rest.
Der Verbrauch von Wallbox Wohnung 2 ist ihr Einzelzähler, mindestens 0 und höchstens der Zwischenzähler, der von Wallbox Wohnung 1 der Rest.
Welche der beiden den Netzbezug-Anteil zuerst erhält, folgt aus der **PV-Reihenfolge** des Monats.
Bei "Keiner Wohnung" und bei "Je Wohnung eine" ohne berechenbaren Verbrauch von Wallbox Wohnung 2 bleibt sie informativ und keiner Wohnung zugeordnet.
Auf der Ablesung zeigen die Kostenzeile "Wallboxen", die Aufteilungskaskade, der Zwischenzähler "Wallboxen" und die Hinweise zu Wallbox-Mengen nur, wem das Recht "Wallboxen sehen" gegeben ist.
Ohne das Recht bleibt der eigene Anteil einer sichtbaren Wohnung als "Wallbox Wohnung N" (statt "davon Wohnung N").

**PV-Gutschrift**:
Die Einspeisevergütung einer Ablesung (`Einspeisung.Ertrag`), per Schalter "Einspeisevergütung an Wohnung 1 gutschreiben" der Fixkosteneingabe des Monats Wohnung 1 zugeordnet.
Sie erhöht deren Guthaben im Saldo ohne Deckel, ist aber keine Kostenposition (kein Umlagefähig-Flag, keine Berechnungslogik) und mindert nicht die Verbrauchskosten.
Ohne Schalter gibt es sie nicht, die Einspeisung bleibt haus-weit und informativ.
Wohnung 2 hat nie eine.
_Avoid_: Einspeisevergütung als Name des Betrags von Wohnung 1 (das ist der haus-weite Ertrag)

**Verbrauch**:
Die Differenz zwischen dem Zählerstand einer Ablesung und dem der chronologisch nächst-älteren Ablesung desselben Zählers.

**Verbrauchskosten**:
Die aus dem Verbrauch einer Ablesung berechneten Kosten (Strom, Wasser, Heizung, Einspeisung), noch ohne Fixkosten. Nur für eine vollständige Ablesung mit Vorperiode und mit vollständiger Fixkosteneingabe ihres Abrechnungsmonats berechenbar, ein Teilstand, die erste Ablesung oder **Fixkosten fehlen** ist es nicht. Je Ablesung, nicht je Monat: mehrere Ablesungen desselben Abrechnungsmonats haben je eigene Verbrauchskosten.
_Avoid_: Monatskosten (mehrere Ablesungen pro Abrechnungsmonat möglich)

**Abrechnungsmonat**:
Der Monat, dem eine Ablesung für die Abrechnung zugeordnet ist (`periods.monat`) - unabhängig vom Ablesedatum, das nur der tatsächliche Erfassungszeitpunkt ist.
Wird beim Anlegen aus dem Ablesedatum vorbelegt: am 1. bis 10. eines Monats mit dem Vormonat (im Januar mit dem Dezember des Vorjahres), sonst mit dem Monat des Ablesedatums, nie aber vor dem Abrechnungsmonat der letzten Ablesung.
Die Vorbelegung folgt dem Ablesedatum, bis der Monat von Hand gesetzt wird, und ist immer überschreibbar.
Der Monat einer neuen Fixkosteneingabe ist nach derselben Regel aus dem heutigen Tag vorbelegt.
Korrigieren und CSV-Import wenden sie nicht an.
Mehrere Ablesungen desselben Abrechnungsmonats (untermonatige Ablesungen) bleiben als eigene Datensätze erhalten, ihre Kosten werden für die Monatsanzeige summiert.
Muss chronologisch monoton nicht-fallend mit dem Ablesedatum bleiben.
_Avoid_: Zeitraum, Monat (zu unspezifisch - Ablesedatum trägt ebenfalls einen Monat)

**Anzeigejahr**:
Das Jahr, dessen Summen das Dashboard in den Jahreskarten zeigt. Ohne Wahl ist es das Jahr des jüngsten Abrechnungsmonats mit Daten (laufendes Jahr). Mit den Pfeilen neben der Überschrift lässt sich ein Jahr mit Daten wählen, ein früheres Jahr zeigt zunächst seinen letzten Monat (das ganze Jahr), der Saldo ist dann der Stand an dessen Ende.
_Avoid_: Auswertungsjahr

**Bis-Monat**:
Der Abrechnungsmonat, bis zu dem das Dashboard die Jahressummen des Anzeigejahrs rechnet, vom Januar an gezählt. Zur Wahl stehen die Abrechnungsmonate des Anzeigejahrs mit einer Ablesung oder einer Fixkosteneingabe, ohne Wahl gilt der letzte. Er wirkt auf die Jahreskarten samt Kennzahlen, Miete, Saldo und Personen-Schnitt, nicht auf die Monatsübersicht.
Bei einer vermieteten Wohnung mit **Mietverhältnissen** zählt die Jahreskarte nur die Monate dessen, zu dem der Bis-Monat (ohne Wahl der jüngste Monat) gehört; gehört er zu keinem, nennt sie das statt der Beträge.
Eine **Kartenwahl** geht dem vor.
_Avoid_: Stichmonat, Filtermonat

**Kartenwahl**:
Die Auswahl auf der Jahreskarte einer Wohnung mit mindestens einem **Mietverhältnis**, nur für Vermieter:innen: "Mieter:in im gewählten Monat" (vorausgewählt, bei Eigennutzung heißt sie "Eigennutzung, bis zum gewählten Monat", siehe **Bis-Monat**), "Alle Monate zusammen" oder ein bestimmtes Mietverhältnis.
Mit einem Mietverhältnis zählt die Karte dessen Monate im **Anzeigejahr** bis zum Bis-Monat, nach den Regeln der Vermietung, auch bei heutiger Eigennutzung.
Ohne einen Monat dort zeigt sie sein letztes Jahr mit Daten und nennt den Zeitraum, ohne jeden Monat mit Daten nennt sie das statt der Beträge.
Mit "Alle Monate zusammen" zählt sie alle Monate der Wohnung im Anzeigejahr bis zum Bis-Monat ohne Trennung, jeden nach seinen eigenen Regeln: Mietverhältnisse, **Leerstand** und Eigennutzung.
**Guthaben / Nachzahlung** ist dann die Summe der Salden aller Mietverhältnisse mit Monaten in diesem Zeitraum, jeder wie bei seiner eigenen Wahl; ohne ein solches gibt es keinen.
Sie wirkt nur auf diese Karte, steht in der Adresse und wird nicht gespeichert.
_Avoid_: Filter, Mieterfilter

**Netzbezug**:
Die vom Stromnetz bezogene Energiemenge (Zähler `strom_gesamt`) - bereits netto nach PV-Eigenverbrauch, da PV-Eigenverbrauch nie durch diesen Zähler läuft.

**Nicht dem Netzbezug zugeordnet (PV)**:
Die kWh-Differenz zwischen dem Verbrauch eines Zwischenzählers (Wohnung 2 oder Wärmepumpe) und dem Anteil, den die Zuteilungslogik ihm tatsächlich vom Netzbezug angerechnet hat. Übersteigt der Zwischenzähler-Verbrauch den verbleibenden Netzbezug, kann die Differenz nur durch PV gedeckt worden sein - eine aus der Zuteilungslogik abgeleitete Näherung, kein gemessener PV-Wert (es gibt keinen PV-Eigenverbrauchszähler).
In der Oberfläche heißt die Menge kurz "PV-Anteil".
_Avoid_: PV-Ertrag (das ist die separate Einspeisevergütung, siehe unten)

**PV-Reihenfolge**:
Die Wahl je Fixkosteneingabe, wer die PV in ihrem Monat zuerst bekommt: Wallboxen, Wärmepumpe und Wohnung 2 in beliebiger Folge, jeder genau einmal, dazu, welche der beiden Wallboxen innerhalb der Wallboxen zuerst.
Wohnung 1 steht fest ganz oben und ist nicht wählbar: Sie hat keinen Zähler und bekommt immer den Rest des Netzbezugs.
Der Netzbezug wird in umgekehrter PV-Reihenfolge zugeteilt: Wer die PV zuletzt bekommt, erhält zuerst Netzstrom, höchstens seinen Verbrauch.
Neue Eingaben belegen sie aus der letzten vor, ohne Vorgänger gilt Wallboxen, Wärmepumpe, Wohnung 2, in den Wallboxen zuerst Wallbox 1.
Alle Ablesungen eines Abrechnungsmonats nutzen die Wahl dieser Eingabe, die Jahresabrechnung nennt sie.
Sie ist unabhängig von der **Wallbox-Zuordnung**, die entscheidet, wer die Wallboxen zahlt.
_Avoid_: Zuteilungsreihenfolge, PV-Priorität

**Zuteilungskaskade**:
Die Stufen, auf die der Netzbezug verteilt wird: Wallboxen, Wärmepumpe und Wohnung 2 in umgekehrter **PV-Reihenfolge** des Monats, den Rest bekommt Wohnung 1.
Jede Stufe nimmt höchstens, was vom Netzbezug noch übrig ist.
Für jede Stufe mit Zwischenzähler gilt: Verbrauch laut Zähler = Netzbezug-Anteil + Nicht dem Netzbezug zugeordnet (PV).
Wohnung 1 hat keinen Zähler, ihr Verbrauch ist nicht gemessen.
Ist der Rest für sie 0, hat die PV ihren Verbrauch gedeckt, die Menge ist nicht messbar.
_Avoid_: Kaskade (allein), Zuteilungsreihenfolge

**Wohnung 1 / Wohnung 2**:
Die zwei Hausparteien, auf die Kosten verteilt werden.
Wohnung 1 trägt als Strom-Kostenposition den Rest des Netzbezugs nach Wallboxen, Wärmepumpe und Wohnung 2 (mal Strompreis der Ablesung, je Ablesung auf den Cent gerundet, nie negativ).
Ihr Wallbox-Anteil bleibt in der Wallbox-Position, einen PV-Anteil gibt es für sie nicht (kein Zwischenzähler).

**Rolle**:
Wer die App benutzt: **Mieter:in** einer Wohnung oder **Vermieter:in**.
Die Vermieter:innen sehen und dürfen alles, für Mieter:innen bestimmen Häkchen, was sie sehen und tun dürfen; einiges bleibt fest bei den Vermieter:innen.
Im Code und in Umgebungsvariablen bleibt die kurze Form (`Vermieter`, `VERMIETER_PASSWORD`), Anzeigetexte und Doku gendern mit Doppelpunkt.
Die Rolle ergibt sich allein aus der Anmeldung, ohne sie ist man **ausgeloggt**.
Eine Rolle ist keine Person: Es gibt kein Benutzerkonto, nur höchstens ein gemeinsames Kennwort je Rolle.
_Avoid_: Benutzer, Konto

**Ausgeloggt**:
Der Zustand ohne gültige Anmeldung, keine Rolle und ohne eigene Rechte.
Das Dashboard zeigt dann nur den Knopf "Anmelden", jede andere Seite und jedes Formular führt zur Anmeldung.
Im Code `store.RolleNichtAngemeldet`.
_Avoid_: Nicht angemeldet als Rolle, Anonym, Gast

**Recht (Berechtigung)**:
Etwas, das angemeldete Mieter:innen nur mit gesetztem Häkchen sehen oder tun dürfen, zum Beispiel "Miete sehen" oder "Ablesungen erfassen".
Die Häkchen stehen als Liste auf der Stammdatenseite, eines je Recht, in den Gruppen "Eigene Wohnung", "Ganzes Haus" und "Ablesungen und Fixkosten"; nur die Vermieter:innen ändern sie.
Siehe **Haus-Recht** und **Wohnungs-Recht**.
Was dort kein Häkchen hat (Sonderkosten, Stammdaten, Abrechnung, Fixkosten ändern, ...), ist den Vermieter:innen fest vorbehalten.
Die eigene Wohnung und ihre Einmalzahlung brauchen kein eigenes Recht.
Die Vermieter:innen haben immer jedes Recht.
_Avoid_: Freigabe, Rolle (die Rolle ist, wer jemand ist, das Recht, was er darf)

**Sicht**:
Die Daten einer Seite, auf den Zugriff einer Rolle zugeschnitten: Was die Rolle nicht sehen darf, steckt gar nicht erst darin.
Sie gilt für die Seiten Ablesung und Fixkosteneingabe (`internal/web/sicht.go`).
Die Handler zeigen die Sicht nur an und kürzen selbst nichts, ein Template, das etwas versteckt, ließe es im HTML stehen.
Das Dashboard hat eine eigene Ansicht.
_Avoid_: Filter (die Sicht entsteht nicht durch nachträgliches Ausblenden)

**Sichtgrenze**:
Die Monate, aus denen ein Zugriff Daten sieht, zusätzlich zu den **Rechten**, nie statt ihnen; Vermieter:innen haben keine.
Angemeldete Mieter:innen sehen nur das laufende **Mietverhältnis** ihrer Wohnung.
Aus Monaten vor dessen Einzugsmonat sehen sie nichts, weder von der Wohnung noch vom ganzen Haus.
Nach einem eingetragenen Auszug sehen sie von der Wohnung keine späteren Monate, die Werte des ganzen Hauses bleiben.
Salden, Summen und Balken rechnen für sie nur mit den sichtbaren Monaten.
Hat ihre Wohnung kein laufendes Mietverhältnis, auch wenn nie eines eingetragen war, sehen sie keine Monatswerte; Ablesungen erfassen bleibt, wenn das Recht es erlaubt.
Ein ausgeblendeter Datensatz antwortet wie ein fehlender.
Gilt auf Dashboard, Ablesungen und Fixkosten (`internal/web/sichtgrenze.go`).
Eine **Ablesung** zählt mit ihrem Abrechnungsmonat, ein **Teilstand** ohne einen mit dem Monat, den das Formular vorbelegen würde.
Ausnahmen sind die Vergleichswerte im Erfassungsformular und der offene **Teilstand**, den fertig ausfüllen darf, wer Ablesungen erfassen darf.

**Login für Vermieter:innen**:
Die Anmeldung als Vermieter:in mit dem Kennwort der Vermieter:innen (früher "Login").
Ist dieses Kennwort nicht gesetzt, genügt der Knopf "Anmelden".
Dasselbe Kennwort gilt für das ganze Haus.

**Login für Mieter:innen**:
Die Anmeldung als Mieter:in einer Wohnung mit dem Kennwort dieser Wohnung (`MIETER_WOHNUNG1_PASSWORD`, `MIETER_WOHNUNG2_PASSWORD`), ohne gesetztes Kennwort mit dem Knopf "Anmelden".
Jedes Login gehört zu genau einer Wohnung, ein Haus-Login gibt es nicht mehr.
Keine Anmeldung ohne Kennwort gibt es, wenn die App die Kennwörter nicht lesen konnte oder noch das alte `MIETER_PASSWORD` gesetzt ist.
Nicht zu verwechseln mit den **Angaben zu den Mieter:innen** (Name, Zustellanschrift, siehe **Mietverhältnis**).

**Mieter:in Wohnung N**:
Die Rolle einer Person, die sich als Mieter:in von Wohnung 1 oder Wohnung 2 angemeldet hat.
Ihre **eigene Wohnung** ist die Wohnung des Logins, von der anderen sieht sie nichts.
Ein Browser hat höchstens eine Rolle.
_Avoid_: Mieter:in (ohne Wohnung), Haus-Login

**Haus-Recht**:
Ein Recht ohne Bezug zu einer Wohnung (Wärmepumpe sehen, Wallboxen sehen, PV-Anlage sehen, Ablesungen sehen, Ablesungen erfassen, Fixkosten sehen), ein Häkchen für alle angemeldeten Mieter:innen.

**Wohnungs-Recht**:
Ein Recht, das an eine Wohnung hängt (Miete sehen, Sonderkosten sehen).
Mieter:innen haben es höchstens für die eigene Wohnung.

## Heizung & Warmwasser

**WP-Strom (Heizung + Warmwasser)**:
Die der Wärmepumpe angerechnete Netzbezug-Menge (kWh) - die Kostenbasis für die Heizungskosten. Deckt Raumheizung UND Warmwasserbereitung gemeinsam ab; die Wärmemengenzähler messen nur Raumheizung, können den Anteil also nicht trennen.
_Avoid_: Heizungsstrom (verschleiert, dass Warmwasser mit drin steckt)

**Wärmeverbrauch**:
Die von den Wärmemengenzählern (`waerme_wohnung1`/`waerme_wohnung2`) gemessene Wärmemenge in MWh - reine Raumheizung, keine Warmwasserbereitung.

**Heizungs-Gewichtung**:
Der Split (70/30, 60/40 oder 50/50, Startwert 70/30), nach dem der WP-Strom zwischen Wärmeverbrauchs-Verhältnis und Wohnungsgrößen-Verhältnis der beiden Wohnungen gewichtet wird. Ein einzelner Stammdaten-Wert für alle Monate, weil der Mietvertrag die Verteilung für das ganze Jahr festlegt - nicht mehr je Ablesung gewählt. Eine Änderung wirkt rückwirkend auf alle Monate. Die Heizungsverteilung nutzt keine Personenzahl.

**Warmwasseraufbereitung**:
Ein Wasser-Begriff (Zähler `wasser_warmwasseraufbereitung`), nicht zu verwechseln mit "WP-Strom (Heizung + Warmwasser)" oben - hier geht es um Frischwasser-Verbrauch für die Aufbereitung, nicht um Wärmepumpen-Strom.

## PV

**Einspeisung / Einspeisevergütung**:
Die ins Netz eingespeiste PV-Überschussmenge (Zähler `strom_einspeisung`) und die dafür gezahlte Vergütung. Rein informativ, haus-weit, unabhängig von der Kostenverteilung - nicht zu verwechseln mit "Nicht dem Netzbezug zugeordnet (PV)" oben, das eine Kosten-interne Zuteilungsgröße ist.

## Fixkosten

**Wohnungsfeld**:
Eines der vier Zahlenfelder je Wohnung einer **Fixkosteneingabe**: Personen, Abschlag, Miete, Einmalzahlung.
Jedes ist im Code einmal beschrieben (samt Regel für einen leeren Wert); Formular, CSV, Fehlertexte und Speichern folgen daraus.

**Stammdaten** (`/stammdaten`):
Die Seite für Werte, die sich selten ändern und nicht Teil einer monatlichen Erfassung sind: Wohnungsgröße/Flurstücksgröße je Wohnung, Wohnungsstatus, **Mietverhältnisse**, Angaben zu Bewohner:innen und Vermieter:innen, das Umlagefähig-Flag und die Auswahl "Für die Steuer" je Kostenposition und das Flag "Stromverbrauch weiterberechnen" (aktuelle Einzelwerte).
Name und Vornamen der Mieter:innen bzw. Bewohner:innen, Zustellanschrift, Vermieter:innen mit Telefon und E-Mail (beide freiwillig), Objektanschrift und IBAN sind personenbezogen: die Seite und damit auch diese Angaben sehen und ändern nur die Vermieter:innen (ohne gesetztes Kennwort kann sich jede Person, die die App erreicht, als Vermieter:in anmelden).
Änderungen wirken sofort auf alle Monate, nicht eingefroren wie ein Ablesungs- oder Fixkosteneingabe-Wert.

**Wohnungsstatus**:
Je Wohnung "Vermietung" oder "Eigennutzung" (Stammdaten, Startwert Wohnung 1 Eigennutzung, Wohnung 2 Vermietung).
Name und Anschrift kommen bei Vermietung aus dem **Mietverhältnis**, bei Eigennutzung aus den Angaben zu den Bewohner:innen der Wohnung.
Auf "Eigennutzung" lässt sich eine Wohnung erst stellen, wenn kein Mietverhältnis mehr läuft.
Die Monate eines **Mietverhältnisses** zählen auf Dashboard, Abrechnung und Fixkosteneingabe auch bei heutiger Eigennutzung mit den Regeln der Vermietung.
Steuert die Jahresabrechnung (Block der Mieter:innen, Rechtshinweise, Pflichtfelder und welche Posten darin stehen) und auf dem Dashboard die Bubble "Vermietet" oder "Eigennutzung", **Guthaben / Nachzahlung** der Jahreskarte (nur bei Vermietung) und wie in der Abrechnung, welche Posten zählen.
Nie die Kostenberechnung oder die Heizungs-Gewichtung.
Welche Posten in der Abrechnung einer Wohnung stehen und auf dem Dashboard zählen:

| Status der Wohnung | Block "Strom" (ihr Strom) | Block "Wallbox" (ihr Anteil) | Block "PV-Gutschrift" (nur Wohnung 1, wenn der Schalter der Fixkosteneingabe an ist) |
|---|---|---|---|
| Eigennutzung | immer (das Flag "Stromverbrauch weiterberechnen" gilt nicht) | wenn ihr ein Anteil zugeordnet ist | immer |
| Vermietung | nur mit gesetztem Flag "Stromverbrauch weiterberechnen" | wenn ihr ein Anteil zugeordnet ist | immer |

Sind beide Wohnungen vermietet und das Flag ist aus, steht der Strom in keiner Abrechnung.
Die PV-Gutschrift folgt ihrer Zuordnung zu Wohnung 1, unabhängig vom Status beider Wohnungen.
Kein Personenbezug: Die Bubble der Jahreskarte sehen auch die Mieter:innen der Wohnung, ändern kann den Status nur die Vermieter:in.
_Avoid_: Vermietungsstatus, Nutzungsart

**Mietverhältnis**:
Wer eine Wohnung von welchem Monat bis zu welchem gemietet hat: Name, Zustellanschrift, **Einzugsmonat** und Auszugsmonat.
Dazu für das **Anschreiben** die Anrede ("Sie", Vorgabe, oder "du") und freiwillig die Vornamen für die Anrede.
Je Wohnung beliebig viele, gepflegt unter "Mietverhältnisse" in den Stammdaten; personenbezogen, nur die Vermieter:innen sehen und ändern sie.
Ganze Monate, die App teilt keinen Monat: Der Auszugsmonat ist der letzte, eine Schlusszahlung wird in ihm erfasst.
Der Einzugsmonat ist Pflicht, Name und Anschrift erst für die **Jahresabrechnung**.
Ein leerer Auszugsmonat heißt ohne Ende; höchstens eines je Wohnung ist so, und Mietverhältnisse einer Wohnung überschneiden sich nicht.
Das **laufende** Mietverhältnis ist das, in dessen Zeitraum der heutige Kalendermonat liegt.
Hat eine Wohnung mindestens eines, gehört jeder Monat zu höchstens einem; ein Monat ohne Mietverhältnis ist bei Status "Vermietung" **Leerstand**, bei "Eigennutzung" Eigennutzung.
Ohne jedes Mietverhältnis zählen alle Monate wie ohne diese Unterscheidung.
Vor dem Einzug zählt für die Mieter:innen nichts, auf dem Dashboard wie in der **Jahresabrechnung**.
Im Code `store.Monatsbesitz`, die eine Regel dafür.
Die Felder Nebenkostenabschlag, **Miete** und **Einmalzahlung** gibt es in den Monaten eines Mietverhältnisses, auch bei heutiger Eigennutzung, nicht im Leerstand und nicht in der Eigennutzung; ohne jedes Mietverhältnis bei Status Vermietung (`store.FixkostenMietfelder`).
Abschlag und Miete sind nur aus demselben Mietverhältnis vorbelegt, in seinem ersten Monat leer.
Nach dem Speichern eines Mietverhältnisses nennt die Seite die Monate mit schon gespeicherten Beträgen, die ihm neu zufallen; geändert oder gelöscht wird nichts.
Solange eines läuft, lässt sich die Wohnung nicht auf "Eigennutzung" stellen, und für eine Wohnung in Eigennutzung wird kein laufendes gespeichert.
In der Monatsübersicht einer Wohnung sehen die Vermieter:innen zwischen zwei gelisteten Monaten eine **Trennzeile**: "Mieterwechsel: A → B", wenn ein Mietverhältnis unmittelbar auf ein anderes folgt, sonst "Auszug A" und "Einzug B"; an einer Jahresgrenze steht sie im Block des neueren Jahres.
Mieter:innen und die hausweiten Übersichten haben keine.
_Avoid_: Mietvertrag (der Vertrag, nicht der Zeitraum in der App), Mieterwechsel (das Ereignis)

**Bezahlt am**:
Ein optionales Datum je Sonderkosten-Eintrag: wann die Rechnung bezahlt wurde.
Es bestimmt das Steuerjahr des Eintrags, ohne Datum zählt das Jahr des Abrechnungsmonats.
Abrechnung, Dashboard und Saldo bleiben beim Abrechnungsmonat.
Nur Vermieter:innen sehen und setzen es, wie die Auswahl "Für die Steuer" des Eintrags (Nicht abziehbar als Vorgabe, Ganzes Haus, Wohnung 1, Wohnung 2; an jeder Wohnung steht der heutige Wohnungsstatus).
Beide Angaben stehen in der Sonderkosten-CSV in den Spalten `bezahlt_am` und `steuer`.
_Avoid_: Zahlungsdatum, Rechnungsdatum (das ist das Datum auf der Rechnung)

**Für die Steuer**:
Eine Auswahl je Kostenposition in der Tabelle "Kostenpositionen" der Stammdaten, Spalte "Für die Steuer": Nach Wohnfläche, Wie in der Abrechnung oder Nicht abziehbar.
Die gleichnamige Auswahl je **Sonderkosten**-Eintrag ist eine eigene: Nicht abziehbar (Vorgabe), Ganzes Haus, Wohnung 1 oder Wohnung 2.
Sie gilt wie das Häkchen "In der Abrechnung" für alle Jahre und ändert die Abrechnung nicht.
Nur Vermieter:innen sehen und setzen sie.
Vorgabe: die vier Abfallpositionen "Wie in der Abrechnung", PV-Wartung und Streaming-Dienste "Nicht abziehbar", alle anderen "Nach Wohnfläche".
_Avoid_: steuerlich absetzbar, Steuerflag

**Steuerübersicht**:
Die Art "Steuerübersicht" unter "Abrechnung" (`/abrechnung?art=steuer`), je Jahr, nur für Vermieter:innen: eine Arbeitshilfe zum Abtippen der Anlage V, kein ausgefülltes Formular und keine Steuerberatung.
Sie hat nur die Jahresauswahl und druckt als A4-PDF ohne Menü und Auswahlfelder.
Ein Monat gilt für eine Wohnung als **vermietet**, wenn an seiner Fixkosteneingabe eine Miete oder ein Nebenkostenabschlag größer 0 für sie gespeichert ist, gleich welcher Wohnungsstatus heute gilt (`steuer.Vermietet`).
Die **Mietwohnungen eines Jahres** sind die Wohnungen mit mindestens einem vermieteten Monat, ohne einen solchen die Wohnungen mit Status Vermietung heute, und die Seite warnt, dass in diesem Jahr keine Miete erfasst ist.
Der **Anteil** ist die Wohnfläche der vermieteten Wohnungen geteilt durch die gesamte Wohnfläche, bei Fixkosten je Monat, bei Sonderkosten mit den Mietwohnungen des Jahres (`steuer.Anteil`).
Einnahmen sind Kaltmiete und Nebenkostenabschläge der vermieteten Monate und jede im Jahr gespeicherte **Einmalzahlung** einzeln mit Vorzeichen, auch ohne Mietwohnung.
Die laufenden Kosten zählen nur vermietete Monate: **Umgelegte Kosten** sind Positionen mit "In der Abrechnung" und einem Betrag größer 0 für die Mietwohnungen, alle anderen stehen unter **Nicht umgelegte Kosten** (auch mit 0,00 €, solange der Gesamtbetrag nicht 0 ist), je Block getrennt in direkt zugeordnete Beträge (Heizung, Wasser, Strom, Wallbox aus `calc.Verbrauchsmonate`, wie in der Jahresabrechnung) und anteilige mit Gesamtbetrag und Anteil.
Positionen mit "Nicht abziehbar" stehen mit dem Grund unter **Nicht berücksichtigt**.
Dort stehen auch die Wallbox-Kosten ohne Zuordnung (getrennte Monate und fehlender Wert für Wallbox 2) aus Monaten mit mindestens einer vermieteten Wohnung, mit dem vollen Betrag und dem Grund "keiner Wohnung zugeordnet" (#615).
Sonderkosten zählen im **Steuerjahr** ihres Eintrags (Jahr von **Bezahlt am**, sonst des Abrechnungsmonats) und mit dem Anteil der Mietwohnungen des Jahres, auch wenn sie vor dem ersten vermieteten Monat liegen: Die Auswahl "Für die Steuer" des Eintrags entscheidet, unabhängig vom **Objekt**: "Ganzes Haus" (mit dem Anteil) oder "Wohnung 1" bzw. "Wohnung 2" (ganz, wenn sie Mietwohnung ist); "Nicht abziehbar" und eine Wohnung, die keine Mietwohnung ist, stehen unter **Nicht berücksichtigt**.
Einträge **Schon in den Fixkosten enthalten** stehen mit diesem Grund unter **Nicht berücksichtigt**, gleich was bei "Für die Steuer" gewählt ist.
Nicht umlegbare Einträge stehen einzeln (Zahlungsdatum, Art, Betrag, Anteil, abziehbarer Betrag) im Block **Reparaturen und Instandhaltung**, umlegbare einzeln unter **Umgelegte Kosten**.
Die Zeile **abziehbare Kosten gesamt** addiert die gerundeten Summen der drei Kostenblöcke.
Am Ende stehen die **Hinweise**: je Wohnung die erfassten Monate eines **Mietverhältnisses** ohne Miete und Abschlag ("sollte vermietet sein", gleich welcher Wohnungsstatus heute gilt) und die Monate mit Miete oder Abschlag außerhalb eines Mietverhältnisses, jeder vergangene Monat ohne Fixkosteneingabe, der bei einer Wohnung zu einem Mietverhältnis gehört (nie vor dem Monat nach der ersten Ablesung, außer ein Mietverhältnis beginnt in deren Monat: Der Einzugsmonat zählt), danach feste Hinweise (Verbrauch aus Zählerständen, nicht enthaltene Kosten, Reparaturen voll im Zahlungsjahr, keine Steuerberatung).
Leerstand ist so keine fehlende Miete.
Für eine Wohnung ohne jedes Mietverhältnis zählt jeder Monat, wenn sie heute Status Vermietung hat oder im Jahr vermietet war (als "sollte vermietet sein" nur bei Status Vermietung heute).
Jede Zeile ist auf den Cent gerundet, Summen addieren die gerundeten Zeilen; es gibt keine Zeile "Einnahmen minus Kosten" und keine Zeilennummern der Anlage V.
_Avoid_: Steuerbescheinigung, Anlage V (die Übersicht füllt sie nicht aus)

**Umlagefähig**:
Ein Ja/Nein-Flag je Kostenposition in der Tabelle "Kostenpositionen" der Stammdaten, Spalte "In der Abrechnung": Nur umlagefähige Positionen erscheinen in der Jahresabrechnung.
Ein einzelner aktueller Wert ohne Jahresbezug, wirkt rückwirkend auf alle Jahre.
Dashboard, Monatsverlauf und Jahreskarten zählen ebenfalls nur diese Positionen.
Den Anteil der Wohnung an den übrigen nennt die Jahreskarte nur den Vermieter:innen, nachrichtlich und in keiner Summe.
Fixkosteneingabe, Fixkosten-Ansicht und Stammdaten zeigen die Positionen ohne das Häkchen in einem eigenen Block "Nicht im Mietvertrag vereinbart" unter den übrigen, die Reihenfolge wird je Block geändert.
Es ersetzt nicht die Berechnungslogik: Eine teilweise umlagefähige Position teilen die Vermieter:innen über die Logik der Fixkosteneingabe auf.
Keine Abweichung von ADR 0001, der nur einen jahresweisen Stammdaten-Block für Logik/Typ/Wert verworfen hat.
_Avoid_: umlegbar, abrechenbar (das ist die Vollständigkeit eines Abrechnungsjahres)

**Stromverbrauch weiterberechnen**:
Ein haus-weites Ja/Nein-Flag in den Stammdaten, ob der Stromverbrauch einer vermieteten Wohnung (ohne Wallbox; bei Wohnung 1 der Rest des Netzbezugs, bei Wohnung 2 der Zwischenzähler) in deren Jahresabrechnung weiterberechnet wird.
Das Flag gilt für Wohnung 1 und Wohnung 2 gleich.
Bei Eigennutzung gilt es nicht, dort steht der Strom immer in der Abrechnung.
Die Tabelle steht unter **Wohnungsstatus**.
Der Stromverbrauch ist keine Betriebskostenart, deshalb ein eigenes Flag statt des Umlagefähig-Flags einer Kostenposition.

**Fixkosteneingabe**:
Eine monatliche Erfassung, analog zur Ablesung, aber **genau eine je Monat** (beim Anlegen, beim Ändern des Monats und beim CSV-Import erzwungen, per UNIQUE-Index abgesichert; anders als bei Ablesungen gibt es keine untermonatigen Zusatzeingaben): Personenzahl je Wohnung (Dezimalzahl mit höchstens 2 Nachkommastellen, z. B. 1,25; 0 erlaubt; die einzige Personenzahl der App), die vier Preise (Strom, Einspeisung, Frischwasser, Abwasser; Pflicht im Formular, 0 erlaubt), die **Wallbox-Zuordnung**, die **PV-Reihenfolge** und das Häkchen "Einspeisevergütung an Wohnung 1 gutschreiben" (Gruppe "Preise und Einstellungen des Monats"), in den Monaten eines **Mietverhältnisses** (ohne jedes bei Status Vermietung) Nebenkostenabschlag, **Miete** und **Einmalzahlung** und für jede Kostenposition ihre Berechnungslogik, ihr Typ und ihr Wert.
Eine **vollständige Eingabe** hat alle vier Preise erfasst, sonst ist sie unvollständig.
Anders als die Ablesung hängt sie nicht von einer Vorperiode ab (kein Verbrauch, keine Zählerstand-Differenz); Logik/Typ/Wert sind, wie Personen und der Nebenkostenabschlag, je Eingabe unabhängig gespeichert und von der letzten Eingabe vorbelegt, nicht jahresweise zentral gepflegt.
_Avoid_: Fixkosten-Eintrag, Fixkosten-Periode, Fixkosten-Eingabe (mit Bindestrich)

**Fixkosten fehlen**:
Der Zustand einer Ablesung, deren Abrechnungsmonat keine vollständige Fixkosteneingabe hat, also keine Eingabe oder eine unvollständige ("Fixkosten für <Monat> fehlen" bzw. "sind unvollständig"). Die Ablesung ist dann nicht berechenbar, ohne Rückgriff auf einen anderen Monat; Zählerstände und Differenzen bleiben sichtbar. Technisch ein eigener Grund neben dem **Teilstand**, deshalb darf auch eine ältere Ablesung ihn haben.
_Avoid_: Preise fehlen, Personen fehlen

**Kostenposition**:
Eine der festen Positionen (Grundsteuer, Wohngebäudeversicherung, Deichbeiträge, Abfallwirtschaft, Grundpreise Strom/Wasser/Abwasser/Internet, Wärmepumpen-Wartung, PV-Anlagen-Wartung, Streaming-Dienste, Sonstige Kosten) - Struktur so fix wie die Zähler, geseeded wie `meters`. Ihre Logik/Typ/Wert sind dagegen an der jeweiligen Fixkosteneingabe gepflegte Daten.

**Berechnungslogik**:
Die Regel, nach der eine Kostenposition auf Wohnung 1/2 aufgeteilt wird: Je Wohneinheit (50/50), Je anteiliges Flurstück, Je anteilige Wohnungsgröße, Je Anzahl Personen (aus derselben Fixkosteneingabe), oder vollständig Wohnung 1 bzw. Wohnung 2 (100/0).
_Avoid_: Verteilungsschlüssel, Split (das ist die Heizungs-Gewichtung, ein anderer Begriff)

**Sonderkosten**:
Eine Rechnung, die in keine **Kostenposition** und keine **Ablesung** passt (defekte Heizungspumpe, neue Spülmaschine, Zaun), als Eintrag auf der Seite "Sonderkosten": Abrechnungsmonat, Betreff, optionale Kurzbeschreibung, Art, optionale Firma, optionale Rechnungsnummer, optionales Rechnungsdatum, Betrag (brutto), **Objekt** und das Häkchen **umlegbar**, dazu **Bezahlt am** und die Auswahl "Für die Steuer". Der Betrag fällt voll in den Abrechnungsmonat, er wird nicht durch 12 geteilt. Das Rechnungsdatum ist nur eine Angabe zur Rechnung und bestimmt den Abrechnungsmonat nicht. Sonderkosten sind ein eigener Posten statt einer Pseudo-Kostenposition: Die Kostenpositionen bleiben die feste Liste, siehe ADR 0005.
Umlegbar: Nur Einträge mit Häkchen wirken wie eine weitere Zeile bei den Fixkosten ihres Abrechnungsmonats (Monatssumme, Jahreskarten, Saldo, Jahresabrechnung).
Die Vermieter:in trägt alle anderen, außer den Einträgen **Schon in den Fixkosten enthalten**.
Sie stehen in der Sonderkosten-Übersicht und, für Vermieter:innen und mit dem Recht "Sonderkosten sehen", als Betrag "trägt Vermieter:in" in der Zeile "Sonderkosten" der Jahreskarte (ohne Einfluss auf Summe, Saldo und Abrechnung).
Das Häkchen entscheidet allein, der **Wohnungsstatus** nicht (wie bei **Umlagefähig**), und es ist je Eintrag gesetzt, nicht je Art.
Objekt: Ganzes Haus, Wohnung 1 oder Wohnung 2. Wohnung 1 und Wohnung 2 legen den ganzen Betrag auf diese Wohnung. Ganzes Haus teilt ihn nach einer **Berechnungslogik** (Je Wohneinheit, Je anteiliges Flurstück, Je anteilige Wohnungsgröße oder Je Anzahl Personen), je Anzahl Personen nur, wenn der Abrechnungsmonat eine **Fixkosteneingabe** hat, sonst ist der Eintrag noch nicht berechenbar und zählt nirgends.
Jahreskarte: Je Wohnung steht unter "Miete" (bei Eigennutzung nach dem Saldo) die Zeile "X € bereits umgelegt · Y € trägt Vermieter:in" für das Anzeigejahr bis zum gewählten Monat.
Sie steht nur, wenn es für die Wohnung einen Eintrag gibt, mit beiden Werten, und für Mieter:innen nur mit dem Recht "Sonderkosten sehen".
X ist der umgelegte Anteil der Wohnung wie in den Fixkosten.
Y sind die nicht umlegbaren Einträge ohne die, die **Schon in den Fixkosten enthalten** sind (eine Wohnung nur mit solchen Einträgen hat die Zeile nicht): Objekt Wohnung 1 oder 2 ganz bei dieser Wohnung, Objekt Ganzes Haus je zur Hälfte (Wohnung 1 auf den Cent gerundet, Wohnung 2 der Rest, zusammen genau der Rechnungsbetrag).
Ein nicht umlegbarer Eintrag legt keinen Abrechnungsmonat und kein Jahr an und zählt, sobald sein Monat im Dashboard wählbar ist.
Ein umlegbarer Eintrag mit Objekt Ganzes Haus und Logik Je Anzahl Personen braucht die Fixkosteneingabe seines Abrechnungsmonats, ohne sie ist er nicht berechenbar und zählt nirgends.
In der Jahresabrechnung steht eine Zeile "Sonderkosten" in der Kostenübersicht und die **Anlage** 8 mit allen Einträgen der abgerechneten Wohnung.
"Gesamt" der Zeile ist die Summe der Rechnungsbeträge genau dieser Einträge, nicht aller Sonderkosten des Hauses.
Die Seite Sonderkosten mit Anlegen, Korrigieren, Löschen sowie CSV-Export und -Import (Import nur, solange noch keine Sonderkosten existieren) ist den Vermieter:innen fest vorbehalten.
_Avoid_: Umsetzung (heißt jetzt **Objekt**), Sonderposten, Einmalkosten, Sonder-Kostenposition (Sonderkosten sind keine **Kostenposition**: keine feste Struktur, kein Typ, kein Jahreswert, kein Umlagefähig-Flag in den Stammdaten)

**Schon in den Fixkosten enthalten**:
Ein Häkchen je **Sonderkosten**-Eintrag (Vorgabe aus) für eine Rechnung, deren Betrag schon als **Kostenposition** in der **Fixkosteneingabe** steht, etwa eine jährliche Wartung.
Der Eintrag ist dann nur ein Beleg: Er bleibt in der Liste und in den Summen der Seite Sonderkosten ("Gesamt" und "trägt Vermieter:in"), zählt aber nicht in Abrechnung, Monatsübersicht, Jahreskarte und Steuerübersicht.
Die Fixkosten ändern sich nicht, die App ordnet den Eintrag keiner Kostenposition zu.
Er ist nie umlegbar, "Umlegbar", Berechnungslogik und "Für die Steuer" sind in der Maske ausgeblendet, die gespeicherte Auswahl "Für die Steuer" gilt wieder, wenn das Häkchen entfernt wird.
Nur Vermieter:innen sehen und setzen es, in der Liste steht "schon in den Fixkosten" statt der Zuordnung.
In der CSV steht es als letzte Spalte `in_fixkosten` (0 oder 1, beim Import darf sie fehlen oder leer sein).
_Avoid_: Beleg-Eintrag, doppelt erfasst

**Zuordnung (Sonderkosten)**:
Wer einen Sonderkosten-Eintrag trägt: die Vermieter:in (nicht umlegbar), Wohnung 1, Wohnung 2 oder beide Wohnungen nach der **Berechnungslogik** des Eintrags (Objekt Ganzes Haus, umlegbar). Zur Zuordnung gehört, ob der Eintrag **berechenbar** ist, ein nicht berechenbarer Eintrag zählt nirgends. Die Zuordnung sagt, wer zahlt, das **Objekt** sagt, worauf sich die Rechnung bezieht.
Im Code bestimmt `calc.SonderkostenMonate` je Wohnung, welche Einträge zählen und unter welchem Schlüssel.
Seine Liste aus `MonatsSonderkosten` (samt dem Eintrag) lesen Dashboard und die Anlage Sonderkosten, es gibt keine zweite Herleitung.
_Avoid_: Umsetzung, Träger, Verteilung

**Typ (jährlich/monatlich)**:
Ob eine Kostenposition in dieser Eingabe einen Jahreswert hat, der für die Monatsanzeige automatisch durch 12 geteilt wird ("jährlich"), oder ob ihr Wert direkt der Monatsbetrag ist ("monatlich").

**Jahreswert**:
Der Jahresgesamtbetrag einer in dieser Eingabe "jährlich"-typisierten Kostenposition.

**Monatswert**:
Der einer Kostenposition für einen konkreten Monat tatsächlich zugerechnete Betrag - bei "jährlich" `Jahreswert / 12`, bei "monatlich" direkt der erfasste Wert.

**Flurstück / Flurstücksgröße**:
Die Grundstücksgröße je Wohnung (`apartments.flurstueck_groesse`), Grundlage der Berechnungslogik "Je anteiliges Flurstück" (z.B. für Deichbeiträge). Wie die Wohnungsgröße ein aktueller Einzelwert, nicht historisiert - auf der Stammdaten-Seite gepflegt.

**Nebenkostenabschlag**:
Die monatliche Vorauszahlung je Wohnung (Tabelle `nebenkosten_abschlaege`), an der jeweiligen Fixkosteneingabe erfasst wie ein monatlich-typisierter Wert, aber keine Kostenposition - deckt Fixkosten UND Verbräuche gemeinsam ab, zählt nicht in die Fixkosten-Summen und hat keine Berechnungslogik (direkter Wert je Wohnung, kein Split).
Das Formular erfasst ihn in den Monaten eines **Mietverhältnisses**, auch bei heutiger Eigennutzung, ohne jedes bei Status Vermietung (Pflicht, 0 erlaubt), sonst gibt es kein Feld. Ein früher gespeicherter Wert bleibt erhalten, ein fehlender zählt als 0.
_Avoid_: Abschlag ohne "Nebenkosten"-Präfix (zu unspezifisch), Vorauszahlung

**Vorschlag Nebenkostenabschlag**:
Der monatliche Betrag, den die Seite Abrechnung der Vermieter:in je vermieteter Wohnung aus dem letzten abgeschlossenen Jahr vorschlägt.
Ein Jahr ist dafür ab dem 31.12. abgeschlossen, sobald der Dezember erfasst ist.
Er wird nirgends gespeichert und ändert keinen Nebenkostenabschlag.
Der Einzug kommt aus dem laufenden **Mietverhältnis**.
Zur Abrechnung des laufenden Mietverhältnisses, solange es noch einen Planmonat hat, gehört dazu das vorausgewählte Häkchen "Neuen Abschlag mitschicken" mit änderbarem Betrag (ganze Euro, mindestens 1) und Startmonat samt Rechnung.
Die Auswahl steht in der Adresse der Seite und wird nicht gespeichert.
Mit Häkchen kündigt das **Anschreiben** den **neuen Nebenkostenabschlag** an, der Anhang bekommt die **Anlage** "Hochrechnung der zwölf Monate" und den **Zahlungsplan**.
Frühester Startmonat ist der erste nach den Planmonaten, die das Guthaben mit dem neuen Betrag voll deckt.
Für Monate, die von vor dem Einzug stammen, zeigt er einen Hinweis.
_Avoid_: Abschlagsberechnung, Prognose

**Ersatzmonat**:
Der gemessene Monat desselben Jahres, dessen Verbrauch im Vorschlag Nebenkostenabschlag für einen Monat vor dem Einzug zählt (für den Januar der Dezember).
Hat der August im ersten Erfassungsjahr keinen Verbrauch, steht der September für ihn ein, auch wenn er dann mehr als einen Monat umfasst.

**Einmalzahlung**:
Ein optionaler Betrag je Wohnung und Monat der Vermietung (Tabelle `einmalzahlungen`), an der Fixkosteneingabe für den Monat erfasst, in dem gezahlt wurde.
Positiv ist eine Einzahlung der Mieter:in (wie ein Abschlag), negativ eine Auszahlung an die Mieter:in.
Gedacht für den Ausgleich eines Saldos aus einem Vorjahr.
Format wie der Abschlag (negativ erlaubt), aber nie vorbelegt und kein Pflichtfeld: ein leeres Feld oder 0 (nach Rundung auf 2 Stellen) löscht den gespeicherten Wert, fehlt das Feld ganz, bleibt er.
Ein fehlender Eintrag zählt als 0.
Die Betragsprüfung ist dieselbe wie bei den anderen Zahlenfeldern (endlich, höchstens 1.000.000).
Es gibt sie in denselben Monaten wie die Felder eines **Mietverhältnisses**; in anderen zählt ein gespeicherter Wert nirgends, bleibt aber unverändert in der Datenbank und gilt wieder, sobald der Monat vermietet ist.
Die Regel steht an einer Stelle im Code (`store.WirksameEinmalzahlung`).
Im CSV die letzten zwei Spalten `einmalzahlung_1`, `einmalzahlung_2` (nach den Preisen und Einstellungen des Monats), Zahlenformat wie bei den anderen CSV-Zahlen.
Der Export lässt die Zelle eines Monats ohne das Feld leer.
Der Import liest die Spalten, wenn sie da sind (eine ältere Datei ohne sie bleibt gültig), eine leere Zelle oder 0 löscht eine gespeicherte Einmalzahlung (fehlen die Spalten ganz, bleibt sie), und lehnt einen Wert ungleich 0 für einen Monat ohne das Feld mit der Meldung ab, dass die Stammdaten bzw. die Mietverhältnisse zuerst wiederhergestellt werden müssen.
Sichtbarkeit: Die Vermieter:in sieht die Einmalzahlung immer.
Angemeldete Mieter:innen sehen die ihrer eigenen Wohnung ohne eigenes Recht: als Balken im Dashboard und im Fixkosten-Detail, wenn "Fixkosten sehen" angehakt ist, in beiden Fällen innerhalb der **Sichtgrenze**.
_Avoid_: Sonderzahlung, Nachzahlung (so heißt das Ergebnis einer Abrechnung)

**Miete**:
Die monatliche Miete je Wohnung (Tabelle `mieten`), an der Fixkosteneingabe erfasst wie der Nebenkostenabschlag, aber reine Einnahmen-Information: keine Kostenposition, keine Berechnungslogik, geht in keinen Saldo, Übertrag und keine Abrechnung ein.
Das Formularfeld und die Anzeige (Jahressumme in der Jahreskarte) heißen "Miete". Im Code und in älteren Texten steht für die Jahressumme auch "Mieteinnahmen".
Die Jahressumme zählt nur die Monate des **Mietverhältnisses** der Jahreskarte.
Wie der Abschlag in den Monaten eines **Mietverhältnisses** erfasst, ohne jedes bei Status Vermietung (Pflicht, 0 erlaubt, vorbelegt aus demselben Mietverhältnis), sonst gibt es kein Feld.
Ein früher gespeicherter Abschlag einer inzwischen eigengenutzten Wohnung zählt weiter, im Leerstand zählt er in keinem Saldo; beim Korrigieren bleibt er unverändert.
Im CSV immer `abschlag_1`, `abschlag_2`, `miete_1`, `miete_2`, eine leere Zelle heißt nicht erfasst, Export und Import übernehmen jeden Wert.
Sichtbarkeit: Die Vermieter:in sieht die Miete immer.
Angemeldete Mieter:innen sehen sie im Fixkosten-Detail und auf der Jahreskarte nur mit dem Wohnungs-Recht "Miete sehen" und nur für die eigene Wohnung, die Liste der Eingaben und der Monatsverlauf zeigen keine Miete.
Die Steuerübersicht nennt sie "Kaltmiete", wie die Anlage V.
_Avoid_: Kaltmiete (außerhalb der Steuerübersicht), Mietzahlung

**Abrechnungszeitraum**:
Der Zeitraum einer Jahresabrechnung: das Kalenderjahr, im ersten Erfassungsjahr ab dem Datum der ersten Ablesung (dem Ausgangsstand, der selbst keinen Verbrauch liefert) bis 31.12.
Fixkosteneingaben und Nebenkostenabschläge sind dort erst ab dem Folgemonat des Ausgangsstands nötig, beginnt das Mietverhältnis im Monat des Ausgangsstands, schon in diesem: Der Einzugsmonat zählt.
Der Verbrauch jeder späteren Ablesung ist die Differenz zur vorherigen, deshalb ist er im Zeitraum immer berechenbar.

Hat die Wohnung **Mietverhältnisse**, wird je Mietverhältnis abgerechnet: Der Zeitraum ist der Schnitt aus Kalenderjahr, Mietverhältnis und Erfassung.
Auf der Abrechnungsseite lässt sich der Zeitraum per Häkchen auf volle Monate eingrenzen (Von-/Bis-Monat), nur innerhalb des Mietverhältnisses.
Ein Monat gehört ganz in den Zeitraum, in den die Ablesung seines Abrechnungsmonats fällt, auch bei einem Wechsel mitten im Monat.
Name und Anschrift kommen aus dem gewählten Mietverhältnis, die App speichert keine Abrechnung: den verschickten Stand als PDF sichern.
Die Frist nach § 556 Abs. 3 BGB endet am Ende des zwölften Monats nach dem Zeitraumende.
Ein Zeitraum liegt immer innerhalb eines Kalenderjahres.

**Mangel** (Abrechnungsprüfung):
Ein Grund, warum für ein Jahr und eine Wohnung noch keine Jahresabrechnung entstehen kann: fehlende oder unvollständige Ablesung (Teilstand) eines Abrechnungsmonats, fehlende, unvollständige oder mehrfache Fixkosteneingabe eines Monats, fehlende Pflicht-Stammdaten. Die Prüfung liefert alle Mängel auf einmal, jeweils mit dem Ort zum Beheben, statt einer Abrechnung. Ein fehlender Nebenkostenabschlag ist kein Mangel (zählt als 0).
_Avoid_: Fehler, Warnung

**Jahresabrechnung**:
Die Nebenkostenabrechnung einer Wohnung für einen Abrechnungszeitraum, live aus den vorhandenen Daten berechnet und nichts festgeschrieben.
Jedes **Mietverhältnis** eines Jahres hat seine eigene, nach den Regeln der Vermietung auch bei heutiger Eigennutzung.
Die interne Übersicht bei Eigennutzung enthält nur die Monate außerhalb der Mietverhältnisse.
Sie zeigt nur umlagefähige Kostenpositionen: Fixkosten und die Tabelle "Verbrauchsabhängig" mit den Zeilen Heizung, Wasser sowie Strom der Wohnung, wenn es die Tabelle unter **Wohnungsstatus** erlaubt, und ihre Wallbox, wenn ihr ein Anteil zugeordnet ist.
Wasser, Strom und Wallbox tragen "Gemessener Verbrauch".
Die Spalte "Anteil / Verbrauch" zeigt Prozent bei Heizung, m³ bei Wasser, kWh bei Strom und Wallbox.
Je Position steht der Anteil als Summe der je Monat auf den Cent gerundeten Monatsanteile, wie im Dashboard (daher sind wenige Cent Abweichung zu "Gesamtkosten mal Prozentsatz" möglich).
Wechselt die Berechnungslogik einer Position im Zeitraum, gibt es je zusammenhängendem Zeitraum gleicher Logik eine Zeile.
Eine Position, für die die abgerechnete Wohnung nichts zahlt (z. B. voll der anderen Wohnung zugerechnet), erscheint nicht.
_Avoid_: Betriebskostenabrechnung ("Betriebskosten" meint nur die Kosten, ohne den Strom der Wohnung)

**Anschreiben**:
Die erste Seite der **Jahresabrechnung** einer vermieteten Wohnung, für ein DIN-lang-Kuvert mit Fenster: Rücksendeangabe, Anschrift, Datum, Betreff, Anrede, Übersicht, ein Absatz zum Ergebnis und Gruß.
Es steht nur vor der Abrechnung eines **Mietverhältnisses** über seinen ganzen Zeitraum, nicht vor der internen Übersicht, nicht bei abweichendem Zeitraum und nicht ohne berechenbares Ergebnis.
Die Übersicht zeigt die Beträge der Saldoberechnung, Betriebskosten, Strom und Wallbox als eine Zeile Kosten.
Im zuletzt abgeschlossenen Jahr nennt es bei einem Guthaben die **Verrechnung** mit ihren Monaten oder, nach einem Auszug, die Bitte um die Kontoverbindung.
Mit dem Häkchen für den neuen Abschlag folgt der Abschnitt "Neuer Nebenkostenabschlag".
Nur im zuletzt abgeschlossenen Jahr bittet es bei einer Nachzahlung um Überweisung innerhalb von 30 Tagen, ohne IBAN ohne Kontoangaben.
Es spricht die Mieter:innen mit "Sie" oder "du" an und sagt nie "wir", "uns" oder "ich".
_Avoid_: Begleitschreiben, Deckblatt

**Verrechnung**:
Ein Guthaben aus dem zuletzt abgeschlossenen Jahr wird nicht ausgezahlt, sondern mit den nächsten Nebenkostenabschlägen verrechnet: ganze Monate mit 0 €, nach dem ersten bezahlten Monat keiner mehr.
Gezählt wird mit dem bisherigen Abschlag, mit neuem Abschlag ab dem frühesten Start mit dem neuen Betrag; bei einem späteren Start gilt davor der bisherige.
Verrechnet wird das **Ergebnis** samt Übertrag Vorjahre, der Rest geht mit dem Übertrag in die nächste Abrechnung.
Der bisherige Abschlag ist der letzte im Abrechnungszeitraum erfasste **Nebenkostenabschlag** über 0 €.
Nach einem Auszug vor dem ersten Planmonat wird das Guthaben ausgezahlt.
Sie steht nur im **Anschreiben**, im **Zahlungsplan** und in der Rechnung unter der Auswahl, die App speichert nichts davon.
_Avoid_: Aufrechnung, Gutschrift (so heißt die PV-Gutschrift)

**Zahlungsplan**:
Die **Anlage** "Zahlungsplan Nebenkostenabschlag": je Monat, was zu zahlen ist, über zwölf Monate ab dem Monat nach dem Druckdatum, bei Druck im Januar nach dem Abrechnungsjahr schon ab diesem Januar.
Ein Auszug beendet ihn mit dem Auszugsmonat.
Er steht nur im zuletzt abgeschlossenen Jahr und nur mit dem Häkchen für den neuen Abschlag oder wenn mindestens ein Monat verrechnet wird.
_Avoid_: Ratenplan, Abschlagsplan

**Übertrag Vorjahre**:
Der Saldo (Nebenkostenabschlag plus **Einmalzahlung** minus Kosten nach Abrechnungs-Logik) aller Monate vom Startmonat bis zum Monat vor dem Zeitraum der Jahresabrechnung, Anfangswert des kumulierten Saldos der Monatstabelle.
Startmonat ist der spätere vom Einzugsmonat des abgerechneten **Mietverhältnisses** und dem Monat der ersten Ablesung, kein Übertrag geht von einem Mietverhältnis ins nächste.
In der internen Übersicht bei Eigennutzung zählen die Monate außerhalb der Mietverhältnisse.
Er geht immer in das **Ergebnis** ein.
Ein bezahlter früherer Saldo ist als Einmalzahlung zu erfassen, sonst bleibt er im Übertrag stehen (die Tabelle nennt das neben der Zeile).
Hat ein Monat dieses Bereichs einen Mangel, ist er nicht berechenbar und entfällt mit Hinweis.
Nicht der Dashboard-Saldo: Der läuft ab demselben Startmonat ohne Übertrag durch.
Im Code `abrechnung.Berechne` (`internal/abrechnung/berechnung.go`): Übertrag und Jahresabrechnung falten ihre Monate gleich (`calc.Monatswerte`) und summieren mit `calc.Verlauf`, der Übertrag ist dessen Startwert.
_Avoid_: Vortrag, Saldovortrag

**Anlage**:
Ein nummerierter Teil des Anhangs der Jahresabrechnung (1 Verteilung des PV-Stroms mit der PV-Reihenfolge des Zeitraums, 2 Verteilerschlüssel bis 7 Verbrauchsübersicht, dann Sonderkosten nur mit umlegbaren Sonderkosten, dann die Hochrechnung der zwölf Monate nur mit neuem Abschlag, dann der **Zahlungsplan** mit neuem Abschlag oder bei einer **Verrechnung**, zuletzt Zählerstände, ohne Lücke nummeriert), aufgelistet auf der ersten Seite der Abrechnung (nach dem **Anschreiben**) und im Druck nicht umbrechend.
Die Zählerstände stehen als letzte Anlage allein im Querformat.
Verbrauchsübersicht und Zählerstände einer vermieteten Wohnung zeigen nur die Zähler, die in mindestens einem Monat des Zeitraums in einen ihrer Beträge eingehen (direkt, über einen Anteil oder über die PV-Verrechnungskaskade), fett nur die, deren Verbrauch ihr eigene Kosten zuordnet. Die interne Übersicht bei Eigennutzung zeigt alle.

**Jahressaldo**:
Der Saldo des Abrechnungszeitraums allein, ohne Übertrag: Vorauszahlungen (Nebenkostenabschläge des Zeitraums, ein fehlender zählt als 0) plus die **Einmalzahlung** des Zeitraums minus die Betriebskosten der Jahresabrechnung minus den Strom der Wohnung minus die Wallbox plus die PV-Gutschrift, jeweils nur, wenn der Posten laut Tabelle unter **Wohnungsstatus** in der Abrechnung steht.
Er ist kein eigener Wert der Abrechnung mehr und steht nirgends auf der Seite: Das **Ergebnis** oben ist der Endsaldo.
Er ist die Änderung des Saldos über den Zeitraum (Endsaldo minus Übertrag Vorjahre) und bei lückenlosen Daten gleich der Änderung des Dashboard-Saldos über das Jahr.
_Avoid_: Jahresergebnis

**Ergebnis** (der Jahresabrechnung):
Der Saldo oben auf der Abrechnung (Guthaben, Nachzahlung oder Ausgeglichen): der Endsaldo der Monatstabelle, also derselbe Wert wie in ihrer Summenzeile.
Er umfasst den **Übertrag Vorjahre**, alle Vorauszahlungen und **Einmalzahlungen** des Zeitraums, die Kosten und die PV-Gutschrift, die Saldoberechnung neben dem Ergebnis listet diese Posten.
Ein bezahlter früherer Saldo gleicht den Übertrag nur aus, wenn er als Einmalzahlung erfasst ist.
Ist der Übertrag nicht berechenbar, zeigt das Ergebnis "nicht berechenbar" mit dem Grund, ohne Zahlungsaufforderung (Frist, Bankverbindung).
Im Code `Jahresabrechnung.Saldo` (nil bei nicht berechenbarem Übertrag) und `Monatsverlauf.Endsaldo` (`internal/abrechnung/berechnung.go`), die Saldoreihe `calc.Saldoverlauf` (`internal/calc/saldoverlauf.go`).
_Avoid_: Jahressaldo (so heißt der Saldo des Zeitraums ohne Übertrag)

**Guthaben / Nachzahlung**:
Der fortlaufend seit Erfassungsbeginn kumulierte Saldo aus Nebenkostenabschlag plus **Einmalzahlung** minus Fixkosten minus Verbräuche einer Wohnung (kein Reset zum Jahreswechsel).
Außerhalb der Mietverhältnisse zählt bei Eigennutzung ein gespeicherter Wert der Einmalzahlung nicht.
Jedes **Mietverhältnis** hat seinen eigenen: Er beginnt bei 0 mit seinem ersten Monat und endet mit seinem letzten, nichts geht ins nächste über.
Ein **Leerstand** hat keinen Saldo; die Monate der Eigennutzung außerhalb der Mietverhältnisse führen zusammen einen.
Auf dem Dashboard beginnt er bei 0 mit der ersten Fixkosteneingabe seines Zeitraums, einen **Übertrag Vorjahre** kennt es nicht.
Bis zum letzten Monat eines Abrechnungszeitraums stimmt er bei lückenlosen Daten mit dem **Ergebnis** der Jahresabrechnung überein.
Beide zählen dieselben Posten, siehe **Umlagefähig** und **Wohnungsstatus**.
Die Jahreskarte zeigt ihn nur für eine vermietete Wohnung oder mit einer **Kartenwahl** (bei "Alle Monate zusammen" als Summe mehrerer), der Monatsverlauf (Reiter "Abschlag") für jede.
Positiv heißt Guthaben, negativ Nachzahlung, exakt null Ausgeglichen.
Im Code der Typ `calc.AbschlagSaldo` (`internal/calc/abschlagsaldo.go`), die Monatswerte und die Monat-für-Monat-Summierung (`calc.Monatswerte`, `calc.Verlauf`, darunter `calc.Saldoverlauf`; `internal/calc/monatsverlauf.go`) gelten für Dashboard und Jahresabrechnung gleich, mit denselben Posten.
