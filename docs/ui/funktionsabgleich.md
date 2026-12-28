# Funktionsabgleich der lokalen Weboberfläche

Der Abgleich beschreibt alle 156 Aufgaben der Audiowerkstatt und ihre lokalen Rechenfunktionen.
Der [lokale Bedienprototyp](prototyp.html) wurde am 27.12.2026 auf Eingaben, Zustandswechsel,
Berechnungen und Ausgaben geprüft. Der Stand der HTML-Datei ist über den folgenden SHA-256-Wert prüfbar.

`7865f31c0b0167028283546886dec48240be1de4c46ad087a05783fe6a29fd7c`

## Bedienprobe und lokale Verarbeitung

Die Werkstatt enthält 156 Aufgaben mit 342 Feldern in 15 Bereichen. Die Auswahl der Aufgabe öffnet deren Eingabefelder
mit Einheiten und den im Prototyp verwendeten Grenzen. Mit der Suche lassen sich Aufgaben über ihre
fachlichen Namen oder Parameter finden. Die Tabelle nennt den Bedienweg und die bearbeitbaren Felder.
Die Spalte „Lokaler Stand“ beschreibt die lokale Fachfunktion außerhalb der Bedienprobe.

**Eingabe bearbeiten.** Das Eingabeprofil bleibt je Aufgabe erhalten. Die Prüfung zeigt unzulässige
Werte am betroffenen Feld an. Der Nutzer korrigiert den Entwurf oder lädt die letzte Bestätigung.
Eine erfolgreiche Prüfung zeigt die wirksamen Einstellungen und die Änderungen zum vorherigen Stand.

**Ablauf prüfen.** Je nach Aufgabe kann der Nutzer eine Quelle übernehmen, eine Messansicht lesen,
einen Auftrag durchspielen oder eine Diagnose öffnen. Bei mehrstufigen Abläufen lässt sich der Abbruch
zurücknehmen oder bestätigen. Die Gegenprobe zeigt die vorgesehene Reaktion. Sie erhält den gültigen Stand.
Die Merkliste vergleicht vorbereitete Varianten. Der Entwurfsdownload erfasst separat die bestätigten Werte.

**Werkzeug öffnen.** Bei lokaler Anbindung nennt die Werkstatt die übertragbaren Einstellungen.
Der Nutzer öffnet das Ziel, prüft die Werte und startet eine Berechnung selbst. Unverträgliche Optionen
sperren die Übergabe mit einer Erklärung. Die Sitzungssimulation arbeitet unabhängig vom Dateiauftrag.

**Prüfprotokoll.** Über die Fachaufgabe ist ein passendes Prüfziel erreichbar. Die Suche erschließt 75
Qualitätsziele (LH-QA-01 bis LH-QA-75) und vier Betriebsbedingungen. Die erweiterte Werkstatt nach LH-FA-157
mit LH-QA-76 ist im Prüfprotokoll des Prototyps nicht enthalten. Ein Eintrag gehört zu Profil, Lauf und
Herkunft. Sichtung, Bedienprobe und unabhängige Referenzmessung sind im Bericht unterscheidbar.

**Lokale Verarbeitung.** Nach einem abgeschlossenen Auftrag zeigt die Werkstatt zusätzlich die Messwerte für
Ein- und Ausgang. Die Auswahl der Beispielvarianten verändert diese Messung nicht. Bei fehlender Energie
der Referenz bleibt das Verhältnis unbestimmt. Gleiche Signale mit positiver Energie ergeben keinen Restfehler.
Am Cursor zeigt die Ansicht die Differenzkurve und den RMS-Wert der Binpegeldifferenzen in dB.

Die Tabelle beschreibt den lokalen Prototyp. Für Messgenauigkeit, Echtzeitbetrieb und den Vergleich
mit anderen Zugängen sind zusätzliche Prüfungen erforderlich.

### Stand der lokalen Fachfunktionen

| Stand | Anzahl | Bedeutung |
|---|---:|---|
| Vollständig belegt | 0 | Durchgängiger fachlicher Ablauf einschließlich Grenz- und Fehlerfällen belegt |
| Teilweise | 35 | Teilfunktion mit lokalen Daten verfügbar |
| Demo | 2 | Chorus-Beispielbefunde im Ergebnisfenster |
| Rechnung offen | 115 | Fachberechnung für eigene Daten offen. Die Eingaben sind durchspielbar. |
| Intern | 4 | Nachweis der Eigenschaft im DSP-Kern erforderlich |

## Offene Fachfunktionen

1. **Dateiauftrag.** Die Sitzungsprobe zeigt die Reaktionen auf Übertragungsfehler,
   Wiederverbindung und Mehrfachstart. Eine Serververbindung mit echtem Sitzungszugang steht aus.
2. **Befunde.** Der Auftrag berechnet Pegel, ein Ausschnitt zeigt das Spektrum. Töne und Effekte brauchen
   eigene Detektoren und gemeinsam ausgerichtete Ergebnisdaten.
3. **Klangerzeugung.** Der Entwurf überträgt Hüllkurve und Klangparameter. Die Stimmenansicht verwaltet
   Ereignisse separat. Der mehrstimmige Renderer und die Modulationsmatrix sind offen.
4. **Referenzvergleich.** Die lokale Pegelprobe misst denselben Block in drei Teilungen. Für unabhängige
   Messungen an fremden Aufnahmen fehlen das frei bindbare Referenzpaar und eine vollständige Messkette.

## Berechnung und Anzeige

