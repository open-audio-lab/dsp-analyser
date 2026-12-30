# Funktionsabgleich der lokalen Weboberfläche

Der Abgleich beschreibt die 156 Aufgaben der Audiowerkstatt im [lokalen Bedienprototyp](prototyp.html) mit
ihren Eingaben und der Verarbeitung im Browser.

## Bedienprobe und lokale Verarbeitung

Die Werkstatt enthält 156 Aufgaben mit 422 Feldern in 15 Bereichen. Die Auswahl der Aufgabe öffnet deren Eingabefelder
mit Einheiten und den im Prototyp verwendeten Grenzen. Felder, die nur bei einer
bestimmten Einstellung gelten, erscheinen erst mit dieser Einstellung. Mit der Suche lassen sich Aufgaben über ihre
fachlichen Namen oder Parameter finden. Die Tabelle nennt den Bedienweg und die bearbeitbaren Felder.
Die Spalte „Verarbeitung“ sagt, ob der Prototyp dafür rechnet oder vorbereitete Daten zeigt.

**Eingabe bearbeiten.** Das Eingabeprofil bleibt je Aufgabe erhalten. Die Prüfung zeigt unzulässige
Werte am betroffenen Feld an. Der Nutzer korrigiert den Entwurf oder lädt die letzte Bestätigung.
Eine erfolgreiche Prüfung zeigt die wirksamen Einstellungen und die Änderungen zum vorherigen Stand.

**Ablauf prüfen.** Je nach Aufgabe kann der Nutzer eine Quelle übernehmen, eine Messansicht lesen,
einen Auftrag durchspielen oder eine Diagnose öffnen. Bei mehrstufigen Abläufen lässt sich der Abbruch
zurücknehmen oder bestätigen. Die Gegenprobe zeigt die vorgesehene Reaktion. Sie erhält den gültigen Stand.
Die Merkliste vergleicht vorbereitete Varianten. Der Entwurfsdownload erfasst separat die bestätigten Werte.

**Werkzeug öffnen.** Bei lokaler Anbindung nennt die Werkstatt die übertragbaren Einstellungen.
Der Nutzer öffnet das Ziel, prüft die Werte und startet eine Berechnung selbst. Unverträgliche Optionen
sperren die Übergabe mit einer Erklärung. Die Sitzungssimulation der Werkstatt arbeitet unabhängig vom Dateiauftrag.

**Prüfprotokoll.** Über die Fachaufgabe ist eine passende Prüfkarte erreichbar. Die Suche erschließt
75 Prüfkarten zur Qualität und vier zu Betriebsbedingungen. Ein Eintrag gehört zu Profil, Lauf und Herkunft.
Sichtung, Bedienprobe und unabhängige Referenzmessung sind im Bericht unterscheidbar.

**Lokale Verarbeitung.** Nach einem abgeschlossenen Auftrag zeigt die Werkstatt zusätzlich die Messwerte für
Ein- und Ausgang. Die Auswahl der Beispielvarianten verändert diese Messung nicht. Bei fehlender Energie
der Referenz bleibt das Verhältnis unbestimmt. Gleiche Signale mit positiver Energie ergeben keinen Restfehler.
Am Cursor zeigt die Ansicht die Differenzkurve und den RMS-Wert der Binpegeldifferenzen in dB.

Die angezeigten Werte dienen der Bedienprobe. Sie belegen weder Messgenauigkeit noch Echtzeitbetrieb.

### Arten der Verarbeitung

| Verarbeitung | Bedeutung |
|---|---|
| Lokale Rechnung | Der Browser berechnet die genannte Teilfunktion mit lokalen Daten |
| Beispieldaten | Ergebnisse, Hypothesenschleife, Quellenvergleich oder Raumantwort zeigen feste Werte. Der Export enthält sie nicht |
| Bedienprobe | Die Eingaben sind bedienbar, die Antwort ist vorbereitet. Bei einigen Aufgaben berechnet der Browser einen Hilfswert aus den Eingaben |
| Diagnose | Die Ansicht zeigt eine vorbereitete Diagnose ohne Auftrag |

## Berechnung und Anzeige

- Die Offline-Fälle besitzen 13 Ablaufarten. Eine interne Diagnose ändert den Auftrag beim Öffnen nicht.
- Der Laufverlauf nennt den zuletzt angenommenen lokalen Auftrag, seinen Endstatus und die bestätigten Frames.
- Der Sitzungsfall simuliert getrennte Ereignisse für Übertragung, Annahme, Abbruch und Wiederverbindung.
- Die Pegelprobe rechnet zwei Fenster mit drei Blockaufteilungen nach. Ein Messprotokoll kann einen externen
  Referenzlauf erfassen. Das Protokoll dokumentiert das Urteil des Prüfers.

