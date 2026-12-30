# Lokale Web-GUI für die Dateianalyse

Der [Funktionsabgleich](funktionsabgleich.md) zeigt für die 156 Aufgaben der Werkstatt die Eingaben und
ob der Browser rechnet oder eine vorbereitete Antwort zeigt.

## [Klickbaren Prototyp öffnen](prototyp.html)

Die HTML-Datei lokal speichern und im Browser öffnen. Auf GitHub öffnet „Download raw file“ die Datei zum
Speichern. Der Prototyp läuft offline ohne Server, Installation oder persönliche Aufnahme. Den Startcode zeigt
er nach „Sitzung beenden“ in einem nachgestellten Terminal.

Der Prototyp zeigt die Bedienung. Maßgebliche Berechnungen führt das Go-Programm `dsp-analyser` aus. Damit
sich die Abläufe ausprobieren lassen, rechnet der Browser Pegel, Filterung, Spektren und Töne vereinfacht
nach. Diese Werte sind keine Messergebnisse. Module mit dem Zeichen „Beispiel“ und „Chorus erkennen“ zeigen
vorbereitete Befunde.

In der Tonspur sind bestätigte Töne gefüllt und unsichere gestrichelt. Reicht die Auswahl von vier Tönen
nicht aus, nennen Anzeige, Tabelle und Export die Auswahlgrenze. Nicht ausgewählte Töne und vermutete
Grundtöne stehen dort als unsichere Alternativen. Die Spur umfasst Grundtöne von 82,4 bis 2093 Hz. Beim
gleitenden Testsignal und bei Instrumenten mit starken Obertönen erscheinen unsichere oder zusätzliche
Töne.

### Bedienwege

Die Navigation trennt die drei Arbeitsschritte von den Werkzeugen. Analyse und Ergebnisse sind erst nach
einem Auftrag erreichbar.

- **Einrichten** bietet Beispieldatei, eigene Audiodatei oder Synthesizer. Dateien lassen sich auch in das
  Fenster ziehen. Eigene Dateien sind PCM16 mit 48 kHz, höchstens 30 s lang und 6,5 MB groß. Stereo wird zu Mono
  gemischt. FLAC und MP3 sind wählbar, der Prototyp zeigt dafür nur eine Rückmeldung und dekodiert sie nicht.
  Bei RAW-Dateien fragt ein Formular Abtasttyp, Rate und Kanalzahl ab. „Vorschau anhören“ spielt den Synthesizer
  mit Signalweg ohne Auftrag. Bei „Additiv“ die 32 Teiltonpegel bearbeiten, bei „Subtraktiv“ Tiefpass und
  Resonanz einstellen. Die ADSR-Grafik zeigt zwei Sekunden. Bei einem ungültigen Wert führt „Zum Eingabefeld“ an
  die betroffene Stelle.
- **Weitere Klangbausteine** unter dem Synthesizer zeigen die Bedienung von Phase und Rauschen, Modulation,
  Teiltonfrequenzen, Sample und Körnern, LFO und freier Hüllkurve, Modulationsmatrix, MIDI-Ereignissen und
  analogen Abweichungen. Teiltöne, Operatoren, Stufen, Verbindungen und Ereignisse wählt eine Nummer,
  „übernehmen“ legt den Eintrag an. Offene Eingaben bleiben beim Wechsel der Nummer erhalten. Felder erscheinen
  nur, wenn sie zur gewählten Einstellung gehören.
  Der Kompressor hat einen eigenen Baustein für Detektor, Hold und Knie. Der Browser rechnet mit diesen Werten
  nicht. Vorschau, Auftrag und Projekt enthalten sie nicht, beim Neuladen gehen sie verloren.
- **Module** teilen sich in „Signalweg“ und „Analyse“. Filter, Kompressor und Delay bearbeiten das Signal.
  Die Analysen liegen in acht Gruppen, die Suche öffnet passende Gruppen. Der Browser rechnet Pegel, Spektrum
  und Töne. Die anderen Analysen liefern Beispielbefunde für die Beispieldatei ohne Signalweg. Bei anderen
  Eingaben nennt das Ergebnis sie als nicht berechnet. „Wirksames Profil“ führt benötigte Vorleistungen
  getrennt auf. Analysen mit einer zweiten Aufnahme oder Referenz stehen im Quellenvergleich.