- Die Offline-Fälle besitzen 13 Ablaufarten. Eine interne Diagnose ändert den Auftrag beim Öffnen nicht.
- Der Laufverlauf nennt den zuletzt angenommenen lokalen Auftrag, seinen Endstatus und die bestätigten Frames.
- Der Sitzungsfall simuliert getrennte Ereignisse für Übertragung, Annahme, Abbruch und Wiederverbindung.
- Die Pegelprobe rechnet zwei Fenster mit drei Blockaufteilungen nach. Ein Messprotokoll kann einen externen
  Referenzlauf erfassen. Das Protokoll dokumentiert das Urteil des Prüfers.

- `loadWav`, `profile` und `startJob` bestimmen Eingabegrenzen, wirksame Einstellungen und Auftragsstart.
- `processor`, `renderResult` und `exportResult` trennen berechnete Fenster von Beispielbefunden.
- `oscillator`, `makeFilter` und `compareSources` zeigen die tatsächlich erzeugten Signalvarianten.
- `keyDown` und `keyUp` verwalten Ereignisse getrennt vom Audioprozessor.
- `inspectSignal` und `spectrum` unterscheiden das Signal am Cursor vom Impuls des einzelnen Filters.

## Dateianalyse und Tonerkennung

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Audiodateien analysieren | Aufnahme und Befunde → Datei prüfen · Quelle, Kanal | Teilweise | Einrichten liest PCM16 mit 48 kHz bis 30 s und 6,5 MB. PCM24 und 44,1 kHz fehlen. |
| Fortlaufende Audiodaten analysieren | Aufnahme und Befunde → Stream verfolgen · Quelle, Blockgröße (Frames) | Rechnung offen | Streamquelle anbinden und fortlaufende Fenster samt Unterbrechungen ausweisen. |
| Analysemodule auswählen und erweitern | Aufnahme und Befunde → Module kombinieren · Modulgruppe, Abhängigkeiten | Teilweise | Einrichten kombiniert feste Module. Erweiterbare Detektoren und deren Kompatibilität fehlen. |
| Akustische Grundmerkmale bestimmen | Aufnahme und Befunde → Pegel und Spektrum · Kanal, Fenster (Frames), Hop (Frames) | Teilweise | Ergebnisse liefert RMS und Peak. FFT & IR zeigt einzelne Fenster. Gemeinsame Zeitzuordnung und Messgenauigkeit prüfen. |
| Mehrstimmige Töne erkennen | Aufnahme und Befunde → Gleichzeitige Töne · Stimmenlimit, Konfidenz (%) | Rechnung offen | Gleichzeitige Tonhöhen mit Zeitgrenzen und Erkennungssicherheit anzeigen. |
| Chorus-Effekt erkennen | Aufnahme und Befunde → Chorus suchen · Kanalmodus, Fenster (ms) | Demo | Ergebnisse zeigt fest vorgegebene Chorus-Befunde. Eigene Datei auf Chorus prüfen. |
| Chorus-Parameter schätzen | Aufnahme und Befunde → Chorus schätzen · Spur, Grundverzögerung (ms) | Demo | Messwerte übernehmen kopiert Beispieldaten. Rate, Tiefe und Verzögerung aus der Datei schätzen. |
| Ergebnisse bereitstellen | Aufnahme und Befunde → Befunde ausgeben · Umfang, Bericht | Teilweise | Ergebnisse exportiert lokale Messfenster. Modulstatus, Diagnose und Gleichheit mit CLI und API fehlen. |
| Analyse konfigurieren und zurücksetzen | Aufnahme und Befunde → Analyseprofil · Vorgabe, Fenster (Frames) | Teilweise | Einrichten erlaubt Parameter und Neustart. Wirksame YAML- und CLI-Vorgaben sowie vollständigen Reset prüfen. |
| Live-Audioaufnahme | Aufnahme und Befunde → Aufnahme starten · Gerät, Abtastrate (Hz) | Rechnung offen | Aufnahmegerät wählen, starten, stoppen und Aufnahmefehler anzeigen. |
| Tonverlauf und Lautstärke | Aufnahme und Befunde → Tonspur verfolgen · Spur, Ausschnitt | Rechnung offen | Pegel je Fenster ist vorhanden. Frequenz und Pegel je erkannter Note über die Zeit verbinden. |
| Akkorderkennung | Aufnahme und Befunde → Akkorde prüfen · Tonklassen, Zeitfenster (ms) | Rechnung offen | Akkorde mit Zeitbereich und mehrdeutigen Alternativen ausgeben. |
| MIDI und Notentranskription | Aufnahme und Befunde → Noten übertragen · Ziel, Ticks je Viertel | Rechnung offen | Erkannte Noten als Ereignisse prüfen und als MIDI oder Notenschrift exportieren. |
| Mehrstimmiger Gesang und Instrumente | Aufnahme und Befunde → Stimmen trennen · Ziel, Quellen | Rechnung offen | Gleichzeitige Gesangs- und Instrumentalspuren getrennt verfolgen. |