- `loadWav`, `profile` und `startJob` bestimmen Eingabegrenzen, wirksame Einstellungen und Auftragsstart.
- `processor`, `renderResult` und `exportResult` trennen berechnete Fenster von Beispielbefunden.
- `toneDetector` bestimmt Grundtöne aus Spektralmaxima, `drawTable` zeigt die Werte der Zeitachse als Tabelle.
- `keepJob` und `restoreJob` sichern den Auftrag im Tab und setzen ihn nach dem Neuladen fort.
- `partialResult` rechnet nach einem Abbruch den Teilstand bis zum letzten bestätigten Frame.
- `loopAdvance` führt die Hypothesenschleife mit festen Fehlerwerten, `abCompare` berechnet Differenz und Fehlermaße.
- `oscillator`, `makeFilter` und `compareSources` zeigen die tatsächlich erzeugten Signalvarianten.
- `soundExtras` führt die Klangbausteine ohne Rechnung, `readExtra` prüft ihre Werte.
- `fieldRules` nennt die Felder, die nur bei bestimmten Einstellungen gelten.
- `keyDown` und `keyUp` verwalten Ereignisse getrennt vom Audioprozessor.
- `inspectSignal` und `spectrum` unterscheiden das Signal am Cursor vom Impuls des einzelnen Filters.

## Dateianalyse und Tonerkennung

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Audiodateien analysieren | Aufnahme und Befunde → Datei prüfen · Quelle, Kanal | Lokale Rechnung | Einrichten liest PCM16 mit 48 kHz bis 30 s und 6,5 MB. |
| Fortlaufende Audiodaten analysieren | Aufnahme und Befunde → Stream verfolgen · Quelle, Blockgröße (Frames) | Bedienprobe | Vorbereitete Antwort. Berechnet: Blockdauer bei 48 kHz. |
| Analysemodule auswählen und erweitern | Aufnahme und Befunde → Module kombinieren · Modulgruppe, Abhängigkeiten | Lokale Rechnung | Einrichten kombiniert feste Module. |
| Akustische Grundmerkmale bestimmen | Aufnahme und Befunde → Pegel und Spektrum · Kanal, Fenster (Frames), Hop (Frames) | Lokale Rechnung | Ergebnisse zeigt RMS, Peak und den Spektrumverlauf, FFT & IR einzelne Fenster. |
| Mehrstimmige Töne erkennen | Aufnahme und Befunde → Gleichzeitige Töne · Stimmenlimit, Konfidenz (%) | Bedienprobe | Vorbereitete Antwort. Das Modul Tonerkennung unter Einrichten berechnet bis zu vier Grundtöne. |
| Chorus-Effekt erkennen | Aufnahme und Befunde → Chorus suchen · Kanalmodus, Fenster (ms) | Beispieldaten | Ergebnisse zeigt fest vorgegebene Chorus-Befunde. |
| Chorus-Parameter schätzen | Aufnahme und Befunde → Chorus schätzen · Spur, Grundverzögerung (ms) | Beispieldaten | „Messwerte übernehmen“ kopiert die Beispieldaten in die Simulation. |
| Ergebnisse bereitstellen | Aufnahme und Befunde → Befunde ausgeben · Umfang, Bericht | Lokale Rechnung | Ergebnisse exportiert Pegel, Spektrum und Töne. |
| Analyse konfigurieren und zurücksetzen | Aufnahme und Befunde → Analyseprofil · Vorgabe, Fenster (Frames) | Lokale Rechnung | Einrichten erlaubt Parameter und Neustart. |
| Live-Audioaufnahme | Aufnahme und Befunde → Aufnahme starten · Gerät, Abtastrate (Hz) | Bedienprobe | Hinweis, dass der Browser die Aufnahme nicht anbietet, mit benötigter Betriebsart und Zugang. Der Ablauf zeigt eine vorbereitete Antwort. |
| Tonverlauf und Lautstärke | Aufnahme und Befunde → Tonspur verfolgen · Spur, Ausschnitt | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Akkorderkennung | Aufnahme und Befunde → Akkorde prüfen · Tonklassen, Zeitfenster (ms) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| MIDI und Notentranskription | Aufnahme und Befunde → Noten übertragen · Ziel, Ticks je Viertel | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Mehrstimmiger Gesang und Instrumente | Aufnahme und Befunde → Stimmen trennen · Ziel, Quellen | Beispieldaten | Modul unter Einrichten mit festen Befunden. |

## Effektanalyse und Darstellung

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Flanger erkennen | Effekte und Zeitachse → Flanger · Verzögerung bis (ms), Kanal | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Phaser erkennen | Effekte und Zeitachse → Phaser · Prüfband, Stufen | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Vibrato erkennen | Effekte und Zeitachse → Vibrato · Trägerspur, Suchgrenze (Hz) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Tremolo erkennen | Effekte und Zeitachse → Tremolo · Pegelbezug, Raster (ms) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Delay erkennen | Effekte und Zeitachse → Echozeiten · Maximale Laufzeit (ms), Anzahl Echos | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Reverb erkennen | Effekte und Zeitachse → Hall erkennen · Abklingfenster (s), Band | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Distortion erkennen | Effekte und Zeitachse → Verzerrung erkennen · Testsignal, Messgrenze (Hz) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Kombinierte Effekterkennung | Effekte und Zeitachse → Effektkombination · Familien, Stufen | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Erweiterte Chorus-Parameter und Stereobreite | Effekte und Zeitachse → Stereobreite · Paar, Darstellung | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Visualisierung | Effekte und Zeitachse → Zeitachsen koppeln · Rate (Hz), Tiefe (ms), Verzögerung (ms) | Lokale Rechnung | Ergebnisse zeigt Zeitachse und Chorus-Simulation. |
| Refrain-Erkennung | Effekte und Zeitachse → Refrain finden · Mindestdauer (s), Wiederholungen | Beispieldaten | Modul unter Einrichten mit festen Befunden. |