- **Analyse** zeigt Übertragung, Fortschritt und Abbruch. Nach einem Abbruch öffnet „Teilstand ansehen“ die
  Werte bis zum letzten bestätigten Frame, der Export bleibt gesperrt. „Verbindungsverlust ausprobieren“ hält
  die Anzeige an, „Erneut verbinden“ holt den Stand nach. Übertragung und Verbindung sind nachgestellt. Nach dem
  Neuladen im selben Tab läuft der Auftrag unter derselben Kennung weiter, auch das letzte Ergebnis bleibt
  erhalten. Der Browser sichert dafür Profil, Stand und eigene Samples im Sitzungsspeicher des Tabs. Den bereits
  verarbeiteten Teil rechnet er beim Fortsetzen erneut. Während des Laufs sind die anderen Ansichten bedienbar,
  die Navigation zeigt den Fortschritt. Endet der Auftrag dort, führt eine Meldung zum Ergebnis. Ein neuer Start
  ist erst nach dem Abschluss möglich.
- **Ergebnisse** vergleicht Eingang und Ausgang und exportiert JSON, JSONL, CSV oder den Ausgang als WAV.
  Wellenform, Pegel, Spektrum, Töne, Befunde und Chorus teilen eine Zeitachse. Befunde stehen direkt über der
  Zeitachse und lassen sich nach Status und Modul filtern. „Befund anhören“ spielt den gewählten Befund als
  Schleife. Die Wiedergabeleiste bleibt im Zeitverlauf beim Scrollen sichtbar. Bei Stereo lässt sich für
  Wellenform, Pegel, Spektrum und Töne je Spur die Mono-Mischung, der linke oder der rechte Kanal anzeigen.
  Wiedergabe und Export verwenden die Mono-Mischung. „Stereo-Beispiel laden“ unter „Eigene Audiodatei“ liefert
  eine passende Aufnahme. Jede Spur lässt sich ausblenden. Ein Klick in die Spektrumspur wählt Zeit und
  Frequenz, ohne Wahl gilt das Maximum im Fenster. „Als Tabelle“ zeigt dieselben Werte mit Zeit, Einheit und
  Status. „Exportieren“ öffnet die Wahl von Format und Umfang, Escape schließt sie. Der Export enthält Pegel
  und Spektrum je Fenster sowie die Töne, wahlweise nur für die Auswahl. Beispieldaten fehlen im Export. Die
  Messwerte am Cursor stehen direkt unter der Zeitachse. „Maus und Tastatur auf der Zeitachse“ erklärt die
  Bedienung.