## Effektanalyse und Darstellung

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Flanger erkennen | Effekte und Zeitachse → Flanger · Verzögerung bis (ms), Kanal | Rechnung offen | Flanger mit zeitlicher Verzögerung und Rückkopplung erkennen. |
| Phaser erkennen | Effekte und Zeitachse → Phaser · Prüfband, Stufen | Rechnung offen | Phaser mit wandernden Kerben ausweisen. |
| Vibrato erkennen | Effekte und Zeitachse → Vibrato · Trägerspur, Suchgrenze (Hz) | Rechnung offen | Periodische Tonhöhenänderung mit Rate und Auslenkung messen. |
| Tremolo erkennen | Effekte und Zeitachse → Tremolo · Pegelbezug, Raster (ms) | Rechnung offen | Periodische Pegeländerung mit Rate und Tiefe erkennen. |
| Delay erkennen | Effekte und Zeitachse → Echozeiten · Maximale Laufzeit (ms), Anzahl Echos | Rechnung offen | Delay-Regler erzeugen Echos. Unbekannte Laufzeiten und Wiederholungen aus Dateien schätzen. |
| Reverb erkennen | Effekte und Zeitachse → Hall erkennen · Abklingfenster (s), Band | Rechnung offen | Hall erkennen und Abklingverlauf ausweisen. |
| Distortion erkennen | Effekte und Zeitachse → Verzerrung erkennen · Testsignal, Messgrenze (Hz) | Rechnung offen | Verzerrung erkennen und von anderen Effekten abgrenzen. |
| Kombinierte Effekterkennung | Effekte und Zeitachse → Effektkombination · Familien, Stufen | Rechnung offen | Mehrere erkannte Effekte samt Überlagerung und Unsicherheit darstellen. |
| Erweiterte Chorus-Parameter und Stereobreite | Effekte und Zeitachse → Stereobreite · Paar, Darstellung | Rechnung offen | Stereobreite und kanalbezogene Chorus-Schätzung fehlen nach dem Mono-Downmix. |
| Visualisierung | Effekte und Zeitachse → Zeitachsen koppeln · Rate (Hz), Tiefe (ms), Verzögerung (ms) | Teilweise | Ergebnisse zeigt Zeitachse und Chorus-Simulation. Noten und synchrones Spektrum auf derselben Achse fehlen. |
| Refrain-Erkennung | Effekte und Zeitachse → Refrain finden · Mindestdauer (s), Wiederholungen | Rechnung offen | Wiederkehrende Songabschnitte markieren und anspringbar machen. |

## Ein- und Ausgabe

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Audio-Dateiformate | Medien und Berichte → Datei dekodieren · Rate (Hz), Kanäle, Wortbreite | Teilweise | WAV-Import ist auf PCM16 mit 48 kHz beschränkt. WAV mit 24/32 Bit und Float32 sowie FLAC, MP3 und PCM RAW fehlen. |
| Einheitlicher Audio-Datenvertrag | Medien und Berichte → Kanalbezug prüfen · Kanal, Bezug | Intern | Kanalzuordnung und Samplezeit durchgängig erhalten. Stereo wird in loadWav auf Mono reduziert. |
| Streaming-Ein- und -Ausgabe | Medien und Berichte → Stream verbinden · Eingang, Senke, Blockgröße | Rechnung offen | Ein- und Ausgabeströme mit Abschluss, Lücken und Rückstau anbinden. |
| Analyse- und Berichtsformate | Medien und Berichte → Bericht erstellen · Bericht, Umfang | Teilweise | Ergebnisse bietet JSON, JSONL und CSV. Vertragsfelder und inhaltliche Gleichheit mit der CLI prüfen. |
| MIDI-Referenzeingabe und Testsignale | Medien und Berichte → Referenz ausrichten · Referenz, Zeitbasis | Rechnung offen | MIDI-Referenz laden und Ereignisse einem Testsignal zuordnen. |
| Audio-Ausgabeformate | Medien und Berichte → Audio ausgeben · Kodierung, Kanäle | Teilweise | WAV-Export ist mono mit 16 Bit. FLAC und PCM RAW samt Metadaten ergänzen. |

## Rekonstruktion

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Modulare Audiosynthese | Rekonstruktion → Quelle aufbauen · Quelle, Kette | Teilweise | Einrichten verbindet Quelle und feste Effektfolge. Unabhängig kombinierbare Synthesebausteine fehlen. |
| Parametrische Signalrekonstruktion | Rekonstruktion → Parameter anpassen · Modell, Komponenten | Rechnung offen | Signal aus geschätzten Parametern rekonstruieren und mit der Aufnahme vergleichen. |
| Phasenkohärente Signalrekonstruktion | Rekonstruktion → Phase ausrichten · Startphase (Grad), Startframe | Rechnung offen | Phasenbezug der Rekonstruktion über Fenstergrenzen kontrollieren. |
| Signal- und Residualbildung | Rekonstruktion → Rest abhören · Referenz, Schätzung, Ausrichtung | Teilweise | Differenzkurve vorhanden. Residuum separat abhören und exportieren. |
| Iterative Residualanalyse | Rekonstruktion → Rest erneut analysieren · Restschwelle (dB), Schritte | Rechnung offen | Restfehler je Iteration erneut analysieren und Komponenten verfolgen. |
| Adaptive Parameteroptimierung | Rekonstruktion → Parameter nachführen · Parameter, Schrittweite (%) | Rechnung offen | Startwerte, Grenzen und Verlauf der adaptiven Optimierung anzeigen. |
| Konvergenz- und Abbruchkontrolle | Rekonstruktion → Suche beenden · Schrittbudget, Toleranz | Rechnung offen | Konvergenz, Stagnation und numerischen Abbruch getrennt melden. |
| Rekonstruktion von Audioeffekten | Rekonstruktion → Effekt rekonstruieren · Effekt, Referenz | Rechnung offen | Effektparameter aus dem Ziel schätzen und die Rekonstruktion gegenprüfen. |
| Selektive Entfernung von Signalkomponenten | Rekonstruktion → Komponente isolieren · Ziel, Aktion | Rechnung offen | Einzelne erkannte Komponenten auswählen und aus dem Gemisch entfernen. |
| Entfernung und Veränderung von Audioeffekten | Rekonstruktion → Effekt reduzieren · Effekt, Restanteil (%) | Rechnung offen | Bereits enthaltene Effekte isolieren, reduzieren oder ersetzen. |
| Export parametrischer Signalmodelle | Rekonstruktion → Modell speichern · Umfang, Ressourcen | Rechnung offen | Parametrisches Modell einschließlich Version und Herkunft speichern. |
| Resynthese gespeicherter Signalmodelle | Rekonstruktion → Modell laden · Ressourcen, Dauer (s) | Rechnung offen | Gespeichertes Modell laden und erneut rendern. |