## Ein- und Ausgabe

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Audio-Dateiformate | Medien und Berichte → Datei dekodieren · Rate (Hz), Kanäle, Wortbreite | Lokale Rechnung | Der Import liest PCM16 mit 48 kHz als WAV oder als RAW mit Formatangaben. FLAC und MP3 sind wählbar, der Prototyp nennt das Dekodieren im Programm. |
| Einheitlicher Audio-Datenvertrag | Medien und Berichte → Kanalbezug prüfen · Kanal, Bezug | Diagnose | Der Import mischt Stereo für Wiedergabe und Export zu Mono. Ergebnisse zeigt je Spur Mischung, linken oder rechten Kanal. |
| Streaming-Ein- und -Ausgabe | Medien und Berichte → Stream verbinden · Eingang, Senke, Blockgröße | Bedienprobe | Vorbereitete Antwort. Berechnet: Dauer eines Blocks bei 48 kHz. |
| Analyse- und Berichtsformate | Medien und Berichte → Bericht erstellen · Bericht, Umfang | Lokale Rechnung | Ergebnisse bietet JSON, JSONL und CSV. |
| MIDI-Referenzeingabe und Testsignale | Medien und Berichte → Referenz ausrichten · Referenz, Zeitbasis | Bedienprobe | Vorbereitete Antwort |
| Audio-Ausgabeformate | Medien und Berichte → Audio ausgeben · Kodierung, Kanäle | Lokale Rechnung | Der WAV-Export schreibt Mono mit 16 Bit. |

## Rekonstruktion

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Modulare Audiosynthese | Rekonstruktion → Quelle aufbauen · Quelle, Kette | Lokale Rechnung | Einrichten verbindet eine Quelle mit fester Effektfolge. |
| Parametrische Signalrekonstruktion | Rekonstruktion → Parameter anpassen · Modell, Komponenten | Bedienprobe | Vorbereitete Antwort |
| Phasenkohärente Signalrekonstruktion | Rekonstruktion → Phase ausrichten · Startphase (Grad), Startframe | Bedienprobe | Vorbereitete Antwort |
| Signal- und Residualbildung | Rekonstruktion → Rest abhören · Referenz, Schätzung, Ausrichtung | Lokale Rechnung | Der Quellenvergleich spielt zwei Spuren und ihre Differenz an derselben Position. |
| Iterative Residualanalyse | Rekonstruktion → Rest erneut analysieren · Restschwelle (dB), Schritte | Beispieldaten | Die Hypothesenschleife übernimmt die Schrittzahl und zeigt feste Fehlerwerte. |
| Adaptive Parameteroptimierung | Rekonstruktion → Parameter nachführen · Parameter, Schrittweite (%) | Bedienprobe | Vorbereitete Antwort |
| Konvergenz- und Abbruchkontrolle | Rekonstruktion → Suche beenden · Schrittbudget, Toleranz | Beispieldaten | Die Hypothesenschleife wendet Budget und Toleranz auf feste Fehlerwerte an. |
| Rekonstruktion von Audioeffekten | Rekonstruktion → Effekt rekonstruieren · Effekt, Referenz | Bedienprobe | Vorbereitete Antwort |
| Selektive Entfernung von Signalkomponenten | Rekonstruktion → Komponente isolieren · Ziel, Aktion | Bedienprobe | Vorbereitete Antwort |
| Entfernung und Veränderung von Audioeffekten | Rekonstruktion → Effekt reduzieren · Effekt, Restanteil (%) | Bedienprobe | Vorbereitete Antwort |
| Export parametrischer Signalmodelle | Rekonstruktion → Modell speichern · Umfang, Ressourcen | Bedienprobe | Vorbereitete Antwort |
| Resynthese gespeicherter Signalmodelle | Rekonstruktion → Modell laden · Ressourcen, Dauer (s) | Bedienprobe | Vorbereitete Antwort |