- **Projekt** ordnet Aufnahmen, Profile und übernommene Läufe in einer Datei, siehe
  [Projektdatei](#projektdatei).
- **FFT & IR** zeigt am Ergebniscursor das Spektrum. „Filter-IR“ verwendet den Filter aus „Einrichten“.
  „Raumantwort“ prüft bis zu acht Impulsantworten auf Format und Rate. Die gezeigten Nachhallzeiten sind
  Beispielwerte.
- **Hypothesen** enthält drei Register, die Pfeiltasten wechseln zwischen ihnen. Die Hypothesenschleife zeigt
  Schritt für Schritt, wie ein Modell vorgeschlagen, bewertet und angenommen oder verworfen wird. Jede der
  zehn Effektfamilien lässt sich freigeben, vorgeben oder ausschließen. Die Fehlerwerte der Schleife sind
  Beispieldaten. Der Quellenvergleich spielt zwei Spuren und ihre Differenz und berechnet Fehlermaße, bei
  Stereo auch je Kanal. Weitere Auswertungen wie Klangbild oder Filtermessung zeigen Beispielwerte. Er
  verlangt gleiche Rate, Länge und Kanalzahl. Fehlt eine Spur, steht der Grund neben „Spuren vergleichen“. Der
  Variantenvergleich vergleicht nach einem Syntheseauftrag dessen Quelle mit den zugelassenen Varianten. Bei
  anderen Aufträgen dient ein gefilterter Sägezahn als Beispiel.
- **Sitzung beenden** in der Kopfzeile verwirft Auftrag und Ergebnis. Danach verlangt die Seite den neuen
  Startcode.
- **Stimmen** simuliert die Ereigniszuordnung. „16 Noten laden“ und danach „Note-on“ prüft den Überlauf. Für
  den FIFO-Test zweimal dieselbe Note starten und einmal freigeben. Die ältere Stimme geht in Release.
- **Werkstatt** führt durch die einzelnen Aufgaben. Die Fachfelder behalten beim Aufgabenwechsel ihren
  Entwurfsstand. Pfeiltasten bewegen den Fokus in der Aufgabenliste. Der Rückweg vom lokalen Werkzeug öffnet
  wieder die zuletzt bearbeitete Aufgabe. „Aufnahme starten“ und „Signalfluss“ nennen die benötigte Betriebsart
  und den Zugang, weil der Browser Live-Aufnahme und freies Signalrouting nicht anbietet.
- **Prüfprotokoll** bietet eine lokale Pegelberechnung und ein manuelles Protokoll für Messungen, Gegenproben
  und Betriebsbedingungen.

### Bedienprobe ausprobieren

1. In „Werkstatt“ nach „ADSR“ suchen und „Modulation erzeugen“ öffnen. Attack auf 80 ms setzen
   und „Eingaben prüfen“ wählen. Vor der Bestätigung die wirksamen Werte prüfen.
2. Mit „Vorschau bestätigen“ starten und schrittweise abschließen. „Abbrechen“ öffnet eine Rückfrage.
   „Fortsetzen“ führt in denselben Schritt zurück. Eingabeentwürfe und die letzte Bestätigung
   bleiben beim Aufgabenwechsel verfügbar.
3. „ADSR in den Synthesizer übernehmen“ öffnet den lokalen Entwurf. Die Hüllkurve zeigt die geänderte
   Attack-Zeit. Geänderte Werte der Klangbausteine gehen mit, der Hinweis neben der Schaltfläche nennt sie. Den
   Auftrag dort ausdrücklich starten. Erst dieser Schritt verarbeitet das Signal.
4. Über „Werkstatt“ zum bestätigten Entwurf zurückkehren. „Bearbeiten“ wählen, einen Wert ändern, „Eingaben
   prüfen“ und danach „Gegenprobe“ wählen. Die Beispielantwort zeigt die vorgesehene Reaktion. „Letzten
   gültigen Stand öffnen“ stellt die bestätigten Werte wieder her.
5. „Bestätigte Einstellungen speichern“ sichert die gewählten Entwürfe als JSON. Die Merkliste vergleicht
   die festen Fallvarianten separat. Beide bleiben bis zum Neuladen im Browser.

### Berechnung und Bedienprobe unterscheiden

Die 156 Aufgaben in 15 Bereichen bieten 422 Eingabefelder und 13 Ablaufarten. Die angezeigte Gegenprobe
erklärt den fachlichen Grenzfall. Ein lokaler Feldfehler blockiert die Freigabe und erhält den Entwurf. Bei
„Transformation“ beispielsweise die Länge 1024 Frames und als Hop 2048 Frames setzen. Die Prüfung markiert
den Hop. Nach Korrektur auf 256 Frames lassen sich Fenster und Länge an die FFT übergeben.

83 Aufgaben öffnen nach Bestätigung ein vorhandenes Werkzeug. Die Übernahme überträgt die genannten Werte.
Eine gesperrte Aktion erklärt die lokale Grenze. In den übrigen Aufgaben dient der bestätigte Stand zum
Vergleichen und Speichern der Einstellungen. Der Rückweg führt zur zuletzt geöffneten Aufgabe derselben
Seite. Beim Neuladen gehen Entwürfe verloren, Auftrag und Projekt bleiben. „Einrichten“ zeigt danach die
Einstellungen des Auftrags. Ohne Auftrag beginnt es mit den Startwerten. Später geänderte Eingaben und
eine neu gewählte Datei gehen ohne Nachfrage verloren. Der Browser fragt nach, solange bestätigte
Entwürfe, Prüfnotizen oder Projektänderungen ungesichert sind oder sich ein laufender Auftrag nicht
sichern ließ. Entwürfe und Prüfnotizen getrennt speichern.

### Lokale Gegenproben

- **Pegelprobe** im Prüfprotokoll vergleicht 1025 Frames am Stück, als drei Blöcke und sampleweise.
  Das Restfenster enthält ein Sample Stille. Der JSONL-Download umfasst beide Fenster und den Abschluss.
- **Sitzung öffnen** in der Werkstatt enthält unter „Sitzung und Wiederanlauf ausprobieren“ eine simulierte
  lokale Sitzung. Sitzung öffnen, Datei senden und Annahme bestätigen. Danach die Verbindung trennen,
  im Hintergrund abschließen und erneut verbinden. Die Zahl der Kernstarts bleibt eins.
- **Prüfziel** mit dem Namen des Prüfziels führt aus einer Aufgabe zu einer der 79 Prüfkarten. Profil, Lauf,
  Herkunft und Beobachtung ausfüllen. Für ein positives Urteil muss ein unabhängiger Referenzlauf angegeben
  sein. Das Protokoll speichert die manuelle Einstufung. Der JSON-Download sichert die erfassten Nachweise
  vor Verlassen der Seite.

### Chorus-Beispiel

In „Einrichten“ auf „Chorus-Beispiel öffnen“ klicken.

1. **Anhören.** „Schleife aus“ anklicken, bis „Schleife an“ angezeigt wird. Mit „Abspielen“ starten.
   Der Kopf beginnt bei 0,500 s und springt bei 0,750 s auf 0,250 s zurück. Ziehen in der Wellenform
   oder die Eingabe von Start- und Endframe ändert den Bereich.
2. **Vergleichen.** „Beispiel zurücksetzen“ bringt den Cursor zu 0,500 s. Die Simulation liegt 4 ms
   unter der Messung. „Messwerte übernehmen“ gleicht die Kurven im gültigen Bereich an.
   Eine kleine Kurve über den Reglern zeigt Messung und Simulation im gewählten Ausschnitt. Die Regler steuern
   die Anzeige. Das Testsignal bleibt unverändert.
3. **Befund prüfen.** Über der Zeitachse die Messlücke wählen, „Befund anhören“ wiederholt sie. Der Cursor
   springt zu 1,500 s. Die Aufnahme ist dort hörbar. Der Messwert fehlt. Der nächste Befund erklärt das
   unbestimmte Urteil ab 1,700 s.

Bei aktiver Schleife wiederholt der Player den Bereich vom Startframe bis direkt vor das gewählte Ende.

## Exportdateien

JSON, JSONL und CSV enthalten dieselben Ergebnisdatensätze im Schema 1.0. Jeder Datensatz nennt Lauf, Modul,
Zeitbereich in Frames, Status und Werte mit Einheit. Fehlende Werte tragen einen Grund.

| Modul | Inhalt |
|---|---|
| `level` | Effektivwert und Spitzenwert je Fenster in FS, Effektivwert zusätzlich in dBFS |
| `spectrum` | Amplituden je Fenster in FS, dazu Binabstand, FFT-Länge und Fensterfunktion |
| `pitch` | Frequenz, Note und Abweichung in Cent. Unsichere Töne sind als unbestimmt gekennzeichnet |
| `analysis` | Abschluss mit dem exportierten Zeitbereich |

CSV schreibt eine Zeile je Datensatz und danach eine Zeile je Wert. Listenwerte tragen ihren Index im
Pfad, zum Beispiel `amplitude/11`. Über vier Millionen Spektralwerten entfällt das Spektrum. Der Abschluss
lautet dann `incomplete`. Der Ausschnittsexport enthält alle Messfenster, die den gewählten Bereich
berühren. Die Einstellungen des Auftrags stehen nicht in den Dateien.

## Projektdatei

Eine Projektdatei ist ein JSON-Dokument mit der Endung `.dspproject.json`. Sie nennt jede Datei mit Name, Größe
und SHA-256-Wert, innerhalb des Projektordners auch mit relativem Pfad. Audiodaten und Ergebnisse bleiben in
ihren eigenen Dateien. Der Prototyp verändert sie nicht.

1. In „Projekt“ auf „Neues Projekt“ klicken und einen Namen vergeben.
2. In „Einrichten“ eine eigene WAV-Datei wählen, die Analyse starten und unter „Ergebnisse“ „Ins Projekt
   übernehmen“ wählen. Der Browser lädt das Ergebnis als JSON herunter. Fehlende Einträge für Aufnahme und
   Profil kommen automatisch hinzu.
3. „Projekt speichern“ lädt die Projektdatei herunter. Sie gehört in den Projektordner, die Pfade gelten von
   dort aus.
4. Nach „Projekt öffnen“ den Projektordner auswählen. Einträge ohne Pfad brauchen zusätzlich „Dateien zuordnen“
   oder „Datei auswählen“.
5. „Lauf wiederholen“ lädt Aufnahme und Einstellungen in „Einrichten“. Den Start löst der Nutzer dort aus.

| Zustand | Bedeutung |
|---|---|
| Noch nicht geprüft | Ein Pfad ist eingetragen, der Browser hatte noch keinen Zugriff |
| Unverändert | Größe und Prüfsumme stimmen überein |
| Verändert | Der Inhalt weicht vom Eintrag ab |
| Fehlt | Im gewählten Projektordner liegt keine Datei am eingetragenen Pfad |
| Pfad fehlt | Kein Pfad ist eingetragen und keine Datei angegeben |
| Nicht lesbar | Der Browser kann die Datei nicht lesen. In Chromium gilt das auch für eine einzeln gewählte Datei, die danach geändert wurde |

Ein Start gelingt nur mit einer unveränderten Aufnahme. Vor dem Start liest der Browser sie erneut. Einzeln
gewählte Aufnahmen und heruntergeladene Ergebnisse haben keinen Pfad. Einen Pfad erhält eine Aufnahme über
die Liste „Aus dem Projektordner“, auch nachträglich bei gleichem Inhalt. Beschädigte Projektdateien und
Pfade außerhalb des Ordners lehnt der Prototyp mit Grund ab. Das gilt auch für Zahlen in Profilen mit einem
Betrag über 9007199254740991.

Bis zum Speichern gelten Änderungen nur im Tab. Nach dem Neuladen ist das Projekt wieder da, die Dateien
sind dann erneut auszuwählen, auch eine unter „Einrichten“ geladene Aufnahme. Übernehmen lassen sich Läufe
mit eigener WAV-Datei. Profile mit fremden Modulen, weiteren Dateien oder Zufallswerten bleiben beim
Speichern erhalten, sind hier aber nicht ausführbar. RAW-Aufnahmen lassen sich anzeigen und prüfen, aber
weder eintragen noch aus dem Projekt starten.

## Statische Ansichten

Zehn statische Wireframes zeigen je eine Ansicht mit Beispieldaten. Einrichten, Analyse und Ergebnisse
gehören zu demselben Auftrag. Diese drei Bilder stellen die Weboberfläche mit lokalem Dienst dar und
enthalten daher Abläufe wie die Übertragung, die der Prototyp nur nachstellt. Pegel, Spektrum und Töne im
Ergebnisbild sowie die Werte der Werkzeugbilder bis zum Prüfprotokoll stammen aus dem Prototyp. Das
Projektbild zeigt erdachte Einträge.

- **Arbeitsschritte:** [Einrichten](#einrichten) · [Analyse](#analyse) · [Ergebnisse](#ergebnisse)
- **Werkzeuge:** [FFT & IR](#fft-und-impulsantwort) · [Hypothesen](#hypothesen) ·
  [Variantenvergleich](#variantenvergleich) · [Stimmen](#stimmen) · [Werkstatt](#werkstatt) ·
  [Prüfprotokoll](#prüfprotokoll) · [Projekt](#projekt)

## Einrichten

Die Datei umfasst 96 000 Frames. Links stehen Signalweg und Analysegruppen. Pegel und Spektrum, Tonerkennung und
Chorus sind ausgewählt. Das geöffnete Modul zeigt seine Parameter. Die rechte Spalte fasst die Auswahl vor dem
Start zusammen.

![Einrichten mit Dateiauswahl, Modulparametern und Startfreigabe](einrichten.svg)

## Analyse

Die Eingabe von Auftrag 42 ist zu einem Viertel verarbeitet. Der Nutzer kann die laufende Analyse
abbrechen oder die Seite neu laden und die Verarbeitung unter derselben Kennung weiterverfolgen.

![Analyse mit 24 000 von 96 000 bestätigten Frames und Abbruchaktion](lauf.svg)

## Ergebnisse

Pegel, Spektrum, Töne, Effekte und Chorus teilen eine Zeitachse. Die Töne folgen dem gleitenden Testsignal,
unsichere sind gestrichelt. Das Beispiel zeigt Frame 24 000 bei 0,500 Sekunden. Die gemessene Verzögerung beträgt
20 ms. Die Simulation liegt mit 16 ms um 4 ms darunter. Bei 1,500 Sekunden endet die gültige Messspur. Die
gestrichelte Modellkurve setzt sich bis zum Ende fort. Über der Zeitachse stehen die Befunde.

![Ergebnisse mit Pegel, Spektrum, Tonhöhen, Effekten und Chorus-Spur](ergebnisse.svg)

## FFT und Impulsantwort

Das Fenster umfasst 1024 Frames ab Frame 24 000 des Eingangs. Mit Hann-Fenster liegt das Maximum
des Spektrums bei 515,625 Hz und −31,253 dBFS.

![Zeitverlauf und Spektrum des Eingangs mit Achsenwerten](spektrum.svg)

## Hypothesen

Zehn Effektfamilien stehen zur Wahl, eine Kette hat höchstens drei Stufen. Nach zehn von höchstens 32
Schritten ist H10 der aktive Stand. Die Fehlerwerte sind Beispieldaten.

![Hypothesenschleife mit fünf Teilschritten und Protokoll der Hypothesen H5 bis H10](hypothesen.svg)

## Variantenvergleich

Der gefilterte Sägezahn dient als Beispiel. Die subtraktive Variante mit 1200 Hz Tiefpass steht auf Rang 1
und weicht nicht ab. Sinus und additive Synthese liegen am Ende der Liste.

![Rangliste der sieben Varianten mit Anpassung und Kontrolle](quellenvergleich.svg)

## Stimmen

Alle 16 Stimmen sind belegt. Note 50 wurde freigegeben, ihre Stimme V3 ist in Release. Die neue Note 64
ersetzt diese Stimme vor allen gedrückten.

![Belegung der 16 Stimmen und Ereignisliste nach einer Ersetzung](stimmen.svg)

## Werkstatt

„Modulation erzeugen“ ist mit 80 ms Attack bestätigt und in der Liste abgehakt. Die Werte lassen sich
in den Synthesizer übernehmen. Das Bild zeigt nur die vier ADSR-Felder der Aufgabe.

![Aufgabenliste, Eingabefelder und bestätigte Bedienprobe](werkstatt.svg)

## Prüfprotokoll

Oben steht das Ergebnis der Pegelprobe. Darunter liegt ein leerer Prüffall, rechts die Übersicht der
eigenen Nachweise.

![Pegelprobe, Prüffall und eigene Nachweise](pruefprotokoll.svg)

## Projekt

Das Projekt enthält zwei Aufnahmen, ein Profil und einen übernommenen Lauf. Eine Aufnahme liegt außerhalb des
Projektordners und zeigt „Pfad fehlt“. Der Lauf lässt sich wiederholen, weil seine Aufnahme unverändert ist.

![Projekt mit Aufnahmen, Profil, übernommenem Lauf und Prüfzuständen](projekt.svg)