## Hypothesen und Modellvergleich

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Konfigurierbare Signal- und Modellannahmen | Modellsuche → Annahmen festlegen · Familie, Stufen | Teilweise | Quellenvergleich begrenzt Quellfamilien. Versionierte Annahmen zu Ketten und Parameterbereichen fehlen. |
| Automatische Hypothesengenerierung | Modellsuche → Kandidaten bilden · Beobachtung, Suchbudget | Teilweise | Quellenvergleich erzeugt bis zu sieben Varianten. Befunde, Residuum und alternative Effektfolgen einbeziehen. |
| Bewertung konkurrierender Signalmodelle | Modellsuche → Modelle vergleichen · Profil, Kontrolle | Teilweise | Rangliste zeigt Anpassung und Kontrolle. Komplexität und Verletzungen der Annahmen fehlen. |
| Regularisierte inverse Signalrekonstruktion | Modellsuche → Inverse Lösung stabilisieren · Modell, Gewicht | Rechnung offen | Regularisierung wählen und Einfluss auf die inverse Lösung ausweisen. |
| Erkennung der Effektkettenreihenfolge | Modellsuche → Reihenfolge prüfen · Stufen, Tiefe | Rechnung offen | Mehrere Reihenfolgen derselben Effekte vergleichen. |
| Gemeinsame Optimierung von Quelle und Effektkette | Modellsuche → Quelle und Kette abstimmen · Freigabe, Schritte | Rechnung offen | Quellen- und Effektparameter gemeinsam optimieren. |
| Modellbasierte Rekonstruktion verlorener Signalanteile | Modellsuche → Lücke ergänzen · Beginn (ms), Ende (ms) | Rechnung offen | Fehlstellen markieren und modellbasierte Ergänzung samt Unsicherheit prüfen. |
| Adaptive Auswahl und Verfeinerung von Hypothesen | Modellsuche → Suche verfeinern · Raster, Restbudget | Rechnung offen | Starres Suchraster durch ergebnisabhängige Verfeinerung ergänzen. |
| Bewertung der Modellkomplexität | Modellsuche → Komplexität prüfen · Kandidat A, Kandidat B | Rechnung offen | Aktive Module, freie Parameter und Quellkomponenten je Kandidat zählen. |
| Unsicherheits- und Sensitivitätsanalyse | Modellsuche → Empfindlichkeit · Parameter, Variation (%) | Rechnung offen | Parameter gezielt variieren und Empfindlichkeit sowie Unsicherheit anzeigen. |
| Export und Wiederverwendung von Modellannahmen | Modellsuche → Annahmen übertragen · Aktion, Profil | Rechnung offen | Annahmen mit Versionsstand exportieren und wieder laden. |
| Manuelle Vorgabe und Einschränkung von Hypothesen | Modellsuche → Suchraum begrenzen · Quellenzahl, Festwert (Hz) | Teilweise | Quellenvergleich bietet Familienwahl und Budget. Festwerte, Grenzen und Kettenregeln fehlen. |