## Hypothesen und Modellvergleich

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Konfigurierbare Signal- und Modellannahmen | Modellsuche → Annahmen festlegen · Familie, Stufen | Beispieldaten | Die Hypothesenschleife begrenzt Effektstufen und zeigt feste Fehlerwerte. Der Variantenvergleich begrenzt die Quellfamilien. |
| Automatische Hypothesengenerierung | Modellsuche → Kandidaten bilden · Beobachtung, Suchbudget | Lokale Rechnung | Der Variantenvergleich erzeugt bis zu sieben Varianten. |
| Bewertung konkurrierender Signalmodelle | Modellsuche → Modelle vergleichen · Profil, Kontrolle | Lokale Rechnung | Die Rangliste zeigt Anpassung und Kontrolle. |
| Regularisierte inverse Signalrekonstruktion | Modellsuche → Inverse Lösung stabilisieren · Modell, Gewicht | Bedienprobe | Vorbereitete Antwort |
| Erkennung der Effektkettenreihenfolge | Modellsuche → Reihenfolge prüfen · Stufen, Tiefe | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Gemeinsame Optimierung von Quelle und Effektkette | Modellsuche → Quelle und Kette abstimmen · Freigabe, Schritte | Bedienprobe | Vorbereitete Antwort |
| Modellbasierte Rekonstruktion verlorener Signalanteile | Modellsuche → Lücke ergänzen · Beginn (ms), Ende (ms) | Bedienprobe | Vorbereitete Antwort. Berechnet: Länge bei 48 kHz. |
| Adaptive Auswahl und Verfeinerung von Hypothesen | Modellsuche → Suche verfeinern · Raster, Restbudget | Beispieldaten | Die Hypothesenschleife übernimmt das Restbudget und zeigt feste Fehlerwerte. |
| Bewertung der Modellkomplexität | Modellsuche → Komplexität prüfen · Kandidat A, Kandidat B | Bedienprobe | Vorbereitete Antwort |
| Unsicherheits- und Sensitivitätsanalyse | Modellsuche → Empfindlichkeit · Parameter, Variation (%) | Bedienprobe | Vorbereitete Antwort |
| Export und Wiederverwendung von Modellannahmen | Modellsuche → Annahmen übertragen · Aktion, Profil | Bedienprobe | Vorbereitete Antwort |
| Manuelle Vorgabe und Einschränkung von Hypothesen | Modellsuche → Suchraum begrenzen · Quellenzahl, Festwert (Hz) | Lokale Rechnung | Der Variantenvergleich bietet Familienwahl und Budget. |

