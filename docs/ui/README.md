# Lokale Web-GUI für die Dateianalyse

Der [Funktionsabgleich](funktionsabgleich.md) zeigt je Aufgabe die Eingaben, die lokalen Berechnungen und offene Punkte.

## [Klickbaren Prototyp öffnen](prototyp.html)

Die HTML-Datei lokal speichern und im Browser öffnen. Auf GitHub öffnet „Download raw file“ die Datei
zum Speichern. Der Prototyp läuft offline ohne Server, Startcode, Installation oder persönliche Aufnahme.
Die lokale Bedienprobe berechnet Pegel, Filterung und Spektren. Die Chorus-Befunde sind Beispieldaten.

### Bedienwege

- **Einrichten** bietet Prüfsignal, PCM16-WAV mit 48 kHz oder Synthesizer. Bei „Additiv“ die 32 Teiltonpegel
  bearbeiten, bei „Subtraktiv“ Tiefpass und Resonanz einstellen. Die ADSR-Grafik zeigt zwei Sekunden.
- **Analyse** zeigt Fortschritt und Abbruch. **Ergebnisse** erlaubt den Vergleich von Eingang und Ausgang.
- **FFT & IR** zeigt am Ergebniscursor das Spektrum. „Filter-IR“ verwendet den Filter aus „Einrichten“.
- **Quellenvergleich** vergleicht nach einem Syntheseauftrag dessen Quelle mit den zugelassenen Varianten.
  Bei anderen Aufträgen dient ein gefilterter Sägezahn als Beispiel.
- **Stimmen** simuliert die Ereigniszuordnung. „16 Noten laden“ und danach „Note-on“ prüft den Überlauf.
  Für den FIFO-Test zweimal dieselbe Note starten und einmal freigeben. Die ältere Stimme geht in Release.
- **Werkstatt** führt durch die einzelnen Aufgaben. Die Fachfelder behalten beim Aufgabenwechsel
  ihren Entwurfsstand. Der Rückweg vom lokalen Werkzeug öffnet wieder die zuletzt bearbeitete Aufgabe.
- **Prüfprotokoll** bietet eine lokale Pegelberechnung und ein manuelles Protokoll für Messungen,
  Gegenproben und Betriebsbedingungen.

### Bedienprobe ausprobieren

1. In „Werkstatt“ nach „ADSR“ suchen und „Modulation erzeugen“ öffnen. Attack auf 80 ms setzen
   und „Eingaben prüfen“ wählen. Vor der Bestätigung die wirksamen Werte prüfen.
2. Die Bedienprobe starten und schrittweise abschließen. Für einen Abbruch die Rückfrage bestätigen.
   „Fortsetzen“ führt in denselben Schritt zurück. Eingabeentwürfe und die letzte Bestätigung
   bleiben beim Aufgabenwechsel verfügbar.
3. „ADSR in den Synthesizer übernehmen“ öffnet den lokalen Entwurf. Die Hüllkurve zeigt die geänderte
   Attack-Zeit. Den Auftrag dort ausdrücklich starten. Erst dieser Schritt verarbeitet das Signal.
4. Über „Werkstatt“ zum bestätigten Entwurf zurückkehren. Einen Wert ändern und „Gegenprobe“ auslösen.
   Der zuletzt bestätigte Stand lässt sich wieder öffnen. Die Beispielantwort zeigt den vorgesehenen Befund.
5. „Bestätigte Einstellungen speichern“ sichert die gewählten Entwürfe als JSON. Die Merkliste vergleicht
   die festen Fallvarianten separat. Beide bleiben bis zum Neuladen im Browser.

### Berechnung und Bedienprobe unterscheiden

Die 156 Aufgaben bieten 342 Eingabefelder und 13 Wege durch die Werkstatt. Die angezeigte Gegenprobe
erklärt den fachlichen Grenzfall. Ein lokaler Feldfehler blockiert die Freigabe und erhält den Entwurf.
Bei „Transformation“ beispielsweise die Länge 1024 Frames und als Hop 2048 Frames setzen. Die Prüfung
markiert den Hop. Nach Korrektur auf 256 Frames lassen sich Fenster und Länge an die FFT übergeben.