## Synthesizer und Stimmen

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Virtuell-analoge Synthese | Klangerzeugung → Analoges Modell · Quelle, Grenze (Hz) | Teilweise | Wellenform, Tiefpass und ADSR lassen sich verbinden. Rauschen und analoge Modulationswege fehlen. |
| Digitale Synthese | Klangerzeugung → Digitale Quelle · Verfahren, Pegel (dBFS) | Teilweise | Additiv und Subtraktiv sind wählbar. Digitale Verfahren kombinieren und weitere Quellen ergänzen. |
| Modulare Oszillatoren | Klangerzeugung → Oszillator einstellen · Frequenz (Hz), Welle, Pulsbreite (%) | Teilweise | Frequenz, Pegel, Wellenform und Pulsbreite sind einstellbar. Phase, Detuning und Rauschen fehlen. |
| AM, FM, PM und Ringmodulation | Klangerzeugung → Modulation · Modulation, Träger (Hz), Modulator (Hz) | Rechnung offen | Modulator und Träger für AM, FM, PM und Ringmodulation verbinden. |
| Additive und subtraktive Synthese | Klangerzeugung → Teiltöne formen · Synthese, Grundton (Hz) | Teilweise | 32 harmonische Pegel und Tiefpass sind verfügbar. Frequenz und Phase je Teilton sowie Filtermodulation fehlen. |
| Wavetable-Synthese | Klangerzeugung → Wavetable · Tabelle, Position (%), Interpolation | Rechnung offen | Wellentabellen laden und Tabellenposition modulieren. |
| Sample-basierte und granulare Synthese | Klangerzeugung → Sample und Körner · Modus, Korndauer (ms), Körner je Sekunde | Rechnung offen | Samplebereich, Schleifen und Granularparameter steuern. |
| Physical Modeling, Waveguide- und Modalsynthese | Klangerzeugung → Resonanzkörper · Modell, Dämpfung (%) | Rechnung offen | Physikalisches Modell, Anregung und Resonanzmoden konfigurieren. |
| Modulare Filter und Resonatoren | Klangerzeugung → Resonator · Filter, Grenze (Hz), Güte | Teilweise | Filtermodi und Q sind wählbar. Allpass, Ladder und Resonatorbank ergänzen. |
| Hüllkurven und Modulationsgeneratoren | Klangerzeugung → Modulation erzeugen · Attack (ms), Decay (ms), Sustain (%), Release (ms) | Teilweise | ADSR ist einstellbar. Mehrstufige Hüllkurve, LFO, Sequencer und Zufallsmodulation fehlen. |
| Modulationsmatrix | Klangerzeugung → Modulationsmatrix · Quelle, Ziel, Tiefe (%) | Rechnung offen | Modulationsquellen und Ziele mit Stärke und Polarität verbinden. |
| Frei konfigurierbares Signalrouting | Klangerzeugung → Signalfluss · Von, Nach, Rückführung | Rechnung offen | Feste Kette durch überprüfbare Verbindungen mit Rückkopplungsregeln ergänzen. |
| Polyphone Stimmenverwaltung | Klangerzeugung → Stimmen zuteilen · Modus, Überlauf | Teilweise | Die Ansicht „Stimmen“ simuliert 16 Plätze, FIFO, Sustain und Überlauf. Stimmen hörbar rendern und Referenzpatch prüfen. |
| MIDI-Steuerung und Parameterautomation | Klangerzeugung → Automation · MIDI-Kanal, Ereignis, Frame | Rechnung offen | MIDI-Kanäle und zeitgestempelte Automation an Parameter binden. |
| Modellierung analoger Nichtidealitäten | Klangerzeugung → Bauteiltoleranzen · Seed, Drift (Cent) | Rechnung offen | Drift, Bauteilstreuung und Sättigung reproduzierbar einstellen. |
| Oversampling und Anti-Aliasing | Klangerzeugung → Aliasing prüfen · Faktor, Quelle | Teilweise | Additiv überspringt Teiltöne ab Nyquist. Oversampling und Aliasingnachweis für weitere Quellen fehlen. |
| Synthesizer-Presets und Patch-Import/-Export | Klangerzeugung → Patch übertragen · Aktion, Version | Rechnung offen | Patch speichern und mit Versions- und Kompatibilitätsprüfung wieder laden. |
| Automatische Erkennung von Syntheseverfahren | Klangerzeugung → Syntheseart erkennen · Familie, Budget | Teilweise | Quellenvergleich ordnet bekannte Synthesequellen ein. Verfahren aus fremdem Audio erkennen. |
| Automatische Synthesizer-Parameterrekonstruktion | Klangerzeugung → Patch schätzen · Ziel, Budget | Rechnung offen | Parameter aus unbekannten Aufnahmen schätzen und gegen Referenz prüfen. |
| Hypothesenbasierte Rekonstruktion von Synthesizer-Patches | Klangerzeugung → Patchvarianten · Quellen, Budget | Teilweise | Quellenvergleich prüft feste Patches bei bekannter Hüllkurve. Freie Patchsuche und Unsicherheit fehlen. |
| Hybride Kombination verschiedener Syntheseverfahren | Klangerzeugung → Quellen mischen · Zweig A, Zweig B, Anteil A (%) | Rechnung offen | Mehrere Syntheseverfahren in einem Patch mischen und verschalten. |
| Spektral-, Vektor- und Waveshaping-Synthese | Klangerzeugung → Klang formen · Formung, Stärke (%) | Rechnung offen | Spektren, Vektorgewichte und Waveshaping-Kennlinien bearbeiten. |

## Filter

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| RC-Filtermodelle erster Ordnung | Filterentwurf → RC-Glied · Widerstand (kΩ), Kapazität (nF) | Rechnung offen | RC-Tiefpass und Hochpass erster Ordnung auswählen und Grenzpunkt prüfen. |
| Filter zweiter bis vierter Ordnung und Flankensteilheit | Filterentwurf → Flankensteilheit · Ordnung, Grenze (Hz), Profil | Teilweise | Filter bietet zweite Ordnung. Dritte und vierte Ordnung sowie Profilwahl fehlen. |
| Transistor-Ladder-Filter (Moog-artig) | Filterentwurf → Transistor-Ladder · Drive (dB), Resonanz (%) | Rechnung offen | Transistor-Ladder mit Betriebspegel und Resonanz anbieten. |
| Dioden-Ladder-Filter | Filterentwurf → Dioden-Ladder · Kennlinie, Pegel (dBFS) | Rechnung offen | Dioden-Ladder mit nichtlinearer Kennlinie anbieten. |
| OTA-Filtermodelle | Filterentwurf → OTA-Filter · Steuerstrom (µA), Betrieb | Rechnung offen | OTA-Modell und dessen Steuerparameter auswählen. |
| Kaskadierte und multimodale Filter | Filterentwurf → Kaskade · Stufe 1, Stufe 2 | Teilweise | Filter bietet vier Modi. Allpass, Kaskaden und Multimodus fehlen. |
| Resonanz und kontrollierte Filter-Selbstoszillation | Filterentwurf → Selbstoszillation · Betrieb, Grenze (dBFS) | Teilweise | Güte ist einstellbar. Kontrollierte Selbstoszillation mit Betriebsgrenzen fehlt. |
| Filter-Keytracking und Filterhüllkurven | Filterentwurf → Keytracking · Bezug (Hz), Tracking (%) | Rechnung offen | Filterfrequenz an Tastatur und Hüllkurve binden. |
| Serielle und parallele Filtertopologien | Filterentwurf → Filterzweige · Topologie, Zweig A (%) | Rechnung offen | Serielle und parallele Filterzweige mit Mischgewichten anlegen. |
| Inverse Filterparameteranalyse mit Referenzsignal | Filterentwurf → Filter messen · Anregung, Antwort | Rechnung offen | Referenz und Antwort laden und Filterparameter schätzen. |
| Blinde inverse Filter- und Topologieanalyse | Filterentwurf → Blindschätzung · Beobachtung, Ordnung | Rechnung offen | Ohne Referenz konkurrierende Filtertopologien und Mehrdeutigkeit ausgeben. |
| Adaptive Filterrekonstruktion und Parameterverläufe | Filterentwurf → Filterfahrt · Fenster (ms), Änderung (%) | Rechnung offen | Zeitabhängige Filterparameter verfolgen und Verlauf prüfen. |