## Synthesizer und Stimmen

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Virtuell-analoge Synthese | Klangerzeugung → Analoges Modell · Quelle, Grenze (Hz) | Lokale Rechnung | Wellenform, Tiefpass und ADSR lassen sich verbinden. |
| Digitale Synthese | Klangerzeugung → Digitale Quelle · Verfahren, Pegel (dBFS) | Lokale Rechnung | Additiv und Subtraktiv sind wählbar. |
| Modulare Oszillatoren | Klangerzeugung → Oszillator einstellen · Frequenz (Hz), Welle, Pulsbreite (%), Phase (Grad), Verstimmung (Cent), Phase-Reset, Sync, Rauschen, Rauschpegel (dBFS), Seed, Stimmungsverhältnis, Führungsoszillator (Hz), Rauschen bis (Hz) | Lokale Rechnung | Frequenz, Pegel, Wellenform und Pulsbreite rechnet der Browser. Phase, Verstimmung, Stimmungsverhältnis, Phase-Reset, Sync und bandbegrenztes Rauschen sind als Klangbaustein bedienbar, ohne Rechnung. |
| AM, FM, PM und Ringmodulation | Klangerzeugung → Modulation · Modulation, Träger (Hz), Modulator (Hz), AM-Tiefe (%), FM-Hub (Hz), PM-Index (rad), Modulatorphase (Grad), Weitere Operatoren, Operator, Operatorziel, Operatorfrequenz (Hz), Operatortiefe (%) | Bedienprobe | Klangbaustein im Synthesizer mit bis zu sieben weiteren Operatoren, ohne Rechnung. Berechnet: Frequenzverhältnis, bei FM der Modulationsindex. |
| Additive und subtraktive Synthese | Klangerzeugung → Teiltöne formen · Synthese, Grundton (Hz), Teilton, Frequenzfaktor, Phase (Grad) | Lokale Rechnung | 32 harmonische Pegel und ein Tiefpass sind einstellbar. Frequenzfaktor und Phase je Teilton sind als Klangbaustein bedienbar, ohne Rechnung. |
| Wavetable-Synthese | Klangerzeugung → Wavetable · Tabelle, Position (%), Interpolation | Bedienprobe | Vorbereitete Antwort |
| Sample-basierte und granulare Synthese | Klangerzeugung → Sample und Körner · Modus, Korndauer (ms), Körner je Sekunde, Transponieren (Halbtöne), Start (ms), Ende (ms), Schleife, Schleifenbeginn (ms), Schleifenende (ms), Sampleposition (%), Kornfenster, Zufallsvariation (%), Seed, Sample, Amplitudenhüllkurve | Bedienprobe | Klangbaustein im Synthesizer, ohne Rechnung. Zur Wahl stehen Beispielton und geladene Audiodatei. Berechnet: mittlere Überlappung der Körner. |
| Physical Modeling, Waveguide- und Modalsynthese | Klangerzeugung → Resonanzkörper · Modell, Dämpfung (%) | Bedienprobe | Vorbereitete Antwort |
| Modulare Filter und Resonatoren | Klangerzeugung → Resonator · Filter, Grenze (Hz), Güte | Lokale Rechnung | Filtermodus und Güte sind wählbar. |
| Hüllkurven und Modulationsgeneratoren | Klangerzeugung → Modulation erzeugen · Attack (ms), Decay (ms), Sustain (%), Release (ms), Generator, LFO-Form, LFO-Rate (Hz), Seed, Stufe, Stufendauer (ms), Stufenwert (%), LFO-Phase (Grad), Zeitbezug, Tempo (BPM), Notenwert, Auslösung, Retrigger, Wiederholung, Attack lang (ms), Decay lang (ms), Sustain lang (%), Release lang (ms) | Lokale Rechnung | Die ADSR-Hüllkurve rechnet der Browser mit höchstens 500 ms für Attack und Decay und 900 ms für Release. LFO, freie Hüllkurve, Schrittfolge, Sample and Hold und ADSR-Zeiten bis 10 s sind als Klangbaustein bedienbar, ohne Rechnung. |
| Modulationsmatrix | Klangerzeugung → Modulationsmatrix · Quelle, Ziel, Tiefe (%), Verbindung, Polarität, Skalierung, Versatz (%) | Bedienprobe | Klangbaustein im Synthesizer mit bis zu 32 Verbindungen, ohne Rechnung. |
| Frei konfigurierbares Signalrouting | Klangerzeugung → Signalfluss · Von, Nach, Rückführung | Bedienprobe | Hinweis, dass der Browser die freie Bearbeitung nicht anbietet, mit benötigter Betriebsart und Zugang. Der Ablauf zeigt eine vorbereitete Antwort. |
| Polyphone Stimmenverwaltung | Klangerzeugung → Stimmen zuteilen · Modus, Überlauf | Lokale Rechnung | Die Ansicht „Stimmen“ simuliert 16 Plätze, FIFO, Sustain und Überlauf ohne Ton. |
| MIDI-Steuerung und Parameterautomation | Klangerzeugung → Automation · MIDI-Kanal, Ereignis, Frame, Note, Velocity, Controllerwert, Pitch-Bend-Wert, Eintrag, Stimmung A4 (Hz), Automationsziel, Zielwert (%), Verlauf | Bedienprobe | Klangbaustein im Synthesizer mit bis zu 32 Einträgen, ohne Rechnung. |
| Modellierung analoger Nichtidealitäten | Klangerzeugung → Bauteiltoleranzen · Seed, Drift (Cent), Drift aktiv, Verstimmung aktiv, Verstimmung (Cent), Toleranz aktiv, Toleranz (%), Rauschanteil aktiv, Rauschanteil (dBFS), Sättigung aktiv, Sättigung (%), Nichtlineares Filter, Selbstoszillation | Bedienprobe | Klangbaustein im Synthesizer, ohne Rechnung. Jede Abweichung ist einzeln schaltbar. |
| Oversampling und Anti-Aliasing | Klangerzeugung → Aliasing prüfen · Faktor, Quelle | Lokale Rechnung | Additiv überspringt Teiltöne ab der Nyquistfrequenz. |
| Synthesizer-Presets und Patch-Import/-Export | Klangerzeugung → Patch übertragen · Aktion, Version | Bedienprobe | Vorbereitete Antwort |
| Automatische Erkennung von Syntheseverfahren | Klangerzeugung → Syntheseart erkennen · Familie, Budget | Lokale Rechnung | Der Variantenvergleich ordnet bekannte Synthesequellen ein. Das Modul unter Einrichten zeigt feste Befunde. |
| Automatische Synthesizer-Parameterrekonstruktion | Klangerzeugung → Patch schätzen · Ziel, Budget | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Hypothesenbasierte Rekonstruktion von Synthesizer-Patches | Klangerzeugung → Patchvarianten · Quellen, Budget | Lokale Rechnung | Der Variantenvergleich prüft feste Patches bei bekannter Hüllkurve. |
| Hybride Kombination verschiedener Syntheseverfahren | Klangerzeugung → Quellen mischen · Zweig A, Zweig B, Anteil A (%) | Bedienprobe | Vorbereitete Antwort |
| Spektral-, Vektor- und Waveshaping-Synthese | Klangerzeugung → Klang formen · Formung, Stärke (%) | Bedienprobe | Vorbereitete Antwort |

