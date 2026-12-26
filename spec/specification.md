# Spezifikation — Modularer DSP-Analyser

Dieses Zielbild präzisiert das [Lastenheft](lastenheft.md). Dessen Prioritäten, Referenzprofile und
Abnahmekriterien haben Vorrang. Die beschriebenen Abläufe gelten jeweils für den vereinbarten Lieferumfang
und die vom Modul ausgewiesene Betriebsart.

### Lesewege für Entwicklung und Abnahme

| Aufgabe | Fachlicher Einstieg | Technischer Vertrag | Unabhängige Kontrolle |
|---|---|---|---|
| WAV analysieren und Ergebnisse schreiben | LH-FA-01.a, LH-FA-04.a, LH-FA-29.a | SPEC-044, SPEC-050 bis SPEC-052 | SPEC-060, Kanalfolge und Ereignisvergleich |
| Gleichzeitige Grundtöne bestimmen | LH-FA-05.a | SPEC-061, Spektralmaxima und Energiezuordnung | SPEC-054, zeitbezogene Zuordnung |
| Modulierte Verzögerung schätzen | LH-FA-06.a, LH-FA-07.a, LH-FA-23.a | SPEC-062, Beobachtung und Anpassung | SPEC-055 und SPEC-056, Klassen und Parameter |
| Musikalische Zeitverläufe exportieren | LH-FA-12.a, LH-FA-13.a, LH-FA-25.a | SPEC-046, Tickposition und Überlappung | SPEC-057, fachlicher Zeitabgleich |
| Livebetrieb prüfen | LH-FA-02.a, LH-FA-28.a, LH-FA-154.a | SPEC-037, SPEC-044, SPEC-052 | SPEC-058 und SPEC-063, Ressourcen und Fristen |
| Rekonstruktion optimieren | LH-FA-32.a bis LH-FA-38.a | SPEC-035, SPEC-036, SPEC-047 | SPEC-065 und SPEC-066, PCM und Annahmehistorie |
| Eigenes Modul einbinden | LH-FA-03.a | SPEC-001, SPEC-033 | SPEC-059, Zählmodul und Wiederholung |
| Prüfauftrag vorbereiten | LH-FA-155.a | SPEC-025, SPEC-039, SPEC-049 | SPEC-053 und SPEC-064, Korpus und Eingangsprüfung |

Die fachlichen Abschnitte legen Eingaben und Entscheidungen fest. Bei einer Gegenprobe berechnet der Prüfer
den Sollwert aus den angegebenen Ausgangsdaten. Ein Rechenbeispiel belegt jeweils die beschriebene Regel.
Die statistischen Nachweise erfordern die vollständigen Referenzgruppen des Lastenhefts.

### Formelverzeichnis

| Messaufgabe | Gleichungen |
|---|---|
| Pegel und Spektrum | [RMS, Peak und dBFS](#effektivwert-spitzenwert-und-pegel) · [Binfrequenz](#spektralamplitude-und-frequenzachse) |
| Tonhöhe | [Notennummer und Cent](#notennummer-und-abweichung-in-cent) · [Zuordnungskosten](#zuordnungskosten-in-cent) |
| Rekonstruktion | [Fehlerenergie](#normierter-rekonstruktionsfehler) · [Zielfunktion](#regularisierte-zielfunktion) |
| Filter | [Differenzengleichung](#differenzengleichung-des-normierten-filters) |
| Signalqualität | [SDR und SNR](#sdr-und-snr-in-db) · [SI-SDR](#skalierungsinvariante-rekonstruktion-si-sdr) |
| Klangerzeugung | [Teiltöne](#teiltonplan-und-abgleich-der-stimmen) · [Tabellen](#wavetable-adresse-und-tabellenübergang) |
| Bandbegrenzung | [Harmonische](#bandbegrenzung-der-periodischen-referenzquellen) · [Laufzeit](#interne-frames-und-filterlaufzeit) |
| Filtermodelle | [Integratorpaar](#zustandsvariablenfilter-mit-gemeinsamem-integratorpaar) · [Stufen](#nichtlineare-stufen-und-rückkopplung) · [Newton-Verfahren](#newton-schritt-und-schutz-bei-fehlender-konvergenz) |
| Filterentwurf | [FIR](#fir-entwurf-mit-gewichteter-fehlerenergie) · [IIR](#butterworth-entwurf-aus-zwei-bandkanten) · [Sektionen](#sektionen-import-und-wiederaufnahme) |
| Steuerpfad | [Stimmenersatz](#ereignisbindung-bei-stimmenersatz) · [Matrix](#modulationspfad-vom-trigger-bis-zum-filter) · [Cutoff](#gesamtgrenzfrequenz-und-stufenfrequenz) |
| Resonanzmessung | [Rückwärtsauflösung](#unabhängige-referenz-durch-rückwärtsauflösung) · [Selbstoszillation](#selbstoszillation-bei-48-khz) |
| Synthesesteuerung | [Oszillatorphase](#phasenfortschritt-und-reset) · [ADSR](#adsr-segmentverlauf-und-freigabe) |
| Modulation | [Periodenfit und Tiefe](#periodenfit-für-die-verzögerungsspur) |
| Abnahme | [Frequenz- und Pegelfehler](#relativer-frequenzfehler-und-absoluter-pegelfehler) |
| Digitalsignal | [PCM](#pcm-skalierung-und-codegrenzen) · [Zeitachse](#zeitstempel-und-eingabeposition) · [Ratenwechsel](#rundung-und-zielgrenze-beim-ratenwechsel) |
| Klangsynthese | [Phase](#phase-bei-konstanter-frequenz) · [Modulation](#amplituden--ring--frequenz--und-phasenmodulation) · [Granularsynthese](#start-und-exklusives-ende-eines-korns) |
| Filter und Messung | [RC-Filter](#rc-filter-mit-vorverzerrung) · [Filterbank](#rekonstruktion-der-filterbank) · [Übertragung](#übertragung-aus-dem-kreuzspektrum) |
| Frequenzanalyse | [Fourier-Transformation](#diskrete-fourier-transformation-und-inverse) · [Hann-Fenster](#periodisches-hann-fenster) · [Mel-Skala](#mel-skala) |
| Dynamik und Formanten | [Glättung](#gedächtnisfaktor-der-glättung) · [Resonanzpaare](#radius-und-winkel-eines-resonanzpaars) |
| Detektion | [Sensitivität und Spezifität](#sensitivität-und-spezifität) · [Micro-F1](#micro-f1) |
| Tonhöhensteuerung | [Keytracking](#keytracking-in-oktaven) · [Verstimmung](#verstimmung-in-cent) |
| Zeitvergleich | [Korrelation](#normierte-korrelation) · [Mindestüberdeckung](#mindestüberdeckung) |
| Hilbert-Analyse | [Binmaske](#analytisches-signal-und-hilbert-maske) · [Phase](#phase-und-momentanfrequenz) · [Hüllkurve](#hüllkurve-und-amplitudenmodulation) |
| Kontrollsignale | [DFT-Vektoren](#fourier-prüfwerte-für-vorzeichen-und-skalierung) · [Schwebung](#tremolo-und-schwebung) |

**Fachlicher Bezug.** Die Fourier- und Hilbert-Beispiele folgen den Themen des Kurses
*Euler-Formel, Fourier-Transformation und Hilbert-Transformation* von pt9912, Einheiten 6 und 7
(CC BY 4.0, https://creativecommons.org/licenses/by/4.0/). Die Prüfvektoren und Sollwerte sind für
dieses Referenzprofil eigenständig berechnet.

## 1. Algorithmen und Datenflüsse

Die Verfeinerungen folgen der Reihenfolge des Vertrags. Ab LH-FA-90 bezeichnet der Zusatz in der Überschrift
die Lieferpriorität gemäß LH-FA-03. Für LH-FA-01 bis LH-FA-89 gelten die einzeln ausgewiesenen Ausnahmen.
Jedes Prüfprofil bindet die Akzeptanzfälle des jeweiligen Vertragsabschnitts an die Referenzbedingungen aus
LH-QA-11. Die quantitativen Grenzen gelten einschließlich ihrer dort und im jeweiligen Qualitätsziel
festgelegten Fallzahlen, Ausnahmen und Zählregeln.

### Aufträge und Eingang

#### LH-FA-01.a — Audiodateien analysieren

Der Dateileser ermittelt das Profil vor der ersten Ausgabe und zählt dekodierte Frames statt Containerbytes.
Ein gültiger leerer Datenbereich erzeugt nur den Abschluss. Ein abgeschnittener Frame oder ein beschädigter
Header beendet den Auftrag mit Format und Fehlerposition.

Die Zeitzuordnung bezieht sich auf den ersten dekodierten Nutzframe. Ein leerer gültiger Container erhält
den Abschluss mit Framezahl null und einer leeren Messmenge. Fehlerdiagnosen nennen die Formatkennung und
die Position, soweit bekannt.

#### LH-FA-02.a — Fortlaufende Audiodaten analysieren

Der Auftrag durchläuft Vorbereitung, Verarbeitung und bei regulärem Ende das Leeren der Puffer. Ein Modul
sammelt Frames bis zum nächsten fälligen Fenster. Die Fensterposition folgt dem Hop des Moduls unabhängig
von der Länge der Übergabeblöcke. Bei Rückstau pausiert eine steuerbare Quelle. Bei unvermeidbarem Verlust
meldet die Quelle die Lücke oder bricht kontrolliert ab.

Eine Lücke beendet die zusammenhängende Evidenz. Offene Ereignisse enden spätestens am Lückenbeginn,
die nächste Beobachtung startet mit leerer Fensterhistorie. EOF verarbeitet den gültigen Rest genau einmal.
Analysefenster dürfen intern aufgefüllt werden. Die Zeitgrenze der Beobachtung bleibt das Ende der echten Daten.
Ein deklarierter Effektnachlauf gehört zur Renderausgabe. Abbruch kennzeichnet den erreichten Stand als unvollständig.

Ein Zeitstempel begleitet die erste verfügbare Evidenz. Der Scheduler gibt Grundmerkmale spätestens nach 250
ms und Tonkandidaten innerhalb einer Sekunde im Standardprofil aus. Nach ausreichender Beobachtung werden
fällige Updates mindestens sekündlich verarbeitet. Ein Hintergrundauftrag erhält einen separaten Puffer und
darf diese Fristen nicht verschieben.

#### LH-FA-03.a — Analysemodule auswählen und erweitern

Ein Auftrag verbindet Eingabe, ausgewählte Module, Parameter und Ausgabeziele. Der Planer löst aus den
Modulbeschreibungen die benötigten Vorleistungen rekursiv auf. Er prüft Betriebsart, Kanalbelegung, Raten,
Wertebereiche und verfügbare Ressourcen vor dem Start. Eine unbekannte Abhängigkeit oder ein unzulässiger
Zyklus beendet die Planung mit dem betroffenen Modul und Port als Fehlerort.

Gleiche Vorleistungen mit identischem Eingang, Zeitraster und Parameterprofil lassen sich gemeinsam
berechnen. Jeder zustandsbehaftete Verarbeitungspfad besitzt seinen eigenen Zustand. Der Plan veröffentlicht
nur die angeforderten fachlichen Ergebnisse. Beispielsweise kann eine Spektraldistanz intern Mel-Bänder
nutzen, auch wenn die eigenständige Merkmalsanalyse fehlt.

Die Registrierung aus SPEC-033 lässt sich mit einem unabhängigen Framezähler prüfen. Ein Auftrag mit Zähler
und Pegelmessung liefert zwei getrennt zuordenbare Ausgaben. Die Modulports deklarieren außerdem
Betriebsarten, zulässige Eingabebereiche und unterstützte Kanalzahlen.

Der Plan hält je Vorleistung fest, ob sie intern oder öffentlich verwendet wird. Die Muss-Funktion erhält
die benötigten Teiloperationen auch bei ausgelassenem optionalem Modul. Vor Abnahme dokumentiert das
Lieferprofil zu jedem ausgelassenen Soll die vereinbarte Abweichung. Für gelieferte Erweiterungen gelten die
vollständigen Prüfprofile.

### Akustische Merkmale und Tonerkennung

#### LH-FA-04.a — Akustische Grundmerkmale bestimmen

Die Peakverfeinerung und die Randbehandlung folgen SPEC-061.

##### Effektivwert, Spitzenwert und Pegel

Die Pegelmessung verwendet je Kanal die $N$ gültigen, ungewichteten Samples $x[n]$ im Messintervall.
Die Amplituden sind auf Vollaussteuerung normiert. Ein leeres Intervall liefert keine Messung.

###### Effektivwert (RMS)

$$
\mathrm{RMS}(x) = \sqrt{\frac{1}{N}\sum_{n=0}^{N-1} x[n]^2}
$$

Der Nenner zählt die tatsächlich vorhandenen Samples. Ein aufgefülltes Restfenster behält seine gültige Länge.

###### Spitzenwert (Peak)

$$
\mathrm{Peak}(x) = \max_{0 \le n < N} \lvert x[n]\rvert
$$

Der Betrag berücksichtigt positive und negative Ausschläge gleichermaßen.

###### Pegel in dBFS

$$
L_{\mathrm{dBFS}} = 20\log_{10}\!\left(\frac{A}{A_{\mathrm{FS}}}\right), \qquad A>0
$$

$A$ ist der lineare RMS- oder Peak-Wert. Im normierten Profil gilt $A_{\mathrm{FS}}=1$.
Bei Stille bleiben beide linearen Werte null. Der logarithmische Wert fehlt mit dem Grund Stille.

**Rechenprobe.** Für $x=(-1,0,1,0)$ beträgt die Quadratsumme 2. Bei vier Samples ergibt sich

$$
\mathrm{RMS}(x)=\sqrt{\frac{2}{4}}\approx 0{,}7071,
\qquad \mathrm{Peak}(x)=1.
$$

Das entspricht rund −3,01 dBFS für RMS und 0 dBFS für Peak.

##### Spektralamplitude und Frequenzachse

Das einseitige Amplitudenspektrum teilt durch die Fenstersumme und verdoppelt innere Bins. Eine Parabel um
das stärkste isolierte Maximum verfeinert die Frequenzschätzung. Die Amplitude hat die Einheit FS.
Bei einer Transformationslänge $N$, Rate $f_s$ in Hz und Binindex $k$ gilt

$$
f_k = \frac{k f_s}{N}.
$$

Beim periodischen Hann-Profil liegt Bin 100 mit 2048 Frames und 48 kHz bei 2343,75 Hz. Ein Randmaximum wird
ohne ungültigen Nachbarzugriff bewertet. Die Sinusprüfung vergleicht den Pegel mit den tatsächlichen Samples
statt mit einem angenommenen idealen Spitzenwert.

#### LH-FA-05.a — Mehrstimmige Töne erkennen

Die Teiltöne werden nach SPEC-061 verteilt. Der unabhängige Prüfer ordnet die Ergebnisse gemäß SPEC-054 zu.

Aus lokalen Spektralmaxima entstehen Grundtonkandidaten durch Division durch mögliche Harmonischenordnungen.
Der Detektor bewertet gemeinsam erklärbare Teiltöne und konkurrierende Grundtöne pro Fenster. Dabei zählt
ein geteilter Partialton mit höchstens seiner beobachteten Energie. Zeitliche Zuordnung verbindet Kandidaten
über benachbarte Fenster anhand von Frequenzabstand und Pegelverlauf. Mehrdeutige Zuordnungen bleiben
sichtbar.

##### Notennummer und Abweichung in Cent

$$
\begin{aligned}
m &= 69 + 12\log_2\!\left(\frac{f}{a}\right) \\
\Delta_{\mathrm{Cent}} &= 100\left(m-\operatorname{round}(m)\right)
\end{aligned}
$$

$f$ und die Referenzfrequenz $a$ stehen in Hz. Die kontinuierliche Notennummer $m$ bleibt bis zur
Berechnung der Abweichung ungerundet.

Das Referenzprofil prüft bis zu vier Grundtöne von 82,4 bis 2093 Hz. Stille liefert keine bestätigte Note.
Für die Abnahme werden Treffer, Fehlalarme und Auslassungen je 100-ms-Fenster nach LH-QA-02 gezählt.
Kandidaten ohne gesicherte Zuordnung tragen eigene Evidenzwerte.

Bei A4=440 Hz ergibt die Referenz 440 Hz die Note 69 mit null Cent Abweichung. Bei mehr als vier Kandidaten
weist das Vier-Ton-Profil die Auswahlgrenze und offene Alternativen aus.

Das Auswerteraster aus LH-QA-02 umfasst stabile Sollintervalle sowie stumme und tonlose Negativfenster. Bei
Überlappungen ist die Zuordnung eineindeutig. Aus zwei korrekt zugeordneten Tönen, einem verpassten Ton und
einem Fehlalarm ergibt sich $F_1=4/6$.

#### LH-FA-06.a — Chorus-Effekt erkennen

SPEC-062 legt die Überdeckung der Verzögerungssuche fest.

Der Detektor verfolgt zeitvariable Verzögerungskandidaten über aufeinanderfolgende Fenster und prüft
periodische Verläufe gegen statische Verzögerung, reine Pegel- und Tonhöhenmodulation. Bei 0,1 Hz benötigen
drei Perioden 30 s zusammenhängendes Signal. Vor ausreichender Beobachtung oder bei fehlender Anregung
bleibt das Urteil unbestimmt. Das Modul trennt den Effektbefund von der Identifizierbarkeit einzelner
Parameter. Bei mehreren Effekten bleiben die Einzelurteile getrennt.

Das Suchprofil umfasst 10–30 ms Grundverzögerung, 0,1–5 Hz und 1–5 ms Tiefe. Für die Entscheidung speichert
das Profil Beobachtungsdauer, Mindestenergie und Schwellen vor der Auswertung. Bei ausreichender Energie
wird nach dem dritten Zyklus spätestens innerhalb einer Sekunde ein Urteil veröffentlicht.

Bei 5 Hz reichen für die Referenzbeobachtung 0,6 s mit hinreichender Evidenz. Fenster über eine Lücke
bleiben davon ausgenommen. In der Auswertung gemäß LH-QA-03 verbleiben unbestimmte Pflichtfälle und
technische Fehler im Nenner.

#### LH-FA-07.a — Chorus-Parameter schätzen

Die Koeffizienten aus SPEC-062 liefern die Größen für den gemeinsamen Vergleich in SPEC-056.

Der Schätzer passt einen periodischen Verlauf an die Verzögerungsspur jeder unterscheidbaren Kopie an.
Zeitmittel und maximale absolute Abweichung liefern Grundverzögerung und Tiefe in ms, der Kehrwert der
Periodendauer die Rate in Hz. Ohne trockene Spur dienen zeitvariable Korrelationsmaxima als Beobachtung. Bei
überlagerten Spuren trägt jeder Parameter einen eigenen Gültigkeitsstatus.

Der gemeinsame Treffer verlangt alle drei gültigen Parameter im selben Fall gemäß LH-QA-04. Der Blindlauf
erhält nur beobachtetes Audio. Eine zusätzlich gelieferte trockene Spur kennzeichnet eine getrennte
Auswertung.

### Ausführung und Bedienung

#### LH-FA-08.a — Ergebnisse bereitstellen

Die Bibliothek übergibt vorläufige und endgültige Befunde über SPEC-003. Jede Revision behält ihren
Schlüssel auch bei korrigiertem Beginn. Ein Detektor kann nur nach erfolgreicher Ausführung ein Fachurteil
liefern. Ein fehlender Messwert behält den Grund, eine Konfidenz außerhalb [0,1] ist ein Ausgabefehler. Die
CLI trennt Diagnosen vom Ergebnisstrom.

Eine Hypothese trägt Annahmen-, Modell- und Rangkennung. Die Abschlussrevision enthält den Ausführungsstatus
aller gewählten Module. Ein fachlich unbestimmter Befund ist eine ausgeführte Detektion. Der Fehlerkanal
bleibt für Diagnose und Abbruch reserviert.

Vorläufige Ergebnisse werden mit steigender Revision und final=false übertragen. Der technische Fehler einer
Vorleistung setzt abhängige Detektionen auf nicht ausgeführt. Bei Benutzerabbruch oder Zeitablauf bleibt
auch ein gültiger Zwischenstand ausdrücklich unvollständig.

#### LH-FA-09.a — Analyse konfigurieren und zurücksetzen

Der Konfigurationsleser prüft die Schlüssel jeder Quelle und führt Standardwerte, YAML und explizite CLI-Werte
in dieser Reihenfolge zusammen. Pro Schlüssel gewinnt der letzte gesetzte Wert, auch bei 0 oder falsch als
explizitem Zahlen- bzw. Wahrheitswert. Erst die vollständig validierte Konfiguration aktiviert den Auftrag.
Reset übernimmt die Konfiguration, erzeugt eine neue Analysekennung und leert Fenster, Filterzustände,
Ereignisse und Suchzustand. Ausstehende Ausgaben der alten Kennung gehören zum alten Auftrag.

Der Leser lehnt unbekannte Schlüssel bereits in der betreffenden Quelle ab. Reset trennt den bisherigen
Ereignisstrom an der Auftragsgrenze. Ein Block nach Reset hat denselben Anfangszustand wie der erste Block
einer unabhängigen Analyse mit gleicher Konfiguration.

Beim Parameter Blocklänge führt ein Standardwert von 1024 mit 512 in der Datei und 256 in der Kommandozeile
zu 256. Nach Reset bleiben 256 wirksam. Die alte Analyse endet ohne offene fachliche Ereignisse im neuen
Auftrag.

Eine explizite Rücksetzung verwirft auch die offenen Ergebnisse und den Zufallszustand je Modul. Ein
ungültiger Schlüssel führt zu einer Diagnose mit Herkunft und Feldpfad. Eine Erstanalyse mit ungültiger
Konfiguration besitzt keine aktivierten Module.

#### LH-FA-10.a — Live-Audioaufnahme

Die Aufnahme öffnet das gewählte ALSA-Gerät mit ausgehandeltem Mono- oder Stereoprofil. Der Adapter ordnet
Gerätepositionen fortlaufenden Frames zu. Bei Überlauf meldet er die Differenz zur erwarteten Position, bei
unbekannter Verlustdauer einen kontrollierten Abbruch. Ein fehlendes Gerät liefert einen Gerätefehler vor
der ersten Übergabe.

### Musikalische Ereignisse und Quellen

#### LH-FA-11.a — Tonverlauf und Lautstärke

Eine Tonspur führt Beginn, vorläufiges Ende, Frequenzstützstellen und geschätzten RMS-Pegel des zugeordneten
Anteils in dBFS. Bei Überlappung entscheidet die Zuordnung der Teiltöne über getrennte Pegel. Unauflösbare
Anteile bleiben unsicher. Stille öffnet keine Spur, EOF schließt offene Verläufe an der Aufnahmegrenze.

#### LH-FA-12.a — Akkorderkennung

Der Akkordvergleich summiert die Evidenz je Tonklasse über die Oktaven und vergleicht alle zwölf
Transpositionen der Mengen {0,4,7} und {0,3,7}. Der Basston beschreibt die Umkehrung. Bei fehlender Terz
bleiben konkurrierende Deutungen erhalten. Stille ergibt keinen Akkord, uneindeutige Evidenz den Status
unbestimmt.

Das Vokabular benennt Grundton und Qualität unabhängig von der Basslage. C, E und G ergeben C-Dur, auch
mit E im Bass. Der Prüfer verrechnet die Dauer je Grundton- und Qualitätslabel einschließlich Kein-Akkord.
Die Klassifikation benötigt keinen vorgelagerten Tonartdetektor.

#### LH-FA-13.a — MIDI und Notentranskription

Der Ereignisvergleich aus SPEC-057 liegt vor der Exportquantisierung.

Der Export bildet Beginn und Ende einzeln aus der Originalzeit auf die Tickachse ab und berechnet die Dauer
aus der Differenz. Bei 120 BPM und 960 Ticks je Viertel dauert ein Tick rund 0,521 ms. Überlappende gleiche
Noten erhalten unterscheidbare Kanalzuordnungen. Velocity wird aus dem relativen Pegel auf 1–127 abgebildet.
Eine unabhängige Rücklesung prüft die Zeitgrenzen nach LH-QA-09 und die Exportquantisierung getrennt.

Das Referenzformat ist SMF Typ 1 mit eigener Tempospur. Der Export koppelt jede Note an genau ein Ende und
erhält die geschätzte Velocity von 1 bis 127. Bei erschöpfter Kanalbelegung für überlappende gleiche Noten
wird eine nicht darstellbare Zuordnung gemeldet. Die Quantisierung prüft Onset und Dauer jeweils gegen die
ursprünglichen Ereignisse innerhalb 10 ms.

Die Transkription schätzt Tonbeginn und Ende aus den zusammenhängenden stabilen Kandidaten und ihrer
Einsatzhüllkurve. Die lesbare Ereignisliste enthält Note, Beginn, Dauer und geschätzte Velocity. Im
Typ-1-Profil trennt die Tempospur Zeitbezug und Notenspuren. Ein ungültiges Ziel führt vor Freigabe der
Datei zu einem Exportfehler.

#### LH-FA-14.a — Mehrstimmiger Gesang und Instrumente

Der Trenner gruppiert Tonspuren nach gemeinsamem Einsatz, harmonischem Verlauf und räumlicher Evidenz.
Zeit-Frequenz-Masken teilen die komplexen Eingangswerte auf unterscheidbare Quellen auf. Nicht zuordenbare
Energie bleibt separat. Stimmen derselben Klasse behalten eigene Kennungen. Nach der Rücktransformation
werden Rate, Länge und Kanäle auf das Original bezogen. Für Gesang, Gitarre und Klavier erfolgt die
1:1-Zuordnung gemäß LH-QA-09.

Das Quellprofil unterscheidet einen gesicherten Klassenbefund von einer anonymen Spur. Auf dem eingefrorenen
Mischkorpus misst die Prüfung die Verbesserung der SI-SDR relativ zur Eingangsmischung je nichtstummer
Referenz. Fehlende Spuren zählen als Fehlschläge. Die Zeitbasis bleibt über alle Kanäle identisch.

Zur Abnahme erzeugt die Auswertung eine Kostenmatrix zwischen allen anonymen Spuren und den gültigen
Referenzen. Jede Spur und jede Referenz darf höchstens einmal vorkommen. Die Auswertung schließt
Nullreferenzen vor der Zuordnung aus und protokolliert deren Kennungen. Sie maximiert lexikografisch
die Zahl zugeordneter gültiger Referenzen, die Zahl perfekter Paare, die negative Zahl der Paare mit
verschwindender Projektion und zuletzt die Summe der endlichen SI-SDR-Werte in dB. Bei Gleichstand
entscheidet der lexikografisch kleinste vollständige Zuordnungsvektor. Die Auswertung sortiert aktive
Referenzen nach unveränderlicher Kennung und schreibt je Position eine Spurkennung oder den Platzhalter
„fehlend“. Kennungen vergleichen sich byteweise in UTF-8. Der Platzhalter folgt jeder echten Kennung.
Stumme Spuren nehmen an der Zuordnung nicht teil. Bei gleich guter Spur T für A und B mit A vor B gewinnt
(T, fehlend) gegen (fehlend, T). Die Reihenfolge der angelieferten Dateien hat keinen Einfluss.

Die Abdeckung ist die Zahl zugeordneter aktiver Referenzen geteilt durch alle aktiven Referenzen.
Neun von zehn genügen, acht von neun scheitern. Ohne aktive Referenzen fehlt der Abnahmenachweis.
Fehlende Spuren bleiben als Fehlschläge im Bericht. Die Auswertung zählt jede Zuordnung einmal und
berechnet die Verbesserung je Quelle nach folgender Tabelle. P steht für perfekte Rekonstruktion,
O für orthogonale Projektion und E für einen endlichen Wert gemäß LH-FA-140.a.

| Mischung gegen Referenz | Ausgabe O | Ausgabe E | Ausgabe P |
|---|---|---|---|
| O | unbestimmt | obere Grenze | obere Grenze |
| E | untere Grenze | Ausgabe minus Mischung in dB | obere Grenze |
| P | untere Grenze | untere Grenze | unbestimmt |

Eine stumme Mischung hat keine gültige Basis. Sie und unbestimmte Differenzen zählen als Fehlschläge
ohne Rangwert. Der Bericht weist die Zahl der Rangwerte neben der Abdeckung aus. Ohne Rangwerte fehlt der Median.
Bei weniger als 90 % Abdeckung bleibt ein berechneter Median rein informativ.
Die Medianbildung sortiert untere Grenze, endliche Werte aufsteigend und obere Grenze. Bei ungerader
Anzahl gilt der mittlere Rang. Bei gerader Anzahl gilt für zwei endliche Werte ihr arithmetisches
Mittel, bei einer Grenze und einem endlichen Wert die Grenze, bei gleichen Grenzen die gemeinsame Grenze.
Entgegengesetzte Grenzen im mittleren Paar liefern keinen Abnahmenachweis.
Alle Sonderfälle verwenden die Statusdarstellung aus LH-FA-140.a.

**Abnahmefall.** Für a = (1, −1, 0, 0), b = (1, 0, −1, 0) und Mischung a+b ergeben sich je Referenz
$10\log_{10}(3)$ dB für die Mischung und $-10\log_{10}(3)$ dB für die falsche Spur.
Sowohl (a, b) als auch (b, a) liefern zwei perfekte Treffer und bestehen die 3-dB-Schwelle.

### Effektbefunde

#### LH-FA-15.a — Flanger erkennen

Der Flanger-Detektor sucht nach einem annähernd äquidistanten Kamm mit gemeinsam wandernden Kerben. Der
Kehrwert des Kerbenabstands in Hz liefert die Verzögerung in Sekunden. Ein zeitlich konstanter Kamm trägt
keine Modulationsevidenz. Überlappende Verzögerungsmodelle ohne unterscheidbare Merkmale bleiben unbestimmt.

Der Vergleich berücksichtigt direkte und verzögerte Signalanteile. Im Kammfilter-Referenzfall beträgt für 2
ms Laufzeit der Abstand benachbarter Kerben 500 Hz. Die Freigabe erfolgt gegen getrennte Mono- und
Stereofälle mit den Grenzen aus LH-QA-08.

#### LH-FA-16.a — Phaser erkennen

Der Phaser-Detektor verfolgt wandernde Minima über mehrere Frequenzbänder und prüft ihre Abstände gegen
modulierte Allpass-Kaskaden. Ein gleichmäßig gerastertes Delay-Muster dient als Gegenhypothese. Bei
ungenügend angeregten Bändern bleibt die Stufenzahl offen und bei fehlender Trennbarkeit auch das Urteil.

#### LH-FA-17.a — Vibrato erkennen

Pro stabiler Tonspur wird die langsame Grundbewegung vom Verlauf in Cent abgezogen. Periodische Restbewegung
mit kohärenter Verschiebung der Obertöne stützt Vibrato. Tonwechsel, isolierte Pegelmodulation und zu kurze
Spuren liefern keine gesicherte positive Evidenz.

Das Prüfprofil bewertet periodische Tonhöhenbewegung im Bereich 0,5–8 Hz und 10–100 Cent nach LH-QA-08. Bei
0,5 Hz benötigt das Beobachtungsfenster für drei Perioden sechs Sekunden.

#### LH-FA-18.a — Tremolo erkennen

Das Modul bewertet die periodische Änderung der linearen Amplitudenhüllkurve über mehrere Bänder. Die Tiefe
ergibt sich aus der Differenz der Extremwerte geteilt durch ihre Summe im sinusförmigen Referenzprofil. Bei
verschwindender Summe ist die Tiefe unbestimmt. Wiederholte einzelne Anschläge dienen als konkurrierende
Erklärung.

##### Tremolo und Schwebung

Der Referenzvergleich verwendet eine Sekunde bei 48 kHz ohne zusätzliche Fenstergewichtung.
Die Zeit $t$ steht in Sekunden. Das erste Signal besitzt eine nichtnegative Modulation mit 6 Hz.
Das zweite überlagert zwei konstante Frequenzen mit 6 Hz Abstand.

$$
\begin{aligned}
x_{\mathrm{AM}}(t) &= \bigl(0{,}5+0{,}25\cos(2\pi\cdot 6t)\bigr)\cos(2\pi\cdot 400t) \\
x_{\mathrm{Paar}}(t) &= 0{,}25\cos(2\pi\cdot397t)+0{,}25\cos(2\pi\cdot403t)
\end{aligned}
$$

Bei der ersten Eingabe liegen die Spektrallinien bei 394, 400 und 406 Hz. Die Hüllkurve schwankt zwischen
0,25 und 0,75 FS. Die Referenztiefe beträgt 50 %. Bei der zweiten Eingabe liegen zwei gleich starke Linien
bei 397 und 403 Hz. Gemäß LH-FA-92.a ergeben sich die folgenden Beträge der analytischen Signale.

$$
\begin{aligned}
A_{\mathrm{AM}}(t)&=0{,}5+0{,}25\cos(2\pi\cdot6t) \\
A_{\mathrm{Paar}}(t)&=0{,}5\,|\cos(2\pi\cdot3t)|
\end{aligned}
$$

Beide Beträge erreichen sechs Maxima pro Sekunde. Der Detektor prüft deshalb zusätzlich die Lage des
Trägers, die Seitenbänder und die Modulation in getrennt beobachtbaren Bändern. Im zweiten Fall erklärt
das stationäre Frequenzpaar die Schwankung vollständig. Allein aus dem Hüllkurvenverlauf darf kein
gesichertes Tremolo entstehen. Bleiben die Erklärungen gleich plausibel, gilt SPEC-045.
Der Negativfall bleibt im Nenner der Spezifität gemäß SPEC-055.

#### LH-FA-19.a — Delay erkennen

Die Analyse vergleicht zeitversetzte Kopien anhand normierter Kreuzkorrelation und wiederkehrender
Transienten. Konsistente Abstände und abfallende Kopiepegel stützen einen Delay-Kandidaten. Bei periodischem
Quellmaterial bleiben musikalische Wiederholung und Echo konkurrierende Erklärungen.

Der Referenzfall mit 120 ms Verzögerung bei 48 kHz hat eine Wiederholungsposition bei 5760 Frames. Das Modul
vergleicht den Versatz in Originalframes vor jeder Umrechnung. Ein einzelner isolierter Impuls ohne
Folgereignis stützt keine Delay-Behauptung.

#### LH-FA-20.a — Reverb erkennen

Nach isolierten Energieabfällen verfolgt der Detektor die Abklingkurve je Band bis zur Rauschgrenze. Mehrere
konsistente diffuse Ausläufe stützen Nachhall. Diskrete Wiederholungen und die Eigenhüllkurve der Quelle
fließen in die Gegenbewertung ein. Ein abgeschnittener Auslauf begrenzt die Aussage.

#### LH-FA-21.a — Distortion erkennen

Der Detektor verknüpft zusätzliche Harmonische und Intermodulationsprodukte mit Änderungen des
Eingangspegels. Ein Vergleich mit einem linearen Quellprofil begrenzt Fehlalarme bei obertonreichen Tönen.
Ohne identifizierbaren Zusammenhang zwischen Pegel und Verzerrung bleibt die Zuordnung unsicher.

#### LH-FA-22.a — Kombinierte Effekterkennung

Jeder aktivierte Detektor liefert ein eigenes Urteil für dasselbe Intervall. Fehlende oder unbestimmte
Pflichturteile setzen den globalen Dry-Status auf unbestimmt. Sonst schließt ein positiver Befund Dry aus. Dry
setzt mindestens einen anwendbaren Detektor und explizit negative Urteile aller anwendbaren aktivierten
Detektoren voraus. Kombinierte Referenzen werden je Effekt nach LH-QA-08 gezählt.

Die Entscheidungstabelle zählt je Kanalmodus und Effekt bestätigte Positive und bestätigte Negative gegen
alle jeweiligen Sollfälle. Unsicherheit und technische Fehler bleiben im Nenner. Bei einem kombinierten
Beispiel mit Chorus und Delay sind beide Ziellabel positiv. Alle übrigen abwesenden Familien sind negativ.

#### LH-FA-23.a — Erweiterte Chorus-Parameter und Stereobreite

Die Anpassung vergleicht lineare Mischungen mit Wet-Koeffizient w und Dry-Koeffizient 1−w. Unterscheidbare
Verzögerungsspuren zählen einmal je Kopie, oberhalb von vier als Sammelklasse.

$$
M=\frac{L+R}{2}, \qquad S=\frac{L-R}{2}, \qquad
B=\frac{\mathrm{RMS}(S)}{\mathrm{RMS}(M)}
$$

Die Stereobreite $B$ vergleicht den Seitenanteil $S$ mit der Mitte $M$ der Kanäle $L$ und $R$.
Bei verschwindendem Mid bleibt sie unbestimmt, bei Mono entfällt sie. Die gemeinsame Trefferquote folgt LH-QA-09.

Für die Anpassung gilt w im Zielbereich 0,1 bis 0,5. Bei $w=0{,}25$ erhält die trockene Spur den Faktor 0,75.
Bei Stereo mit $L=R$ und positiver Energie ist die Breite exakt null. Unzureichende Trennbarkeit lässt die
Anzahl offen.

### Darstellung und Austausch

#### LH-FA-24.a — Visualisierung

Die Berichtsdarstellung projiziert Spektrum, Noten, Pegel, Status und Modulation auf dieselbe Zeitachse. Im
HTML-Profil berechnet eine lokale Simulation die Kurve aus Grundverzögerung plus Tiefe mal Sinus der
Modulationsphase. Ungültige Änderungen lassen die letzte gültige Kurve sichtbar und melden den
Parameterfehler. Für unbekannte Messwerte bleiben Lücken in der Grafik.

Die Basisauslieferung zeigt die Simulation in einer lokal bedienbaren grafischen Ansicht. Die Stellgrößen
sind Grundverzögerung, Tiefe und Rate. Die Simulation bearbeitet einen getrennten Parametersatz und
kennzeichnet ihre Kurve als simuliert. Die Verfügbarkeit der Simulation bleibt unabhängig vom gewählten
Berichtsformat.

#### LH-FA-25.a — Refrain-Erkennung

Die Dateianalyse vergleicht zeitlich entfernte Folgen von Harmonie- und Klangmerkmalen. Zusammenhängende
diagonale Bereiche der Selbstähnlichkeitsmatrix bilden Wiederholungsgruppen. Wiederkehr, Dauer und Kontrast
zum Umfeld bestimmen den Kandidatenrang. Leere Eingabe liefert keine Abschnitte. Die Bewertung verwendet die
Mittelpunktlabels aus LH-QA-09.

#### LH-FA-26.a — Audio-Dateiformate

Die Formaterkennung prüft Containerkennung und Codecprofil gegen die Unterstützungstabelle des Lastenhefts.
WAV, FLAC und MP3 werden mit der tatsächlichen Profilrate dekodiert. Bei MP3 zählt die dekodierte Zeit unter
Berücksichtigung ausgewiesener Verzögerung und Padding. RAW benötigt Sampletyp, Little-Endian-Layout, Rate
und Kanalzahl. Ein unvollständiges Interleaving am Dateiende ist ein Formatfehler.

Im Pflichtprofil akzeptiert der Import WAV mit vorzeichenbehaftetem PCM in 16, 24 oder 32 Bit bzw.
Float32, FLAC in 16 oder 24 Bit, MP3 nach MPEG-1/2 Layer III mit konstanter oder variabler Bitrate und
verschachteltes PCM RAW in den Breiten des WAV-Profils. Bei RAW ist die Bytefolge Little Endian. WAV und
RAW werden insbesondere bei 8, 16, 44,1, 48, 96 und 192 kHz geprüft. Eine gültige leere Datei erzeugt
keine Messwerte.

#### LH-FA-27.a — Einheitlicher Audio-Datenvertrag

##### PCM-Skalierung und Codegrenzen

$$
\begin{aligned}
x &= \frac{q}{2^{B-1}} \\
-2^{B-1} &\le q \le 2^{B-1}-1 \\
-1 &\le x \le 1-2^{1-B}
\end{aligned}
$$

Der Decoder normiert den vorzeichenbehafteten Integercode $q$ mit $B$ Bit zur Amplitude $x$ in FS.
Vor der Rundung auf Float32 bewahrt der Decoder für unveränderten Integerexport die signierten
Originalwerte mit Bittiefe, Kanal und absolutem Frameindex. Die Analyse erhält eine separate Float32-Sicht.
Der Exportauftrag besitzt die Originaldaten bis zum Abschluss oder Abbruch, auch nach Rückgabe des
Analyseblocks. Bei Streaming reicht die Aufbewahrung bis zur bestätigten Übernahme durch den Export.
Endliche Float32-Werte bleiben beim Einlesen einschließlich Spitzen außerhalb von [−1, +1] erhalten.
Der Eingang weist nicht endliche Werte vor der Übergabe an ein Modul zurück. Kanalgetrennte Puffer teilen
sich eine Frameposition. Ein Downmix ist eine explizite Operation mit ausgewiesener Kanalmatrix.

##### Zeitstempel und Eingabeposition

$$
\begin{aligned}
t(i) &= t_0 + \frac{i}{f} \\
p(j) &= (j-d)\frac{f}{g}
\end{aligned}
$$

Der Index $i$ zählt Eingabeframes ab Abschnittsbeginn $t_0$. Die Eingaberate $f$ und die interne Rate $g$
stehen in Hz. Der interne Frame $j$ enthält die Verzögerung $d$ in internen Frames.
Die Abbildung verwendet ganzzahlige Zähler und Nenner über Blockgrenzen hinweg.
Für bearbeitete Signale mit geänderter Dauer beschreibt eine Folge von Stützstellen die Zuordnung zwischen
Original- und Ausgabezeit. Bei reiner Synthese bildet der Renderbeginn den Ursprung.

Der Empfänger prüft 8–192 kHz sowie 128–8192 Frames als konfigurierte Blocklänge. Der letzte gültige
Teilblock darf kürzer sein. Mono und Stereo sind Pflicht, bis zu acht Kanäle folgen dem gelieferten
Mehrkanalprofil. Bei vier Frames mit 48 kHz entsprechen zwei Frames bei 24 kHz demselben Zeitintervall ohne
zusätzlichen Versatz.

Die Kanalreihenfolge bleibt einschließlich Phasenlage bei Stereo erhalten. Ein Block mit 1024 Frames bei 48
kHz dauert genau 1024/48000 s. Ein interner 16-kHz-Pfad erhält dafür abhängig von der Restphase 341 oder 342
Frames. Drei aufeinanderfolgende solche Blöcke ergeben zusammen 1024 interne Frames.

Bei einer expliziten Anforderung von Stereo ohne gültige Kanalzuordnung scheitert die Planung. Ein leerer
letzter Teilblock löst ausschließlich den Abschluss aus. Die Rundung der Zeitpositionen geschieht einmalig
an der externen Framegrenze.

#### LH-FA-28.a — Streaming-Ein- und -Ausgabe

Vor dem ersten PCM-Frame bindet stdin die konfigurierten RAW-Metadaten. Teilreads werden bis zum
vollständigen Frame zusammengeführt. EOF mit unvollständigem Frame meldet einen Fehler. Bei Lieferung der
Netzwerkadapter übertragen HTTP(S) Dateien und JSONL, WebSocket überträgt Metadaten vor den PCM-Blöcken.
Externe Verbindungen verwenden TLS und Authentisierung, externe WebSockets WSS. Ein Verbindungsfehler erhält
bereits abgeschlossene Ereignisse.

Für externe Verbindungen setzt die Freigabe den ausdrücklich gewählten Transport und Zugang voraus. Ein
Loopback-Profil darf TLS auslassen. Freigabe, Listenerzustand und Transportfehler sind getrennte
Diagnosefelder. Ein Formatwechsel behält die frühere Abschnittskennung für bereits ausgegebene Ergebnisse.

#### LH-FA-29.a — Analyse- und Berichtsformate

Die Rückleseprüfung aus SPEC-060 vergleicht die Formate über die fachlichen Schlüssel.

Die Serializer übernehmen denselben Ereignisschlüssel und dieselbe Schemaversion. JSONL beendet jeden
vollständigen Datensatz mit einem Zeilenumbruch. CSV maskiert Anführungszeichen durch Verdopplung und
umschließt Felder mit Komma, Zeilenumbruch oder Anführungszeichen. Ein Reimport verbindet Werte über
Schlüssel und Revision. Unbekannte inkompatible Versionen werden vor Auswertung abgewiesen.

Der verlustfreie Vergleich liest UTF-8-Daten anhand der Kennungen aus SPEC-003 und SPEC-027 zurück. Das
Prüfsignal enthält auch eine fehlende Größe, einen Messwert null und eine Hypothese mit zwei Alternativen.
Ein unbekanntes Pflichtfeld einer inkompatiblen Hauptversion stoppt den Import.

#### LH-FA-30.a — MIDI-Referenzeingabe und Testsignale

Ein Referenzprofil beschreibt synthetische Quellen durch Frequenz, Phase, Pegel, Dauer, Seed und
Effektparameter. Der Generator speichert Sollereignisse unabhängig von der Detektorausgabe. Beim optionalen
Referenzimport liefert eine leere gültige Ereignisspur eine leere Sollmenge. Fehlerhafte Zeitangaben beenden
den Import vor der optionalen Klangerzeugung.

#### LH-FA-31.a — Audio-Ausgabeformate

Der Export zählt gültige Frames je Kanal und schließt Container erst nach dem letzten Teilblock ab. WAV und
RAW übernehmen Float32 im unveränderten Pfad bitgenau. Für B-Bit-PCM wird mit $2^{B-1}$ skaliert und auf die
nächste darstellbare Stufe gerundet, bei gleichem Abstand zur geraden Zahl.

**Wahl des Exportpfads.** Ohne Dither bei gleicher Bittiefe, Rate und unveränderten Kanalwerten
schreibt der Export die Originalcodes aus LH-FA-27.a in der Bytefolge des Zielformats.
Eine reine Blockteilung ändert die Zuordnung nicht. Bearbeitung, Resampling oder Mischung entwerten
die Originalzuordnung der betroffenen Samples auch dann, wenn der Float32-Wert gleich erscheint.
Fehlen erforderliche Originalcodes, schlägt der angeforderte verlustfreie Export vor Freigabe fehl.
Für konvertierte Werte prüft der Export den gerundeten Code gegen $[-2^{B-1},2^{B-1}-1]$.
Eine Überschreitung wird gemeldet. FLAC erhält die gewählte
Integerbreite. Beim unveränderten PCM32-Export müssen 1 073 741 824 und 1 073 741 888 trotz identischer
Float32-Sicht getrennt erhalten bleiben. Dasselbe gilt für $-2^{31}$ und $2^{31}-1$ als Randwerte.
RAW trägt ein separates Formatprofil mit Rate, Kanälen, Sampletyp und Zeitursprung.

Im Integerprofil ist der kleinste Wert −1, der größte $1-2^{1-B}$. Das obere Ende wird vor der Rundung auf
Darstellbarkeit geprüft. Der Vergleich ohne Dither erlaubt bei nicht übersteuerten Werten höchstens eine
Quantisierungsstufe. Bei einem stummen Export mit null Frames bleiben Header und Metadaten lesbar.

### Synthese und Residualanalyse

#### LH-FA-32.a — Modulare Audiosynthese

Ein Renderprofil setzt die Phase jeder Sinuskomponente am Start und integriert danach die Momentanfrequenz
je Frame. Pegelkurven multiplizieren die Stimmen vor der Summe. Transienten starten an absoluten
Framepositionen. Rauschquellen haben eigene Zufallszustände je Stimme. Null Länge erzeugt null Frames,
Nullpegel bei positiver Länge exakt die bestellte Zahl stiller Frames. Ungültige Einheiten stoppen die
Planung.

##### Phase bei konstanter Frequenz

$$
\varphi[n]=\left(\varphi_0+2\pi\frac{fn}{f_s}\right)\bmod 2\pi
$$

$\varphi_0$ ist die Startphase in Radiant, $f$ die Frequenz und $f_s$ die Samplefrequenz in Hz. Das
Kontrollprofil trennt Frequenz-, Pegel- und zirkulären Phasenfehler je Kanal. Die Blockprobe übernimmt den
Generatorzustand auch bei Restblöcken und prüft die maximale Sampledifferenz nach LH-QA-14.

Die Startphase folgt dem Profil. Die Interpolation von Harmonischen folgt dem
Phasenzuwachs der Grundkomponente, multipliziert mit der jeweiligen Teiltonordnung. Für additive Summen
wird die Kanalposition je Komponente vor dem Mischen festgelegt.

#### LH-FA-33.a — Parametrische Signalrekonstruktion

Der Modellierer verbindet harmonische Spuren, Hüllkurven und Transienten mit Quellkennung und halboffenem
Intervall. Pro deterministischem Anteil speichert er Anfangsphase, Frequenz- und Amplitudenstützstellen.
Stochastische Anteile tragen Bandenergien, Hüllkurve und ggf. Seed. Unbekannte Realisierungen werden
statistisch gemäß LH-QA-15 bewertet. Die Restenergie bleibt je Kanal zugänglich.

#### LH-FA-34.a — Phasenkohärente Signalrekonstruktion

Für eine zeitvariable Frequenz $f(t)$ in Hz gilt am Frame $n$ mit Rate $f_s$

$$
\varphi[n]=\varphi_0+2\pi\int_0^{n/f_s} f(t)\,\mathrm{d}t.
$$

Der Folgeblock übernimmt den Endzustand einschließlich kanalweiser Laufzeit und Interpolationsphase. Vor
einer Subtraktion prüft der Renderer die gemeinsame Zeitbasis. Bei unbekanntem Versatz stoppt die
Subtraktion. Der Phasenvergleich erfolgt zirkulär ohne nachträgliche Ausrichtung gemäß LH-QA-14.

#### LH-FA-35.a — Signal- und Residualbildung

Nach Prüfung von Rate, Framezahl, Zeitursprung und Kanalbelegung wird das gesamte akzeptierte Modell h
gegen das unveränderte Original x gerendert. Pro Kanal und Frame gilt r = x − h. Jede Revision berechnet
r erneut aus x. Der Summenvergleich h + r gegen x erfolgt vor der Ausgabequantisierung gemäß LH-QA-16.
Bei selektiver Bearbeitung bleiben Original, geschätzter Anteil und bearbeitete Spur getrennt adressierbar.

Für $x=0{,}75$ und $h=-0{,}5$ bleibt das positive Residuum 1,25 vor der Quantisierung erhalten. Eine Begrenzung auf
eins würde die Summenprüfung verletzen. Stille mit $h=0$ ergibt ein stilles Residuum bei unveränderter Länge.

#### LH-FA-36.a — Iterative Residualanalyse

Die erste Revision enthält die akzeptierte Ausgangsschätzung. Jeder Durchlauf sucht im Original oder
aktuellen Residuum nach weiteren Komponenten und rendert das gesamte vorgeschlagene Modell separat. Nur eine
zulässige Verbesserung ersetzt Modell und Residuum gemeinsam. Bleibt ein Kandidat aus, endet die Suche mit
dem gültigen Stand. Der Vergleich mit der Einzelanalyse nutzt dieselben Zweitonfälle nach LH-QA-17.

#### LH-FA-37.a — Adaptive Parameteroptimierung

Ein Schritt variiert freie Frequenz-, Phasen-, Pegel- und Effektparameter innerhalb der Profilgrenzen.
Phasen werden zirkulär verglichen. Ein kleineres E bestimmt im reinen Fehlermodus die bevorzugte Revision.
Gleichwertige Parametersätze bleiben als Alternativen erhalten. Ein nicht endlicher Score verwirft den
Schritt einschließlich aller zugehörigen Zustandsänderungen.

#### LH-FA-38.a — Konvergenz- und Abbruchkontrolle

Der Optimierer prüft vor jeder Bewertung Schritt- und Ressourcenbudget und überwacht während des Renderns
Zeitlimit und Abbruchsignal. Bei positivem Vorfehler zählt die Differenz zum neuen Fehler geteilt durch den
Vorfehler als relative Verbesserung. Nullfehler beendet die reine Fehlersuche. Das reguläre Modellprofil
bewertet zusätzlich die aktiven Strafen. Der Abbruch liefert Grund, Zähler und besten gültigen Stand gemäß
LH-QA-18.

Im klassischen Profil begrenzen 4096 Modellkomponenten pro Abschnitt, 120 s je Auftrag, 1 GiB Summen-RSS und
4 GiB temporäre Dateien den Lauf. Nach Nutzerabbruch oder Zeitlimit endet die Ausführung innerhalb von zwei
Sekunden. Der letzte gültige Stand trägt bei vorzeitigem Ende den Status unvollständig.

Das Standardschrittbudget gilt pro Analyseabschnitt, in der Hypothesensuche je Kandidat und Abschnitt. Der
übergeordnete Zähler umfasst Vorwärtsbewertungen und Sensitivitätsproben aller Teilverfahren. Der Optimierer
berichtet die Zahl erfolgloser Schritte und trennt Budgetabbruch von Konvergenz. Eine reine
Fehlerverbesserung von 1 auf 0,9995 zählt als erfolglos.

### Bearbeitung und Modelltransport

#### LH-FA-39.a — Rekonstruktion von Audioeffekten

Das Vorwärtsprofil bindet für Chorus, Flanger und Vibrato die Verzögerungskurven, für Phaser die
Allpass-Stufen, für Tremolo die Gainkurve und für Delay und Reverb die verzögerten Anteile samt Tail.
Distortion verwendet die profilierte Kennlinie. Ein neutraler Effekt reicht die ausgerichtete Eingabe durch.
Die Differenz zur trockenen Spur ist bei nichtadditiven Effekten eine Modelldifferenz. Fehlende
Pflichtparameter verhindern das Rendern.

Die unabhängige Referenzprüfung trennt die acht Familien je nach Kanalmodus und Modellprofil und vergleicht
auch die Energie des Nachlaufs. Kompressor und EQ verwenden den zusätzlichen Vorwärtsvertrag LH-QA-22. Die
selektive Änderung übernimmt nur das explizit neu gewählte Modell.

#### LH-FA-40.a — Selektive Entfernung von Signalkomponenten

Die Auswahl adressiert Komponenten über Modellkennungen. Für Zielschätzung z und Restfaktor a in [0,1]
gilt

$$
z_{\mathrm{entfernt}}=(1-a)z, \qquad y=x-(1-a)z.
$$

Bei $a=1$ bleibt die Referenz erhalten. Eine
unbekannte Kennung oder ein ungültiger Faktor beendet die Bearbeitung vor Ausgabe. Eine ungesicherte
Zuordnung bleibt standardmäßig unbearbeitet.

Die Prüfung nutzt für eine vollständige Entfernung den geschätzten Rest y. Gegen den bekannten
Nichtzielanteil n wird dieselbe Fehlerenergie getrennt auf die Energie des Ziels und die Energie des
Nichtziels bezogen. Nur wenn beide Quotienten im selben Fall die Grenzen aus LH-QA-20 erreichen, zählt der
Fall als Erfolg.

#### LH-FA-41.a — Entfernung und Veränderung von Audioeffekten

Die Blindbearbeitung schätzt Quelle und Effektkette und rendert die Kette mit abgeschwächter oder neu
parametrisierter Zielstufe erneut. Eine gelieferte trockene Referenz kennzeichnet den Referenzmodus. Bei
irreversibler Sättigung bleibt der Verlust markiert. Schutzfälle bleiben standardmäßig unberührt.

Die Auswertung vergleicht die bearbeitete Spur y mit der trockenen Spur s anhand der Differenzenergie des
Eingangs x. Bei $x=s$ entfällt der Quotient und der Fall zählt separat außerhalb der Mindestzahl. Die absolute
bzw. normierte Rekonstruktionsgüte wird weiterhin berichtet. Die Fälle außerhalb der Quote sind vorab
ausgewiesen.

#### LH-FA-42.a — Export parametrischer Signalmodelle

Der JSON-Export schreibt das versionierte Komponentenverzeichnis mit Typversion, Zeitintervall, Einheiten,
Parametern, Kanalzuordnung, Unsicherheit und Abhängigkeiten. Die Renderreihenfolge referenziert eindeutige
Kennungen. Das Manifest enthält Rate, Länge und Seed je Zufallsquelle. Ein optionaler Residualverweis führt
eigenes Format und Prüfsumme. Fehlende Pflichtressourcen verhindern die Freigabe des Exports.

#### LH-FA-43.a — Resynthese gespeicherter Signalmodelle

Der Import löst lokale Ressourcen auf und validiert Version, Abhängigkeiten und Parameter vor der
Speicherreservierung für den Renderlauf. Klassische Modelle lassen sich aus den gespeicherten Komponenten
ohne Ausgangsaufnahme wiedergeben. Ein optionales Residuum wird nur auf Anforderung und bei identischer
Zeit- und Kanalbelegung addiert. Fehlt es, bleibt die Modellspur mit Hinweis verfügbar. Der Roundtrip folgt
LH-QA-21.

### Hypothesen und Optimierung

#### LH-FA-44.a — Konfigurierbare Signal- und Modellannahmen

Das Annahmenprofil trennt feste Werte, zulässige Mengen und gewichtete Präferenzen je Quelle und
Kettenposition. Jede Grenze wird zunächst in die Profileinheit umgerechnet. Leere Schnittmengen melden die
kollidierenden Felder. Für Kompressor und parametrischen EQ gelten die Profile aus LH-QA-22. Fehlende weiche
Präferenzen tragen null zur Strafe bei.

Die Kompressorstufe führt Threshold, Ratio, Attack und Release. Eine EQ-Stufe bindet je Peak Frequenz, Gain
und Q. Für die getrennte Vorwärtsprüfung fixiert das Profil Detektor, Kennlinie, Anfangszustand und
Filterdefinition. Statische EQ-Profile und dynamische Kompressorprofile bleiben im gesamten Vergleich
unverändert.

Das Quellprofil unterscheidet harmonische und inharmonische Teiltöne, Phasenfortsetzung, Tonhöhenkurve,
Pegelhülle, Obertonspektrum, Transienten und Rauschen. Eine Obergrenze für die Quellzahl ist eine harte
Vorgabe. Ein Sparsitätsprofil verwendet den Anteil belegter Zeit-Frequenz-Zellen relativ zum vorab
festgelegten Auswerteraster als weichen Term. Leere Intervalle tragen keinen Evidenzwert.

Die Prüfung unterscheidet vier Arten von Evidenz im Profil. Ein Bezug auf die Quelle kann festgelegt,
beobachtet, geschätzt oder unbestimmt sein. Bei unterschiedlichen Einheiten kontrolliert das Profil die
physikalische Bezugsgröße. Eine Pegelgrenze in dB ohne zugehörigen Bezug ist im linearen Quellprofil
ungültig.

#### LH-FA-45.a — Automatische Hypothesengenerierung

Der Generator beginnt bei offenem Profil mit Dry und erzeugt geordnete Folgen nach Länge, einschließlich
zulässiger Wiederholungen. Befunde priorisieren die Expansion. Kanonische Schlüssel enthalten Quelle,
Reihenfolge und Parameterbindungen. Kleine Räume gemäß LH-QA-23 werden vollständig aufgezählt, größere
weisen die untersuchte Teilmenge aus. Ein leerer zulässiger Raum liefert einen Konfigurationsfehler.

#### LH-FA-46.a — Bewertung konkurrierender Signalmodelle

Die Bewertung fixiert Anpassungs- und Validierungsintervalle vor dem Fit. Auf dem Validierungsintervall
bleiben Effektwahl und Effektparameter eingefroren. Eine erlaubte erneute Quellschätzung folgt demselben
Profil für alle Kandidaten. Der Bericht enthält Teilwerte, Gesamtwert, Rang und Revisionsstand. Reine
Anpassungen tragen die Kennzeichnung In-Sample. Ungültige Scores erhalten keinen Rang.

#### LH-FA-47.a — Regularisierte inverse Signalrekonstruktion

Eine Hypothese verbindet Quelle s, geordnete Effektkette F und Annahmenprofil. Der Renderer erzeugt $h=F(s)$.
Die Bewertung verwirft Verletzungen harter Grenzen vor der Rangbildung.

##### Normierter Rekonstruktionsfehler

$$
E=\frac{\sum_{c,n}(x_c[n]-h_c[n])^2}{\sum_{c,n}x_c[n]^2}
$$

Original $x$ und Modell $h$ verwenden dieselben Kanäle $c$ und Framepositionen $n$.
Bei Stille greift die RMS-Regel aus LH-QA-15.

##### Regularisierte Zielfunktion

$$
J = E + \lambda_R R + \lambda_C C + \lambda_P P
$$

Die Profilgewichte $\lambda_R$, $\lambda_C$ und $\lambda_P$ skalieren die Strafen für
Quellenplausibilität $R$, Komplexität $C$ und weiche Vorgaben $P$. Die reine Fehleroptimierung bewertet $E$ separat.

Die Suche erzeugt zulässige Strukturen, rendert und bewertet Kandidaten, verfeinert freie Parameter und
speichert die beste gültige Revision. Alle Kandidaten teilen ein Auftragsbudget einschließlich Sensitivitätsproben.
Vergleichbare Ergebnisse tragen denselben Ausschnitt, dieselbe Normierung und dieselben Gewichte.
**Rangbildung.** Innerhalb einer vergleichbaren Menge sortiert die Suche gültige endliche Kosten J
aufsteigend. Die kleinste verbleibende Zahl A eröffnet eine Gruppe. Jeder weitere Wert J gehört genau dann
dazu, wenn die folgende Bedingung erfüllt ist.

$$
|J-A| \leq \max\!\left(10^{-6},\,0{,}01\max(|J|,|A|)\right)
$$

Beim ersten Überschreiten beginnt die nächste Gruppe.
Der Anker bleibt bis zum Gruppenwechsel fest. Innerhalb der Gruppe gilt die aufsteigende kanonische
Kennung in byteweiser UTF-8-Reihenfolge. Die beste numerische Revision bleibt der Kostenminimumspunkt.
Paarweise Gleichwertigkeit nach LH-QA-26 bleibt auch über Gruppengrenzen als Evidenz erhalten.
Aus der Reihenfolge folgt keine eindeutige physische Identifikation.

Für Z = 0,01000, Y = 0,01009 und X = 0,01018 entstehen die Gruppen {Z,Y} und {X}.
Jede Eingabereihenfolge ergibt Y, Z, X. Z bleibt das Minimum. Y und X bleiben paarweise gleichwertig.
Für Blindfälle steht die trockene Sollspur ausschließlich der unabhängigen Auswertung zur Verfügung.

Das Profil gibt für R und P pro weicher Annahme eine dimensionslose Abweichung an. Im quadratischen Profil
ist der Beitrag das Quadrat der Differenz zum Präferenzwert geteilt durch das Quadrat der positiven
Bezugsskala. Ohne weiche Annahmen entfallen diese Beiträge. Die Score-Prüfung rechnet die protokollierten
Terme unabhängig nach.

Im Standardprofil ist R das Mittel der aktiven Quellenstrafen und P das Mittel der aktiven weichen
Parameterstrafen. Ein leeres Strafenprofil ergibt null. Bei $E=0{,}01$, $R=P=0$ und zwei aktiven Stufen, einer
aktiven Quelle und einem freien Parameter ergeben sich $C=2{,}2$ und $J=0{,}0122$. Die erneute Berechnung verwendet
die gespeicherten Zähler statt aus dem Rang abgeleiteter Größen.

#### LH-FA-48.a — Erkennung der Effektkettenreihenfolge

Die Kettenkennung enthält die geordnete Folge vom trockenen Eingang bis zum beobachteten Ausgang.
Wiederholte Familien erhalten Positionsindizes. Die Auswertung zählt höchstens fünf konkret bewertete Ketten
und prüft Länge sowie Reihenfolge nach LH-QA-25. Vertauschbare Stufen bleiben als äquivalent markiert.
Untersuchte und ausgelassene Strukturen sind getrennt ausgewiesen.

#### LH-FA-49.a — Gemeinsame Optimierung von Quelle und Effektkette

Die Suche variiert zunächst freie Quellparameter, danach die Effektparameter und bewertet Strukturänderungen
jeweils gegen dasselbe x. Ein gemeinsamer Gain kann identifizierbar bleiben, während die Einzelverstärkungen
unbestimmt sind. Die Revision protokolliert E und J getrennt und prüft die Annahmeregel aus LH-QA-28 vor
Übernahme des gesamten Zustands.

#### LH-FA-50.a — Modellbasierte Rekonstruktion verlorener Signalanteile

Eine Maske trennt beobachtete und verlorene Frames. Bei Clipping schätzt das harmonische Modell die
Fortsetzung anhand unverzerrter Bereiche, bei kurzen Lücken anhand angrenzender Verläufe. Im lokalen
Reparaturmodus bleiben die übrigen Samples erhalten. Der Vergleich erfolgt innerhalb der Maske gegen die
jeweilige Basislinie aus LH-QA-29. Fehlende Evidenz erlaubt nur explizit gewählte und markierte Hypothesen.

#### LH-FA-51.a — Adaptive Auswahl und Verfeinerung von Hypothesen

Die Suche führt eine gemäß LH-FA-47.a nach Ankergruppen und Kennung sortierte Liste gültiger Revisionen. Neue Evidenz
erzeugt eine Kindrevision mit Herkunft, Annahmen und Entscheidungsgrund. Jede Neubewertung belastet dasselbe
Budget. Auf Anfrage erscheinen der beste gültige Stand und bis zu vier Alternativen. Bei Erschöpfung bleibt
die zuletzt abgeschlossene Bewertung mit Teilstatus verfügbar.

Suchschritte erhalten vor dem parallelen Rendern fortlaufende Budgetplätze. Die Zusammenführung folgt dieser
logischen Reihenfolge. Der Rang ergibt sich aus dem besten gültigen Stand jedes Kandidaten. Auch bei einer
schlechteren letzten Probe bleibt die beste frühere Revision abrufbar.

#### LH-FA-52.a — Bewertung der Modellkomplexität

Die Standardstrafe C zählt aktive Stufen plus 0,1 je freiem kontinuierlichem Parameter und 0,1 je aktiver
Quellkomponente. Ein gemeinsam gebundener Freiheitsgrad zählt einmal, feste Werte zählen als fixiert. Der
Bericht enthält die drei Zähler vor der Gewichtung. Bei $\lambda_C=0$ entfällt der Beitrag.

Im gemeinsamen Vergleich bei sonst identischen Werten erhöht ein zusätzlicher freier Parameter C um 0,1. Ein
zusätzliches aktives Effektmodul mit ausschließlich fixierten Parametern erhöht C um eins. Der Vergleich
nutzt auch bei unterschiedlicher Kandidatenzahl dieselbe Normierung je Profil.

Die Kandidatenprüfung unterscheidet den Rohwert C und den Beitrag $\lambda_C C$. Bei zwei Stufen, einer aktiven
Quellkomponente und einem freien Parameter beträgt $C=2{,}2$. Der Score enthält davon standardmäßig 0,0022.
Ein nachträglich fixierter Parameter ist im Vergleichsprotokoll sichtbar.

#### LH-FA-53.a — Unsicherheits- und Sensitivitätsanalyse

Der Sensitivitätslauf verschiebt jeden freien Parameter um ±1 % seiner endlichen Bereichsbreite und begrenzt
auf zulässige Werte. An der Grenze bleibt die gültige Richtung. Freie unbeschränkte Parameter nutzen den
dokumentierten Profilschritt. Jede Probe hält die übrigen Parameter fest und berichtet $\Delta J$. Fixierte Werte
erhalten keinen künstlichen Messpunkt. Gleichwertigkeit richtet sich nach LH-QA-26.

#### LH-FA-54.a — Export und Wiederverwendung von Modellannahmen

Beim Profilimport werden Annahmen, Kettenstruktur, Gewichtung, Grenzen, Seeds und Bewertungsprotokoll über
versionierte JSON-Felder zugeordnet. Lokale Referenzen benötigen eine passende Prüfsumme. Für eine andere
Aufnahme werden importierte Beobachtungen von den wirksamen Annahmen getrennt. Wiederholung mit gleicher
Eingabe vergleicht Ränge und Teilwerte nach LH-QA-30.

#### LH-FA-55.a — Manuelle Vorgabe und Einschränkung von Hypothesen

Bibliothek, CLI und YAML bilden Ein- und Ausschlüsse auf denselben Satz harter Bedingungen ab. Nach
Auflösung der Konfigurationspriorität prüft der Planer feste Werte gegen verbleibende Intervalle und
erlaubte Strukturen. Ein vollständig vorgegebener Kandidat erhält eine Gütebewertung mit Herkunft Nutzer.
Ein Konflikt stoppt vor dem ersten Suchschritt.

Für jede Vorgabe speichert der Lauf Parameterpfad, Einheit, wirksamen Wert, Herkunft und Bindungsart. Eine
ausgeschlossene Familie bleibt bei Rangbildung, Sensitivitätsprobe und Verfeinerung ausgeschlossen. Ein
weicher Wunsch darf unter Angabe der Scoreänderung abweichen. Bei festem Delay wird nur der freie Teil der
Kette geschätzt.

### Klangquellen und Modulation

#### LH-FA-56.a — Virtuell-analoge Synthese

Das Referenzpatch verbindet Oszillator und Rauschen über einen spannungsgesteuerten Filter mit einem
hüllkurvengesteuerten Verstärker. Pulsweitenmodulation verändert die Schaltposition, Sync setzt die
Folgephase zum Masterereignis zurück. Ringmodulation multipliziert bipolare Signale. Mit deaktivierten
Abweichungen folgt derselbe Ereignisstrom dem idealisierten Profil. Rückkopplung durchläuft die
Graphprüfung.

#### LH-FA-57.a — Digitale Synthese

Digitale Quellen besitzen eigene Phasen-, Speicher- und Ressourcenprofile. Der Planer verbindet sie über
Ports für Audio, Tonhöhe und Steuerung. Eine einzelne digitale Quelle kann direkt auf den Ausgang rendern.
Beim Kombinieren bleiben Ereignispositionen und Pegel je Quelle nachvollziehbar. Unbekannte Algorithmen
werden mit Modulkennung abgewiesen.

#### LH-FA-58.a — Modulare Oszillatoren

Ein Phasenakkumulator läuft modulo einer Periode. Sinus, Dreieck, Sägezahn und Puls verwenden dieselbe
normierte Phasenposition. Die Pulsweite legt die zweite Flanke fest. Für Weiß-, Rosa- und Braunrauschen
nutzt der Renderer einen Seed und getrennte spektrale Formung mit ausgewiesener Bandgrenze. Ungültige
Frequenzen, Pulsweiten und nicht endliche Zustände werden vor Start abgelehnt.

Der Referenzzustand für Seed und Phase gehört zur jeweiligen Modulinstanz. Samplegenauer Sync richtet den
Reset auf die auslösende Flanke aus. Eine als niederfrequente Steuerung verbundene Quelle gelangt
ausschließlich über eine explizite Verbindung auf einen Audioport. Die Ausgabe trennt regulären Betrieb und
Aliasbegrenzung.

##### Phasenfortschritt und Reset

Das digitale Referenzprofil verwendet die Phase in Perioden. Der Renderer verarbeitet zuerst die Ereignisse
des Frames, liest dann den Wellenformwert und schreibt zuletzt die Phase für den nächsten Frame fort.
Ein Reset setzt die konfigurierte Startphase vor dem Lesen. Ohne Reset gilt die gespeicherte Phase.

$$
\begin{aligned}
y[n] &= A[n]\sin(2\pi p[n]) \\
p[n+1] &= \left(p[n]+\frac{f[n]}{f_s}\right)\bmod 1
\end{aligned}
$$

$p[n]$ liegt in $[0,1)$, $A[n]$ ist die lineare Amplitude, $f[n]$ und $f_s$ stehen in Hz.
Ein Frequenzwechsel verändert den nächsten Phasenschritt. Eine zweite Stimme besitzt ihren eigenen Zustand.
Bei gleichzeitigem Sync und explizitem Reset auf denselben Zielwert erfolgt genau ein Neustart der Phase.

**Sinusprobe.** Bei 48 kHz, 1000 Hz, Amplitude eins und Startphase null dauert eine Periode 48 Frames.
Ein Reset auf null an Frame 18 unterbricht die erste Periode. Die beiden Spalten verwenden dieselbe Zeitachse.

| Frame | Sinus ohne Reset | Sinus mit Reset bei 18 |
|---:|---:|---:|
| 0 | 0 | 0 |
| 12 | 1 | 1 |
| 18 | $\sqrt{2}/2$ | 0 |
| 30 | $-\sqrt{2}/2$ | 1 |
| 42 | $-\sqrt{2}/2$ | 0 |
| 48 | 0 | $-\sqrt{2}/2$ |

Ein zweiter Lauf teilt den Block unmittelbar vor Frame 18. Die Folge muss gemäß LH-FA-153.a mit dem
durchgehenden Lauf übereinstimmen. Eine Sync-Flanke auf Frame 18 mit identischem Resetwert liefert
denselben Verlauf wie die explizite Rücksetzung. Die Vergleichsprobe nutzt den Sinus ohne zusätzliche Drift.

**Pulsprobe.** Der ideale Schaltzustand ist für $0\le p<w$ positiv und ab $p=w$ negativ.
Bei 480 Hz und 48 kHz umfasst eine Periode genau 100 Frames. Für $w=0{,}1$ sind die Frames 0 bis 9 positiv,
für $w=0{,}9$ die Frames 0 bis 89. Die Prüfung misst die Pulsweite des bandbegrenzten Ausgangs nach LH-QA-31.
Für die Spektralprüfung gilt zusätzlich LH-FA-71.a. Der interne Schaltzustand dient der Flankenprüfung.

#### LH-FA-59.a — AM, FM, PM und Ringmodulation

##### Amplituden-, Ring-, Frequenz- und Phasenmodulation

$$
\begin{aligned}
y_{\mathrm{AM}} &= (1+D m)\,x, & y_{\mathrm{Ring}} &= m\,x \\
f_{\mathrm{FM}} &= f + \Delta f\,m, & \varphi_{\mathrm{PM}} &= \varphi + I m
\end{aligned}
$$

Der normierte Modulator $m$ verändert den Träger $x$ mit Tiefe $D$. FM integriert die Frequenz mit Hub
$\Delta f$ in Hz. PM nutzt den Index $I$ in Radiant. Kaskaden verwenden den berechneten
Operatorausgang als Folgemodulator. Bei Modulationsfrequenz null entfällt die Division für den FM-Index. Die
Referenz vergleicht Seitenbänder und Zeitverlauf gemäß LH-QA-32.

#### LH-FA-60.a — Additive und subtraktive Synthese

Eine Stimme summiert mindestens 32 unabhängig einstellbare Teiltöne in stabiler Reihenfolge. Das
Referenzprofil blendet oberhalb des nutzbaren Bands liegende Komponenten aus und kennzeichnet die
Begrenzung. Eine leere Summe ist null. Der subtraktive Weg hält Filter- und Verstärkerzustand getrennt. Bei
Überschreitung der Kapazität erfolgt eine Meldung vor jeder Begrenzung.

##### Teiltonplan und Abgleich der Stimmen

Das additive Referenzprofil bindet für jede Komponente $j$ eine stabile Kennung, das Frequenzverhältnis
$r_j$, die Startphase in Perioden, den Pegel $A_j$ und das Panninggewicht $w_{j,c}$ je Kanal $c$.
Die Grundfrequenz $f_0[n]$ folgt dem Ereignisraster. Die Phasenposition jeder aktiven Komponente ist getrennt.
Ein fester Centversatz $d_j$ multipliziert ihr Verhältnis. Der additive Signalwert vor dem Filter lautet

$$
\begin{aligned}
f_j[n] &= f_0[n] r_j 2^{d_j/1200} \\
x_c[n] &= \sum_j w_{j,c} A_j[n]\sin(2\pi p_j[n]).
\end{aligned}
$$

Die Phase folgt LH-FA-58.a mit der jeweiligen Teiltonfrequenz. Ein stumm geschalteter laufender Teilton
führt die Phase weiter. Das Entfernen und erneute Anlegen einer Komponente startet eine neue Instanz.
Das Profil meldet für unterdrückte Teiltöne ihre Kennung, Sollfrequenz und aktive Bandgrenze.

**Summenprobe.** Eine Stimme bei 48 kHz hat Grundfrequenz 1000 Hz, Verhältnisse eins und zwei,
Startphasen null, Amplituden 0,5 und 0,25, Kanalgewichte eins sowie Centversatz null.
Bei Frame 6 ist die Summe $\sqrt{2}/4+1/4$, also rund 0,60355339. Bei Frame 12 beträgt sie 0,5.
Der Kontrolllauf mit nur dem zweiten Teilton ergibt bei Frame 6 genau 0,25 und bei Frame 12 null.
Der Vergleich erfolgt vor der subtraktiven Stufe. Die nachgeschaltete Prüfung verwendet denselben Block
als Eingang des separat initialisierten Filters aus LH-FA-64.a.

#### LH-FA-61.a — Wavetable-Synthese

Die Tabellenbank prüft 1–64 gleich lange Monotabellen mit je 256–4096 endlichen Werten. Die normierte Phase
adressiert benachbarte Samples zyklisch, die Tabellenposition interpoliert linear zwischen zwei Tabellen. An
der letzten Position gilt ausschließlich die letzte Tabelle. Bei einer einzigen Tabelle entfällt die zweite
Interpolation. Ungleiche Längen verhindern die Aktivierung.

##### Wavetable-Adresse und Tabellenübergang

Für die zyklische Phase $p$ in Perioden verwendet die Referenz eine Tabelle mit $L$ Einträgen ohne
zusätzlichen Abschlusswert. Die kontinuierliche Position $u$ der Tabellenwahl liegt bei $K$ Tabellen
zwischen null und $K-1$. Die Planung bindet die Samplefolge jeder Tabelle vor der ersten Modulation.
Bei laufender Automation gilt der Wert am aktuellen Frame vor dem Phasenfortschritt aus LH-FA-58.a.

$$
\begin{aligned}
q &= L(p-\lfloor p\rfloor), & j &=\lfloor q\rfloor, & a &= q-j \\
i &= \lfloor u\rfloor, & i' &=\min(i+1,K-1), & b &=u-i \\
v_i &= (1-a)T_i[j]+aT_i[(j+1)\bmod L] \\
y &= (1-b)v_i+bv_{i'}
\end{aligned}
$$

Beide Tabellen verwenden für $v_i$ und $v_{i'}$ dieselbe Phase. Nur die Sampleadresse läuft zyklisch.
Bei der Tabellenwahl endet der Weg an der letzten Tabelle. Der Renderer prüft die Adressen vor dem Zugriff.
Jeder Kanal verarbeitet die vom Patch deklarierte Zuordnung der Monotabellen.

**Randprobe.** Zwei Tabellen der Länge 256 enthalten an Index 255 und 0 die Paare (−1, 1) und (0,5, 0).
Bei Phase 255,5/256 liefert die erste Tabelle null und die zweite 0,25. Bei Tabellenposition 0,25
beträgt das Ergebnis 0,0625. Bei Position eins liefert der Pfad exakt 0,25. Ein Phasenwechsel auf eins
führt zurück zu Index null. Die Probe vergleicht den Tabellenleser vor der nachgeschalteten Bandbegrenzung.

#### LH-FA-62.a — Sample-basierte und granulare Synthese

Ein gebrochener Lesezeiger berücksichtigt Tonverhältnis und Quellrate. Loopintervalle sind halboffen und
werden vor dem ersten Zugriff geprüft. Außerhalb eines einmalig gespielten Samples endet die Quelle. Bei
Granularbetrieb bestimmt der Seed die Variation je Korn. Start, Fenster, Dauer und Pitch werden je Korn
fixiert.

Das Referenzprofil akzeptiert 5 bis 200 ms und 1 bis 50 Körner/s je Stimme einschließlich der Grenzen.
##### Start und exklusives Ende eines Korns

$$
\begin{aligned}
s_j &= t + R\!\left(\frac{j f_s}{r}\right) \\
e_j &= t + R\!\left(\frac{j f_s}{r}+\frac{D_{\mathrm{ms}} f_s}{1000}\right)
\end{aligned}
$$

Der Index $j$ beginnt bei null. $t$ ist der Triggerframe, $r$ die Dichte in Körnern pro Sekunde,
$f_s$ die Rate in Hz und $D_{\mathrm{ms}}$ die Dauer in Millisekunden. Die Rundung $R$ folgt LH-FA-95.a.
Ein Block enthält genau die Starts in seinem halboffenen Intervall. Laufende Körner behalten ihre
Fensterposition. Der Zufallsstrom ist je Stimme und fortlaufendem Kornindex adressiert.
Bei Dichtewechsel integriert die Stimme die Dichte in Körnern pro Sekunde über die vergangene Zeit.
Jeder nächste ganzzahlige Phasendurchgang löst genau einen Start aus. Die Restphase bleibt erhalten.

Bei 44 100 Hz und 48 Körnern/s liegen die ersten Starts relativ zum Trigger bei 0, 919, 1838 und 2756.
Der Start mit Index 48 liegt bei 44 100. Das erste Korn mit 5 ms endet exklusiv bei 221.
Bei 200 ms und 50 Körnern/s sind ohne Zeitvariation im eingeschwungenen Zustand zehn Körner aktiv.
Der Plan reserviert Speicher für Sampledaten und Überlappungen gemeinsam.

#### LH-FA-63.a — Physical Modeling, Waveguide- und Modalsynthese

Saite und Luftsäule verwenden verzögerte hin- und rücklaufende Wellen mit profilierten Reflexionsvorzeichen
und Dämpfung. Die effektive Umlaufphase enthält die Filterlaufzeit. Das Modalmodell summiert angeregte
gedämpfte Resonatoren. Nullzustand ohne Anregung bleibt still. Ungültige Laufzeiten und instabile Kopplungen
scheitern vor Aktivierung. Resonanzen und Abklingzeit werden nach LH-QA-35 getrennt gemessen.

#### LH-FA-64.a — Modulare Filter und Resonatoren

Das Filterprofil unterscheidet linearen Betrieb, Sättigung und Selbstoszillation. Tiefpass, Hochpass,
Bandpass, Notch und Allpass besitzen typbezogene Referenzpunkte. Eine Resonatorbank summiert einzeln
gewichtete Zweige. Das Zustandsmodell speichert Historien je Stimme und Kanal. Ungültige Güte und
unzulässige Grenzfrequenzen werden vor der Koeffizientenbildung erkannt.

#### LH-FA-65.a — Hüllkurven und Modulationsgeneratoren

Eine Hüllkurve verwaltet Segment, Startpegel, Zielframe und Zielpegel. Nullzeit erreicht den Zielwert am
Triggerframe. Retrigger startet im Referenzprofil am aktuellen Pegel, Note-off öffnet die Freigabephase. Der
LFO integriert seine Phase kontinuierlich. Step-Sequencer und Sample-and-Hold ändern ihren Wert am
vereinbarten Rasterpunkt. Eine reine Nullzeit-Schleife ist unzulässig.

##### ADSR-Segmentverlauf und Freigabe

Im linearen Referenzprofil bezeichnet jede Zeit die Dauer bis zum Erreichen des Zielpegels.
Für Attack, Decay und Release gelten jeweils 0 bis 10 Sekunden einschließlich. Der Sustain-Pegel liegt
zwischen null und eins. Die Planung lehnt negative Zeiten, nicht endliche Werte und Bereichsverletzungen
gemäß SPEC-011 vor der Aktivierung ab. Ein fehlerhaftes Ersatzprofil lässt die aktive Hüllkurve weiterlaufen.

Die Ausführung ermittelt am Ereignisframe $n_0$ zunächst den Wert des bisherigen Verlaufs an dieser Position.
Dieser Wert $a$ ist der Anfangspegel des neuen Segments. Der Zielpegel ist $b$. Aus Zeit $T$ in Sekunden und
Abtastrate $f_s$ in Hz folgt die Dauer $D$ in Frames mit der Rundung aus LH-FA-95.a.

$$
\begin{aligned}
D &= R(T f_s) \\
g[n_0+j] &=
\begin{cases}
b & D=0,\ j=0 \\
a+(b-a)\dfrac{j}{D} & D>0,\ 0\le j\le D
\end{cases}
\end{aligned}
$$

Der Zielframe gehört zugleich zum Beginn des nächsten Segments. Die Ausführung verarbeitet alle unmittelbar
folgenden Nullzeitsegmente vor der Ausgabe desselben Frames. Pro Frame wird genau ein Pegel veröffentlicht.
Bei Attack und Decay null gilt deshalb bereits am Triggerframe der Sustain-Pegel.

| Ereignis | Übergang im Referenzprofil |
|---|---|
| Note-on aus Ruhe | Attack beginnt bei null und führt zum Pegel eins. |
| Ende Attack bei offenem Gate | Decay führt von eins zum Sustain-Pegel. |
| Ende Decay bei offenem Gate | Sustain hält den Zielpegel, auch wenn dieser null ist. |
| Wirksames Note-off während Attack, Decay oder Sustain | Release beginnt am erreichten Pegel. Die Pedalbindung folgt LH-FA-68.a. |
| Retrigger derselben Stimme während Release | Der Renderer verwirft das bisherige Segmentende und startet Attack am aktuellen Pegel. |
| Neue Release-Dauer während Release | Ab dem Änderungsframe führt die neue volle Dauer vom aktuellen Pegel nach null. |
| Ende Release | Der Pegel ist exakt null. Die Hüllkurve wechselt in Ruhe. |

Ein Sustain-Pegel null bei gehaltenem Gate und eine abgeschlossene Freigabe besitzen verschiedene Zustände.
Ein Reset löscht Gate, Segmenthistorie und offene Zielposition. Der Wiedereinstieg aus einem Snapshot
übernimmt Segment und Position gemäß LH-FA-152.a. Der Test vergleicht den normierten Steuerwert vor dem
Verstärker, damit ein Nulldurchgang des Trägers den Fehler der Hüllkurve nicht verdeckt.

**Referenzlauf bei 48 kHz.** Attack und Decay dauern jeweils 5 ms, Release dauert 10 ms.
Der Sustain-Pegel ist 0,75. Die Freigabe beginnt an Frame 960 bei inaktivem Haltepedal.
Jede Variante startet mit demselben Verlauf bis unmittelbar vor dem zweiten Ereignis an Frame 1056.

| Variante | Frame | Sollpegel | Begründung |
|---|---:|---:|---|
| Gemeinsam | 0 | 0 | Beginn der Attack-Phase |
| Gemeinsam | 120 | 0,5 | Halbe Attack-Dauer |
| Gemeinsam | 240 | 1 | Übergang zum Decay |
| Gemeinsam | 480 | 0,75 | Beginn Sustain |
| Gemeinsam | 960 | 0,75 | Beginn Release |
| Gemeinsam | 1056 | 0,6 | 96 von 480 Release-Frames verstrichen |
| Ohne Änderung | 1440 | 0 | Ende der ursprünglichen Freigabe |
| Retrigger bei 1056 | 1176 | 0,8 | Hälfte des Wegs von 0,6 nach eins |
| Retrigger bei 1056 | 1296 | 1 | Erneuter Attack abgeschlossen |
| Neue Release-Dauer 5 ms bei 1056 | 1176 | 0,3 | Hälfte des Wegs von 0,6 nach null |
| Neue Release-Dauer 5 ms bei 1056 | 1296 | 0 | Ende der verkürzten Freigabe |

**Gegenproben nach LH-QA-36.** Bei einem Note-off auf Frame 120 startet Release am Pegel 0,5.
Nach 240 weiteren Frames beträgt er 0,25. Bei Release null fällt er bereits auf Frame 120 auf null.
Bei Attack null und positivem Decay beginnt der Triggerframe bei eins. Bei Sustain null erreicht der
Verlauf an Frame 480 den Wert null und hält ihn bis zum nächsten Ereignis.

Der Prüfer wiederholt alle Varianten mit 128, 1024 und 8192 Frames je Block und einer zusätzlichen Teilung
direkt vor Frame 1056. Er vergleicht die Segmentgrenzen und den maximalen absoluten Pegelfehler getrennt
nach LH-QA-36. Der Ereignisverlauf muss blockunabhängig bleiben. Die Gegenproben ergänzen die geforderten
Referenzgruppen für Modulationsgeneratoren und Matrix.

#### LH-FA-66.a — Modulationsmatrix

Jede der mindestens 32 Verbindungen transformiert ihre Quelle nach Polarität, Skalierung und Offset und
multipliziert den Beitrag mit Amount. Die Matrix summiert in Verbindungsreihenfolge zum Basiswert in der
Zieleinheit und prüft dann den Bereich. Null-Amount trägt exakt null bei. Ratenübergänge führen ihren
Zeitbezug mit. Fehlende Ziele und inkompatible Einheiten verhindern die Aktivierung.

### Routing, Stimmen und Patches

#### LH-FA-67.a — Frei konfigurierbares Signalrouting

Der Planer prüft Porttyp, Kanalbelegung und Rate jeder Verbindung. Er trennt deklarierte verzögerte
Rückführungen an ihren Zustandsspeichern auf und sortiert den verbleibenden Graphen topologisch.
Ein verbleibender Zyklus ist ungültig. Pro Verarbeitungsschritt liest der Graph den vorherigen Feedbackzustand,
berechnet die abhängigen Ausgänge und übernimmt anschließend die neuen Rückführungswerte.
Die kürzeste kausale Verzögerung begrenzt die Schrittweite im betroffenen Teilgraphen.
Bei parallelen Pfaden gleicht der Mixer deklarierte Laufzeiten vor der gewichteten Summe aus.

Für eine Rückführung mit genau einem Sample Verzögerung liest Frame n den Ausgang von n−1. Ein durch
Blockgrenzen zusätzlich eingefügter Aufschub wäre ein Zeitfehler. Vor Aktivierung gelten die Graphgrenzen
aus LH-QA-38. Bei nicht endlichem Zustand stoppt der Renderer vor der Ausgabe des betroffenen Frames.

Das Standardbudget umfasst 256 Module und 512 Verbindungen je Patch, 128 aktive Stimmen als konfigurierbare
Obergrenze und 4096 aktive Instanzen pro Auftrag. Der Lauf überwacht im Syntheseprofil jede interne
Amplitude auf Endlichkeit und den Standardbetrag 16. Eine explizite Schutzbegrenzung meldet Ort und
Eingriff. Das 16-Stimmen-Referenzpatch liefert den separaten Leistungsnachweis gemäß LH-QA-38.

#### LH-FA-68.a — Polyphone Stimmenverwaltung

Für mindestens 16 Stimmen im Referenzpatch vergibt die Verwaltung fortlaufende Voice-IDs. Bei gleichen Noten
löst Note-off die älteste noch gedrückte Stimme desselben Kanals und Tons. Sustain verschiebt die Freigabe
bis zum Pedalende. Bei voller Belegung ersetzt das Referenzprofil die älteste freigegebene, sonst die
älteste aktive Stimme mit Meldung. Mono-Legato übernimmt die Stimme mit der dokumentierten Retrigger-Regel.

Bei Sustain bleiben regulär losgelassene Stimmen bis zum Pedalende zugeordnet. All Notes Off führt alle
betroffenen Noten durch die Freigaberegel. All Sound Off beendet die Audioausgabe der adressierten Stimmen
spätestens innerhalb eines Blocks. Die Gerätestörung löst eine gesonderte Freigabe aus.

Das Referenzprofil priorisiert freie Stimmen, danach die älteste Stimme in Release, zuletzt die älteste
gehaltene Stimme. Die aufsteigende Voice-ID bricht Gleichstände. Ein ersetztes Ereignis wird aus der
Zuordnung entfernt und gemeldet. Eine spätere Freigabe mit seiner alten Kennung beendet keine andere
Stimme.

##### Ereignisbindung bei Stimmenersatz

Der Poly-Modus trennt den physischen Slot von der monoton vergebenen Voice-ID und der Kennung des Note-on.
Eine direkte Freigabe mit Ereigniskennung adressiert ausschließlich die damalige Bindung.
Für MIDI ohne zusätzliche Kennung besitzt jedes Paar aus Kanal und Notennummer eine geordnete Liste der
noch gedrückten Anschläge. Ein bei Stimmenersatz verlorener, noch gedrückter Anschlag behält in dieser
Liste einen stummen Platzhalter bis zur zugehörigen Freigabe. Sein Audiospeicher wird sofort frei.

| Zustand vor dem Ereignis | Ereignis | Wirkung auf Bindung und Klang |
|---|---|---|
| Frei | Note-on mit Velocity größer null | Kleinster freier Slot, neue Voice-ID, neue Gate- und Filterzustände |
| Taste gedrückt | Note-off bei Pedal unten | Anschlag aus der Tastenliste nehmen und Stimme als pedalgehalten markieren |
| Pedalgehalten | Pedal oben | Alle betroffenen freigegebenen Tasten nach aufsteigender Voice-ID in Release versetzen |
| Release | Ende der Freigabe ohne weitere deklarierte Nachlaufzeit | Slot und private Historien freigeben, gemeinsame Effektzustände fortführen |
| Ersetzte gedrückte Taste | Note-off ohne Kennung für den vordersten Platzhalter | Platzhalter verbrauchen und den schon gemeldeten Ersatz zuordnen |
| Unbekannte Taste | Note-off ohne Eintrag | Diagnose mit Zeit, Kanal und Ton ausgeben, fremde aktive Stimmen erhalten |

Die Auswahl innerhalb der Release-Gruppe vergleicht den Beginn der Freigabe. Innerhalb der gehaltenen
Gruppe zählt der ursprüngliche Triggerframe einschließlich pedalgehaltener Stimmen. Ein freier Slot besitzt
keinen Anspruch auf Wiederverwendung einer alten Voice-ID. Die Blockgröße beeinflusst weder das Alter
noch den Tie-Break. Die Anzahl offener Anschläge einschließlich Platzhalter unterliegt dem Ereignisbudget.
Bei Ausschöpfung beendet die Steuerung die Aufnahme weiterer Noten kontrolliert gemäß SPEC-014.
Reset und All Sound Off leeren die betroffenen Zuordnungen zusammen mit den Stimmen.

**Doppelte Note bei voller Belegung.** Das Prüfpatch enthält 16 Slots, deaktiviertes Pedal und eine
Release-Zeit von zehn Millisekunden. Bei 48 kHz ergibt sich folgende auftragslokale Folge.

| Frame | Eingabe auf Kanal 1 | Kontrolle nach dem Ereignis |
|---:|---|---|
| 0 | Note-on 60, Anschlag A | Voice-ID 1 im ersten Slot |
| 1 | Note-on 60, Anschlag B | Voice-ID 2 im zweiten Slot |
| 2 bis 15 | Je ein Note-on für 61 bis 74 | Alle 16 Slots belegt |
| 16 | Note-on 75 | Voice-ID 17 übernimmt Slot eins. Der alte Eintrag A bleibt als Platzhalter. |
| 17 | Note-off 60 ohne Kennung | Nur der Platzhalter A verschwindet. B bleibt gedrückt. |
| 18 | Note-off 60 ohne Kennung | B beginnt Release. Die Stimme für 75 bleibt aktiv. |
| 19 | Note-on 76 | Die freigegebene Stimme B weicht Voice-ID 18. Ihre frühere Freigabe endet hier. |
| 20 | Freigabe mit expliziter alter Kennung B | Keine Veränderung der Stimmen 17 und 18 |

Bei einem zweiten Lauf mit Pedal unten an Frame 18 bleibt B pedalgehalten. Die Ersatzentscheidung an
Frame 19 folgt deshalb der Altersregel für gehaltene Stimmen. Eine eigene Gegenprobe setzt einen anderen
Slot bereits vor Frame 18 in Release. Dieser Slot hat dann Vorrang vor B.
Die Wiederaufnahme nach einem Snapshot direkt vor Frame 17 muss die Platzhalter und die nächste Voice-ID
erhalten. Ohne diese Historie würde derselbe erste Note-off nach dem Import die falsche Stimme freigeben.

#### LH-FA-69.a — MIDI-Steuerung und Parameterautomation

Der Import integriert die Abschnitte der Tempokarte bis zum Ereignis und rundet erst die Gesamtposition auf
den nächsten Sampleframe. Bei halben Frames gewinnt der spätere Frame. Gleichzeitige Ereignisse folgen der
Eingangsreihenfolge, bei mehreren Spuren zuerst dem Spurindex und dann der Reihenfolge in der Spur. Note-on
mit Velocity null gilt als Note-off. Ein Ereignis am Blockende gehört zum nächsten Block. Ein Sprung gilt ab
seinem Zielframe, eine lineare Rampe erreicht dort den Zielwert.

Die Kanäle 1–16 führen getrennte Zustände für Pitch Bend, CC einschließlich Modulation und Sustain sowie
Channel Pressure. Der Pitch-Bend-Mittelwert 8192 ergibt null Abweichung. Pro Kanal skaliert das Profil
negative Schritte durch 8192 und positive durch 8191 auf den vereinbarten Bereich. Live-Ereignisse tragen
Ankunfts- und Verarbeitungszeit getrennt. Unbekannte Automationsziele scheitern bei der Bindung.

All Notes Off führt regulär in die Release-Phase unter Beachtung von Sustain. All Sound Off schaltet die
betroffenen Stimmen innerhalb eines Blocks stumm. Nach Geräteverlust gibt die Verarbeitung gehaltene Stimmen
kontrolliert frei und meldet das Ende der Geräteverbindung.

Die Latenzauswertung vergleicht den ersten betroffenen Ausgabeframe mit dem integrierten Zeitstempel im
Offlinepfad. SMF-Ticks werden vor dem Rendering in die Originalzeit umgerechnet. Die Liveauswertung
verwendet die Geräteankunft gesondert. Ein Reset verwirft noch nicht ausgeführte Ereignisse.

#### LH-FA-70.a — Modellierung analoger Nichtidealitäten

Jede aktivierte Abweichung erhält einen eigenen Seed-Zweig aus Patch, Modul und Stimme. Bauteiltoleranzen
werden einmal bei Initialisierung gezogen, Drift entwickelt sich über die Samplezeit. Rauschen und Sättigung
sind unabhängig schaltbar. Deaktivierte Abweichungen wirken neutral. Die Bewertung vergleicht Driftstatistik
und Stabilität nach LH-QA-35 und LH-QA-37.

#### LH-FA-71.a — Oversampling und Anti-Aliasing

Das Profil bindet den Faktor 1, 2, 4 oder 8 an eine interne Rate und die zugehörigen Rekonstruktions- und
Dezimationsfilter. Die Bandbegrenzung erfolgt vor der Rückkehr zur externen Rate. Die gemeldete Latenz
enthält beide Filterwege. Ungültige Kombinationen aus Rate und Faktor scheitern bei der Planung. Isolierbare
Aliasbins und Ersatzfehler werden nach LH-QA-40 getrennt ausgewertet.

##### Bandbegrenzung der periodischen Referenzquellen

Das Kontrollprofil für einen stationären Sägezahn und einen bipolaren Puls summiert nur darstellbare
Harmonische. Der Phasenursprung stimmt mit LH-FA-58.a überein. Für $f>0$ ist $K$ die größte ganzzahlige
Ordnung mit $Kf<f_s/2$. Bei exakter Nyquistlage entfällt die betroffene Komponente.
Die folgenden Summen definieren die Vergleichswerte vor der Pegelskalierung.

$$
\begin{aligned}
x_{\mathrm{Säge}}(p) &=-\frac{2}{\pi}\sum_{j=1}^{K}\frac{\sin(2\pi jp)}{j} \\
x_{\mathrm{Puls}}(p) &= 2w-1+\frac{4}{\pi}\sum_{j=1}^{K}
\frac{\sin(\pi jw)}{j}\cos\!\left(2\pi j(p-w/2)\right)
\end{aligned}
$$

Bei Pulsweite $w=0{,}5$ verschwinden Gleichanteil und alle geraden Ordnungen. Bei 48 kHz und 1000 Hz
endet die Summe bei Ordnung 23. Ein Puls mit Breite 0,1 besitzt den Gleichanteil −0,8.
Die Prüfung trennt den konstanten Anteil vom Energienachweis der spektralen Faltungsprodukte.
An Sprungstellen vergleicht der Prüfer mit der endlichen Summe. Die Kontrollformel definiert das stationäre
Profil. Bei schnellem Sync oder zeitabhängiger Pulsweite greift der separate Prüfweg gemäß LH-QA-40.

##### Interne Frames und Filterlaufzeit

Bei Faktor $P$ verarbeitet der Graph für jeden externen Frame $n$ genau die internen Positionen
$Pn$ bis $Pn+P-1$. Ein diskretes Ereignis an Position $n$ greift vor dem ersten dieser Schritte.
Pro internem Schritt berechnet der Dienst die aktuelle Steuerung, die Quelle und die nichtlineare Stufe.
Der Ausgangsfilter übernimmt jeden internen Wert einschließlich der später verworfenen Dezimationspositionen.

Die Referenzinterpolation fügt zwischen zwei Quellwerten $P-1$ Nullen ein. Der Rekonstruktionsfilter besitzt
DC-Gain $P$, der Ausgangsfilter DC-Gain eins. Bei Dezimationsphase null und symmetrischen FIR-Längen
$L_1$ und $L_2$ an der internen Rate ergibt sich die folgende Verzögerung in externen Frames.

$$
D_{\mathrm{extern}}=\frac{L_1-1+L_2-1}{2P}.
$$

Zwei Filter mit je 65 Taps bei Faktor vier ergeben zusammen 64 interne und damit 16 externe Frames.
Dieses Beispiel prüft die Laufzeitrechnung. Für die Spektralabnahme muss der Plan zusätzlich beide
Filterantworten und das wirksame Nutzband ausweisen. Bei Faktor eins entfallen beide Ratenübergänge.
Eine direkt mit interner Rate erzeugte Quelle trägt ausschließlich die tatsächlich durchlaufenen Filterwege.

#### LH-FA-72.a — Synthesizer-Presets und Patch-Import/-Export

Der Patch-Export schreibt das Dokument aus SPEC-004 samt aufgelösten Defaults, Portkennungen, Stimmregeln,
Ressourcenprüfsummen und aktiven Qualitätsoptionen. Der Import migriert nur unterstützte Versionen und weist
Ergänzungen aus. Fehlende Pflichtressourcen verhindern die Aktivierung. Der Vergleich rendert dieselbe
Ereignisfolge mit denselben Seeds vor und nach dem Roundtrip nach LH-QA-41.

### Syntheseanalyse und hybride Verfahren

#### LH-FA-73.a — Automatische Erkennung von Syntheseverfahren

Die Familienanalyse vergleicht Teiltonraster, Seitenbänder, Hüllkurven und Transienten mit gerenderten
Familienprofilen. Für Hybridfälle bleiben mehrere Labels je Intervall verfügbar. Ein einzelner Sinus erlaubt
mehrere Erzeugungsmodelle. Äquivalente FM- und PM-Darstellungen teilen eine Bewertungsgruppe. Unzureichende
Evidenz liefert keine gesicherte Familienkennung.

#### LH-FA-74.a — Automatische Synthesizer-Parameterrekonstruktion

Die Schätzung initialisiert Frequenz und Pegel aus stabilen Teiltönen, Hüllkurven aus Segmentgrenzen und
Modulation aus Seitenbandabständen. Lokale Vorwärtsvergleiche verfeinern diese Werte. Phase wird nur bei
festem Zeitbezug bewertet. Festgelegte Parameter bleiben Annahmen. Die Auswertung zählt unbekannte
Pflichtparameter nach LH-QA-43 als Fehlschläge.

#### LH-FA-75.a — Hypothesenbasierte Rekonstruktion von Synthesizer-Patches

Die Patchsuche kombiniert bis zu vier Klang- oder Filtermodule, separat bis zu vier Steuergeneratoren und
Mixer, bis zu acht Stimmen und drei nachgeschaltete Effekte im Standardprofil. Sie bewertet nur renderbare
Strukturen. Bekannte Notenereignisse und blind geschätzte Ereignisse bilden getrennte Prüfgruppen. Die
Ausgabe enthält Patch, Ereignisse, Residuum und Abdeckungsstatus. Teilstände folgen dem gemeinsamen
Suchbudget.

#### LH-FA-76.a — Hybride Kombination verschiedener Syntheseverfahren

Der hybride Graph instanziiert stimmbezogene Module je Voice-ID und globale Module einmal je Patch.
Gemeinsame Modulatoren teilen ihre Zeitleiste, lokale Zustände bleiben getrennt. Der Mixer gleicht die
Laufzeiten der Zweige aus. Ein einzelner aktiver Pfad erhält sein konfiguriertes Gewicht. Unzulässige
Kombinationen scheitern vor der ersten Stimme.

Die Steuerung führt pro Zeitabschnitt eine eindeutige Reihenfolge von Frequenzsteuerung, Phasenfortschritt
und Ausgangsmischung. Ein globaler LFO wird nur einmal je logischem Zeitschritt aktualisiert, auch wenn
ihn 16 Stimmen lesen. Das Prüfsignal vergleicht den Einzelzweig mit dem hybriden Graphen bei stummen
weiteren Quellen.

#### LH-FA-77.a — Spektral-, Vektor- und Waveshaping-Synthese

Die Spektralquelle interpoliert Pegel und führt bekannte Phasen über Framegrenzen fort. Unbekannte Phasen
tragen einen Unsicherheitsstatus. Für vier Vektorquellen gelten im Einheitsquadrat die Gewichte (1−u)(1−v),
u(1−v), (1−u)v und uv. Jede Ecke wählt genau eine Quelle. Waveshaping verwendet eine versionierte lineare,
hart oder weich begrenzende bzw. glatte Kennlinie. Ungültige Gewichte stoppen den Start.

### Filtermodelle und Topologien

#### LH-FA-78.a — RC-Filtermodelle erster Ordnung

##### RC-Filter mit Vorverzerrung

$$
\begin{aligned}
\tau &= \frac{1}{2\pi f_c}, \qquad K=\tan\!\left(\frac{\pi f_c}{f_s}\right) \\
p &= \frac{1-K}{1+K} \\
b_{\mathrm{TP}} &= \frac{(K,K)}{1+K}, \qquad b_{\mathrm{HP}}=\frac{(1,-1)}{1+K}
\end{aligned}
$$

Die bilineare Abbildung verwendet die Grenzfrequenz $f_c$ und die Samplefrequenz $f_s$ in Hz.
$\tau$ ist die analoge Zeitkonstante in Sekunden, $p$ der digitale Pol. Die Zählervektoren beschreiben
Tief- und Hochpass. Der Startzustand wird je Kanal gesetzt. Die Prüfung umfasst Sprung und Frequenzgang
nach LH-QA-45.

#### LH-FA-79.a — Filter zweiter bis vierter Ordnung und Flankensteilheit

Das monotone Referenzprofil nutzt Butterworth-Prototypen der Ordnungen zwei bis vier. Konjugierte Pole
bilden reelle Zweiersektionen, der verbleibende reelle Pol bei Ordnung drei eine Einzelstufe. Der Gesamtgang
definiert den Cutoff. Für kaskadierte identische Pole wird der gemeinsame Grenzpunkt aus der gesamten
Antwort bestimmt. Instabile Pole verhindern die Freigabe.

#### LH-FA-80.a — Transistor-Ladder-Filter (Moog-artig)

Das Transistormodell koppelt vier Tiefpasszustände mit Rückführung des letzten Ausgangs an den Eingang. Der
Referenzzweig verwendet je Stufe die Differenz der gesättigten Eingangs- und Zustandsspannung mit einer
tanh-Kennlinie. Die Linearisierung verwendet deren lokale Steigung im Arbeitspunkt. Drive und Rückkopplung
werden getrennt geführt. Ein ungültiger Zustand löst den Schutzpfad aus.

#### LH-FA-81.a — Dioden-Ladder-Filter

Das Diodenprofil modelliert Ströme zwischen benachbarten Stufen als Funktion ihrer Spannungsdifferenz mit
antiparalleler Diodenkennlinie. Jede interne Stufe bilanziert ein- und ausfließenden Strom. Das
Kleinsignalprofil verwendet die differentielle Leitfähigkeit am Arbeitspunkt. Der Vergleich gegen die unabhängige
Modellreferenz umfasst mehrere Pegel. Außerhalb des stabilen Bereichs wird die Konfiguration abgewiesen.

Der Referenzvergleich nach LH-QA-46 variiert Drive und Resonanz bei konstanter Anregungsfolge. Der Score
verwendet die jeweilige Modellfamilie als Bezug. Eine lediglich umbenannte Transistorkennlinie trifft
dadurch die Diodenreferenz nur bei tatsächlich äquivalenter Antwort.

#### LH-FA-82.a — OTA-Filtermodelle

Das OTA-Profil integriert pro Stufe einen durch Transkonduktanz skalierten, sättigenden Differenzstrom. Zwei
Polstufen bilden den Grundtiefpass, zwei solche Abschnitte das 24-dB-Profil. Der lineare Modus verwendet die
Tangentensteigung im Ursprung. Cutoff-Modulation aktualisiert die Koeffizienten auf der Steuerzeitachse.
Unzulässige Transkonduktanz wird vor dem Zustandsupdate abgelehnt.

Die kaskadierte Variante führt die Zustände der beiden Zweipolabschnitte separat. Im linearen Testmodus
entspricht ihr Gesamtgang dem Produkt der Abschnittsantworten. Eine zeitvariable nichtlineare Ansteuerung
wird im selben Pegel- und Zeitprofil wie die unabhängige Modellreferenz verglichen.

#### LH-FA-83.a — Kaskadierte und multimodale Filter

Ein gemeinsames Zustandsvariablenmodell liefert gleichzeitig Tief-, Hoch- und Bandpass. Notch und Allpass
werden über die profilierte Kombination der Zustandsausgänge gebildet. Jeder Frame aktualisiert die Zustände
einmal für alle Ausgänge. Ein Moduswechsel ändert die Ausgangsauswahl bei erhaltenem Zustand. Unbekannte
Modi verhindern die Umschaltung.

#### LH-FA-84.a — Resonanz und kontrollierte Filter-Selbstoszillation

Das Selbstoszillationsprofil führt Startanregung, Rückkopplung und stationären Pegelbereich für
Transistor-Ladder und OTA getrennt. Ohne Anregung bleibt der deaktivierte Nullzustand erhalten. Eine
Grenzverletzung stoppt den Lauf oder aktiviert die explizit gewählte und gemeldete Begrenzung. Nach dem
Einschwingen zählen RMS und Frequenz gemäß LH-QA-48.

##### Zustandsvariablenfilter mit gemeinsamem Integratorpaar

Das lineare Zweipolprofil aus LH-FA-83.a bindet die Güte $Q>0$, die interne Rate $f_s$ und den Cutoff
$0<f_c<f_s/2$. Bei jedem Frame liegen die beiden alten Integratorzustände $s_1,s_2$ je Kanal vor.
Die Eingabe $x$ und alle Ausgänge verwenden dieselbe Frameposition. Die Planung prüft das Profil vor
der ersten Berechnung. Die Ausführung speichert je Stimme und Kanal genau ein Zustandspaar pro Abschnitt.

$$
\begin{aligned}
g &= \tan(\pi f_c/f_s), \qquad k=1/Q \\
B &= \frac{s_1+g(x-s_2)}{1+g(k+g)} \\
L &= s_2+gB, \qquad H=x-kB-L \\
s'_1 &= 2B-s_1, \qquad s'_2=2L-s_2
\end{aligned}
$$

$B$ bezeichnet den unskalierten Bandpass, $L$ den Tiefpass und $H$ den Hochpass. Notch liefert $H+L$,
Allpass liefert $H+L-kB$. Der normierte Bandpass am Mittenpunkt verwendet $kB$.
Das Zielprofil nennt die gewählte Bandpassskalierung. Die Summen verwenden die alten Zustände bis zur
gemeinsamen Freigabe. Ein zweiter Abgriff desselben Frames liest die schon berechneten Ausgänge.

**Kontrollfall.** Bei 48 kHz, Cutoff 12 kHz, Güte eins, Nullzustand und Eingang eins ist $g=k=1$.
Alle drei Ausgänge betragen im ersten Frame ein Drittel, Notch zwei Drittel und Allpass ein Drittel.
Beide Folgezustände sind zwei Drittel. Bei Eingang null im nächsten Frame folgt $B=0$ und $L=2/3$.
Ein Wechsel der Ausgabereihenfolge muss dieselben beiden Folgezustände erzeugen.

##### Nichtlineare Stufen und Rückkopplung

Das dimensionslose Vergleichsprofil für LH-FA-80.a bis LH-FA-82.a beschreibt die Spannungen $v_1$ bis $v_m$.
Die Transistor- und Diodenleitern verwenden vier Stufen. Das OTA-Profil verwendet zwei oder vier Stufen.
Der Drive $d$ wirkt nur auf die Eingabe $x$. Die Resonanz $k$ wirkt auf die letzte Stufe desselben Zeitschritts.
Die Rate $f_i$ ist die tatsächliche interne Rate nach LH-FA-71.a. Der Parameter $f_p$ bezeichnet die Frequenz
der einzelnen Integratorstufe. Das Profil speichert diese Größe getrennt vom gemessenen Gesamtcutoff.

$$
v_0=d\,x-kv_m, \qquad
g=\tan\!\left(\frac{\pi f_p}{f_i}\right), \qquad 0<f_p<f_i/2.
$$

Die folgenden Bilanzterme $F_j$ sind je Modell getrennt aus derselben vollständigen Zustandsprobe zu bilden.
Das Prüfprofil verwendet normierte Spannungen und eine thermische Bezugsspannung von einer Modelleinheit.

$$
\begin{aligned}
F_j^{\mathrm{Transistor}} &= \tanh(v_{j-1})-\tanh(v_j) \\
F_j^{\mathrm{OTA}} &= \gamma_j\tanh(v_{j-1}-v_j) \\
I_j^{\mathrm{Diode}} &= \sinh(v_{j-1}-v_j), \qquad I_{m+1}^{\mathrm{Diode}}=0 \\
F_j^{\mathrm{Diode}} &= I_j^{\mathrm{Diode}}-I_{j+1}^{\mathrm{Diode}}
\end{aligned}
$$

Der positive Faktor $\gamma_j$ beschreibt die relative Transkonduktanz und beträgt im Kontrolllauf eins.
Die Diodenbilanz belastet die vorgeschaltete Stufe mit dem Strom der nächsten Stufe. Die letzte Stufe hat
einen offenen Abschluss. Der OTA-Vergleich mit vier Stufen bindet zwei Zweiergruppen in eine gemeinsame
Rückführung. Zwei unabhängig rückgekoppelte Zweiergruppen erhalten eigene Profilkennungen.

**Zeitschritt.** Der Speicher $s$ enthält den Integratorzustand vor dem internen Frame. Die Ausführung
bestimmt den Spannungsvektor $v$ implizit und berechnet danach den neuen Speicher $s'$.

$$
\begin{aligned}
R(v)&=v-s-g F(v) \\
R(v)&=0 \\
s'&=2v-s
\end{aligned}
$$

Der Tiefpass liefert $v_m$. Beim ersten Start sind alle Speicher und die letzte gültige Lösung null.
Beim nächsten Frame verwendet die Suche die vorige Lösung als Startpunkt. Bei einem Snapshot werden sowohl
$s$ als auch die letzte Lösung und die Position im Oversamplingraster gesichert.

##### Newton-Schritt und Schutz bei fehlender Konvergenz

Für die Iteration $q$ löst der Renderer ein reelles lineares System mit partieller Pivotisierung.
Die Identität $I$ hat die Dimension der Stufenzahl. Die Ableitung umfasst den Rückkopplungsterm
$\partial v_0/\partial v_m=-k$ und beim Diodenmodell beide Stromrichtungen.

$$
\begin{aligned}
\left(I-g\,\frac{\partial F}{\partial v}(v_q)\right)\Delta_q &=-R(v_q) \\
v_{q+1}&=v_q+\alpha\Delta_q
\end{aligned}
$$

Die Ableitung von tanh ist eins minus dem Quadrat des Funktionswerts. Die Ableitung von sinh ist cosh.
Die Prüfung der Referenz verwendet binäre Gleitkommazahlen mit 53 Bit Mantissenpräzision einschließlich
des führenden Bits. Der Renderer trifft folgende Entscheidungen je internem Frame.

1. Prüfe Startwert, Anregung, Koeffizienten und Residuum auf Endlichkeit. Ist die Maximumsnorm des Residuums
   höchstens $10^{-10}$, ist der aktuelle Kandidat numerisch gelöst. Das gilt auch für den Nullzustand.
2. Wähle je Spalte das betragsgrößte verbleibende Pivotelement. Bei Gleichstand gewinnt der kleinere Zeilenindex.
   Ein Betrag bis einschließlich $10^{-12}$ beendet die Lösung mit dem Grund „singuläres Gleichungssystem“.
3. Probiere der Reihe nach $\alpha=1,1/2,1/4,1/8,1/16,1/32,1/64$. Übernimm die erste endliche Probe mit
   streng kleinerer Residualnorm. Ohne eine solche Probe endet der Versuch mit dem Grund „kein Fortschritt“.
4. Prüfe nach jeder Übernahme erneut das Residuum. Höchstens zwölf Newton-Schritte sind zulässig.
   Nach dem zwölften Schritt zählt zuerst die erreichte Genauigkeit und dann das ausgeschöpfte Budget.
5. Prüfe die Lösung, den Folgespeicher und den Ausgang vor ihrer gemeinsamen Freigabe gemäß LH-QA-37.
   Ein Fehler verwirft den gesamten betroffenen internen Schritt. Die letzte gültige Revision bleibt erhalten.

Der technische Fehler enthält Modellkennung, Stimme, Kanal, externen Frame, internen Schritt, Iterationszahl
und letzten gültigen Residualbetrag, soweit vorhanden. Der Referenzlauf endet vor Ausgabe des betroffenen
externen Frames. Bei einem ausdrücklich konfigurierten Schutzprofil gilt dessen gemeldete Reaktion.
Eine rechnerisch konvergierte Lösung muss zusätzlich die Stabilitätsprüfung bestehen.

**Differenzierungsprobe für LH-QA-46.** Bei Nullzustand, Eingang 0,5, Drive eins, Rückführung zwei,
vier Stufen und $g=1/4$ liefert die folgende Tabelle die Spannungen des ersten internen Frames.
Die Stufenfrequenz ist dazu $f_p=f_i\arctan(1/4)/\pi$. Die isolierte Rechenprobe vergleicht jeden Eintrag
mit absoluter Toleranz $10^{-9}$ vor der Konvertierung in das Ausgabeformat.

| Kennlinie | Stufe 1 | Stufe 2 | Stufe 3 | Stufe 4 |
|---|---:|---:|---:|---:|
| Transistor | 0,092243956973 | 0,018397057326 | 0,003678999740 | 0,000735796655 |
| Diode | 0,087607082047 | 0,015044052223 | 0,002593857359 | 0,000518771770 |
| OTA | 0,095600908988 | 0,019090392763 | 0,003817841086 | 0,000763566318 |

Das unabhängige Prüfverfahren setzt die ausgegebenen Spannungen direkt in die jeweilige Bilanz ein.
Es prüft zusätzlich den Folgespeicher gegen den doppelten Tabellenwert bei Start aus Ruhe.
Eine zweite Probe setzt Eingang und Speicher auf null und erwartet eine Lösung ohne Newton-Schritt.
Der Langzeitvergleich prüft zusätzlich Frequenz, Pegel, THD und Schutzgrenzen nach LH-QA-46 und LH-QA-48.

##### Anregung und Nachweis der Selbstoszillation

Für die vierstufige Transistor- und OTA-Referenz mit Einheitssteigung im Ursprung ist die Kleinsignalantwort
der offenen Kette im normierten analogen Frequenzraster $(1+i\Omega)^{-4}$. Bei $\Omega=1$ ergibt sich
der reelle Wert $-1/4$. Negative Rückführung mit $k=4$ markiert daher die lineare Schwinggrenze.
Die tatsächliche Oszillation wird nach dem Einschwingen des nichtlinearen Modells gemessen.
Für das gekoppelte Diodenmodell bestimmt die unabhängige Linearisierung die Grenze aus seiner eigenen Bilanz.

Das Prüfprofil bindet vorab Startimpuls, Pegel, Beginn und Länge der stationären Messstrecke, Sollfrequenz
und zulässigen Amplitudenbereich. Nach dem einzelnen Startimpuls folgt ausschließlich Nullanregung.
Der Prüfer zählt positive Nulldurchgänge mit linear interpolierten Durchgangspositionen und verwendet
die Zeit zwischen erstem und letztem Durchgang geteilt durch die Anzahl vollständiger Perioden.
Weniger als zwei gültige Durchgänge liefern keinen Frequenznachweis. Ein stummer aktiver Pflichtfall
erreicht die Selbstoszillationsabnahme nicht. Das deaktivierte Profil startet separat mit Nullzustand.

##### Unabhängige Referenz durch Rückwärtsauflösung

Die folgenden Rechenfälle gelten für die vierstufigen Profile mit gemeinsamer Rückführung aus LH-FA-84.a.
Die Referenz nutzt die Monotonie der Stufenkennlinien. Sie wählt eine mögliche Endspannung $u=v_4$ und
ermittelt daraus die benötigte Anregung der vorherigen Stufe. Die Reihenfolge ist 4, 3, 2, 1.
Bei festem altem Speicher $s$ gelten je Stufe die Rückwärtsgleichungen

$$
\begin{aligned}
q_j &= \frac{v_j-s_j}{g} \\
v_{j-1}^{\mathrm{Transistor}} &= \operatorname{artanh}\!\left(q_j+\tanh(v_j)\right) \\
v_{j-1}^{\mathrm{OTA}} &= v_j+\operatorname{artanh}\!\left(\frac{q_j}{\gamma_j}\right).
\end{aligned}
$$

Für die Probe ist $\gamma_j=1$. Das aus der Kette berechnete $v_0$ muss mit der externen Anregung und
der Rückführung übereinstimmen. Der unabhängige Prüfer sucht deshalb die Nullstelle von

$$
B(u)=v_0(u)+k_{\mathrm{Res}}u-d x.
$$

Im Kontrollauftrag entspricht $k_{\mathrm{Res}}$ dem Rückführungsfaktor $k$ aus LH-FA-84.a.
Bei positivem $g$ und nichtnegativer Rückführung ist jeder gültige Rückwärtsschritt streng steigend.
Auch die Summe mit $k_{\mathrm{Res}}u$ ist streng steigend.

Beim OTA-Profil ist der Betrag des Stroms höchstens eins, im Transistorprofil als Differenz zweier
Sättigungswerte höchstens zwei.
Für das OTA-Profil verwendet der Prüfer die Grenzen $s_4-g$ und $s_4+g$. Beim Transistorprofil verwendet
er das sichere äußere Intervall $[s_4-2g,s_4+2g]$. In beiden Fällen liegt ein zulässiger Wert im Inneren.
Die Referenz halbiert das Intervall 50-mal. Ein Argument von artanh ab eins verschiebt die rechte Grenze
zur Mitte, ein Argument bis minus eins die linke Grenze. Diese Entscheidung fällt vor der Auswertung
der betreffenden Umkehrfunktion. Bei gültigen Argumenten verschiebt ein positiver Rest die obere Grenze,
sonst die untere. Aus der letzten Mitte entstehen die vier Stufenspannungen und der Speicher für den Folgeframe.

Der Prüfer bildet das Residuum der vollständigen Vorwärtsbilanz für jede zurückgerechnete Lösung.
Eine numerisch unzulässige Rückrechnung sperrt den betreffenden Sollvektor. Die Referenz benötigt keine
Ableitung, Pivotisierung oder Schrittweitenauswahl des Renderers. Die Diodenleiter erfordert wegen der
benachbarten Lastströme eine eigene Rückwärtsbilanz.

##### Selbstoszillation bei 48 kHz

Der Kontrollauftrag verwendet je Familie einen frisch initialisierten vierstufigen Tiefpass mit Drive eins,
Rückführung 4,4 und Stufenfrequenz 1000 Hz. Der Oversamplingfaktor ist eins. Alle Toleranz-, Drift- und
Rauschzweige sind deaktiviert. Der Eingang beträgt 0,5 auf Frame null und exakt null auf allen Folgeframes.
Gemessen wird der vierte Stufenausgang vor Pegelanpassung und Dateikonvertierung.

Das erste Intervall [0,48000) dient dem Einschwingen. Das zweite Intervall [48000,96000) liefert die
Sollwerte. Der erste Vergleich zerlegt den Auftrag nach 128, 1024 und 8192 Frames mit passendem Rest.
Der Prüfer führt die Auswertung auf der fortlaufenden Achse je Variante durch.

$$
\begin{aligned}
c_n &= n-1-\frac{y[n-1]}{y[n]-y[n-1]}, \qquad y[n-1]<0\le y[n] \\
f_{\mathrm{mess}} &= f_s\,\frac{J-1}{c_{\mathrm{letzte}}-c_{\mathrm{erste}}} \\
\Delta L &=20\log_{10}\!\left(\frac{\mathrm{RMS}(y)}{\mathrm{RMS}_{\mathrm{Soll}}}\right)
\end{aligned}
$$

$J$ zählt die positiven Durchgänge, deren beide beteiligte Frames innerhalb des Messintervalls liegen.
Die Interpolation liefert die Durchgangsposition $c_n$ in Frames. Eine stumme Messung erhält den Status
„keine Oszillation“. Das Pegelverhältnis setzt positive Soll- und Istwerte voraus.

| Modell | Sollfrequenz in Hz | Soll-RMS vor VCA | Maximalbetrag im Kontrolllauf |
|---|---:|---:|---:|
| Transistor-Ladder | 979,599845 | 0,105586853 | rund 0,658587 |
| OTA mit gemeinsamer Rückführung | 803,747745 | 0,395575505 | rund 2,465331 |

Die Sollwerte beschreiben genau den angegebenen Arbeitspunkt. Die letzte Spalte dient der Fehlersuche.
Für die Abnahme gelten die Frequenz- und Pegeltoleranzen aus LH-QA-48 und der Schutz aus LH-QA-37.
Ein Vergleich mit 1000 Hz allein würde das zweite Modell trotz korrekter nichtlinearer Antwort zurückweisen.
Die Auswertung vergleicht jeden Lauf gegen die Kennung seiner eigenen Modellfamilie.

**Dauerprobe.** Der Auftrag läuft aus demselben Start weiter bis Framegrenze 2 880 000.
Das Messlabor erfasst nach der ersten Sekunde 59 aufeinanderfolgende Sekundenfenster je Familie.
Jedes Fenster meldet Frequenz, RMS, internen Spitzenbetrag und Anzahl aller Schutzereignisse.
Die Freigabe erfordert gültige Messungen über die gesamte stationäre Strecke. Ein späterer Stillstand
bleibt auch bei zuvor korrektem Median ein Fehler. Das Nullprofil mit ausgeschalteter Resonanz startet
als eigener Auftrag ohne Impuls und prüft die Stillegrenze aus LH-QA-48.

**Dauerprobe.** Der Auftrag läuft aus demselben Start weiter bis Framegrenze 2 880 000.
Das Messlabor erfasst nach der ersten Sekunde 59 aufeinanderfolgende Sekundenfenster je Familie.
Jedes Fenster meldet Frequenz, RMS, internen Spitzenbetrag und Anzahl aller Schutzereignisse.
Die Freigabe erfordert gültige Messungen über die gesamte stationäre Strecke. Ein späterer Stillstand
bleibt auch bei zuvor korrektem Median ein Fehler. Das Nullprofil mit ausgeschalteter Resonanz startet
als eigener Auftrag ohne Impuls und prüft die Stillegrenze aus LH-QA-48.

**Numerische Vergleichswerte für die Dauerprobe.** Die folgenden nach außen gerundeten Intervalle
beziehen sich auf die numerische Referenzrechnung im Kontrollauftrag. Sie dienen als Diagnose vor der
Abnahme. Der abgeleitete Frequenzfehler und die Pegeldifferenz verwenden weiterhin LH-QA-48.

| Familie | Frequenz über die 59 Fenster in Hz | RMS über die 59 Fenster | Maximalbetrag im Gesamtverlauf |
|---|---:|---:|---:|
| Transistor | 979,59983 bis 979,59986 | 0,105577 bis 0,105588 | <0,659 |
| OTA | 803,74773 bis 803,74777 | 0,395575 bis 0,395651 | <2,466 |

Die Frequenzgrenzen in der Tabelle beziehen sich auf abgeschlossene Perioden je Sekundenfenster.
Eine andere Lage des Fensters relativ zur laufenden Phase verändert die einbezogenen Teilperioden im RMS.
Das Messlabor meldet deshalb Fensterposition und Zahl der vollständigen Perioden zusammen mit dem Pegel.

**Fallbildung.** Die unabhängige Fallliste kreuzt je Familie die Stufenfrequenzen 500 und 1000 Hz,
Rückführungen 4,2 und 4,4, Faktoren eins und vier sowie Startimpulse 0,125, 0,25 und 0,5.
Das ergibt 24 Kandidaten je Familie. Die Prüfung fixiert vor der Abnahme diejenigen Fälle mit stabiler
Referenzantwort. Sie ergänzt bei Bedarf weitere dokumentierte Arbeitspunkte bis zum Pflichtumfang.
Für Faktor vier erfolgt die Anregung mit genau einem Impuls am internen Eingang. Die Kontrolle
des externen Pegels berücksichtigt das festgelegte Dezimationsfilter und dessen eingeschwungenen Zustand.
Für alle Fälle sind Nullzustand, Seed, Zeitgrenze, Rate und Messpunkt vor dem Vergleich gebunden.

**Schutzproben.** Der Messadapter für den Testaufbau kann einen vorbereiteten Zustand genau an einer
Schrittgrenze übergeben. Er kontrolliert die folgenden Reaktionen vor einer Veröffentlichung.

| Anregung oder Zustand | Erwartete Entscheidung |
|---|---|
| Selbstoszillation deaktiviert und Rückführung 4,4 im stabilen Kleinsignalprofil der vier Einheitsstufen | Planung verweigert die Aktivierung vor dem ersten Frame. |
| Endlicher interner Zustand 16,125 im Standardprofil | Schutzdiagnose gemäß LH-QA-37 vor Freigabe des Frames |
| Ungültige gespeicherte Zahl beim Import | Snapshot gemäß SPEC-016 vor Aktivierung verwerfen |
| Kein akzeptabler Newton-Schritt im vorgegebenen Suchraster | Technische Diagnose mit letztem gültigem Frame und Grund |
| Nullzustand und Nullanregung ohne Selbstoszillation | Kein künstlicher Startimpuls und RMS höchstens $10^{-6}$ |

#### LH-FA-85.a — Filter-Keytracking und Filterhüllkurven

##### Keytracking in Oktaven

$$
f_{\mathrm{Ziel}}=f_{\mathrm{ref}}\,2^{k(n-69)/12 + \Delta_{\mathrm{Okt}}}
$$

Für Note $n$ und Trackingfaktor $k$ fasst $\Delta_{\mathrm{Okt}}$ die Beiträge aus Velocity, Hüllkurve
und Matrix in Oktaven zusammen. Die Bereichsprüfung folgt nach der Rückumrechnung.
Bei $k=1$ und zwölf Halbtönen Abstand verdoppelt sich die nominale Frequenz ohne Begrenzung.
Der Bericht trennt nominale und begrenzte Steuerwerte
von der gemessenen Antwort.

##### Modulationspfad vom Trigger bis zum Filter

Für LH-FA-65.a, LH-FA-66.a und LH-FA-85.a bindet das Referenzpatch alle Cutoff-Beiträge in Oktaven.
Eine Verbindung in Halbtonschritten teilt ihren Beitrag durch zwölf. Den Trackingfaktor der Note bezeichnet
dieser Abschnitt mit $k_{\mathrm{Note}}$, den Resonanzwert der Stufenschaltung getrennt mit $k_{\mathrm{Res}}$.
Die Verbindungskennung und Reihenfolge stammen aus der gebundenen Patchrevision.

| Quelltyp | Ausgangswerte | Wert bei invertierter Polarität |
|---|---|---|
| Unipolar | $0\le u\le1$ | $1-u$ |
| Bipolar | $-1\le u\le1$ | $-u$ |
| MIDI-Velocity eines aktiven Note-on | $u=v/127$ | $1-u$ |

Die Planung prüft jede Verbindung des vorliegenden Patches auch bei Tiefe null.
Eine Bindung speichert die Transformation, die Rasterrate, die Phasenlage des Rasters und den Zielbereich.
Für die Quelle nach Polaritätswahl $p_j$, die Skalierung $s_j$, den Offset $o_j$ und die Tiefe $a_j$ gilt
mit der Basisfrequenz $f_{\mathrm{ref}}>0$ und der Notennummer $n$

$$
\begin{aligned}
m_j &= a_j(s_j p_j+o_j) \\
b &= k_{\mathrm{Note}}\frac{n-69}{12}+\sum_j m_j \\
f_{\mathrm{nom}} &= f_{\mathrm{ref}}\,2^b \\
f_{\mathrm{wirksam}} &= \min\left(f_{\max},\max(f_{\min},f_{\mathrm{nom}})\right).
\end{aligned}
$$

Alle $m_j$ stehen vor der Addition in Oktaven. Den Grundwert, eine direkt gebundene Hüllkurve und den
entsprechenden Matrixweg zählt die Planung jeweils genau einmal. Eine identische Verbindung mit derselben
Kennung ist ein Konfigurationsfehler. Zwei bewusst getrennte Kennungen dürfen auf dasselbe Ziel wirken.
Der Renderer prüft auf Endlichkeit vor der Bereichsbegrenzung. Nur der endliche, zulässig begrenzte Wert
erreicht die Koeffizientenbildung. Die Diagnose enthält die ursprüngliche Position, Voice-ID, Sollwert,
verwendeten Wert und Modellkennung.

**Schrittfolge pro Frame.** Das Audiozeitprofil hat einen Hop von eins. Das Kontrollprofil für Steuerraten
hat einen Hop von 48 externen Frames bei 48 kHz. Die Rastergrenzen beziehen sich auf den Abschnittsbeginn.
Ein verbindlicher Ereignisframe trennt das laufende Intervall auch außerhalb des Steuerrasters.

1. Wende fällige Ereignisse in der Reihenfolge von LH-FA-69.a an und bestimme die betroffenen Voice-IDs.
2. Ermittle Hüllkurve und LFO an der fachlichen Position. Bei einer verspäteten Abfrage verwendet der Dienst
   den seit dem letzten Stützpunkt tatsächlich verstrichenen Abstand.
3. Übernimm die fälligen Quellen. Das Halteprofil bewahrt den Wert bis zum nächsten Rasterpunkt oder einem
   direkten Ereignis dieser Quelle. Andere Quellen bleiben an ihrem eigenen Raster gebunden.
4. Bilde die Beiträge, summiere und begrenze je Ziel. Ein Parameterereignis mit Rampe verwendet LH-FA-150.a.
   Die ungeglättete Referenz setzt den Zielwert am selben Frame vor Verarbeitung des Eingangssamples.
5. Berechne die Stufenparameter gemäß gewählter Frequenzsemantik und führe den Filter mit seiner bisherigen
   Historie fort. Die Ausgangsauswahl folgt erst nach der gemeinsamen Zustandsberechnung.

Bei Ereignis an Frame 70 und Raster 0, 48, 96 nimmt der direkte Steuerpfad den neuen Wert bei 70 an.
Der nächste reguläre Rasterpunkt bleibt 96. Eine freie Steuerquelle, die erst bei 96 erneut abgetastet
wird, kann eine Änderung ab 70 mit einer Verzögerung von 26 Frames melden. Das Referenzprofil für
die Ereignisgenauigkeit verwendet den direkten Weg. Eine externe Blockteilung bei 70 ändert keine Position.

**Steuerprobe.** Bei 1000 Hz Basisfrequenz und Note 81 ohne weitere Modulation gelten diese Werte.

| Trackingfaktor | Frequenz in Hz |
|---:|---:|
| −1 | 500 |
| 0 | 1000 |
| 0,5 | 1414,213562 |
| 1 | 2000 |
| 2 | 4000 |

Eine zweite Probe bei Faktor eins addiert eine Hüllkurve mit Wert 0,75 und Tiefe zwei Oktaven,
einen bipolaren LFO mit Wert −0,5 und Tiefe eine Oktave sowie −12 Halbtöne Offset auf einem eigenen
Einheitspfad. Daraus folgen $1+1{,}5-0{,}5-1=1$ Oktave und 2000 Hz. Der Prüfer vertauscht die beiden
ersten Modulationswege. Eine Begrenzung nach jedem einzelnen Beitrag könnte einen anderen Wert liefern.

Die Rampenprobe für 1000 bis 2000 Hz in vier Frames verwendet lineare Schritte auf der Oktavachse.
Die Sollfrequenzen lauten 1000, 1189,207115, 1414,213562, 1681,792831 und 2000 Hz einschließlich beider Grenzen.
Bei einer oberen Grenze von 1600 Hz begrenzt das Profil die letzten beiden Werte und weist die Begrenzung
an beiden betroffenen Positionen aus. Die Referenz misst den nominalen Steuerwert vor der Begrenzung und
den tatsächlich verwendeten Verlauf getrennt. Der Signalvergleich nach LH-QA-49 verwendet den wirksamen Verlauf.

##### Gesamtgrenzfrequenz und Stufenfrequenz

Zwei Frequenzmodi bestimmen die Bindung der vierstufigen Transistor- und OTA-Modelle mit Einheitssteigung.
Im Stufenmodus liefert die Matrix direkt $f_p$. Im Modus Gesamtcutoff bezieht sich die Angabe auf den
Kleinsignalpegel relativ zum Gleichanteil. Die Profilkennung enthält den Modus, den Resonanzwert und
die aktive interne Rate. Die Anhebung durch Drive bleibt im Vergleich über die DC-Normierung getrennt.

Für $m$ identische, ungeladene Stufen ohne Rückführung ergibt die Multiplikation der Beträge die Beziehung
zwischen Gesamtgrenze $f_c$ und Stufenfrequenz $f_p$. Die Vorverzerrung bezieht sich auf die Rate $f_i$.

$$
\begin{aligned}
u_c &= \tan(\pi f_c/f_i) \\
g &= \frac{u_c}{\sqrt{2^{1/m}-1}} \\
f_p &= \frac{f_i}{\pi}\arctan(g).
\end{aligned}
$$

Bei 1000 Hz Gesamtgrenze und vier Stufen ergibt sich für 48 kHz intern eine Stufenfrequenz von
2285,056946 Hz. Bei 96 kHz intern sind es 2295,452887 Hz. Der Wechsel der internen Rate erfordert somit
eine erneute Berechnung. Ein unverändert kopierter digitaler Pol würde den Frequenzbezug verschieben.

**Resonanzkorrektur.** Für die vier Einheitsstufen mit $0\le k_{\mathrm{Res}}<4$ bildet der Prüfer die
normierte geschlossene Antwort für die dimensionslose Frequenz $u$. Er setzt die abfallende Flanke nach
dem Resonanzmaximum als Gesamtgrenze fest.

$$
\begin{aligned}
H_{\mathrm{rel}}(u)&=\frac{1+k_{\mathrm{Res}}}{(1+i u)^4+k_{\mathrm{Res}}} \\
P(z)&=(1-6z+z^2+k_{\mathrm{Res}})^2+16z(1-z)^2-2(1+k_{\mathrm{Res}})^2,
\qquad z=u^2.
\end{aligned}
$$

Die Planung bestimmt die positive Nullstelle $z$ mit Vorzeichenwechsel von negativ nach positiv.
Zur Bestimmung der monotonen Abschnitte sortiert sie die positiven reellen Nullstellen der Ableitung
von $P$ und ergänzt null sowie die obere Grenze 16. Sie halbiert das letzte passende Intervall 48-mal.
Ein exakter Treffer beendet die Halbierung sofort. Fehlt eine gültige Klammer, scheitert die Planung.
Mit $g=u_c/\sqrt{z}$ ergibt sich die Stufenbindung vor dem Rendering. Für Resonanz null stimmen beide
Rechenwege überein. Das Profil speichert die Lösung je konstanter Resonanz und prüft beim Ratenwechsel
die neue Zuordnung. Für schnelle Resonanzmodulation dient die direkte Auswertung als unabhängige Kontrolle
der verwendeten Tabelle. Ihre maximal zulässige Frequenzabweichung folgt LH-QA-49.

**Prüfraster bei 48 kHz.** Für eine vorgegebene Gesamtgrenze von 1000 Hz und vier Stufen ergibt
die direkte Lösung der Betragsgleichung die folgenden Werte. Die Messung erfolgt in der Linearisierung
am Ursprung. Die letzte Spalte enthält die tatsächlich zu bindende Stufenfrequenz.

| Rückführung | Normierte Frequenz an der abfallenden Grenze | Stufenfrequenz in Hz |
|---:|---:|---:|
| 0 | 0,434979442 | 2285,056946 |
| 1 | 0,977901512 | 1022,531193 |
| 2 | 1,207353780 | 828,628972 |
| 3,8 | 1,428388298 | 700,599674 |

Der unabhängige Prüfer setzt die aus der letzten Spalte zurückgerechnete Stufenfrequenz in die komplexe
Antwort ein. Am Sollpunkt muss das Quadrat des normierten Betrags 0,5 betragen. Er misst die beiden
Nachbarn mit einer Frequenzabstufung von einem Hz. Unterhalb liegt der Betrag höher, oberhalb niedriger.
Damit erkennt die Kontrolle auch eine Verwechslung der beiden Flanken eines Resonanzmaximums.

Bei gewollter Selbstoszillation bezeichnet die Frequenz des Kontrollprofils ausdrücklich $f_p$.
Eine stationäre DC-Normierung des instabilen linearen Ursprungs wäre dort fachlich unzulässig.
Für die Diodenleiter mit Nachbarlasten berechnet die Prüfroutine die Kleinsignalantwort aus der vollständigen
Stufenbilanz bei derselben digitalen Frequenz. Die vereinfachte Produktgleichung gilt nur für die oben
benannten Profile. Das Prüfprotokoll nennt Frequenzmodus und Arbeitsbereich für jeden Vergleich.

#### LH-FA-86.a — Serielle und parallele Filtertopologien

Der lineare Referenzrechner multipliziert komplexe Antworten in Serie und addiert sie parallel mit
vorzeichenbehafteten Gewichten und den Phasen ihrer Laufzeiten. Ein Bypass führt den ausgerichteten Eingang.
Bei Auslöschung greift die absolute Toleranz aus LH-QA-50. Für nichtlineare Stufen vergleicht der Prüfer
gerenderte Signale bei gleichem Anfangszustand.

### Inverse Filteranalyse

#### LH-FA-87.a — Inverse Filterparameteranalyse mit Referenzsignal

##### Übertragung aus dem Kreuzspektrum

$$
H = \frac{\mathbb{E}[Y\,\overline{X}]}{\mathbb{E}[|X|^2]}
$$

Der Paarmodus prüft Zeitbezug und Anregung vor der Schätzung. In beobachtbaren Bändern liefert der Quotient
die lineare Antwort. Die Mittelung verwendet dieselben Ausschnitte für Eingang $X$ und Ausgang $Y$.
Der Balken kennzeichnet die komplexe Konjugation. Die Laufzeit
folgt aus Impulsposition und Phasenverlauf. Unangeregte Bänder bleiben maskiert. Zeitvariable und
nichtlineare Profile werden über bekannte Eingänge vorwärts angepasst.

Ein Messpunkt mit fehlender Anregung bleibt auch im Zeitbereichsbericht unsicher. Im linearen Vergleich
werden Phase und Amplitude nur dort gemeinsam geprüft, wo auch die Referenzantwort über der festgesetzten
Gültigkeitsschwelle liegt. Die Laufzeit bleibt ein separater Parameter.

#### LH-FA-88.a — Blinde inverse Filter- und Topologieanalyse

Der Blindmodus erzeugt Quell- und Filterhypothesen mit bis zu drei Stufen einschließlich gemischter Zweige.
Er gruppiert vertauschbare lineare Kaskaden und austauschbare Quellfärbungen nach beobachtbarer Antwort. Die
drei besten tatsächlich ausgewerteten Kandidaten tragen Score und Suchabdeckung. Bei fehlender Anregung
entfällt die eindeutige Familienbehauptung.

#### LH-FA-89.a — Adaptive Filterrekonstruktion und Parameterverläufe

Die Verfeinerung rendert stückweise definierte Cutoff-, Drive-, Resonanz- und Hüllkurvenverläufe gegen
dieselbe Beobachtung. Das Prüfraster aus LH-QA-53 wertet identifizierbare Abschnitte im Abstand von 10 ms
aus. Divergente Schritte lassen das beste Patchfragment samt Residuum verfügbar. Bei gelieferter
Kompensation begrenzt das Profil den Korrekturgain und kennzeichnet spektrale Nullstellen.

Die Bewertung nutzt für jeden gültigen Verlauf den Median der relativen Cutoff-Abweichung. Bei den übrigen
Zielparametern werden absolute Abweichungen vom jeweiligen Soll ausgewertet. Das Prüfprofil trennt bekannte
Anregung und blinden Eingang. Eine gelieferte Korrektur startet mit maximal +12 dB normierter Verstärkung
und bleibt bei nicht invertierbaren Stellen begrenzt.

### Transformationen und Grundoperationen

#### LH-FA-90.a — Fourier- und Zeit-Frequenz-Transformation · Muss

Das Profil trägt Fenster, Hop, Transformationslänge, Randauffüllung und gültige Originalframezahl gemeinsam
mit den komplexen Koeffizienten.

##### Diskrete Fourier-Transformation und Inverse

$$
\begin{aligned}
X[k] &= \sum_{n=0}^{N-1} x[n] e^{-2\pi i kn/N} \\
x[n] &= \frac{1}{N}\sum_{k=0}^{N-1} X[k] e^{2\pi i kn/N}
\end{aligned}
$$

$N$ ist die Transformationslänge. Für reelle Eingabe sind DC und ein vorhandener Nyquistwert reell.
Die lokale Phase bezieht sich auf den Fensterbeginn.

##### Periodisches Hann-Fenster

$$
w[n]=\frac{1-\cos(2\pi n/N)}{2}, \qquad 0\le n<N
$$

Das invertierbare STFT-Referenzprofil verwendet $N=2048$ und einen Hop von 512 Frames.
Das erste Fenster ist um Frame null zentriert. Die Analyse ergänzt außerhalb der Aufnahme Nullen und
verarbeitet Rasterzentren bis zur aufgerundeten Hop-Grenze am Ende. Leere Eingabe bleibt leer. Die Inverse
multipliziert mit demselben Fenster, addiert die Überlappungen und dividiert je Frame durch die Summe der
Fensterquadrate. Ungedeckte gültige Frames verhindern den inversen Lauf. Nach Entfernen des Paddings bleibt
exakt die Originalframezahl. Der Vergleich nach LH-QA-55 erfolgt ohne nachträgliche Zeitkorrektur.

Für reelle Eingabe übernimmt die komplexe Rücktransformation die konjugiert ergänzten Koeffizienten. Eine
reelle Ausgabe setzt ein hermitesches Spektrum voraus. Ein ungültiges Raster mit Hop null oder ein nicht
invertierbares Fensterprofil liefert vor der inversen Verarbeitung eine Konfigurationsdiagnose.

##### Fourier-Prüfwerte für Vorzeichen und Skalierung

Die folgenden Eingaben verwenden vier Frames ohne Fenstergewichtung oder Auffüllung. Der Vergleich prüft
die komplexen Werte vor der einseitigen Amplitudenskalierung aus LH-FA-04.a.

| Eingabe in Framefolge | Erwartete DFT in Binfolge | Geprüfte Eigenschaft |
|---|---|---|
| $(1,0,0,0)$ | $(1,1,1,1)$ | Unskalierte Vorwärtstransformation |
| $(0,1,0,0)$ | $(1,-i,-1,i)$ | Negatives Vorzeichen im Exponenten |
| $(1,1,1,1)$ | $(4,0,0,0)$ | Gleichanteil und Fenstersumme |
| $(1,-1,1,-1)$ | $(0,0,4,0)$ | Nyquist-Komponente bei gerader Länge |

Die inverse Transformation jedes Sollspektrums liefert die ursprüngliche Eingabe. Ein bloßer Roundtrip
könnte zwei vertauschte Vorzeichen oder zwei sich aufhebende Skalierungsfehler verdecken.
Bei der zweiten Probe besitzt der erste positive Bin die Phase von $-\pi/2$. Eine reine Betragsprüfung
kann die Position des Einheitsimpulses nicht unterscheiden.

#### LH-FA-91.a — Musikalische und mehrskalige Transformationen · Soll

Das CQT-Profil verwendet $B$ Bänder je Oktave. Die Bandmitten ab der unteren Frequenz $f_{\min}$ sind

$$
f_k=f_{\min}\,2^{k/B}.
$$

Die Inverse verwendet die zum
Analyseprofil gehörigen dualen Fenster einschließlich Randbändern. Fehlende Abdeckung markiert das Profil
als rein analytisch. Das Haar-Profil bildet orthonormale Summen und Differenzen benachbarter Frames. Eine
ungerade Restlänge wird je Ebene festgehalten und beim Rückweg wiederhergestellt.

#### LH-FA-92.a — Hilbert-, Korrelations- und Cepstrumanalyse · Muss

##### Analytisches Signal und Hilbert-Maske

Die Blockreferenz verwendet die DFT-Konvention aus LH-FA-90.a für $N>0$ reelle Samples.
Die Maske $H_N$ wirkt auf das vollständige komplexe Spektrum $X$ in natürlicher Binreihenfolge.

$$
H_N[k]=
\begin{cases}
1 & k=0 \\
2 & 1\le k\le \lfloor(N-1)/2\rfloor \\
1 & N\text{ gerade und }k=N/2 \\
0 & \text{sonst}
\end{cases}
$$

$$
z[n]=\operatorname{IDFT}\!\left(H_N X\right)[n],
\qquad x[n]=\operatorname{Re}z[n],
\qquad \mathcal H\{x\}[n]=\operatorname{Im}z[n].
$$

Die Multiplikation erfolgt binweise. Die Inverse liefert komplexe Samples. Die Maske bezieht sich auf die
Transformationslänge des Referenzausschnitts. Bei Wechsel der Übergabeblockgröße bleibt der Ausschnitt gleich.
Eine leere Eingabe liefert leere Werte und Masken.

| Länge | Gewichte ab Bin 0 | Kontrollpunkt |
|---:|---|---|
| 1 | (1) | Nur Gleichanteil |
| 2 | (1, 1) | Gleichanteil und Nyquist |
| 8 | (1, 2, 2, 2, 1, 0, 0, 0) | Bin 4 bleibt einfach |
| 9 | (1, 2, 2, 2, 2, 0, 0, 0, 0) | Bin 4 erhält den Faktor zwei |

**Vorzeichenprobe.** Für den reellen Vektor $(1,0,-1,0)$ ist $z=(1,i,-1,-i)$.
Die Imaginärteile bilden die positiv orientierte Sinusfolge. Die Hüllkurve ist an allen vier Stellen eins.
Die Folge $(1,-1,1,-1)$ bleibt dagegen rein reell und unverändert. Eine Verdopplung von Nyquist
würde ihren Betrag fälschlich auf zwei anheben.

##### Phase und Momentanfrequenz

$$
\begin{aligned}
A[n] &= |z[n]| \\
\varphi[n] &= \arg z[n] \\
\Delta\varphi[n] &= \arg\!\left(z[n]\,\overline{z[n-1]}\right) \\
f_{\mathrm{inst}}[n] &= \frac{f_s}{2\pi}\Delta\varphi[n]
\end{aligned}
$$

Die Phase steht in Radiant im Hauptintervall $(-\pi,\pi]$. Die Frequenz in Hz gehört zum rechten Frame
des Paares. Für die entfaltete Phase summiert die Auswertung die gültigen Schritte ab dem ersten gültigen
Phasenwert eines zusammenhängenden Abschnitts. Ein Übergang von 179° nach −179° liefert einen Schritt von +2°.
Bei 48 kHz entspricht dieser Schritt rund 266,67 Hz.

| Zustand am Frame n | Hüllkurve | Phase | Momentanfrequenz |
|---|---|---|---|
| Analytischer Betrag null | Gültige Null | Unbestimmt | Unbestimmt |
| Erster gültiger Wert nach Start, Lücke oder Nullbetrag | Betrag | Neuer Hauptwert | Unbestimmt |
| Zwei benachbarte gültige Werte im selben Abschnitt | Betrag | Gültig | Aus der Phasendifferenz |
| Ende eines Übergabeblocks mit gültigem Anschluss | Betrag | Fortlaufend | Vorwert aus demselben Abschnitt verwenden |

Die Referenz prüft den Betrag des komplexen Signals. Ein Nulldurchgang des reellen Eingangs kann mit
einem gültigen Imaginärteil zusammenfallen. Die Maskierung erfolgt vor jeder Phasenauswertung.
Fehlende Phase und Frequenz erhalten getrennte Gültigkeitsfelder gemäß SPEC-003. Das Modul erhält die
zuletzt gültige komplexe Probe nur bis zur nächsten Unterbrechung der Evidenz.

**Maskenprobe.** Die Eingabe $(2,0,0,0)$ ergibt $z=(2,i,0,-i)$. Die folgende Tabelle gilt bei 48 kHz.

| Frame | Betrag in FS | Phase in Radiant | Momentanfrequenz in Hz |
|---:|---:|---:|---:|
| 0 | 2 | 0 | unbestimmt |
| 1 | 1 | $\pi/2$ | 12 000 |
| 2 | 0 | unbestimmt | unbestimmt |
| 3 | 1 | $-\pi/2$ | unbestimmt |

Der letzte Frame beginnt einen neuen Phasenverlauf. Eine Differenz zwischen Frame 1 und Frame 3 würde
die Nullstelle überbrücken. Bei vollständiger Stille bleiben alle Beträge null und beide Masken zeigen
an jeder Position ungültig. Der Abnahmevergleich prüft die Masken getrennt vom RMS-Fehler aus LH-QA-56.

##### Hüllkurve und Amplitudenmodulation

Für einen reinen Kosinusträger und eine reelle Amplitudenfunktion $a(t)$ gilt bei strikter spektraler
Trennung nach Bedrosian die folgende Identität. Das Spektrum von $a$ liegt vollständig unterhalb der
Trägerfrequenz $f_c$ im Betrag. Im diskreten Kontrollfall bleiben alle Seitenbänder unter Nyquist.

$$
x(t)=a(t)\cos(2\pi f_c t)
\quad\Longrightarrow\quad
z(t)=a(t)e^{2\pi i f_c t},
\qquad |z(t)|=|a(t)|.
$$

Für eine nichtnegative Modulation stimmt der Betrag mit $a(t)$ überein. Bei einem Vorzeichenwechsel verliert
der Betrag das Vorzeichen. Bei überlappenden Spektren kann schon die Trennung von Modulator und Träger
scheitern. Die Anwendung als Effektmerkmal folgt der Gegenprobe aus LH-FA-18.a.

##### Normierte Korrelation

Die normierte Korrelation nutzt die Menge $I_k$ aller gültigen Paare beim Lag $k$. Bei positiven Normen gilt

$$
\rho[k]=\frac{\sum_{n\in I_k}x[n]y[n+k]}
{\sqrt{\sum_{n\in I_k}x[n]^2}\,\sqrt{\sum_{n\in I_k}y[n+k]^2}}.
$$
Für $N$ und $M$ Samples umfasst ein Lag $k$ genau die ganzen $n$ mit $0\le n<N$ und $0\le n+k<M$.
Beide Normen verwenden ausschließlich diese Paare. Das Ergebnis je Lag trägt k, Paarzahl und Status.

| Bedingung in Prüfpriorität | Status | Wert |
|---|---|---|
| Keine Paare | keine Überdeckung | null (JSON) |
| Mindestens eine Norm ist null | Nullnorm | null (JSON) |
| Beide Normen positiv | gültig | Quotient, auf [−1, 1] begrenzt |

**Verzögerungsschätzung.** Die vollständige Korrelationsfolge bleibt einschließlich Randwerten verfügbar.

##### Mindestüberdeckung

Für die Suche legt das Profil vor der Messung ein inklusives Lagintervall und eine Mindestpaarzahl fest.
Ohne Einschränkung gilt $[1-N,M-1]$ für nichtleere Eingaben. Die Standarduntergrenze beträgt

$$
P_{\min}=\max\!\left(2,\left\lceil\frac{\min(N,M)}{2}\right\rceil\right).
$$

Eine strengere Profilgrenze hat Vorrang. Bei leerer Eingabe fehlt die Schätzung.
Nur gültige Lags im Suchintervall mit ausreichender Paarzahl nehmen an der Maximumsuche teil.
Bei Gleichstand gewinnt der kleinste Betrag von k,
danach das kleinere k. Ohne gültigen Lag fehlt die Verzögerung. (0, 0) gegen (1, 0) liefert bei k = 0
zwei Paare und Nullnorm. (1, 0) gegen (0, 1) liefert bei k = 0 den gültigen Wert 0 und bei k = 1 den Wert 1.

Für x = (1, 2, 3, 4) und y = (1, 2, 3, 3,99) bleiben die Randwerte bei ±3 sichtbar, aber mit je
einem Paar außerhalb der Suche. Das Maximum liegt bei 0. Bei nur einem Sample pro Signal bleibt der
Koeffizient bei positiven Normen berechenbar, die Verzögerung unbestimmt. Das Ergebnis enthält Suchgrenzen,
Paarzahl des Gewinners und die minimale Überdeckung.

Das reelle Cepstrum invertiert den logarithmierten Betrag mit Profiluntergrenze, Quefrenz ist n/fs in Sekunden.

#### LH-FA-93.a — Faltung und lange Impulsantworten · Muss

Für jeden Ausgang summiert der Operator die linearen Faltungen aller zugeordneten Eingangskanäle mit ihren
jeweiligen Impulsantworten. Partitionen tragen den Zeitversatz des ersten IR-Frames. Überlappungen werden
addiert und der Rest bei EOF einmal ausgegeben. Für positive Längen N und M entstehen N+M−1 Frames, bei
leerem Operanden null. Ein Einheitsimpuls dient als Ausrichtungsprobe.

#### LH-FA-94.a — Allgemeines FIR-/IIR-Filterdesign und Filterbänke · Muss

Das Entwurfsprofil erzeugt linearphasige FIR-Koeffizienten durch gewichtete Approximation und IIR-Abschnitte
aus transformierten Prototypen. Der Import normiert den führenden Nennerkoeffizienten und prüft Polradien
vor Aktivierung. Der Export enthält Rate, Koeffizientenreihenfolge und Verzögerung. Im rekonstruierbaren
Profil bilden 2–8 Bänder durch Differenzen benachbarter laufzeitgleicher Tiefpässe und einen komplementären
Rest die verzögerte Eingangssumme.

##### Rekonstruktion der Filterbank

$$
\begin{aligned}
H_1 &= T_1 \\
H_i &= T_i-T_{i-1}, \qquad 2\le i<B \\
H_B &= D-T_{B-1} \\
\sum_{i=1}^{B}H_i &= D
\end{aligned}
$$

Bei $B$ Bändern sind die $T_i$ Tiefpässe und $D$ die gemeinsame Verzögerung.
Bei zwei Bändern gilt direkt $T_1+(D-T_1)=D$. Die Messung erfolgt ohne nachträgliche Verstärkungskorrektur.

##### Differenzengleichung des normierten Filters

$$
y[n] = \sum_{k=0}^{M} b_k x[n-k] - \sum_{k=1}^{N} a_k y[n-k]
$$

$x$ bezeichnet den Eingang, $y$ den Ausgang. Die Zählerkoeffizienten $b_k$ und die Nennerkoeffizienten $a_k$
stehen in aufsteigender Verzögerungsordnung. Nach Normierung gilt $a_0=1$.

Die Koeffizientenprüfung erfasst auch
nicht endliche Werte und den Fall $a_0=0$ vor der Normierung.

##### Entwurfsauftrag und Frequenzgrenzen

Das lineare Tiefpass-Vergleichsprofil hat eine Rate von 48 kHz, eine Durchlasskante $f_p=4000$ Hz und
eine Sperrkante $f_b=8000$ Hz. Das Übergangsband ist offen. Beide Kanten selbst zählen zum jeweiligen
Messband. Der Entwurf verwendet die Kreisfrequenz $\omega=2\pi f/f_s$ in Radiant je Frame.
Das Profil nennt Durchlasswelligkeit 0,5 dB und Sperrdämpfung 60 dB relativ zu eins.
Der Nenngain bei DC ist eins. Für die Freigabe gelten beide Prüfungen gleichzeitig.

$$
\begin{aligned}
A_p &=20\log_{10}\!\left(
\frac{\max_{0\le f\le f_p}|H(f)|}{\min_{0\le f\le f_p}|H(f)|}\right) \le 0{,}5\,\mathrm{dB} \\
A_b &=-20\log_{10}\!\left(\max_{f_b\le f\le f_s/2}|H(f)|\right) \ge 60\,\mathrm{dB}
\end{aligned}
$$

Ein Durchlassminimum null verletzt die erste Grenze. Bei exakt verschwindendem Sperrmaximum trägt das
Protokoll den Status „vollständig unterdrückt“. Die Prüfung vergleicht direkt mit der linearen Grenze
$10^{-3}$. Laufzeitdiagnosen speichern hierfür keine unendliche Zahl.

Die Planung prüft $0<f_p<f_b<f_s/2$, positive endliche Toleranzen und die maximal zulässige Länge oder
Ordnung. Das Prüfprofil bindet alle Werte vor dem Lauf. Eine unzulässige Eingabe liefert SPEC-011.
Ein erschöpftes Entwurfsbudget liefert SPEC-014 samt zuletzt geprüfter Länge und verfehlter Messgröße.

##### FIR-Entwurf mit gewichteter Fehlerenergie

Die Referenz prüft ungerade Längen $L=2M+1$ aufsteigend ab drei bis einschließlich 255.
Die Impulsantwort ist symmetrisch. Das lineare Phasenglied enthält $M$ Frames Gruppenlaufzeit.
Die reelle Amplitudenfunktion $A$ besitzt pro Ordnung genau einen freien Kosinuskoeffizienten.

$$
\begin{aligned}
H(e^{i\omega}) &= e^{-iM\omega} A(\omega) \\
A(\omega) &= \sum_{j=0}^{M} c_j \cos(j\omega) \\
h[M] &= c_0, \qquad h[M-j]=h[M+j]=\frac{c_j}{2},\quad 1\le j\le M
\end{aligned}
$$

Das Profil gewichtet den Fehler im Sperrband vor dem Quadrieren mit 25 und den im Durchlassband mit eins.
Die Zielfunktion integriert beide Bereiche unabhängig vom Raster der nachfolgenden Abnahme.
Für die beiden Kreisfrequenzen $\omega_p$ und $\omega_b$ gilt

$$
J_{\mathrm{FIR}} =
\int_0^{\omega_p}(A(\omega)-1)^2\,\mathrm d\omega
+625\int_{\omega_b}^{\pi}A(\omega)^2\,\mathrm d\omega.
$$

**Koeffizientenbildung.** Die Hilfsfunktion $U_j$ integriert die jeweilige Kosinusfunktion von null bis $w$.
Die gerade Symmetrie des Kosinus erlaubt negative Differenzindizes.
Für Zeilen und Spalten $0\le i,j\le M$ entsteht das System $Gc=b$.

$$
\begin{aligned}
U_j(w)&=\begin{cases}w & j=0 \\ \sin(jw)/j & j\ne 0\end{cases} \\
V_j&=U_j(\omega_p)+625\left(U_j(\pi)-U_j(\omega_b)\right) \\
G_{ij}&=\frac{V_{i-j}+V_{i+j}}{2}, \qquad b_i=U_i(\omega_p)
\end{aligned}
$$

Der Referenzentwurf löst das symmetrische System durch Cholesky-Zerlegung und zwei Dreieckslösungen.
Bei nichtpositivem Pivot oder nicht endlichen Zwischenergebnissen scheitert die numerische Prüfung.
Anschließend normiert er alle $c_j$ durch ihre gemeinsame Summe für DC-Gain eins. Eine verschwindende
oder nicht endliche Summe verhindert die Freigabe. Die Auswahl übernimmt die erste bestandene Länge.

**Unabhängige Messung.** Die Kontrolle wertet die tatsächlich exportierten Taps durch direkte komplexe
Summation bei $f_j=j f_s/49152$ für $0\le j\le24576$ aus. Das entspricht einer Schrittweite von
0,9765625 Hz. Beide Kanten sind enthalten. Bei anderen Profilraten ergänzt die Kontrolle beide Bandkanten
explizit. Für die Prüfung eines kontinuierlichen Maximums ergänzt sie alle inneren Extrema aus den Nullstellen
der Ableitung der reellen Amplitudenfunktion. Im Durchlass prüft sie zusätzlich Nullstellen von $A$.
Der Bericht unterscheidet Rasterwerte und die abschließende Prüfung der Extrema.

| Kontrollgröße bei 48 kHz | Erwarteter Wert im Referenzentwurf |
|---|---:|
| Erste geeignete Länge | 37 Taps |
| Ordnung und Gruppenlaufzeit | 36 und 18 Frames bzw. 0,375 ms |
| Mittlerer Tap | 0,233358601613 |
| Je erster Nachbar der Mitte | 0,211816426905 |
| Je zweiter Nachbar der Mitte | 0,154853774343 |
| Durchlasswelligkeit auf dem Prüfraster | rund 0,252512 dB |
| Sperrdämpfung auf dem Prüfraster | rund 61,652335 dB |

Die gerundeten Kontrollwerte dienen der Diagnose. Für die Berechnung des Gesamtgangs verwendet der Prüfer
alle exportierten Koeffizienten mit ihrer tatsächlichen Präzision.
Ein Impuls ab Frame null liefert zuerst $h[0]$, den mittleren Tap an Frame 18 und den letzten an Frame 36.

##### Butterworth-Entwurf aus zwei Bandkanten

Der freie IIR-Entwurf nach LH-FA-94.a bestimmt die erforderliche Ordnung aus den beiden Pegelgrenzen.
Die Syntheseprofile LH-FA-79.a mit fest bestellter Ordnung zwei bis vier behalten ihre eigene Vorgabe.
Für die Durchlassgrenze $A_p$ und die Sperrdämpfung $A_b$ in dB rechnet der Entwurf beide Frequenzen vor.

$$
\begin{aligned}
u_p&=\tan(\pi f_p/f_s), \qquad u_b=\tan(\pi f_b/f_s) \\
N&=\left\lceil
\frac{\ln\!\left((10^{A_b/10}-1)/(10^{A_p/10}-1)\right)}
{2\ln(u_b/u_p)}
\right\rceil \\
u_c&=\frac{u_p}{(10^{A_p/10}-1)^{1/(2N)}}, \qquad
f_c=\frac{f_s}{\pi}\arctan(u_c)
\end{aligned}
$$

Die Referenz verwendet die niedrigste positive Ordnung, die die Vorgaben erfüllt.
Eine zu niedrige freigegebene Maximalordnung verhindert die Bindung. Der Entwurf kontrolliert die Grenzen
nochmals am fertigen Filter. Für die konjugierten Pole der linken Halbebene gilt

$$
p_j=u_c\exp\!\left(i\pi\frac{2j+N+1}{2N}\right),
\qquad z_j=\frac{1+p_j}{1-p_j}, \qquad 0\le j<N.
$$

Ein konjugiertes Paar mit digitalem Pol $z_j$ bildet den Nenner $(1,-2\operatorname{Re}z_j,|z_j|^2)$
und den Zähler $(1,2,1)$. Ein verbleibender reeller Pol bildet den Nenner $(1,-z_j)$ und den Zähler $(1,1)$.
Jede Sektion multipliziert ihren Zähler mit dem Quotienten aus Nennersumme und Zählersumme.
Die Sektionen laufen in aufsteigender Folge der Polradien. Bei gleichen Radien entscheidet der positive Polwinkel.

**Kontrollfall.** Das 4-/8-kHz-Profil bei 48 kHz liefert Ordnung 11, fünf Zweiersektionen und eine Einzelstufe.
Die gemeinsame Grenzfrequenz beträgt rund 4380,6253 Hz. Die unabhängige Kontrolle verwendet anstelle der
rekursiven Ausführung die direkte Dämpfung in dB.

$$
A(f)=10\log_{10}\!\left(1+\left(\frac{\tan(\pi f/f_s)}{u_c}\right)^{2N}\right).
$$

Bei 4 kHz ergeben sich 0,5 dB, bei 8 kHz rund 64,20938 dB. Bei Nyquist gilt der Grenzwert der Übertragung null.
Im Gegensatz zum symmetrischen FIR trägt der IIR-Export eine frequenzabhängige Gruppenlaufzeit.
Der Bericht nennt Referenzfrequenz und Laufzeit je Messpunkt in Frames.

##### Sektionen, Import und Wiederaufnahme

Pro Zweiersektion führt die transponierte Direktform II zwei getrennte Zustände $s_1,s_2$ je Kanal.
Der Renderer bildet die beiden neuen Werte aus demselben alten Zustand. Die folgende Sektion erhält den
aktuellen Ausgang der vorigen Sektion.

$$
\begin{aligned}
y &= b_0 x+s_1 \\
s'_1 &= b_1x-a_1 y+s_2 \\
s'_2 &= b_2x-a_2 y
\end{aligned}
$$

Bei einer Einzelstufe entfallen der zweite Zustand und die Koeffizienten zweiter Ordnung.
Der Import teilt sämtliche Koeffizienten einer Sektion durch ihren ursprünglichen führenden Nennerwert.
Die Stabilitätsprüfung verwendet die tatsächlich im Zielprofil gespeicherten Koeffizienten.
Jeder Pol benötigt Betrag kleiner eins. Auch ein Pol auf dem Einheitskreis verhindert die Aktivierung.

**Rückleseprobe.** Der Import erhält Zähler (1,1) und Nenner (2,−1). Nach der Normierung lauten die Vektoren
(0,5 und 0,5) sowie (1 und −0,5). Für eine Impulsanregung aus Ruhe sind die ersten vier Ausgaben
0,5, 0,75, 0,375 und 0,1875. Eine Blockteilung nach dem zweiten Frame muss mit dem gespeicherten Zustand
0,375 fortsetzen. Der Gegenfall (2,−2) im Nenner erzeugt einen Pol bei eins und scheitert vor dem Zustandswechsel.

**Filterbankprobe.** Für drei Bänder mit identisch verzögerten Tiefpässen wählt die Probe als Impulsantworten
$(1,2,1)/4$ und $(0,1,0)$. Die gemeinsame Verzögerung beträgt einen Frame. Der erste Zweig liefert
$(1,2,1)/4$, der zweite $(-1,2,-1)/4$ und der dritte null. Die Summe ist $(0,1,0)$.
Die Probe prüft die Summenregel aus LH-FA-94.a auch mit einem stummen Zweig.
Für die Abnahme kommen die getrennten realen Bandprofile mit zwei bis acht Bändern gemäß LH-QA-56 hinzu.

#### LH-FA-95.a — Resampling und Fractional Delay · Muss

Für Ausgangsframe j bestimmt die Position $j f_{\mathrm{in}}/f_{\mathrm{out}}$ den Eingangsnachbarn und den gebrochenen
Phasenanteil. Ein bandbegrenztes Interpolationsfilter berücksichtigt die kleinere Nyquistfrequenz. Rationale
Verhältnisse nutzen einen ganzzahligen Phasenzähler, andere einen fortlaufenden Phasenakkumulator. Der
Restzustand überlebt Blockwechsel. Bei gleicher Rate und Nullversatz greift der direkte Pfad. Negative
Verzögerung benötigt ausgewiesenen Vorlauf.

Das Fractional-Delay-Profil wertet für einen positiven Versatz δ die um δ Frames frühere Eingangsposition
mit demselben Bandfilter aus. Die Impulsreferenz prüft den ausgewiesenen ganzzahligen Anteil separat von der
Phasensteigung im Messband. Die Ziellänge beträgt bei reiner Ratenumsetzung die auf den nächsten Frame
gerundete skalierte Gesamtlänge.

**Gemeinsame Zeitabbildung für LH-FA-62, LH-FA-95, LH-FA-117, LH-FA-118, LH-FA-148 und LH-FA-153.**
##### Rundung und Zielgrenze beim Ratenwechsel

$$
\begin{aligned}
R(x) &= \left\lfloor x+\frac{1}{2}\right\rfloor, \qquad x\ge 0 \\
B(n) &= R\!\left(n\,\frac{f_{\mathrm{out}}}{f_{\mathrm{in}}}\right)
\end{aligned}
$$

$B(n)$ bildet die Eingabegrenze $n$ bei ganzzahligen Raten auf die Zielachse ab.
Für Quotient $q$ und Rest $r$ der ganzzahligen Division erhöht
die Umsetzung q genau dann um eins, wenn $r\ge f_{\mathrm{in}}-r$. Zwischenprodukte werden vor Überlauf geschützt.
Die Rundung betrifft diskrete Grenzen. Der Interpolator behält seine gebrochene Leseposition.

Das Intervall [a,b) liefert $B(b)-B(a)$ Nutzframes. Für 48 auf 24 kHz und Grenzen 0, 63 und 129
entstehen 0, 32 und 65 als Zielgrenzen, also 32 und 33 Frames. Ein einzelner Block liefert ebenfalls 65.
Die letzte Grenze gilt auch beim Abschluss. Filterhistorie wird einmal entleert, zusätzliche Filterwerte
außerhalb der Nutzlänge sind getrennt auszuweisen. Bei einem leeren Zielintervall bleiben Phase und
ausstehende Ereignisse erhalten. Mehrere Ereignisse am selben Zielframe behalten ihre ursprüngliche
zeitliche Reihenfolge und bei gleicher Zeit die Reihenfolge aus LH-FA-69.a.

#### LH-FA-96.a — Quantisierung, Dither, Noise Shaping und DC-Korrektur · Soll

Die DC-Messung bildet den Mittelwert je Kanal des gewählten Intervalls. Bei aktivierter Korrektur wird
dieser vor der Quantisierung abgezogen. Das TPDF-Profil addiert die Differenz zweier unabhängiger
gleichverteilter Zufallswerte in LSB. Noise Shaping führt den profiliert gefilterten Quantisierungsfehler
zurück. Ein neutraler Floatpfad umgeht alle drei Stufen. Seed und Übersteuerungsstatus begleiten die
Ausgabe.

### Klangmerkmale und Trennung

#### LH-FA-97.a — Oberton-, Inharmonizitätsanalyse und Partial Tracking · Muss

Eine Zuordnung mit Kosten für Frequenz-, Phasen- und Pegelsprünge verbindet Peaks benachbarter Fenster. Je
Spur erscheinen ID, Intervall, Frequenz, Pegel, gültige Phase und Abweichung vom Sollpartial.

$$
\Delta_{\mathrm{Cent}}=1200\log_2\!\left(\frac{f_{\mathrm{partial}}}{k f_0}\right)
$$

$k$ ist die Ordnung des Teiltons zur Grundfrequenz $f_0$.
Kreuzungen mit gleichwertigen Zuordnungen bleiben mehrdeutig. In den 100-ms-Fenstern nach LH-QA-58
zählt jeder Referenzpartial höchstens einmal.

#### LH-FA-98.a — Formant-, LPC- und spektrale Hüllkurvenanalyse · Muss

Die Analyse löst die normalisierten Autokorrelationsgleichungen per Levinson-Durbin und prüft die
Reflexionskoeffizienten auf Betrag kleiner eins. Für einen komplexen Pol p liefern Winkel und Radius die
Resonanzfrequenz und die Bandbreite in Hz.

$$
B=-\frac{f_s}{\pi}\ln |p|
$$

Schwach angeregte Formanten bleiben maskiert. Stille
liefert keine belastbare Schätzung. Instabile Modelle werden zur Rücksynthese abgewiesen.

Die LPC-Ordnung ist kleiner als die Zahl der gültigen Beobachtungen. Die Modellantwort $1/A(z)$ liefert die
spektrale Hülle auf dem Frequenzraster. Die ersten drei belegbaren Formanten werden aufsteigend ausgegeben.
Ein unzureichend angeregter Resonanzbereich trägt einen eigenen Grund.

Die Hüllkurve des Referenzprofils wird aus der stabilen Vorhersageantwort je Kanal berechnet. Für die drei
ersten identifizierbaren Resonanzen liefert der Bericht Polwinkel, Bandbreite und Evidenz im angeregten
Frequenzbereich. Fehlende Anregung bleibt von einer tatsächlich fehlenden Resonanz unterscheidbar.

#### LH-FA-99.a — Mel-Spektrogramm und MFCC · Soll

##### Mel-Skala

Das Profil projiziert das Leistungsspektrum auf dreieckige Mel-Bänder. Für $f$ in Hz gilt

$$
m(f)=2595\log_{10}\!\left(1+\frac{f}{700}\right).
$$

Das Profil hält
Bandkanten, Flächennormierung, Fenster und Referenzleistung fest. Die orthonormale DCT-II verarbeitet den
natürlichen Logarithmus der auf den Profilboden begrenzten Bandenergien. Bei Stille bleibt der Vektor
endlich. Delta-Werte benötigen ihr eigenes Zeitfenster.

#### LH-FA-100.a — Spektrale Klangmerkmale · Muss

Der Schwerpunkt ist die Summe der mit Leistung gewichteten Frequenzen geteilt durch die Gesamtleistung. Flux
ist die euklidische Distanz aufeinanderfolgender auf Summe eins normierter Leistungsspektren. Flatness teilt
geometrisches durch arithmetisches Mittel, bei einzelnen Nullbins ist das geometrische Mittel null. Bei
Stille bleibt die Normierung unbestimmt. Das erste Fenster besitzt keinen Vorgänger für Flux.

#### LH-FA-101.a — Transienten-, Onset- und harmonisch-perkussive Analyse · Muss

Positive spektrale Änderungen mit lokalem Maximum markieren Einsätze. Die Attackzeit reicht vom Einsatz bis
zum zugeordneten Hüllkurvenmaximum. Zeit- und Frequenzmediane liefern harmonische und perkussive Evidenz.
Nichtnegative Masken teilen die Energie auf beide Klassen und eine Restspur auf. Die Restspur ergänzt die
rücktransformierten Anteile zur Eingangssumme gemäß LH-QA-16. Stationäre Abschnitte lösen keine wiederholten
Einsätze aus.

#### LH-FA-102.a — Rauschprofil- und Modulationsspektrumanalyse · Soll

Das Modul bildet je Band ein robustes Geräuschprofil aus störungsdominierten Fenstern und meldet die
Streuung. Eine feste Referenz friert das Profil ein, ein adaptiver Lauf aktualisiert es nur bei gültiger
Evidenz. Die Modulationsanalyse entfernt den Gleichanteil gültiger Merkmalsfolgen und misst ihren spektralen
Peak über mindestens drei Perioden. Zu kurze Verläufe bleiben unbestimmt.

#### LH-FA-103.a — Klangähnlichkeit und Audio-Fingerprinting · Kann

Lokale Zeit-Frequenz-Peakpaare bilden Schlüssel aus beiden Frequenzindizes und ihrem Zeitabstand. Der
Abgleich zählt übereinstimmende Positionen je lokaler Quell-ID und Versatz. Nur kompatible Profilversionen
sind vergleichbar. Gleichwertige Treffer liefern Alternativen. Die False-Match-Rate verwendet alle vorab
festgelegten Nichttreffer gemäß LH-QA-59.

### Dynamik

#### LH-FA-104.a — Parametrischer Kompressor · Muss

Im Hard-Knee-Profil oberhalb der Schwelle $T$ gilt für den Eingangspegel $L$ und die Ratio $R$

$$
G_{\mathrm{Reduktion}}=(L-T)\left(1-\frac{1}{R}\right)\quad\text{in dB}.
$$

Im
Soft-Knee-Bereich interpoliert ein quadratischer Übergang zwischen beiden Geraden. Der Peak- oder
RMS-Detektor speist Attack, Hold und Release. Die Ausgabe trennt Reduktion und Makeup. Bei Ratio 1:1 und
neutralem Makeup bleibt der Signalweg neutral.

Bei einem stationären Eingang 12 dB über der Schwelle und Ratio 4:1 reduziert das harte Profil den Pegel um
9 dB vor Makeup.

##### Gedächtnisfaktor der Glättung

$$
\alpha =
\begin{cases}
\exp\!\left(-\frac{1}{f_s\tau}\right) & \tau>0 \\
0 & \tau=0
\end{cases}
$$

Die Zeitkonstante $\tau$ steht in Sekunden, die Rate $f_s$ in Hz. Bei null übernimmt der Detektor sofort
den Zielwert. Hold zählt ab dem letzten Überschreiten der Freigabebedingung.

Bei aktivem Hold führt eine erneute Pegelüberschreitung zu einem neuen Start des Halteintervalls. Die
Kennlinienmessung erfolgt nach dem Einschwingen je Pegelstufe und der Zeitvergleich gegen eine getrennt
berechnete Sollkurve. Der Parameterrückschluss erhält die Detektorauswahl ausschließlich im deklarierten
Paarprofil.

#### LH-FA-105.a — Limiter, Expander, Noise Gate und AGC · Soll

Der Limiter begrenzt die benötigte Verstärkung anhand der Samplepeaks. Der Expander erhöht die Absenkung
unterhalb der Schwelle, das Gate nutzt getrennte Öffnungs- und Schließschwellen. Die AGC regelt die
Differenz zwischen Ziel- und gemessenem RMS innerhalb ihrer Gainlimits. Bei Stille wird keine Division durch
null ausgeführt. Inkonsistente Hysterese verhindert den Start.

#### LH-FA-106.a — Multiband-Dynamik und De-Esser · Soll

Der Crossover liefert zwei bis vier phasenbezogene Teilbänder. Dynamik und Bypass verwenden jeweils dieselbe
Pfadverzögerung. Der De-Esser misst das Triggerband und steuert den Zielzweig. Der Vergleich prüft bei
neutraler Einstellung den ausgerichteten Summenfehler und bei Aktivierung Ziel- und Nichtzielpegel getrennt.
Ungeordnete Übergangsfrequenzen sind ungültig.

#### LH-FA-107.a — Transient Shaper · Soll

Die Differenz einer schnellen und einer langsamen Hüllkurve markiert Attack- und Sustain-Bereiche. Getrennte
Gainverläufe bilden den Eingriff je Zeitsegment ab. Ohne erkannten Einsatz bleibt die Attack-Anhebung
inaktiv. Neutrale Parameter ergeben Verstärkung eins. Der Referenzvergleich misst die beiden Segmentpegel
getrennt.

#### LH-FA-108.a — Sidechain und Lookahead · Muss

Ein expliziter Detektorport wählt den externen oder internen Steuerpfad. Lookahead von L Frames verzögert
das Nutzsignal um L Frames gegenüber dem Detektor. Der Bericht weist Trigger, resultierende Gainänderung und
Ausgangszeit getrennt aus. Fehlt die optionale Quelle, gilt nur der deklarierte Ersatzpfad. Ungültige
Zeitachsen werden vor der Verarbeitung abgelehnt.

Zwei auf demselben Eingang ausgelöste Pfade mit 96 und 144 Frames Vorausschau melden bei 48 kHz 2 ms und 3
ms. Der parallele Pfad mit 96 Frames erhält 48 Frames Laufzeitausgleich. Der Triggervergleich nutzt die
ausgewiesene Detektorzeit vor interner Pufferung.

#### LH-FA-109.a — Inverse Dynamikparameteranalyse · Muss

Der Paarmodus bildet bei hinreichendem Eingang den Pegelunterschied zwischen ausgerichtetem Ausgang und
Eingang. Stabile Segmente liefern Schwelle, Ratio, Knee und Makeup, Pegelsprünge die Steuerzeiten. Der
Blindmodus vergleicht Quell- und Detektorhypothesen ohne trockene Spur. Eine nicht angeregte Kennlinie lässt
Ratio und Zeitkonstanten offen. Beide Korpora werden getrennt gemäß LH-QA-61 bewertet.

Im Referenzprofil werden Peak- und RMS-Detektoren getrennt gerendert. Ein Grid über Knee und Hold vergleicht
Gain-Reduction-Kurven bei gleichem Zeitursprung. Hinweise auf einen unbekannten Sidechain werden als
Hypothese ausgewiesen.

#### LH-FA-110.a — Inverse Dynamikbearbeitung · Soll

Die Bearbeitung begrenzt den inversen Gain vor der Anwendung und rendert eine gewünschte neue Dynamikkurve
auf der geschätzten Spur. Der Bericht enthält ursprünglichen und angewandten Gain sowie Bereiche mit
zerstörter Information. Ein geschlossenes Gate und Clipping lassen keine eindeutige Rückgewinnung zu.
Divergenz beendet die Bearbeitung kontrolliert.

### Akustik und Raum

#### LH-FA-111.a — Systemidentifikation und Raumimpulsantworten · Muss

Der Paarmodus bestimmt die ganzzahlige Laufzeit aus dem Korrelationsmaximum und erhält sie in der
Impulsantwort. Für Sweep, Impuls, Chirp, MLS und Rauschen wird die komplexe Antwort nur in angeregten
Bändern geschätzt. Die Inverse liefert die IR einschließlich dokumentierter Tail-Grenze. Eine einzelne
Messkette beschreibt die Gesamtübertragung. Der Laufzeitfehler ist der Betrag der Differenz zur
Sollposition.

Das Systempaar speichert Rate, Kanalzuordnung, bekannte Startposition und ausgewertete Bandmaske. Bei einer
um 48 Frames verschobenen Impulsantwort mit gemessenen 47 Frames beträgt die absolute Abweichung ein Frame.
Fehlende Referenzen im Paarmodus liefern einen Eingabefehler.

#### LH-FA-112.a — Raumakustische Faltung und Nachhallmerkmale · Muss

Der direkte Pfad definiert den Ursprung für frühe Reflexionen und späten Nachhall. Pro Band liefert die
rückwärts integrierte Energie die Abklingkurve. Im Referenzprofil werden die Steigungen von 0 bis −10 dB für
EDT und von −5 bis −35 dB für die RT60-Schätzung auf 60 dB extrapoliert. DRR vergleicht Direkt- und
Restenergie im vereinbarten Fenster. Ein zu kurzer Tail erhält einen Gültigkeitshinweis. Die Faltung erhält
den vollständigen Nachlauf.

Der Bericht trennt direkte Energie, frühe Reflexionen und späte Energie. Für 2 s RT60 beträgt die erlaubte
absolute Abweichung 0,3 s. Ein EDT-Soll von 0,5 s ergibt unabhängig davon 0,1 s Toleranz. Resonanzen werden
nur innerhalb gültiger Anregungsbänder ausgewiesen.

#### LH-FA-113.a — Dereverberation, akustische Entfaltung und Raumkorrektur · Soll

Für die Übertragung $H$ und das Ziel $T$ lautet der Korrekturfilter

$$
G=\frac{T\,\overline{H}}{|H|^2+\lambda}.
$$

Der Balken kennzeichnet die komplexe Konjugation. Das Profil arbeitet mit positiver
Regularisierung und Bandmaske. Der Standard begrenzt die Anhebung auf +12 dB. Der Blindmodus schätzt
Nachhall aus zeitlicher Evidenz und weist die Modellgrenzen aus. Nullstellen bleiben unrekonstruierbar. Der
Vergleich misst den Fehler zur trockenen Spur vor und nach der Korrektur.

#### LH-FA-114.a — Stereoanalyse, Panning und Mid/Side · Muss

Mid und Side verwenden die halbe Summe bzw. Differenz der Kanäle. Links ergibt sich aus M+S, rechts aus M−S.
Die Korrelation teilt das Skalarprodukt durch beide Normen. Pegeldifferenz und Laufzeit verwenden die
Reihenfolge rechts relativ zu links. Die Pan-Matrix liefert getrennte Zielkanäle und den Monovergleich. Ein
stummer Kanal verhindert eine gültige Korrelation.

#### LH-FA-115.a — Binaurale Synthese, HRTF/HRIR und Ambisonics · Soll

Das räumliche Profil transformiert die Richtung in das lokale Kopfsystem und wählt ein geprüftes HRIR-Paar.
Beide Faltungen bewahren ihre relative Laufzeit. Bei fehlender Abdeckung kennzeichnet der Adapter die
Interpolation oder das fehlende Profil. Das Referenzprofil erster Ordnung verwendet ACN/SN3D mit den Kanälen
W,Y,Z,X und einer dokumentierten Dekodiermatrix für Stereo oder binaurale Filter.

#### LH-FA-116.a — Mehrkanalige Ortung und Beamforming · Kann

Der Plan validiert Mikrofonkoordinaten, gemeinsame Uhr und positive Schallgeschwindigkeit. Für jedes Paar
begrenzt der Abstand geteilt durch die Schallgeschwindigkeit die mögliche Zeitdifferenz. Der
Richtungsschätzer vergleicht gemessene Lags mit geometrischen Laufzeiten. Der Strahlformer verzögert und
summiert ausgerichtete Kanäle. Symmetrische Lösungen bleiben Alternativen. Fehlende Synchronisierung
verhindert den Lauf.

### Zeit- und Tonhöhenbearbeitung

#### LH-FA-117.a — Time Stretching · Muss

Der Phasenvocoder schätzt die Frequenz aus der um den erwarteten Phasenschritt bereinigten Phasendifferenz.
Er integriert sie am Syntheseraster und verankert Transienten an der Zielzeit. Die Länge ergibt sich durch
einmalige Rundung der skalierten Gesamtzahl der Frames. Faktor eins nutzt den direkten Pfad. Der Bericht
führt Ereignisse auf beiden Zeitachsen.

Das Referenzprofil akkumuliert pro Bin den erwarteten Phasenschritt $2\pi kH/N$ plus die auf das Hauptintervall
gefaltete Restabweichung und skaliert ihn mit dem Verhältnis von Synthese- zu Analysehop. Markierte
Attackpositionen dienen als lokale Phasenanker. Die Randbehandlung verkürzt nur den letzten gültigen
Teilblock auf die Sollzahl.

#### LH-FA-118.a — Pitch Shifting · Muss

Für Tonhöhenfaktor p und Dauerfaktor d streckt der Renderer zunächst um $d\,p$ und liest danach mit Schritt p
auf der Zielachse. Die Endlänge wird aus d und der ursprünglichen Framezahl ermittelt. Der Bandfilter
berücksichtigt die Transposition. Bei $p=d=1$ bleibt der Pfad neutral. Nicht positive oder nicht endliche
Faktoren scheitern vor dem Rendern.

#### LH-FA-119.a — Formant Shifting und Formant Preservation · Soll

Der Bearbeiter trennt spektrale Hüllkurve und Anregung. Im Verschiebungsmodus verschiebt er die Resonanzen
und hält die Anregungsperiode fest. Zur Formanterhaltung bei Transposition ersetzt er die verschobene
Hüllkurve durch die ursprüngliche. Nicht identifizierbare Mischungen bleiben markiert. Ein instabiles
Zielmodell wird vor Synthese abgelehnt.

#### LH-FA-120.a — Pitch Correction und Harmonizer · Soll

Die Korrektur wählt das nächste zulässige Ziel in Cent zur konfigurierten Stimmung. Die Stärke skaliert das
Intervall, die Übergangskurve glättet die Änderung über die vorgegebene Dauer. Bei gleichwertigen Zielen
bleibt die Quelle ohne explizite Vorgabe erhalten. Jede Harmoniestimme rendert eine separate Spur mit dem
Zeitraster der Eingabe.

#### LH-FA-121.a — Vocoder · Soll

Im Referenzprofil teilen 8–32 Bänder Modulator und Träger mit denselben Bandkanten. Die geglättete
RMS-Hüllkurve je Modulatorband steuert das entsprechende Trägerband mit dokumentiertem Bezugspegel. Ein
stummer Träger ergibt standardmäßig Stille. Ein aktivierter Rauschträger trägt eine eigene Kennung. Nicht
ausgerichtete Eingänge werden zurückgewiesen.

#### LH-FA-122.a — Spektrales Morphing · Kann

Die Eingänge werden vor der Überblendung auf gemeinsame Zeit- und Frequenzraster abgebildet. Der Betrag je
Bin ergibt sich aus $(1-w)A+wB$. Die Phase folgt dem vereinbarten kontinuierlichen Phasenprofil. Für $w=0$ und
$w=1$ wird das jeweilige vollständige Modell verwendet. Die beiden Originale bleiben getrennt. Ohne gültige
Ausrichtung oder bei w außerhalb [0,1] endet der Auftrag mit Fehler.

### Rhythmus und musikalische Struktur

#### LH-FA-123.a — Tempo-, BPM- und Beat-Tracking · Muss

Die Pulssuche vergleicht periodische Maxima der Einsatzstärke und verbindet Pulspositionen über einen
zeitabhängigen Pfad mit Kosten für abrupte Tempoänderungen. Bei Abstand Δt in Sekunden gilt $\mathrm{BPM}=60/\Delta t$.
Halbes und doppeltes Tempo bleiben explizite Kandidaten. Stille setzt keine Beats. Die 1:1-Zuordnung nach
LH-QA-66 zählt jede Schätzung höchstens einmal.

#### LH-FA-124.a — Downbeat-, Taktart- und Tempokartenanalyse · Soll

Die Metrumsuche bewertet zyklische Akzentfolgen für 2/4, 3/4, 4/4 und 6/8 auf dem Pulsraster. Die Ausgabe
trennt Gruppierung, Zähleinheit, Downbeat und Taktintervall. Im 6/8-Profil sind zwei Dreiergruppen von sechs
Achtelpulsen unterscheidbar. Nicht vereinbare feste Anker erzeugen einen Fehler. Uneindeutige Gruppierungen
bleiben Alternativen.

#### LH-FA-125.a — Swing-, Groove- und Timinganalyse · Soll

Für drei aufeinanderfolgende Rasterereignisse $t_0<t_1<t_2$ gilt

$$
\mathrm{Swing}=100\,\frac{t_1-t_0}{t_2-t_0}\,\%.
$$

Mikro-Timing ist die signierte Differenz zum zugeordneten Raster in ms. Die Zusammenfassung
speichert Akzent und Streuung je Position. Ohne verlässliche Paargrenzen bleibt Groove unbestimmt. Ein nicht
steigendes Nutzerraster ist ungültig.

#### LH-FA-126.a — Tonart-, Tonleiter- und Modalitätsanalyse · Muss

Zeitlich gewichtete Tonklassenprofile liefern pro Abschnitt Kandidaten für alle Transpositionen der sieben
diatonischen Modi. Eine Übergangsstrafe stabilisiert Wechsel über Fenster hinweg. Die Ausgabe führt Rang,
Grundton, Modus und ggf. alternative Schreibweisen. Bei einem isolierten Ton oder Stille fehlt ein
gesichertes Zentrum. Die zeitgewichtete Dur/Moll-Auswertung und die Moduswertung verwenden getrennte
Korpora.

Das Auswerteprofil unterscheidet die zwölf möglichen Grundtöne von der Modusklasse. Die Klassenreferenz
umfasst Ionisch, Dorisch, Phrygisch, Lydisch, Mixolydisch, Äolisch und Lokrisch. Die drei höchstens
gleichrangig veröffentlichten Modusvorschläge zählen je Klasse nur einmal. Die Zuordnung zu Dur und Moll
erfolgt zeitgewichtet im eigenen Korpus.

#### LH-FA-127.a — Harmonische Funktionsanalyse · Soll

Die Funktion ordnet Akkordgrundtöne und Qualitäten relativ zum jeweils gültigen tonalen Zentrum ein. Das
Basisprofil vergleicht Stufen I, IV und V mit Tonika, Subdominante und Dominante. Übergänge wie V nach I
erzeugen Kadenzkandidaten mit Zeitgrenzen. Bei Modulation bleiben beide Bezugsrahmen sichtbar. Ohne tonale
Evidenz entfällt das Funktionslabel.

#### LH-FA-128.a — Musikalische Struktur-, Percussion- und Instrumentenanalyse · Soll

Neuigkeitsmaxima im Selbstähnlichkeitsbild begrenzen Abschnitte, wiederholte Teilfolgen bilden Gruppen. Ein
getrennter Ereignispfad klassifiziert Kick, Snare und Hi-Hat anhand von Einsatz, Bandverlauf und Ausklang.
Die erweiterte Zuordnung prüft Bass, Schlagzeug, Streicher und Bläser sowie die unbekannte Klasse. Leere
Eingabe liefert leere Listen. Die eigenständige Refrainsuche bleibt unabhängig verfügbar.

### Klangmodelle und Spielweisen

#### LH-FA-129.a — Formant-, LPC- und Source-Filter-Synthese · Muss

Das Quellenprofil erzeugt periodische Impulse, ungepulstes Rauschen oder eine instrumentelle Anregung.
##### Radius und Winkel eines Resonanzpaars

$$
r=e^{-\pi B/f_s},\qquad \theta=\frac{2\pi f_{\mathrm{Formant}}}{f_s}
$$

Die Resonanzpaare formen die Hülle. Bandbreite $B$, Formantfrequenz und Rate $f_s$ stehen in Hz. Der
LPC-Pfad prüft das Nennerpolynom vor dem Rendern. Ohne Anregung und mit Nullzustand entsteht Stille. Der
deterministische Vergleich hält Seed und Filterzustand fest.

#### LH-FA-130.a — Pulse-Density- und Phase-Distortion-Synthese · Soll

Die Pulsdichtesteuerung addiert den Sollanteil je internem Schritt zum Akkumulator und gibt bei Überlauf
einen Puls aus. Die Messung zählt Pulse im Profilfenster vor der Bandbegrenzung. Phase Distortion bildet die
normierte Phase stückweise monoton innerhalb einer Periode ab. Die neutrale Kurve ist die Identität. Eine
unstetige Periodenzuordnung ohne gültiges Profil wird abgelehnt.

#### LH-FA-131.a — Chaotische, stochastische und Geräuschsynthese · Kann

Das chaotische Referenzprofil verwendet die beschränkte Folge

$$
x_{n+1}=r\,x_n(1-x_n), \qquad x_0\in[0,1],\quad r\in[0,4].
$$

Stochastische Quellen verwenden getrennte Zufallszustände und Bandhüllen für Atem-
und Reibelaute. Zustandsverletzungen stoppen den Lauf vor Ausgabe ungültiger Werte. Die statistische Prüfung
gruppiert die Seeds je Profil gemäß LH-QA-68.

#### LH-FA-132.a — Multisampling · Soll

Eine Zone enthält inklusive Noten- und Velocitygrenzen, Artikulation, lokale Ressourcenkennung, Priorität
und Mischbereich. Bei gleicher Priorität entscheidet außerhalb eines Mischbereichs die stabile Zonenkennung.
Im Überlappungsprofil ergänzen sich die linearen Gewichte zu eins. Die Auswahl erfolgt vor der
Stimmaktivierung. Eine fehlende Pflichtdatei verhindert den Trigger mit Diagnose.

#### LH-FA-133.a — Unison, Supersaw, Portamento und Glide · Soll

Ein Trigger bildet eine Gruppe mit gemeinsamem Beginn und individuellen Phasen und Stereogewichten.

##### Verstimmung in Cent

$$
f_{\mathrm{Stimme}}=f\,2^{\Delta_{\mathrm{Cent}}/1200}
$$

$f$ bezeichnet die Ausgangsfrequenz in Hz. Bei einer Stimme entfällt die Spreizung. Glide
interpoliert logarithmisch von der aktuellen zur neuen Frequenz bis zum Zielframe. Die Verwaltung rechnet
alle Unterstimmen auf das gemeinsame Stimmenlimit an.

#### LH-FA-134.a — Microtuning und MPE · Soll

Das lokale Textprofil enthält eine Referenzzeile mit Notennummer und Hz sowie eindeutige Paare aus
Notennummer und Cent-Abweichung. Leerzeilen und mit # beginnende Kommentarzeilen werden übergangen. Im
MPE-Profil bindet ein Mitgliedskanal Bend, Pressure und Timbre an die aktive Note. Beim Kanalwechsel endet
die frühere Bindung. Überschneidende Zonen und ungültige Referenzfrequenzen verhindern die Aktivierung.

#### LH-FA-135.a — Arpeggiator · Kann

Eine geordnete Liste gehaltener Noten speist Aufwärts-, Abwärts-, Pendel- und Seed-Zufallsfolgen. Im
Pendelprofil zählen die beiden Umkehrpunkte einmal. Die Tempokarte bestimmt die absolute Startposition jedes
Schritts. Die Gatezeit bestimmt das zugehörige Ende. Reset beendet laufende Gates und setzt Zähler und
Zufallszustand zurück. Bei leerer Liste entstehen keine neuen Trigger.

### Bewertung und Optimierung

#### LH-FA-136.a — Spektrale und mehrskalige Rekonstruktionsmetriken · Muss

Das Referenzprofil nutzt periodische Hann-Fenster der Längen 512, 1024 und 2048 mit Hop $N/4$ und gleicher
Randregel wie im Fourier-Profil aus Abschnitt 1. Je Raster vergleicht es Beträge über die mittlere absolute
Differenz und Logpegel über die RMS-Differenz der folgenden Werte nach Fensternormierung.

$$
L[k]=20\log_{10}\!\left(\max\left(|X[k]|,10^{-8}\right)\right).
$$
Der mehrskalige Verlust mittelt die drei Betragsdistanzen gleichgewichtet.

**Mel-Referenzprofil.** Für gleiche Rate $f_s$, Kanalzahl und Länge verwendet die Auswertung das
1024er Raster mit Hop 256 aus diesem Abschnitt. Ungleiche Raster erfordern vorab eine dokumentierte
Angleichung. Ein leerer Vergleich liefert den Status „keine Frames“. Für jeden Kanal und Frame gilt:

1. Bilde für $0\le k\le512$ die Leistung aus der unskalierten Vorwärts-DFT.

   $$
   P[k]=\left(\frac{|X[k]|}{512}\right)^2
   $$

   Die Fenstersumme beträgt 512. Innere Bins erhalten keinen zusätzlichen Faktor zwei.
2. Berechne die 42 Stützstellen aus der Mel-Abbildung gemäß LH-FA-99.a für $0\le i\le41$.

   $$
   f_i=700\left(10^{\frac{i\,m(f_s/2)}{41\cdot2595}}-1\right)
   $$

   Die beiden Randpunkte sind exakt 0 und $f_s/2$.
3. Für Band $i=1$ bis $40$ steigt das Gewicht linear in Hz von 0 bei $f_{i-1}$ auf 1 bei $f_i$ und fällt
   linear auf 0 bei $f_{i+1}$. Außerhalb gilt 0. Werte die Flanken direkt bei $k f_s/1024$ aus.
   Die Spitze hat Höhe eins. Es erfolgt weder Flächen- noch Summennormierung.
4. Summiere Gewicht mal $P[k]$ je Band. Bilde den Betrag der Differenz beider Bandsummen vor der Mittelung.
   Dividiere die Gesamtsumme durch 40 mal Framezahl mal Kanalzahl. Der Log-Floor gilt nur für Logpegel.

**Kontrollwerte.** Identische Signale einschließlich Stille ergeben 0. Bei einem Frame und Kanal
gegen Stille ergibt eine isolierte Leistung 1 zwischen zwei inneren Bandspitzen $1/40=0{,}025$,
da sich die beiden Gewichte zu eins ergänzen. Ein isolierter DC-Bin liefert 0.

#### LH-FA-137.a — Lautheits- und True-Peak-Messung · Muss

Das Messprofil bindet die gewählten Ausgaben von ITU-R BS.1770 und EBU R128 an Kanalzuordnung, Filterung,
Gewichte, Fenster und Gates. Der Messpfad führt Momentan-, Kurzzeit- und integrierte Lautheit in LUFS,
Differenzen in LU und den interpolierten Spitzenwert in dBTP separat von RMS. Ohne gültige gegatete Blöcke
bleibt die integrierte Lautheit unmessbar. Eine unbekannte Kanalbelegung sperrt das Profil. Unabhängige
Referenzvektoren bestimmen die Abnahme nach LH-QA-70.

Das Referenzprofil verwendet ITU-R BS.1770-5 und EBU R128 (2023). Die Fenster für Momentan- und
Kurzzeitlautheit betragen 400 ms und 3 s. Im Prüfmanifest stehen Referenzimplementierung, Kanalgewichte,
Gate-Entscheidungen und Interpolationsprofil. Die Messung unterscheidet einen fehlenden integrierten Wert
bei Stille von einer gültigen Lautheitsdifferenz von null LU.

#### LH-FA-138.a — Gehörorientierte Filterbänke und Maskierungsmodelle · Soll

Das Modell integriert die Bandenergien über das deklarierte Bark- oder ERB-Raster und verteilt die
Maskierungsbeiträge mit profilierten frequenzabhängigen Flanken und zeitlichem Abklingen. Die Ausgabe
enthält Mitten, Schwellen, Beobachtungsintervall und Kalibrierstatus. Ohne Schalldruckbezug sind nur
relative Modellwerte zulässig. Außerhalb des Modellbereichs entfällt die Bewertung.

#### LH-FA-139.a — Transienten- und räumliche Fehlerbewertung · Muss

Der Vergleich verbindet Einsätze auf derselben Zeitachse und misst die Differenz von Start, Attackdauer und
Pegelverlauf. Für Stereo werden Side/Mid-RMS, Korrelation und Kanalversatz je gültigem Fenster einzeln
verglichen. Mono und stumme Bereiche tragen einen Anwendbarkeitsstatus. Bei geänderter Dauer benötigt der
Vergleich die deklarierte Zeitabbildung vor dem Matching.

#### LH-FA-140.a — Signalqualitätsmetriken SNR, SDR und SI-SDR · Muss

Die Auswertung vergleicht die Referenz $s$ mit der Schätzung $y$ auf derselben Zeitachse.

##### SDR und SNR in dB

$$
\mathrm{SDR}=10\log_{10}\!\left(\frac{\lVert s\rVert^2}{\lVert y-s\rVert^2}\right),
\qquad
\mathrm{SNR}=10\log_{10}\!\left(\frac{\lVert s\rVert^2}{\lVert v\rVert^2}\right)
$$

Die quadrierte Norm ist die Summe der Samplequadrate. Für SNR liefert die explizite Störspur $v$ den Nenner.

##### Skalierungsinvariante Rekonstruktion (SI-SDR)

$$
\begin{aligned}
p &= s\,\frac{\langle y,s\rangle}{\langle s,s\rangle} \\
\mathrm{SI\text{-}SDR} &= 10\log_{10}\!\left(\frac{\lVert p\rVert^2}{\lVert y-p\rVert^2}\right)
\end{aligned}
$$

Die Projektion $p$ ist der Anteil der Schätzung entlang der Referenz. Die Differenz $y-p$ bildet das Residuum.

Der Gesamtwert verwendet verkettete Kanalvektoren, Einzelkanäle werden
separat ausgewiesen. Nullreferenz, perfekte Rekonstruktion und verschwindende Projektion erhalten eigene
Zustände. JSON enthält dabei einen fehlenden Zahlenwert.

Die Auswertung prüft zuerst die Referenzenergie und danach die Ausgabeenergie. Bei Nullreferenz
ist das Paar ausgeschlossen, bei stummer Ausgabe und aktiver Referenz fehlgeschlagen.
Für die übrigen Paare gilt bei Residualenergie null der obere Grenzwert, bei Projektionsenergie null
der untere Grenzwert. Sonst gilt die SI-SDR-Gleichung.
Die Zuordnung aus LH-FA-14.a verwendet diese Zustände direkt. Für s = (1, −1) gilt bei y = 2s
perfekte skalierungsinvariante Rekonstruktion und bei y = (1, 1) verschwindende Projektion.

#### LH-FA-141.a — Wahrnehmungsorientierte kombinierte Optimierung · Muss

Das kombinierte Profil dividiert jeden aktiven Term durch eine festgelegte positive Referenzskala und
summiert die gewichteten Werte. Der Wahrnehmungsanteil nutzt mindestens die Mel-Distanz oder
Lautheitsdifferenz. Ein Nullgewicht überspringt den Term. Die Prüfung harter Grenzen bleibt aktiv. Nur
identische Profile sind direkt vergleichbar. Jede akzeptierte Revision protokolliert die Änderung und die
absolute Toleranz aus LH-QA-70.

### Restaurierung und Messung

#### LH-FA-142.a — Denoise und De-Hum · Soll

Das Störprofil bestimmt stationäre oder nachgeführte Rauschleistung je Band und schätzt die
Brummgrundfrequenz samt harmonischen Linien. Der Bearbeiter kombiniert begrenzte Schmalbandabsenkung mit
spektraler Rauschreduktion. Das Original minus Ausgabe liefert eine getrennte Restspur. Ohne
identifizierbaren Störanteil bleibt der Pfad neutral. Der Vergleich misst auch die Veränderung
störungsfreier Abschnitte.

#### LH-FA-143.a — De-Click und De-Crackle · Soll

Große lokale Vorhersagefehler in beiden Zeitrichtungen markieren kurze Impulse. Ein Transientenvergleich
schützt plausible Anschläge. Der Reparaturpfad interpoliert nur markierte Intervalle aus gültigen Nachbarn
und meldet Eingriffsort und Konfidenz. Bei zweifelhafter Zuordnung bleibt der Abschnitt erhalten.
Ereignistreffer und Fehlerenergie innerhalb der Sollmaske werden getrennt erfasst.

#### LH-FA-144.a — Clipping- und Dropout-Analyse mit Reparatur · Muss

Die Analyse gruppiert aufeinanderfolgende Grenzwerte und verdächtige Ausfälle je Kanal zu halboffenen
Intervallen. Explizite Verlustmeldungen bilden eine getrennte bestätigte Maske. Natürliche Stille allein
begründet keinen Dropout. Die Reparatur nach LH-FA-50 verwendet nur die freigegebene Maske. Detektions-F1
und die Verbesserung gegen die Basislinien aus LH-QA-29 werden unabhängig ausgewertet.

Bei gesicherter Maske modelliert die Bearbeitung nur die verlorenen Samples und dokumentiert die
Modellannahmen. Das unveränderte geclippte Signal und die lineare Interpolation der Lücke dienen als
getrennte Vergleichswerte. Ein ungültiges Intervall scheitert vor jeder Änderung.

Der Bericht trennt die Analysemaske von der bestätigten Verlustmaske. Bei explizit bekannter Lücke bleibt
diese auch ohne Pegelindikator auswählbar. Als Basis dienen die unveränderte übersteuerte Eingabe und für
eine bekannte Lücke die lineare Interpolation der Nachbarframes. Der Fehler wird ausschließlich innerhalb
der jeweiligen Sollmaske bewertet.

#### LH-FA-145.a — Wind- und Plosivlautreduktion · Kann

Kurzzeitige tieffrequente Energie, Flankensteilheit der Hüllkurve und spektrale Verteilung trennen Wind- und
Plosivkandidaten von stabilen Bassanteilen. Eine begrenzte zeitvariable Absenkung wirkt innerhalb der
markierten Bänder. Mehrdeutige Bereiche bleiben unbestimmt. Die Auswertung vergleicht Störenergie und
Nichtziel-SI-SDR separat mit der Eingangsmischung.

#### LH-FA-146.a — Bandbreiten- und Quantisierungsrauschrekonstruktion · Kann

Die Analyse maskiert fehlende Bänder anhand des Verlustprofils und schätzt dort die Fortsetzung
identifizierbarer Komponenten. Ein bekannter Quantisierungsschritt begrenzt die zulässigen Sampleintervalle
der Schätzung. Das Originalband und die modellierte Ergänzung werden getrennt ausgewertet. Fehlende Evidenz
wird gekennzeichnet. Die Baseline bleibt die bandbegrenzte bzw. quantisierte Eingabe.

Ein Anteil außerhalb der beobachteten Bandbreite bleibt auch bei geringer Abweichung zur verdeckten
Testreferenz geschätzt. Die Auswertung protokolliert Zielband und Originalband mit getrennten Masken. Ein
Widerspruch zwischen Abtastrate und Bandgrenze verhindert die Erzeugung einer Ergänzung.

#### LH-FA-147.a — Verzerrungs-, Intermodulations- und Signalqualitätsmessung · Muss

Das Messprofil definiert Grundton, Auswerteband, harmonische Bins und Intermodulationsprodukte je Testpaar.
THD teilt den quadratischen Summenpegel der Harmonischen als RMS durch den Grundton-RMS. THD+N verwendet das
gesamte Restband nach Grundtonentfernung. IMD bezieht nur ausgewiesene Mischprodukte auf den definierten
Paarpegel. DC, Samplepeak, Clippingquote, Quantisierung und Rauschboden erhalten eigene Felder. Bei
fehlender Anregung bleiben Quotienten unbestimmt.

### Betrieb und Messlabor

#### LH-FA-148.a — Multi-Rate-DSP-Verarbeitung · Muss

Ein Ratenübergang führt Eingabe- und Ausgaberate, Restphase, Filterhistorie und Laufzeit. Für einen externen
Block bestimmt die Differenz der umgerechneten absoluten End- und Startpositionen die interne Länge.
Steuersignale verwenden die deklarierte Halte- oder Interpolationsregel. Gleiche Raten umgehen den
Konverter. Ein Ratenwechsel ohne passenden Übergang macht den Plan ungültig.

Im 48-kHz-Pfad entspricht der Steuerzeitpunkt Frame 144 exakt dem Frame 48 im 16-kHz-Zweig. Der Umsetzer
meldet seinen Laufzeitbeitrag getrennt. Der Impulstest vergleicht die kompensierte Position nach Rückkehr
zur externen Rate. Die Aufteilung auf wechselnde Blöcke ändert diesen Bezug nicht.

#### LH-FA-149.a — Latenzkompensation und Mehrkanalsynchronisation · Muss

Der Plan summiert die deklarierten Latenzen je Signalweg in gemeinsamer Zeitbasis. Am Treffpunkt gleicht
jeder kürzere Zweig seine Differenz zum längsten über ganze Frames und gebrochene Restverzögerung aus. Ein
fortlaufender Vergleich von Gerätezeit und Framezähler erkennt Drift und Sprünge. Unbekannte externe Latenz
wird separat als Schätzung oder unbestimmt ausgegeben. Der Restversatz wird nach LH-QA-73 gemessen.

#### LH-FA-150.a — Sidechain-Routing und Parameter-Smoothing · Muss

Audio- und Steuerports führen getrennte Einheiten und Zeitraster. Nach Ausrichtung aller Beiträge beginnt
die lineare Rampe beim aktuellen Wert und endet exakt am vereinbarten Zielframe. Das exponentielle Profil
verwendet den Gedächtnisfaktor $\alpha$ gemäß LH-FA-104.a je Sample. Bei $\tau=0$ greift der Sprung. Diskrete und harte
Grenzen bleiben von der Glättung ausgenommen. Unpassende Ports verhindern die Bindung.

#### LH-FA-151.a — Dynamische Patchänderung im Betrieb · Soll

Ein zweiter Plan validiert Ports, Ressourcen und Zyklen vor Aktivierung. Die Migration verwendet stabile
Modulkennungen und kompatible Zustandsversionen. An der vereinbarten Grenze wird der gesamte Graph
getauscht. Ein konfigurierter Crossfade mischt beide zeitlich ausgerichteten Ausgänge mit komplementären
Gewichten. Bei Fehler bleibt der alte Graph aktiv. Für inkompatible Zustände gilt die deklarierte Neustart-
oder Ablehnungsregel.

#### LH-FA-152.a — Zustands-Snapshot und Wiederaufnahme · Soll

An der vereinbarten Framegrenze friert die Ausführung den gemeinsamen Stand einschließlich ausstehender
Ereignisse, Stimmen, Filterhistorie, Oszillatorphase, Puffer und Seeds ein. Die Fortsetzung beginnt am
ersten unverarbeiteten Frame. Der Import prüft Ressourcen und Version vor Aktivierung. Fehlende optionale
Gerätezustände führen zum ausgewiesenen Teilstart. Der Vergleich mit dem durchgehenden Lauf prüft PCM und
Ereignispositionen getrennt.

Die Grenze b bezeichnet den ersten offenen Frame. Alle Beiträge vor b sind verarbeitet, alle Ereignisse
bei b noch ausstehend. Der Snapshot speichert je Zeitraster die nächste Position, die Restphase vor
Rundung und den Lesestand der Ereignisquelle. Bereits gepufferte Ereignisse besitzen genau einen Besitzer.
Der Import lädt zuerst in einen isolierten Zustand. Bei falscher Prüfsumme oder inkompatibler Version
meldet er SPEC-016 und lässt den laufenden Plan samt Ereigniswarteschlange weiterlaufen.
Ein fehlender optionaler Adapter erhält einen eigenen Neustartstatus mit der betroffenen Zeitgrenze.

**Abnahme nach LH-QA-74.** Bei 48 kHz auf 24 kHz und b = 63 sind 32 Zielframes abgeschlossen.
Ein Ereignis auf Quellframe 63 liegt bei Zielgrenze 32. Das folgende Intervall [63,64) erzeugt
keinen Zielframe. Erst [64,65) liefert Frame 32 und wendet das Ereignis genau einmal vor dessen
Verarbeitung an. Bei identischem Build und gleichen Ressourcen muss die maximale absolute Sampleabweichung
gegenüber dem durchgehenden Lauf je Kanal höchstens $10^{-6}$ betragen. Ereignispositionen stimmen exakt überein.

Die Zustandsprüfung wertet die Ressourcenfingerabdrücke vor einer Wiederaufnahme aus und verwirft nicht
kompatible Pflichtressourcen atomar. Der gespeicherte Zustand enthält nur deklarative Werte und
Bufferinhalte. Das Wiederholungsprofil vergleicht den ersten neuen Frame und die folgenden
Ereignispositionen mit der ununterbrochenen Wiedergabe.

#### LH-FA-153.a — Deterministische Block-/Sampleverarbeitung und Rendering · Muss

Der Renderer zerlegt gültige Blöcke an Ereignis-, Raten- und Zustandsgrenzen. Die Reihenfolge von Summanden
und die Position der Zufallsfolgen folgen der logischen Zeit. Der letzte einzelne Frame passiert den Pfad
genau einmal. Reset leert die Historie. Der Vergleich nach LH-QA-74 rendert dieselbe Eingabe mit identischen
Seeds bei 128, 1024 und 8192 Frames samt Teilblock. Blockabhängige Profile haben eine eigene
Vergleichsdefinition.

#### LH-FA-154.a — Echtzeit-Diagnostik und Ressourcenüberwachung · Muss

Die Diagnose erfasst getrennt Gerätezeit, Beobachtungsfenster, Rechendauer und Wartezeit. Ein Überlauf trägt
Frameposition, Modul und Auftrag. Die Auswertung korreliert die erzwungenen Störungen mit diesen Ereignissen
und prüft gesunde Ströme getrennt. Fehlende Hardwaredaten erhalten den Status unbekannt. Eine ungültige
Telemetriekonfiguration wird isoliert gemeldet, soweit der Audiopfad weiterlaufen kann.

Die Ereigniszeit bezieht sich auf den ersten betroffenen Frame. Die Diagnose aktualisiert den Standardstream
spätestens nach einer Sekunde und unterscheidet Underrun, Overrun und Dropout. Diagnosedaten enthalten keine
Samples. Das Prüfprofil ordnet den erzwungenen Störungen ihre Positionen mit der Toleranz aus dem
Akzeptanzfall zu.

Für den Standardstream werden messbare Werte mindestens einmal je Sekunde aktualisiert. Der Vergleich ordnet
den zwanzig erzwungenen Störungen Ereignisse oder kontrollierte Abbrüche mit einer Positionsabweichung von
höchstens einem Frame zu. Gesunde Streams bilden eine getrennte Kontrollgruppe. Diagnoselogs enthalten keine
Audiosamples.

#### LH-FA-155.a — Virtuelles DSP-Messlabor und Testsignalgenerator · Muss

Das Labor erzeugt Messanregungen aus einem versionierten Manifest mit Zeitbasis, Pegel, Anfangsphase, Seed
und Kanalplan. Es misst Laufzeit aus dem Impulsversatz, Übertragung aus dem Referenzpaar und Verzerrung aus
den vorgegebenen Produkten. Der Roundtrip verwendet ein unabhängig berechnetes Sollprofil. Ohne hinreichende
Anregung bleibt die Messung unbestimmt. Eine fehlende Sollreferenz verhindert ein Prüfurteil. Jeder
Messbericht trägt Profil, Version, Eingangsreferenz, Zeitbezug und Status.

Die Sinus- und Mehrtonprofile deklarieren Frequenzen, Sweep und Chirp ihre Frequenzkurve, die MLS ihr
Rückkopplungspolynom und einen gültigen Startzustand. Impulse tragen eine absolute Position. Die
Rauschquelle bindet Bandprofil und Seed. In mindestens 40 Referenzmessungen werden Frequenz, Gain, Latenz
und Verzerrung entsprechend den Toleranzen des jeweiligen Prüfgegenstands ausgewertet.

## 2. Datenstrukturen und Schemas

### SPEC-001 — Modulprofil und Auftrag

Das Modulprofil benennt Kennung, Version, Signalanschlüsse mit Richtung, Einheiten, gültige Parameterbereiche,
Kanalbelegungen, Raten, Block- und Samplefähigkeit, Beobachtungsbedarf, Latenz und Abhängigkeiten.
Der Auftrag bindet diese Profile an Eingaben, effektive Konfiguration, Seeds, Budgets und Ausgabeziele.
Dateibasierte Auswertungen erhalten abgeschlossene Abschnitte. Laufende Module halten begrenzte Fenster
und Zustände. Die Ausgabe kann fortlaufend abgeholt werden.

### SPEC-002 — Audioblock

| Feld | Bedeutung |
|---|---|
| stream_id, section_id | Strom und Abschnitt mit konstantem Format |
| start_frame, frame_count | Erste Position und gültige Länge in Frames der angegebenen Rate |
| rate_hz, channels | Positive Abtastrate und geordnete Kanalbezeichnungen |
| samples | Ein gleich langer Float32-Puffer je Kanal, gültig bis zur Rückgabe des Blocks |
| Originalcodes | Der Export hält Integerwerte gemäß LH-FA-27.a unabhängig von der Blocklebensdauer |
| origin, mapping | Zeitursprung und Abbildung auf die Quellzeit einschließlich Laufzeitkorrektur |

Wer Daten über die Blockübergabe hinaus benötigt, übernimmt sie in eigenen Speicher.
Eine Lücke trägt Start und Dauer in der Zeitbasis des Abschnitts. Ein Metadatenwechsel eröffnet nach
Validierung einen neuen Abschnitt oder führt zur Ablehnung.

### SPEC-003 — Ergebnisdatensatz

| Feld | Semantik |
|---|---|
| schema_version, analysis_id, module_id | Schema, Auftrag und fachlicher Erzeuger |
| event_id, revision | Stabile Ereigniskennung innerhalb des Moduls und aufsteigende Revision ab 0 |
| kind | Messung, Detektion, Hypothese, Schätzung, Lücke oder Abschluss |
| section_id, start_frame, end_frame, rate_hz | Halboffenes Intervall auf der ursprünglichen Zeitachse |
| execution | ausgeführt, nicht ausgeführt oder technischer Fehler |
| detection | Bei ausgeführten Detektoren erkannt, nicht erkannt oder unbestimmt |
| values | Je Größe Name, Wert, Einheit und Gültigkeitsstatus |
| confidence | Endlicher Wert in [0,1], bei fehlender Angabe null im JSON-Sinn |
| final | Kennzeichnet die letzte Revision des Ereignisses |

Eine Aktualisierung ersetzt die frühere Revision desselben Schlüssels aus Analyse, Modul und Ereignis.
Ein fehlender Wert trägt JSON-null und einen Grund. Eine gemessene Null bleibt numerisch.
Der Auftragsabschluss kennzeichnet vollständig, unvollständig, abgebrochen oder fehlerhaft.
Ein Limit mit Teilergebnis wird ausdrücklich als unvollständig ausgewiesen. Nach Abschluss ist der Strom geschlossen.
Deterministische Vergleiche berücksichtigen die Zuordnung der Ereignisse unabhängig von der Analysekennung.

### SPEC-004 — Modelle, Profile und Patches

Versionierte JSON-Dokumente unterscheiden Signalmodell, Annahmenprofil, Hypothese und Patch über die Dokumentart.
Modulversionen, Einheiten, Zeitbasis, Kanalzuordnung, Parameter, Seeds und lokale Ressourcen mit Prüfsummen
bestimmen die Wiedergabe. Ein Patch trägt Graph, Stimmenregeln, Stimmung, Modulation und Oversampling.
Ein separater Ereignisstrom lässt sich demselben Patch erneut zuordnen. Hypothesen ergänzen Modellrevision,
Annahmenkennung, Elternrevision, Teilwerte, Rang, Unsicherheit und Suchabdeckung. Vor Nutzung werden Version,
Referenzen, Prüfsummen und Ressourcenlimits geprüft. Eingebetteter Code und implizite Downloads sind ausgeschlossen.

## 3. Defaults und Konstanten

| ID | Name | Wert | Begründung |
|---|---|---|---|
| SPEC-005 | PCM-Standard | 48 kHz, 1024 Frames | LH-FA-27, explizite Quellmetadaten bleiben maßgeblich |
| SPEC-006 | Stimmung | A4 = 440 Hz | LH-FA-05 und LH-FA-69 |
| SPEC-007 | Optimierung | 32 Schritte, 3 Fehlschläge in Folge, 0,1 % Mindestverbesserung | LH-FA-38 |
| SPEC-008 | Gewichte R, C, P | 0,01 / 0,001 / 0,01 | LH-FA-47 |
| SPEC-009 | Hypothesensuche | 64 Strukturen, 256 Auswertungen, 3 Effektstufen | LH-QA-27 je Auftrag |
| SPEC-010 | Netzwerk | deaktiviert | LH-RB-03 und LH-QA-13 |

## 4. Fehler-Codes und Logging-Felder

| ID | Code | Bedingung | Aktion |
|---|---|---|---|
| SPEC-011 | INVALID_CONFIG | Unbekannter Schlüssel, ungültiger Graph oder Parameter | Start ablehnen |
| SPEC-012 | INVALID_INPUT | Ungültiges Format oder nicht endliches PCM | Eingabe zurückweisen |
| SPEC-013 | STREAM_GAP | Fehlende Frames mit bekanntem Zeitbezug | Lücke melden und Verlauf trennen |
| SPEC-014 | LIMIT_REACHED | Zeit-, Speicher- oder Suchgrenze | Grund und besten gültigen Stand melden |
| SPEC-015 | OUTPUT_FAILED | Ausgabeziel ausgefallen | Erfolgsmeldung unterdrücken und Fehler melden |
| SPEC-016 | INCOMPATIBLE_MODEL | Unbekannte Version oder falsche Prüfsumme | Import vor Aktivierung ablehnen |

### SPEC-017 — Diagnose

Diagnosen enthalten Fehlercode, Analysekennung soweit vergeben, betroffene Modulkennung und gegebenenfalls
Frameposition und Parametername. Die CLI schreibt Diagnosen auf stderr. Standardlogs enthalten weder Audio
noch Zugangsdaten. Technische Fehler führen zu einem Exitcode ungleich null. Fachliche Unsicherheit bleibt
ein gültiges Ergebnis.

## 5. Metriken und Tracing-Felder

| ID | Messung | Felder und Bezug | Quelle |
|---|---|---|---|
| SPEC-018 | Streaming | Beobachtungsdauer, Rechenzeit, erste Ausgabe, Rate und Lücken je Abschnitt | LH-QA-12 |
| SPEC-019 | Ressourcen | RSS-Summe, CPU-Zeit, Pufferfüllstand und Abbruchgrund | LH-QA-07, LH-QA-18, LH-QA-27 |
| SPEC-020 | Suche | Profil, Kandidat, Revision, Schritt, E, J soweit aktiv und Entscheidung | LH-FA-46 |
| SPEC-021 | Betrieb | Modul, Zeitstempel, Frameposition, Überlauf, Unterlauf und Ausfall | LH-FA-154 |

## 6. Externe Verträge

### SPEC-022 — Bibliothek und CLI

Die Go-API und die CLI verwenden denselben Auftrag und dieselben Ergebniszustände. Die Bibliothek nimmt
Konfiguration und PCM entgegen, liefert Ereignisse und unterstützt Abschluss, Abbruch und Reset.
Die CLI übersetzt Dateiargumente oder stdin und Konfiguration in diesen Vertrag. JSON enthält die Datensätze
als Array, JSONL je Zeile einen vollständigen Datensatz. CSV verwendet eine Ereignistabelle mit dem Schlüssel
aus SPEC-003 einschließlich Revision. Eine Wertetabelle referenziert ihn und trägt Feldpfad, Typ, Wert,
Einheit und Status. Arrayindizes im Feldpfad erhalten Reihenfolgen. Alle drei Ausgaben verwenden UTF-8.

### SPEC-023 — Adapter und Betriebsprofile

Go-Bibliothek und CLI laufen lokal ohne Netzwerk. Core verarbeitet PCM und zeitgestempelte MIDI-Ereignisse
ohne CGO oder Python gemäß LH-RB-01 und LH-RB-04. Full umfasst den Core und die verpflichtenden Formate, ALSA-Aufnahme,
SMF und Live-MIDI sowie die gelieferten Erweiterungen. Linux amd64 ist die verbindliche Zielplattform,
Linux arm64 hat Soll-Priorität. Beide Varianten haben getrennte reproduzierbare Docker-Builds nach LH-RB-02.

Für Dateiimport und Audioexport gelten die Profile aus LH-FA-26 und LH-FA-31. RAW benötigt explizite Metadaten.
Integerexport meldet Übersteuerung und Konvertierung. Der Float32-Pfad bewahrt endliche Samples bitgenau
beim unveränderten Roundtrip. Der optionale Netzwerkadapter prüft bei externer Bindung Freigabe, TLS und
Authentisierung vor dem Austausch von Nutzdaten. WebSocket verwendet extern WSS.

### SPEC-024 — Lokale Datenhaltung

Einzelaufträge benötigen keine Datenbank. Fenster, aktive Stimmen, Zustandsvektoren und offene Ereignisse
liegen im Arbeitsspeicher des Auftrags. Laufende Analysen geben abgeschlossene Ereignisse fortlaufend aus.
Für wiederholte Zugriffe auf längere Aufnahmen verwendet die Dateianalyse lokal adressierbare Abschnitte
oder eine temporäre PCM-Datei. Temporäre Dateien zählen zum Auftragsbudget und werden nach Abschluss oder
kontrolliertem Abbruch entfernt. Für die klassische Hypothesensuche gelten 120 s, 1 GiB Summen-RSS und
4 GiB temporäre Dateien nach LH-QA-27.

Explizit exportierte Modelle, Patches und Berichte bleiben als eigenständige Dateien verfügbar.
Bei Lieferung von LH-FA-152 erfasst ein Snapshot an einer gemeinsamen Verarbeitungsgrenze Position, Puffer,
Modulzustände, Stimmen, Phasen, Zufallszustände und Profil. Die Wiederaufnahme prüft Version und Ressourcen
vor dem Zustandswechsel. Ein optionaler lokaler Abgleich nach LH-FA-103 kann einen aus autorisierten
Referenzen erzeugten Dateiindex mit Profilkennung und Quell-IDs verwenden.

### SPEC-025 — Prüfaufträge und Ergebnisvergleich

Der Prüfauftrag trägt Profilkennung, Korpusversion, Eingabeprüfsummen, Generatorversion und Seed, Betriebsart,
ausgewählte Module, Messintervall, Sollwerte, Positiv- und Negativlabels sowie vorab fixierte Ausschlüsse.
Die fachliche Prüfung trennt Entwicklung und Abnahme nach Ausgangsaufnahme. Ein Blindauftrag erhält ausschließlich
seine freigegebenen Beobachtungen und Annahmen. Die Auswertung liest die Sollspuren erst zum Vergleich.
Der Bericht unterscheidet bestanden, verfehlt und mangels geeigneter Referenz nicht auswertbar. Für Pflichtfälle
gelten die expliziten Ausfallregeln des zugeordneten Qualitätsziels. Optionale Funktionen werden bei Lieferung
mit ihrem eigenen Profil ausgewertet.

Ereignisse werden unter den jeweiligen Zeit- und Frequenzgrenzen eindeutig zugeordnet. Unter gültigen
Zuordnungen gewinnt die mit den meisten Paaren, danach die mit der kleinsten summierten normierten Abweichung.
Bei gleicher Abweichung entscheidet die stabile Kennung. Für Micro-F1 gilt SPEC-054.
Bei leerer Bezugsmenge weist der Bericht den Grund aus. Für zusammengehörige Parametergrenzen zählt ein Fall
nur dann als Gesamttreffer, wenn alle geforderten Werte desselben Falls die jeweilige Grenze erfüllen.

### SPEC-026 — Betriebsgrenzen

Das Full-Profil prüft vor der Dekodierung die bekannten Grenzen von 4 GiB pro Datei, acht Kanälen und 192 kHz.
Für unbekannte Eingabelängen zählt der Adapter die tatsächlich verarbeiteten Daten. Das Referenzprofil für
Streams besitzt keine feste Endzeit. Bei Grundanalyse mit Ton und Chorus begrenzt es den Summen-RSS auf 256 MiB,
bei vollständiger klassischer Analyse auf 1 GiB und bei Quellentrennung oder Modelladaptern auf 4 GiB.
Modulspezifische Grenzen gelten zusätzlich im jeweiligen Prüflauf. Der Plan weist die wirksamen Grenzen vorab aus.

Die iterative Ausführung prüft Zeit und RSS auf Auftragsebene. Kinder und parallele Suchzweige verbrauchen
dasselbe Budget. Ein Limit sperrt weitere Auswertungen und signalisiert allen aktiven Berechnungen den Stopp.
Für lange Dateiläufe bleibt die Originalspur in der lokalen Ablage aus SPEC-024. Der Streamingpfad verwendet
begrenzte Warteschlangen, veröffentlicht abgeschlossene Revisionen und gibt deren Arbeitsdaten frei.

### SPEC-027 — Ergebnisse im Austauschformat

Das Ausgangsschema 1.0 verwendet die Feldnamen aus SPEC-003. Start und Ende sind ganzzahlige Framepositionen.
Ein Intervall [48000, 96000) bei 48 kHz umfasst die zweite Sekunde. Revisionen mit gleicher Analyse-, Modul-
und Ereigniskennung ersetzen ältere Stände. Bei unbestimmter Detektion bleibt die Ausführung erfolgreich.
Ein Messwert mit gültigem Status und Wert 0 bleibt von einem fehlenden Wert mit Status und Grund unterscheidbar.

Die CLI reserviert stdout für genau einen gewählten Datenvertrag. Bei CSV über einen einzelnen Strom trennt
die Spalte record_type Ereignis- und Wertzeilen. Gemeinsame Spalten sind schema_version, analysis_id,
module_id, event_id und revision. Ereigniszeilen tragen die übrigen Metadaten einschließlich Abschlussstatus,
Wertzeilen den Pfad, Typ, Wert, Einheit und Gültigkeitsgrund. Ein fehlerhaftes Ausgabeziel unterbricht den
Export mit Diagnose auf stderr. Eine fehlende Abschlusszeile kennzeichnet einen unvollständigen Strom.

### SPEC-028 — Zuordnung der Qualitätsprofile

Die folgenden Zuordnungen ergänzen die Akzeptanzfälle in Abschnitt 1. Im Bericht trägt ein Fall die
ursprüngliche Anforderungskennung und das ausgewertete Qualitätsziel. Ein Bereich umfasst beide Endpunkte.
Für jedes gelieferte Modul gelten darüber hinaus die auftragsweiten Prüfungen aus der ersten Gruppe.

| Funktionsbereich | Qualitätsziele | Auswertung |
|---|---|---|
| Auftragslauf | LH-QA-01, LH-QA-05 bis LH-QA-07, LH-QA-11 bis LH-QA-13 | Zeit, Zustand, RSS, Schutz |
| LH-FA-05 bis LH-FA-07 | LH-QA-02 bis LH-QA-04 | Tonfenster, Detektion je Kanalmodus, gemeinsamer Parametererfolg |
| LH-FA-11 bis LH-FA-25 | LH-QA-08, LH-QA-09 | Effekte, Akkorde, Noten, Quellen, Chorus und Refrain |
| LH-FA-26 bis LH-FA-31 | LH-QA-10 | Unabhängige Decoder, Parser und Schema-Roundtrip |
| LH-FA-32 bis LH-FA-38 | LH-QA-14 bis LH-QA-18 | Phase, Fehler, Summe, Revisionen und Limits |
| LH-FA-39 bis LH-FA-43 | LH-QA-19 bis LH-QA-21 | Rendern, Zielbearbeitung und Resynthese |
| LH-FA-44 bis LH-FA-55 | LH-QA-22 bis LH-QA-30 | Profile, Suchraum, Score, Rang, Ambiguität, Budget und Import |
| LH-FA-56 bis LH-FA-67 | LH-QA-31 bis LH-QA-37 | Klangquellen, Modulation, Filter, Routing und Stabilität |
| LH-FA-68 bis LH-FA-72 | LH-QA-38 bis LH-QA-41 | Stimmen, Ereigniszeit, Aliasenergie und Presets |
| LH-FA-73 bis LH-FA-75 | LH-QA-42 bis LH-QA-44 | Familienlabels, Parameter, Struktur und Renderfehler |
| LH-FA-76 bis LH-FA-77 | LH-QA-33, LH-QA-35, LH-QA-37 | Hybridpfade, Vektorgewichte und Kennlinien |
| LH-FA-78 bis LH-FA-86 | LH-QA-45 bis LH-QA-50 | Ordnung, Modelle, Modulation, Resonanz und Topologie |
| LH-FA-87 bis LH-FA-89 | LH-QA-51 bis LH-QA-54 | Referenz- und Blindvergleich, Verlauf, Ressourcen und Import |
| LH-FA-90 bis LH-FA-96 | LH-QA-55 bis LH-QA-57 | Transformation, Summenfehler, Raten und Quantisierung |
| LH-FA-97 bis LH-FA-103 | LH-QA-58, LH-QA-59 | Zuordnung, Trennung, Merkmalsfehler und lokaler Vergleich |
| LH-FA-104 bis LH-FA-110 | LH-QA-60, LH-QA-61 | Kennlinie, Steuerzeiten, inverse Güte und Schutz |
| LH-FA-111 bis LH-FA-116 | LH-QA-62, LH-QA-63 | Übertragung, Nachhall, Raumrichtung und Kanalzuordnung |
| LH-FA-117 bis LH-FA-122 | LH-QA-64, LH-QA-65 | Framezahl, Tonhöhe, Formanten und Bandverläufe |
| LH-FA-123 bis LH-FA-128 | LH-QA-66, LH-QA-67 | Raster, Zuordnungen, Klassen und Zeitgewichtung |
| LH-FA-129 bis LH-FA-135 | LH-QA-68, LH-QA-69 | Vorwärtsmodelle, Seeds, Trigger und Stimmenbezug |
| LH-FA-136 bis LH-FA-141 | LH-QA-70 | Unabhängige Metrikberechnung und Optimierungsverlauf |
| LH-FA-142 bis LH-FA-147 | LH-QA-71, LH-QA-72 | Zielmaske, Signalbewahrung, Modellkennzeichnung und Verzerrung |
| LH-FA-148 bis LH-FA-151 | LH-QA-73 | Laufzeit, Ratenwechsel, Routing und Zustandsübergabe |
| LH-FA-152 bis LH-FA-155 | LH-QA-74 | Wiederaufnahme, Blockgrenzen, Diagnose und Messberichte |

### SPEC-029 — Prüfablauf und Vergleichbarkeit

Die Referenzumgebung gemäß LH-QA-11 protokolliert CPU-Modell, Betriebssystem, Image-Digest und Build.
Für Zeitvergleiche dient der Median dreier Läufe auf vier x86-64-vCPUs mit 8 GiB im CPU-Profil.
Speicher-, Stabilitäts- und Abbruchgrenzen werden für jeden vorgeschriebenen Lauf einzeln kontrolliert.
Das Prüfmanifest hält Ein- und Ausgangszeitachsen, gültige Kanäle, Beobachtungszeiten und Filterlatenzen fest.
Nachträgliche Optimierung der Ausrichtung bleibt bei festem Zeitbezug ausgeschlossen.

Jedes Modul hat einen Erfolgsfall, einen Grenzfall und eine negative Probe mit vorab definiertem Prüfurteil.
Bei Dateiformaten vergleicht ein unabhängiger Leser die erzeugte Ausgabe mit dem Sollprofil. Für blinde
Rekonstruktionen trennt die Ausführung Beobachtungsdaten und Bewertungsreferenzen nach SPEC-025. Bei
wiederholtem Rendering variieren die Blockgrenzen, während Seeds und Ereignispositionen konstant bleiben.
Der Bericht trennt fachliche Abweichungen von Unterschieden in Laufzeitdaten und Abbruchstatus.

### SPEC-030 — Auftragsgrenzen und Ablauf

Ein Modul erhält vor dem ersten Block das validierte Profil und eine gemeinsame Zeitreferenz. Nach der
Initialisierung akzeptiert es geordnete Daten, Lücken oder ein Ende. Nach dem Ende sind weitere Eingaben
erst in einer neuen Analyse möglich. Bei Reset werden alle ausstehenden Revisionen verworfen. Ein Modulfehler
beendet seine abhängigen Pfade mit Fehlerort. Ein unabhängiger Pfad kann sein Ergebnis noch abschließen.
Die Gesamtanalyse weist einen technischen Fehler aus, wenn eine angeforderte Pflichtleistung scheitert.

Die synchrone Übergabe bietet Rückstau. Für eine Livequelle hält der Auftrag eine begrenzte Warteschlange.
Bei Auslastung werden der Beginn und die Dauer jedes bekannten Verlusts veröffentlicht. Ist die Position
nicht mehr ableitbar, endet der Auftrag kontrolliert. Gleichzeitige Aufträge verwenden getrennte Zustände.
Die Einhaltung der Zeit- und Speichergrenzen wird je Betriebsprofil geprüft.

### SPEC-031 — Qualitätsnachweis am Referenzsystem

Für die Verarbeitungsgeschwindigkeit misst der Auftrag die Zeit vom Start der Dateiverarbeitung bis zum
Abschluss unter gleichzeitiger Aktivierung von Grundanalyse, Ton- und Chorus-Erkennung. Die 60-s-Stereodatei
und der fortlaufende Referenzstrom bilden getrennte Fälle gemäß LH-QA-01 und LH-QA-12. Zum Vergleich der
Speicherprofile summiert der Beobachter ab Start mindestens sekündlich den RSS der Prozesse einschließlich
aller zugehörigen Kindprozesse. Der einstündige Stream verwendet dieselben wirksamen Grenzen wie der Auftrag.

Die Prüfung der Gerätesteuerung unterscheidet am digitalen Ausgang die vorher bekannte Ereignisposition und die
tatsächliche Ankunft eines Liveereignisses. Die lokale Syntheseauswertung verwendet das 95. Perzentil der
Ereignislatenzen gemäß LH-QA-38. Externe Gerätepuffer werden separat ausgewiesen. Für die Qualitätsprüfung
nach LH-QA-05 bleiben die fachlichen Ausgaben unabhängig von variablen Laufzeitfeldern vergleichbar.

### SPEC-032 — Auftragsbeispiel und Ereignisschlüssel

Ein Stereoauftrag mit 48 kHz übergibt zwei volle Blöcke von 1024 Frames und einen Rest von 352 Frames.
Die drei Intervalle [0,1024), [1024,2048) und [2048,2400) ergeben 50 ms. Eine Messung auf dem Restblock
verwendet 352 Frames als Nenner der quadratischen Mittelung. Für ein noch offenes Ereignis mit Kennung 7
ersetzt Revision 1 den Stand der Revision 0. Erst der Auftragsschluss beendet die Gesamtausgabe.

Eine alternative Eingabe mit gemeldeter Lücke [1024,2048) trägt die gleiche Endposition, aber nur 1376 gültige
Frames. Eine zusammenhängende Note von Frame 0 bis 2400 wäre in diesem Fall unzulässig. Der Vergleich prüft
Gesamtdauer, Zahl gültiger Frames und markierte Verlustdauer getrennt.

### SPEC-033 — Blockübergaben und Modulbindung

Ein Modul wird unter einer eindeutigen Kennung mit Profil, Zustandsfabrik und den nachstehenden Operationen
registriert. Doppelte Kennungen und unaufgelöste Pflichtports werden bei der Planung beanstandet.

| Operation | Eingang | Ausgang und Zustandswirkung |
|---|---|---|
| Planen | Modulprofil und effektive Werte | Geprüfte Ports, Raten, Ressourcen und Laufzeiten |
| Starten | Gebundener Plan, Abschnitt und Seed | Eigene leere Historie je aktivierter Instanz |
| Verarbeiten | Audioblock und fällige Ereignisse | Verbrauchte Frames, Ausgaben, Bedarf für den nächsten Schritt |
| Lücke | Position und Dauer | Getrennte Historie und markiertes Intervall |
| Abschließen | Ende der gültigen Eingabe | Verbleibende Ausgaben und endgültiger Abschluss |
| Abbrechen | Grund und Position | Bester verfügbarer Teilstand mit Kennzeichnung |
| Zurücksetzen | Effektive Konfiguration | Unabhängiger Auftrag mit neuer Kennung |

Eine Übergabe darf weniger Frames verbrauchen als angeboten. Der Aufrufer behält den unverbrauchten Rest.
Bei null Fortschritt weist das Modul den fehlenden Eingang oder die blockierte Ausgabe aus. Ohne solchen Grund
endet die Verarbeitung mit einer Diagnose. Samplefähige Module können intern auch einen einzelnen Frame
verarbeiten. Ein blockgebundenes Modul erhält über die Zeitaufbereitung sein eigenes Raster.
Der Erweiterungsnachweis aus LH-QA-06 verwendet dasselbe Profilformat wie die ausgelieferten Detektoren.

### SPEC-034 — Vergleichsprofile und Prüfgrößen

| Profil | Bindung | Prüfgröße |
|---|---|---|
| Offline-Build | LH-RB-02, LH-RB-03 | Containerlauf je Zielplattform mit deaktiviertem Netz |
| Wiederholung | LH-QA-05, LH-QA-30 | Gleiche Revisionen bei festem Budget, Seeds und identischer Umgebung |
| Quellen | LH-QA-09, LH-QA-20 | Eindeutige Paarung und getrennte Sollenergie je Spur |
| Optimierung | LH-QA-24, LH-QA-28 | Unabhängige Nachrechnung von J und Akzeptanz je Schritt |
| Lineare Filter | LH-QA-34, LH-QA-45 | Cutoff und Gain relativ zur unabhängigen digitalen Antwort |
| Nichtlinearität | LH-QA-46, LH-QA-48 | Pegelreihen, Anregung, Zustand und Einschwingintervall |
| Kaskaden | LH-QA-47, LH-QA-50 | Komplexes Produkt, kohärente Summen und Nullstellen |
| Filtersteuerung | LH-QA-36, LH-QA-49 | Getrennte Auswertung von Triggern und zeitvariabler Antwort |
| Paaranalyse | LH-QA-51, LH-QA-52 | Bekannte Anregung und blinde Hypothesen separat auswerten |
| Terminierung | LH-QA-39, LH-QA-73 | Ereignisposition vor und nach Raten- und Latenzausgleich |
| Faltung | LH-QA-56, LH-QA-62 | Länge, Ausrichtung, Impulsantwort und vollständiger Nachlauf |

Das Auswertungsprofil führt für jede Hypothese Prüfabschnitt, Kennung, Terminierungsgrund und Abdeckung.
Für dieselbe Referenz ist eine Auswertung bei abweichenden Grenzen nur mit eigenem Profil vergleichbar.
Bei einer kontrollierten Unterbrechung wird der letzte vollständige Zustand vor der Unterbrechung verwendet.
Die Prüfung des blinden Pfades erhält ausschließlich die dafür vorgesehenen Beobachtungen.

### SPEC-035 — Vertrag für Spektren und Zeitverläufe

Ein Spektralblock trägt pro Kanal die Fensterkennung, Transformationslänge, Hop, Zentrum auf der Quellzeit,
Anzahl gültiger Frames, Wertebereich und die Zuordnung der Koeffizienten zu ihren Frequenzbins. Das reelle
Halbspektrum hält für N Frames genau $\lfloor N/2\rfloor+1$ komplexe Werte. Zur Inversion wird die konjugierte Hälfte
ergänzt. Falls das Fenster nur einen Teil des Originals sieht, trägt der Block die Randmaske.

Ein Verlauf besteht aus geordneten Paaren von Frame und Messwert mit Einheit und Gültigkeit. Ein konstanter
Wert bleibt bis zum nächsten Stützpunkt gültig, wenn das Profil Halten deklariert. Eine ausdrücklich
markierte Lücke trennt zwei Verläufe. Bei einer automatisierten Änderung benennt der Datensatz neben
Ausgangs- und Zielwert die Interpolationsart und den genauen Zielframe.

### SPEC-036 — Revisions- und Suchprotokoll

Ein Suchlauf registriert die Annahmen vor der ersten Beobachtung. Jede Bewertung speichert Kandidatenkennung,
Elternkennung, Profil, Struktur, Parameter, Auswertungsintervalle, Kostenanteile, Rangstatus und Budgetverbrauch.
Die Entscheidung enthält den verletzten Grenzwert oder die gemessene Verbesserung. Die beste gültige Revision
und der letzte untersuchte Kandidat erhalten getrennte Verweise. Ein technischer Fehler kann deshalb die
Zustandsübernahme verhindern, während die Protokollierung den erfolglosen Versuch weiterhin abbildet.

Für den Blindvergleich stehen Goldlabels und trockene Spuren lediglich dem Prüfer zur Verfügung. Beim Vergleich
zweier Kontrollpaare mit gleicher Quelle und unterschiedlich langer Effektkette zählt jedes aktive Vorkommen
einer Stufe. Bei unveränderten übrigen Termen erhöht eine zusätzliche feste aktive Stufe den Standardwert J um
0,001. Bei $\lambda_C=0$ ändert sich J im selben Beispiel um null. Ein numerischer Gleichstand bleibt ausgewiesen.

### SPEC-037 — PCM-Freigabe und Modulzustände

Die Bibliothek stellt Audioblöcke leihweise bereit. Eine Aufnahme über die Lebensdauer eines Blocks hinaus
verwendet eine eigene Kopie oder die autorisierte lokale Eingabereferenz. Ein PCM-Puffer wird erst freigegeben,
wenn die beteiligten Pfade ihren Verbrauch bestätigt haben. Ein Resultat referenziert dauerhafte Artefakte über
eine Kennung und den Zeitbereich. Abschluss und Abbruch geben temporäre Bereiche nach der letzten Nutzung frei.

Bei einem Auftrag mit geplanter Änderung bezeichnet eine Revision immer genau einen aktivierten Graphen. Ein
Zustandswechsel unmittelbar vor Frame 1024 lässt den bisherigen Graphen die Frames [0,1024) rendern. Frame 1024
gehört dem Folgegraphen oder dem ausgewiesenen Übergang. Bei abgewiesener Änderung läuft derselbe alte Zustand
ohne zusätzlichen Reset weiter. Snapshot und Patch unterscheiden sich durch die enthaltene Verarbeitungshistorie.

### SPEC-038 — Vergleich am Dateiende und bei Störungen

Bei 48 kHz entsprechen 1024 Frames einer Blockdauer von rund 21,33 ms. Ein Ereignis an Position 1024 greift exakt
am Beginn des zweiten Blocks. Liegt EOF bei Position 1024, entstehen dadurch keine weiteren Aufnahmeframes.
Ein für Synthese deklarierter Nachlauf hat einen eigenen Ausgabebereich. Die Auswertung weist ihn auch dann aus,
wenn die letzte Analysebeobachtung bereits abgeschlossen ist.

Bei Überlastung begrenzt die Ausführung den wachsenden Arbeitsvorrat. Ein Live-Verlust mit bekannter Sampleposition
durchläuft die Lückenbehandlung aus LH-FA-02.a. Ein Ausfall des Ausgabekanals löst die technische Fehlerbehandlung
aus. Logs verzeichnen hierbei nur die Positions- und Statusfelder aus SPEC-017 und SPEC-021.

### SPEC-039 — Schutz und Freigabe am Eingang

Der lokale Pfad verarbeitet seine Testaufträge bei deaktiviertem Netz. Die Berechtigungsprüfung sperrt externe
Bindungen ohne Freigabe und ungültige Anmeldungen vor der Übergabe von Audiodaten. Die Prüfung nach LH-QA-13
kontrolliert die Ausgabe auf Zugangsdaten und Rohsamples. Ein Import schätzt die benötigten Frames, Tabellen,
Graphinstanzen und Arbeitspuffer vor der Reservierung. Der Decoder kontrolliert die tatsächlich verbrauchten
Bytes auch dann, wenn der Dateiheader eine kleinere Größe ankündigt. Die Schätzung allein gibt keine
nachträgliche Überschreitung frei.

### SPEC-040 — Laufzeitbeispiel für parallele Pfade

Der Messbericht bindet Quellrate, interne Rate, Kanalbelegung und Frameursprung an die jeweilige Profilrevision.
Für die Latenzberechnung bleiben Beobachtungszeit und Rechendauer eigene Größen. Beispielsweise bedeutet bei einem
Wandler mit 96 kHz intern eine Filterverzögerung von 15 internen Frames genau 7,5 externe Frames bei 48 kHz.
Bei einem zweiten Pfad mit zehn externen Frames erhält der kürzere Wandlerpfad daher zusätzlich 2,5 Frames
Ausgleichsverzögerung. Das Labor prüft das ausgerichtete Ergebnis im zugelassenen Nutzband.

### SPEC-041 — Betriebs- und Abnahmebeispiele

| Fall | Eingabe oder Bedingung | Prüfurteil |
|---|---|---|
| Ton und Effekt | Stille, Detektor erfolgreich ausgeführt | Keine gesicherte Note, Chorus unbestimmt |
| Lücke | Frame 1024 fehlt bei 48 kHz | Getrennte Ereignisse und eine markierte Lücke |
| Budget | Abbruch vor dem ersten gültigen Modell | Abbruchgrund und explizit kein Kandidat |
| Blockende | Automation auf Frame 1024 bei Hop 1024 | Einmalig am ersten Frame des Folgeblocks |
| Klassischer Patch | Gleicher Seed und lokale Ressourcen | Gleiche Ereigniszeit und Vergleich nach LH-QA-41 |
| Eingangsschutz | Externe Bindung ohne Freigabe | Kein Listener und technischer Fehler |
| Zeitachse | Unbekannter Versatz vor Residualbildung | Ablehnung vor der Subtraktion |

### SPEC-042 — Adaptergrenzen im Prüfprofil

Die lokale Prüfung unterscheidet die Build-Eigenschaften von den Eingangsrechten des Auftrags. Core erhält
bereits vorliegende PCM-Blöcke und Ereignisse. Full öffnet vor dem ersten Gerätezugriff die angeforderte
Schnittstelle mit konkreter Gerätekennung. Ein fehlender Aufnahmeadapter kennzeichnet diese Betriebsart
als nicht verfügbar. Lokale Dateiläufe benötigen während der Ausführung keine Netzverbindung.
Die Abnahme von LH-RB-01, LH-RB-02, LH-RB-03 und LH-RB-04 umfasst den getrennten Build, den jeweiligen
Integrationstest und einen netzisolierten lokalen Durchlauf auf der Pflichtplattform. Der Bericht weist
die Ergebnisse der gelieferten zusätzlichen Plattformen separat aus.

### SPEC-044 — Hexagonale Portverträge für Analyse und Rendering

Der Driving Adapter ruft einen Driving Port des Kerns auf. Der Kern ruft einen Driven Port auf,
dessen Vertrag ein Driven Adapter implementiert. Alle Ports verwenden die gemeinsamen
Zeit-, Block- und Ereignistypen aus SPEC-001 bis SPEC-004. Ein Auftrag besitzt je Lauf eine eigene Kennung.
Das Lieferprofil bestimmt, welche optionalen Fähigkeiten die Planung binden kann.

| Portrolle | Operation | Vertrag |
|---|---|---|
| Driving | Auftrag planen | Modulwahl, Parameter und Quellprofil ergeben Plan oder Diagnose vor Start |
| Driving | Lauf steuern | Start, Abschluss, Abbruch und Reset folgen SPEC-033 und SPEC-037 |
| Driving | PCM übergeben | Der Aufrufer liefert Block und Ereignisse und erhält den bestätigten Verbrauch |
| Driven | Audio lesen | Die Quelle liefert gültige Frames, Lücke, reguläres Ende oder technischen Fehler |
| Driven | Ressourcen auflösen | Kennung, Version und Fingerabdruck ergeben geprüfte lokale Daten oder Diagnose |
| Driven | Ergebnis veröffentlichen | Das Ziel bestätigt die Übernahme eines Ereignisses oder meldet Rückstau oder Fehler |
| Driven | Audio schreiben | Das Ziel bestätigt die übernommene Framezahl und den Abschluss des Mediums |

**Eingabehoheit.** Beim Planen bindet der Dienst je Eingabespur genau eine Betriebsart.
Bei direkter Übergabe ruft der Driving Adapter den Driving Port für PCM auf. Im Lesebetrieb fordert der Dienst über
den Driven Port für Quellen Blöcke an. Gleichzeitige Einspeisung auf derselben Spur scheitert mit SPEC-011.
Ein Adapter für Gerätedaten kann intern einen Puffer verwenden. Verluste folgen SPEC-013 und LH-FA-02.a.

**Ausgabehoheit.** Der Dienst weist die Revision vor dem Versand zu. Bei Rückstau bleibt dasselbe Ereignis
mit demselben Schlüssel aus SPEC-003 offen. Ein Ziel bestätigt die vollständige Übernahme oder signalisiert
Rückstau vor der ersten Übernahme. Nach einem teilweisen Schreibfehler meldet es SPEC-015. Der Dienst
beendet die Ausgabe auf diesem Ziel, damit kein zweiter Versuch eine beschädigte Zeile verlängert.
Der Driving Adapter erhält den Fehler über den Rückgabekanal auch bei ausgefallenem Ergebnisziel.

**Vertragsprobe.** Ein Speicheradapter liefert 1025 Frames als 1024 und 1, danach EOF. Der zweite Lauf
übergibt dieselben Frames direkt. Beide Aufträge verwenden dieselben Analysefenster und liefern nach
SPEC-025 äquivalente Ergebnisse. Das Testziel weist die erste Revision einmal mit Rückstau zurück.
Es bestätigt anschließend genau eine Kopie dieser Revision. Eine zweite Variante simuliert einen
Schreibfehler mitten im Abschluss und erwartet SPEC-015 sowie einen unvollständigen Ergebnisstrom.

### SPEC-045 — Entscheidungen bei mehrdeutiger Evidenz

Ein ausgeführtes Modul meldet bei konkurrierenden, fachlich untrennbaren Erklärungen `unbestimmt` gemäß
SPEC-003. Jeder Kandidat behält Kennung, Intervall, Evidenz und Gegenhypothese. Bei einer ausgelassenen
Prüfung bleibt der Ausführungsgrund sichtbar. Für gelieferte Module gelten folgende Entscheidungsfälle.

| LH-FA | Auslöser | Entscheidung und Kontrollfall |
|---|---|---|
| 14 | Gleichfrequente Quellen ohne trennende räumliche oder zeitliche Evidenz | Gemeinsame Energie als ungeklärt ausweisen. Ohne Quellenmerkmale bleibt die Liste sicherer Zuordnungen leer. |
| 17–21 | Vibrato gegen Tonwechsel, Tremolo gegen Anschläge, Delay gegen Rhythmus, Reverb gegen Quellenausklang oder Distortion gegen Eigenobertöne | Bei fehlender Trennbarkeit erhält der betroffene Detektor das Urteil unbestimmt. Das Urteil anderer Detektoren bleibt erhalten. |
| 22–23 | Überlagerte Effekte oder unaufgelöste Kopien | Alle plausiblen Erklärungen mit eigener Kennung erhalten. Jeder nicht identifizierbare Einzelparameter trägt null und den Grund. Ein gesicherter Gruppenbefund bleibt gültig. |
| 25 | Instrumentalstück mit gleich plausiblen Wiederholungsgruppen | Die Gruppen erhalten Alternativstatus. Fehlt tragfähige Struktur, bleibt die Refrainentscheidung unbestimmt. |
| 40 | Ziel und Begleitspur teilen einen untrennbaren Anteil | Für den Anteil unbestimmt melden und im Standardlauf die Originalsamples erhalten. |
| 48 | Keine geprüfte Struktur erklärt die Beobachtung im vereinbarten Fehlerbereich | Bei ausgeschöpftem Modellraum Modellabweichung melden, bei unvollständiger Suche unbestimmt samt Abdeckung. |
| 75 | Zwei verschiedene renderbare Patches sind gemäß LH-QA-26 gleichwertig | Beide Patchkennungen als Alternativen ausgeben. Die Sortierung wählt ausschließlich die Darstellungsfolge. |
| 97 | Kreuzung mit gleichwertigen Spurfortsetzungen | Gesicherte Identitäten am letzten eindeutigen Fenster beenden und beide Anschlüsse als Kandidaten führen. Stille erzeugt keine gesicherten Partials. |
| 128 | Ähnliche Abschnitte oder gleichzeitig aktive Instrumente | Überlappende Labels mit eigener Evidenz führen. Bei fehlender Trennbarkeit bleibt die Einzelzuordnung offen. |

**Prüfpaar.** Zwei identische Kopien mit identischer Kanalposition liefern dieselbe Mischung wie eine
einzelne Kopie doppelten Pegels. Die Analyse darf daraus keine gesicherte Stimmenzahl ableiten.
Beim Export und erneuten Einlesen bleiben Alternativen, fehlende Werte und ihre Gründe erhalten.

### SPEC-046 — Zeitauflösung, Medien und Zustandsgrenzen

**LH-FA-13.** Der Export rundet absolute Positionen auf den nächsten Tick, halbe Ticks nach oben.
Jede Note behält ihre eigene Endposition auch bei überlappender gleicher Tonhöhe. Für positive Solldauer
darf das Ende frühestens einen Tick nach dem Beginn liegen. Der Export prüft nach dieser Korrektur
Beginn und Dauer separat gegen die 10-ms-Grenze. Bei Überschreitung stoppt die Freigabe mit SPEC-015.
Bei 120 BPM und 960 Ticks je Viertel liefern [0, 0,1 ms) und [0, 125 ms) auf getrennten Kanälen
die Tickintervalle [0,1) und [0,240). Die unabhängige Rücklesung muss beide Enden getrennt erkennen.

**LH-FA-28 und LH-FA-153.** Ein ungültiges Format oder eine Blocklänge außerhalb der im Plan erlaubten
Kapazität scheitert vor dem ersten Zugriff mit SPEC-012. Ein gültiger Restblock mit einem Frame ist zulässig.
Ein Verbindungsfehler bricht den Lesepfad mit technischer Diagnose am ersten offenen Frame ab.
Die letzte bestätigte Revision bleibt erhalten. Bei erreichbarem Ergebnisziel folgt ein fehlerhafter
Abschluss mit der letzten bestätigten Position. Bei ausgefallenem Ziel greift SPEC-015.
Eine bekannte, überbrückbare Lücke folgt SPEC-013. Ein Verbindungsverlust gilt nicht als reguläres EOF.

**LH-FA-33, LH-FA-34 und LH-FA-149.** Vor dem Rendern prüft die Planung je Komponente die bekannte Einheit,
$0\le\text{Beginn}<\text{Ende}\le\text{Auftragslänge}$ und eine eindeutige Kanalabbildung.
Verschiedene Komponenten dürfen sich
überlappen. Widersprüchliche Intervalle derselben Revision und unbekannte Einheiten scheitern mit SPEC-016
beim Modellimport oder SPEC-011 bei direkter Vorgabe. Ein fehlender Versatzausgleich, zwei verschiedene
Positionen für denselben Zeitanker oder Uhren ohne gültige Abbildung verhindern Vergleich und Subtraktion.
Die Diagnose nennt Pfad und beide Zeitbasen. Die Ablehnung erfolgt vor Änderung der Ausgangsdaten.

**LH-FA-42 und LH-FA-50.** Vor der Freigabe prüft der Dienst alle Pflichtressourcen, Einheiten und endlichen
Zahlen. Ein Schätzwert ohne Evidenz erhält den definierten Fehlstatus. Ein nicht darstellbarer Parameter
stoppt den Export vor Veröffentlichung. Eine unzulässige Annahme oder Lücke außerhalb des Quellintervalls
stoppt die Reparatur vor dem ersten Schreibzugriff. Die Quelle bleibt als unveränderliche Referenz verfügbar.

### SPEC-047 — Annahme von Suchschritten und Bewertungsfehler

| LH-FA | Regel vor Übernahme einer Revision |
|---|---|
| 36 | Liefert ein vollständig ausgewerteter Durchgang keine zulässige zusätzliche Komponente mit ausreichender Verbesserung gemäß LH-FA-38.a, endet die Erweiterung mit dem bisherigen Modell und dem Grund „keine zusätzliche Evidenz“. |
| 46 | Fehlt der vereinbarte Vergleichsausschnitt oder ist der Score ungültig, bleiben Rang und Score null mit Grund. Ein ausdrücklich geplantes In-Sample-Profil behält eine eigene Vergleichsgruppe. |
| 52 | Die Planung zählt freie Kennungen nach der Bindung erneut. Ein abweichender Zähler oder ein unzulässiges Komplexitätsgewicht macht den Kandidaten ungültig und schließt ihn aus der Rangbildung aus. |
| 53 | Eine unzulässige Störung oder undefinierte Zielfunktion liefert den Status „nicht auswertbar“ samt Parameter und Richtung. Die Probe ändert die Ausgangsrevision nicht. |
| 88 | Fehlende Anregung lässt das Ergebnis unsicher. Unzulässige Annahmen stoppen die Planung mit SPEC-011. Beim Budgetende liefert SPEC-014 die beste gültige Hypothese mit Teilstatus oder ausdrücklich keinen Kandidaten. |
| 109 | Im Paarmodus ist die zeitlich passende Referenz Pflicht. Fehlt sie, folgt SPEC-012 vor der Schätzung. Blindanalyse setzt einen eigenen Auftrag voraus. |

**LH-FA-141.** Die Planung prüft jedes Gewicht auf Endlichkeit und einen Wert ≥0. Für jedes positive
Gewicht ist eine endliche Skala größer null Pflicht. Ein Verstoß ergibt SPEC-011 mit Schlüssel und Term
vor dem ersten Rendering. Eine fehlende Skala bei Gewicht null ist zulässig. Harte Bedingungen gelten weiter.
Bei Teilwert 6, Skala 3 und Gewicht 0,5 beträgt der Beitrag 1. Bei gleicher Konfiguration mit Skala null
entsteht kein Score. Ein verworfener Versuch ersetzt niemals die beste gültige Revision.

### SPEC-048 — Referenzzustände und Grenzen des Synthesegraphen

Die folgenden Regeln präzisieren die Referenzprofile. Abweichende gelieferte Profile deklarieren ihre
Grenzen vor der Planung und erfüllen die jeweils verbindlichen Qualitätsgrenzen.

| LH-FA | Randbedingung und erwartete Zustandsänderung |
|---|---|
| 58 | Das Referenzprofil prüft 0,1 und 0,9 als eingeschlossene Grenzen. Der positive Bereich ist [0, Pulsweite). Reset setzt die normierte Startphase vor der Samplebildung. Bei 100 Positionen j/100 sind 10 bzw. 90 Positionen positiv. |
| 63 | Bei Nullzustand und Nullanregung bleibt jede Verzögerungsleitung still. Bei positiver Dämpfung sinkt die Energie einer frei ausklingenden Referenzsaite je vollständigem Umlauf. |
| 64 | Auch am oberen Resonanzrand gelten die vor Aktivierung gebundene Amplitudengrenze und LH-QA-37. Vor Freigabe eines Frames prüft der Schutzpfad Endlichkeit und den kleineren Wert aus Profilgrenze und Standardgrenze 16 im Standardprofil. |
| 67 | Ein offener optionaler Audioeingang liefert Stille, ein additiver Steuerport null, ein multiplikativer Faktor eins. Bei Feedbackgain null wird der Rückführungsbeitrag null. Die Zyklusprüfung bleibt aktiv. |
| 68 | Noten außerhalb 0–127 und unbekannte Freigabekennungen erzeugen eine Diagnose. Eine veraltete Kennung kann keine Ersatzstimme beenden. Am Abschnittsende werden alle noch zugeordneten Stimmen freigegeben. |
| 78 | Ohne Vorgabe startet jede Kanalhistorie bei null. Für den Tiefpass mit Anfangswert v und Eingang null ist der erste Wert Pol mal v bei vorherigem Eingang null. Das Profil verlangt 0 < fc < fs/2 einschließlich gültiger innerer Profilgrenzen. |
| 131 | Der autonome Zweig führt die Folge aus dem gespeicherten Startwert auch bei Nullanregung fort. Bei $x_0=0$ bleibt die Folge null. Ein externer Anregungszweig mit Nullzustand und Eingang null bleibt still. |
| 133 | Der Plan zählt alle gleichzeitig benötigten Unterstimmen und Module vor der Aktivierung. Überschreitet die Summe das Budget, meldet er SPEC-014 mit Bedarf und Limit und verwirft den neuen Plan. |

### SPEC-049 — Messgültigkeit und Schutz bei Signalbearbeitung

| LH-FA | Prüfung und Ergebnis |
|---|---|
| 91 | Bei zu kurzer Eingabe nennt der Bericht je Band die fehlende Fensterlänge. Ohne gültiges duales Fenster bleibt die Analyse verfügbar und der inverse Pfad gesperrt. |
| 92 | Bei Betrag null sind Phase und alle angrenzenden Frequenzdifferenzen unbestimmt. Nicht endliche Eingaben ergeben SPEC-012. Nicht ganzzahlige, vertauschte oder außerhalb [1−N, M−1] konfigurierte Laggrenzen ergeben SPEC-011 vor der Suche. |
| 94 | Eine nicht perfekt rekonstruierende Bank trägt den Profilstatus eingeschränkt. Der Bericht enthält nach Laufzeitausgleich maximale absolute Sampleabweichung, Testsignal und gültigen Bereich. |
| 100 | Jeder Leistungsbin muss endlich und ≥0 sein. Ein negativer oder nicht endlicher Bin liefert SPEC-012 mit Kanal, Fenster und Bin vor jeder Normierung. |
| 106 | Bei deaktivierter Dynamik eines Bandes durchläuft das Teilband den Latenzausgleich mit Gain eins. Der Vergleich gegen dieselbe neutrale Filterbank prüft die Summe gemäß LH-QA-60. |
| 112 | Reicht der gültige Abfall für das gebundene Fitintervall nicht aus, bleibt die jeweilige Größe RT60 oder EDT unbestimmt. Eine erlaubte Hochrechnung trägt Messbereich und Status Extrapolation. |
| 113 | Eine instabile inverse Hypothese beendet den Renderlauf vor Ausgabe der betroffenen Samples. Die Diagnose nennt die letzte stabile Position. Das Original bleibt erhalten. |
| 143, 144 | Jede Reparaturmaske muss zur Kanalzahl und Framezahl passen. Intervalle erfüllen 0 ≤ Start < Ende ≤ Länge. Widersprüchliche Markierungen desselben Samples ergeben SPEC-012 vor Bearbeitung. |
| 147 | Das Zweitonprofil verlangt zwei verschiedene positive Testfrequenzen unter Nyquist. Jedes ausgewertete Produkt muss im deklarierten Messband unter Nyquist liegen. Bei Verletzung folgt SPEC-011 vor Anregung. |
| 155 | Fehlende Pflichtreferenz, ungültige Anregungsdefinition oder unvereinbares Sollraster führen vor der Messung zum technischen Fehler SPEC-011. Ein gültiges Profil mit zu schwacher tatsächlicher Anregung liefert fachlich unbestimmt. |

Für LH-FA-155 prüft ein Kontrollpaar denselben stummen Eingang. Mit gültiger Referenz bleibt die Messung
unbestimmt. Ohne Pflichtreferenz scheitert bereits die Planung. Der Ergebnisvergleich prüft Ausführungsstatus
und Zahlenwert getrennt.

### SPEC-050 — Referenzauftrag für WAV, Pegelmessung und JSONL

Der Auftrag verbindet LH-FA-01, LH-FA-03, LH-FA-04, LH-FA-08, LH-FA-26, LH-FA-27 und LH-FA-29.
Die folgende Aufrufform legt die Argumente des CLI-Referenzprofils fest.

```text
dsp-analyser analyze --input probe.wav --module level --window-frames 1024 --hop-frames 1024 --format jsonl
```

Der Driving Adapter übergibt den Pfad als lokale Quellreferenz. Das Profil bindet den Driven Adapter für
WAV und den Driven Adapter für JSONL auf stdout. Die Bibliotheksprobe bindet dieselbe Modulkennung
`level`, dieselben Fenster und ein Speicherziel. Sie liefert die dekodierten Werte über den Driving Port
für PCM. Ein interner Spektrumpfad erzeugt bei dieser Modulwahl keine zusätzlichen öffentlichen Ereignisse.

**Referenzdatei.** RIFF/WAVE mit genau einem fmt- und einem data-Chunk, PCM-Formatcode 1, mono,
48 000 Hz, 16 Bit signed Little Endian, zwei Bytes je Frame, 96 000 Bytes/s. Der fmt-Chunk trägt 16 Bytes,
der data-Chunk 2050 Bytes. Das RIFF-Größenfeld beträgt 2086, die gesamte Datei umfasst 2094 Bytes.
Die ersten 1024 Frames enthalten 256 Wiederholungen von (−16384, 0, 16384, 0). Frame 1024 enthält null.

**Fenster.** Der Auftrag verwendet je Kanal ein rechteckiges Pegelfenster. Das erste beginnt bei Frame 0.
Der Hop bestimmt den nächsten Beginn. Die Blockaufteilung des Decoders beeinflusst keine Fenstergrenze.
Bei EOF entsteht je angefangenem Fenster mit mindestens einem echten Frame eine endgültige Messung.
Die Ausgabe ordnet zuerst nach Fensterbeginn und dann nach Kanalindex ab null. Für diesen Auftrag entstehen
genau zwei Messungen und ein Abschluss. Ein WAV mit leerem Datenbereich liefert nur den Abschluss [0,0).

| Intervall | Gültige Frames | Quadratsumme | RMS in FS | Peak in FS | RMS in dBFS |
|---|---:|---:|---:|---:|---:|
| [0,1024) | 1024 | 128 | $\sqrt{1/8}$ | 0,5 | −9,030899869919436 |
| [1024,1025) | 1 | 0 | 0 | 0 | null mit Grund Stille |

Die Kontrolle berechnet die Quadratsumme aus den Integercodes dividiert durch $32768^2$.
Der Vergleich verlangt exakte Positionen, Kanalindizes, Status und Ereigniszahlen. Für diese Probe gelten
absolute Fehlergrenzen von $10^{-6}$ FS und $10^{-5}$ dB. Strengere Grenzen des Lastenhefts behalten Vorrang.
Als Gegenprobe teilt die Bibliothek die Eingabe in 63, 961 und 1 Frames und danach in 1025 einzelne Frames.
Beide Aufteilungen liefern dieselben Zeitbereiche und Messwerte gemäß SPEC-025.

### SPEC-051 — Ereignisfelder im JSONL-Referenzauftrag

Der Driven Adapter schreibt je bestätigtem Datensatz ein UTF-8-Objekt mit abschließendem LF.
Die Schlüsselreihenfolge ist für den Vergleich unerheblich. Die nachstehenden Schreibweisen binden die
Feldwerte des Referenzauftrags für Schema 1.0 gemäß SPEC-003 und SPEC-027.

| Feld | Typ und Regel |
|---|---|
| schema_version | Zeichenkette „1.0“ |
| analysis_id, module_id, event_id, section_id | Nicht leere Zeichenketten. Die Analysekennung ist je Lauf neu. |
| revision, start_frame, end_frame | Nichtnegative Ganzzahlen mit start_frame ≤ end_frame |
| rate_hz | Positive ganze Zahl der ursprünglichen Zeitbasis |
| kind | Für diesen Auftrag „measurement“ oder „completion“ |
| execution | „executed“, „not_executed“ oder „technical_error“ |
| detection, confidence | Bei Pegelmessung und Auftragsabschluss jeweils JSON-null |
| final | Boolescher Wert, bei beiden Messungen und beim Abschluss wahr |
| values | Objekt mit eindeutigen Feldnamen. Jeder Messwert enthält value, unit, status und reason. |
| completion_status | Bei Messungen null, beim Abschluss „complete“, „incomplete“, „cancelled“ oder „failed“ |

**Lesebeispiel.** Die Tabelle stellt drei aufeinanderfolgende Zeilen mit der Beispielkennung „A“ dar.
Alle tragen section_id „0“, rate_hz 48000, revision 0 und execution „executed“.

| module_id | event_id | kind | start_frame | end_frame | completion_status |
|---|---|---|---:|---:|---|
| level | 0:0 | measurement | 0 | 1024 | null |
| level | 1024:0 | measurement | 1024 | 1025 | null |
| analysis | end | completion | 0 | 1025 | complete |

Die Kennung einer Pegelmessung kombiniert Fensterbeginn und Kanalindex als Dezimalzahlen mit Doppelpunkt.
Das Profil verwendet einen durchgehenden Abschnitt. Das Abschlussereignis enthält ein leeres Werteobjekt.
Für die zweite Messung lautet das vollständige Feld `values` in lesbarer Darstellung wie folgt.

```json
{
  "rms": {"value": 0, "unit": "FS", "status": "valid", "reason": null},
  "peak": {"value": 0, "unit": "FS", "status": "valid", "reason": null},
  "rms_dbfs": {"value": null, "unit": "dBFS", "status": "undefined", "reason": "silence"}
}
```

Ein Leser weist ein inkompatibles Hauptschema vor der ersten fachlichen Übernahme zurück. Eine ungültige
Zeile nach bestätigten Ereignissen kennzeichnet den Empfang als fehlerhaft. Bereits bestätigte Revisionen
bleiben verfügbar. Ein abgeschnittenes letztes Objekt zählt weder als Ereignis noch als Abschluss.

### SPEC-052 — Rückstau, Abschluss und Abbruch am Driving Port

Der Driving Port gibt je Aufruf die verbrauchte Framezahl, den Folgezustand und eine optionale Diagnose
zurück. Die Verbrauchsbestätigung bezieht sich auf den angebotenen Eingabeblock. Die Bestätigung am
Driven Port für Ergebnisse bezieht sich auf die betreffende Revision. Beide Fortschrittsangaben gelten
unabhängig voneinander. Der Dienst übernimmt ausstehende Resultate gemäß SPEC-037 in eigenen Speicher.

| Zustand und Aufruf | Wirkung | Rückgabe |
|---|---|---|
| Aktiv, Ziel meldet Rückstau nach 1024 verbrauchten Frames | Revision 0 zurückhalten und weitere Leseanforderungen pausieren | 1024 verbraucht, Ziel blockiert |
| Ziel blockiert, Verarbeitung fortsetzen | Zuerst dieselbe Revision erneut anbieten | Bei erneutem Rückstau null weitere Frames verbraucht |
| Aktiv, reguläres Ende | Restfenster einmal bilden, danach Abschluss anbieten | Nach Bestätigung abgeschlossen |
| Abschluss blockiert, erneut abschließen | Nur ausstehende Ausgaben zustellen | Keine erneute Fensterbildung |
| Abgeschlossen, erneut abschließen | Gespeicherten Abschluss zurückgeben | Keine weitere Ausgabe |
| Aktiv, Benutzerabbruch | Einlesen stoppen, vorläufige Befunde als Teilstand erhalten | Abgebrochen bei erreichbarem Ziel |
| Terminaler Zustand, weitere PCM-Übergabe | Block unverändert zurückweisen | Null Verbrauch und SPEC-011 |
| Terminaler Zustand, Reset | Historie leeren und neue Analysekennung vergeben | Bereit gemäß SPEC-033 |

Ein technischer Zielausfall hat Vorrang vor einem noch unbestätigten Abschluss. Die Bibliothek gibt SPEC-015
an den Aufrufer zurück. Die CLI schreibt die Diagnose auf stderr. Bei vollständig bestätigtem Erfolg gilt
Exitcode 0, auch bei fachlich unbestimmten Werten. Das Analyseprofil verwendet 2 für ungültige Argumente
oder Konfiguration, 1 für technische Ein- und Ausgabefehler, 3 für einen unvollständigen Budgetabschluss
und 4 für einen bestätigten Benutzerabbruch.

**Fehlerprobe.** Der Schreiber übernimmt zunächst nur einen Teil einer Zeile und scheitert anschließend.
Der Dienst beendet den Versand genau dort. Die Rückgabe meldet SPEC-015 und Exitcode 1 an der CLI.
Eine zweite Probe weist vor dem ersten Byte dieselbe Revision zweimal wegen Rückstau zurück und bestätigt
den dritten Versuch. Der Ergebnisstrom enthält die Revision genau einmal und endet regulär.

### Fachliche Referenzverfahren und Abnahmeverträge

Die Prüfsteuerung legt zunächst die Fallbasis gemäß SPEC-053 fest. Die Messregeln aus SPEC-054 bis SPEC-060
bestimmen das Urteil. SPEC-061 und SPEC-062 beschreiben interne Rechenschritte der Analyse. Die Vergleiche
aus SPEC-063 bis SPEC-066 prüfen Zeitverhalten, Schutzgrenzen und die Konsistenz des Rekonstruktionspfades.

### SPEC-053 — Prüfdatensatz und unabhängige Auswertung nach LH-QA-11

Jeder Prüfauftrag bindet vor dem ersten Lauf eine unveränderliche Fallliste. Eine Prüfposition besteht aus
Korpusversion, Fallkennung, Quellgruppe, Profil, Kanalmodus, Sollzeitbereich und erwarteter Ergebnisart.
Die Quellgruppe fasst Schnitte, Kanalvarianten und Bearbeitungen derselben Ausgangsaufnahme zusammen.
Die Prüfsteuerung vergleicht die Mengen der Gruppenkennungen von Entwicklung und Abnahme vor dem Dekodieren.
Ein gemeinsamer Ursprung sperrt das betroffene Prüfprofil. Unterschiedliche Dateinamen oder Prüfsummen allein
belegen die Trennung der Gruppen nicht.

| Feld im Fallmanifest | Inhalt und Prüfung |
|---|---|
| case_id, group_id | Eindeutiger Fall und ursprüngliche Quellgruppe |
| input_digest, reference_digest | Fingerabdrücke der tatsächlich gelesenen Eingabe und Sollbeschreibung |
| profile_id, profile_version | Festes Auswerteprofil mit Fenstern, Grenzen und Zuordnungsregel |
| rate_hz, channels, frame_count | Zeitbasis, geordnete Kanäle und erwartete Nutzlänge nach Dekodierung |
| evaluation_frame | Vorab gebundener Auswertepunkt bei einem Clipurteil |
| expected_intervals | Sollstatus und Kennung je halboffenem Intervall in Originalframes |
| eligibility, exclusion_reason | Eignung je Messgröße mit vorab dokumentierter Begründung |
| source_kind, seed | Herkunft und gegebenenfalls Startwert des Referenzgenerators |

Eine fehlende Pflichtangabe stoppt die Freigabe des Korpus. Ein nachträglicher Ausschluss aufgrund einer
schlechten Schätzung verändert die Bewertung. Deshalb gehört jede nachträgliche Korrektur der Referenz
in eine neue Korpusversion. Der Vergleich zweier Läufe nennt beide Versionen und die Zahl gemeinsamer Fälle.

**Trennung der Rollen.** Der Auftragseingang erhält die freigegebene Konfiguration und das Testsignal.
Die Prüfsteuerung hält Grundtonlisten, Effektlabels und isolierte Sollspuren bis zur Auswertung zurück.
Im deklarierten Paarmodus erhält der Dienst zusätzlich die vertraglich erforderliche Eingangsreferenz.
Beispielsweise darf die Systemidentifikation den Anregungsimpuls lesen. Die unabhängig bestimmte
Sollantwort des zu identifizierenden Systems bleibt beim Prüfer.

**Vollständigkeitsprüfung.** Vor dem Vergleich erzeugt die Prüfsteuerung eine Zeile je erwartetem Fall,
Kanalmodus und Ziel. Jede Zeile beginnt im Zustand ausstehend. Die Auswertung trägt genau ein Prüfurteil
oder einen Ausfallgrund ein. Mehrere Revisionen desselben Ergebnisses werden gemäß SPEC-003 zusammengeführt.
Ein fehlender Abschluss kennzeichnet den Lauf als unvollständig. Bereits gezählte Ausfälle bleiben im Bericht.

Die Abnahme prüft die Mindestumfänge aus LH-QA-11 vor der ersten Quotenberechnung. Bei zu kleinem Korpus
bleiben die erreichten Zähler sichtbar. Die betroffene Gruppe erhält den Status „Nachweis fehlt“.
Eine optionale Erweiterung besitzt ein eigenes Liefermerkmal aus LH-FA-03.a. Die Ergebnisliste unterscheidet
eine vereinbarte Auslassung von einem Ausfall während der Prüfung eines gelieferten Moduls.

### SPEC-054 — Zuordnung mehrstimmiger Grundtöne nach LH-FA-05 und LH-QA-02

**Zeitraster.** Das erste Auswertefenster beginnt am Zeitursprung der Aufnahme. Das Fenster mit Index j
hat die Grenzen [j/10, (j+1)/10) in Sekunden und die Mitte (2j+1)/20. Die Prüfung vergleicht Zeitpunkte
durch Kreuzmultiplikation mit der Originalrate. Dadurch verschiebt selbst eine ungerade Rate keinen Ton
an einer Intervallgrenze. Ein Sollintervall [a,b) trägt seinen Ton genau für $a\le t_{\mathrm{Mitte}}<b$ bei.
Liegen Beginn und Ende benachbarter Noten genau auf der Mitte, nimmt nur die neue Note teil.

Die Fallliste beschreibt stabile Zeitbereiche, tonlose Bereiche, Stille und explizit ausgeschlossene
Übergänge. Ein vollständig tonloses Prüfintervall besitzt eine leere Sollmenge. Ein offener Rest, dessen
Fenstermitte außerhalb der gültigen Aufnahme liegt, erzeugt keine zusätzliche Referenzposition.
Eine PCM-Lücke in einem verpflichtenden Prüffenster bleibt als Ausfall im Bericht.

**Kandidaten.** Der Prüfer übernimmt pro Spur die letzte gültige Revision für den Zeitpunkt. Er zählt
jede gesicherte Frequenz einmal pro aktiver Spur. Ein Protokoll mit mehreren Revisionen derselben Spur
liefert folglich eine Vorhersage. Zwei verschiedene gesicherte Spuren derselben Frequenz bleiben zwei
Vorhersagen. Eine unbestimmte Schätzung erzeugt keine bestätigte Vorhersage.

##### Zuordnungskosten in Cent

$$
d(f,g)=\left|1200\log_2\!\left(\frac{g}{f}\right)\right|
$$

Die Sollfrequenz $f$ und die Schätzung $g$ sind positiv und in Hz angegeben.
Eine Kante ist bei Kosten bis einschließlich 50 Cent zulässig.

Der Prüfer führt die folgenden Entscheidungen in dieser Reihenfolge aus.

1. Maximiere die Anzahl disjunkter zulässiger Paare.
2. Minimiere bei gleicher Anzahl die Summe der absoluten Centabweichungen.
3. Verwende bei identischer Summe die kleinste Folge stabiler Schätzkennungen in Sollreihenfolge.
   Eine fehlende Kennung sortiert nach jeder vorhandenen Kennung.

Eine unabhängige Referenz kann für das Vier-Ton-Profil die zulässigen Teilzuordnungen vollständig aufzählen.
Sie startet mit der ersten Sollposition, verzweigt für jede noch freie zulässige Vorhersage sowie für
„fehlend“ und vergleicht die vollständigen Blätter anhand der drei Regeln. Ein Kandidat darf innerhalb
eines Zweigs nur einmal verwendet werden. Die Vorhersageliste bleibt während dieser Suche unverändert.

**Gegenbeispiel zur lokalen Wahl.** Bezogen auf dieselbe Referenz liegen Sollwerte bei 0 und 60 Cent,
Vorhersagen bei 20 und −40 Cent. Die Kosten lauten wie folgt.

| Sollposition | +20 Cent | −40 Cent |
|---|---:|---:|
| 0 Cent | 20 | 40 |
| 60 Cent | 40 | 100, außerhalb der Toleranz |

Die lokale Wahl der nächsten Vorhersage für 0 Cent ließe die zweite Sollposition frei.
Die vollständige Zuordnung verbindet 0 mit −40 und 60 mit +20. Sie liefert zwei Treffer und einen
Medianfehler von 40 Cent. Der F1-Wert beträgt eins, das Ziel von 25 Cent für die Frequenz bleibt verfehlt.
Der Bericht führt beide Entscheidungen getrennt.

**Aggregation.** Bei m Paaren, r Solltönen und p gesicherten Schätzungen entstehen
$\mathrm{TP}=m$, $\mathrm{FN}=r-m$ und $\mathrm{FP}=p-m$.
Für jede Polyphoniegruppe und für das gesamte Korpus summiert der Prüfer zunächst die drei Zähler.

##### Micro-F1

Anschließend berechnet er den Micro-F1 aus den summierten Zählern.

$$
F_1=\frac{2\,\mathrm{TP}}{2\,\mathrm{TP}+\mathrm{FP}+\mathrm{FN}}
$$

Eine leere Summe im Nenner ergibt „keine auswertbaren Ereignisse“.
Die Medianbildung verwendet die absoluten Fehler aller Treffer aus stabilen Referenzintervallen.
Bei gerader Trefferzahl gilt das arithmetische Mittel der beiden mittleren Fehler.

| Fenster | Soll | Gesichert | Paare | TP | FP | FN |
|---|---:|---:|---:|---:|---:|---:|
| Akkord | 3 | 3 | 2 | 2 | 1 | 1 |
| Einzelton mit unbestimmtem Urteil | 1 | 0 | 0 | 0 | 0 | 1 |
| Tonloser Abschnitt mit falscher Note | 0 | 1 | 0 | 0 | 1 | 0 |
| Stille ohne Befund | 0 | 0 | 0 | 0 | 0 | 0 |

Dieses Beispiel liefert 4/(4+2+2) = 0,5. Der Bericht weist zusätzlich die Anzahl geprüfter Negativfenster
und die Zahl solcher Fenster mit mindestens einem Fehlalarm aus. Dadurch bleibt die Prüfung von Stille
auch dann sichtbar, wenn sie den numerischen F1-Nenner unverändert lässt.

### SPEC-055 — Effekterkennung je Kanalmodus nach LH-FA-06 und LH-FA-15 bis LH-FA-22

Die Prüfsteuerung expandiert jedes beschriftete Beispiel in genau eine Zeile je gefordertem Detektor.
Eine Mischung mit Vibrato und Delay besitzt je eine positive Zeile für Vibrato und Delay. Bei fehlendem
Tremolo trägt die Tremolo-Zeile ein negatives Soll. Das Dry-Urteil entsteht separat gemäß LH-FA-22.a.
Ein positiver Befund für Delay darf das Urteil eines anderen Detektors weder ersetzen noch löschen.

**Entscheidungszeit.** Der Prüfer liest den im Manifest hinterlegten Zeitpunkt auf der Originalachse.
Ein Ereignis trifft ihn, wenn start_frame ≤ evaluation_frame < end_frame. Pro Ereignisschlüssel zählt die
für diesen Prüfzeitpunkt freigegebene Revision. Ein späterer erfolgreicher Ausschnitt darf einen schwierigen
Prüfzeitpunkt nicht verdrängen. Widersprechen sich zwei endgültige Urteile derselben fachlichen Detektion
für denselben Zeitpunkt, meldet der Prüfer einen Vertragsfehler mit beiden Kennungen.

| Erwartung | Erkannt | Nicht erkannt | Unbestimmt | Technischer Fehler oder fehlender Pflichtbefund |
|---|---|---|---|---|
| Positiv | TP | Verpasst | Unsicher positiv | Ausfall positiv |
| Negativ | Fehlalarm | TN | Unsicher negativ | Ausfall negativ |

Pro Effekt und Kanalmodus zählen alle Einträge der ersten Zeile für den positiven Nenner P und alle Einträge
der zweiten Zeile für den negativen Nenner $N$.

##### Sensitivität und Spezifität

$$
\begin{aligned}
\text{Sensitivität} &= \frac{\mathrm{TP}}{P}, & 100\,\mathrm{TP} &\ge 85\,P \\
\text{Spezifität} &= \frac{\mathrm{TN}}{N}, & 100\,\mathrm{TN} &\ge 90\,N
\end{aligned}
$$

Für die Entscheidung gelten die ungerundeten Verhältnisse.
Ein leerer Pflichtnenner blockiert den Nachweis.
Der Bericht zeigt synthetische und reale Fälle getrennt und benennt die jeweiligen Fallkennungen.

**Kontrollrechnung.** 50 positive Monofälle ergeben 43 erkannte, vier verpasste, zwei unbestimmte und
einen technischen Fehler. 50 negative Monofälle ergeben 45 korrekt negative, drei Fehlalarme und zwei
unbestimmte Fälle. Die Sensitivität beträgt 86 %, die Spezifität 90 %. Bei 42 erkannten Stereofällen
unter 50 positiven Fällen beträgt die Sensitivität 84 %. Der Effekt verfehlt sein Abnahmeziel trotz
85 Treffern unter 100 positiven Fällen über beide Modi zusammen.

**Gegenhypothesen.** Die Fallkennung trägt getrennte Merkmale für trockene Quelle, konkurrierende Modulation,
Kombination und Grenzlage. Bei mehrfacher Zugehörigkeit kann eine Zeile in mehreren Diagnoseansichten erscheinen.
In den primären Nennern zählt sie genau einmal je Effekt und Kanalmodus. Die Prüfung der Negativbeispiele
vergleicht zusätzlich die Zahl sicherer Fehlurteile mit der Zahl unbestimmter Befunde.

### SPEC-056 — Parameterschätzung und Identifizierbarkeit von Chorus

Das Referenzmanifest legt für LH-FA-07 und LH-FA-23 vor der Auswertung fest, welche Parameter beobachtbar
sind. Für eine Kopie mit Rate $r>0$ in Hz und Abtastrate $f_s$ in Hz gilt für die Mindestlänge in Frames

$$
N_{\min}=\left\lceil\frac{3f_s}{r}\right\rceil.
$$

Die Beobachtung muss zusammenhängend sein. Bei 0,5 Hz und 48 kHz sind es 288 000 Frames.
Ein einzelner verlorener Frame trennt die Beobachtung in zwei Teile. Die Prüfung dokumentiert beide Längen.

**Einheiten.** Die beobachtete Verzögerung in Frames wird vor dem Vergleich mit $1000/f_s$ multipliziert.
Im sinusförmigen Referenzprofil ist die Tiefe die halbe Differenz aus oberem und unterem Verzögerungswert.
Eine in Frames gelieferte Spitze-Spitze-Differenz von 96 bei 48 kHz entspricht 1 ms Tiefe.
Für die Rate wird der Betrag der Abweichung in Hz gegen $\max(0{,}1r,0{,}05\,\mathrm{Hz})$ geprüft.
Die Nenner für relative Fehler beziehen sich auf die Sollrate.

| Sollrate | Zulässige absolute Abweichung | Untere und obere zulässige Schätzung |
|---|---:|---|
| 0,2 Hz | 0,05 Hz | 0,15 und 0,25 Hz |
| 0,5 Hz | 0,05 Hz | 0,45 und 0,55 Hz |
| 2 Hz | 0,2 Hz | 1,8 und 2,2 Hz |

Der Prüfer entscheidet pro Referenzfall gemeinsam über Rate, Grundverzögerung und Tiefe.
Eine korrekte Rate und Verzögerung mit fehlender Tiefe ergeben einen Fehlschlag für diesen Fall.
Bei 100 Fällen mit jeweils 90 korrekten Einzelwerten und drei disjunkten Fehlergruppen à zehn Fällen
sind nur 70 vollständige Tripel korrekt. Die Abnahme nach LH-QA-04 ist damit verfehlt.

**Erweiterte Größen.** Wet/Dry bezeichnet den Mischkoeffizienten gemäß LH-FA-23.a. Bei Sollwert 0,25
und Schätzwert 0,35 beträgt die Abweichung zehn Prozentpunkte. Für den gemeinsamen Nachweis muss in
diesem Fall auch die Zahl der modulierten Kopien stimmen. Eine gesicherte Stimmenzahl darf bestehen bleiben,
wenn nur der Wet-Anteil unbestimmt ist. Die gemeinsame Fallwertung ist dann erfolglos.

Bei Stereo verwendet der Prüfer über denselben Ausschnitt und dieselbe Kanalpaarung je ein RMS für Mid und
Side. Bei $L=R$ mit positiver Energie ist der Sollwert null. Bei $L=-R$ mit positiver Energie verschwindet Mid.
Hier fehlt der definierte Bezugswert. Das Manifest kennzeichnet die Gültigkeit vor der Auswertung.
Ein ungültiger Schätzwert auf einem gültigen Sollfall bleibt ein Fehlschlag.

### SPEC-057 — Ereignisabgleich für Akkorde, Transkription und Refrain

**LH-FA-12.** Der Prüfer sortiert die Vereinigungsmenge aller Start- und Endgrenzen aus Beschriftung,
Ausgabe und Prüfbereich. Zwischen aufeinanderfolgenden verschiedenen Grenzen sind beide Labels konstant.
Der Prüfer addiert die Länge des Teilintervalls nur bei gleichem Grundton und gleicher Qualität oder bei
beidseitig ausgewiesenem Kein-Akkord. Fehlende Ausgaben bleiben im Nenner des beschrifteten Bereichs.
Ein explizites Kein-Akkord-Label unterscheidet sich von einem fehlenden Urteil.

Für ein zweisekündiges Sollintervall mit einer korrekten ersten Sekunde, einem falschen Halbsekundenbereich
und einem korrekt erkannten Kein-Akkord-Bereich von 0,5 s ergibt sich $1{,}5/2=75\,\%$.
Eine zusätzliche Segmentgrenze innerhalb der korrekten ersten Sekunde ändert die Quote um null.

**LH-FA-13.** Der Prüfer vergleicht jede Sollnote nur mit Ereignissen gleicher MIDI-Nummer.
Für eine Solldauer von 100 ms beträgt die zugelassene Endabweichung 50 ms, bei 500 ms sind es 100 ms.
Der Start darf in beiden Fällen höchstens 50 ms abweichen. Beide Bedingungen gelten für dieselbe Paarung.
Die Zuordnung maximiert zuerst die Paarzahl wie in SPEC-054. Bei gleicher Paarzahl minimiert sie die Summe
der absoluten Start- und Endabweichungen in Sekunden. Die Kennungsregel entscheidet verbleibende Gleichstände.

Eine Sollnote [1,000 s, 1,500 s) und eine Schätzung [1,050 s, 1,600 s) liegen exakt auf beiden Grenzen.
Ein späteres Ende um einen weiteren Frame liegt außerhalb. Der Prüfer rechnet auf der Originalachse
vor dem MIDI-Export. Die separate Rückleseprüfung aus SPEC-046 misst die Exportquantisierung.
Damit kann eine fehlerhafte Transkription auch bei verlustfreier Dateiübertragung erkannt werden.

**LH-FA-25.** Das Raster beginnt bei Sekunde null. Die Mitte des Fensters j liegt bei j+0,5 Sekunden.
Der Prüfer bestimmt unabhängig für Soll und Schätzung die Mitgliedschaft der Mitte in der Vereinigung aller
Refrainintervalle. Eine Überlappung zweier positiver Schätzungen erhöht die Zahl positiver Fenster höchstens
einmal je Rasterzelle. Bei Soll [1,5 s, 3,5 s) sind die Mitten 1,5 und 2,5 positiv. Die Mitte 3,5 ist negativ.
Eine Schätzung [2 s, 4 s) ergibt einen Treffer, einen Fehlalarm und einen verpassten Treffer.
Der Micro-F1 über dieses Beispiel beträgt 0,5. Weitere negative Fenster bleiben im Bericht sichtbar.

### SPEC-058 — Zeitmessung und Speicherprüfung für fortlaufende Analyse

Die Messung hält drei Zeitachsen auseinander. Die Frameposition bezeichnet die fachliche Lage des Signals.
Eine monotone Uhr erfasst den Eingang der letzten erforderlichen Evidenz und die Übernahme des Befunds
am Ergebnisport. Die Prozessmessung erfasst den gesamten Auftrag einschließlich seiner beteiligten Prozesse.
Datumsangaben und lokale Uhrzeit dienen ausschließlich der Zuordnung des Messberichts.

| Messpunkt | Auslöser | Auswertung |
|---|---|---|
| Laufbeginn | Freigabe des vorbereiteten Referenzauftrags | Nullpunkt für die Auftragsdauer |
| Evidenz bereit | Der letzte erforderliche Frame ist verfügbar | Beginn der Rechen- und Wartezeit je Befund |
| Ereignis bestätigt | Der Driven Adapter bestätigt die Übernahme | Ende der gemessenen Bereitstellungszeit |
| Laufende | Abschluss bestätigt und auftragsbezogene Arbeit beendet | Ende der Auftragsdauer |

Für 60 Sekunden bei 48 kHz entstehen 2 880 000 Frames je Kanal. Bei 1024 Frames je Block sind das 2812
volle Blöcke und 512 Restframes. Ein Lauf mit 59 s Dekodierung und Analyse sowie 2 s ausstehender Ausgabe
benötigt 61 s. Die drei Wiederholungen mit 59, 61 und 62 s ergeben 61 s Median und verfehlen LH-QA-01.
Die Auswertung berichtet zusätzlich die längste Zeit zwischen fälligen bestätigten Zwischenständen.
Eine frühe vorläufige Ausgabe ersetzt keine später fällige Aktualisierung.

**Speicher.** Der Messprozess liest ab Start wenigstens einmal pro Sekunde die Resident-Set-Größe des
Analyseprozesses und jedes zugehörigen Kindprozesses. Er kennzeichnet Prozesse durch Kennung und Startzeit.
Der Spitzenwert ist das Maximum der gleichzeitig erhobenen Summen. Die Summe zeitlich getrennter Maxima
ist als Vergleichswert ungeeignet. Das Messwerkzeug selbst läuft außerhalb der beobachteten Prozessgruppe.

| Zeitpunkt | Hauptprozess | Kind A | Kind B | Summe |
|---|---:|---:|---:|---:|
| 0 s | 110 MiB | 40 MiB | 0 MiB | 150 MiB |
| 1 s | 130 MiB | 65 MiB | 20 MiB | 215 MiB |
| 2 s | 125 MiB | 35 MiB | 40 MiB | 200 MiB |

Der Sollspitzenwert beträgt 215 MiB. Ein bereits beendeter Prozess trägt ab seinem Ende null bei.
Eine fehlgeschlagene Messung eines noch laufenden Prozesses erzeugt eine markierte Messlücke.
Der Kurzfall prüft die Aggregation. Für den eigentlichen Nachweis laufen die vollständigen Profile
und Dauern aus LH-QA-07. Zusätzlich enthält der Bericht die Belegung der Fenster, Warteschlangen,
aktiven Stimmen und noch offenen Ergebnisrevisionen über die Laufzeit.

**Gegenprobe auf wachsende Historie.** Der Auftrag wiederholt dasselbe Eingabeintervall bei konstantem
Profil über die gesamte Messdauer. Der Prüfer vergleicht den Speicherzustand nach der Aufwärmphase und am Ende
an derselben relativen Position. Für jede wachsende Struktur nennt die Diagnose ihren Besitzer, die Zahl
gehaltener Einträge und das konfigurierte Limit. Die Auswertung trennt begrenzte Puffer von dauerhaft
akkumulierten Ereignissen. Die RSS-Grenze bleibt auch bei vollständig ausgeschöpftem Puffer wirksam.

### SPEC-059 — Deterministische Wiederholung und Modultests

**LH-QA-05.** Zwei vollständige Läufe verwenden dieselbe decodierte Eingabe, dieselbe wirksame Konfiguration,
dieselben Ressourcenstände, denselben Seed und dasselbe Schrittbudget. Der Prüfer ersetzt die Analysekennung
beider Läufe durch eine gemeinsame Vergleichskennung. Modul-, Ereignis- und Elternbezüge bleiben erhalten.
Er entfernt Laufzeiten, Prozesskennungen und Zeitstempel der Diagnose. Fachliche Framepositionen, Status,
Werte, Alternativen, Revisionen und Suchentscheidungen bleiben Bestandteil des Vergleichs.

Bei unterschiedlicher Reihenfolge unabhängiger Ausgaben ordnet der Prüfer nach Abschnitt, Modul, Ereignis
und Revision. Er prüft die ursprüngliche Reihenfolge der Revisionen vor der Sortierung. Ein zweites finales
Ereignis desselben Schlüssels bleibt ein Fehler, auch wenn beide Werte gleich sind.
Die Prüfung meldet den ersten abweichenden Feldpfad mit beiden Werten und der zugehörigen Revision.

**LH-QA-06.** Das unabhängige Zählmodul benötigt nur das Audioblockprofil und führt einen Zähler je Abschnitt.
Es addiert die tatsächlich verbrauchten Frames und veröffentlicht beim Abschluss den Gesamtwert.
Die Planung bindet es neben der Pegelmessung und wiederholt den Auftrag anschließend ohne das Zählmodul.

| Variante | Erwartete Beobachtung |
|---|---|
| Referenzeingabe aus SPEC-050 | Der Zähler meldet 1025 Frames, die Pegelwerte stimmen mit den beiden Sollfenstern überein. |
| Leere gültige Datei | Der Zähler meldet beim Abschluss null. Das Pegelmodul erzeugt keine Messung. |
| Doppelte Modulkennung | Die Planung lehnt die Registrierung vor dem ersten Quellenzugriff ab. |
| Zähler wieder entfernt | Die Pegelrevisionen entsprechen wieder dem Einzelauftrag mit unveränderten Schlüsseln nach Normierung der Analysekennung. |

Der Zähler belegt die Erweiterbarkeit der Registrierung. Zusätzlich führt jedes gelieferte Modul die drei
eigenen Fälle aus dem Lastenheft mit den zugehörigen fachlichen Qualitätsprofilen aus.

### SPEC-060 — Vergleich von Audioprofilen und strukturierten Daten nach LH-QA-10

Der Prüfauftrag legt einen Weg je Eingabeprofil, Ausgabeprofil und Konvertierungsmodus fest. Jeder Weg benennt
die unabhängige Lesekomponente und den erwarteten Vergleich. Ein Fehler im Import beendet den betreffenden Weg
vor dem Export. Der Bericht hält die letzte erfolgreich geprüfte Grenze fest.

| Weg | Unabhängiger Sollwert | Vergleich nach Rücklesung |
|---|---|---|
| PCM-Integer mit identischer Bittiefe | Ursprüngliche Codes je Frame und Kanal | Originalreihenfolge, Rate, Länge und Stufenabweichung nach LH-FA-31 |
| Endliches Float32 im unveränderten Pfad | 32 Bits je Wert vor dem Dekodieren | Vergleich sämtlicher Bits einschließlich des Vorzeichens bei null |
| PCM mit geänderter Bittiefe | Unabhängig skalierter und gerundeter Idealcode | Fehler in Zielstufen und separat gemeldete Übersteuerung |
| Verlustbehafteter Datenstrom | Dekodierte Referenz mit bekannter Verzögerung und Auffüllung | Leserfolg, Kanalzahl und korrigierte Dauer gemäß LH-QA-10 |
| JSON, JSONL und CSV | Fachliche Ereignisse vor dem Serializer | Schlüssel, Revisionsfolge, Typen, Einheiten, Status und Wertpfade |

**Kanalprobe.** Ein Stereoausschnitt besitzt links die Codes (1, 0, 0, −1) und rechts (0, 2, −2, 0).
Die interleavte Reihenfolge ist (1, 0, 0, 2, 0, −2, −1, 0). Ein vertauschtes Paar hat dieselbe Gesamtdauer
und Energie. Die kanalweise Positionsprüfung findet die erste Abweichung schon am Anfang.
Für den Monoexport selektiert der Prüfauftrag explizit einen Kanal oder ein festgelegtes Mischprofil.

**Dauerprobe.** Der Vergleich führt Nutzframes, führende Verzögerung und angehängte Auffüllung separat.
Bei 48 000 Nutzframes, 576 führenden und 960 nachlaufenden Frames sind 49 536 rohe Frames zu erwarten.
Ein Decoder, der beide Ränder bereits entfernt hat, liefert 48 000. Der Prüfadapter markiert für jeden Rand,
ob die Korrektur schon erfolgt ist. Bei unbekannter Korrektur bleibt der Zeitvergleich ungeklärt.
Eine negative korrigierte Länge liefert einen technischen Fehler.

**Strukturprobe.** Die Sollmenge enthält eine gemessene Null, einen fehlenden logarithmischen Wert,
eine geordnete Liste zweier Alternativen und ein Feld mit Komma, Anführungszeichen und Zeilenumbruch.
Der Prüfer rekonstruiert aus den Wertpfaden die Liste einschließlich ihrer Reihenfolge.
Ein Zeilenumbruch innerhalb eines zitierten CSV-Feldes beendet keinen Datensatz.
Ein JSONL-String stellt denselben Umbruch als Escape-Sequenz innerhalb einer einzelnen physischen Zeile dar.

Eine Wertzeile mit unbekanntem Ereignisschlüssel, zwei Werte auf demselben Pfad derselben Revision und
eine Revision nach finaler Veröffentlichung erzeugen jeweils eine Diagnose mit dem ersten betroffenen Schlüssel.
Die Auswertung prüft zunächst die Konsistenz des Stroms und danach die Gleichheit der fachlichen Ereignisse.
Damit bleiben doppelte Ausgaben auch dann sichtbar, wenn eine spätere Revision denselben Endwert enthält.

### SPEC-061 — Verarbeitung lokaler Spektralmaxima für LH-FA-04 und LH-FA-05

Das technische Vergleichsprofil beschreibt die Zwischengrößen des Detektors und erlaubt den isolierten
Vergleich von Spektralbildung, Partialzuordnung und zeitlicher Verfolgung. Der Qualitätsprüfer aus SPEC-054
verwendet ausschließlich die publizierten Tonereignisse. Die internen Kandidaten bleiben bei der Analyse.

**Fenster und Stützpunkte.** Der Plan hält Originalrate, Fensterlänge N, Hop H, Transformationslänge K ≥ N
und Fenstersumme fest. Die Binfrequenz ist $k f_s/K$. Für $K=N$ gilt die Formel aus LH-FA-04.a.
Eine Vergrößerung von K verdichtet die Frequenzstützstellen. Die Beobachtungsdauer bleibt $N/f_s$.
Bei 48 kHz, $N=2048$ und $K=4096$ liegen zwei benachbarte Bins 11,71875 Hz auseinander.
Die gültige volle Beobachtung umfasst weiterhin 2048/48000 Sekunden.

Das Vergleichsprofil markiert ein inneres Maximum, wenn der Wert links streng kleiner und der Wert rechts
höchstens gleich groß ist. Damit erhält ein zweifaches Plateau nur einen Startindex. Ein flaches Spektrum
ohne positive Prominenz erzeugt keine gesicherte Frequenz. Die Ränder besitzen jeweils einen Nachbarn.
Eine leere Fenstersumme ist bei der Profilprüfung unzulässig.

Für drei positive Amplituden um ein isoliertes Maximum k setzt der Schätzer a, b und c auf die natürlichen
Logarithmen der Amplituden links, in der Mitte und rechts. Bei negativer Krümmung $d=a-2b+c$ ergibt sich
für den Versatz $\delta$ und die verfeinerte Frequenz bei $|\delta|\le 0{,}5$

$$
\delta=\frac{a-c}{2d}, \qquad \hat f=\frac{(k+\delta)f_s}{K}.
$$

Bei ungültiger Krümmung, Nullamplitude eines
Nachbarn oder Randlage bleibt die ganzzahlige Binposition mit ausgewiesenem Verfeinerungsstatus erhalten.
Für (a,b,c)=(−3,−1,−2) ergeben sich $d=-3$ und δ=1/6. Ein Austausch der Nachbarn kehrt das Vorzeichen um.

**Harmonische Zuordnung.** Jeder Peak besitzt Kennung, Frequenz, Energie und Gültigkeitsintervall.
Das Profil deklariert die höchste geprüfte Ordnung und die zulässige Frequenzabweichung je Ordnung.
Ein Maximum der Frequenz p erzeugt für jede erlaubte Ordnung h einen Vorschlag p/h im aktiven Bereich.
Das Modul führt gleichartige Vorschläge zusammen und speichert die erzeugenden Paare aus Peak und Ordnung.

Für einen ausgewählten Grundtonsatz liefert die Zuordnung eine nichtnegative Teilenergie je Peak und
Kandidat. Die Summe aller Zuteilungen eines Peaks darf seine gemessene Energie nicht überschreiten.
Ungebundene Energie bleibt sichtbar. Ein Test mit Peakenergie 9 und Ansprüchen 6 und 5 prüft diese Invariante.
Bei proportionaler Aufteilung ergeben sich 54/11 und 45/11. Beide Anteile zusammen ergeben 9.
Wird ein Kandidat entfernt, bewertet der Detektor die verbleibende Menge mit den ursprünglichen Peakenergien neu.

Ein konkurrierender Unterton, dessen gesamte Evidenz auch eine andere Hypothese erklärt, erhält den
entsprechenden Alternativbezug. Zur Prüfung gehören ein isolierter Peak, mehrere eindeutig getrennte Peaks,
gemeinsam beanspruchte Teiltöne und ein Fenster ohne nutzbare Anregung. Der Bericht nennt für jedes Fenster
die Zahl geprüfter Vorschläge, die Auswahlgrenze und den Grund für verbliebene Unsicherheit.

### SPEC-062 — Zeitverlauf und Identifikation einer modulierten Verzögerung

**Beobachtung für LH-FA-06 und LH-FA-07.** Der Blindpfad bildet die normierte Autokorrelation pro
Beobachtungsfenster gemäß LH-FA-92.a. Der Paarpfad bildet die Kreuzkorrelation zwischen ausgerichteter
trockener Spur und beobachtetem Signal. Beide liefern eine Folge aus Mittelpunkt, Verzögerung in Sekunden,
Paarzahl, Korrelationswert und Status. Ein Fenster mit Nullnorm trägt keine gültige Verzögerung bei.

Die Suche umfasst die mögliche momentane Verzögerung. Aus 10 bis 30 ms Grundverzögerung und maximal 5 ms
Tiefe folgt ein Bereich von 5 bis 35 ms. Bei 48 kHz sind es 240 bis 1680 Frames einschließlich.
Der Auftrag stellt die notwendige Überdeckung für das obere Ende bereit. Bei 2048 Frames blieben am
Lag 1680 lediglich 368 Paare. Das unterschreitet die Standardgrenze von 1024 Paaren gemäß LH-FA-92.a.
Ein Fenster mit 4096 Frames liefert am selben Lag 2416 Paare und erfüllt die Grenze von 2048.
Die Planung prüft das Verhältnis bei jeder Quellrate neu.

Für gleich lange Fenster mit $N\ge 4$ und maximalem positivem Lag $k$ gilt bei Standardüberdeckung

$$
N-k\ge\left\lceil\frac{N}{2}\right\rceil \quad\Longleftrightarrow\quad N\ge 2k.
$$

Bei 48 kHz ist 3360 die kleinste gültige Länge
für den genannten Suchbereich. Für 3360 Frames bleiben genau 1680 Paare, bei 3359 Frames nur 1679.
Der Plan meldet die unzureichende Länge vor Messbeginn zusammen mit der kleinsten gültigen Länge.
Ein abgeschnittener Strom kann trotz gültiger Planung zu wenig Daten liefern. Dann erhält die betroffene
Beobachtung den Status unbestimmt mit der tatsächlich verfügbaren Paarzahl.

##### Periodenfit für die Verzögerungsspur

$$
\begin{aligned}
\hat{d}(t) &= b + u\sin(2\pi rt) + v\cos(2\pi rt) \\
D &= \sqrt{u^2+v^2} \\
\varphi &= \operatorname{atan2}(v,u) \quad (D>0)
\end{aligned}
$$

Für eine vorgegebene Rate $r$ in Hz und Zeitpunkte $t$ in Sekunden minimiert die lineare Anpassung die
Summe der quadrierten Abweichungen zwischen beobachteter und geschätzter Verzögerung.
Die Grundverzögerung $b$ und die Tiefe $D$ stehen in ms, die Phase $\varphi$ in Radiant.

Für jede getestete Rate verwendet der Vergleich dieselben gültigen Beobachtungen. Ein rangdefizientes
Gleichungssystem erhält einen eigenen Grund. Beispielsweise liefern Abtastungen immer an derselben
Modulationsphase identische Zeilen. Auch viele Wiederholungen dieser Zeile bestimmen keine Tiefe.
Der Bericht trennt die Zahl gültiger Punkte von der tatsächlich beobachteten Phasenabdeckung.
Das Profil hält Ratenraster, Verfeinerung, Energiegrenze und Abstand zu konkurrierenden Modellen fest.

**Kontrollwerte.** Bei $r=1$ Hz und den vier Phasenpositionen 0, ¼, ½ und ¾ einer Periode seien die beobachteten
Verzögerungen 20, 23, 20 und 17 ms. Die Lösung lautet $b=20$, $u=3$ und $v=0$. Bei 48 kHz entsprechen die vier
Positionen 960, 1104, 960 und 816 Frames. Die vier Werte prüfen die Koeffizienten bei gegebener Rate.
Der Effektbefund setzt zusätzlich die vollständige Beobachtungsdauer von drei Perioden voraus.

**Entscheidung.** Der Dienst führt die Fitfehler für konstante Verzögerung, modulierte Verzögerung und die
Gegenhypothesen aus LH-FA-06.a auf demselben gültigen Intervall. Fehlende Evidenz, zu kurze Dauer und
gleich plausible konkurrierende Erklärungen liefern getrennte Gründe für unbestimmt. Das negative Urteil
setzt einen gültigen, ausreichend langen Vergleich mit trennender Evidenz gegen den Zieleffekt voraus.
Nach einer Lücke beginnt die Periodenzählung neu. Eine Spur, die 1,5 Perioden vor und 1,5 Perioden nach
einer Lücke enthält, bleibt für den Nachweis dreier zusammenhängender Perioden unzureichend.

### SPEC-063 — Abgabetermine im fortlaufenden Betrieb nach LH-QA-12

Die Prüfquelle sendet Blöcke mit der vereinbarten zeitlichen Taktung und protokolliert je Block
Originalintervall, Freigabezeit und tatsächliche Übernahmezeit. Die Messung läuft auf der monotonen Uhr
aus SPEC-058. Zeitaufbereitung, Beobachtung und Ausgabe verwenden dieselbe Zuordnung zum Originalframe.

Für jeden fachlichen Befund hält die Auswertung vier Positionen fest.

| Position | Bedeutung |
|---|---|
| $t_0$ | Erste nutzbare Übergabe des jeweiligen zusammenhängenden Abschnitts |
| $t_1$ | Letzte für den konkreten Befund benötigte Evidenz am Eingang |
| $t_2$ | Fachliche Revision für das Ergebnisziel bereit |
| $t_3$ | Vollständige Übernahme der Revision vom Ziel bestätigt |

Die Beobachtungszeit beträgt $t_1-t_0$, die Zeit bis zur Bereitstellung im Kern $t_2-t_1$ und die Wartezeit am Ziel
$t_3-t_2$. Für die beobachtete erste Ausgabe zählt $t_3-t_0$. Der Bericht hält die längste Verzögerung bis zur
Bestätigung zusätzlich zur reinen Rechenzeit fest. Ein technischer Fehler kann den ersten Pflichtbefund
nicht ersetzen.

**Koexistenz.** Ein Auftrag aktiviert die Grundanalyse, Tonerkennung und die langsame Chorus-Suche gleichzeitig.
Die Grundanalyse erhält ihren ersten fälligen Zeitschritt unabhängig vom Zustand der Modulationssuche.
Die Beobachtung des langsamen Moduls wird im eigenen Fenster fortgesetzt. Die Steuerung veröffentlicht die
bereits vorliegenden Ergebnisse mit eigener Modulkennung. Jede Detektion führt ihren eigenen Evidenzbeginn.

Bei einer steuerbaren 48-kHz-Quelle reichen 12 000 Frames für 250 ms. Werden ausschließlich ganze 1024er-Blöcke
übergeben, trifft die zwölfte Blockgrenze bei 12 288 Frames und damit bei 256 ms ein. Ein Modul, das zwingend
alle 12 000 Frames benötigt, würde bei dieser Übergabe seine erste Frist bereits vor der Berechnung verpassen.
Die Planung berücksichtigt daher die Liefergranularität und reserviert Rechenzeit vor dem ersten Fälligkeitspunkt.
Ein früherer auswertbarer Ausschnitt oder rechtzeitig bereitgestellte Teilblöcke sind explizite Profilmerkmale.

| Prüfpunkt bei Startzeit 0 | Grenze im Referenzlauf |
|---|---|
| Erste Grundanalyse | Bestätigung bis einschließlich 250 ms |
| Erste Tonkandidaten | Bestätigung bis einschließlich 1 s |
| Modulation bei 0,1 Hz und zusammenhängender ausreichender Evidenz | Drei volle Perioden bei 30 s und bewerteter Befund bis 31 s |
| Fällige weitere Aktualisierung | Nach ausreichender Beobachtung mindestens eine je Sekunde und höchstens eine Sekunde Verarbeitung je fälligem Update |

Eine bestätigte Lücke stoppt die betroffene Beobachtungsfolge an ihrem linken Rand.
Bei fünf Sekunden vor einer Lücke und 25 Sekunden danach erreicht die zweite Folge erst nach weiteren
fünf Sekunden die nötigen 30 Sekunden. Die Lücke selbst bleibt als Verlust mit beiden Zeitgrenzen im Bericht.
Für die Grundanalyse gelten weiterhin die Fristen aus LH-QA-12 im neuen gültigen Abschnitt.

### SPEC-064 — Schutzprüfung vor Verarbeitung nach LH-QA-13

Der Dateiauftrag behandelt die im Header angekündigte Länge als ungeprüfte Eingabe. Er prüft erst Format,
Rate und Kanalbelegung, dann die aus Größenangaben berechneten Bereiche. Für eine Feldposition a und eine
bekannte Gesamtlänge L gilt zunächst $0\le a\le L$. Eine Länge n ist nur bei $0\le n\le L-a$ zulässig.
Diese Reihenfolge erlaubt die Prüfung auch bei einer absichtlich übergroßen Längenangabe.

Der Import prüft die tatsächliche Dateigröße unabhängig von der Größe des Audiochunks. Das Full-Profil
vergleicht die Dateigröße in Bytes gegen $4\cdot1024^3$ und prüft die Obergrenzen von acht Kanälen und 192 000 Hz
zusammen mit den jeweiligen Formatgrenzen. Die allgemeine Höchstzahl an Kanälen erweitert kein engeres
Codecprofil. Eine Datei mit zulässiger Größe kann nach Dekompression ein höheres Speicherbudget verlangen.

| Gegenprobe | Erwartete Entscheidung und Nachweis |
|---|---|
| $L=44$, $a=44$, $n=0$ | Leerer Bereich an der letzten zulässigen Grenze |
| $L=44$, $a=43$, $n=2$ | SPEC-012 vor dem Lesen des zweiten Bytes |
| a größer als $L$ und $n=0$ | SPEC-012 bereits bei der Positionsprüfung |
| Pflichtmodell mit abweichender Prüfsumme | SPEC-016 vor Bindung an einen aktiven Auftrag |
| Lokaler Auftrag mit gesperrtem Netzwerk | Vollständiger lokaler Durchlauf ohne Verbindungsversuch |
| Externer Auftrag mit falscher Anmeldung | Ablehnung vor Übernahme des ersten Audioblocks |

Die negative Logprobe enthält eine eindeutige Testkennung als Zugangsdaten und eine zweite als Metadaten
der Eingabe. Der Prüfer untersucht normalen Abschluss, Decoderfehler, abgewiesene Anmeldung und Abbruch.
Er vergleicht Diagnosefelder gegen die erlaubten Felder aus SPEC-017 und sucht nach den Testgeheimnissen.
Die Testausgabe enthält bei einem Treffer nur Feldname, Auftrag und Position. Der gefundene Geheimwert
bleibt außerhalb des Prüfberichts.

### SPEC-065 — Fehlerrechnung auf der Originalachse für LH-FA-32 bis LH-FA-35

**Frequenz, Amplitude und Phase.** Der Vergleich bindet die erste Sampleposition und die Anfangsphase
vor dem Rendern. Er bestimmt die Sollphase aus dem absoluten Frameindex und der Sollfrequenz.
Bei einer Hälfte eines Stereopaars mit anderer Anfangsphase führt der Prüfer einen eigenen Sollverlauf.
Ein nachträgliches Verschieben der Schätzung würde eine Abweichung im Anfangszustand verbergen.

##### Relativer Frequenzfehler und absoluter Pegelfehler

$$
\begin{aligned}
e_f &= \frac{|f_{\mathrm{ist}}-f_{\mathrm{soll}}|}{f_{\mathrm{soll}}} \\
e_L &= \left|20\log_{10}\!\left(\frac{A_{\mathrm{ist}}}{A_{\mathrm{soll}}}\right)\right|
\end{aligned}
$$

Die Sollfrequenz und beide Amplituden müssen positiv sein. Der Frequenzfehler ist dimensionslos,
der Pegelfehler hat die Einheit dB.

Die Phase wird durch Reduktion der Differenz auf [−180°,180°) und anschließende Betragsbildung verglichen.
Eine Schätzung von −179° gegenüber 179° besitzt daher 2° Fehler.
Die Auswertung vergleicht alle Kanäle einzeln mit den Grenzen aus LH-QA-14.

| Soll und Schätzung | Prüfgröße | Ergebnis |
|---|---|---|
| 1000 Hz und 1001 Hz | 1/1000 | 0,1 % und damit auf der Grenze |
| 1000 Hz und 1001,1 Hz | 1,1/1000 | 0,11 % und damit oberhalb der Grenze |
| Amplituden 0,5 und 0,5 | Verhältnis eins | 0 dB |
| Phase 178° und −176° | Kürzester Kreisbogen | 6° und damit oberhalb der Grenze |

**Blockvergleich.** Für 8193 Frames entstehen bei Hop entsprechend der Übergabegröße 64 Blöcke à 128,
acht Blöcke à 1024 oder ein Block à 8192, jeweils gefolgt von einem einzelnen Frame.
Der Vergleich prüft zunächst die Gesamtlänge und danach den größten absoluten Fehler über alle Positionen.
Ein fehlender Restframe ist ein Längenfehler, auch wenn der restliche Vergleich exakt null liefert.
Die Diagnose enthält die Position der größten Abweichung und beide betroffenen Kanalwerte.

**Energie über Kanäle.** Das Messprofil aus LH-QA-15 addiert die Fehlerquadrate und Originalquadrate
über dieselben Frames und Kanäle. Erst danach bildet es den Quotienten. Für Originalenergien 9 und 1
und Fehlerenergien 0 und 0,09 ist $E=0{,}09/10=0{,}009$. Eine Mittelung der beiden Kanalquotienten
ergäbe 0,045 und würde die Entscheidung an der Grenze 0,01 ändern.
Bei exakt stummer Referenz wechselt die Auswertung auf den absoluten RMS-Fehler über alle gültigen Samples.
Eine leere Eingabe liefert keine Vergleichsgröße. Der Nenner einer nicht leeren stillen Eingabe ist die
Anzahl gültiger Frames multipliziert mit der Zahl der Kanäle.

**Residuum.** Der unabhängige Prüfer liest die drei tatsächlich freigegebenen Float32-Werte x, h und r
und berechnet die Kontrollsumme mit größerer Genauigkeit. Er vergleicht $|x-(h+r)|$ mit der Grenze aus
LH-QA-16. Die zulässige Abweichung wird vor der Fehlerprüfung bestimmt.

$$
\varepsilon =
\begin{cases}
2\cdot10^{-6} & |x|\le 1 \text{ und } |h|\le 1 \\
2\cdot10^{-6}\max(1,|x|,|h|,|r|) & \text{sonst}
\end{cases}
$$

$x$ bezeichnet das Original, $h$ die Rekonstruktion und $r$ das Residuum.

Für $x=1$ und $h=-1$ ergibt sich $r=2$. Trotz des Residualwerts 2 gilt die absolute Grenze, weil beide
Eingangswerte im Standardbereich liegen. Für $x=4$ und $h=-4$ ist $r=8$ und die Grenze 0,000016.
Ein Wert außerhalb des darstellbaren Ausgabeprofils stoppt die Freigabe vor Veröffentlichung.
Die Probe erfolgt vor Dateikonvertierung. Die Prüfung des exportierten Formats folgt separat SPEC-060.

### SPEC-066 — Annahmeprotokoll und Budgetbeweis für LH-FA-36 bis LH-FA-38

Ein Auftrag benennt vor dem ersten Schritt die aktive Zielfunktion, die Zahl der zulässigen Bewertungen
je Abschnitt und die maximal gleichzeitig gebundenen Modellkomponenten. Das klassische Profil aus
LH-QA-18 führt einen gemeinsamen Auftragszeitpunkt und getrennte Abschnittszähler.
Ein Kandidat, der schon bei der Prüfung seiner Parameter scheitert, trägt einen Ablehnungsgrund.
Eine begonnene Zielfunktionsbewertung belegt ihren reservierten Platz auch bei späterer Divergenz.

**Revisionsfolge.** Der Auswerter unterscheidet den Vorschlag, den zuletzt akzeptierten Stand und den besten
gültigen Stand. Eine Revision enthält einen unveränderlichen Verweis auf ihren Vorgänger und die verwendete
Eingabe. Die Annahme wechselt Modell, gerenderte Spur, Residuum und Fehlerbericht gemeinsam.
Eine verworfene Probe darf weder die Phase des nächsten Versuchs noch die Zufallsfolge ihres Elternstands
verändern. Diagnosezähler und bereits verbrauchtes Budget bleiben fortgeschrieben.

| Schritt | Geprüftes E | Entscheidung im Beispiel | Aktiver Wert | Bester Wert |
|---|---:|---|---:|---:|
| Start | 0,08 | gültige Anfangsschätzung | 0,08 | 0,08 |
| 1 | 0,06 | annehmen | 0,06 | 0,06 |
| 2 | 0,07 | verschlechtert und verworfen | 0,06 | 0,06 |
| 3 | 0,04 | annehmen | 0,04 | 0,04 |
| 4 | undefiniert | verwerfen und Diagnose speichern | 0,04 | 0,04 |

Im Beispiel erreicht Schritt 3 exakt die geforderte Halbierung. Der unabhängige Nachrechner prüft
$2E_{\mathrm{best}}\le E_{\mathrm{start}}$ bei positivem Ausgangsfehler.
Ein perfekter Start beendet die Fehlersuche.
Für die Monotonieprüfung aus LH-QA-17 vergleicht er jeweils zwei aufeinanderfolgende akzeptierte Werte
mit der absoluten Toleranz $10^{-8}$. Die intern strengere Entscheidung eines Optimierers bleibt zulässig.
Bei einer gewichteten Suche weist das Protokoll die beiden Größen E und J getrennt aus.

**Getrennte Fallmengen.** Die 60 Fälle mit gestörtem Start und die 60 Fälle mit schwacher Nebenkomponente
erhalten eigene Zähler. Mindestens 48 erfolgreiche Fälle je Gruppe sind nötig. Ein Ergebnis mit 50 und 46
Erfolgen verfehlt das zweite Ziel trotz 96 Erfolgen insgesamt. Der Zweitonvergleich bindet beide
Sollfrequenzen an verschiedene Vorhersagen nach der 50-Cent-Regel aus SPEC-054.
Die nichtiterative Vergleichsausgabe bleibt im selben Bericht mit eigener Verfahrenskennung erhalten.

**Abbruchprobe.** Ein Prüfzeitgeber meldet den Ablauf des Auftragslimits nach 120 s. Bei 121,9 s kann
der Dienst den besten gesicherten Stand noch fristgerecht zurückgeben. Eine Rückgabe nach 122,1 s verletzt
die Abbruchgrenze aus LH-QA-18. Die Rechenzeitgrenze und die Frist für das Freigeben der Ressourcen werden
getrennt ausgewertet. Bei einem Benutzerabbruch vor Ablauf des Limits beginnt die Zwei-Sekunden-Frist bereits
mit dem Eingang der Abbruchanforderung.

Eine zweite Probe erreicht den 32. bewerteten Schritt im Abschnitt. Eine weitere Bewertung erhält dort
keinen Platz. Andere Abschnitte behalten ihre eigenen Schrittzähler und unterliegen weiter der gemeinsamen
Auftragsgrenze. Ein Reset verwirft alle auftragsbezogenen Kandidaten und gibt temporäre Ressourcen nach
SPEC-037 frei. Ein Folgelauf mit identischer Eingabe prüft die Unabhängigkeit vom vorherigen Abbruch.

## 7. Festlegungen der Harness-Werkzeuge

### SPEC-043 — Dokumentprüfung

Die Prüfung wertet konfigurierte Dokumentwurzeln und Ausschlüsse vor den fachlichen Prüfformen aus.
Lokale Links werden relativ zur Quelldatei aufgelöst. Die Prüfung der Referenzrichtung berücksichtigt
auch Kennungen in Fließtext und Tabellen. Das Längenprofil prüft die konfigurierten Dateien gegen
120 Zeichen je erfasster Zeile. Werkzeugintegrität und fachliche Abnahme haben getrennte Nachweise.

### SPEC-099 — Umgebungsprüfung

Der Host prüft vor den weiteren Gates die sechs Inventarfelder Werkzeug, Prüfform, Pflichtgrad, Soll,
Kontext und Grund. ANWESENHEIT prüft die Verfügbarkeit, MINDESTVERSION die Untergrenze, EXAKT die Gleichheit
und FAEHIGKEIT die benannte Probe. Das Soll stammt aus dem Manifest oder einer abgeleiteten Pin-Stelle.
Eine verletzte Pflichtprüfung blockiert den Lauf mit Exitcode 1. Optionale Abweichungen erzeugen Warnungen.
Ein leeres, unlesbares oder fehlerhaft aufgebautes Inventar beendet die Prüfung mit Exitcode 2.

## 8. Historie

| Datum | Änderung |
|---|---|
| 2026-12-26 | Verfeinerungen für alle 155 Funktionen, gemeinsame Datenverträge und Zuordnung der Prüfprofile. |