## Transformationen und Merkmale

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Fourier- und Zeit-Frequenz-Transformation | Spektren und Merkmale → Transformation · Richtung, Länge (Frames), Fenster, Hop (Frames) | Teilweise | FFT & IR liefert einseitige Beträge. Phase, IFFT, STFT und ISTFT fehlen. |
| Musikalische und mehrskalige Transformationen | Spektren und Merkmale → Skalen vergleichen · Skala, Stufen | Rechnung offen | Musikalische und mehrskalige Transformationen mit Skalenwahl bereitstellen. |
| Hilbert-, Korrelations- und Cepstrumanalyse | Spektren und Merkmale → Signalbezug · Methode, Bezug | Rechnung offen | Hilbert-Signal, Korrelation mit Lag-Achse und Cepstrum auswerten. |
| Faltung und lange Impulsantworten | Spektren und Merkmale → Impulsantwort falten · Antwort, Route | Rechnung offen | Filter-IR ist sichtbar. Zweites Signal laden, Faltung berechnen und Nachlauf ausgeben. |
| Allgemeines FIR-/IIR-Filterdesign und Filterbänke | Spektren und Merkmale → Filter entwerfen · Typ, Ordnung, Grenze (Hz) | Teilweise | Filtervorschau zeigt IIR-Frequenzgang. Freier FIR-/IIR-Entwurf und Koeffizientenaustausch fehlen. |
| Resampling und Fractional Delay | Spektren und Merkmale → Zeitbasis ändern · Zielrate (Hz), Verzögerung (Frames) | Rechnung offen | Zielrate und gebrochene Verzögerung mit Zeitbezug einstellen. |
| Quantisierung, Dither, Noise Shaping und DC-Korrektur | Spektren und Merkmale → Wortbreite reduzieren · Bits, Dither, Seed, DC | Rechnung offen | Quantisierung, Dither, Seed und DC-Korrektur explizit steuern. |
| Oberton-, Inharmonizitätsanalyse und Partial Tracking | Spektren und Merkmale → Teiltöne verfolgen · Grundton (Hz), Teiltöne | Rechnung offen | Gemessene Teiltöne über Fenster verfolgen und Inharmonizität ausweisen. |
| Formant-, LPC- und spektrale Hüllkurvenanalyse | Spektren und Merkmale → Formanten messen · LPC-Ordnung, Fenster (ms) | Rechnung offen | Formanten und LPC-Hüllkurve mit Modellordnung anzeigen. |
| Mel-Spektrogramm und MFCC | Spektren und Merkmale → Mel und MFCC · Mel-Bänder, Koeffizienten | Rechnung offen | Mel-Bänder und MFCC je Fenster berechnen und exportieren. |
| Spektrale Klangmerkmale | Spektren und Merkmale → Klangfarbe messen · Merkmal, Band bis (Hz) | Rechnung offen | Spektrale Merkmale wie Schwerpunkt und Flachheit zeitbezogen ausgeben. |
| Transienten-, Onset- und harmonisch-perkussive Analyse | Spektren und Merkmale → Anschläge finden · Detektor, Schwelle (%) | Rechnung offen | Onsets markieren und harmonische sowie perkussive Anteile trennen. |
| Rauschprofil- und Modulationsspektrumanalyse | Spektren und Merkmale → Rauschprofil · Profil, Abschnitt (ms) | Rechnung offen | Rauschprofil aus einer Auswahl lernen und Modulationsspektrum zeigen. |
| Klangähnlichkeit und Audio-Fingerprinting | Spektren und Merkmale → Aufnahmen abgleichen · Abfrage, Verfahren | Rechnung offen | Zwei Aufnahmen vergleichen und Fingerprint-Treffer lokalisieren. |

## Dynamik

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Parametrischer Kompressor | Dynamik → Kompression · Schwelle (dBFS), Verhältnis, Attack (ms), Release (ms) | Teilweise | Kompressor bietet Peak, Threshold, Ratio, Attack, Release und Makeup. RMS, Hold, Knee und Reduktionskurve fehlen. |
| Limiter, Expander, Noise Gate und AGC | Dynamik → Pegel regeln · Modus, Schwelle (dBFS) | Rechnung offen | Limiter, Expander, Gate und automatische Verstärkung auswählen. |
| Multiband-Dynamik und De-Esser | Dynamik → Bänder bearbeiten · Trennung (Hz), Ziel | Rechnung offen | Dynamikbänder trennen und Zischlautbereich einstellen. |
| Transient Shaper | Dynamik → Transienten formen · Attack (%), Sustain (%) | Rechnung offen | Attack- und Sustain-Anteile von Transienten formen. |
| Sidechain und Lookahead | Dynamik → Steuersignal · Sidechain, Vorlauf (ms) | Rechnung offen | Externes Steuersignal zuweisen und Lookahead einstellen. |
| Inverse Dynamikparameteranalyse | Dynamik → Kennlinie schätzen · Eingang, Ausgang | Rechnung offen | Aus Pegelverläufen Dynamikparameter schätzen. |
| Inverse Dynamikbearbeitung | Dynamik → Dynamik zurückgewinnen · Modell, Anhebung (dB) | Rechnung offen | Dynamikeingriff invers kompensieren und Grenzen markieren. |