## Filter

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| RC-Filtermodelle erster Ordnung | Filterentwurf → RC-Glied · Widerstand (kΩ), Kapazität (nF) | Bedienprobe | Vorbereitete Antwort. Berechnet: Idealer RC-Grenzpunkt. |
| Filter zweiter bis vierter Ordnung und Flankensteilheit | Filterentwurf → Flankensteilheit · Ordnung, Grenze (Hz), Profil | Lokale Rechnung | Filter bietet zweite Ordnung. |
| Transistor-Ladder-Filter (Moog-artig) | Filterentwurf → Transistor-Ladder · Drive (dB), Resonanz (%) | Bedienprobe | Vorbereitete Antwort |
| Dioden-Ladder-Filter | Filterentwurf → Dioden-Ladder · Kennlinie, Pegel (dBFS) | Bedienprobe | Vorbereitete Antwort |
| OTA-Filtermodelle | Filterentwurf → OTA-Filter · Steuerstrom (µA), Betrieb | Bedienprobe | Vorbereitete Antwort |
| Kaskadierte und multimodale Filter | Filterentwurf → Kaskade · Stufe 1, Stufe 2 | Lokale Rechnung | Filter bietet vier Modi. |
| Resonanz und kontrollierte Filter-Selbstoszillation | Filterentwurf → Selbstoszillation · Betrieb, Grenze (dBFS) | Lokale Rechnung | Die Güte ist einstellbar. |
| Filter-Keytracking und Filterhüllkurven | Filterentwurf → Keytracking · Bezug (Hz), Tracking (%) | Bedienprobe | Vorbereitete Antwort. Berechnet: Oktaven Grenzfrequenz je Oktave Notenhöhe. |
| Serielle und parallele Filtertopologien | Filterentwurf → Filterzweige · Topologie, Zweig A (%) | Bedienprobe | Vorbereitete Antwort |
| Inverse Filterparameteranalyse mit Referenzsignal | Filterentwurf → Filter messen · Anregung, Antwort | Beispieldaten | Der Quellenvergleich zeigt feste Werte zu einem Beispielpaar. |
| Blinde inverse Filter- und Topologieanalyse | Filterentwurf → Blindschätzung · Beobachtung, Ordnung | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Adaptive Filterrekonstruktion und Parameterverläufe | Filterentwurf → Filterfahrt · Fenster (ms), Änderung (%) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |

## Transformationen und Merkmale

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Fourier- und Zeit-Frequenz-Transformation | Spektren und Merkmale → Transformation · Richtung, Länge (Frames), Fenster, Hop (Frames) | Lokale Rechnung | FFT & IR zeigt einseitige Beträge. |
| Musikalische und mehrskalige Transformationen | Spektren und Merkmale → Skalen vergleichen · Skala, Stufen | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Hilbert-, Korrelations- und Cepstrumanalyse | Spektren und Merkmale → Signalbezug · Methode, Bezug | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Faltung und lange Impulsantworten | Spektren und Merkmale → Impulsantwort falten · Antwort, Route | Bedienprobe | Vorbereitete Antwort |
| Allgemeines FIR-/IIR-Filterdesign und Filterbänke | Spektren und Merkmale → Filter entwerfen · Typ, Ordnung, Grenze (Hz) | Lokale Rechnung | Die Filtervorschau zeigt den IIR-Frequenzgang. |
| Resampling und Fractional Delay | Spektren und Merkmale → Zeitbasis ändern · Zielrate (Hz), Verzögerung (Frames) | Bedienprobe | Vorbereitete Antwort. Berechnet: Verhältnis zur Quelle mit 48 kHz. |
| Quantisierung, Dither, Noise Shaping und DC-Korrektur | Spektren und Merkmale → Wortbreite reduzieren · Bits, Dither, Seed, DC | Bedienprobe | Vorbereitete Antwort |
| Oberton-, Inharmonizitätsanalyse und Partial Tracking | Spektren und Merkmale → Teiltöne verfolgen · Grundton (Hz), Teiltöne | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Formant-, LPC- und spektrale Hüllkurvenanalyse | Spektren und Merkmale → Formanten messen · LPC-Ordnung, Fenster (ms) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Mel-Spektrogramm und MFCC | Spektren und Merkmale → Mel und MFCC · Mel-Bänder, Koeffizienten | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Spektrale Klangmerkmale | Spektren und Merkmale → Klangfarbe messen · Merkmal, Band bis (Hz) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Transienten-, Onset- und harmonisch-perkussive Analyse | Spektren und Merkmale → Anschläge finden · Detektor, Schwelle (%) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Rauschprofil- und Modulationsspektrumanalyse | Spektren und Merkmale → Rauschprofil · Profil, Abschnitt (ms) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Klangähnlichkeit und Audio-Fingerprinting | Spektren und Merkmale → Aufnahmen abgleichen · Abfrage, Verfahren | Beispieldaten | Der Quellenvergleich zeigt feste Werte zu einem Beispielpaar. |

## Dynamik

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Parametrischer Kompressor | Dynamik → Kompression · Schwelle (dBFS), Verhältnis, Attack (ms), Release (ms), Detektor, Hold (ms), Knie, Kniebreite (dB) | Lokale Rechnung | Peak-Detektor, Threshold, Ratio, Attack, Release und Makeup sind einstellbar. RMS-Detektor, Hold und weiches Knie sind bedienbar, ohne Rechnung. Die Kurve der Pegelabsenkung ist ein Beispiel. |
| Limiter, Expander, Noise Gate und AGC | Dynamik → Pegel regeln · Modus, Schwelle (dBFS) | Bedienprobe | Vorbereitete Antwort |
| Multiband-Dynamik und De-Esser | Dynamik → Bänder bearbeiten · Trennung (Hz), Ziel | Bedienprobe | Vorbereitete Antwort |
| Transient Shaper | Dynamik → Transienten formen · Attack (%), Sustain (%) | Bedienprobe | Vorbereitete Antwort |
| Sidechain und Lookahead | Dynamik → Steuersignal · Sidechain, Vorlauf (ms) | Bedienprobe | Vorbereitete Antwort |
| Inverse Dynamikparameteranalyse | Dynamik → Kennlinie schätzen · Eingang, Ausgang | Beispieldaten | Der Quellenvergleich zeigt feste Werte zu einem Beispielpaar. |
| Inverse Dynamikbearbeitung | Dynamik → Dynamik zurückgewinnen · Modell, Anhebung (dB) | Bedienprobe | Vorbereitete Antwort |