Einige Aufgaben öffnen nach Bestätigung ein vorhandenes Werkzeug. Die Übernahme überträgt die genannten Werte.
Eine gesperrte Aktion erklärt die lokale Grenze. In den übrigen Aufgaben dient der bestätigte Stand zum
Vergleichen und Speichern der Einstellungen. Der Rückweg führt zur zuletzt geöffneten Aufgabe derselben Seite.
Beim Neuladen gehen die Eingaben verloren. Vorher Entwürfe und Prüfnotizen getrennt speichern.

### Lokale Gegenproben

- **Pegelprobe** im Prüfprotokoll vergleicht 1025 Frames am Stück, als drei Blöcke und sampleweise.
  Das Restfenster enthält ein Sample Stille. Der JSONL-Download umfasst beide Fenster und den Abschluss.
- **Sitzung öffnen** in der Werkstatt führt durch eine simulierte lokale Sitzung. Nach dem Start die
  Verbindung trennen, im Hintergrund abschließen und neu verbinden. Die Zahl der Kernstarts bleibt eins.
- **Prüfziel öffnen** führt zur zugehörigen Prüfkarte. Profil, Lauf, Herkunft und Beobachtung ausfüllen.
  Für ein positives Urteil muss ein unabhängiger Referenzlauf angegeben sein. Das Protokoll speichert die manuelle
  Einstufung. Der JSON-Download sichert die erfassten Nachweise vor Verlassen der Seite.

### Chorus-Beispiel

In „Einrichten“ die Beispielergebnisse öffnen.

1. **Anhören.** „Schleife aus“ anklicken, bis „Schleife an“ angezeigt wird. Mit „Abspielen“ starten.
   Der Kopf beginnt bei 0,500 s und springt bei 0,750 s auf 0,250 s zurück. Ziehen in der Wellenform
   oder die Eingabe von Start- und Endframe ändert den Bereich.
2. **Vergleichen.** „Beispiel zurücksetzen“ bringt den Cursor zu 0,500 s. Die Simulation liegt 4 ms
   unter der Messung. „Messwerte übernehmen“ gleicht die Kurven im gültigen Bereich an.
   Die Regler steuern die Anzeige. Das Testsignal bleibt unverändert.
3. **Befund prüfen.** Unter der Zeitachse die Messlücke wählen. Der Cursor springt zu 1,500 s. Die Aufnahme
   ist dort hörbar. Der Messwert fehlt. Der nächste Befund erklärt das unbestimmte Urteil ab 1,700 s.

Bei aktiver Schleife wiederholt der Player den Bereich vom Startframe bis direkt vor das gewählte Ende.

## Statische Ansichten

Drei statische Wireframes zeigen denselben Auftrag mit Beispieldaten.

[Einrichten](#einrichten) · [Analyse](#analyse) · [Ergebnisse](#ergebnisse)

## Einrichten

Die Datei umfasst 96 000 Frames. Links sind drei Module ausgewählt. Das geöffnete Modul zeigt seine
Parameter. Die rechte Spalte fasst die Auswahl vor dem Start zusammen.

![Einrichten mit Dateiauswahl, Modulparametern und Startfreigabe](einrichten.svg)

## Analyse

Die Eingabe von Auftrag 42 ist zu einem Viertel verarbeitet. Der Nutzer kann die laufende Analyse
abbrechen oder die Seite neu laden und die Verarbeitung unter derselben Kennung weiterverfolgen.

![Analyse mit 24 000 von 96 000 bestätigten Frames und Abbruchaktion](lauf.svg)

## Ergebnisse

Das Beispiel zeigt Frame 24 000 bei 0,500 Sekunden. Die gemessene Verzögerung beträgt 20 ms.
Die Simulation liegt mit 16 ms um 4 ms darunter. Bei 1,500 Sekunden endet die gültige Messspur.
Die gestrichelte Modellkurve setzt sich bis zum Ende fort.

![Ergebnisse mit Pegel, Spektrum, Tonhöhen, Effekten und Chorus-Vergleich](ergebnisse.svg)