## Raum und Kanäle

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Systemidentifikation und Raumimpulsantworten | Raum und Kanäle → Raumantwort messen · Anregung, Antwort, Tail (ms) | Rechnung offen | Filter-IR entsteht rechnerisch. Anregung und Messantwort paaren und Laufzeit schätzen. |
| Raumakustische Faltung und Nachhallmerkmale | Raum und Kanäle → Nachhall untersuchen · Messgröße, Band (Hz) | Rechnung offen | Raumantwort falten und Nachhallzeiten samt Messbereich ausgeben. |
| Dereverberation, akustische Entfaltung und Raumkorrektur | Raum und Kanäle → Raum korrigieren · Ziel, Maximale Anhebung (dB) | Rechnung offen | Entfaltung, Enthallung und Raumkorrektur mit Referenz prüfen. |
| Stereoanalyse, Panning und Mid/Side | Raum und Kanäle → Stereobild prüfen · Ansicht, Panorama (%) | Rechnung offen | Stereokanäle erhalten und Panorama, Korrelation und Mitte/Seite anzeigen. |
| Binaurale Synthese, HRTF/HRIR und Ambisonics | Raum und Kanäle → Räumlich rendern · Profil, Azimut (Grad) | Rechnung offen | HRTF-Datensatz, Richtung und Ambisonics-Konvention wählen. |
| Mehrkanalige Ortung und Beamforming | Raum und Kanäle → Richtung schätzen · Geometrie, Richtung (Grad) | Rechnung offen | Mikrofongeometrie eintragen und Richtung sowie Beam anzeigen. |

## Zeit, Tonhöhe und Struktur

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Time Stretching | Zeit und Tonhöhe → Dauer ändern · Faktor, Anker | Rechnung offen | Dauer bei konstanter Tonhöhe verändern. |
| Pitch Shifting | Zeit und Tonhöhe → Tonhöhe versetzen · Halbtöne, Dauer | Rechnung offen | Tonhöhe bei konstanter Dauer verändern. |
| Formant Shifting und Formant Preservation | Zeit und Tonhöhe → Formanten behandeln · Modus, Halbtöne | Rechnung offen | Formanten gezielt verschieben oder bei Tonhöhenänderung erhalten. |
| Pitch Correction und Harmonizer | Zeit und Tonhöhe → Stimmung korrigieren · Skala, Zusatzstimmen | Rechnung offen | Zielton und Harmoniestimmen vorgeben und Korrektur prüfen. |
| Vocoder | Zeit und Tonhöhe → Vocoder · Träger, Modulator, Bänder | Rechnung offen | Träger und Modulator über Analysebänder koppeln. |
| Spektrales Morphing | Zeit und Tonhöhe → Spektren überblenden · Quelle A, Quelle B, Anteil (%) | Rechnung offen | Spektren zweier Quellen zeitlich ausrichten und überblenden. |
| Tempo-, BPM- und Beat-Tracking | Rhythmus und Struktur → Tempo messen · Untergrenze (BPM), Obergrenze (BPM) | Rechnung offen | Tempo und Beatpositionen auf der Zeitachse markieren. |
| Downbeat-, Taktart- und Tempokartenanalyse | Rhythmus und Struktur → Taktkarte · Beatspur, Taktart | Rechnung offen | Taktart, Taktanfänge und Tempokarte bearbeiten. |
| Swing-, Groove- und Timinganalyse | Rhythmus und Struktur → Groove messen · Raster, Bezug | Rechnung offen | Timingabweichungen gegen ein gewähltes Raster anzeigen. |
| Tonart-, Tonleiter- und Modalitätsanalyse | Rhythmus und Struktur → Tonvorrat · Bereich, Modus | Rechnung offen | Tonart, Skala und Modus mit Alternativen ermitteln. |
| Harmonische Funktionsanalyse | Rhythmus und Struktur → Harmonie prüfen · Kontext, Akkordspur | Rechnung offen | Akkorden harmonische Funktionen im Tonartkontext zuweisen. |
| Musikalische Struktur-, Percussion- und Instrumentenanalyse | Rhythmus und Struktur → Abschnitte gliedern · Ebene, Auflösung | Rechnung offen | Strukturabschnitte, Percussion und Instrumentenereignisse markieren. |

## Weitere Syntheseverfahren

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Formant-, LPC- und Source-Filter-Synthese | Weitere Klangquellen → Sprachmodell · Anregung, LPC-Ordnung | Rechnung offen | Anregung und Vokaltrakt für Formant- und LPC-Synthese koppeln. |
| Pulse-Density- und Phase-Distortion-Synthese | Weitere Klangquellen → Impulsform · Typ, Tiefe (%) | Rechnung offen | Pulsdichte und Phasenverzerrung getrennt einstellen. |
| Chaotische, stochastische und Geräuschsynthese | Weitere Klangquellen → Textur erzeugen · Verfahren, Seed | Rechnung offen | Geräuschmodell, Zufallsstartwert und chaotische Parameter konfigurieren. |
| Multisampling | Weitere Klangquellen → Samplezonen · Tastenbereich ab, Tastenbereich bis | Rechnung offen | Samples auf Tasten- und Anschlagbereiche verteilen. |
| Unison, Supersaw, Portamento und Glide | Weitere Klangquellen → Stimmen bündeln · Stimmen, Spreizung (Cent), Gleitzeit (ms) | Rechnung offen | Stimmen verstimmen und Gleitzeit zwischen Noten steuern. |
| Microtuning und MPE | Weitere Klangquellen → Stimmung und Ausdruck · Stimmung, MPE-Zone | Rechnung offen | Stimmungstabellen und Ausdrucksdaten je Stimme zuordnen. |
| Arpeggiator | Weitere Klangquellen → Arpeggiator · Richtung, Raster | Rechnung offen | Notenfolge, Richtung und rhythmische Teilung wählen. |