## Raum und Kanäle

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Systemidentifikation und Raumimpulsantworten | Raum und Kanäle → Raumantwort messen · Anregung, Antwort, Tail (ms) | Beispieldaten | FFT & IR zeigt einen Beispielraum. Eigene Impulsantworten werden auf Format und Rate geprüft. |
| Raumakustische Faltung und Nachhallmerkmale | Raum und Kanäle → Nachhall untersuchen · Messgröße, Band (Hz) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Dereverberation, akustische Entfaltung und Raumkorrektur | Raum und Kanäle → Raum korrigieren · Ziel, Maximale Anhebung (dB) | Bedienprobe | Vorbereitete Antwort |
| Stereoanalyse, Panning und Mid/Side | Raum und Kanäle → Stereobild prüfen · Ansicht, Panorama (%) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Binaurale Synthese, HRTF/HRIR und Ambisonics | Raum und Kanäle → Räumlich rendern · Profil, Azimut (Grad) | Bedienprobe | Vorbereitete Antwort |
| Mehrkanalige Ortung und Beamforming | Raum und Kanäle → Richtung schätzen · Geometrie, Richtung (Grad) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |

## Zeit, Tonhöhe und Struktur

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Time Stretching | Zeit und Tonhöhe → Dauer ändern · Faktor, Anker | Bedienprobe | Vorbereitete Antwort. Berechnet: Zieldauer für zwei Sekunden. |
| Pitch Shifting | Zeit und Tonhöhe → Tonhöhe versetzen · Halbtöne, Dauer | Bedienprobe | Vorbereitete Antwort. Berechnet: Frequenzverhältnis. |
| Formant Shifting und Formant Preservation | Zeit und Tonhöhe → Formanten behandeln · Modus, Halbtöne | Bedienprobe | Vorbereitete Antwort |
| Pitch Correction und Harmonizer | Zeit und Tonhöhe → Stimmung korrigieren · Skala, Zusatzstimmen | Bedienprobe | Vorbereitete Antwort |
| Vocoder | Zeit und Tonhöhe → Vocoder · Träger, Modulator, Bänder | Bedienprobe | Vorbereitete Antwort |
| Spektrales Morphing | Zeit und Tonhöhe → Spektren überblenden · Quelle A, Quelle B, Anteil (%) | Bedienprobe | Vorbereitete Antwort |
| Tempo-, BPM- und Beat-Tracking | Rhythmus und Struktur → Tempo messen · Untergrenze (BPM), Obergrenze (BPM) | Beispieldaten | Modul unter Einrichten mit festen Befunden. Berechnet: Pulsabstand. |
| Downbeat-, Taktart- und Tempokartenanalyse | Rhythmus und Struktur → Taktkarte · Beatspur, Taktart | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Swing-, Groove- und Timinganalyse | Rhythmus und Struktur → Groove messen · Raster, Bezug | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Tonart-, Tonleiter- und Modalitätsanalyse | Rhythmus und Struktur → Tonvorrat · Bereich, Modus | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Harmonische Funktionsanalyse | Rhythmus und Struktur → Harmonie prüfen · Kontext, Akkordspur | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Musikalische Struktur-, Percussion- und Instrumentenanalyse | Rhythmus und Struktur → Abschnitte gliedern · Ebene, Auflösung | Beispieldaten | Modul unter Einrichten mit festen Befunden. |

## Weitere Syntheseverfahren

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Formant-, LPC- und Source-Filter-Synthese | Weitere Klangquellen → Sprachmodell · Anregung, LPC-Ordnung | Bedienprobe | Vorbereitete Antwort |
| Pulse-Density- und Phase-Distortion-Synthese | Weitere Klangquellen → Impulsform · Typ, Tiefe (%) | Bedienprobe | Vorbereitete Antwort |
| Chaotische, stochastische und Geräuschsynthese | Weitere Klangquellen → Textur erzeugen · Verfahren, Seed | Bedienprobe | Vorbereitete Antwort |
| Multisampling | Weitere Klangquellen → Samplezonen · Tastenbereich ab, Tastenbereich bis | Bedienprobe | Vorbereitete Antwort. Berechnet: Belegte Tasten. |
| Unison, Supersaw, Portamento und Glide | Weitere Klangquellen → Stimmen bündeln · Stimmen, Spreizung (Cent), Gleitzeit (ms) | Bedienprobe | Vorbereitete Antwort |
| Microtuning und MPE | Weitere Klangquellen → Stimmung und Ausdruck · Stimmung, MPE-Zone | Bedienprobe | Vorbereitete Antwort |
| Arpeggiator | Weitere Klangquellen → Arpeggiator · Richtung, Raster | Bedienprobe | Vorbereitete Antwort |