## Bewertung, Reparatur und Messung

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Spektrale und mehrskalige Rekonstruktionsmetriken | Qualität und Reparatur → Rekonstruktion bewerten · Fenster (Frames), Gewichtung | Teilweise | Einzelne Log-Spektraldistanz verfügbar. Gemeinsame Mehrskalenbewertung und Mel-Distanz fehlen. |
| Lautheits- und True-Peak-Messung | Qualität und Reparatur → Lautheit messen · Modus, Kanalprofil | Rechnung offen | Sample-Peak und RMS liefern keine LUFS oder dBTP. Messprofil und Lautheitsvergleich ergänzen. |
| Gehörorientierte Filterbänke und Maskierungsmodelle | Qualität und Reparatur → Maskierung · Skala, Maskierer | Rechnung offen | Maskierungsschwellen je Hörband darstellen. |
| Transienten- und räumliche Fehlerbewertung | Qualität und Reparatur → Fehler lokalisieren · Bezug, Ausrichtung | Rechnung offen | Zeitliche und räumliche Abweichungen zwischen Referenz und Rekonstruktion ausweisen. |
| Signalqualitätsmetriken SNR, SDR und SI-SDR | Qualität und Reparatur → Referenzqualität · Referenz, Schätzung, Aggregation | Teilweise | SNR und SI-SDR vergleichen Quelle und Ausgang. Freie Referenz, Ausrichtung und SDR fehlen. |
| Wahrnehmungsorientierte kombinierte Optimierung | Qualität und Reparatur → Optimierungsziel · Ziel, Gewicht | Rechnung offen | Wahrnehmungsterme gewichten und Beiträge zum Gesamtwert aufschlüsseln. |
| Denoise und De-Hum | Qualität und Reparatur → Rauschen entfernen · Störung, Netzfrequenz (Hz) | Rechnung offen | Rauschprofil und Brummfrequenz wählen und entfernten Anteil prüfen. |
| De-Click und De-Crackle | Qualität und Reparatur → Klicks reparieren · Art, Empfindlichkeit (%) | Rechnung offen | Klicks und Knackser markieren und Reparatur vorhören. |
| Clipping- und Dropout-Analyse mit Reparatur | Qualität und Reparatur → Defekte reparieren · Defekt, Kontext (ms) | Rechnung offen | Clipping und Aussetzer lokalisieren und reparierte Intervalle vergleichen. |
| Wind- und Plosivlautreduktion | Qualität und Reparatur → Luftstöße reduzieren · Störung, Dämpfung (dB) | Rechnung offen | Wind und Plosive erkennen und Reduktion dosieren. |
| Bandbreiten- und Quantisierungsrauschrekonstruktion | Qualität und Reparatur → Band ergänzen · Ziel, Obergrenze (Hz) | Rechnung offen | Ergänzte Frequenzbereiche und Unsicherheit der Rekonstruktion ausweisen. |
| Verzerrungs-, Intermodulations- und Signalqualitätsmessung | Qualität und Reparatur → Verzerrung messen · Prüfung, Band (Hz) | Rechnung offen | Messanregung wählen und THD, THD+N und IMD samt Restband ausgeben. |

## Betrieb, Labor und Webanwendung

| Funktion | Werkstatt → Aufgabe · Eingaben | Lokaler Stand | Offener Umfang und Beobachtung |
|---|---|---|---|
| Multi-Rate-DSP-Verarbeitung | Betrieb und Messlabor → Ratenübergang prüfen · Zweig, Achse | Intern | Ratenübergänge und wirksame Zeitbasis prüfen. Der Prototyp verwendet durchgehend 48 kHz. |
| Latenzkompensation und Mehrkanalsynchronisation | Betrieb und Messlabor → Kanäle synchronisieren · Gruppe, Maß | Intern | Laufzeitausgleich und kanalgenaue Ausrichtung prüfen. Der Downmix entfernt den Kanalbezug. |
| Sidechain-Routing und Parameter-Smoothing | Betrieb und Messlabor → Steuerweg glätten · Steuerung, Rampe (ms) | Rechnung offen | Sidechain-Verbindungen und Glättungszeiten pro Parameter konfigurieren. |
| Dynamische Patchänderung im Betrieb | Betrieb und Messlabor → Patch wechseln · Patch, Ziel (Frames) | Rechnung offen | Patchänderungen während des Betriebs mit Übergangsregeln einspielen. |
| Zustands-Snapshot und Wiederaufnahme | Betrieb und Messlabor → Zustand fortsetzen · Zustand, Profil | Rechnung offen | Zustand sichern und samplegenau fortsetzen. |
| Deterministische Block-/Sampleverarbeitung und Rendering | Betrieb und Messlabor → Rendering vergleichen · Teilung, Ansicht | Intern | Unterschiedliche Blockteilungen und EOF gegen dasselbe Rendering prüfen. Fortschritt belegt keine Invarianz. |
| Echtzeit-Diagnostik und Ressourcenüberwachung | Betrieb und Messlabor → Auslastung überwachen · Zeitfenster (s), Anzeige | Rechnung offen | Ressourcenverbrauch, Fristverletzungen und Aussetzer im Betrieb melden. |
| Virtuelles DSP-Messlabor und Testsignalgenerator | Betrieb und Messlabor → Messsignal vorbereiten · Anregung, Pegel (dBFS), Seed | Teilweise | Synthesizer erzeugt Sinus und Mehrton. Kalibrierte Messreihen mit Sweep, MLS, Rauschen und Prüfbericht fehlen. |
| Lokale Web-GUI zur Dateianalyse | Betrieb und Messlabor → Sitzung öffnen · Sitzung, Dateimodule | Teilweise | Dateiauftrag, Abbruch und Downloads sind bedienbar. Startcode, Sitzung, gemeinsame Zeitachse und CLI-Parität fehlen. |