## Bewertung, Reparatur und Messung

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Spektrale und mehrskalige Rekonstruktionsmetriken | Qualität und Reparatur → Rekonstruktion bewerten · Fenster (Frames), Gewichtung | Lokale Rechnung | Der Vergleich zeigt eine Log-Spektraldistanz. |
| Lautheits- und True-Peak-Messung | Qualität und Reparatur → Lautheit messen · Modus, Kanalprofil | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Gehörorientierte Filterbänke und Maskierungsmodelle | Qualität und Reparatur → Maskierung · Skala, Maskierer | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Transienten- und räumliche Fehlerbewertung | Qualität und Reparatur → Fehler lokalisieren · Bezug, Ausrichtung | Beispieldaten | Der Quellenvergleich zeigt feste Werte zu einem Beispielpaar. |
| Signalqualitätsmetriken SNR, SDR und SI-SDR | Qualität und Reparatur → Referenzqualität · Referenz, Schätzung, Aggregation | Lokale Rechnung | Der Quellenvergleich berechnet SDR und SI-SDR zweier Spuren, die Werkstatt SNR und SI-SDR von Quelle und Ausgang. |
| Wahrnehmungsorientierte kombinierte Optimierung | Qualität und Reparatur → Optimierungsziel · Ziel, Gewicht | Bedienprobe | Vorbereitete Antwort |
| Denoise und De-Hum | Qualität und Reparatur → Rauschen entfernen · Störung, Netzfrequenz (Hz) | Bedienprobe | Vorbereitete Antwort |
| De-Click und De-Crackle | Qualität und Reparatur → Klicks reparieren · Art, Empfindlichkeit (%) | Bedienprobe | Vorbereitete Antwort |
| Clipping- und Dropout-Analyse mit Reparatur | Qualität und Reparatur → Defekte reparieren · Defekt, Kontext (ms) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |
| Wind- und Plosivlautreduktion | Qualität und Reparatur → Luftstöße reduzieren · Störung, Dämpfung (dB) | Bedienprobe | Vorbereitete Antwort |
| Bandbreiten- und Quantisierungsrauschrekonstruktion | Qualität und Reparatur → Band ergänzen · Ziel, Obergrenze (Hz) | Bedienprobe | Vorbereitete Antwort |
| Verzerrungs-, Intermodulations- und Signalqualitätsmessung | Qualität und Reparatur → Verzerrung messen · Prüfung, Band (Hz) | Beispieldaten | Modul unter Einrichten mit festen Befunden. |

## Betrieb, Labor und Webanwendung

| Funktion | Werkstatt → Aufgabe · Eingaben | Verarbeitung | Im Prototyp sichtbar |
|---|---|---|---|
| Multi-Rate-DSP-Verarbeitung | Betrieb und Messlabor → Ratenübergang prüfen · Zweig, Achse | Diagnose | Der Prototyp rechnet durchgehend mit 48 kHz. |
| Latenzkompensation und Mehrkanalsynchronisation | Betrieb und Messlabor → Kanäle synchronisieren · Gruppe, Maß | Diagnose | Die Verarbeitung läuft in Mono. |
| Sidechain-Routing und Parameter-Smoothing | Betrieb und Messlabor → Steuerweg glätten · Steuerung, Rampe (ms) | Bedienprobe | Vorbereitete Antwort. Berechnet: Rampenlänge bei 48 kHz. |
| Dynamische Patchänderung im Betrieb | Betrieb und Messlabor → Patch wechseln · Patch, Ziel (Frames) | Bedienprobe | Vorbereitete Antwort. Berechnet: Zielzeit bei 48 kHz. |
| Zustands-Snapshot und Wiederaufnahme | Betrieb und Messlabor → Zustand fortsetzen · Zustand, Profil | Bedienprobe | Vorbereitete Antwort |
| Deterministische Block-/Sampleverarbeitung und Rendering | Betrieb und Messlabor → Rendering vergleichen · Teilung, Ansicht | Diagnose | Die Pegelprobe vergleicht drei Blockaufteilungen. |
| Echtzeit-Diagnostik und Ressourcenüberwachung | Betrieb und Messlabor → Auslastung überwachen · Zeitfenster (s), Anzeige | Bedienprobe | Vorbereitete Antwort |
| Virtuelles DSP-Messlabor und Testsignalgenerator | Betrieb und Messlabor → Messsignal vorbereiten · Anregung, Pegel (dBFS), Seed | Lokale Rechnung | Der Synthesizer erzeugt Sinus und Mehrton. |
| Lokale Web-GUI zur Dateianalyse | Betrieb und Messlabor → Sitzung öffnen · Sitzung, Dateimodule | Lokale Rechnung | Dateiauftrag, Abbruch mit Teilstand und Downloads sind bedienbar. Startcode, Übertragung und Verbindungsverlust sind nachgestellt. |
