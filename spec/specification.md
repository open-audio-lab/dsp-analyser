# Spezifikation — Modularer DSP-Analyser

**Bezug zum Lastenheft:** Diese Spezifikation präzisiert die im [Lastenheft](lastenheft.md) formulierten
Anforderungen (`LH-*`). Dessen Prioritäten, Referenzprofile und Abnahmekriterien haben Vorrang. Bei Konflikt
gewinnt das Lastenheft.

**Rolle:** Technik-Stratum, fortschreibbar ohne Change Request. Eine Architekturentscheidung darf Festlegungen
schärfen, das Lastenheft bleibt davon unberührt.

Die beschriebenen Abläufe gelten jeweils für den vereinbarten Lieferumfang und die vom Modul ausgewiesene
Betriebsart. `SPEC-*` zählt fortlaufend je Datei. Die Kennung `SPEC-099` ist fest an die Umgebungsprüfung vergeben,
weil deren Skript sie nennt. Neue Kennungen folgen auf die höchste vergebene Nummer.

---

### Lesewege für Entwicklung und Abnahme

| Aufgabe                                  | Fachlicher Einstieg                 | Technischer Vertrag                           | Unabhängige Kontrolle                             |
| ---------------------------------------- | ----------------------------------- | --------------------------------------------- | ------------------------------------------------- |
| WAV analysieren und Ergebnisse schreiben | LH-FA-01.a, LH-FA-04.a, LH-FA-29.a  | SPEC-044, SPEC-050 bis SPEC-052               | SPEC-060, Kanalfolge und Ereignisvergleich        |
| Gleichzeitige Grundtöne bestimmen        | LH-FA-05.a                          | SPEC-061, Spektralmaxima und Energiezuordnung | SPEC-054, zeitbezogene Zuordnung                  |
| Modulierte Verzögerung schätzen          | LH-FA-06.a, LH-FA-07.a, LH-FA-23.a  | SPEC-062, Beobachtung und Anpassung           | SPEC-055 und SPEC-056, Klassen und Parameter      |
| Musikalische Zeitverläufe exportieren    | LH-FA-12.a, LH-FA-13.a, LH-FA-25.a  | SPEC-046, Tickposition und Überlappung        | SPEC-057, fachlicher Zeitabgleich                 |
| Livebetrieb prüfen                       | LH-FA-02.a, LH-FA-28.a, LH-FA-154.a | SPEC-037, SPEC-044, SPEC-052                  | SPEC-058 und SPEC-063, Ressourcen und Fristen     |
| Rekonstruktion optimieren                | LH-FA-32.a bis LH-FA-38.a           | SPEC-035, SPEC-036, SPEC-047                  | SPEC-065 und SPEC-066, PCM und Annahmehistorie    |
| Eigenes Modul einbinden                  | LH-FA-03.a                          | SPEC-001, SPEC-033                            | SPEC-059, Zählmodul und Wiederholung              |
| Prüfauftrag vorbereiten                  | LH-FA-155.a                         | SPEC-025, SPEC-039, SPEC-049                  | SPEC-053 und SPEC-064, Korpus und Eingangsprüfung |
| Lokale Web-GUI bedienen | LH-FA-156.a | SPEC-022, SPEC-067 und SPEC-068 | LH-QA-75, CLI-Vergleich und Sitzungsende |
| Erweiterte Werkstatt bedienen | LH-FA-157.a | SPEC-068 und SPEC-069 | LH-QA-76, Zeitbezug und unveränderter Export |
| Projektdatei öffnen und speichern | LH-FA-158.a | SPEC-110 und SPEC-111 | LH-QA-77, Verweiszustand und Roundtrip |
| Bedienwege je Aufgabe entwerfen | LH-FA-01.a bis LH-FA-156.a | SPEC-069 | Gültige Aktion und Gegenprobe je Zeile |

Die fachlichen Abschnitte legen Eingaben und Entscheidungen fest. Bei einer Gegenprobe berechnet der Prüfer
den Sollwert aus den angegebenen Ausgangsdaten. Ein Rechenbeispiel belegt jeweils die beschriebene Regel.
Die statistischen Nachweise erfordern die vollständigen Referenzgruppen des Lastenhefts.

### Formelverzeichnis

| Messaufgabe             | Gleichungen                                                                                                                                                                                                   |
| ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Pegel und Spektrum      | [RMS, Peak und dBFS](#effektivwert-spitzenwert-und-pegel) · [Binfrequenz](#spektralamplitude-und-frequenzachse)                                                                                                          |
| Tonhöhe                 | [Notennummer und Cent](#notennummer-und-abweichung-in-cent) · [Zuordnungskosten](#zuordnungskosten-in-cent)                                                                                                                |
| Rekonstruktion          | [Fehlerenergie](#normierter-rekonstruktionsfehler) · [Zielfunktion](#regularisierte-zielfunktion)                                                                                                                   |
| Filter                  | [Differenzengleichung](#differenzengleichung-des-normierten-filters)                                                                                                                                                        |
| Signalqualität          | [SDR und SNR](#sdr-und-snr-in-db) · [SI-SDR](#skalierungsinvariante-rekonstruktion-si-sdr)                                                                                                                        |
| Klangerzeugung          | [Teiltöne](#teiltonplan-und-abgleich-der-stimmen) · [Tabellen](#wavetable-adresse-und-tabellenübergang)                                                                                                        |
| Bandbegrenzung          | [Harmonische](#bandbegrenzung-der-periodischen-referenzquellen) · [Laufzeit](#interne-frames-und-filterlaufzeit)                                                                                                  |
| Filtermodelle           | [Integratorpaar](#zustandsvariablenfilter-mit-gemeinsamem-integratorpaar) · [Stufen](#nichtlineare-stufen-und-rückkopplung) · [Newton-Verfahren](#newton-schritt-und-schutz-bei-fehlender-konvergenz)                |
| Filterentwurf           | [FIR](#fir-entwurf-mit-gewichteter-fehlerenergie) · [IIR](#butterworth-entwurf-aus-zwei-bandkanten) · [Sektionen](#sektionen-import-und-wiederaufnahme)                                                   |
| Steuerpfad              | [Stimmenersatz](#ereignisbindung-bei-stimmenersatz) · [Matrix](#modulationspfad-vom-trigger-bis-zum-filter) · [Cutoff](#gesamtgrenzfrequenz-und-stufenfrequenz)                                                     |
| Resonanzmessung         | [Rückwärtsauflösung](#unabhängige-referenz-durch-rückwärtsauflösung) · [Selbstoszillation](#selbstoszillation-bei-48-khz)                                                                                                |
| Synthesesteuerung       | [Oszillatorphase](#phasenfortschritt-und-reset) · [ADSR](#adsr-segmentverlauf-und-freigabe)                                                                                                                           |
| Modulation              | [Periodenfit und Tiefe](#periodenfit-für-die-verzögerungsspur)                                                                                                                                                               |
| Abnahme                 | [Frequenz- und Pegelfehler](#relativer-frequenzfehler-und-absoluter-pegelfehler)                                                                                                                                                 |
| Digitalsignal           | [PCM](#pcm-skalierung-und-codegrenzen) · [Zeitachse](#zeitstempel-und-eingabeposition) · [Ratenwechsel](#rundung-und-zielgrenze-beim-ratenwechsel)                                                        |
| Klangsynthese           | [Phase](#phase-bei-konstanter-frequenz) · [Modulation](#amplituden--ring--frequenz--und-phasenmodulation) · [Granularsynthese](#start-und-exklusives-ende-eines-korns)                                      |
| Filter und Messung      | [RC-Filter](#rc-filter-mit-vorverzerrung) · [Filterbank](#rekonstruktion-der-filterbank) · [Übertragung](#übertragung-aus-dem-kreuzspektrum)                                                                    |
| Frequenzanalyse         | [Fourier-Transformation](#diskrete-fourier-transformation-und-inverse) · [Hann-Fenster](#periodisches-hann-fenster) · [Mel-Skala](#mel-skala)                                                                                |
| Dynamik und Formanten   | [Glättung](#gedächtnisfaktor-der-glättung) · [Resonanzpaare](#radius-und-winkel-eines-resonanzpaars)                                                                                                           |
| Detektion               | [Sensitivität und Spezifität](#sensitivität-und-spezifität) · [Micro-F1](#micro-f1)                                                                                                                                               |
| Tonhöhensteuerung       | [Keytracking](#keytracking-in-oktaven) · [Verstimmung](#verstimmung-in-cent)                                                                                                                                      |
| Zeitvergleich           | [Korrelation](#normierte-korrelation) · [Mindestüberdeckung](#mindestüberdeckung)                                                                                                                                 |
| Hilbert-Analyse         | [Binmaske](#analytisches-signal-und-hilbert-maske) · [Phase](#phase-und-momentanfrequenz) · [Hüllkurve](#hüllkurve-und-amplitudenmodulation)                                                                   |
| Kontrollsignale         | [DFT-Vektoren](#fourier-prüfwerte-für-vorzeichen-und-skalierung) · [Schwebung](#tremolo-und-schwebung)                                                                                                             |
| Kombinierte Bewertung   | [Zielfunktion](#kombinierte-zielfunktion) · [Annahme](#annahmegrenze-für-kombinierte-revisionen) · [Sollwerte](#vollständige-score-rechnung) · [PCM-Probe](#pcm-kontrollfall-bis-zur-revisionswahl)                |
| Reparatur               | [Fehlerenergie](#maskenfehler-und-verbesserung-gegenüber-der-basislinie) · [Masken-F1](#masken-f1-je-kanal-und-frame) · [Lücken](#basislinie-für-eine-bekannte-lücke)                                               |
| Störanteile             | [Rauschprofil](#rauschprofil-und-brummspur) · [Windmessung](#störenergie-beim-zeitvariablen-eingriff)                                                                                                              |
| Spektralersatz          | [Bandfehler](#beobachtetes-band-und-modellierte-ergänzung) · [Codezellen](#quantisierungszellen-und-rückkodierung)                                                                                               |
| Verzerrung              | [RMS je Bin](#einseitige-rms-leistung-und-pegelbezug) · [THD, THD+N und IMD](#thd-thdn-und-imd) · [Sollwerte](#unabhängige-sollwerte-für-verzerrungsmessungen)                                                   |
| Eingang und Austausch   | [Fensterfreigabe](#fensterfreigabe) · [Teilzugriffe](#teilzugriffe) · [Tickposition](#tickposition)                                                                                                                   |
| Erkennung               | [Periodische Evidenz](#periodische-evidenz) · [Kammabstand](#kammabstand) · [Allpassvergleich](#allpassvergleich)                                                                                                         |
| Modellwahl              | [Quadraturfit](#quadraturfit) · [Schrittwahl](#schrittwahl) · [Komplexitätsbeitrag](#komplexitätsbeitrag)                                                                                                          |
| Synthese und Routing    | [Polpaar](#polpaar) · [Beitragssumme](#beitragssumme) · [Stimmenbus](#stimmenbus)                                                                                                                             |
| Filter und Analyse      | [Betragsreferenz](#betragsreferenz) · [Knotenbilanz](#knotenbilanz) · [Polgeometrie](#polgeometrie)                                                                                                                   |
| Dynamik                 | [Statische Kennlinien](#statische-kennlinien) · [Vorgriff](#vorgriff) · [Begrenzte Rückrechnung](#begrenzte-rückrechnung)                                                                                                  |
| Akustik und Raum        | [Laufzeit und komplexer Frequenzgang](#laufzeit-und-komplexer-frequenzgang) · [Energieintegration und Ausgleichsgerade](#energieintegration-und-ausgleichsgerade) · [Paarmessung und gerichtete Summe](#paarmessung-und-gerichtete-summe) |
| Zeit und Rhythmus       | [Phasenfortschreibung](#phasenfortschreibung) · [Pulspfad](#pulspfad) · [Taktphase](#taktphase)                                                                                                                            |
| Spielweisen und Messung | [Pendelindex](#pendelindex) · [Blockleistung und Gates](#blockleistung-und-gates) · [Maskierungsbilanz](#maskierungsbilanz)                                                                                       |
| Betrieb                 | [Restphasenzähler](#restphasenzähler) · [Zeitabgleich](#zeitabgleich) · [Zeitreserve](#zeitreserve)                                                                                                                    |

**Fachlicher Bezug.** Die Fourier- und Hilbert-Beispiele folgen den Themen des Kurses
*Euler-Formel, Fourier-Transformation und Hilbert-Transformation* von pt9912, Einheiten 6 und 7
(CC BY 4.0, https://creativecommons.org/licenses/by/4.0/). Die Prüfvektoren und Sollwerte sind für
dieses Referenzprofil eigenständig berechnet.

---

## 1. Algorithmen und Datenflüsse

Die Verfeinerungen folgen der Reihenfolge des Vertrags. Ab LH-FA-90 bezeichnet der Zusatz in der Überschrift
die Lieferpriorität gemäß LH-FA-03. Für LH-FA-01 bis LH-FA-89 gelten die einzeln ausgewiesenen Ausnahmen.
Jedes Prüfprofil bindet die Akzeptanzfälle des jeweiligen Vertragsabschnitts an die Referenzbedingungen aus
LH-QA-11. Die quantitativen Grenzen gelten einschließlich ihrer dort und im jeweiligen Qualitätsziel
festgelegten Fallzahlen, Ausnahmen und Zählregeln.

**Leseregel für die Kontrollfälle**

Die Nummer eines Kontrollfalls entspricht der funktionalen Kennung im selben Abschnitt.
Die Eingaben und Parameter gelten jeweils lokal für die Rechnung und ihre Grenzvarianten.
Bei einer einzelnen geänderten Größe bleiben die übrigen Eingaben der Probe konstant.
Der Prüfer vergleicht Zwischenwerte vor der Anzeigerundung und prüft Status und Ausgabe getrennt.
Für Abnahmegrenzen und Toleranzen gelten die zugeordneten Qualitätsanforderungen.
LH-FA-142 bis LH-FA-147 führen ihre Rechenproben direkt bei den einzelnen Verfahrensschritten.

**Umsetzung und unabhängige Gegenrechnung**

Für jede Kennung gilt die Priorität aus dem Lastenheft. Die nachfolgenden Kleinprofile konkretisieren die
Gegenrechnung für die jeweils beschriebene Konfiguration. Die produktspezifische Verfahrenswahl bleibt an
die expliziten Referenzprofile, den Ergebnisvertrag und die fachlichen Grenzen der Kennung gebunden.
Die Fallliste friert vor der Ausführung Einheiten, Profilversion, gültige Positionen, Parameter, optionale
Funktionen und Sollwerte ein. Das Labor gewinnt die Sollwerte aus den gebundenen Eingaben unabhängig vom
zu prüfenden Pfad. Zahlen im Fließtext dienen dem Nachrechnen. Die Entscheidung verwendet ungerundete Werte.

- **Berechnung.** Der Prüfer bindet Rate, Kanäle und Ausschnitt, kontrolliert Zwischenergebnisse in
  Originaleinheiten und prüft das Endergebnis über den regulären Port. Interne Fithilfen erhalten einen
  eigenen Test. Grenzpositionen beziehen sich auf die Originalachse gemäß SPEC-046.
- **Zustandswechsel.** Der Prüfer vergleicht Vorzustand, Ereignis, freigegebene Ausgabe und Folgezustand.
  Eine Fehlermeldung allein belegt weder die Erhaltung des Vorzustands noch das korrekte Aufräumen.
- **Evidenz.** Eine Rechnung mit fehlendem Bezug führt den fachlichen Grund nach SPEC-045 mit. Der
  Prüfer behandelt einen solchen Pflichtfall nach der zugeordneten Zählregel des Lastenhefts. Nur vorab
  zulässig ausgeschlossene Fälle entfallen aus dem Nenner.
- **Abnahme.** Bei gefordertem Mindestanteil p an N gültigen Fällen sind mindestens aufgerundet(p · N)
  Treffer nötig. Mehrere gleichzeitig verlangte Grenzen gelten für denselben Fall. Getrennte Quoten
  behalten ihre jeweiligen Korpora. Bei N = 0 fehlt der Nachweis.
  Die Gegenrechnung folgt der Lieferpriorität der zugehörigen Kennung.

### Aufträge und Eingang

#### LH-FA-01.a — Audiodateien analysieren

Der Dateileser ermittelt das Profil vor der ersten Ausgabe und zählt dekodierte Frames statt Containerbytes.
Ein gültiger leerer Datenbereich erzeugt nur den Abschluss. Ein abgeschnittener Frame oder ein beschädigter
Header beendet den Auftrag mit Format und Fehlerposition.

Die Zeitzuordnung bezieht sich auf den ersten dekodierten Nutzframe. Ein leerer gültiger Container erhält
den Abschluss mit Framezahl null und einer leeren Messmenge. Fehlerdiagnosen nennen die Formatkennung und
die Position, soweit bekannt.

##### Frameadressierung

Für feste PCM-Breite $w$ in Bytes und $C$ Kanäle liegt Kanal $c$ des Frames $n$ relativ zum Datenbeginn bei

```math
o(n,c)=(nC+c)w,\quad (N,r)=\mathrm{divmod}(B,Cw).
```

Der Leser übernimmt aus $B$ Nutzbytes genau $N$ Frames. Der Rest $r$ bleibt bis zum nächsten Zugriff
erhalten.

##### Leseposition

Im PCM-Pfad prüft der Leser zuerst die deklarierte Datenlänge gegen die verfügbaren Bytes. Eine unbekannte Länge
regelt LH-FA-26.a. Bei Zielposition n und Blocklänge H liest er min(H, N − n) Frames. Bei n = N endet die Ausgabe.
Bei n > N scheitert die Positionierung. Für 1025 Frames und H = 512 folgen 512, 512 und 1. Die Kanalindizes starten
bei null.

Die Gegenprobe für den Durchsatz erfasst die Zeit t vom Start bis zur vereinbarten Ergebnisgrenze nach
LH-QA-01 und gibt t · fₛ / N als Echtzeitfaktor bei N > 0 aus. Bei 30 Sekunden gültigem Eingang und 6
Sekunden Messzeit beträgt er 0,2. Der leere Auftrag behält ausschließlich seine Abschlussmessung.

##### Kontrollfall 01

**Framezahl und erster fehlerhafter Zugriff**

Das Kontrollprofil liest den Nutzbereich der Datei als Folge vollständiger Kanalgruppen. Bei 16-Bit-Stereo
umfasst jede Gruppe vier Bytes. Ein gültiger Datenbereich mit 4100 Bytes enthält 1025 Frames.
Der letzte gültige Frame hat den Abschnittsindex 1024. Eine Aufteilung bei Byte 4095 lässt drei Bytes
des angefangenen Frames im Leser. Erst das vierte Byte macht diesen Frame für die Analyse verfügbar.

| Nutzbytes bei demselben Profil | Ergebnis am regulären Dateiende                                             |
| -----------------------------: | --------------------------------------------------------------------------- |
|                              0 | Kein Analysefenster und regulärer Abschluss gemäß SPEC-050                  |
|                           4096 | 1024 gültige Frames und kein weiterer Restframe                             |
|                           4099 | 1024 vollständige Frames und beschädigter Schluss mit drei verwaisten Bytes |
|                           4100 | Ein zusätzlicher gültiger Frame im Restfenster                              |

Der Prüfer unterscheidet einen bereits im Header erkennbaren Längenfehler vom Abbruch während des Lesens.
Im zweiten Fall bleiben bestätigte Resultate markiert verfügbar. Im ersten Fall startet kein Decoderlauf.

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

##### Fensterfreigabe

Bei Fensterlänge $W$, Schritt $H$ und $N$ zusammenhängenden Frames beträgt die Zahl vollständiger Fenster

```math
K=\max(0,1+\lfloor(N-W)/H\rfloor).
```

Die nächste Startposition ist $KH$ relativ zum Abschnitt. Eine Lücke beendet diese Zählung vor dem Neustart.

##### Fortsetzung über Blockgrenzen

Nach Ausgabe eines Fensters verwirft der Ring genau H verbrauchte Positionen und behält die Überdeckung. Bei
W = 8 und H = 3 liefern die Teillängen 5 und 6 zusammen Starts bei 0 und 3. Ab Frame 6 bleiben fünf echte
Werte. Der Abschluss kennzeichnet die Länge vor jeder zulässigen Auffüllung. Nach einer Lücke beginnt die
Historie leer.

##### Kontrollfall 02

**Fenster über Transportgrenzen**

Das Kontrollmodul verbraucht für diesen Fall 1024 Frames je Fenster mit Hop 256.
Der Scheduler hält Beginn und Ende des nächsten Fensters auf der ursprünglichen Achse.
Ein Endwert bezeichnet die erste Position nach dem benötigten Sample.

|  Zugeführte Frames | Neu vollständige Fenster | Nächster offener Beginn |
| -----------------: | ------------------------ | ----------------------: |
|                511 | keine                    |                       0 |
|        weitere 513 | [0,1024)                 |                     256 |
|        weitere 255 | keine                    |                     256 |
| ein weiterer Frame | [256,1280)               |                     512 |

Bei einer bestätigten Lücke [1280,1408) bleiben die zwei abgeschlossenen Fenster erhalten.
Die Messung übernimmt keine 768 alten Samples für ein vermeintlich durchgehendes drittes Fenster.
Nach Wiederbeginn liegt das erste vollständige Fenster des Folgeabschnitts bei [1408,2432).
Die Fristen für neu entstehende Evidenz folgen SPEC-063.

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

##### Abhängigkeiten

Aus den angeforderten Modulen $A$ und den Pflichtabhängigkeiten $D$ bildet der Planer bis zum Fixpunkt

```math
A_0=A,\qquad A_{k+1}=A_k\cup\bigcup_{m\in A_k}D(m).
```

Er entnimmt jeweils das erste bereite Modul nach Kennung. Ein blockierter Rest zeigt einen Zyklus an.

##### Planfreigabe

Der Planer markiert je Knoten ungesehen, in Arbeit oder fertig. Ein Besuch eines Knotens in Arbeit liefert
die Folge der Zykluskanten. Bei zwei Verbrauchern eines fertigen Vorprodukts erhöht sich nur die Leserzahl.
Für A → B und A → C mit gleichem Profil entstehen drei Auswertungen und zwei Bestätigungen für A.

##### Kontrollfall 03

**Vorleistungen in einem Modulplan**

Das Prüfangebot enthält A für Fensterbildung, B für einen Spektralbefund und C für eine zweite Auswertung.
B und C fordern A mit identischen Eingangskennungen und Parametern an. Der Planer markiert die direkt
angeforderten Kennungen und ermittelt die transitive Menge der benötigten Ergebnisse.
Bei einer Kennung mit mehreren parametrierten Aufrufen gehört das effektive Profil zum Schlüssel.

| Direkte Auswahl                                                       | Ausgeführte fachliche Instanzen     | Öffentliche Modulbefunde      |
| --------------------------------------------------------------------- | ----------------------------------- | ----------------------------- |
| Nur B                                                                 | A und B                             | B                             |
| B und C mit gemeinsamem Raster                                        | A einmal, B und C je einmal         | B und C                       |
| B und C mit verschiedenen Fenstergrößen                               | Zwei A-Instanzen, B und C je einmal | B und C                       |
| B mit zusätzlicher unverzögerter Kante zurück zu seiner Vorleistung A | Kein Start                          | Planungsfehler mit Zykluspfad |

Der Prüfer vergleicht bei gleicher Konfiguration den B-Befund des Einzelauftrags mit dem B-Befund aus
dem gemeinsamen Auftrag. Bei Ausfall von A meldet der Bericht die betroffenen Abhängigkeiten nach SPEC-003.

### Akustische Merkmale und Tonerkennung

#### LH-FA-04.a — Akustische Grundmerkmale bestimmen

Die Peakverfeinerung und die Randbehandlung folgen SPEC-061.

##### Effektivwert, Spitzenwert und Pegel

Die Pegelmessung verwendet je Kanal die $N$ gültigen, ungewichteten Samples $x[n]$ im Messintervall.
Die Amplituden sind auf Vollaussteuerung normiert. Ein leeres Intervall liefert keine Messung.

###### Effektivwert (RMS)

```math
\mathrm{RMS}(x) = \sqrt{\frac{1}{N}\sum_{n=0}^{N-1} x[n]^2}
```

Der Nenner zählt die tatsächlich vorhandenen Samples. Ein aufgefülltes Restfenster behält seine gültige Länge.

###### Spitzenwert (Peak)

```math
\mathrm{Peak}(x) = \max_{0 \le n < N} \lvert x[n]\rvert
```

Der Betrag berücksichtigt positive und negative Ausschläge gleichermaßen.

###### Pegel in dBFS

```math
L_{\mathrm{dBFS}} = 20\log_{10}\left(\frac{A}{A_{\mathrm{FS}}}\right), \qquad A>0
```

$A$ ist der lineare RMS- oder Peak-Wert. Im normierten Profil gilt $A_{\mathrm{FS}}=1$.
Bei Stille bleiben beide linearen Werte null. Der logarithmische Wert fehlt mit dem Grund Stille.

**Rechenprobe.** Für $x=(-1,0,1,0)$ beträgt die Quadratsumme 2. Bei vier Samples ergibt sich

```math
\mathrm{RMS}(x)=\sqrt{\frac{2}{4}}\approx 0{,}7071,
\qquad \mathrm{Peak}(x)=1.
```

Das entspricht rund −3,01 dBFS für RMS und 0 dBFS für Peak.

##### Spektralamplitude und Frequenzachse

Das einseitige Amplitudenspektrum teilt durch die Fenstersumme und verdoppelt innere Bins. Eine Parabel um
das stärkste isolierte Maximum verfeinert die Frequenzschätzung. Die Amplitude hat die Einheit FS.
Bei einer Transformationslänge $N$, Rate $f_s$ in Hz und Binindex $k$ gilt

```math
f_k = \frac{k f_s}{N}.
```

Beim periodischen Hann-Profil liegt Bin 100 mit 2048 Frames und 48 kHz bei 2343,75 Hz. Ein Randmaximum wird
ohne ungültigen Nachbarzugriff bewertet. Die Sinusprüfung vergleicht den Pegel mit den tatsächlichen Samples
statt mit einem angenommenen idealen Spitzenwert.

##### Skalierung am Fensterrand

Die Prüfsumme über gültige Samples verwendet die tatsächliche Belegung. Ein belegter Wert 0,5 und drei
Paddingwerte ergeben Zeit-RMS 0,5. Der Spektralpfad führt die vier Positionen samt Maske. Er verdoppelt bei
gerader Länge nur die inneren positiven Amplitudenbins. Bei Fenstersumme null entfällt die
Amplitudenschätzung.

Das Referenzraster wählt für ein Plateau dessen ersten Index gemäß SPEC-061, sofern auf beiden Seiten kleinere
Werte vorliegen. Für einen isolierten inneren Peak mit Nachbarbins gilt SPEC-061. Der Labortest verschiebt
den Eingangsstart und zieht vor dem Vergleich die durch die Verschiebung verursachte Phase ab.

##### Kontrollfall 04

**Fenstersumme und einseitiger Pegel**

Die Pegelprobe verwendet ein rechteckiges Fenster von vier Frames. Bei der Folge (0,5, 0, −0,5, 0)
ergeben sich die DFT-Beträge (0, 1, 0, 1). Die Fenstersumme ist vier. Im einseitigen Spektrum erhält
der innere Bin eins die Amplitude 0,5 FS. Die Folge (0,5, −0,5, 0,5, −0,5) liefert im Nyquist-Bin zwei
den Betrag zwei. Die Amplitude nach Normierung beträgt dort ebenfalls 0,5 FS.

Beim Fenster mit ausschließlich Nullen liefert das Modul gültige lineare Nullwerte und keine gesicherte
dominante Frequenz. Die Gegenprobe speist einen nicht endlichen Wert nur im zweiten Kanal ein.
Der Fehler bezeichnet Kanal und Position vor Veröffentlichung einer scheinbar vollständigen Stereomessung.

#### LH-FA-05.a — Mehrstimmige Töne erkennen

Die Teiltöne werden nach SPEC-061 verteilt. Der unabhängige Prüfer ordnet die Ergebnisse gemäß SPEC-054 zu.

Aus lokalen Spektralmaxima entstehen Grundtonkandidaten durch Division durch mögliche Harmonischenordnungen.
Einen bestätigten Ton stützt ein eigener Peak am Grundton.
Der Detektor bewertet gemeinsam erklärbare Teiltöne und konkurrierende Grundtöne pro Fenster. Dabei zählt
ein geteilter Partialton mit höchstens seiner beobachteten Energie. Zeitliche Zuordnung verbindet Kandidaten
über benachbarte Fenster anhand von Frequenzabstand und Pegelverlauf. Mehrdeutige Zuordnungen bleiben
sichtbar.

##### Notennummer und Abweichung in Cent

```math
m = 69 + 12\log_2\left(\frac{f}{a}\right)
```

```math
\Delta_{\mathrm{Cent}} = 100\left(m-\mathrm{round}(m)\right)
```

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

##### Auswahl mehrerer Grundtöne

Die Vorschläge aus SPEC-061 bilden eine endliche Kandidatenmenge. Im kleinen Gegenversuch prüft der Rechner
alle zulässigen Teilmengen. Je Peak verteilt er die gemessene Leistung proportional zu den positiven
Modellansprüchen bis zur Summe dieser Ansprüche. Der kleinere Wert aus Anspruchssumme und verfügbarer
Leistung begrenzt die Zuteilung. Er vergleicht ungebundene Leistung und Modellkosten nach dem fixierten
Profil. Ein zusätzlicher Ton ohne eigene Evidenz bleibt Alternative.

Im unabhängigen Kleinstprofil entsteht aus jedem Peak im Zielbereich genau ein Kandidat mit dessen Frequenz
f und Leistung P. Ein Grundton ohne eigenen Peak bleibt eine Alternative mit dem Grund „Grundton nicht
beobachtet“ und zählt nicht als bestätigter Ton. Der Kandidat besitzt alle Ordnungen j mit j · f im
Messband. Die Ordnung j erhält den nächsten Peak, wenn dieser höchstens 30 Cent und höchstens f / 4 von
j · f entfernt liegt.

Für j = 1 beträgt der Modellanspruch P. Ab j = 2 ist er der größere von zwei Werten. Der erste ist
3 · P / j². Der zweite ist das Dreifache der Wurzel aus dem Produkt der Leistungen, die an den Ordnungen j − 1 und
j + 1 liegen. Eine unbesetzte Nachbarordnung setzt den zweiten Wert auf null. Der erste Wert lässt Obertöne
bis 4,8 dB über der Vorlage 1 / j² zu, der zweite folgt Formanten und starken einzelnen Obertönen.

Der Fehlanteil eines Kandidaten ist die Summe von 1 / j² über alle messbaren unbesetzten Ordnungen bis
zwölf, geteilt durch die Summe von 1 / j² über alle messbaren Ordnungen bis zwölf. Positionen außerhalb des
Messbands entfallen. Der Kontrollscore ist der nicht erklärte Leistungsanteil plus 0,01 je Grundton plus
0,01 mal Summe der Fehlanteile. Es gewinnt die Teilmenge mit dem kleinsten Score. Eine stumme Eingabe
verlässt den Pfad vor der Bewertung.

Ein Fenster gilt als tonal, wenn der kleinste Score höchstens 0,12 beträgt. Liegt er darüber, wiederholt der
Prüfer die Auswahl mit bis zu sechs Grundtönen. Erreicht sie höchstens 0,09, gilt das Fenster ebenfalls als
tonal. Die Töne der ersten Auswahl bleiben erhalten, und der Bericht nennt die Auswahlgrenze. Andernfalls
bleibt das Fenster tonlos, und alle Kandidaten sind unsicher. Fünf gleich starke, isolierte Sinustöne
erreichen mit vier Tönen 0,25 und mit fünf Tönen 0,07. Wegen des Gleichstands aller Vierergruppen bleibt
dort jeder Ton unsicher. Breitbandiges Rauschen verteilt seine Leistung auf viele Peaks und bleibt über
beiden Grenzen. Ein Ton gilt erst als bestätigt, wenn ein gleich langes Fenster 50 ms früher oder 50 ms
später ebenfalls einen Ton innerhalb von 35 Cent auswählt. Andernfalls bleibt er unsicher.

Erreichen mehrere Auswahlen denselben kleinsten Score mit einer Abweichung bis 10⁻⁹, gelten nur Töne aus
allen diesen Auswahlen als bestätigt. Die übrigen bleiben unsicher.

Liegt an der zweiten Ordnung eines bestätigten Tons mehr Leistung als 3 · P / 4 und ist die Oktave nicht
bestätigt, führt der Bericht sie als unsichere Alternative mit dem Grund „Oktave nicht trennbar“.

Zur festen Probe setzt der Prüfer die Zahl aktiver Grundtöne auf höchstens vier. Das Messband endet bei 20
kHz. Alle Leistungen beziehen sich auf die Gesamtleistung im Prüfband. Bei Gesamtleistung zehn und von
einer, zwei und drei Komponenten erklärten Leistungen 6, 9 und 9 folgen bei vollständig besetzten Ordnungen
die Scores 0,41, 0,12 und 0,13. Das Zweiermodell gewinnt diesen Vergleich und erfüllt die Grenze genau.

**Sinusprobe.** Ein einzelner Peak bei 440 Hz mit Leistung eins besetzt nur die erste Ordnung. Die Summe von
1 / j² bis zwölf beträgt 1,56498, der Fehlanteil 0,36101 und der Score 0,01361. Die leere Menge erreicht 1,00. Der
Grundton 440 Hz gewinnt. Zwei gleich starke Peaks bei 440 und 660 Hz ergeben für dieses Paar 0,02722.

**Dreiklangprobe.** Drei gleich starke Peaks bei 220, 330 und 440 Hz besetzen bei 220 Hz die Ordnungen eins und
zwei. Der Fehlanteil beträgt dort 0,20127, bei 330 und 440 Hz je 0,36101. Die vollständige Menge erreicht
0,03923. Ohne 440 Hz deckt der Anspruch von 220 Hz nur 0,75 der dritten Leistung. Es fehlen 0,08333 der
Gesamtleistung, der Score steigt auf 0,10896. Ein Kandidat 110 Hz entsteht mangels eigenem Peak nicht.

**Obertonprobe.** Ein Sägezahn mit 110 Hz und Teiltonleistungen 1 / j² bis 20 kHz besetzt alle Ordnungen.
Der Kandidat 110 Hz erklärt die gesamte Leistung und erreicht 0,01. Liegt der zweite Teilton eines Tons mit
220 Hz bei 0,794 statt 0,25 und folgen die Ordnungen drei bis zwölf der Vorlage, beträgt sein Anspruch 1,0.
Auch dieser Ton erreicht 0,01 allein. Zwei gleich starke Sinustöne bei 220 und 440 Hz haben keine dritte
Ordnung. Der Anspruch bleibt dort bei 0,75, und beide Töne gelten als bestätigt.

##### Kontrollfall 05

**Zuordnung bei mehr Kandidaten als Plätzen**

Die Referenz prüft vier Plätze mit fünf isolierten, gleich zuverlässigen Frequenzkandidaten.
Die ersten drei erklären jeweils eine andere Partialgruppe. Für den vierten Platz liegen zwei konkurrierende
Erklärungen derselben verbleibenden Energie vor. Übernimmt die vierte Hypothese bei Gesamtenergie neun
bereits sechs Einheiten, verbleiben für die fünfte höchstens drei gemäß SPEC-061.
Die Liste führt die offene Alternative und den Grund der Auswahlbegrenzung.

Bei gleicher Evidenz beider Alternativen stabilisiert die Kennung die Darstellung. Die mehrdeutige vierte
Position bleibt unbestimmt. Drei bestätigte Treffer unter vier Solltönen liefern bei sonst fehlenden Meldungen
drei TP und eine FN, also Micro-F1 von 6/7 gemäß SPEC-054. Der reine Diagnosekandidat erzeugt keinen weiteren TP.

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

##### Periodische Evidenz

Für die gültige Verzögerungsspur $d_n$ aus SPEC-062 prüft das Kontrollprofil je Rate $f$ die Restenergie

```math
R(f)=\min_{a,b,c}\sum_n(d_n-c-a\cos(2\pi ft_n)-b\sin(2\pi ft_n))^2.
```

Das Minimum liefert die Rate. Bei konstantem Verlauf fehlt die Evidenz für eine Modulation.

##### Modulationssuche

Aus den gültigen Fenstern bildet der Detektor die Lagspur nach SPEC-062. Für jede gebundene Rate löst er das
dortige lineare System per QR und vergleicht die Restquadratsumme mit dem konstanten Fit. Die relative
Abnahme ist eins minus Rest durch konstanten Fehler. Null im Nenner lässt keine Periodizität erkennen. Das
Raster enthält beide Profilgrenzen. Ein Sieger benötigt auch die Konkurrenzprüfung aus SPEC-055.

Für die unabhängige Gegenrechnung setzt der Prüfer bei jedem gültigen Zeitpunkt die Zeile (1, cos(2πft),
sin(2πft)) an. Er verwirft rangdefiziente Designs und berechnet die Summe der quadrierten Abweichungen nach
Rückprojektion. Im Paarvergleich erzeugt er mit den ermittelten Lags die verzögerte trockene Spur und löst
den Mischfit aus LH-FA-23.a. Die konstante Gegenprobe verwendet dasselbe Intervall und dieselbe Zahl gültiger
Beobachtungen.

Für den äquivalenten Kontrollfit nach LH-FA-07.a setzt der Prüfer d in Frames ein. Der Zeitpunkt t steht
in Sekunden. Die Rate f steht in Hz. Eine Verschiebung des Zeitursprungs erfordert eine neue Phasenreferenz
vor dem Koeffizientenvergleich.

##### Kontrollfall 06

**Beobachtungsende der langsamsten Modulation**

Der Analysetakt nutzt die tatsächliche Dauer zusammenhängender gültiger Evidenz aus SPEC-062.
Bei 48 kHz und 0,1 Hz sind drei Perioden exakt 1 440 000 Frames.
Bis einschließlich der Grenze 1 439 999 verarbeiteter Frames bleibt die Beobachtung zu kurz.
Mit Eingang des letzten notwendigen Frames wird die Vergleichsentscheidung fällig.
Ein festes Delay mit ansonsten gleicher Energie liefert eine konstante Verzögerungsspur.
Bei konstanter Spur und ausreichender Anregung erklärt das statische Modell den Verlauf vollständig.
Die zeitliche Probe weist die Dauer, das konkurrierende Modell und das Urteil je Kanalmodus getrennt aus.

#### LH-FA-07.a — Chorus-Parameter schätzen

Die Koeffizienten aus SPEC-062 liefern die Größen für den gemeinsamen Vergleich in SPEC-056.

Der Schätzer passt einen periodischen Verlauf an die Verzögerungsspur jeder unterscheidbaren Kopie an.
Zeitmittel und maximale absolute Abweichung liefern Grundverzögerung und Tiefe in ms, der Kehrwert der
Periodendauer die Rate in Hz. Ohne trockene Spur dienen zeitvariable Korrelationsmaxima als Beobachtung. Bei
überlagerten Spuren trägt jeder Parameter einen eigenen Gültigkeitsstatus.

Der gemeinsame Treffer verlangt alle drei gültigen Parameter im selben Fall gemäß LH-QA-04. Der Blindlauf
erhält nur beobachtetes Audio. Eine zusätzlich gelieferte trockene Spur kennzeichnet eine getrennte
Auswertung.

##### Tiefe und Phase

Im Cosinusfit in Frames steht a für den Cosinusanteil, b für den Sinusanteil und c für den konstanten Term.

```math
D_{ms}=1000\sqrt{a^2+b^2}/f_s,\quad d_{ms}=1000c/f_s,\quad \phi=\mathrm{atan2}(b,a).
```

Das Profil schreibt die Bewegung als Cosinus mit abgezogener Phase. Bei Tiefe null entfällt die Phase.

##### Rückweg zur Zeitachse

SPEC-062 liefert die Beobachtung in Sekunden. Der Prüfer multipliziert jede gültige Verzögerung für den
Sinusfit mit 1000 und für den Cosinusfit mit der Abtastrate in Hz. Die drei Koeffizienten des Cosinusfits
heißen hier a, b und c. Für den Sinuskoeffizienten u, den Cosinuskoeffizienten v und den Grundwert des
Millisekundenfits gilt

- a = v · fₛ / 1000
- b = u · fₛ / 1000
- c = Grundwert in ms · fₛ / 1000

Bei u = 3 ms, v = 0 und 48 kHz ergibt der Cosinusfit a = 0 und b = 144 Frames.
Der Cosinus mit abgezogener Phase π/2 entspricht dem Sinus mit addierter Phase null.
Der Prüfer vergleicht beide modellierten Verzögerungen in ms an denselben Zeitpunkten.
Ohne messbare Tiefe bleiben Rate und Phase offen.

##### Kontrollfall 07

**Modulationstiefe aus Verzögerungsgrenzen**

Der Kontrollfall bindet die nach SPEC-062 identifizierte Ein-Stimmen-Spur an die beiden Extrema
816 und 1104 Frames bei 48 kHz. Die Mitte beträgt 960 Frames, die halbe Spannweite 144 Frames.
Das entspricht 20 ms Grundverzögerung und 3 ms Tiefe. Zwischen zwei Maxima mit 24 000 Frames Abstand
ergibt sich eine Rate von 2 Hz. Die Freigabe erfordert die Beobachtung gemäß SPEC-056.

Bei nur einem Maximum bleibt die aus dem Abstand berechnete Rate ohne zweite Zeitmarke unbestimmt.
Eine zweite unauflösbare Kopie sperrt die individuelle Tiefenangabe, sobald beide Spuren dieselben Extremwerte
erklären könnten. Der Bericht hält die weiterhin identifizierbaren Gruppenwerte getrennt fest.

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

##### Revisionsauswahl

Der Empfänger bestimmt für jeden Ergebnisschlüssel $k$ aus den empfangenen Revisionen die gültige Sicht

```math
r_k=\max\lbrace r:(k,r)\text{ vollständig empfangen}\rbrace.
```

Identische Wiederholungen zählen einmal. Abweichender Inhalt bei gleicher Revision ist ein Vertragsfehler.

##### Abschluss je Schlüssel

Der Empfänger speichert pro Auftrag und Schlüssel die höchste übernommene Revision und das Abschlussmerkmal.
Nach den Revisionen 1, 3 und 2 bleibt 3 sichtbar. Nach dem Abschluss endet die Änderbarkeit. Ein identisches
Duplikat bleibt wirkungslos. Eine widersprechende Abschlussmeldung wird als Protokollfehler ausgewiesen.

Der Modulabschluss führt je ausgewähltem Modul den letzten bestätigten Stand mit. Für eine Revision mit
Ereignissen an zwei Zielen protokolliert der Auftrag die vom jeweiligen Ziel bestätigte Revision getrennt.
Nur eine erfolgreiche Bestätigung gibt den zugehörigen Versandplatz nach SPEC-052 frei.

##### Kontrollfall 08

**Drei fachlich verschiedene Nullfälle**

Der Empfänger ordnet zuerst den Ausführungszustand und danach das Urteil gemäß SPEC-003 zu.
Die Feldfolge der Gegenprobe arbeitet mit derselben Messposition und derselben Rate.

| Eingabe                                 | Ausführung       | Fachlicher Wert und Grund                                   |
| --------------------------------------- | ---------------- | ----------------------------------------------------------- |
| Auswertbare Stille am Pegelmodul        | Ausgeführt       | RMS numerisch null, logarithmischer Wert fehlt wegen Stille |
| Unzureichende Beobachtung beim Detektor | Ausgeführt       | Urteil unbestimmt, Grund Beobachtungsdauer                  |
| Zwingende Vorleistung fehlgeschlagen    | Nicht ausgeführt | Kein Detektorurteil, Kennung der betroffenen Vorleistung    |

Der Endpunkt übernimmt die Revision 2 nach Revision 1 nur für denselben Schlüssel. Eine spätere Revision 1
ersetzt den neueren Wert nicht. Ein unbekanntes Pflichtformat erzeugt SPEC-011 und den Konfigurations-Exitcode
aus SPEC-052 vor der ersten regulären Ausgabe. Die Diagnose verwendet stderr.

#### LH-FA-09.a — Analyse konfigurieren und zurücksetzen

Der Konfigurationsleser prüft die Schlüssel jeder Quelle und führt Standardwerte, YAML und explizite CLI-Werte
in dieser Reihenfolge zusammen. Pro Schlüssel gewinnt der letzte gesetzte Wert, auch bei 0 oder falsch als
explizitem Zahlen- bzw. Wahrheitswert. Erst die vollständig validierte Konfiguration aktiviert den Auftrag.
Reset übernimmt die Konfiguration, erzeugt eine neue Analysekennung und leert Fenster, Filterzustände,
Ereignisse und Suchzustand. Bestätigte Ausgaben bleiben beim alten Auftrag. Unbestätigte Revisionen
verwirft der Reset gemäß SPEC-030.

Der Leser lehnt unbekannte Schlüssel bereits in der betreffenden Quelle ab. Reset trennt den bisherigen
Ereignisstrom an der Auftragsgrenze. Ein Block nach Reset hat denselben Anfangszustand wie der erste Block
einer unabhängigen Analyse mit gleicher Konfiguration.

Beim Parameter Blocklänge führt ein Standardwert von 1024 mit 512 in der Datei und 256 in der Kommandozeile
zu 256. Nach Reset bleiben 256 wirksam. Die alte Analyse endet ohne offene fachliche Ereignisse im neuen
Auftrag.

Eine explizite Rücksetzung verwirft auch den Zufallszustand je Modul. Ein
ungültiger Schlüssel führt zu einer Diagnose mit Herkunft und Feldpfad. Eine Erstanalyse mit ungültiger
Konfiguration besitzt keine aktivierten Module.

##### Wertbindung

Für die geordneten Konfigurationsquellen $Q_i$ bestimmt der Leser je Schlüssel $k$ den letzten expliziten
Eintrag

```math
i^*=\max\lbrace i:k\in Q_i\rbrace,\qquad v(k)=Q_{i^*}(k).
```

Bei leerer Menge fehlt der Parameter. Ein Reset verwirft den Laufzustand und bindet das gültige Startprofil
neu.

##### Reset-Gegenprobe

Der Test verarbeitet A, setzt zurück und verarbeitet B. Er vergleicht B mit einem frischen Auftrag für B
unter denselben aufgelösten Werten und Seeds. Vor dem Vergleich ersetzt er nur die laufabhängigen Kennungen
gemäß SPEC-059. Ein durch A gefüllter Restpuffer darf weder die erste Zeitmarke noch einen Pegel von B
ändern.

##### Kontrollfall 09

**Effektive Einstellung und Reset**

Ein Parameter für die Fensterlänge besitzt den Standard 2048. Die YAML-Datei setzt 4096, die CLI setzt 1024.
Die gebundene Länge beträgt 1024. Ohne expliziten CLI-Wert gilt 4096. Die Herkunft je Feld bleibt abrufbar.
Ein explizites numerisches Nullgewicht gewinnt gegenüber einem positiven Standard, sofern der Parameter
den Wert null zulässt. Ein unzulässiger Hop von null liefert dagegen SPEC-011 mit dem betroffenen Schlüssel.

Die Validierung prüft unbekannte Schlüssel in jeder Quelle vor Zusammenführung. Ein gültiger CLI-Wert darf
eine unbekannte YAML-Eigenschaft nicht verdecken. Eine erneute Initialisierung mit denselben wirksamen
Werten liefert gemäß SPEC-059 eine neue Auftragskennung und eine leere Historie.

#### LH-FA-10.a — Live-Audioaufnahme

Die Aufnahme öffnet das gewählte ALSA-Gerät mit ausgehandeltem Mono- oder Stereoprofil. Der Adapter ordnet
Gerätepositionen fortlaufenden Frames zu. Bei Überlauf meldet er die Differenz zur erwarteten Position, bei
unbekannter Verlustdauer einen kontrollierten Abbruch. Ein fehlendes Gerät liefert einen Gerätefehler vor
der ersten Übergabe.

##### Gerätelücken

Für absolute Gerätestarts $p_i$ und gültige Blocklängen $N_i$ berechnet der Adapter

```math
g_i=p_i-(p_{i-1}+N_{i-1}).
```

Positive Werte markieren verlorene Frames. Negative Werte erfordern vor der Ausgabe eine Klärung der
Zeitbasis.

##### Position nach Überlauf

Folgt auf Start 960 mit 480 Frames die Geräteposition 1536, endet der gültige Block bei 1440. Der Adapter
meldet [1440,1536) mit 96 verlorenen Frames und beginnt den Folgeabschnitt bei 1536. Die Umrechnung 96 /
48000 ergibt 2 ms. Bei unbekannter Dauer entfällt die Fortschreibung der Position.

##### Kontrollfall 10

**Gerätezeiger bei Überlauf**

Bei 48 kHz endet die erste erfolgreiche Übernahme nach 480 Frames. Die nächste Geräteposition ist 720.
Die Differenz zur erwarteten Position beträgt 240 Frames oder 5 ms. Der Adapter meldet genau die Lücke
[480,720) und liefert den nächsten gültigen Block mit Beginn 720. Eine zweite Meldung derselben
Hardwareunterbrechung erzeugt keine zusätzliche künstliche Verschiebung.

Bei unbekannter Zahl verlorener Frames endet der Auftrag kontrolliert gemäß SPEC-030 mit SPEC-105 und
`completion_status` `failed`. Bestätigte Ergebnisse bis zur letzten gesicherten Position bleiben erhalten.
Der Bericht nennt die letzte gesicherte Position 480 und den fehlenden Zeitbezug. Eine Fortsetzung erfordert
einen neuen Auftrag. Die Geräteprobe trennt einen regulären Stop von einem Geräteverlust vor erster
Übernahme. Eine fehlende Gerätebindung hält den Auftrag vor dem Zustand „laufend“ an.

### Musikalische Ereignisse und Quellen

#### LH-FA-11.a — Tonverlauf und Lautstärke

Eine Tonspur führt Beginn, vorläufiges Ende, Frequenzstützstellen und geschätzten RMS-Pegel des zugeordneten
Anteils in dBFS. Bei Überlappung entscheidet die Zuordnung der Teiltöne über getrennte Pegel. Unauflösbare
Anteile bleiben unsicher. Stille öffnet keine Spur, EOF schließt offene Verläufe an der Aufnahmegrenze.

##### Verlauf je Spur

Für zwei positive Frequenzstützstellen mit Abstand $T$ und einen Anteil $u$ der verstrichenen Zeit gilt im
Centprofil

```math
f(u)=f_0(f_1/f_0)^u,\qquad v=1200\log_2(f_1/f_0)/T.
```

Die Geschwindigkeit steht in Cent/s. Über Spurabbrüche hinweg entfällt die Interpolation.

##### Pegel aus Teilspuren

Der Prüfer summiert die zugeordneten komplexen Beiträge einer Spur vor der Rücktransformation. Aus den
rekonstruierten Werten berechnet er die Wurzel des Mittels der Quadrate nach LH-FA-04.a. Zwei
gegenphasige Beiträge gleicher Stärke in derselben Zelle ergeben null. Bei fehlender Trennung bleibt der
Pegel als Schätzung markiert.

Ein Verlauf mit Werten bei 0 und 100 ms und Frequenzverhältnis zwei hat in der Mitte den Faktor √2, die
Geschwindigkeit beträgt 12000 Cent/s. Die Oktavspanne ergibt sich dabei aus dem Frequenzquotienten,
unabhängig vom absoluten Ausgangston.

##### Kontrollfall 11

**Fortlaufende Pegelstützstellen**

Die Spur führt je Beobachtungsintervall die Samplezahl und die zugeordnete Quadratsumme je Kanal.
Liegen in zwei aufeinanderfolgenden Intervallen 100 Frames mit RMS 0,5 und 300 Frames mit RMS 0,25 vor,
berechnet das Modul die gemeinsame Stützgröße aus beiden Energiesummen.

```math
A=\sqrt{\frac{100\,(0{,}5)^2+300\,(0{,}25)^2}{400}}\approx0{,}330719\ \mathrm{FS}.
```

Eine nicht auflösbare Überlagerung erhält am Stützpunkt eine Zuordnungsalternative. Die Aufteilung darf
den verfügbaren Betrag der Partialenergie gemäß SPEC-061 nicht vervielfachen. Der letzte gültige Stützpunkt
vor EOF und das exklusive Ende der Spur dürfen an verschiedenen Positionen liegen.

#### LH-FA-12.a — Akkorderkennung

Der Akkordvergleich summiert die Evidenz je Tonklasse über die Oktaven und vergleicht alle zwölf
Transpositionen der Mengen {0,4,7} und {0,3,7}. Der Basston beschreibt die Umkehrung. Bei fehlender Terz
bleiben konkurrierende Deutungen erhalten. Stille ergibt keinen Akkord, uneindeutige Evidenz den Status
unbestimmt.

Das Vokabular benennt Grundton und Qualität unabhängig von der Basslage. C, E und G ergeben C-Dur, auch
mit E im Bass. Der Prüfer verrechnet die Dauer je Grundton- und Qualitätslabel einschließlich Kein-Akkord.
Die Klassifikation benötigt keinen vorgelagerten Tonartdetektor.

##### Vorlagenvergleich

Für Tonklassenenergie $e$ und binäre Akkordmaske $m$ bewertet das Prüfprofil die normierte Übereinstimmung

```math
s(m)=\frac{e^\top m}{\|e\|_2\|m\|_2}.
```

Bei Gesamtenergie null entfällt die Division. Gleiche Höchstwerte behalten alle beteiligten Vorlagen.

##### Oktavfaltung

Die Klassennummer ist der nichtnegative Rest der Notennummer bei Division durch zwölf. Bei Evidenz 2 und 1 in
zwei Oktaven derselben Klasse stehen vor der Normierung drei Einheiten in diesem Feld. Eine fehlende Terz
ergibt für die beiden sonst identischen Dreiklangmasken gleiche Skalarprodukte und gleiche Normen. Das
Bassmerkmal wird erst nach der Qualitätsentscheidung angewandt.

Zur zeitlichen Stabilisierung rechnet der kleine Prüfpfad für jede Schablone die lokale Ähnlichkeit plus den
besten vorherigen Wert abzüglich der gebundenen Wechselkosten bei Klassenwechsel. Der Startwert ist die erste
gültige Ähnlichkeit. Der Rückweg beginnt beim besten Endzustand. Ein als stumm markierter Abschnitt trennt
die Pfade.

##### Kontrollfall 12

**Akkordkandidaten bei fehlender Terz**

Die technische Probe verwendet zwölf Tonklassen mit Eins an den belegten Stellen und sonst null.
Pro Grundton verschiebt der Vergleich das gebundene Dur- und Mollmuster zyklisch und zählt die belegten
Templatepositionen. Die Klasse des Basstons wird separat aus der tiefsten gesicherten Spur bestimmt.
Bei aktiven Klassen 0, 4 und 7 erhält das Durmuster ab 0 drei Treffer und das Mollmuster ab 0 zwei.
Bei aktiven Klassen 0 und 7 erreichen beide zwei Treffer. Ein fehlender dritter Beleg lässt beide sichtbar.
Bei leerer Evidenzmenge gibt die Probe Kein-Akkord aus. Der zeitgewichtete Vergleich folgt SPEC-057.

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

##### Tickposition

Für Abschnittsdauern $t_j$ in Sekunden bis zum Ereignis, Tempo $b_j$ in BPM und Auflösung $P$ gilt

```math
z=P\sum_j t_j b_j/60.
```

Der Export rundet erst die Gesamtposition. Delta-Ticks sind Differenzen der gerundeten absoluten Positionen.

##### Temposprung

Der Leser zerlegt das Intervall am Tempowechsel. Eine Sekunde bei 120 BPM und eine halbe bei 60 BPM ergeben
bei 960 Ticks je Viertel 1920 + 480 = 2400 Ticks. Beginn und Ende verwenden dieselbe Karte. Ergibt die
Rundung für beide denselben Tick, meldet der Export die Kollision und prüft eine zulässige Mindestdauer gegen
die Zeitgrenze.

Die lineare Pegelprobe setzt für gemessenen Pegel L und festgelegte Enden l < h den Anteil u auf (L − l) / (h
− l), begrenzt auf 0 bis 1. Die Anschlagsstärke beträgt 1 plus die gerundeten 126 · u. Die Mitte ergibt 64.
Der Sollprüfer integriert exportierte Tickdifferenzen mit der ausgelesenen Tempokarte zurück zu absoluten
Sekunden.

Für die SMF-Kleinprobe entsprechen 0,5 s bei 120 BPM und 960 Ticks je Viertel genau 960 Ticks. Als laufende
Differenz zweier Ereignisse mit den absoluten Positionen 127 und 255 schreibt der Export den Wert 128 als
variable Bytefolge 81 00 in Hex. Das erste Byte trägt die Fortsetzung. Der unabhängige Leser multipliziert
den bisherigen Wert je Byte mit 128 und addiert dessen untere sieben Bits.

##### Kontrollfall 13

**Ereignisende über einen Tempowechsel**

Bei 960 Ticks je Viertel und einem Wechsel von 120 auf 60 BPM nach 0,5 s liegt der Wechsel auf Tick 960.
Ein Beginn bei 0,375 s liegt bei Tick 720. Ein Ende bei 0,75 s liegt bei 960 plus 240 und damit bei Tick 1200.
Die Dauer beträgt 480 Ticks. Eine Multiplikation der gesamten Dauer mit dem Starttempo würde 720 Ticks liefern.
Die Rücklesung muss einen Beginn bei 375 ms und eine Dauer von 375 ms ergeben.

Ein gleichzeitig ankommender zweiter Einsatz derselben Tonhöhe erhält seine eigene Zuordnung gemäß SPEC-046.
Ein defektes Ziel beendet den Export vor der Freigabe des neuen Dateistands. Die interne Ereignisfolge bleibt
auch bei fehlgeschlagener Dateiausgabe für den Vergleich verfügbar.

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

| Mischung gegen Referenz | Ausgabe O     | Ausgabe E                    | Ausgabe P    |
| ----------------------- | ------------- | ---------------------------- | ------------ |
| O                       | unbestimmt    | obere Grenze                 | obere Grenze |
| E                       | untere Grenze | Ausgabe minus Mischung in dB | obere Grenze |
| P                       | untere Grenze | untere Grenze                | unbestimmt   |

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

##### Quellenmasken

Bei geschätzten nichtnegativen Leistungen $P_i$ pro Zeit-Frequenz-Zelle verteilt der Trenner das Spektrum $X$
nach

```math
X_i=X\frac{P_i}{P_r+\sum_jP_j}.
```

Der nichtnegative Restanspruch $P_r$ führt nicht zuordenbare Leistung ins Residuum und beträgt ohne Vorgabe null.
Bei Nennersumme null geht die gesamte Zelle ins Residuum. Die Gegenprobe summiert Quellen und Rest.

##### Maskenprüfung je Zelle

Bei Leistungen 3 und 1 und Restanspruch null erhält die erste Quelle ¾ des komplexen Werts und die zweite ¼.
Die beiden inversen Transformationen verwenden identische Fenster und Nenner. Der Prüfer bildet das Rest-PCM
als Original minus Summe aller freigegebenen Spuren. Negative Masken oder ein Kanalwechsel zwischen den
Spuren sperren die Zusammenführung.

Für jede belegte Zelle lautet die Maske der Quelle j im Leistungsprofil Pⱼ / Summe aller Ansprüche
einschließlich Restanspruch. Der Prüfpfad führt die Subtraktion im Zeitbereich nach dem gemeinsamen
Overlap-Add aus, um den Rundungsrest zu erfassen. Bei durchweg null in den Ansprüchen übernimmt die
Restspur den gesamten Eingang.

##### Kontrollfall 14

**Verlust und Unsicherheit pro Zeit-Frequenz-Punkt**

Für das technische Zweiquellenprofil bilden nichtnegative Teilenergien 3 und 1 die Gewichte 0,75 und 0,25.
Bei einem komplexen Eingangswert von 4 ergeben sich die Maskenanteile 3 und 1. Bei konkurrierenden
gleichfrequenten Quellen ohne weitere unterscheidende Merkmale bleibt die Identität gemäß SPEC-045 offen.
Die Summe der zugewiesenen Anteile und der nicht zugewiesenen Restspur ergibt wieder den Eingang.

Ist die gesamte beobachtete Energie null, setzt der Dienst sämtliche Beiträge auf null. Ist der Eingang
aktiv, während alle gültigen Quellgewichte fehlen, übernimmt die Restspur den gesamten Wert.
Der Prüfer unterscheidet „kein Quellenbeleg“ von einer gemessenen stummen Quelle.

### Effektbefunde

#### LH-FA-15.a — Flanger erkennen

Der Flanger-Detektor sucht nach einem annähernd äquidistanten Kamm mit gemeinsam wandernden Kerben. Der
Kehrwert des Kerbenabstands in Hz liefert die Verzögerung in Sekunden. Ein zeitlich konstanter Kamm trägt
keine Modulationsevidenz. Überlappende Verzögerungsmodelle ohne unterscheidbare Merkmale bleiben unbestimmt.

Der Vergleich berücksichtigt direkte und verzögerte Signalanteile. Im Kammfilter-Referenzfall beträgt für 2
ms Laufzeit der Abstand benachbarter Kerben 500 Hz. Die Freigabe erfolgt gegen getrennte Mono- und
Stereofälle mit den Grenzen aus LH-QA-08.

##### Kammabstand

Für benachbarte aufsteigende Kerben $f_i$ schätzt das Prüfprofil den Abstand robust über die Medianbildung

```math
b=\mathrm{median}_i(f_{i+1}-f_i),\quad \tau=1/b,\quad e_i=|f_{i+1}-f_i-b|.
```

Nur positive Abstände zählen. Ein einzelnes Minimum liefert keine Abstandsprobe.

##### Kerbenverfolgung

Bei 400, 900 und 1400 Hz liefern beide Differenzen 500 Hz. Die Laufzeit ist 1000 / 500 = 2 ms. Für jedes
Folgefenster vergleicht der Detektor die vorhergesagten Kerben mit den gültigen Minima in aufsteigender
Ordnung. Mindestens drei Minima sind für die Abstandsprüfung zweier Lücken nötig. Eine zeitlich feste
Struktur allein belegt keine Modulation.

##### Kontrollfall 15

**Kammabstand aus mehreren Kerben**

Das Raster ordnet pro Fenster die Kandidaten nach Frequenz. Die Referenz bildet den Median der positiven
Nachbarabstände und prüft die zeitliche Bewegung derselben Kerben über das Beobachtungsintervall.
Bei Minima 250, 750, 1250 und 1750 Hz beträgt die Schrittweite 500 Hz und die Verzögerung 2 ms.
Eine Folge mit Abständen 500, 1000 und 500 Hz enthält möglicherweise eine fehlende Kerbe.
Der Bericht markiert die fehlende Ordnung und prüft sie vor der Schätzung gegen die spektrale Anregung.
Ein stationärer Kamm ohne Modulationsbeleg bleibt als statische Gegenhypothese im Bericht.

#### LH-FA-16.a — Phaser erkennen

Der Phaser-Detektor verfolgt wandernde Minima über mehrere Frequenzbänder und prüft ihre Abstände gegen
modulierte Allpass-Kaskaden. Ein gleichmäßig gerastertes Delay-Muster dient als Gegenhypothese. Bei
ungenügend angeregten Bändern bleibt die Stufenzahl offen und bei fehlender Trennbarkeit auch das Urteil.

##### Allpassvergleich

Das Kontrollmodell bildet für reelle stabile Koeffizienten mit Betrag unter eins die Antwort am Einheitskreis

```math
A(z)=\prod_i\frac{a_i+z^{-1}}{1+a_i z^{-1}},\quad H(z)=g_d+g_w A(z).
```

Lokale Minima des Betrags werden mit den gemessenen Kerben in Hz verglichen. Reiner Allpass hat Betrag eins.

##### Anpassung des Phasennetzes

Das Prüfprofil durchsucht die zugelassenen Stufenzahlen und stabilen Koeffizientensätze. Es sortiert
vorhergesagte und gemessene Kerben und summiert die quadrierten Frequenzdifferenzen eindeutig gepaarter
Minima. Fehlende Kerben tragen die vorab festgelegten Ausfallkosten. Bei gleicher Evidenz für einen Kamm
greift SPEC-045.

##### Kontrollfall 16

**Vergleich von Phasennetz und Verzögerung**

Das Kontrollprofil bildet für die Übertragungsfunktion des Allpasses und einen Mischanteil $w$ die Antwort

```math
H_{\mathrm{mix}}(f)=(1-w)+wH_{\mathrm{AP}}(f).
```

Bei $w=0{,}5$ und Allpassphase π löschen sich die Pfade aus. Bei Phase null bleibt Betrag eins.
Bei einer reinen Allpassspur und Betrag eins fehlt die Kerbe im Betragsspektrum vollständig.
Der Beobachter vergleicht daher das Kerbenmuster mit der Verzögerungsalternative aus LH-FA-15.a und führt
bei gleichwertiger Erklärung den Status unbestimmt. Fehlende Energie im betreffenden Band schließt
eine gesicherte Stufenzahl aus.

#### LH-FA-17.a — Vibrato erkennen

Pro stabiler Tonspur wird die langsame Grundbewegung vom Verlauf in Cent abgezogen. Periodische Restbewegung
mit kohärenter Verschiebung der Obertöne stützt Vibrato. Tonwechsel, isolierte Pegelmodulation und zu kurze
Spuren liefern keine gesicherte positive Evidenz.

Das Prüfprofil bewertet periodische Tonhöhenbewegung im Bereich 0,5–8 Hz und 10–100 Cent nach LH-QA-08. Bei
0,5 Hz benötigt das Beobachtungsfenster für drei Perioden sechs Sekunden.

##### Centabweichung

Für positive Grundfrequenz und lokalen Trend $g_n$ fitten dieselben Basisfunktionen wie in LH-FA-06.a den
Verlauf

```math
c_n=1200\log_2(f_n/g_n),\qquad D=\sqrt{a^2+b^2}.
```

Für Teilton $k$ ersetzt $f_n$ der gemessene Teiltonwert geteilt durch $k$. Unstimmige Spuren bleiben separat.

##### Phasenkontrolle

Je gültigem Oberton zieht die Analyse den Trend in Cent ab und passt dieselbe Modulationsrate an. Für zwei
Fitschätzungen berechnet sie die gekürzte Phasendifferenz über atan2 von Sinus und Cosinus der Differenz.
179° und −179° liegen zwei Grad auseinander. Ohne messbare Tiefe fehlt die Phasenaussage.

Im linearen Trendprofil passt der Schätzer eine Gerade nach LH-FA-112.a an die gültigen Centwerte einer
einzelnen durchgehenden Spur an. Die inverse Umrechnung der Trendwerte c relativ zu fᵣ ergibt g = fᵣ · 2
hoch (c / 1200). Ein konstanter Anstieg ohne periodischen Anteil liefert im idealen Kleintest Rest null.

##### Kontrollfall 17

**Periodische Abweichung vom langsamen Tonverlauf**

Die Bewertung subtrahiert auf der Centachse die lokale Basisbewegung und prüft die verbleibenden Extremwerte.
Bei maximalem Rest von +40 und minimalem Rest von −40 Cent beträgt die halbe Spannweite 40 Cent.
Zwei Maxima mit 9600 Frames Abstand bei 48 kHz ergeben 5 Hz. Drei vollständige Perioden brauchen 28 800 Frames.
Eine isolierte reine Amplitudenänderung bei unveränderter Frequenz liefert Tiefe null.
Bei einem Sprung der zugehörigen Spurkennung beginnt die zusammenhängende Evidenz neu.
Eine gleich plausible Tonwechselerklärung lässt das Urteil gemäß SPEC-045 offen.

#### LH-FA-18.a — Tremolo erkennen

Das Modul bewertet die periodische Änderung der linearen Amplitudenhüllkurve über mehrere Bänder. Die Tiefe
ergibt sich aus der Differenz der Extremwerte geteilt durch ihre Summe im sinusförmigen Referenzprofil. Bei
verschwindender Summe ist die Tiefe unbestimmt. Wiederholte einzelne Anschläge dienen als konkurrierende
Erklärung.

##### Tremolo und Schwebung

Der Referenzvergleich verwendet eine Sekunde bei 48 kHz ohne zusätzliche Fenstergewichtung.
Die Zeit $t$ steht in Sekunden. Das erste Signal besitzt eine nichtnegative Modulation mit 6 Hz.
Das zweite überlagert zwei konstante Frequenzen mit 6 Hz Abstand.

```math
x_{\mathrm{AM}}(t) = \bigl(0{,}5+0{,}25\cos(2\pi\cdot 6t)\bigr)\cos(2\pi\cdot 400t)
```

```math
x_{\mathrm{Paar}}(t) = 0{,}25\cos(2\pi\cdot397t)+0{,}25\cos(2\pi\cdot403t)
```

Bei der ersten Eingabe liegen die Spektrallinien bei 394, 400 und 406 Hz. Die Hüllkurve schwankt zwischen
0,25 und 0,75 FS. Die Referenztiefe beträgt 50 %. Bei der zweiten Eingabe liegen zwei gleich starke Linien
bei 397 und 403 Hz. Gemäß LH-FA-92.a ergeben sich die folgenden Beträge der analytischen Signale.

```math
A_{\mathrm{AM}}(t) =0{,}5+0{,}25\cos(2\pi\cdot6t)
```

```math
A_{\mathrm{Paar}}(t) =0{,}5\,|\cos(2\pi\cdot3t)|
```

Beide Beträge erreichen sechs Maxima pro Sekunde. Der Detektor prüft deshalb zusätzlich die Lage des
Trägers, die Seitenbänder und die Modulation in getrennt beobachtbaren Bändern. Im zweiten Fall erklärt
das stationäre Frequenzpaar die Schwankung vollständig. Allein aus dem Hüllkurvenverlauf darf kein
gesichertes Tremolo entstehen. Bleiben die Erklärungen gleich plausibel, gilt SPEC-045.
Der Negativfall bleibt im Nenner der Spezifität gemäß SPEC-055.

##### Abgrenzung der Schwebung

Für zwei isolierte Linien bestimmt der Prüfer den Betrag ihrer Frequenzdifferenz und vergleicht ihn mit der
Hüllkurvenrate. 400 und 404 Hz ergeben 4 Hz. Bei konkurrierender Erklärung prüft der Detektor zusätzlich die
gemeinsame Modulation anderer Träger. Eine einzelne passende Periodendauer reicht bei gleicher Evidenz beider
Modelle für kein eindeutiges Urteil.

Für Bandhüllkurve e und zulässige Frequenz f berechnet der Prüfer das Betragsquadrat der komplexen Summe aus
zentrierten Hüllwerten mal exp(−2πi · f · t). Die Summe gültiger Bandwerte liefert den Rasterrang. Für den
Gewinner vergleicht der Pfad die Phasen der Bandprojektionen mit der gemeinsamen Phase. Die Gegenprobe aus
LH-FA-17.a läuft auf denselben Zeitgrenzen.

##### Kontrollfall 18

**Modulationsgrad bei Stille und konstanter Energie**

Bei positiver Summe der Hüllkurvenextrema bildet das Modul die Tiefe im linearen Amplitudenmaß.
Bei Maximum 0,8 und Minimum 0,2 FS beträgt der Grad 0,6. Bei konstanten 0,2 FS ist er null.
Sind beide Werte null, bleibt der Quotient unbestimmt. Die Auswertung protokolliert die Extrempositionen.
Ein kurzes periodisches Anschlagsmuster durchläuft vor der positiven Entscheidung die Gegenprüfung aus
„Tremolo und Schwebung“. Ein fehlender Nachweis eigenständiger Pegelmodulation lässt den Befund offen.

#### LH-FA-19.a — Delay erkennen

Die Analyse vergleicht zeitversetzte Kopien anhand normierter Kreuzkorrelation und wiederkehrender
Transienten. Konsistente Abstände und abfallende Kopiepegel stützen einen Delay-Kandidaten. Bei periodischem
Quellmaterial bleiben musikalische Wiederholung und Echo konkurrierende Erklärungen.

Der Referenzfall mit 120 ms Verzögerung bei 48 kHz hat eine Wiederholungsposition bei 5760 Frames. Das Modul
vergleicht den Versatz in Originalframes vor jeder Umrechnung. Ein einzelner isolierter Impuls ohne
Folgereignis stützt keine Delay-Behauptung.

##### Echofolge

Bei gleich weit entfernten isolierten Wiederholungen mit positiven RMS-Werten $A_j$ und Positionen $n_j$ gilt

```math
T=\mathrm{median}_j(n_{j+1}-n_j)/f_s,\quad g=\mathrm{median}_j(A_{j+1}/A_j).
```

Eine einzelne Wiederholung liefert einen Versatz. Für die Rückkopplung sind zwei Wiederholungen erforderlich.

##### Vorhersage weiterer Kopien

Ab Einsatz n₀ liegt Kopie j bei n₀ + j · T · fₛ. Ihr erwarteter Betrag ist A₀ · gʲ. Jede Vorhersage verwendet
den ursprünglichen Einsatz und eine einmalige Rundung. Das Prüfprofil vergleicht normalisierte Wellenformen
nach Ausrichtung. Bei g = 0 fehlt eine messbare Folge. Ein abgeschnittenes Ende liefert keine Negativprobe
für spätere Kopien.

Bei mehr als zwei Kopien verwendet der Prüfer für die Pegelreihe zusätzlich die Ausgleichsgerade aus
LH-FA-112.a mit Wiederholungsnummer als Abszisse und Pegel in dB als Ordinate. Zur Steigung m gehört der
Betragsfaktor 10 hoch (m / 20). Die Polarität erhält er aus dem Vorzeichen der Kreuzkorrelation nach
Laufzeitausgleich.

##### Kontrollfall 19

**Wiederholungsfolge und Konkurrenzhypothese**

Die Verzögerungsprobe bindet einen isolierten Einsatz bei Frame 0 und zwei zeitversetzte Kopien bei 5760
und 11 520. Bei 48 kHz liegen die Abstände jeweils bei 120 ms. Bei den beobachteten Amplituden 1, 0,5 und
0,25 hat die zweite Kopie relativ zur ersten den Faktor 0,5 und damit rund −6,0206 dB.
Der Vergleich führt den Kanal und den beobachteten Versatz jeder Kopie mit.
Bei einer periodischen Quelle, die den gleichen Verlauf ohne Effekt erklärt, liefert das Zeitraster allein
keine sichere Echoentscheidung. Eine ungültige Suchgrenze scheitert gemäß LH-FA-92.a.

#### LH-FA-20.a — Reverb erkennen

Nach isolierten Energieabfällen verfolgt der Detektor die Abklingkurve je Band bis zur Rauschgrenze. Mehrere
konsistente diffuse Ausläufe stützen Nachhall. Diskrete Wiederholungen und die Eigenhüllkurve der Quelle
fließen in die Gegenbewertung ein. Ein abgeschnittener Auslauf begrenzt die Aussage.

##### Abklingnachweis

Der Detektor bildet je isoliertem Ausklang aus der Steigung $m_b$ gemäß LH-FA-112.a eine Bandprognose

```math
P_b(t+T)/P_b(t)=10^{m_bT/10}.
```

Das Prüfprofil vergleicht den Median gültiger Abklingzeiten über Ereignisse. Fehlende Intervalle bleiben
offen.

##### Auswahl der Ausklänge

Der Prüfer endet mit dem letzten gültigen Punkt vor dem nächsten Einsatz oder dem Rauschboden. Für jede
verwertbare Bandgerade mit Steigung m in dB/s gilt T₆₀ = −60 / m. Bei −120 dB/s ergeben sich 0,5 s. Diskrete
Wiederholungen durchlaufen zusätzlich LH-FA-19.a. Die Bewertung trennt periodische Spitzen von einem diffusen
Abfall.

Mit erkannten Wiederholungspositionen aus LH-FA-19.a prüft die Gegenprobe die Bandgerade sowohl auf dem
ursprünglichen als auch auf dem um diese diskreten Kopien verminderten Verlauf. Bei vollständigem
Verschwinden der verwertbaren Energie trägt dieser Ausklang keine zusätzliche diffuse Evidenz.

##### Kontrollfall 20

**Abklinggerade und Gültigkeit**

Eine freie Abklingstrecke erreicht −5 dB bei 0,1 s und −35 dB bei 0,7 s relativ zum vorgegebenen Bezug.
Die Sekantensteigung beträgt −50 dB/s. Bei linearem Verlauf entspricht das einer auf 60 dB hochgerechneten
Dauer von 1,2 s. Die Diagnose nennt je Band den tatsächlich gemessenen Abschnitt von 30 dB. Status und
unabhängige Kontrolle der Abklingkurve folgen aus LH-FA-112.a.
Bei vorzeitigem Schnitt oder konkurrierender Quellhüllkurve bleibt der nicht belegte Anteil unbestimmt.
Ein einzelner verspäteter Peak zählt zunächst als Echoalternative.

#### LH-FA-21.a — Distortion erkennen

Der Detektor verknüpft zusätzliche Harmonische und Intermodulationsprodukte mit Änderungen des
Eingangspegels. Ein Vergleich mit einem linearen Quellprofil begrenzt Fehlalarme bei obertonreichen Tönen.
Ohne identifizierbaren Zusammenhang zwischen Pegel und Verzerrung bleibt die Zuordnung unsicher.

##### Zusatzprodukte

Für die Menge $D$ der isolierten Produktbins und die getrennten Trägerbins $C$ berechnet der Paarversuch

```math
q=\sqrt{\sum_{k\in D}|Y_k|^2/\sum_{k\in C}|Y_k|^2}.
```

Bereits im Eingang belegte Produkte scheiden aus der Zusatzprobe aus. Ohne Trägerleistung fehlt der Bezug.

##### Pegelabhängigkeit

Im Paarversuch normiert der Prüfer jedes Ausgangsprodukt auf seine Träger nach LH-FA-147.a. Er vergleicht
zwei bekannte Eingangspegel bei gleicher Frequenzmaske. Verdopplung von Träger und Produkt hält das
Verhältnis konstant. Vervierfachung des Produkts bei doppeltem Träger erhöht es um 20 · log₁₀(2) ≈ 6,02 dB.
Überlappende Pflichtlinien bleiben unbestimmt.

##### Kontrollfall 21

**Pegelabhängige Obertonprobe**

In zwei ausgerichteten Kontrollabschnitten liegen die Grundpegel bei 0,1 und 0,2 FS und der dritte
Teilton bei 0,001 und 0,008 FS. Sein amplitudenbezogenes Verhältnis steigt von 1 % auf 4 %.
Ein linear mitwachsender Vergleichsanteil von 0,001 und 0,002 FS liefert jeweils 1 %.
Die Gegenrechnung prüft zusätzlich die vorher gebundenen Mischprodukte gemäß LH-FA-147.a.
Bei unbekanntem Ursprung und gleichwertiger Quellenhypothese sperrt SPEC-045 die gesicherte Zuordnung.
Ohne messbaren Grundpegel fehlt der Quotient.

#### LH-FA-22.a — Kombinierte Effekterkennung

Jeder aktivierte Detektor liefert ein eigenes Urteil für dasselbe Intervall. Fehlende oder unbestimmte
Pflichturteile setzen den globalen Dry-Status auf unbestimmt. Sonst schließt ein positiver Befund Dry aus. Dry
setzt mindestens einen anwendbaren Detektor und explizit negative Urteile aller anwendbaren aktivierten
Detektoren voraus. Kombinierte Referenzen werden je Effekt nach LH-QA-08 gezählt.

Die Entscheidungstabelle zählt je Kanalmodus und Effekt bestätigte Positive und bestätigte Negative gegen
alle jeweiligen Sollfälle. Unsicherheit und technische Fehler bleiben im Nenner. Bei einem kombinierten
Beispiel mit Chorus und Delay sind beide Ziellabel positiv. Alle übrigen abwesenden Familien sind negativ.

##### Kombinationsurteil

Für bestätigte Effekte $P$, ausgeschlossene Effekte $N$ und das angeforderte Inventar $A$ gilt

```math
U=A\setminus(P\cup N).
```

Der Bericht führt $U$ als offen. Bei Überschneidung von $P$ und $N$ scheitert die Konsistenzprüfung.

##### Konkurrenzprobe

Die Gegenrechnung rendert die volle Kette und danach je eine Variante mit einer überbrückten Stufe. Die
Differenz aus Fehler der Variante und Fehler der Vollkette misst die zusätzliche Evidenz. Bei 0,08 und 0,03
beträgt sie 0,05. Das Ergebnis annotiert den Einzelbefund. Eine nicht unterscheidbare Reihenfolge bleibt
gesondert offen.

##### Kontrollfall 22

**Gleichzeitige und unvollständige Detektorurteile**

Die Eingabe enthält drei beauftragte Detektoren mit gemeinsamem Abschnitt. Ein gesicherter Delay-Befund
bleibt sichtbar, wenn der zweite Detektor zwei Alternativen liefert und der dritte ausfällt.
Die Ergebnisbildung behält je Detektor die letzte gültige Revision und bildet den Gesamtbefund für den
tatsächlich aktivierten Satz. Ein gesicherter Effekt widerspricht der fachlichen Aussage „trocken“.
Ein unvollständiger Prüfsatz erhält zusätzlich seinen eigenen technischen Status.
Bei ausschließlich negativen gesicherten Einzelurteilen und vollständiger Abdeckung gilt der Dry-Fall.
Eine leere Modulliste liefert keinen positiven Trockenheitsnachweis.

#### LH-FA-23.a — Erweiterte Chorus-Parameter und Stereobreite

Die Anpassung vergleicht lineare Mischungen mit Wet-Koeffizient w und Dry-Koeffizient 1−w. Unterscheidbare
Verzögerungsspuren zählen einmal je Kopie, oberhalb von vier als Sammelklasse.

```math
M=\frac{L+R}{2}, \qquad S=\frac{L-R}{2}, \qquad
B=\frac{\mathrm{RMS}(S)}{\mathrm{RMS}(M)}
```

Die Stereobreite $B$ vergleicht den Seitenanteil $S$ mit der Mitte $M$ der Kanäle $L$ und $R$.
Bei verschwindendem Mid bleibt sie unbestimmt, bei Mono entfällt sie. Die gemeinsame Trefferquote folgt LH-QA-09.

Für die Anpassung gilt w im Zielbereich 0,1 bis 0,5. Bei $w=0{,}25$ erhält die trockene Spur den Faktor 0,75.
Bei Stereo mit $L=R$ und positiver Energie ist die Breite exakt null. Unzureichende Trennbarkeit lässt die
Anzahl offen.

##### Stereomodulation

Für gleichfrequente Verzögerungsspuren mit Tiefen $D_L,D_R$ und Phasendifferenz $p$ gilt für die
Differenztiefe

```math
D_\Delta=\sqrt{D_L^2+D_R^2-2D_LD_R\cos p}.
```

Gleichphasige gleiche Tiefen löschen sich in der Differenz aus. Gegenphase ergibt ihre Summe.

##### Mischanteil

Für trockenen Vektor x und vollständig nassen Vektor v setzt der Prüfer d = v − x. Die kleinste quadratische
Abweichung zum Messwert y liefert w = begrenze(Skalarprodukt(y − x, d) / Energie(d), 0, 1). Bei Energie null
sind alle Mischwerte gleichwertig. Beide Kanäle gehen vor der Division in die gemeinsamen Summen ein.

Das beschränkte Profil projiziert den unbeschränkten Mischwert auf das vereinbarte Intervall. Bei
Beobachtung 0,9, trockenem Wert null und nassem Wert eins ergibt sich zunächst 0,9. Für die Suche von 0,1
bis 0,5 liegt das Minimum bei 0,5 und der Rest bei 0,4. Der Bericht hält die Grenzbindung fest.

##### Kontrollfall 23

**Wet-Anteil und nicht trennbare Kopien**

Bei ausgerichteter trockener Referenz $d$, bekannter Wet-Spur $u$ und Beobachtung $x$ löst das Prüfprofil
die lineare Mischung durch Projektion und prüft danach den zugelassenen Bereich.

```math
w=\frac{\langle x-d,u-d\rangle}{\langle u-d,u-d\rangle}.
```

Bei $d=(1,0)$, $u=(0,1)$ und $x=(0{,}75,0{,}25)$ beträgt das Ergebnis 0,25.
Für zwei identische Komponenten verschwindet der Nenner. Dann fehlen identifizierbare Mischkoeffizienten.
Der Blindlauf protokolliert diese Probe getrennt von der Auswertung mit bekanntem Paar.
Bei vollständig gegenphasigem Stereo fehlt auch der gültige Mid-Bezug.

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

##### Bildkoordinaten

Im Ausschnitt von Frame $a$ bis exklusiv $b$ mit $W$ Spalten erhält ein sichtbarer Frame $n$ den Index

```math
j=\lfloor W(n-a)/(b-a)\rfloor.
```

Jede Spalte führt Minimum und Maximum der zugeordneten Werte. Leere Spalten bleiben als Lücken sichtbar.

##### Rückabbildung der Ansicht

Spalte j enthält die ganzzahligen Frames ab a + aufgerundet(j · (b − a) / W) bis exklusiv a + aufgerundet((j
+ 1) · (b − a) / W). Bei fünf Frames und zwei Spalten entfallen drei auf die erste und zwei auf die zweite.
Eine Auswahl nutzt diese Grenzen auch beim Export. W und die Ausschnittlänge müssen positiv sein.

##### Kontrollfall 24

**Pixelintervall und sichtbarer Zustand**

Eine Darstellung der Framelänge $L>0$ und nutzbaren Breite $W>0$ bildet eine Position $n$ auf $Wn/L$ ab.
Für 96 000 Frames und 800 Pixel liegen die Grenzen [24000,48000) bei 200 und 400 Pixeln.
Der Renderer schneidet die Anzeige am sichtbaren Ausschnitt ab. Der Export bewahrt die unveränderten
Quellpositionen. Ein nicht bestimmbarer Messwert hinterlässt in der Kurve eine markierte Unterbrechung.
Bei leerem Auftrag bleiben Achsen und Abschlussstatus lesbar. Ein ungültiger Simulationswert stoppt die
Vorschau vor der ersten Neuberechnung und lässt den letzten gültigen Befund bestehen.

#### LH-FA-25.a — Refrain-Erkennung

Die Dateianalyse vergleicht zeitlich entfernte Folgen von Harmonie- und Klangmerkmalen. Zusammenhängende
diagonale Bereiche der Selbstähnlichkeitsmatrix bilden Wiederholungsgruppen. Wiederkehr, Dauer und Kontrast
zum Umfeld bestimmen den Kandidatenrang. Leere Eingabe liefert keine Abschnitte. Die Bewertung verwendet die
Mittelpunktlabels aus LH-QA-09.

##### Wiederholungsbild

Für gültige normierte Merkmalsvektoren $v_i$ berechnet die Suche die mittlere Ähnlichkeit einer Diagonale

```math
s(i,j,L)=\frac1L\sum_{k=0}^{L-1}v_{i+k}^\top v_{j+k}.
```

Nur vollständig belegte Folgen mit positivem $L$ und zugelassenem Abstand zählen. Stille liefert keine
Evidenz.

##### Gruppierung

Der Prüfer verbindet benachbarte Treffer einer Diagonalen bis zur ersten nicht belegten Position. Er entfernt
Selbsttreffer und spiegelgleiche Paare über die Bedingung i < j. Für jedes Intervall zählt er verschiedene
Wiederholungspositionen einmal und misst den Kontrast als mittlere Innenähnlichkeit minus mittlere
Ähnlichkeit zum Umfeld. Ohne gültiges Umfeld fehlt der Kontrastterm.

Für Startpaar i,j und Länge L bestimmt der unabhängige Prüfer die Diagonalsumme aus Präfixwerten. Zu Beginn
gilt Q(0) = 0, danach Q(k + 1) = Q(k) + Ähnlichkeit(i + k, j + k). Der Abschnittsmittelwert von r bis
exklusiv s beträgt (Q(s) − Q(r)) / (s − r). Das Verfahren verwirft unterbrochene Pflichtfolgen vor dem
Längenvergleich.

Zur unabhängigen Kontrolle des Wiederholungsrangs summiert der Prüfer die inneren Zeit-Frequenz-Paare auf
der Diagonalen des Wiederholungsbilds nach LH-FA-128.a mit demselben normierten Merkmalsprofil. Die
Gruppenwertung behandelt mehrere Nachbarfenster derselben Wiederholung als ein Vorkommen.

##### Kontrollfall 25

**Wiederholungsgruppen und Mittelpunktvergleich**

Das Vergleichsprofil verwendet je Sekunde einen normierten Merkmalsvektor. Der Vergleich zweier gültiger
Vektoren bildet deren Skalarprodukt. Zwei identische Einheitsvektoren liefern eins, orthogonale null.
Für ein Kontrollraster mit drei wiederholten Fenstern ab Position 2 und 12 besitzt die Ähnlichkeitsmatrix
eine Diagonale aus den Paaren (2,12), (3,13) und (4,14). Der Renderer meldet [2,5) und [12,15) als
Wiederholungsbereiche in Sekunden. Das Refrainlabel benötigt zusätzliche rollenspezifische Evidenz.
Gleich plausible instrumentale Wiederholungen bleiben unbestimmt. Ein Nullvektor liefert keine Ähnlichkeit.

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

##### WAV-Container

Der Leser geht die Abschnitte von RIFF/WAVE der Reihe nach durch und verlangt genau einen fmt- und danach genau einen
data-Abschnitt. Andere Abschnitte überspringt er an jeder Stelle. Eine Datei mit mehr als 1024 Abschnitten lehnt er
ab. Alle Zahlen sind Little Endian, auf einen Abschnitt ungerader Länge folgt ein Füllbyte.

| Merkmal | Angenommen | Abgelehnt mit SPEC-012 |
| ------- | ---------- | ---------------------- |
| Format | Code 1 mit 16, 24 oder 32 Bit, Code 3 mit 32 Bit, Extensible mit einem dieser beiden Formate | Jedes andere Format unter Angabe von Code und Bitzahl, fmt-Abschnitt mit fehlenden Feldern |
| Gültige Bits bei Extensible | 16, 24 oder 32 Bit, höchstens so viele wie gespeichert, bei Float32 genau 32 | Jede andere Zahl |
| Kanäle und Rate | Mono und Stereo ab 8 kHz, mehr Kanäle nach geliefertem Mehrkanalprofil | Kein Kanal, Rate unter 8 kHz, nicht geliefertes Mehrkanalprofil mit Kanalzahl |
| Framegröße und Datenrate | Passend zu Kanälen, Bitzahl und Rate | Widerspruch |
| Datenlänge | Ganze Frames innerhalb von Container und Datei | Angefangener Frame mit Zahl der ganzen Frames und der verwaisten Bytes, Daten über Container oder Dateiende hinaus |
| Größe des Containers | Höchstens bis zum Dateiende. Ein einzelnes fehlendes Füllbyte am Dateiende ist zulässig | Container reicht über das Dateiende hinaus oder endet vor dem fmt-Abschnitt |
| Andere Abschnitte | Kennung aus vier druckbaren ASCII-Zeichen, Inhalt innerhalb des Containers | Andere Kennung, etwa aus Nullbytes, angefangener Abschnitt oder Inhalt über den Container hinaus |
| Bytes nach dem Container | Anhang, der mit `ID3`, `TAG` oder `APETAGEX` beginnt | Alles andere, weil eine nicht abgeschlossene Aufnahme sonst verkürzt oder leer erscheint |

**Unbekannte Länge.** Beim Schreiben des Kopfes kennt ein Programm die Größen noch nicht. In einer Pipe oder nach einem
Abbruch bleibt der Platzhalter 0xFFFFFFFF stehen. Nennen ihn Container und data-Abschnitt beide, reicht der
data-Abschnitt bis zum Dateiende. Dann ist ein vorzeitiges Ende der Aufnahme nur an einem angefangenen Frame
erkennbar. Endet eine solche Datei mit einem Anhang nach ID3 oder APE, steht das Ende der Samples nicht fest, und der
Leser lehnt sie mit SPEC-012 ab. Erkannt wird `TAG` 128 Bytes, `APETAGEX` 32 Bytes und `3DI` 10 Bytes vor dem
Dateiende. Andere angehängte Bytes sind von Samples nicht zu unterscheiden. Mit dem Platzhalter nur im Container reicht
dieser bis zum Dateiende, nur im data-Abschnitt ist er ein Widerspruch.

Diese Prüfungen laufen vor dem ersten Sample, nach SPEC-064 erst Format, Rate und Kanäle, dann die Größen.
Speicher richtet sich nicht nach Größenangaben der Datei. Sind bei Extensible weniger Bits gültig als gespeichert,
stehen sie linksbündig, die Skalierung folgt der gespeicherten Breite.
Dateien über 4 GiB und mehr als acht Kanäle oder 192 kHz überschreiten die Grenzen aus SPEC-026 und enden mit SPEC-011.

Ein Kanal gilt als Mono. Bei zwei Kanälen ist der erste links und der zweite rechts. Nennt die Kanalmaske bei
Extensible Positionen ohne vorn links und vorn rechts, tragen beide Kanäle nur ihre Nummer.

Ein Formatfehler nennt Container und Byteposition. Ein nicht endlicher Wert nennt Kanal und Frame. Wird die Datei
während des Lesens kürzer, liefert der Leser die noch vollständig gelesenen Frames und danach den Fehler.

##### Dekodierbilanz

Für dekodierte Blockgrößen $N_i$ und deklarierte Randbeschnitte $a,b$ ergibt sich die Nutzlänge

```math
N=\sum_i N_i-a-b.
```

Der Adapter zieht bereits vom Decoder entfernte Ränder nur einmal ab. Negative Nutzlänge ist ein
Formatfehler.

##### PCM-Lesereferenz

Für ein vorzeichenbehaftetes Little-Endian-Wort bildet der Leser aus den Bytes bⱼ die Summe bⱼ · 256ʲ ab j =
0. Ab dem gesetzten Vorzeichenbit zieht er 2 hoch Bitbreite ab. FF FF FF ergibt 16 777 215 − 16 777 216 = −1.
Erst danach greift die Skalierung aus LH-FA-27.a. Gepackte Formate durchlaufen zuerst ihren Decoder.

Ein Codec mit verifiziertem Vorlauf 576 und Nachlauf 144 bei 48000 dekodierten Frames vor Beschnitt liefert
47280 Nutzframes. Der externe Zeitursprung liegt beim ersten Nutzframe. Bei fehlender belastbarer
Beschnittangabe dokumentiert die Gegenprobe den tatsächlich gebundenen Decoderbezug.

##### Kontrollfall 26

**Containerlänge und dekodierte Dauer**

Der Prüfer bindet Rate, Kanäle, Framezahl und Codecbesonderheiten getrennt. Bei 44 100 gültigen Frames
einer Stereodatei mit 44,1 kHz ergibt sich eine Sekunde Dauer und 88 200 skalare Werte.
Ein Decoder, der die Anzahl beider Kanäle als Framezahl weiterreicht, verdoppelt fälschlich die Dauer.
Die Probe mit deklarierter Endauffüllung verwendet den Korrekturstatus aus SPEC-060.
Die Planung meldet einen bekannten Container mit nicht unterstützter Codierung einschließlich des
gefundenen Codecprofils. Eine unvollständige RAW-Beschreibung hält den Auftrag vor Sample null an.

#### LH-FA-27.a — Einheitlicher Audio-Datenvertrag

##### PCM-Skalierung und Codegrenzen

```math
x = \frac{q}{2^{B-1}}
```

```math
-2^{B-1} \le q \le 2^{B-1}-1
```

```math
-1 \le x \le 1-2^{1-B}
```

Der Decoder normiert den vorzeichenbehafteten Integercode $q$ mit $B$ Bit zur Amplitude $x$ in FS.
Vor der Rundung auf Float32 bewahrt der Decoder für unveränderten Integerexport die signierten
Originalwerte mit Bittiefe, Kanal und absolutem Frameindex. Die Analyse erhält eine separate Float32-Sicht.
Der Exportauftrag besitzt die Originaldaten bis zum Abschluss oder Abbruch, auch nach Rückgabe des
Analyseblocks. Bei Streaming reicht die Aufbewahrung bis zur bestätigten Übernahme durch den Export.
Endliche Float32-Werte bleiben beim Einlesen einschließlich Spitzen außerhalb von [−1, +1] erhalten.
Der Eingang weist nicht endliche Werte vor der Übergabe an ein Modul zurück. Kanalgetrennte Puffer teilen
sich eine Frameposition. Ein Downmix ist eine explizite Operation mit ausgewiesener Kanalmatrix.

##### Zeitstempel und Eingabeposition

```math
t(i) = t_0 + \frac{i}{f}
```

```math
p(j) = (j-d)\frac{f}{g}
```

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

##### Positionsprobe

Bei verschachteltem Stereo liegen die Werte des Frames 3 an den skalaren Positionen 6 und 7 ab null. Für eine
planare Sicht mit Ebenenabstand 8 sind es 3 und 11. Die Rücklesung vergleicht jedes Paar nach Kanal und
Frame. Kapazität hinter dem gültigen Ende bleibt aus Dauer, Pegel und Prüfsumme ausgeschlossen.

##### Kontrollfall 27

**Kanalkontrolle bei Integerimport**

Bei Stereo und 16 Bit ergeben die vier interleavten Eingangscodes (−32768, 0, 16384, −16384) genau zwei Frames.
Die linke Spur enthält −1 und 0,5 FS. Die rechte enthält 0 und −0,5 FS.
Das Prüflabor wiederholt die Übergabe mit einer Bytegrenze nach dem dritten Byte.
Der Decoder übernimmt erst nach Empfang des vierten Bytes den ersten vollständigen Frame.
Ein zusätzlicher Kanal mit abweichender Framezahl sperrt die Übergabe vor der gemeinsamen Zeitberechnung.
Die Kontrollreihe enthält die Raten 8 und 192 kHz sowie einen gesonderten Ablehnungsfall oberhalb des Profils.

#### LH-FA-28.a — Streaming-Ein- und -Ausgabe

Vor dem ersten PCM-Frame bindet stdin die konfigurierten RAW-Metadaten. Teilreads werden bis zum
vollständigen Frame zusammengeführt. EOF mit unvollständigem Frame meldet einen Fehler. Bei Lieferung der
Netzwerkadapter übertragen HTTP(S) Dateien und JSONL, WebSocket überträgt Metadaten vor den PCM-Blöcken.
Externe Verbindungen verwenden TLS und Authentisierung, externe WebSockets WSS. Ein Verbindungsfehler erhält
bereits abgeschlossene Ereignisse.

Für externe Verbindungen setzt die Freigabe den ausdrücklich gewählten Transport und Zugang voraus. Ein
Loopback-Profil darf TLS auslassen. Freigabe, Listenerzustand und Transportfehler sind getrennte
Diagnosefelder. Ein Formatwechsel behält die frühere Abschnittskennung für bereits ausgegebene Ergebnisse.

##### Teilzugriffe

Bei Framebreite $F$, bisherigem Rest $r$ und neu gelesenen $B$ Bytes gilt

```math
k=\lfloor(r+B)/F\rfloor,\quad r'=r+B-kF.
```

Nur $k$ vollständige Frames gelangen zur Verarbeitung. Bei kurzem Schreiben verbleibt der unbestätigte
Suffix.

##### Fortschritt am Ausgang

Für 12 Nutzbytes und bestätigte Schreibmengen 5, 3 und 4 verschiebt der Adapter den Startoffset auf 5, 8 und
12. Erst dort ist der Block bestätigt. Bei vorübergehender Blockade wartet er auf Bereitschaft unter dem
Auftragslimit. Ein endgültiger Abbruch protokolliert den bestätigten Präfix und verhindert eine zweite
Ausgabe desselben Präfixes.

##### Kontrollfall 28

**Teilread und Verbindungsende**

Bei Stereo-PCM mit 24 Bit bildet ein Frame sechs Bytes. Drei Leseoperationen mit 5, 2 und 5 Bytes
liefern jeweils 0, 1 und 1 vollständige Frames. Die Restpuffer enthalten nach den Aufrufen 5, 1 und 0 Bytes.
Ein reguläres Ende unmittelbar nach dem zweiten Aufruf lässt ein verwaistes Byte und führt zu SPEC-012.
Eine unterbrochene Verbindung nach bereits bestätigter Messung folgt SPEC-046.
Die lokale Gegenprobe verwendet dieselbe Nutzfolge an stdin und an einem freigegebenen Netzwerkadapter,
sofern das Lieferprofil ihn enthält. Abschnittskennung und Framegrenzen bleiben erhalten.

#### LH-FA-29.a — Analyse- und Berichtsformate

Die Rückleseprüfung aus SPEC-060 vergleicht die Formate über die fachlichen Schlüssel.

Die Serializer übernehmen denselben Ereignisschlüssel und dieselbe Schemaversion. JSONL beendet jeden
vollständigen Datensatz mit einem Zeilenumbruch. CSV maskiert Anführungszeichen durch Verdopplung und
umschließt Felder mit Komma, Zeilenumbruch oder Anführungszeichen. Ein Reimport verbindet Werte über
Schlüssel und Revision. Unbekannte inkompatible Versionen werden vor Auswertung abgewiesen.

Der verlustfreie Vergleich liest UTF-8-Daten anhand der Kennungen aus SPEC-003 und SPEC-027 zurück. Das
Prüfsignal enthält auch eine fehlende Größe, einen Messwert null und eine Hypothese mit zwei Alternativen.
Ein unbekanntes Pflichtfeld einer inkompatiblen Hauptversion stoppt den Import.

##### Rücklesevergleich

Für die Schlüsselmengen vor und nach Export berechnet der Prüfer die symmetrische Differenz

```math
D=(A\setminus B)\cup(B\setminus A).
```

Jeder Eintrag in $D$ ist ein Befund. Gemeinsame Schlüssel durchlaufen den Feldvergleich nach SPEC-060.

##### Feldvergleich

Vor der Mengenbildung prüft der Leser die Eindeutigkeit aller Schlüssel. Zwei gleiche Schlüssel in drei
Datensätzen bleiben ein Fehler, auch wenn die Mengen beider Dateien gleich sind. Er dekodiert die Formate in
die Typen aus SPEC-003 und vergleicht Zeitachsen, Kanal, Revision und Gültigkeit vor den Zahlen gemäß
SPEC-060.

Die textuelle CSV-Kontrolle liest zuerst die Spaltenfolge des Schemas. Sie öffnet das Zitat am Feldanfang,
behandelt zwei aufeinanderfolgende Anführungszeichen innerhalb des Zitats als ein Zeichen und beendet den
Datensatz erst am Zeilenende außerhalb eines Zitats. Dadurch bleibt die Feldzahl auch bei eingebetteten
Trennzeichen prüfbar.

Für JSONL ersetzt der Serializer einen Zeilenumbruch im Feld durch die zugehörige Escape-Sequenz. Erst das
physische Zeilenende schließt den Datensatz ab. Ein leeres Ereignisintervall behält seinen Auftragsstatus
unabhängig von der Zahl der fachlichen Zeilen.

##### Kontrollfall 29

**Rücklesen einer fehlenden und einer gemessenen Größe**

Im Kontrollfall mit einem stummen Kanal liest die Auswertung die beiden Pfade „rms“ und „rms_dbfs“ wieder ein.
Der erste enthält den numerischen Wert null mit Status gültig. Der zweite enthält das fehlende Zahlenfeld
und den Grund Stille. CSV bindet beide Zeilen an dieselbe Ereigniskennung und Revision aus SPEC-027.
Beim Entfernen der Ereigniszeile erkennt der unabhängige Parser zwei verwaiste Werte.
Ein eingebettetes Komma im Begründungstext ändert die Zahl der fachlichen Spalten nicht.
Eine unbekannte Hauptversion stoppt den Vergleich vor der fachlichen Interpretation.

#### LH-FA-30.a — MIDI-Referenzeingabe und Testsignale

Ein Referenzprofil beschreibt synthetische Quellen durch Frequenz, Phase, Pegel, Dauer, Seed und
Effektparameter. Der Generator speichert Sollereignisse unabhängig von der Detektorausgabe. Beim optionalen
Referenzimport liefert eine leere gültige Ereignisspur eine leere Sollmenge. Fehlerhafte Zeitangaben beenden
den Import vor der optionalen Klangerzeugung.

##### Referenzzeit

Für einen einzelnen Prüfoszillator mit Frequenz $f$, Startphase $p$ und Amplitude $A$ gilt ab Startframe $a$

```math
x[n]=A\sin(p+2\pi f(n-a)/f_s).
```

Der Referenzrechner verwendet absolute Frameabstände. Die Blockgrenze setzt die Phase fort.

##### Unabhängige Sollspur

Für ein Intervall [a,b) erzeugt der Sollrechner b − a gültige Werte. Bei Startphase null und vier Frames pro
Periode lauten die ersten vier normierten Werte 0, 1, 0, −1. Die Zeitmarke des ersten Maximums ist a + 1. Ein
zusätzliches Ereignis am Frame b zählt ausschließlich im Folgeintervall.

##### Kontrollfall 30

**Unabhängiger Ereignisgenerator**

Bei 48 kHz und einem vereinbarten Auslösezeitpunkt von 125 ms liegt die Sollposition bei Frame 6000.
Eine Dauer von 62,5 ms belegt 3000 Frames und endet exklusiv bei 9000. Die Vergleichsgruppe liest diese
Positionen direkt aus der Ereignisbeschreibung. Ein Analyseverfahren darf die Sollachse nicht nachträglich
an seine eigenen erkannten Maxima anpassen. Eine gültige Referenzspur nur mit Tempo- und Endereignis
liefert eine leere Notenmenge. Eine ungültige Zeitfolge ergibt eine Eingabediagnose vor der ersten Synthese.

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

Im Integerprofil ist der kleinste Wert −1, der größte $1-2^{1-B}$. Über die Darstellbarkeit entscheidet der
gerundete Code. Der Vergleich ohne Dither erlaubt bei nicht übersteuerten Werten höchstens eine
Quantisierungsstufe. Bei einem stummen Export mit null Frames bleiben Header und Metadaten lesbar.

##### Nutzdatenlänge

Für unkomprimiertes PCM mit $N$ Frames, $C$ Kanälen und $w$ Speicherbytes je Wert gilt

```math
B=NCw,\qquad B_{pad}=B\bmod 2.
```

Bei WAV zählt das Ausrichtungsbyte außerhalb der Datenlänge. RAW endet direkt nach dem Nutzbereich.

##### Rückleselänge

Nach dem Schließen öffnet der Prüfer das Ziel neu und dekodiert bis EOF. Bei bekannter Nutzlänge N vergleicht
er je Kanal die Position N − 1 und verlangt anschließend das reguläre Ende. Für N = 0 prüft er direkt den
Abschluss. Eine aus Containergröße und Header abgeleitete Länge ersetzt bei Kompression die Dekodierprobe
nicht.

##### Kontrollfall 31

**Codevergleich bei oberem Anschlag**

Im 16-Bit-Integerprofil liegt der größte positive Code bei 32767. Der zugehörige lineare Wert beträgt
$32767/32768$ FS. Positive Vollaussteuerung eins skaliert auf 32768 und benötigt die gemeldete Begrenzung.
Der Wert −1 liefert direkt −32768. Ohne Dither durchläuft das Paar der beiden darstellbaren Endcodes
die Rückleseprüfung gemäß SPEC-060. Ein identischer Auftrag im Float32-Profil übernimmt die Originaldaten
nach LH-FA-27.a. Eine fehlerhafte Ausgabe nach dem letzten Nutzframe verhindert den Erfolgsabschluss.

### Synthese und Residualanalyse

#### LH-FA-32.a — Modulare Audiosynthese

Ein Renderprofil setzt die Phase jeder Sinuskomponente am Start und integriert danach die Momentanfrequenz
je Frame. Pegelkurven multiplizieren die Stimmen vor der Summe. Transienten starten an absoluten
Framepositionen. Rauschquellen haben eigene Zufallszustände je Stimme. Null Länge erzeugt null Frames,
Nullpegel bei positiver Länge exakt die bestellte Zahl stiller Frames. Ungültige Einheiten stoppen die
Planung.

##### Phase bei konstanter Frequenz

```math
\varphi[n]=\left(\varphi_0+2\pi\frac{fn}{f_s}\right)\bmod 2\pi
```

$\varphi_0$ ist die Startphase in Radiant, $f$ die Frequenz und $f_s$ die Samplefrequenz in Hz. Das
Kontrollprofil trennt Frequenz-, Pegel- und zirkulären Phasenfehler je Kanal. Die Blockprobe übernimmt den
Generatorzustand auch bei Restblöcken und prüft die maximale Sampledifferenz nach LH-QA-14.

Die Startphase folgt dem Profil. Die Interpolation von Harmonischen folgt dem
Phasenzuwachs der Grundkomponente, multipliziert mit der jeweiligen Teiltonordnung. Für additive Summen
wird die Kanalposition je Komponente vor dem Mischen festgelegt.

##### Summenreferenz

Je Kanal beginnt die Summe bei null. Der Prüfer sortiert aktive Komponenten nach Kennung, berechnet ihre
Werte jeweils in eigener Lokalzeit und addiert erst nach Anwendung von Hüllkurve und Kanalgewicht. Beiträge
0,7 und −0,2 mit Gewichten 0,5 und 1 liefern 0,15. Die Gegenrechnung greift vor der Ausgabequantisierung.

Für die kleine Zufallsreferenz bindet das Manifest je Instanz einen Startzustand und den Zufallsschritt aus
dem jeweiligen Quellprofil. Die additive Gegenprobe liest die absoluten Phasen aus LH-FA-34.a. Bei einem
isolierten Transienten mit Abklingzeit τ und Startwert A gilt im abfallenden Exponentialprofil A · exp(−i /
(τ · fₛ)) ab lokalem Index i = 0. Die letzte gültige Stützstelle liegt bei Länge minus eins.

##### Kontrollfall 32

**Phase am Start eines Teilblocks**

Der analytische Referenzzweig mit einem Sinus, 48 kHz, 1000 Hz und Anfangsphase null hat nach zwölf
Frameabständen eine Viertelperiode erreicht. Bei Amplitude 0,5 ist der Wert an Frame 12 genau 0,5 FS.
Eine unabhängige Teilung vor diesem Frame liefert denselben ersten Wert des Folgeblocks.
Bei Pegel null und 13 Zielpositionen entstehen 13 gültige Nullsamples. Bei null Zielpositionen bleibt
der Block leer. Ein nicht endlicher Parameter scheitert vor der ersten veröffentlichten Probe.

#### LH-FA-33.a — Parametrische Signalrekonstruktion

Der Modellierer verbindet harmonische Spuren, Hüllkurven und Transienten mit Quellkennung und halboffenem
Intervall. Pro deterministischem Anteil speichert er Anfangsphase, Frequenz- und Amplitudenstützstellen.
Stochastische Anteile tragen Bandenergien, Hüllkurve und ggf. Seed. Unbekannte Realisierungen werden
statistisch gemäß LH-QA-15 bewertet. Die Restenergie bleibt je Kanal zugänglich.

##### Quadraturfit

Für vorgegebene Phasenverläufe bildet $B$ je Anteil eine Cosinus- und Sinusspalte. Das Referenzprofil löst
per QR

```math
c=\arg\min_v\|x-Bv\|_2^2,\quad A_i=\sqrt{c_{2i}^2+c_{2i+1}^2}.
```

Für Cosinus mit addierter Phase gilt atan2 des negierten Sinusanteils und des Cosinusanteils. Rangverlust
bleibt offen.

##### Lösung und Rückrechnung

Die Spalten für eine Phase null am Start zweier orthogonaler Quadraturen erhalten die Koeffizienten durch
getrennte Projektion. Bei den Fitwerten 0,3 und −0,4 ergibt sich Amplitude 0,5 mit Phase atan2(0,4; 0,3).
Eine Nullamplitude trägt keine bestimmbare Phase. Der Rückweg rekonstruiert beide Koeffizienten vor der
Freigabe.

Bei fehlender Orthogonalität verwendet der Rechner sämtliche Spalten gemeinsam. In der Zweispaltenprobe mit
Gram-Matrix ((2,1),(1,2)) und rechter Seite (3,3) lösen die Koeffizienten (1,1) beide Gleichungen. Getrennte
Projektion ergäbe jeweils 1,5 und verletzt die Gegenprobe.

##### Kontrollfall 33

**Spurzerlegung und Zeitbindung**

Das Prüfmodell enthält eine stabile Komponente mit Pegeln (0,25, 0,25, 0,25) und einen Transienten
(0, 0,5, 0). Gegen die Beobachtung (0,25, 0,875, 0,25) liefert die gemeinsame Schätzung
(0,25, 0,75, 0,25). Das verbleibende Residuum ist (0, 0,125, 0).
Die Kennung des Transienten verweist auf das mittlere Sample. Bei dessen Entfernung bleibt der letzte
Rest separat beobachtbar. Eine Eingabe mit negativer Dauer oder einer Frequenz in einer unbekannten
Einheit stoppt die Modellbildung gemäß SPEC-046.

Die Zustandsprobe rendert eine zweite Revision mit unveränderter Zeitachse. Der erste Befund bleibt
unter seiner alten Kennung reproduzierbar. Die neue Stützstelle verweist auf ihre Vorgängerrevision.

#### LH-FA-34.a — Phasenkohärente Signalrekonstruktion

Für eine zeitvariable Frequenz $f(t)$ in Hz gilt am Frame $n$ mit Rate $f_s$

```math
\varphi[n]=\varphi_0+2\pi\int_0^{n/f_s} f(t)\,\mathrm{d}t.
```

Der Folgeblock übernimmt den Endzustand einschließlich kanalweiser Laufzeit und Interpolationsphase. Vor
einer Subtraktion prüft der Renderer die gemeinsame Zeitbasis. Bei unbekanntem Versatz stoppt die
Subtraktion. Der Phasenvergleich erfolgt zirkulär ohne nachträgliche Ausrichtung gemäß LH-QA-14.

##### Phasenrest am Anker

Der Prüfer reduziert die Differenz aus Sollphase und integrierter Phase auf das Intervall von −π
einschließlich bis π exklusiv. Zwischen zwei fixierten Ankern verteilt der lineare Korrekturpfad den Rest
proportional zum Frameabstand vom ersten Anker. Bei 0,2 rad über 100 Frames sind es 0,002 rad zusätzlich je
Schritt. Ein Sprung auf demselben Frame verlangt eine explizite Resetregel.

Für einen linearen Frequenzanstieg von fₐ auf fᵦ über D Frames ist die Zahl durchlaufener Perioden im
Intervall gleich D · (fₐ + fᵦ) / (2 · fₛ). Eine kumulierte Phase bleibt bis zur Auswertung erhalten. Bei
einem Profil mit festem Sollverlauf sperrt die Prüfung eine zusätzliche freie Phasenkorrektur.

##### Kontrollfall 34

**Frequenzrampe und Kanalversatz**

Das Vergleichsmodell setzt die Frequenz über 480 Frames bei 48 kHz linear von 1000 auf 1200 Hz.
Das Integral der Rampe beträgt 11 Perioden. Die Phasenposition an der rechten Grenze stimmt modulo einer
Periode mit der Anfangsphase überein. Nach 240 Frameabständen enthält das Integral dagegen 5,25 Perioden.
Ein Blockwechsel genau dort übernimmt die Viertelphase.

Eine um drei Frames verspätete Kanalspur trägt drei Frames deklarierte Laufzeit. Der Vergleich prüft
zuerst deren Übereinstimmung mit dem Auftrag. Bei widersprechenden Zeitankern scheitert die Subtraktion
gemäß SPEC-046. Der Dienst darf den Phasenfehler durch nachträgliche Ausrichtung nicht verkleinern.

#### LH-FA-35.a — Signal- und Residualbildung

Nach Prüfung von Rate, Framezahl, Zeitursprung und Kanalbelegung wird das gesamte akzeptierte Modell h
gegen das unveränderte Original x gerendert. Pro Kanal und Frame gilt r = x − h. Jede Revision berechnet
r erneut aus x. Der Summenvergleich h + r gegen x erfolgt vor der Ausgabequantisierung gemäß LH-QA-16.
Bei selektiver Bearbeitung bleiben Original, geschätzter Anteil und bearbeitete Spur getrennt adressierbar.

Für $x=0{,}75$ und $h=-0{,}5$ bleibt das positive Residuum 1,25 vor der Quantisierung erhalten. Eine Begrenzung auf
eins würde die Summenprüfung verletzen. Stille mit $h=0$ ergibt ein stilles Residuum bei unveränderter Länge.

##### Energiebilanz

Der Prüfer summiert über dieselben Frames und Kanäle. Für das Residuum gilt

```math
r=x-h,\quad \|r\|^2=\|x\|^2+\|h\|^2-2\langle x,h\rangle.
```

Der Kreuzterm bleibt bei korrelierten Anteilen erhalten. Für identische Vektoren verschwindet das Residuum.

##### Vorzeichen und Kanäle

Der Prüfer bildet h + r vor jedem Dateiexport und testet jede Position einzeln nach SPEC-065. Für x = −0,5
und h = 0,25 ist r = −0,75. Die Rücksumme ist −0,5. Eine vertauschte Stereoseite mit derselben Gesamtenergie
fällt durch den Positionsvergleich.

##### Kontrollfall 35

**Schutz der Originalachse bei jeder Modelländerung**

Die Beobachtung lautet (0,75, −0,25). Die erste Rekonstruktion liefert (0,5, −0,5), die zweite (0,75, −0,25).
Daraus folgen zuerst die Differenzen (0,25, 0,25) und danach (0, 0). Die zweite Revision nutzt die ursprüngliche
Beobachtung. Ein Abzug des zweiten vollständigen Modells vom ersten Residuum wäre fachlich falsch.

Der Prüfer kontrolliert die Summe gemäß SPEC-065 vor der Formatkonvertierung. Bei zwei gültigen Zahlen,
aber einer vertauschten Abschnittskennung scheitert schon der Rastervergleich. Die vorherige Restspur bleibt
mit dem alten Modell gemeinsam abrufbar.

#### LH-FA-36.a — Iterative Residualanalyse

Die erste Revision enthält die akzeptierte Ausgangsschätzung. Jeder Durchlauf sucht im Original oder
aktuellen Residuum nach weiteren Komponenten und rendert das gesamte vorgeschlagene Modell separat. Nur eine
zulässige Verbesserung ersetzt Modell und Residuum gemeinsam. Bleibt ein Kandidat aus, endet die Suche mit
dem gültigen Stand. Der Vergleich mit der Einzelanalyse nutzt dieselben Zweitonfälle nach LH-QA-17.

##### Zusätzlicher Anteil

Für eine feste neue Wellenform $u$ mit positiver Energie berechnet das lineare Prüfprofil aus dem aktuellen
Rest

```math
a=\langle r,u\rangle/\langle u,u\rangle,\qquad r'=r-au.
```

Die Gegenprobe verlangt Orthogonalität zum neuen Anteil vor einer Begrenzung. Danach zählt der vollständige
Render.

##### Auswahl im Rest

Das Prüfprofil erzeugt je noch unbelegtem Maximum eine Einheitskomponente und berechnet die erwartete
Energieabnahme als quadriertes Skalarprodukt mit dem Rest geteilt durch Komponentenenergie. Bei den
Projektionen 0,3 und −0,4 auf Einheitsvektoren gewinnt 0,16 vor 0,09. Nach Annahme wird der Rest aus dem
Original und der gesamten Revision neu gebildet.

Für Rest r und Komponente u mit positiver Energie begrenzt der Rechner a = Skalarprodukt(r,u) / Energie(u)
auf den freigegebenen Verstärkungsbereich. Die tatsächliche Energieabnahme berechnet er
als 2 · a · Skalarprodukt(r,u) − a² · Energie(u). Diese Probe entfällt bei gemeinsamer nichtlinearer
Nachbearbeitung. Dort entscheidet das vollständige Rendering.

##### Kontrollfall 36

**Restkomponente gegen bestehenden Gesamtstand**

Im technischen Vergleichsfall besitzen zwei orthogonale Anteile Energien 0,96 und 0,04.
Eine erste vollständige Schätzung nur des stärkeren Anteils hat normierten Fehler 0,04.
Bei zutreffender Ergänzung des zweiten Anteils sinkt der Fehler auf null.
Eine Wiederholung der Suche auf einem leeren Rest endet ohne neue positive Komponentenkennung.

Bei doppelter Übernahme der bereits enthaltenen stärkeren Spur steigt die Fehlerenergie um deren ganze
Energie. Der Dienst verwirft die Revision mit ihrem individuellen Annahmegrund aus SPEC-066.
Die bisherige Komponentenliste bleibt samt der zugehörigen Phasen erhalten.

#### LH-FA-37.a — Adaptive Parameteroptimierung

Ein Schritt variiert freie Frequenz-, Phasen-, Pegel- und Effektparameter innerhalb der Profilgrenzen.
Phasen werden zirkulär verglichen. Ein kleineres E bestimmt im reinen Fehlermodus die bevorzugte Revision.
Gleichwertige Parametersätze bleiben als Alternativen erhalten. Ein nicht endlicher Score verwirft den
Schritt einschließlich aller zugehörigen Zustandsänderungen.

##### Schrittwahl

Der Koordinatenversuch prüft je freier Größe mit Schritt $h$ und Grenzen $l,b$ beide Nachbarn

```math
p_\pm=\min(b,\max(l,p\pm h)).
```

Zusammenfallende Kandidaten zählen einmal. Bei ausbleibender Verbesserung halbiert das Prüfprofil die
Schrittweite.

##### Dimensionslose Schrittweite

Der endliche Bereich wird über u = (p − l) / (b − l) auf das Einheitsintervall abgebildet. Das kleine
Suchprofil beginnt mit ¼ der Breite und prüft je Kennung zuerst die negative Richtung. Aus 100 bis 500 und
Start 300 entstehen 200 und 400. Kreisgrößen laufen modulo ihrer Periode. Gleiche Grenzen nehmen die Größe
aus der Suche.

Der Profilversuch mit halbierter Breite endet an der gebundenen Mindestschrittweite oder früher nach
LH-FA-38.a. Ein bewerteter Schritt ist ein Durchgang. Diese Zählung gilt für die höchstens 32 Schritte
ebenso wie für die drei erfolglosen Schritte. Ein Durchgang prüft alle freien Koordinaten bei fester
Schrittweite und ist erfolglos, wenn der beste Fehler danach die Mindestverbesserung verfehlt. Bei F freien
Größen umfasst er höchstens 2 · F Zielauswertungen. Jede davon belastet einzeln das gemeinsame Budget der
Hypothesensuche und das Zeitlimit. Beim Wechsel der Koordinate bildet der zuletzt angenommene Stand das neue
Zentrum.

##### Kontrollfall 37

**Schritt im begrenzten Parameterraum**

Im eindimensionalen Prüfproblem schätzt ein freier Skalar den gewünschten linearen Faktor 0,75.
Der Eingang enthält die Einheitsprobe und der Zielwert 0,75 besitzt entsprechend die Energie 0,5625.
Bei Start 0,5 ist der normierte Fehler 1/9, bei 0,625 noch 1/36. Die Probe 0,625 verbessert den Wert um 75 %.
Eine harte Obergrenze von 0,6 verhindert ihre Übernahme ungeachtet der Verbesserung.

Lassen zwei aufeinanderfolgende freie Verstärkungen nur das Produkt erkennen, liefern 0,5 und 1 sowie
1 und 0,5 dieselbe Schätzung. Die Optimierung führt die Gesamtverstärkung sicher und beide Faktoren mit
ihren jeweiligen Alternativen. Eine numerische Divergenz setzt alle zugehörigen Zustände gemäß SPEC-066 zurück.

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
übergeordnete Zähler umfasst Vorwärtsbewertungen und Sensitivitätsproben aller Teilverfahren. Ein Schritt
ist für beide Grenzen ein Durchgang nach LH-FA-37.a. Bei acht freien Größen genügen damit drei erfolglose
Durchgänge mit höchstens 48 Zielauswertungen für den Befund Konvergenz. Verfahren mit genau einer Probe je
Durchgang zählen jede Probe. Nach jedem erfolglosen Durchgang halbiert die Suche die Schrittweite. Der
Filterfit nach LH-FA-87.a erhöht stattdessen seine Dämpfung. Der Optimierer berichtet die Zahl erfolgloser
Schritte und trennt Budgetabbruch von Konvergenz. Eine reine Fehlerverbesserung von 1 auf 0,9995 zählt als
erfolglos.

##### Fortschrittsmaß

Für positiven Vorfehler und den tatsächlich bewerteten Kandidaten berechnet die Abbruchprüfung

```math
q_k=(E_{k-1}-E_k)/E_{k-1}.
```

Ein Rückschritt hat negatives Vorzeichen. Eine verworfene Probe überschreibt den letzten akzeptierten Wert
nicht.

##### Getrennte Zähler

Der Prüfer zählt begonnene vollständige Bewertungen getrennt von akzeptierten Änderungen. Für Startwert 0,08
und den Pfad aus SPEC-066 bleibt nach der ungültigen vierten Probe der beste Fehler 0,04. Restbudget und
Frist laufen auch bei Ablehnung weiter. Bei mehreren Stopps berichtet der Lauf den ersten beobachteten Grund
und die gleichzeitig belegten Grenzen.

##### Kontrollfall 38

**Abbruchgrenze bei exakt erreichter Mindestverbesserung**

Bei einem aktiven Fehler eins und neuer Probe 0,999 beträgt die relative Verbesserung genau 0,1 %.
Zur unabhängigen Kontrolle multipliziert der Prüfer die positive Fehlerdifferenz mit 1000 und vergleicht
sie einschließlich der Grenze mit dem vorherigen positiven Fehler. Bei 0,9995 beträgt die Verbesserung
0,05 %. Die Probe verfehlt das Minimum. Ein bereits perfekter Start im reinen Fehlermodus benötigt keine Division.

Eine Folge mit den Zählerständen 1, 2, 0, 1, 2, 3 enthält zwei erfolglose Schritte, einen Erfolg und danach
drei erfolglose Schritte. Der erste Erfolg verhindert einen Abbruch nach nur drei Versuchen.
Beim letzten Schritt meldet der Auftrag den geführten Beststand und den Abbruchgrund gemäß SPEC-066.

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

##### Verzögerter Pfad

Bei Verzögerung $d=k+u$ in Frames mit ganzem $k$ und Bruchteil $u$ lautet der lineare Kontrollrenderer

```math
v[n]=(1-u)x[n-k]+ux[n-k-1],\quad y[n]=g_dx[n]+g_wv[n].
```

Die Vergangenheit ist beim Kaltstart null. Eine Rückkopplung liest den gebundenen verzögerten Zustand.

##### Vorwärtsreferenz

Das Messlabor legt den trockenen Anteil, die Startzustände und den Nachlauf vor dem Rendern fest. Es bildet
pro Effekt die Summe der quadratischen Abweichungen geteilt durch die Sollenergie nach SPEC-065. Für 20
gültige Fälle einer Familie bestehen 18 Treffer genau die 90-Prozent-Grenze. Eine andere Familie erhält
eigene Zähler.

Für eine kurze technische Gegenprobe mit positivem Feedbackabstand k berechnet das Labor zuerst den
Speicherwert v[n] = x[n] + g · v[n−k] mit null als Vorgeschichte. Bei Einheitsimpuls und g = −0,5 folgen an
den Positionen 0, k und 2k die Werte 1, −0,5 und 0,25. Für das modulierte Profil liegt der gebrochene
Lesezugriff aus diesem Abschnitt im Rückweg.

##### Kontrollfall 39

**Selektives Vorwärtsrendern mit externem Nachlauf**

Die Vergleichskette führt zuerst ein Gain von 0,5 und dann eine einmalige Kopie mit Verzögerung zwei Frames
und Faktor 0,5. Bei Eingang (1, 0) folgt im Profil ohne weitere Rückkopplung die Folge (0,5, 0, 0,25, 0).
Der Zeitbereich [0,2) gehört zur Beobachtung und [2,4) zum deklarierten Nachlauf.
Ein Wet-Anteil null entfernt den Nachlaufbeitrag und behält die zwei tatsächlichen Eingangsframes bei.

Der Prüfer vergleicht zusätzlich einen zweiten Lauf mit Restblocklänge eins. Die Kopie beginnt weiterhin
bei Frame zwei. Fehlt bei der geforderten Neuberechnung die notwendige trockene Anregung, erhält der Versuch
den Grund „Vorwärtsbezug fehlt“. Ein unbekannter Parameter scheitert schon bei der Bindung gemäß SPEC-011.

#### LH-FA-40.a — Selektive Entfernung von Signalkomponenten

Die Auswahl adressiert Komponenten über Modellkennungen. Für Zielschätzung z und Restfaktor a in [0,1]
gilt

```math
z_{\mathrm{entfernt}}=(1-a)z, \qquad y=x-(1-a)z.
```

Bei $a=1$ bleibt die Referenz erhalten. Eine
unbekannte Kennung oder ein ungültiger Faktor beendet die Bearbeitung vor Ausgabe. Eine ungesicherte
Zuordnung bleibt standardmäßig unbearbeitet.

Die Prüfung nutzt für eine vollständige Entfernung den geschätzten Rest y. Gegen den bekannten
Nichtzielanteil n wird dieselbe Fehlerenergie getrennt auf die Energie des Ziels und die Energie des
Nichtziels bezogen. Nur wenn beide Quotienten im selben Fall die Grenzen aus LH-QA-20 erreichen, zählt der
Fall als Erfolg.

##### Doppelte Schutzprüfung

Für vollständige Entfernung bildet der Prüfer B als Energie von y − n. Er vergleicht gleichzeitig B ≤ 0,1 ·
Energie(z) und B ≤ 0,01 · Energie(n). Bei Zielenergie 4 und Nichtzielenergie 9 begrenzt die zweite Bedingung
auf 0,09. Der Fall zählt nur einmal, auch wenn beide Bedingungen erfüllt sind. Für stumme Sollanteile gilt
LH-QA-20.

##### Kontrollfall 40

**Getrennte Kontrolle der beiden Energiegrenzen**

In einer isolierten Zielprobe beträgt die Energie der Zielkomponente vier, die der Nichtzielkomponente eins.
Die Schätzung nach vollständiger Entfernung hat gegenüber der Nichtzielreferenz eine Fehlerenergie 0,04.
Die beiden normierten Fehler sind deshalb 0,01 bezogen auf das Ziel und 0,04 bezogen auf den Nichtzielanteil.
Die Laborentscheidung prüft beide Größen desselben Falls nach LH-QA-20.

Ein Residuum, das nur aus dem zweiten Kanal entfernt werden soll, trägt zwingend dessen Bindung.
Die Kontrollprobe lässt links und rechts dasselbe Material anliegen. Nur die freigegebene Seite darf sich
ändern. Ein Faktor außerhalb der erlaubten Menge liefert eine unveränderte Referenz und die Diagnose
SPEC-011 vor dem ersten gerenderten Ersatzframe.

#### LH-FA-41.a — Entfernung und Veränderung von Audioeffekten

Die Blindbearbeitung schätzt Quelle und Effektkette und rendert die Kette mit abgeschwächter oder neu
parametrisierter Zielstufe erneut. Eine gelieferte trockene Referenz kennzeichnet den Referenzmodus. Bei
irreversibler Sättigung bleibt der Verlust markiert. Schutzfälle bleiben standardmäßig unberührt.

Die Auswertung vergleicht die bearbeitete Spur y mit der trockenen Spur s anhand der Differenzenergie des
Eingangs x. Bei $x=s$ entfällt der Quotient und der Fall zählt separat außerhalb der Mindestzahl. Die absolute
bzw. normierte Rekonstruktionsgüte wird weiterhin berichtet. Die Fälle außerhalb der Quote sind vorab
ausgewiesen.

##### Differenzrender

Für denselben Quellschätzer $s$ und zwei vollständig ausgerichtete Ketten bildet der Residualmodus

```math
y=x-F_{alt}(s)+F_{neu}(s).
```

Bei identischer Kette ist die Änderung null. Der Bericht weist den mitgeführten Modellrest separat aus.

##### Wirksamkeit der Bearbeitung

Für den Dämpfungsversuch ist der Nenner die Energie von x − s. Bei Nenner 8 und Ausgangsrestenergie 4 ergibt
sich genau 0,5. Die Gegenprobe mit unveränderter Kette hat bei positivem Nenner den Wert eins. Die Quoten
werden je Effekt aus dem vorab gebundenen Korpus gebildet.

Bei einer neu gebundenen Stufe rendert der Prüfer alle Nachfolger ab der frühesten betroffenen Position
erneut. Der Direktvergleich für die Restdifferenz aus diesem Abschnitt entspricht bei Zielkette ohne Effekt
der trockenen Quelle plus dem beobachteten Vorwärtsfehler.

##### Kontrollfall 41

**Kontrollierte Absenkung eines bekannten Effektanteils**

Im ausgerichteten linearen Paarprofil enthält die Beobachtung die Nutzspur und eine separat identifizierte
verzögerte Kopie mit Koeffizient 0,4. Der Änderungsauftrag setzt diesen Koeffizienten auf 0,1.
Bei festgehaltener Quelle sinkt die Fehlerenergie gegen die trockene Referenz auf ein Sechzehntel.
Die relative Reduktion beträgt 93,75 %. Dies gilt bei positiver Energie der isolierten Kopie.
Der Prüfer vergleicht beides mit demselben Ausschnitt einschließlich der vereinbarten Auslaufzeit.

Ein bereits trockener Eingang besitzt keine positive Basisfehlerenergie. Der Bericht weist die unveränderte
Eingabe separat aus. Ein abgeschnittenes Maximum hat keine eindeutige inverse Amplitude.
Die Wiederherstellung folgt den Verlustregeln aus LH-FA-144.a.

#### LH-FA-42.a — Export parametrischer Signalmodelle

Der JSON-Export schreibt das versionierte Komponentenverzeichnis mit Typversion, Zeitintervall, Einheiten,
Parametern, Kanalzuordnung, Unsicherheit und Abhängigkeiten. Die Renderreihenfolge referenziert eindeutige
Kennungen. Das Manifest enthält Rate, Länge und Seed je Zufallsquelle. Ein optionaler Residualverweis führt
eigenes Format und Prüfsumme. Fehlende Pflichtressourcen verhindern die Freigabe des Exports.

##### Referenzintegrität

Aus allen verwendeten Ressourcenkennungen $R$ und den im lokalen Verzeichnis aufgelösten Kennungen $V$ folgt

```math
D=R\setminus V.
```

Ein Pflichtverweis in $D$ verhindert die Freigabe. Der Export sortiert die Einträge nach stabiler Kennung.

##### Exportabschluss

Der Schreiber erzeugt je Komponente zuerst die Liste aller Vorgänger und prüft sie gegen die Menge der
exportierten Kennungen. Für A vor B mit B abhängig von A ist die Reihenfolge gültig. Eine zusätzliche
Rückkante sperrt den Export eines unmittelbaren Zyklus. Erst nach erfolgreicher Wiederöffnung des temporären
Manifests wird die Zieldatei freigegeben.

Für die kleine Referenzliste A → B → C entstehen nach topologischer Sortierung die Positionsnummern 0, 1, 2.
Der zweite Eintrag bindet Position 0 und der dritte Position 1. Die Rücklesung prüft die Originalkennungen
nach Auflösung der Positionen. Die Reihenfolge freier Geschwister folgt der gespeicherten Renderordnung.

##### Kontrollfall 42

**Manifest vor dem ersten Schreibzugriff**

Das Kontrollmodell enthält drei Komponenten mit zwei gerichteten Verweisen und einem externen Residuum.
Die Planung legt die drei stabilen Kennungen in einer Menge ab und löst die Verweise darauf auf.
Die beiden Verweise dürfen dieselbe Quelle nutzen. Zwei Objekte mit derselben Kennung verhindern dagegen
die eindeutige Zuordnung. Der Export kontrolliert die Endlichkeit jedes gebundenen Parameters vor Freigabe.

Bei unbekannter Phasenlage eines Teiltons speichert die fachliche Revision den Grund und den Gültigkeitsstatus.
Ein mit null gemessener Startwert bleibt numerisch erhalten. Eine fehlende Pflichtressource sperrt den Export
vor der ersten fachlichen Freigabe. Das Ziel erhält aus einem gescheiterten Lauf keine erfolgreiche Revision.

#### LH-FA-43.a — Resynthese gespeicherter Signalmodelle

Der Import löst lokale Ressourcen auf und validiert Version, Abhängigkeiten und Parameter vor der
Speicherreservierung für den Renderlauf. Klassische Modelle lassen sich aus den gespeicherten Komponenten
ohne Ausgangsaufnahme wiedergeben. Ein optionales Residuum wird nur auf Anforderung und bei identischer
Zeit- und Kanalbelegung addiert. Fehlt es, bleibt die Modellspur mit Hinweis verfügbar. Der Roundtrip folgt
LH-QA-21.

##### Wiederanlaufprobe

Für gespeicherten Ursprung $a$ und Komponentenintervall von $b$ bis exklusiv $e$ gilt im lokalen Render

```math
i=n-b,\qquad 0\le i\lt e-b,\quad n\ge a.
```

Ein späterer Einstieg benötigt den Zustand an dieser Position oder Vorlauf ab dem gespeicherten Ursprung.

##### Roundtrip gegen Quellstand

Die Kontrollausführung beginnt mit neuen Laufzeitobjekten, lädt die exportierten Parameter und rendert
dieselbe absolute Framefolge. Sie bildet pro Kanal das Maximum der Beträge beider Sampledifferenzen über alle
Positionen. Bei drei Werten mit Differenzen 0, −0,000002 und 0,000001 ist der Maximalfehler 0,000002. Länge
und Kanalkarte sind eigene Vorbedingungen.

##### Kontrollfall 43

**Renderauftrag aus dem rückgelesenen Modell**

Die Kontrollgruppe lädt ein Modell mit vier Frames und Modellwerten (0,1, 0,2, 0,3, 0,4).
Das separat gebundene Residuum hat Werte (0, 0,01, −0,01, 0). Bei ausdrücklich aktivierter Addition ergibt
sich (0,1, 0,21, 0,29, 0,4). Ohne Residuum rendert die Bibliothek die Modellwerte mit Herkunftsstatus.
Bei fehlender optionaler Spur dokumentiert sie den fehlenden Anteil gemäß SPEC-046.

Ein Residuum mit drei Frames kann die vier Ausgangspositionen nicht vollständig belegen.
Der Prüfer fordert bei angeforderter Addition die Diagnose vor der Mischung.
Ein unbekanntes Pflichtformat führt zu SPEC-016 vor dem Start einer ausführenden Komponente.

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

##### Zulässige Bereiche

Für mehrere gleichzeitig bindende Intervallvorgaben bildet der Plan pro Parameter

```math
l=\max_i l_i,\qquad b=\min_i b_i.
```

Bei $l=b$ ist der Wert fest. Bei $l>b$ meldet der Plan die widersprechenden Quellen vor der Kandidatensuche.

##### Feste und bevorzugte Werte

Der Prüfer schneidet zuerst die harten Mengen aus LH-FA-55.a. Eine weiche Präferenz mit Ziel m, positiver
Skala s und Gewicht w ergibt im quadratischen Profil w · ((p − m) / s)². Eine Abweichung um zwei Skalen bei
Gewicht 0,25 kostet eins. Ein hart fixierter Wert erhält keinen Suchschritt.

##### Kontrollfall 44

**Mengenbildung im Profil**

Bei einem zulässigen Delay von 20 bis 80 ms und einem Anwenderintervall von 0,05 bis 0,10 s bindet der
Planer zuerst die Einheit ms. Der Schnitt beider Mengen umfasst 50 bis einschließlich 80 ms.
Ein festgelegter Wert von 80 ms ist zulässig und trägt zur Freivariable null bei.
Bei einer zusätzlichen harten Untergrenze von 81 ms ist der Schnitt leer. SPEC-011 nennt beide kollidierenden
Vorgaben und die ursprünglichen Einheiten. Eine weiche Präferenz für 81 ms bleibt dagegen als messbare
Abweichung bestehen. Der Verlauf einer bindenden Prüfung ist unabhängig von der Eingangsreihenfolge.

#### LH-FA-45.a — Automatische Hypothesengenerierung

Der Generator beginnt bei offenem Profil mit Dry und erzeugt geordnete Folgen nach Länge, einschließlich
zulässiger Wiederholungen. Befunde priorisieren die Expansion. Kanonische Schlüssel enthalten Quelle,
Reihenfolge und Parameterbindungen. Kleine Räume gemäß LH-QA-23 werden vollständig aufgezählt, größere
weisen die untersuchte Teilmenge aus. Ein leerer zulässiger Raum liefert einen Konfigurationsfehler.

##### Suchraumgröße

Bei $m$ frei wiederholbaren Stufentypen und maximaler Länge $L$ zählt die offene Strukturprobe einschließlich
Dry

```math
K=1+\sum_{j=1}^L m^j.
```

Bei zwei Typen und Länge zwei entstehen sieben Folgen. Einschränkungen entfernen ungültige Präfixe vor der
Expansion.

##### Kanonischer Schlüssel

Der Generator hängt jeden erlaubten Typ ans rechte Ende der Kette an und nummeriert gleiche Typen nach
Auftreten. Bei A,A,B unterscheiden sich die Bindungen der beiden A-Stufen über ihren Platz. Der Schlüssel
enthält die geordnete Liste samt Bindungen. Eine bereits besuchte identische Struktur erhält nur eine weitere
Herkunft.

Die kanonische Erzeugung führt eine Warteschlange pro Länge. Jede Expansion prüft die gebundenen Mindest-
und Höchstzahlen, verbleibende Pflichtstufen und die erlaubte Nachfolge. Bei noch zwei fehlenden
Pflichtstufen und nur einem freien Platz endet der betreffende Zweig bereits vor dem Quellfit.

##### Kontrollfall 45

**Vollständige Kleinsuche**

Im isolierten Generatorprofil gibt es zwei erlaubte Familien A und B, maximale Länge zwei und zugelassene
Wiederholungen. Der Generator erzeugt als unabhängige Kontrollmenge

```math
\lbrace \varnothing,A,B,AA,AB,BA,BB\rbrace,\qquad 1+2+2^2=7.
```

Mit der Vorgabe „genau eine Instanz A“ verbleiben A, AB und BA.
Bei festgelegter Reihenfolge A vor B und geforderter Präsenz beider bleibt ausschließlich AB.
Eine zusätzlich ausgeschlossene Familie B macht diese letzte Bindung unlösbar. Der Auftrag scheitert vor
Buchung eines Renderingplatzes. Die Expansion bewahrt die geprüfte Vorwärtssicht jeder Struktur.

#### LH-FA-46.a — Bewertung konkurrierender Signalmodelle

Die Bewertung fixiert Anpassungs- und Validierungsintervalle vor dem Fit. Auf dem Validierungsintervall
bleiben Effektwahl und Effektparameter eingefroren. Eine erlaubte erneute Quellschätzung folgt demselben
Profil für alle Kandidaten. Der Bericht enthält Teilwerte, Gesamtwert, Rang und Revisionsstand. Reine
Anpassungen tragen die Kennzeichnung In-Sample. Ungültige Scores erhalten keinen Rang.

##### Validierungsbilanz

Für disjunkte Prüfabschnitte mit Referenzenergie $A_i$ und Restenergie $B_i$ gilt für den gepoolten
Energiefehler

```math
E_V=\sum_i B_i/\sum_i A_i.
```

Anpassungsframes bleiben aus beiden Summen ausgeschlossen. Bei stummer Gesamtvorlage gilt die Stille-Regel.

##### Grenze des Fits

Ein Fenster mit Stützbereich [a,b) gehört nur dann zur Validierung, wenn der gesamte genutzte Eingang
einschließlich Vorlauf und Zielwerte im zulässigen Bereich liegt. Im unabhängigen Kontrollprofil mit Trennung
bei 1000 scheidet [992,1008) aus. Alle Kandidaten teilen dieselbe vorab ermittelte Maske. Eine leere
Validierung ergibt keinen Validierungsrang.

##### Kontrollfall 46

**Strikte Trennung von Anpassung und Validierung**

Bei einem Referenzausschnitt [0,96000) bindet das Prüfprofil [0,48000) für die Anpassung und [48000,96000)
für die Gegenrechnung. Eine am linken Intervall gewählte Kette mit Gain 0,5 durchläuft rechts dieselbe
Einstellung. Ein technischer Kontrollfall mit Fehlern 0,01 im Fit und 0,04 in der Validierung zeigt beide Werte.
Die Rangbildung der eingefrorenen Validierungsprobe verwendet den zweiten Wert.
Eine Neuanpassung des Gains rechts macht die Probe für diesen Vergleich ungültig.

Ein vollständig fehlender rechter Bereich verhindert den geforderten unabhängigen Rang.
Eine reine In-Sample-Bewertung benötigt eine vorab zugewiesene eigene Kennung gemäß LH-QA-24.

#### LH-FA-47.a — Regularisierte inverse Signalrekonstruktion

Eine Hypothese verbindet Quelle s, geordnete Effektkette F und Annahmenprofil. Der Renderer erzeugt $h=F(s)$.
Die Bewertung verwirft Verletzungen harter Grenzen vor der Rangbildung.

##### Normierter Rekonstruktionsfehler

```math
E=\frac{\sum_{c,n}(x_c[n]-h_c[n])^2}{\sum_{c,n}x_c[n]^2}
```

Original $x$ und Modell $h$ verwenden dieselben Kanäle $c$ und Framepositionen $n$.
Bei Stille greift die RMS-Regel aus LH-QA-15.

##### Regularisierte Zielfunktion

```math
J = E + \lambda_R R + \lambda_C C + \lambda_P P
```

Die Profilgewichte $\lambda_R$, $\lambda_C$ und $\lambda_P$ skalieren die Strafen für
Quellenplausibilität $R$, Komplexität $C$ und weiche Vorgaben $P$. Die reine Fehleroptimierung bewertet $E$ separat.

Die Suche erzeugt zulässige Strukturen, rendert und bewertet Kandidaten, verfeinert freie Parameter und
speichert die beste gültige Revision. Alle Kandidaten teilen ein Auftragsbudget einschließlich Sensitivitätsproben.
Vergleichbare Ergebnisse tragen denselben Ausschnitt, dieselbe Normierung und dieselben Gewichte.
Im kombinierten Modus aus LH-FA-141.a tritt der kombinierte Gesamtwert an die Stelle von J in der
folgenden Rangbildung. Jeder Vergleich bindet genau einen Modus und ein effektives Profil.

**Rangbildung.** Innerhalb einer vergleichbaren Menge sortiert die Suche gültige endliche Kosten J
aufsteigend. Die kleinste verbleibende Zahl A eröffnet eine Gruppe. Jeder weitere Wert J gehört genau dann
dazu, wenn die folgende Bedingung erfüllt ist.

```math
|J-A| \leq \max\left(10^{-6},\,0{,}01\max(|J|,|A|)\right)
```

Beim ersten Überschreiten beginnt die nächste Gruppe.
Der Anker bleibt bis zum Gruppenwechsel fest. Innerhalb der Gruppe gilt die aufsteigende kanonische
Kennung in byteweiser UTF-8-Reihenfolge. Die beste numerische Revision bleibt der Kostenminimumspunkt.
Paarweise Gleichwertigkeit nach LH-QA-26 bleibt auch über Gruppengrenzen als Evidenz erhalten.
Aus der Reihenfolge folgt keine eindeutige physische Identifikation.

Für Z = 0,01000, Y = 0,01009 und X = 0,01018 entstehen die Gruppen {Z,Y} und {X}.
Jede Eingabereihenfolge ergibt Y, Z, X. Z bleibt das Minimum. Y und X bleiben paarweise gleichwertig.
Für Blindfälle steht die trockene Sollspur ausschließlich der unabhängigen Auswertung zur Verfügung.

Das Profil gibt für R und P pro weicher Annahme eine dimensionslose Abweichung an. Im quadratischen Profil
ist der Beitrag das Einzelgewicht w mal Quadrat der Differenz zum Präferenzwert geteilt durch das Quadrat
der positiven Bezugsskala. Ohne Vorgabe gilt w = 1. Die Regel entspricht LH-FA-44.a. Ohne weiche Annahmen
entfallen diese Beiträge. Die Score-Prüfung rechnet die protokollierten Terme unabhängig nach.

Im Standardprofil ist R das arithmetische Mittel der aktiven, bereits einzeln gewichteten Quellenstrafen und
P das arithmetische Mittel der ebenso gewichteten weichen Parameterstrafen. Ein leeres Strafenprofil ergibt
null. Bei $E=0{,}01$, $R=P=0$ und zwei aktiven Stufen, einer aktiven Quelle und einem freien Parameter
ergeben sich $C=2{,}2$ und $J=0{,}0122$. Die erneute Berechnung verwendet die gespeicherten Zähler statt aus
dem Rang abgeleiteter Größen.

##### Nachrechnung der Zielfunktion

Der Prüfer rendert die Stufen aus dem gebundenen Anfangszustand. Er kontrolliert die harten Grenzen und die
Endlichkeit der aktiven Terme vor der Rangbildung. Bei E = 0,02 und R = 0,03 mit Regularisierungsgewicht
0,5 und allen anderen Beiträgen null erhält er J = 0,02 + 0,5 · 0,03 = 0,035.

##### Kontrollfall 47

**Gegenrechnung der Kosten und Schranken**

Der Prüfer verwendet eine nichtstumme Referenz mit Energie vier. Die Fehlerenergie 0,04 liefert E von 0,01.
Zwei weiche Quellenstrafen mit Werten 0,25 und 0,75 ergeben R von 0,5. Die einzige weiche Parameterstrafe ist
0,25 und die Komplexität zwei. Mit den klassischen Standardgewichten aus LH-FA-47 lautet die unabhängige Rechnung

```math
J=0{,}01+0{,}01\cdot0{,}5+0{,}001\cdot2+0{,}01\cdot0{,}25=0{,}0195.
```

Bei deaktivierten Strafgewichten ergibt sich 0,01. Eine unzulässige feste Vorgabe sperrt die Probe in beiden
Varianten. Die Nachrechnung der fünf Terme im kombinierten Auftrag folgt LH-FA-141.a.

#### LH-FA-48.a — Erkennung der Effektkettenreihenfolge

Die Kettenkennung enthält die geordnete Folge vom trockenen Eingang bis zum beobachteten Ausgang.
Wiederholte Familien erhalten Positionsindizes. Die Auswertung zählt höchstens fünf konkret bewertete Ketten
und prüft Länge sowie Reihenfolge nach LH-QA-25. Vertauschbare Stufen bleiben als äquivalent markiert.
Untersuchte und ausgelassene Strukturen sind getrennt ausgewiesen.

##### Vertauschungsprobe

Für dieselbe Quelle und zwei Stufen berechnet der Prüfer nach Ausrichtung die Differenz

```math
d=F_2(F_1(x))-F_1(F_2(x)).
```

Bei verschwindender Differenz liefert dieser Versuch keine Reihenfolge. Beide Varianten behalten eigene
Kennungen.

##### Rangtreffer

Der Prüfer vergleicht die vollständigen Typfolgen positionsweise. Für die Sollfolge A,B zählt B,A als
Fehlschlag. Auf 120 Fällen erfordern 60 % mindestens 72 eindeutige erste Treffer und 85 % mindestens 102
Treffer in den ersten fünf gemäß LH-QA-25. Ein Kandidat mit zwei gleichen Stufen belegt einen Rang und zwei
Stufenpositionen.

##### Kontrollfall 48

**Beobachtbare Reihenfolge und gleichwertige Ketten**

Zwei konstante Gains 0,5 und 2 ergeben in beiden Reihenfolgen genau eins.
Für den konstanten Eingang eins und die nichtlineare Stufe mit Begrenzung auf den Betrag 0,75 ergeben sich
dagegen zwei verschiedene Ausgaben. Zuerst Gain 0,5 und dann Begrenzung liefert 0,5.
Erst Begrenzung und dann Gain 0,5 liefert 0,375. Der Test beobachtet die erste getrennt erklärbare Position.
Er prüft die Menge zulässiger Reihenfolgen gemäß LH-QA-25 vor der Rangdarstellung.
Bei einer unbekannten dritten Stufe verbleibt der Abweichungsstatus gemäß SPEC-045 sichtbar.

#### LH-FA-49.a — Gemeinsame Optimierung von Quelle und Effektkette

Die Suche variiert zunächst freie Quellparameter, danach die Effektparameter und bewertet Strukturänderungen
jeweils gegen dasselbe x. Ein gemeinsamer Gain kann identifizierbar bleiben, während die Einzelverstärkungen
unbestimmt sind. Die Revision protokolliert E und J getrennt.
Im klassischen Modus gilt die Annahmeregel aus LH-QA-28.
Im kombinierten Modus entscheidet LH-FA-141.a über die Übernahme des vollständigen Zustands.

##### Alternierende Suche

Für das gebundene Ziel aus LH-FA-47.a vergleicht der Prüfer nacheinander

```math
J_0=J(s,F),\quad J_1=J(s',F),\quad J_2=J(s',F').
```

Die zweite Suche startet mit dem akzeptierten Quellstand. Bei verworfener Quelle bleibt die alte Bindung
aktiv.

##### Zustand je Teilversuch

Für jeden Quellversuch kopiert der Renderer die gleiche gebundene Effektgeschichte. Erst die Wahl des
Quellstands eröffnet den Effektversuch. Bei J von 0,08 über 0,06 auf 0,09 übernimmt der Vergleich im strikt
absteigenden Profil die Quelle mit 0,06 und verwirft den Effektversuch. Beide Auswertungen belasten das
Budget.

##### Kontrollfall 49

**Gemeinsamer Skalierungsfreiheitsgrad**

Zwei freie positive Verstärkungen mit Werten 0,5 und 2 erklären den beobachteten Gesamtfaktor eins.
Eine Verdopplung der ersten und Halbierung der zweiten belässt den Gesamtwert bei eins. Die Suche prüft die
Skalierung der Quell- und Effektprobe vor jeder fachlichen Übernahme über denselben Vergleichsschlüssel.
Für eine eindeutige Gegenprobe fixiert das Annahmenprofil die erste Verstärkung bei 0,5.
Die zweite Verstärkung benötigt dann den Wert zwei. Bei widersprechender Festlegung endet die Planung mit
Diagnose. Ein auswertbarer, aber schlechterer Vorschlag bleibt als verworfene Kindrevision sichtbar.

#### LH-FA-50.a — Modellbasierte Rekonstruktion verlorener Signalanteile

Eine Maske trennt beobachtete und verlorene Frames. Bei Clipping schätzt das harmonische Modell die
Fortsetzung anhand unverzerrter Bereiche, bei kurzen Lücken anhand angrenzender Verläufe. Im lokalen
Reparaturmodus bleiben die übrigen Samples erhalten. Der Vergleich erfolgt innerhalb der Maske gegen die
jeweilige Basislinie aus LH-QA-29. Fehlende Evidenz erlaubt nur explizit gewählte und markierte Hypothesen.

##### Beobachtete Stützstellen

Für eine binäre Gültigkeitsmaske $m$ und Basis $B$ löst die lineare Gegenprobe

```math
a=\arg\min_v\sum_{n:m_n=1}(x_n-(Bv)_n)^2,\quad y_n=m_nx_n+(1-m_n)(Ba)_n.
```

Bei Rangmangel bleibt die Lücke offen. Fehlende Werte werden vor der Rechnung durch endliche Platzhalter
ersetzt.

##### Kontrolle verdeckter Werte

Für eine lokale Gerade mit Stützpunkten (0, 0,2) und (3, 0,8) ist die Steigung 0,2 je Frame. An den
maskierten Frames 1 und 2 folgen 0,4 und 0,6. Der Test ersetzt die verdeckten Eingabewerte durch andere
Platzhalter und verlangt dieselbe Lösung. Bei Clipping prüft er zusätzlich die Unter- oder Obergrenze des
jeweiligen Anschlags.

Für eine harmonische Fortsetzung setzt das Kontrollprofil je zugelassenem Teilton eine Cosinus- und
Sinusspalte nach LH-FA-33.a auf den unbeschädigten Frames an. Nach dem Fit liest es dieselben Spalten auf der
Lücke. Liegen für das Modell weniger unabhängige Beobachtungen als freie Spalten vor, bleibt die Lücke mit dem
Grund „Rangmangel“ offen.

##### Kontrollfall 50

**Quelle einer Reparaturhypothese**

Ein gültiger Bereich [0,1000) enthält eine explizit fehlende Strecke [127,130).
Die Bearbeitung erhält 997 beobachtete und drei verlorene Positionen je betroffenem Kanal.
Bei einem Kontextmodell mit gültigen Randwerten verwendet sie die Auswahlprüfung aus LH-FA-144.a.
Die Abnahme prüft separat die drei geschätzten Werte und die 997 geschützten Beobachtungen.
Bei vollständigem Verlust [0,1000) fehlt jeglicher beobachtete Kontext.
Dann ist eine zusätzliche Spur nur als ausdrücklich gewählte und markierte Hypothese möglich.
Eine zweite widersprechende Kennzeichnung scheitert vor dem Rendern gemäß SPEC-049.

#### LH-FA-51.a — Adaptive Auswahl und Verfeinerung von Hypothesen

Die Suche führt eine gemäß LH-FA-47.a nach Ankergruppen und Kennung sortierte Liste gültiger Revisionen. Neue Evidenz
erzeugt eine Kindrevision mit Herkunft, Annahmen und Entscheidungsgrund. Jede Neubewertung belastet dasselbe
Budget. Auf Anfrage erscheinen der beste gültige Stand und bis zu vier Alternativen. Bei Erschöpfung bleibt
die zuletzt abgeschlossene Bewertung mit Teilstatus verfügbar.

Suchschritte erhalten vor dem parallelen Rendern fortlaufende Budgetplätze. Die Zusammenführung folgt dieser
logischen Reihenfolge. Der Rang ergibt sich aus dem besten gültigen Stand jedes Kandidaten. Auch bei einer
schlechteren letzten Probe bleibt die beste frühere Revision abrufbar.

##### Restbudget

Bei Budget $B$ und bisher belasteten Kosten $c_i$ ist vor der nächsten Verfeinerung verfügbar

```math
R=B-\sum_i c_i.
```

Nur eine Probe mit gebundenen Kosten bis einschließlich $R$ darf starten. Elternrevision und Kind zählen
getrennt.

##### Anker und Wiederaufnahme

Die Verfeinerung bildet die Ranggruppen nach LH-FA-47.a erneut aus den gültigen Ergebnissen. Bei mehr als
fünf unterschiedlichen gerankten Modellen enthält die Ausgabe die ersten fünf. Steht das Kostenminimum in
der Rangfolge hinter Platz fünf, belegt es den fünften Ausgabeplatz. Der Bericht kennzeichnet das Minimum
immer. Ein Abbruch im sechsten Render belässt bereits vollständige Ränge und markiert die Suche als
begrenzt. Die Wiederaufnahme übernimmt die verbrauchten Zähler aus LH-FA-55.a.

##### Kontrollfall 51

**Suche mit disjunkten Teilbudgets**

Ein Auftragsrest von drei Vorwärtsberechnungen erhält zwei Vorschläge mit den Kennungen 20 und 21 sowie
eine Sensitivitätsprobe 22. Der Planer reserviert in dieser Reihenfolge. Eine später eintreffende Antwort
von 20 wird vor der Entscheidung zu 21 verarbeitet. Eine weitere Bewertung erhält gemäß LH-QA-27 keinen Platz.
Bei einem besten Wert 0,04 und einer letzten abgeschlossenen Probe mit 0,05 trägt die Rückgabe weiterhin 0,04.
Der Bericht nennt beide Kennungen und die Budgeterschöpfung. Eine harte Verletzung erzeugt einen
Ablehnungsgrund ohne Austausch des gültigen Modells.

#### LH-FA-52.a — Bewertung der Modellkomplexität

Die Standardstrafe C zählt aktive Stufen plus 0,1 je freiem kontinuierlichem Parameter und 0,1 je aktiver
Quellkomponente. Ein gemeinsam gebundener Freiheitsgrad zählt einmal, feste Werte zählen als fixiert. Der
Bericht enthält die drei Zähler vor der Gewichtung. Bei einem Komplexitätsgewicht von null entfällt der Beitrag.

Im gemeinsamen Vergleich bei sonst identischen Werten erhöht ein zusätzlicher freier Parameter C um 0,1. Ein
zusätzliches aktives Effektmodul mit ausschließlich fixierten Parametern erhöht C um eins. Der Vergleich
nutzt auch bei unterschiedlicher Kandidatenzahl dieselbe Normierung je Profil.

Die Kandidatenprüfung unterscheidet den Rohwert C und den Beitrag $\lambda_C C$. Bei zwei Stufen, einer aktiven
Quellkomponente und einem freien Parameter beträgt $C=2{,}2$. Der Score enthält davon standardmäßig 0,0022.
Ein nachträglich fixierter Parameter ist im Vergleichsprotokoll sichtbar.

##### Komplexitätsbeitrag

Für s aktive Stufen, p freie kontinuierliche Parameter und a aktive Quellkomponenten gilt im Standardprofil

- **Rohwert** C = s + 0,1 · p + 0,1 · a
- **Beitrag zu J** = Komplexitätsgewicht · C gemäß LH-FA-47.a

Die Bindung eines Parameters an eine bereits vorhandene freie Kennung entfernt einen Freiheitsgrad. Für
drei aktive Stufen, vier freie Parameter und zwei aktive Quellkomponenten sinkt dadurch der Rohwert von 3,6
auf 3,5. Bei unveränderter Gewichtung 0,001 sinkt der Beitrag um 0,0001. Jede freie Kennung zählt über die
gesamte Hypothese einmal.

##### Kontrollfall 52

**Gemeinsame Parameter in zwei Stufen**

Ein Modell enthält drei aktive Stufen, zwei Quellkomponenten und vier verschiedene freie Parameterkennungen.
Ein freier Parameter ist mit beiden Kanälen verbunden. Die Gegenrechnung liefert
$C=3+0{,}1\cdot4+0{,}1\cdot2=3{,}6$. Bei Fixierung des gemeinsamen Parameters verbleiben drei freie Werte.
Die Komplexität sinkt auf 3,5 und der gewichtete Standardbeitrag von 0,0036 auf 0,0035.
Bei deaktivierter Komplexitätsstrafe müssen beide Modelle bei ansonsten identischen Termen denselben Score erhalten.
Eine abweichende Freizählerangabe sperrt die Rangbildung nach SPEC-047.

#### LH-FA-53.a — Unsicherheits- und Sensitivitätsanalyse

Der Sensitivitätslauf verschiebt jeden freien Parameter um ±1 % seiner endlichen Bereichsbreite und begrenzt
auf zulässige Werte. An der Grenze bleibt die gültige Richtung. Freie unbeschränkte Parameter nutzen den
dokumentierten Profilschritt. Jede Probe hält die übrigen Parameter fest und berichtet $\Delta J$. Fixierte Werte
erhalten keinen künstlichen Messpunkt. Gleichwertigkeit richtet sich nach LH-QA-26.

##### Einseitige Probe

Für einen beschränkten Parameter $p$ und Grenzen $l,b$ bildet die Suche

```math
h=0{,}01(b-l),\quad p_+=\min(b,p+h),\quad p_-=\max(l,p-h),\quad \Delta J_\pm=J(p_\pm)-J(p).
```

Nur tatsächlich veränderte Positionen zählen. An der Grenze bleibt der gültige Differenzwert einzeln
sichtbar.

##### Ausgabe der Empfindlichkeit

Bei p = 99,5 im Intervall von 0 bis 100 liegen die Proben bei 98,5 und 100. Der Prüfer dividiert für eine
zusätzlich ausgewiesene Steigung jede Scoreänderung durch den tatsächlich genutzten signierten Abstand, hier
−1 und 0,5. Bei Schritt null entfällt die Richtung. Der Sensitivitätslauf verändert den gewählten
Kandidatenstand nicht.

##### Kontrollfall 53

**Einseitiger Störschritt am Rand**

Die Spanne [10,30] ms liefert bei einem Prozent den Schritt 0,2 ms. Am unteren Rand 10 ms ist ausschließlich
die positive Richtung innerhalb der Spanne. Für die Kontrollfunktion mit quadriertem Abstand zu 12 ms und
einer Bezugsskala von 1 ms gilt

```math
J(10)=4,\qquad J(10{,}2)=3{,}24,\qquad \Delta J=-0{,}76.
```

Der Dienst veröffentlicht die geprüfte Richtung, die konkrete Störung und das Vorzeichen der Änderung.
Ein fester Parameter liefert null zulässige Proben mit Grund Fixierung. Eine unzulässige Skala sperrt
die Messung gemäß SPEC-047. Das Modell der angenommenen Revision bleibt unverändert.

#### LH-FA-54.a — Export und Wiederverwendung von Modellannahmen

Beim Profilimport werden Annahmen, Kettenstruktur, Gewichtung, Grenzen, Seeds und Bewertungsprotokoll über
versionierte JSON-Felder zugeordnet. Lokale Referenzen benötigen eine passende Prüfsumme. Für eine andere
Aufnahme werden importierte Beobachtungen von den wirksamen Annahmen getrennt. Wiederholung mit gleicher
Eingabe vergleicht Ränge und Teilwerte nach LH-QA-30.

##### Profilvergleich

Die Wiederverwendung vergleicht aufgelöste Feldwerte beider Profile einschließlich der Versionen

```math
D=\lbrace k:v_{alt}(k)\ne v_{neu}(k)\rbrace.
```

Fehlende Felder tragen eine eigene Markierung. Eine Änderung des Bewertungsprofils trennt die Ranglisten.

##### Änderung einer Annahme

Der Import bildet die Vereinigung aller Schlüssel beider aufgelöster Profile und prüft je Feld Präsenz vor
Gleichheit. Für ein geändertes Intervall vergleicht er beide Enden in derselben Einheit. 10 ms und 0,01 s
sind nach zulässiger Umrechnung gleich. Eine fehlende benötigte Einheit sperrt den gemeinsamen Vergleich.

##### Kontrollfall 54

**Profilrücklesung bei geänderter Eingabe**

Ein Profil enthält ein hartes Delay von 120 ms, ein Suchbudget von acht und die Kennung einer lokalen Ressource.
Bei Übernahme in die Rate 48 kHz entspricht das Delay 5760 Frames. Eine zweite Eingabe mit 96 kHz führt zu
11 520 Frames bei identischer Zeitannahme. Die frühere Modellbewertung bleibt mit ihrer ursprünglichen Quellkennung
verbunden. Der neue Auftrag weist die Zeitvorgabe als Annahme aus.
Eine geänderte Prüfsumme der Pflichtressource sperrt die Profilaktivierung gemäß SPEC-016.
Die Gegenprobe vergleicht zuerst die gebundenen Werte und erst danach die erneut berechneten Ränge.

#### LH-FA-55.a — Manuelle Vorgabe und Einschränkung von Hypothesen

Bibliothek, CLI und YAML bilden Ein- und Ausschlüsse auf denselben Satz harter Bedingungen ab. Nach
Auflösung der Konfigurationspriorität prüft der Planer feste Werte gegen verbleibende Intervalle und
erlaubte Strukturen. Ein vollständig vorgegebener Kandidat erhält eine Gütebewertung mit Herkunft Nutzer.
Ein Konflikt stoppt vor dem ersten Suchschritt.

Für jede Vorgabe speichert der Lauf Parameterpfad, Einheit, wirksamen Wert, Herkunft und Bindungsart. Eine
ausgeschlossene Familie bleibt bei Rangbildung, Sensitivitätsprobe und Verfeinerung ausgeschlossen. Ein
weicher Wunsch darf unter Angabe der Scoreänderung abweichen. Bei festem Delay wird nur der freie Teil der
Kette geschätzt.

##### Bindung manueller Regeln

Für Kandidatenraum $A$, erlaubte Mengen $P_i$ und Verbote $V_j$ berechnet der Plan

```math
A'=(A\cap\bigcap_iP_i)\setminus\bigcup_jV_j.
```

Ohne positive Vorgabe beginnt die Prüfung bei $A$. Eine leere Schnittmenge verhindert jede Bewertung.

##### Vorrang und Konflikt

Der Plan prüft die manuelle Festlegung gegen sämtliche harten Bereiche vor Erzeugung des ersten Fits. Ein
zulässiger Bereich 1 bis 5 mit ausgeschlossener 3 und Vorgabe 3 ergibt null Kandidaten. Der Bericht enthält
die beiden kollidierenden Regeln und null neue Bewertungen. Eine bloße Präferenz kann den Konflikt nicht
auflösen.

Das Prüflabor zählt jedes neue Rendering mit vollständiger Bewertung gegen die Obergrenze des aktiven
Profils. Ein Schritt für zwei Richtungen kostet zwei Bewertungen, wenn beide vollständig ausgeführt werden.
Eine feste Grenze auf dem letzten verbleibenden Platz lässt nur die erste Probe der festgelegten
Reihenfolge zu.

##### Kontrollfall 55

**Vorgaben vor dem ersten Suchschritt**

Der Kontrollauftrag schreibt die Reihenfolge A vor B fest und schränkt den freien Pegel der Stufe B auf
−12 bis 0 dB ein. In einem vereinfachten Prüfraster mit drei Pegeln −12, −6 und 0 dB bleiben genau drei
Parameterbelegungen für AB. Ein zusätzlich fester Pegel −6 dB lässt genau einen Vergleich übrig.
Die Einstellung −18 dB scheitert vor der Suche. Eine weiche Präferenz bei −18 dB erscheint dagegen im
Entscheidungsprotokoll mit dem erreichten Abstand. Die Adapter liefern bei demselben effektiven Profil
dieselbe Anzahl zulässiger Parameterbelegungen und denselben Konfliktpfad.

### Klangquellen und Modulation

#### LH-FA-56.a — Virtuell-analoge Synthese

Das Referenzpatch verbindet Oszillator und Rauschen über einen spannungsgesteuerten Filter mit einem
hüllkurvengesteuerten Verstärker. Pulsweitenmodulation verändert die Schaltposition, Sync setzt die
Folgephase zum Masterereignis zurück. Ringmodulation multipliziert bipolare Signale. Mit deaktivierten
Abweichungen folgt derselbe Ereignisstrom dem idealisierten Profil. Rückkopplung durchläuft die
Graphprüfung.

##### Steuerspannung

Im Oktavprofil setzt die Stimme die Steuerspannung $v$ mit Empfindlichkeit $k$ in Oktaven je Volt um

```math
f=f_{ref}2^{kv},\quad y[n]=e[n]F(g_o o[n]+g_r r[n]).
```

Der Filter erhält die Mischung aus Oszillator und Rauschen. Die Ausgangshüllkurve folgt dem Filter.

##### Arbeitspunkt

Das Referenzpatch rechnet zuerst Tonhöhensteuerung, dann Phasenfortschritt, Quellmischung, Filter und
Verstärker je internem Schritt. Für k = 1 und v = −1 halbiert sich die Referenzfrequenz. Der Oszillator läuft
auch bei geschlossener Ausgangshüllkurve nach der gebundenen Phasenregel weiter. Der Prüfer liest den
Filterzustand vor der Ausgangsstufe.

Für die PWM-Kontrolle setzt der Prüfer die Schwelle pro Auswertungszeitpunkt auf Basisbreite plus LFO mal
Modulationsbetrag und begrenzt sie danach auf die gültigen Pulsweiten. Bei einem Masterumlauf bestimmt der
Bruchteil bis zum Übergang die Restdauer des Folgeoszillators nach Reset. Ein Übergang genau am Frameende
ergibt Restdauer null.

##### Kontrollfall 56

**Signalweg bei abgeschalteter Abweichung**

Die Kontrollstimme nutzt ein gepuffertes Oszillatorsample 0,4 FS, Rauschgain null und einen Tiefpass gemäß
LH-FA-78.a bei einem Viertel der Abtastrate. Der erste Wert des Tiefpasses aus Ruhe ist 0,2 FS.
Ein VCA-Steuerwert von 0,5 liefert unmittelbar 0,1 FS. Bei geschlossenem VCA erscheint null am Ausgang,
während der Filterzustand den Schritt gemäß gebundenem Patch weiterhin verarbeitet.
Bei deaktivierter Streuung muss der Kontrolllauf mit anderer Seedkennung dieselben deterministischen
Stufenwerte ergeben. Eine Rückleitung ohne den vorgeschriebenen Zustandsübergang scheitert gemäß LH-FA-67.a.

#### LH-FA-57.a — Digitale Synthese

Digitale Quellen besitzen eigene Phasen-, Speicher- und Ressourcenprofile. Der Planer verbindet sie über
Ports für Audio, Tonhöhe und Steuerung. Eine einzelne digitale Quelle kann direkt auf den Ausgang rendern.
Beim Kombinieren bleiben Ereignispositionen und Pegel je Quelle nachvollziehbar. Unbekannte Algorithmen
werden mit Modulkennung abgewiesen.

##### Digitale Mischung

Für Quellen mit Startframes $a_i$, Längen $N_i$ und Gewichten $g_i$ berechnet der Plan

```math
y[n]=\sum_{i:a_i\le n\lt a_i+N_i}g_i x_i[n-a_i].
```

Die Summe folgt der Modulkennung. Eine leere Belegung gibt null aus.

##### Zustand je Quelle

Zwei Instanzen derselben Tabelle teilen die unveränderlichen Werte und führen eigene Adressen. Bei
Startpositionen 0 und ½ Periode sowie Schritt ¼ lauten die Folgepositionen ¼ und ¾. Ein Reset der ersten
Instanz lässt die zweite auf ¾. Eine nicht aufgelöste Pflichtquelle verhindert den ersten Render.

##### Kontrollfall 57

**Zwei digitale Quellen mit unterschiedlichem Zustand**

Das Integrationsprofil verbindet eine direkte digitale Quelle bei Pegel 0,25 und einen zweiten gleich
ausgerichteten Zweig bei Pegel −0,125 mit einem Summierer. Bei relativen Gewichten eins und zwei entsteht
null. Der Einzelquellenauftrag liefert 0,25. Die Konfigurationsprobe entfernt den zweiten Zweig vollständig.
Nach dem erneuten Laden bleibt die erste Phase bei demselben Start und derselben Ereignisfolge reproduzierbar.
Eine unbekannte Algorithmuskennung im zweiten gebundenen Zweig verhindert den Patchstart mit SPEC-011,
auch wenn der andere Zweig gültig ist. Ein abschaltbares Zusatzmodell besitzt einen expliziten Status.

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
des Frames und bestimmt dessen Frequenz. Er liest den Wellenformwert an der Phase p[n]. Danach schreibt er die
Phase bis zum Frame n + 1 fort.
Ein Reset setzt die konfigurierte Startphase vor dem Lesen. Ohne Reset gilt die gespeicherte Phase.

```math
y[n] = A[n]\sin(2\pi p[n])
```

```math
p[n+1] = \left(p[n]+\frac{f[n]+f[n+1]}{2f_s}\right)\bmod 1
```

$p[n]$ liegt in $[0,1)$, $A[n]$ ist die lineare Amplitude, $f[n]$ und $f_s$ stehen in Hz.
Die Trapezregel mittelt die Frequenz über das Intervall zwischen beiden Frames. Bei konstanter Frequenz beträgt
der Schritt $f/f_s$. Bei einem Frequenzsprung durch ein Ereignis an Frame $n+1$ steht in der Formel der
linksseitige Grenzwert der Frequenz, der neue Wert wirkt ab diesem Frame.
Eine zweite Stimme besitzt ihren eigenen Zustand.
Bei gleichzeitigem Sync und explizitem Reset auf denselben Zielwert erfolgt genau ein Neustart der Phase.

**Sinusprobe.** Bei 48 kHz, 1000 Hz, Amplitude eins und Startphase null dauert eine Periode 48 Frames.
Ein Reset auf null an Frame 18 unterbricht die erste Periode. Die beiden Spalten verwenden dieselbe Zeitachse.

| Frame | Sinus ohne Reset | Sinus mit Reset bei 18 |
| ----: | ---------------: | ---------------------: |
|     0 |                0 |                      0 |
|    12 |                1 |                      1 |
|    18 |             √2/2 |                      0 |
|    30 |            -√2/2 |                      1 |
|    42 |            -√2/2 |                      0 |
|    48 |                0 |                  -√2/2 |

Ein zweiter Lauf teilt den Block unmittelbar vor Frame 18. Die Folge muss gemäß LH-FA-153.a mit dem
durchgehenden Lauf übereinstimmen. Eine Sync-Flanke auf Frame 18 mit identischem Resetwert liefert
denselben Verlauf wie die explizite Rücksetzung. Die Vergleichsprobe nutzt den Sinus ohne zusätzliche Drift.

**Pulsprobe.** Der ideale Schaltzustand ist für $0\le p\lt w$ positiv und ab $p=w$ negativ.
Bei 480 Hz und 48 kHz umfasst eine Periode genau 100 Frames. Für $w=0{,}1$ sind die Frames 0 bis 9 positiv,
für $w=0{,}9$ die Frames 0 bis 89. Die Prüfung misst die Pulsweite des bandbegrenzten Ausgangs nach LH-QA-31.
Für die Spektralprüfung gilt zusätzlich LH-FA-71.a. Der interne Schaltzustand dient der Flankenprüfung.

##### Auswertung vor Fortschritt

Die Fortschreibung nach dem Lesen speichert den Rest nach Abzug der abgerundeten Gesamtphase. Für 0,9 und
Schritt 0,25 ergibt sich 0,15. Bei negativem Schritt −0,25 ab 0,1 ergibt sich 0,85. FM-Profile lassen
negative Momentanfrequenzen als Phasenrücklauf zu. Eine Begrenzung auf null findet nicht statt. Alle übrigen
Quellprofile weisen eine negative Frequenz mit SPEC-011 ab. Die Tabellenwahl benutzt den Betrag der
tatsächlichen Frequenz.

Für die neutrale Kleinprobe mit Phase p zwischen null und eins sind Sägezahn, Dreieck und Puls vor der
Bandbegrenzung 2p − 1, 1 − 4 · abs(p − ½) und je nach p unterhalb der Pulsbreite +1 oder sonst −1. Die
Gegenrechnung der bandbegrenzten Ausgabe nutzt die komplexen Koeffizienten aus LH-FA-71.a. Die Profilphase
und das Vorzeichen werden vor dem Abgleich gebunden.

##### Kontrollfall 58

**Grenzposition der Reset-Flanke**

Die Gleichheitsprobe setzt die Pulsweite auf 0,5 und die normierte Startphase exakt auf 0,5.
Im ersten Frame ist der ideale Schaltzustand negativ. Bei einer gleichzeitigen Rücksetzung auf null greift
der positive Zweig bereits am ersten Frame. Der Spektralprüfer bewertet die nachfolgende Bandbegrenzung separat.
Bei 48 kHz und 440 Hz trägt der Phasenzähler nach 120 Frameabständen genau 1,1 Perioden vor Modulo.
Die gemeldete Restphase beträgt 0,1 Perioden. Eine Blockteilung bei 119 darf die Restphase nicht löschen.
Eine Frequenz auf der Nyquistgrenze sperrt das stationäre Referenzprofil vor dem ersten Schritt.

#### LH-FA-59.a — AM, FM, PM und Ringmodulation

##### Amplituden-, Ring-, Frequenz- und Phasenmodulation

```math
y_{\mathrm{AM}} = (1+D m)\,x,\qquad y_{\mathrm{Ring}} = m\,x
```

```math
f_{\mathrm{FM}} = f + \Delta f\,m,\qquad \varphi_{\mathrm{PM}} = \varphi + I m
```

Der normierte Modulator $m$ verändert den Träger $x$ mit Tiefe $D$. FM integriert die Frequenz mit Hub
$\Delta f$ in Hz. PM nutzt den Index $I$ in Radiant. Kaskaden verwenden den berechneten
Operatorausgang als Folgemodulator. Bei Modulationsfrequenz null entfällt die Division für den FM-Index. Die
Referenz vergleicht Seitenbänder und Zeitverlauf gemäß LH-QA-32.

##### Unabhängige Produktprobe

Das Labor prüft den Ringpfad mit zwei Einheitscosinussen auf kohärentem Raster. Die Produktidentität liefert
je 0,5 Spitzenamplitude bei Differenz und Summe, sofern beide Linien verschieden und innerhalb des Messbands
liegen. Beim reinen Ringversuch entfällt die Trägerlinie. Die FM-Gegenprobe integriert die Abweichung in Hz mit
der Trapezregel aus LH-FA-58.a.

**FM-Probe.** Träger 1000 Hz, Modulator 500 Hz und Index 5 ergeben einen Hub von 2500 Hz und Momentanfrequenzen
von −1500 bis 3500 Hz. Bei 48 kHz ohne Oversampling erreicht die Trapezregel gegenüber der analytischen Phase
E ≈ 8,6 · 10⁻⁷. Die Grenze aus LH-QA-32 bleibt damit eingehalten.

Die Gegenprobe für den sinusförmigen FM-Pfad verwendet den Index aus Spitzenhub in Hz geteilt durch
Modulationsfrequenz in Hz. Für Modulationswert cos(2π · r · t) folgt ein additiver Phasenterm Index mal
sin(2π · r · t). Der Integraltest arbeitet mit kontinuierlicher Referenzzeit. Bei Rate null gilt unmittelbar
die konstante Frequenzverschiebung.

Für das FM-Gegenprofil bei Frequenz null des Modulators ist die Abweichung gleich Spitzenhub mal konstantem
Modulatorwert. Im PM-Gegenprofil verändert derselbe konstante Eingang nur den Startwinkel. Der Prüfer
differenziert die ausgepackte Phase nach dem ersten Schritt zur Trennung beider Fälle.

##### Kontrollfall 59

**Konstante Modulation mit verschiedenen Einheiten**

Bei Trägerwert 0,4, Modulator 0,5 und Tiefe 0,6 folgt für AM der Wert 0,52. Ringmodulation liefert 0,2.
Eine positive Frequenzabweichung mit 200 Hz Hub ergibt bei demselben Modulatorwert 100 Hz zusätzlichen
Frequenzbeitrag. Bei Phasenindex 0,6 Radiant beträgt der Phasenversatz 0,3 Radiant.
Das Modul integriert die Änderung der Frequenz über die tatsächlich gültigen Teilframes.
Bei Tiefe, Hub und Index null bleibt der jeweilige Träger unverändert.
Eine Verbindung von einem Hertz-Port an ein Phasenziel ohne Umrechnung sperrt die Planung.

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

```math
f_j[n] = f_0[n] r_j 2^{d_j/1200}
```

```math
x_c[n] = \sum_j w_{j,c} A_j[n]\sin(2\pi p_j[n]).
```

Die Phase folgt LH-FA-58.a mit der jeweiligen Teiltonfrequenz. Ein stumm geschalteter laufender Teilton
führt die Phase weiter. Das Entfernen und erneute Anlegen einer Komponente startet eine neue Instanz.
Das Profil meldet für unterdrückte Teiltöne ihre Kennung, Sollfrequenz und aktive Bandgrenze.

**Summenprobe.** Eine Stimme bei 48 kHz hat Grundfrequenz 1000 Hz, Verhältnisse eins und zwei,
Startphasen null, Amplituden 0,5 und 0,25, Kanalgewichte eins sowie Centversatz null.
Bei Frame 6 ist die Summe $\sqrt{2}/4+1/4$, also rund 0,60355339. Bei Frame 12 beträgt sie 0,5.
Der Kontrolllauf mit nur dem zweiten Teilton ergibt bei Frame 6 genau 0,25 und bei Frame 12 null.
Der Vergleich erfolgt vor der subtraktiven Stufe. Die nachgeschaltete Prüfung verwendet denselben Block
als Eingang des separat initialisierten Filters aus LH-FA-64.a.

##### Teiltonenergie

Für orthogonale innere Rasterlinien mit Spitzenamplituden 0,6 und 0,8 ergibt sich (0,36 + 0,64) / 2 = 0,5 als
mittlere Leistung. Gleichfrequente Anteile werden vor dem Quadrieren komplex addiert. Die subtraktive
Gegenprobe multipliziert jede Linienamplitude mit dem Betrag der linearen Filterantwort.

Für festes Frequenzraster ohne Drift erzeugt der Prüfer je Teilton die komplexe Amplitude aus Pegel mal
Einheitszeiger der Anfangsphase. Er summiert diese Werte je gleicher Frequenz und rendert den Realteil der
fortgeschriebenen Summe. Beim Wechsel von Sinus auf Cosinus als Bezug subtrahiert er π/2 vom Startwinkel der
Sinusquelle.

##### Kontrollfall 60

**Teiltonzahl bei unzureichendem Frequenzband**

Bei einer Grundfrequenz von 1000 Hz und einer Rate von 48 kHz sind ganzzahlige Ordnungen eins bis 23
streng unter Nyquist. Eine deklarierte Liste mit 32 Teiltönen enthält somit neun Positionen an oder über
der Grenze. Der Auftrag kennzeichnet alle neun Kennungen samt Bandentscheidung und behält die 23 nutzbaren.
Eine zweite Probe bei 500 Hz erlaubt die vollen 32 Ordnungen. Der Abnahmevergleich prüft das zugehörige
Antialiasprofil nach LH-QA-40 unabhängig von der Kapazität. Bei einem zu kleinen Komponentenbudget bleibt
die ursprüngliche Liste im Eingabedokument erhalten.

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

```math
q = L(p-\lfloor p\rfloor),\qquad j =\lfloor q\rfloor,\qquad a = q-j
```

```math
i = \lfloor u\rfloor,\qquad i' =\min(i+1,K-1),\qquad b =u-i
```

```math
v_i = (1-a)T_i[j]+aT_i[(j+1)\bmod L]
```

```math
y = (1-b)v_i+bv_{i'}
```

Beide Tabellen verwenden für $v_i$ und $v_{i'}$ dieselbe Phase. Nur die Sampleadresse läuft zyklisch.
Bei der Tabellenwahl endet der Weg an der letzten Tabelle. Der Renderer prüft die Adressen vor dem Zugriff.
Jeder Kanal verarbeitet die vom Patch deklarierte Zuordnung der Monotabellen.

**Randprobe.** Zwei Tabellen der Länge 256 enthalten an Index 255 und 0 die Paare (−1, 1) und (0,5, 0).
Bei Phase 255,5/256 liefert die erste Tabelle null und die zweite 0,25. Bei Tabellenposition 0,25
beträgt das Ergebnis 0,0625. Bei Position eins liefert der Pfad exakt 0,25. Ein Phasenwechsel auf eins
führt zurück zu Index null. Die Probe vergleicht den Tabellenleser vor der nachgeschalteten Bandbegrenzung.

##### Tabellennaht

Für Länge 256 und Adresse 255,75 lauten die Gewichte 0,25 für Position 255 und 0,75 für Position 0. Bei zwei
Tabellen interpoliert der Renderer zuerst je Tabelle periodisch und anschließend zwischen beiden Ergebnissen.
Der Tabellenindex am letzten erlaubten Rand bleibt fest. Fehlende Nachbartabellen außerhalb der Bank
entfallen.

Bei einer Periodentabelle mit K Einträgen liegt die erste Harmonische bei Index eins der vollständigen DFT.
Für eine gebundene obere Wiedergabefrequenz f entfernt das unabhängige Sollprofil vor der
Rücktransformation alle Harmonischen j mit j · f ab der halben internen Rate samt Spiegelposition. Der
überlappende Bereich beider Tabellen muss gemeinsam zulässig sein.

##### Kontrollfall 61

**Exklusiver Tabellenrand**

Eine Bank mit einer einzigen Tabelle der Länge 256 hat genau 256 gültige adressierbare Positionen.
Phase 0,25 liegt bei Index 64. Bei einer Phase von −0,25 greift nach zyklischer Reduktion Index 192.
Die Tabellenauswahl bleibt in beiden Fällen auf null. Die unabhängige Randprobe mit 64 Tabellen verwendet
die Tabellenposition 63 als gültigen Endwert. Eine zusätzliche Position oberhalb 63 verletzt die Bindung.
Bei einem nicht endlichen Tabellenwert nennt die Planung Tabellen- und Sampleindex, bevor die Bank aktiv wird.

#### LH-FA-62.a — Sample-basierte und granulare Synthese

Ein gebrochener Lesezeiger berücksichtigt Tonverhältnis und Quellrate. Loopintervalle sind halboffen und
werden vor dem ersten Zugriff geprüft. Außerhalb eines einmalig gespielten Samples endet die Quelle. Bei
Granularbetrieb bestimmt der Seed die Variation je Korn. Start, Fenster, Dauer und Pitch werden je Korn
fixiert.

Das Referenzprofil akzeptiert 5 bis 200 ms und 1 bis 50 Körner/s je Stimme einschließlich der Grenzen.

##### Start und exklusives Ende eines Korns

```math
s_j = t + R\left(\frac{j f_s}{r}\right)
```

```math
e_j = t + R\left(\frac{j f_s}{r}+\frac{D_{\mathrm{ms}} f_s}{1000}\right)
```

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

##### Kornüberdeckung

Für alle am aktuellen Frame gültigen Körner bildet der Prüfer die Summe aus Fensterwert mal interpoliertem
Sample mal Korngain in Startreihenfolge. Bei zwei Beiträgen 0,5 · 0,8 und 0,25 · (−0,4) ergibt sich 0,3.
Außerhalb eines Loops begrenzt das Profil die Adressierung auf gültige Ressourcenframes und die erklärte
Randfortsetzung.

Bei konstanter Dichte ρ liegen die Kornstarts im Prüfprofil bei R(j · fₛ / ρ) relativ zum Trigger. Das
Fenster der Länge L > 1 lautet 0,5 − 0,5 · cos(2π · n / (L − 1)) auf 0 bis L − 1. Bei 20 Körnern je Sekunde
und 100 ms Länge beträgt die Schrittweite die halbe Kornlänge. Die Referenz prüft den letzten auslaufenden
Anteil separat.

Bei periodischer Interpolation im Intervall [l,h) mit positiver Länge L = h − l setzt der Prüfer die Adresse
nach Erreichen der Schleife auf l + d − L · abgerundet(d / L) mit d = Adresse − l. Für l = 4, h = 8 und
Adresse 9,5 liest er an Position 5,5. Der rechte Interpolationsnachbar an Position 7,5 ist 4.

##### Kontrollfall 62

**Schleifenende bei gebrochenem Schritt**

Eine Schleife [2,6) enthält vier gültige Lesepositionen. Bei Position 5,75 nutzt die lineare Interpolation
im Loop die Werte an Position 5 und 2. Die Gewichte betragen 0,25 und 0,75. Bei einem Schritt von 1,5
liegt der Folgezeiger nach Reduktion bei 3,25. Ein Schritt um neun Frames ab Position 2 endet bei Position 3.
Der Dienst reduziert über die ganze Looplänge auch bei mehreren übersprungenen Umläufen.

Im einmaligen Modus darf dieselbe Position keinen Wert aus dem Schleifenanfang beziehen.
Die leere Schleife [6,6) sperrt die Bindung vor der Speicherprüfung. Ein identischer Trigger an einer neuen
Blockgrenze übernimmt die Kornregel aus LH-FA-62.a auf derselben absoluten Zeitachse.

#### LH-FA-63.a — Physical Modeling, Waveguide- und Modalsynthese

Saite und Luftsäule verwenden verzögerte hin- und rücklaufende Wellen mit profilierten Reflexionsvorzeichen
und Dämpfung. Die effektive Umlaufphase enthält die Filterlaufzeit. Das Modalmodell summiert angeregte
gedämpfte Resonatoren. Nullzustand ohne Anregung bleibt still. Ungültige Laufzeiten und instabile Kopplungen
scheitern vor Aktivierung. Resonanzen und Abklingzeit werden nach LH-QA-35 getrennt gemessen.

##### Moden und Umlauf

Bei gesamter Umlaufzeit $T$ und Reflexionsprodukt $g$ des verzögerten Pfads gilt für die Betragsabnahme

```math
A_k=A_0|g|^k,\qquad T_{60}=-3T/\log_{10}|g|.
```

Die Abklingformel gilt für Beträge zwischen null und eins. Null beendet den Umlauf, eins hält den Betrag.

##### Diskrete Modalsumme

Je Mode mit T₆₀ und Frequenz f berechnet der Prüfer den Radius gemäß LH-FA-64.a. Er skaliert den Eingang je
Mode mit dem Anregungsgewicht und summiert die Zustände mit den Abnahmegewichten. Für die Saite löst er die
Phasensumme aus Laufstrecke, Reflexionen und Dämpfungsfilter auf ein ganzzahliges Vielfaches von 2π. Bei
Phasendrehung π im Umlauf verschiebt sich das Raster um eine halbe Ordnung.

Für die diskrete Mode j mit Resonanzfrequenz fⱼ, positiver T₆₀ und Rate fₛ ist der Radius 10 hoch (−3 / (T₆₀
· fₛ)). Das Resonanzpaar folgt der Rekursion aus LH-FA-64.a. Für die Delayline zerlegt der Prüfer die
gewünschte Periodenlänge in ganze Frames und einen Bruchteil. Er zieht die Phasenlaufzeit der gebundenen
Filter am Sollton vor dieser Zerlegung ab.

Bei reeller Modalanregung mit Gewicht eins und stationärem Parameterstand erhält der direkte Prüfer für
Impulsantwortindex k den Wert Radius hoch k mal sin((k + 1) · θ) / sin(θ) mit θ = 2π · f / fₛ. Die
Gleichung folgt aus den beiden konjugierten Polen und setzt 0 < θ < π voraus.

##### Kontrollfall 63

**Umlaufdämpfung einer Resonanz**

Der technische Kleinsignalfall besitzt eine effektive Umlauflänge von 240 Frames bei 48 kHz.
Die Resonanzgrundfrequenz beträgt 200 Hz. Bei reinem Amplitudenfaktor 0,5 je Umlauf besitzt die zweite
Rückkehr den Faktor 0,25. Nach zehn Umläufen verbleiben rund 0,00097656 der Anfangsamplitude.
Der Kontrollfall ohne Dispersionsfilter erreicht damit rund −60,206 dB in 50 ms.

Bei einer zusätzlichen Phasenlaufzeit von vier Frames am Sollton reduziert die Referenz den ganzzahligen Leitungsanteil
auf 236 Frames. Eine kürzere gewünschte Gesamtlaufzeit als die unvermeidbare Filterlaufzeit lässt sich in
diesem Profil nicht binden. Die Ablehnung erfolgt vor Aktivierung der betreffenden Stimme.

#### LH-FA-64.a — Modulare Filter und Resonatoren

Das Filterprofil unterscheidet linearen Betrieb, Sättigung und Selbstoszillation. Tiefpass, Hochpass,
Bandpass, Notch und Allpass besitzen typbezogene Referenzpunkte. Eine Resonatorbank summiert einzeln
gewichtete Zweige. Das Zustandsmodell speichert Historien je Stimme und Kanal. Ungültige Güte und
unzulässige Grenzfrequenzen werden vor der Koeffizientenbildung erkannt.

##### Polpaar

Ein Resonator mit Mittenfrequenz $f$ und Abklingzeit $T$ verwendet im linearen Kontrollprofil

```math
r=10^{-3/(Tf_s)},\quad y_n=x_n+2r\cos(2\pi f/f_s)y_{n-1}-r^2y_{n-2}.
```

Beide Speicher starten bei null. Positive endliche Zeiten ergeben Pole innerhalb des Einheitskreises.

##### Frequenzbindung

Das Kontrollprofil bildet für jede Sektion die Antwort aus LH-FA-94.a am Sollwinkel und normiert einen
verlangten Referenzbetrag durch Multiplikation aller Zählerkoeffizienten mit Zielbetrag durch Istbetrag. Bei
Istbetrag null und positivem Ziel scheitert die Bindung. Das Nachmessen umfasst die komplette Kaskade
einschließlich der Resonanzstufe.

##### Kontrollfall 64

**Moduskontrolle an den beiden Spektralgrenzen**

Der Kontrollpfad nutzt den linearen Zustand einer auf null gesetzten Instanz. Für den Tiefpass bei DC gilt
Betrag eins. Beim Hochpass gilt an derselben Stelle null. Der Prüfer wiederholt die Probe am oberen Endpunkt
der diskreten Achse mit vertauschten Sollbeträgen im linearen RC-Profil.
Bei einem vorgegebenen Notch prüft er zusätzlich das Zentrum und zwei deklarierte seitliche Positionen.
Eine Änderung des Ausgabeabgriffs zwischen zwei Frames übernimmt die Integratorzustände gemäß LH-FA-83.a.
Eine Güte null wird vor der Division und vor Veröffentlichung neuer Koeffizienten zurückgewiesen.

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

```math
D = R(T f_s)
```

```math
g[n_0+j] =
\begin{cases}
b & D=0,\ j=0 \\ a+(b-a)\dfrac{j}{D} & D>0,\ 0\le j\le D
\end{cases}
```

Der Zielframe gehört zugleich zum Beginn des nächsten Segments. Die Ausführung verarbeitet alle unmittelbar
folgenden Nullzeitsegmente vor der Ausgabe desselben Frames. Pro Frame wird genau ein Pegel veröffentlicht.
Bei Attack und Decay null gilt deshalb bereits am Triggerframe der Sustain-Pegel.

| Ereignis                                              | Übergang im Referenzprofil                                                             |
| ----------------------------------------------------- | -------------------------------------------------------------------------------------- |
| Note-on aus Ruhe                                      | Attack beginnt bei null und führt zum Pegel eins.                                      |
| Ende Attack bei offenem Gate                          | Decay führt von eins zum Sustain-Pegel.                                                |
| Ende Decay bei offenem Gate                           | Sustain hält den Zielpegel, auch wenn dieser null ist.                                 |
| Wirksames Note-off während Attack, Decay oder Sustain | Release beginnt am erreichten Pegel. Die Pedalbindung folgt LH-FA-68.a.                |
| Retrigger derselben Stimme während Release            | Der Renderer verwirft das bisherige Segmentende und startet Attack am aktuellen Pegel. |
| Neue Release-Dauer während Release                    | Ab dem Änderungsframe führt die neue volle Dauer vom aktuellen Pegel nach null.        |
| Ende Release                                          | Der Pegel ist exakt null. Die Hüllkurve wechselt in Ruhe.                              |

Ein Sustain-Pegel null bei gehaltenem Gate und eine abgeschlossene Freigabe besitzen verschiedene Zustände.
Ein Reset löscht Gate, Segmenthistorie und offene Zielposition. Der Wiedereinstieg aus einem Snapshot
übernimmt Segment und Position gemäß LH-FA-152.a. Der Test vergleicht den normierten Steuerwert vor dem
Verstärker, damit ein Nulldurchgang des Trägers den Fehler der Hüllkurve nicht verdeckt.

**Referenzlauf bei 48 kHz.** Attack und Decay dauern jeweils 5 ms, Release dauert 10 ms.
Der Sustain-Pegel ist 0,75. Die Freigabe beginnt an Frame 960 bei inaktivem Haltepedal.
Jede Variante startet mit demselben Verlauf bis unmittelbar vor dem zweiten Ereignis an Frame 1056.

| Variante                         | Frame | Sollpegel | Begründung                            |
| -------------------------------- | ----: | --------: | ------------------------------------- |
| Gemeinsam                        |     0 |         0 | Beginn der Attack-Phase               |
| Gemeinsam                        |   120 |       0,5 | Halbe Attack-Dauer                    |
| Gemeinsam                        |   240 |         1 | Übergang zum Decay                    |
| Gemeinsam                        |   480 |      0,75 | Beginn Sustain                        |
| Gemeinsam                        |   960 |      0,75 | Beginn Release                        |
| Gemeinsam                        |  1056 |       0,6 | 96 von 480 Release-Frames verstrichen |
| Ohne Änderung                    |  1440 |         0 | Ende der ursprünglichen Freigabe      |
| Retrigger bei 1056               |  1176 |       0,8 | Hälfte des Wegs von 0,6 nach eins     |
| Retrigger bei 1056               |  1296 |         1 | Erneuter Attack abgeschlossen         |
| Neue Release-Dauer 5 ms bei 1056 |  1176 |       0,3 | Hälfte des Wegs von 0,6 nach null     |
| Neue Release-Dauer 5 ms bei 1056 |  1296 |         0 | Ende der verkürzten Freigabe          |

**Gegenproben nach LH-QA-36.** Bei einem Note-off auf Frame 120 startet Release am Pegel 0,5.
Nach 240 weiteren Frames beträgt er 0,25. Bei Release null fällt er bereits auf Frame 120 auf null.
Bei Attack null und positivem Decay beginnt der Triggerframe bei eins. Bei Sustain null erreicht der
Verlauf an Frame 480 den Wert null und hält ihn bis zum nächsten Ereignis.

Der Prüfer wiederholt alle Varianten mit 128, 1024 und 8192 Frames je Block und einer zusätzlichen Teilung
direkt vor Frame 1056. Er vergleicht die Segmentgrenzen und den maximalen absoluten Pegelfehler getrennt
nach LH-QA-36. Der Ereignisverlauf muss blockunabhängig bleiben. Die Gegenproben ergänzen die geforderten
Referenzgruppen für Modulationsgeneratoren und Matrix.

##### Segmentwechsel

Am Zielframe schließt der Generator zuerst alle fälligen Nullsegmente in Profilreihenfolge ab. Bei Attack
null und Decay null erscheint direkt der Sustainwert. Ein Release vom Wert 0,6 über drei Schritte liefert
linear 0,4, 0,2 und 0. Die Stimme wird erst nach der letzten erforderlichen Zustandsauswertung frei.

Der gebundene LFO-Probezweig verwendet die Phasenachse aus LH-FA-58.a und wechselt bei Sample-and-Hold den
Zufallswert nur beim Periodenübertritt. Ein Schrittraster mit M Werten liest Index abgerundet(M · p) für
normierte Phase p unter eins. Für p = ½ und acht Werten erscheint Index vier.

##### Kontrollfall 65

**Zeitraster der LFO- und Step-Quelle**

Ein LFO bei 0,01 Hz benötigt für drei Perioden 300 Sekunden und bei 48 kHz genau 14 400 000 Frameabstände.
Bei 20 Hz dauert die entsprechende Probe 7200 Frameabstände. Die Messung bindet Startphase und Sampleposition,
damit ein Restblock keine zusätzliche Periode vortäuscht. Eine Step-Folge mit Startpositionen 0, 4 und 7 und
Werten 0,25, 0,75 und 0 hält die ersten vier Frames auf 0,25 und die nächsten drei auf 0,75.
Der erste Frame nach dem zweiten Wechsel liefert null. Eine Reihenfolge 0, 7, 4 scheitert vor Aktivierung.

#### LH-FA-66.a — Modulationsmatrix

Jede der mindestens 32 Verbindungen transformiert ihre Quelle nach Polarität, Skalierung und Offset und
multipliziert den Beitrag mit Amount. Die Matrix summiert in Verbindungsreihenfolge zum Basiswert in der
Zieleinheit und prüft dann den Bereich. Null-Amount trägt exakt null bei. Ratenübergänge führen ihren
Zeitbezug mit. Fehlende Ziele und inkompatible Einheiten verhindern die Aktivierung.

##### Beitragssumme

Nach Polaritätsabbildung $P_i$ summiert das lineare Kontrollprofil alle Verbindungen eines Ziels

```math
v=\mathrm{clip}(v_0+\sum_i d_i\,(s_i P_i(x_i)+o_i),l,b).
```

Skalierung $s_i$ und Offset $o_i$ wirken vor dem Amount $d_i$. Ohne Vorgabe gelten eins und null.
Die Begrenzung erfolgt nach der Summe. Gegenläufige gleich große Beiträge lassen den Basiswert bestehen.

##### Reihenfolge der Abbildung

Für bipolaren Eingang x setzt das unipolare Kontrollprofil u = (x + 1) / 2. Invertierung liefert 1 − u. Bei x
= −0,5 und Tiefe 4 beträgt der invertierte Beitrag 3. Das Ziel erhält die Summe in seiner Modulationseinheit.
Ein Ziel in Oktaven wandelt erst danach gemäß LH-FA-85.a in Hz um.

##### Kontrollfall 66

**Offset und Amount in derselben Verbindung**

Eine unipolare Quelle mit Wert 0,25 und invertierter Polarität liefert 0,75 gemäß LH-FA-85.a.
Mit Skalierung zwei und Offset −0,5 beträgt die transformierte Größe eins. Amount 0,25 addiert
0,25 zur Basis. Eine zweite Verbindung mit Amount null und zulässigem Ziel liefert exakt null Beitrag.
Bei Basispunkt 0,5 entsteht 0,75. Die Prüfung erwartet denselben Gesamtwert mit 30 weiteren neutralen
Verbindungen. Ein unbekanntes Ziel an Verbindung 32 verhindert den Start selbst bei Null-Amount.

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

##### Signalreihenfolge

Für unmittelbare Vorgänger $D(v)$ nach Abtrennung der Speicherpfade gilt die Auswertungsstufe

```math
s(v)=1+\max_{u\in D(v)}s(u).
```

Quellen beginnen bei null. Der Renderer liest alte Speicher vor dem Schritt und schreibt neue erst nach der
Auswertung.

##### Kausaler Zyklus

Nach Entfernen der Kanten mit mindestens einem Frame Speicher berechnet der Plan die Zahl der unmittelbaren
Eingänge je Knoten. Jede erledigte Quelle vermindert die Zähler ihrer Nachfolger um eins. Bei A → B → A ohne
Speicher bleiben beide Zähler eins. Ein Speicher zwischen B und A ermöglicht die Folge Lesen, A, B,
Schreiben.

##### Kontrollfall 67

**Minimale Rückführung und Erhalt der Historie**

Der Kontrollgraph speist die Hälfte seines um einen Frame verzögerten Ausgangs zum Eingang zurück.
Bei einem Einzelimpuls und leerem Anfangszustand liefert er folgenden Sollverlauf.

```math
y[n]=x[n]+0{,}5\,y[n-1],\qquad (y[0],y[1],y[2],y[3])=(1,0{,}5,0{,}25,0{,}125).
```

Eine äußere Übergabe in zwei Blöcken zu je zwei Frames startet den zweiten Block mit 0,25.
Eine ungepufferte Selbstkante bleibt für die Planung auch bei gerade auf null gesetzter Matrixwirkung
eine zu prüfende Abhängigkeit. Ein algebraischer Zyklus mit unmittelbar wirksamer Rückführung verletzt
die Freigabe. Ein unverbundener multiplikativer Faktor liefert den Neutralwert eins gemäß SPEC-048.

#### LH-FA-68.a — Polyphone Stimmenverwaltung

Für mindestens 16 Stimmen im Referenzpatch vergibt die Verwaltung fortlaufende Voice-IDs. Bei gleichen Noten
löst Note-off die älteste noch gedrückte Stimme desselben Kanals und Tons. Sustain verschiebt die Freigabe
bis zum Pedalende. Bei voller Belegung ersetzt das Referenzprofil die älteste freigegebene, sonst die
älteste aktive Stimme mit Meldung. Der Stimmenersatz setzt freigebbare Plätze innerhalb des Stimmenlimits voraus.
Eine Unisongruppe mit mehr Unterstimmen als das gesamte Limit scheitert nach SPEC-048 bereits in der Planung.
Mono-Legato verwendet die folgende Regel.

##### Einstimmiger Betrieb mit Legato

Der Mono-Modus besitzt genau eine Stimme und eine geordnete Liste der gedrückten Tasten. Die zuletzt gedrückte
Taste bestimmt die Tonhöhe. Das Profil wählt Legato oder Retrigger als Verhalten bei überlappenden Tasten.

| Ereignis                                              | Legato                                                   | Retrigger                                                 |
| ----------------------------------------------------- | -------------------------------------------------------- | --------------------------------------------------------- |
| Erste Taste ohne gehaltene Stimme                     | Tonhöhe setzen, Hüllkurve neu starten                    | Wie Legato                                                |
| Weitere Taste bei gedrückter Taste                    | Tonhöhe wechseln, Hüllkurve und Phase fortführen         | Tonhöhe wechseln, Attack am aktuellen Pegel starten       |
| Klingende Taste losgelassen, weitere Tasten gedrückt  | Rückkehr zur jüngsten gedrückten Taste ohne Neustart     | Rückkehr zur jüngsten gedrückten Taste mit neuem Attack   |
| Andere gedrückte Taste losgelassen                    | Taste aus der Liste nehmen, Klang unverändert            | Wie Legato                                                |
| Letzte Taste losgelassen                              | Release am aktuellen Pegel, bei Pedal erst am Pedalende  | Wie Legato                                                |
| Neue Taste während Pedal oder Release                 | Hüllkurve startet am aktuellen Pegel neu                 | Wie Legato                                                |

Ein aktives Portamento nach LH-FA-133.a bestimmt den Weg zur neuen Tonhöhe. Drückt der Spieler C, hält es,
drückt D und lässt D los, klingt wieder C. Im Legato-Profil entsteht dabei genau ein Attack, im
Retrigger-Profil entstehen drei. Erst das Loslassen von C startet den Release.

##### Stimmenbestand im polyphonen Betrieb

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

| Zustand vor dem Ereignis | Ereignis                                                | Wirkung auf Bindung und Klang                                                          |
| ------------------------ | ------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| Frei                     | Note-on mit Velocity größer null                        | Kleinster freier Slot, neue Voice-ID, neue Gate- und Filterzustände                    |
| Taste gedrückt           | Note-off bei Pedal unten                                | Anschlag aus der Tastenliste nehmen und Stimme als pedalgehalten markieren             |
| Pedalgehalten            | Pedal oben                                              | Alle betroffenen freigegebenen Tasten nach aufsteigender Voice-ID in Release versetzen |
| Release                  | Ende der Freigabe ohne weitere deklarierte Nachlaufzeit | Slot und private Historien freigeben, gemeinsame Effektzustände fortführen             |
| Ersetzte gedrückte Taste | Note-off ohne Kennung für den vordersten Platzhalter    | Platzhalter verbrauchen und den schon gemeldeten Ersatz zuordnen                       |
| Unbekannte Taste         | Note-off ohne Eintrag                                   | Diagnose mit Zeit, Kanal und Ton ausgeben, fremde aktive Stimmen erhalten              |

Die Auswahl innerhalb der Release-Gruppe vergleicht den Beginn der Freigabe. Innerhalb der gehaltenen
Gruppe zählt der ursprüngliche Triggerframe einschließlich pedalgehaltener Stimmen. Ein freier Slot besitzt
keinen Anspruch auf Wiederverwendung einer alten Voice-ID. Die Blockgröße beeinflusst weder das Alter
noch den Tie-Break. Die Anzahl offener Anschläge einschließlich Platzhalter unterliegt dem Ereignisbudget.
Bei Ausschöpfung beendet die Steuerung die Aufnahme weiterer Noten kontrolliert gemäß SPEC-014.
Reset und All Sound Off leeren die betroffenen Zuordnungen zusammen mit den Stimmen.

**Doppelte Note bei voller Belegung.** Das Prüfpatch enthält 16 Slots, deaktiviertes Pedal und eine
Release-Zeit von zehn Millisekunden. Bei 48 kHz ergibt sich folgende auftragslokale Folge.

|    Frame | Eingabe auf Kanal 1                     | Kontrolle nach dem Ereignis                                                     |
| -------: | --------------------------------------- | ------------------------------------------------------------------------------- |
|        0 | Note-on 60, Anschlag A                  | Voice-ID 1 im ersten Slot                                                       |
|        1 | Note-on 60, Anschlag B                  | Voice-ID 2 im zweiten Slot                                                      |
| 2 bis 15 | Je ein Note-on für 61 bis 74            | Alle 16 Slots belegt                                                            |
|       16 | Note-on 75                              | Voice-ID 17 übernimmt Slot eins. Der alte Eintrag A bleibt als Platzhalter.     |
|       17 | Note-off 60 ohne Kennung                | Nur der Platzhalter A verschwindet. B bleibt gedrückt.                          |
|       18 | Note-off 60 ohne Kennung                | B beginnt Release. Die Stimme für 75 bleibt aktiv.                              |
|       19 | Note-on 76                              | Die freigegebene Stimme B weicht Voice-ID 18. Ihre frühere Freigabe endet hier. |
|       20 | Freigabe mit expliziter alter Kennung B | Keine Veränderung der Stimmen 17 und 18                                         |

Bei einem zweiten Lauf mit Pedal unten an Frame 18 bleibt B pedalgehalten. Die Ersatzentscheidung an
Frame 19 folgt deshalb der Altersregel für gehaltene Stimmen. Eine eigene Gegenprobe setzt einen anderen
Slot bereits vor Frame 18 in Release. Dieser Slot hat dann Vorrang vor B.
Die Wiederaufnahme nach einem Snapshot direkt vor Frame 17 muss die Platzhalter und die nächste Voice-ID
erhalten. Ohne diese Historie würde derselbe erste Note-off nach dem Import die falsche Stimme freigeben.

##### Ersatzrang

Bei Vollbelegung minimiert die Verwaltung lexikografisch nach Freigabeklasse und Alter

```math
k_i=(\mathbf1_{aktiv},t_i,ID_i).
```

Für freigegebene Stimmen zählt der Freigabeframe, sonst der Startframe. Die kleinere Kennung löst
Gleichstand.

##### Ereignis nach Ersatz

Beim Ersetzen entfernt der Plan die alte Voice-ID aus allen Pedal- und Freigabelisten und ordnet die neue ID
dem neuen Ereignis zu. Ein verspäteter adressierter Abschluss der alten ID trifft keine neue Stimme. Bei
gleichen Startframes entscheidet die aufsteigende ID. Vor dem ersten neuen Wert gilt der Reset des
Stimmprofils.

##### Kontrollfall 68

**Stimmenalter bei identischem Startframe**

Vier freie Slots erhalten vier auf denselben Frame datierte Anschläge mit verschiedenen Eingangskennungen.
Das Belegungsprotokoll weist die aufsteigenden Voice-IDs 1 bis 4 aus. Im Gegenlauf werden mit weiteren
gleichzeitig eintreffenden Anschlägen alle 16 Slots belegt. Bei genau einem weiteren Trigger und gleicher
Priorität der belegten Stimmen weicht die Stimme mit der kleinsten ursprünglichen Voice-ID.
Die Ersatzkennung lautet 17. Ein späteres Note-off mit der ursprünglichen ID eins lässt die neue Stimme laufen.
Die Pedalprobe und die Zuordnung ohne externe ID folgen der ausführlichen Ereignisbindung aus LH-FA-68.a.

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

##### Abschnittsintegration

Mit Tempo $b_i$ in BPM, Tickanteilen $z_i$ und Auflösung $P$ berechnet der Import die Position

```math
n=\mathrm{round}\left(f_s\sum_i60z_i/(Pb_i)\right).
```

Am Tempowechsel endet das alte Intervall exklusiv. Die Rundung folgt dem Zeitprofil des Auftrags.

##### Frame aus Tickdifferenzen

Mit Tickanzahl z, Mikrosekunden je Viertel μ und Auflösung P trägt jeder Abschnitt z · μ · fₛ / (P · 1000000)
Frames bei. Mit 480 Ticks bei P = 960 und μ = 500000 ergeben sich 12000 Frames bei 48 kHz. Die Summation hält
die Brüche bis zur letzten Rundung. Das letzte Ereignis gleicher Position bestimmt den anschließenden
Steuerzustand.

##### Kontrollfall 69

**Automationsereignis mit Tempoabschnitt**

Bei 480 PPQ, 120 BPM und 48 kHz entspricht ein Tick anfangs 50 Frames. Ab Tick 480 gilt 60 BPM.
Die Position von Tick 720 ist somit 24 000 plus 24 000 und liegt bei Frame 48 000.
Die Rückleseprüfung verwendet dieselbe Tempoachse wie LH-FA-13.a. Bei einer Blockgrenze auf Frame 48 000
ändert die Automation den neuen Block ab Offset null. Note-on mit Velocity null durchläuft die Freigabe.
Geht das gebundene Gerät bei gedrücktem Pedal verloren, bestätigt der Auftrag die Freigabe der gehaltenen
Stimmen und meldet das Ende der Geräteverbindung.

#### LH-FA-70.a — Modellierung analoger Nichtidealitäten

Jede aktivierte Abweichung erhält einen eigenen Seed-Zweig aus Patch, Modul und Stimme. Bauteiltoleranzen
werden einmal bei Initialisierung gezogen, Drift entwickelt sich über die Samplezeit. Rauschen und Sättigung
sind unabhängig schaltbar. Deaktivierte Abweichungen wirken neutral. Die Bewertung vergleicht Driftstatistik
und Stabilität nach LH-QA-35 und LH-QA-37.

##### Toleranz und Drift

Das lineare Kontrollprofil trennt festen relativen Fehler $e$ von zeitabhängiger Drift mit Gedächtnis $a$

```math
d_n=a d_{n-1}+b u_n,\quad p_n=p_0(1+e+d_n).
```

Die zentrierte Zufallsfolge mit Varianz eins stammt aus dem eigenen Seed-Zweig. Der Anfangswert $d_0$ ist die
stationäre Standardabweichung mal erstem Zufallswert. Die Statistik gilt damit ab dem ersten Frame.

##### Zeitkonstante der Drift

Für ein exponentielles Kontrollprofil mit Dauer τ > 0 und stationärer Standardabweichung σ wählt der Prüfer a
= exp(−1 / (τ · fₛ)) und b = σ · √(1 − a²) für unabhängige Zufallswerte mit Varianz eins. Damit ergibt die
Varianzrekursion a² · σ² + b² wieder σ². Der aktivierte Driftpfad verwendet eine separate Folge je Stimme.

Die entsprechende Driftaktualisierung addiert zum a-Fachen des vorigen Werts das b-Fache der frischen
standardisierten Zufallszahl. Bei Konstantwert σ = 0 stirbt ein anfänglicher Offset mit der angegebenen
Zeitkonstante ab. Die Prüfung speichert den Zustand vor und nach Reset getrennt.

##### Kontrollfall 70

**Toleranz, Drift und reproduzierbare Zweige**

Die Kontrollmessung bindet eine feste Abweichung von +12 Cent an einen Nominalwert von 1000 Hz.
Der isolierte Sollwert beträgt $1000\,2^{12/1200}$ und somit rund 1006,95555 Hz.
Mit deaktivierter Abweichung ergibt sich 1000 Hz bei jedem Seed. Ein weiterer unabhängiger Zufallszweig
darf die Folge für die zuerst deklarierte Stimme nicht verschieben.
Die Wiederholung nach einer Aufteilung direkt vor dem Driftwechsel übernimmt denselben Zeitindex.
Eine außerhalb des Patchprofils liegende Toleranz stoppt den Plan vor dem ersten Zufallszug.

#### LH-FA-71.a — Oversampling und Anti-Aliasing

Das Profil bindet den Faktor 1, 2, 4 oder 8 an eine interne Rate und die zugehörigen Rekonstruktions- und
Dezimationsfilter. Die Bandbegrenzung erfolgt vor der Rückkehr zur externen Rate. Die gemeldete Latenz
enthält beide Filterwege. Ungültige Kombinationen aus Rate und Faktor scheitern bei der Planung. Isolierbare
Aliasbins und Ersatzfehler werden nach LH-QA-40 getrennt ausgewertet.

##### Bandbegrenzung der periodischen Referenzquellen

Das Kontrollprofil für einen stationären Sägezahn und einen bipolaren Puls summiert nur darstellbare
Harmonische. Der Phasenursprung stimmt mit LH-FA-58.a überein. Für $f>0$ ist $K$ die größte ganzzahlige
Ordnung mit $Kf\lt f_s/2$. Bei exakter Nyquistlage entfällt die betroffene Komponente.
Die folgenden Summen definieren die Vergleichswerte vor der Pegelskalierung.

```math
x_{\mathrm{Säge}}(p) =-\frac{2}{\pi}\sum_{j=1}^{K}\frac{\sin(2\pi jp)}{j}
```

```math
x_{\mathrm{Puls}}(p) = 2w-1+\frac{4}{\pi}\sum_{j=1}^{K}
\frac{\sin(\pi jw)}{j}\cos\left(2\pi j(p-w/2)\right)
```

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

```math
D_{\mathrm{extern}}=\frac{L_1-1+L_2-1}{2P}.
```

Zwei Filter mit je 65 Taps bei Faktor vier ergeben zusammen 64 interne und damit 16 externe Frames.
Dieses Beispiel prüft die Laufzeitrechnung. Für die Spektralabnahme muss der Plan zusätzlich beide
Filterantworten und das wirksame Nutzband ausweisen. Bei Faktor eins entfallen beide Ratenübergänge.
Eine direkt mit interner Rate erzeugte Quelle trägt ausschließlich die tatsächlich durchlaufenen Filterwege.

##### Aliasspiegel

Eine isolierte Linie bei f landet nach Abtastung bei abs(f − fₛ · runden(f / fₛ)). Bei 48 kHz fällt 30 kHz
auf 18 kHz. Der Prüfer vereinigt die markierten Zielbins vor der Leistungssumme. Bei Kollision mit einer
gewollten Linie greift die Ersatzmessung nach LH-QA-40. Ein Filter mit L Taps trägt bei linearer Phase (L −
1) / 2 lokale Frames bei.

Für eine Sättigungsstufe bildet die Referenz das Signal erst im höher abgetasteten Zweig, verarbeitet die
Nichtlinearität pro internem Frame und faltet vor der Entnahme mit der gebundenen Tiefpassantwort. Der
Prüfer testet den neutralen Zweig zusätzlich mit einer konstanten Eins zur Kontrolle der Skalierung nach der
Nulleinfügung.

##### Kontrollfall 71

**Filterzeitbezug vor und nach Ratenänderung**

Bei Faktor vier und 48 kHz extern ergeben 257 gültige Frames genau 1028 interne Schritte.
Eine Automation auf dem letzten gültigen Frame 256 greift an der ersten internen Position 1024.
Das Ereignis an Grenze 257 verbleibt im nächsten Intervall. Bei zwei symmetrischen Filtern mit je 65 Taps
liegt der gemeinsame Impulsbezug gemäß LH-FA-71.a bei externem Frame 16.
Ein Wechsel des Faktors bei laufendem Filter erfordert den planmäßigen Übergang nach LH-FA-151.a.
Ein unbekannter Faktor scheitert vor der Aktivierung. Der Signalvergleich berücksichtigt den inneren Restzustand.

#### LH-FA-72.a — Synthesizer-Presets und Patch-Import/-Export

Der Patch-Export schreibt das Dokument aus SPEC-004 samt aufgelösten Defaults, Portkennungen, Stimmregeln,
Ressourcenprüfsummen und aktiven Qualitätsoptionen. Der Import migriert nur unterstützte Versionen und weist
Ergänzungen aus. Fehlende Pflichtressourcen verhindern die Aktivierung. Der Vergleich rendert dieselbe
Ereignisfolge mit denselben Seeds vor und nach dem Roundtrip nach LH-QA-41.

##### Patchbindung

Aus der Menge verbundener Zielports $V$ und den erforderlichen Eingängen $P$ ergibt sich

```math
U=P\setminus V.
```

Jeder Port in $U$ benötigt einen erlaubten Default. Der Rückimport vergleicht die effektiven Bindungen je
Kennung.

##### Roundtrip des Graphen

Nach Defaultauflösung vergleicht der Prüfer Kanten als Liste aus Quellmodul, Ausgang, Zielmodul, Eingang und
Routengewicht einschließlich Mehrfachvorkommen. Zwei gleichartige Routen mit Tiefe 0,25 liefern gemeinsam
0,5. Ein Verlust einer Route ist selbst bei zufällig stummer Quelle ein Strukturfehler.

##### Kontrollfall 72

**Preset mit einer Pflicht- und einer Wahlressource**

Die Gegenprobe exportiert einen Graphen mit zwei Modulen und einer Samplekennung. Das importierte Dokument
bindet dieselbe Prüfsumme, Kanalmatrix und Ereignisachse. Die Rücklesung vergleicht die rekonstruierte
Stimmenfolge und das gerenderte PCM mit dem Ursprungszustand gemäß LH-QA-41.
Ein fehlender rein optionaler Darstellungsname erhält den deklarierten Standard.
Eine geänderte Sampleprüfsumme erzeugt SPEC-016. Der betroffene Patch wechselt dadurch nicht in den Renderer.
Die Prüfung protokolliert die zuerst abgewiesene Kennung und die erwartete Revision vor der Dateifreigabe.

### Syntheseanalyse und hybride Verfahren

#### LH-FA-73.a — Automatische Erkennung von Syntheseverfahren

Die Familienanalyse vergleicht Teiltonraster, Seitenbänder, Hüllkurven und Transienten mit gerenderten
Familienprofilen. Für Hybridfälle bleiben mehrere Labels je Intervall verfügbar. Ein einzelner Sinus erlaubt
mehrere Erzeugungsmodelle. Äquivalente FM- und PM-Darstellungen teilen eine Bewertungsgruppe. Unzureichende
Evidenz liefert keine gesicherte Familienkennung.

##### Familienabstand

Für Merkmale $x_i$, Familienvorlage $a_i$ und positive Skalen $s_i$ bewertet die Kontrollprobe

```math
D=\sum_i w_i((x_i-a_i)/s_i)^2/\sum_i w_i.
```

Alle Familien nutzen dieselben gültigen Merkmale. Bei Gewichtssumme null bleibt die Zuordnung offen.

##### Mehrfachentscheidung

Das Vergleichsprofil vereinigt äquivalente Darstellungen je Intervall vor der Zählung. Bei den Sollfamilien A
und B und den Vorhersagen A und C entstehen ein Treffer, eine zusätzliche und eine fehlende Familie. Der
Micro-F1 über dieses Intervall ist 2 / (2 + 1 + 1) = 0,5. Eine zusätzliche gleichwertige Darstellung von A
erhöht die Trefferzahl nicht.

Im Kleinprofil berechnet der Prüfer den Abstand für die trockene Quelle und jede zulässige Familie auf
derselben Merkmalsmaske. Er akzeptiert jede Familie innerhalb der vorab fixierten Distanzgrenze und prüft
beim Hybrid zusätzlich den Rest nach Entfernen jedes belegten Anteils. Konstanten, Masken und Vorlagen
stammen aus der Anpassungsgruppe. Ein zweiter Lauf mit den zurückgehaltenen Intervallen liefert die
Trefferstatistik.

##### Kontrollfall 73

**Evidenz für mehrere Synthesefamilien**

Das Referenzraster besitzt drei beobachtbare Merkmale. Ein Kandidat erklärt zwei davon, die zweite Familie
erklärt dieselben zwei und eine weitere dritte Eigenschaft. Der Fallbericht nennt für beide die erklärten
und fehlenden Merkmale. Auf dem isolierten Testprofil beträgt die Abdeckung 2/3 bzw. eins.
Eine zweite Probe entfernt das unterscheidende Merkmal bereits am Eingang. Dann bleiben beide Familien
als alternative Erklärungen sichtbar. Der Detektor darf aus der Identität ihrer Teilantworten keine sichere
Familienzuordnung ableiten. Die Auswertung trennt Einzel- und Mehrfachlabels je Prüfgruppe.

#### LH-FA-74.a — Automatische Synthesizer-Parameterrekonstruktion

Die Schätzung initialisiert Frequenz und Pegel aus stabilen Teiltönen, Hüllkurven aus Segmentgrenzen und
Modulation aus Seitenbandabständen. Lokale Vorwärtsvergleiche verfeinern diese Werte. Phase wird nur bei
festem Zeitbezug bewertet. Festgelegte Parameter bleiben Annahmen. Die Auswertung zählt unbekannte
Pflichtparameter nach LH-QA-43 als Fehlschläge.

##### Pegelschätzung

Für fest gerenderte Einheitsstimme $u$ und Beobachtung $x$ ist der optimale nichtnegative lineare Gain

```math
g=\max(0,u^\top x/(u^\top u)).
```

Eine stumme Stimme liefert keine Pegelschätzung. Der nichtlineare Folgeschritt bewertet erneut das ganze
Patch.

##### Getrennte Einheiten

Die Prüfung ordnet Stimmen vor dem Parametervergleich einmal zu. Für positive Frequenzen verwendet sie den
Centbetrag aus SPEC-054, für positive Amplituden die dB-Differenz aus SPEC-065. Bei einer Testgruppe mit drei
ausgewählten Zielen und zwei bestandenen Zielen zählt der Fall als verfehlt. Ungebundene Mehrdeutigkeiten
erscheinen im Bericht.

Eine kleine unabhängige Rasterprobe verwendet zwei zulässige Frequenzen je Oszillator, zwei gebundene
Hüllkurven und zwei Filterprofile. Für einen Oszillator folgen acht Zustandskombinationen. Je Kombination
wird der Gain neu bestimmt. Der Prüfer vergleicht den gerenderten Fehler mit dem tatsächlich kleinsten
gültigen Rasterfehler und kennzeichnet die Suchabdeckung.

##### Kontrollfall 74

**Einzelparameter hinter einer Produktbildung**

Der Kontrollblock misst den Faktor 0,25 zwischen Eingang und Ausgang zweier linearer Stufen.
Die Parameterpaare (0,5, 0,5) und (1, 0,25) liefern dieselbe Antwort.
Die Ausgabe hält den Gesamtfaktor als identifizierbar und beide Einzelpegel als alternative Lösungen fest.
Mit einer separaten Zwischenbeobachtung des Faktors 0,5 ergibt sich für die zweite Stufe 0,5.
Bei verschwindender Energie am Zwischenport bleibt der lokale Faktor gemäß LH-FA-87.a maskiert und unbestimmt.
Ein Frequenzwert ohne ausreichend stabile Phase trägt seine beobachtete Bandgrenze und den Status unbestimmt.

#### LH-FA-75.a — Hypothesenbasierte Rekonstruktion von Synthesizer-Patches

Die Patchsuche kombiniert bis zu vier Klang- oder Filtermodule, separat bis zu vier Steuergeneratoren und
Mixer, bis zu acht Stimmen und drei nachgeschaltete Effekte im Standardprofil. Sie bewertet nur renderbare
Strukturen. Bekannte Notenereignisse und blind geschätzte Ereignisse bilden getrennte Prüfgruppen. Die
Ausgabe enthält Patch, Ereignisse, Residuum und Abdeckungsstatus. Teilstände folgen dem gemeinsamen
Suchbudget.

##### Strukturvergleich

Für zulässige Quellgraphen $S$ und jeweils kompatible Effektketten $F(s)$ zählt die Suche vor
Parameterbindung

```math
N=\sum_{s\in S}|F(s)|.
```

Eine zulässige leere Effektfolge zählt einmal. Doppelte kanonische Graphen werden vor der Zählung vereinigt.

##### Graphschlüssel

Die Gegenprobe ersetzt lokale Modulnamen in Auswertungsreihenfolge durch Positionsnummern. Bei mehreren
zulässigen Nummerierungen vergleicht sie im kleinen Prüfgraphen alle typverträglichen Umbenennungen und
verwendet die lexikografisch kleinste Serialisierung. Porttyp, Kantenrichtung, geteilte Parameter und
Speicher bleiben Teil des Schlüssels.

Der Kleinraum mit zwei zulässigen Quellenplänen und den Erweiterungsmengen (leer, A, B) und (leer, B)
enthält 3 + 2 = 5 Strukturen. Eine sechste Struktur, die sich nur durch die lokale Benennung von der ersten
unterscheidet, hält die Anzahl bei fünf. Die Prüfliste belegt die Gleichheit durch eine portweise
Abbildung.

##### Kontrollfall 75

**Suchraum bei gesperrter Struktur**

Im Prüfpatch stehen zwei Quellfamilien und zwei optionale Filter zur Verfügung. Zulässig sind genau eine
Quelle und wahlweise ein einzelner Filter hinter der Quelle. Es entstehen zwei mal drei und somit sechs
Grundstrukturen. Die Vorgabe eines festen Filters reduziert den Raum auf zwei Strukturen.
Bei noch einem freien Budgetschritt endet die Auswertung nach höchstens einem weiteren vollständigen Rendern.
Der Bericht kennzeichnet die übrigen zulässigen Strukturen als ungeprüft.
Bei zwei gleichwertigen abgeschlossenen Vergleichen bleibt die Alternative gemäß SPEC-045 erhalten.

#### LH-FA-76.a — Hybride Kombination verschiedener Syntheseverfahren

Der hybride Graph instanziiert stimmbezogene Module je Voice-ID und globale Module einmal je Patch.
Gemeinsame Modulatoren teilen ihre Zeitleiste, lokale Zustände bleiben getrennt. Der Mixer gleicht die
Laufzeiten der Zweige aus. Ein einzelner aktiver Pfad erhält sein konfiguriertes Gewicht. Unzulässige
Kombinationen scheitern vor der ersten Stimme.

Die Steuerung führt pro Zeitabschnitt eine eindeutige Reihenfolge von Frequenzsteuerung, Phasenfortschritt
und Ausgangsmischung. Ein globaler LFO wird nur einmal je logischem Zeitschritt aktualisiert, auch wenn
ihn 16 Stimmen lesen. Das Prüfsignal vergleicht den Einzelzweig mit dem hybriden Graphen bei stummen
weiteren Quellen.

##### Stimmenbus

Im Kontrollgraphen mit stimmbezogenen Prozessoren $F_i$ und gemeinsamem Prozessor $G$ gilt

```math
y=G\left(\sum_i F_i(x_i)\right).
```

Der globale Zustand schreitet einmal je Frame fort. Beim Ausklang ohne Stimmen erhält er null als Eingang.

##### Zweiglaufzeiten

Bei stimmgebundener Latenz 3 und 7 Frames sowie gemeinsamem Nachlaufpfad mit 2 Frames erhält der erste Zweig
vier zusätzliche Frames. Der gemeinsame Ausgang erscheint nach 9 Frames. Der Prüfer speist jede Stimme
separat und kontrolliert danach die Mischung mit genau einem gemeinsamen Zustand nach LH-FA-149.a.

Bei Verwendung einer gemeinsam genutzten Zufallsquelle bindet das Profil die Quelle vor der Aufteilung.
Eine gemeinsame Instanz liest genau einen Wert je absolutem Schritt. Zwei Verbraucher mit den Gewichten +1
und −1 löschen diesen Beitrag bei ausgerichteter Ausgabe vollständig aus.

##### Kontrollfall 76

**Geteilte Module im Hybridgraphen**

Zwei Stimmen verwenden je eine analoge und eine digitale Quelle sowie einen gemeinsamen Summenfilter.
Der Plan weist vier stimmbezogene Quellinstanzen und genau eine gemeinsame Filterinstanz aus.
Bei Stimmenwerten 0,2 und 0,3 sowie −0,1 und 0,1 ergibt sich vor dem Summenfilter die Summe 0,5.
Die Gegenprobe deaktiviert die beiden digitalen Quellen. Die verbleibende Summe beträgt 0,1.
Wird ein lokaler Audioausgang mit abweichender Rate ohne Konverter gebunden, scheitert die Aktivierung.
Ein globaler Filterzustand darf beim Ende der ersten Stimme nicht mit freigegeben werden.

#### LH-FA-77.a — Spektral-, Vektor- und Waveshaping-Synthese

Die Spektralquelle interpoliert Pegel und führt bekannte Phasen über Framegrenzen fort. Unbekannte Phasen
tragen einen Unsicherheitsstatus. Für vier Vektorquellen gelten im Einheitsquadrat die Gewichte (1−u)(1−v),
u(1−v), (1−u)v und uv. Jede Ecke wählt genau eine Quelle. Waveshaping verwendet eine der vier folgenden
versionierten Kennlinien. Ungültige Gewichte stoppen den Start.

##### Kennlinien des Waveshapers

| Kennlinie       | Wert für x von −1 bis +1               | Wert außerhalb                 | Parameter                   |
| --------------- | -------------------------------------- | ------------------------------ | --------------------------- |
| Linear          | y = x                                  | y = x, ohne Tabelle            | keine                       |
| Hart begrenzend | y = x, begrenzt auf −c bis +c          | −c oder +c nach Vorzeichen     | Grenze c mit 0 < c ≤ 1      |
| Weich begrenzend | y = 1,5 · x − 0,5 · x³                | −1 oder +1 nach Vorzeichen     | keine                       |
| Glatt           | y = tanh(d · x) / tanh(d)              | −1 oder +1 nach Vorzeichen     | Drive d mit 0,1 ≤ d ≤ 20    |

Der Prüfer wertet die Formeln direkt mit doppelter Genauigkeit aus. Für x = 0,5 liefern die weiche Kennlinie
0,6875 und die glatte Kennlinie mit d = 2 rund 0,790013. Bei negativem x wechselt nur das Vorzeichen.
Die Tabelle der glatten Kennlinien umfasst 4097 Punkte. Der lineare Interpolationsfehler liegt unter 10⁻⁴.

##### Vektormischung

Für Position $(u,v)$ im Einheitsquadrat lauten die Gewichte der vier Ecken in zeilenweiser Folge

```math
w=((1-u)(1-v),u(1-v),(1-u)v,uv),\quad y=\sum_i w_i x_i.
```

Die Mitte liefert vier Viertel. Im nachgeschalteten Waveshaper interpoliert der Renderer benachbarte
Kennlinienwerte.

##### Kennlinienadresse

Für die gleichmäßig verteilten K Punkte einer Kennlinie über −1 bis +1 gilt q = (x + 1) · (K − 1) / 2. Der
Renderer interpoliert zwischen abgerundetem q und dem nächsten gültigen Index. Bei K = 5 und x = 0,25 liegt q
bei 2,5. Am rechten Ende liefert der letzte Punkt allein den Wert. Außerhalb des Definitionsbereichs gilt die
Tabelle der Kennlinien des Waveshapers.

##### Kontrollfall 77

**Innenpunkt, Eckpunkt und Kennlinie**

Bei horizontaler Position 0,25 und vertikaler Position 0,5 lauten die vier Gewichte in der gebundenen
Eckreihenfolge 0,375, 0,125, 0,375 und 0,125. Die Summe ist eins. Mit Quellwerten 1, 0, −1 und 0
ist die Ausgabe null. Der Ursprung liefert ausschließlich die erste Quelle.
Bei einer harten Kennlinie zwischen −0,5 und 0,5 liefert der Eingang 0,8 exakt 0,5 vor Bandbegrenzung.
Ein fehlender spektraler Phasenanker lässt die Phase ungesichert. Eine nicht endliche Kennlinie scheitert
vor der Stimmenbindung.

### Filtermodelle und Topologien

#### LH-FA-78.a — RC-Filtermodelle erster Ordnung

##### RC-Filter mit Vorverzerrung

```math
\tau = \frac{1}{2\pi f_c}, \qquad K=\tan\left(\frac{\pi f_c}{f_s}\right)
```

```math
p = \frac{1-K}{1+K}
```

```math
b_{\mathrm{TP}} = \frac{(K,K)}{1+K}, \qquad b_{\mathrm{HP}}=\frac{(1,-1)}{1+K}
```

Die bilineare Abbildung verwendet die Grenzfrequenz $f_c$ und die Samplefrequenz $f_s$ in Hz.
$\tau$ ist die analoge Zeitkonstante in Sekunden, $p$ der digitale Pol. Die Zählervektoren beschreiben
Tief- und Hochpass. Der Startzustand wird je Kanal gesetzt. Die Prüfung umfasst Sprung und Frequenzgang
nach LH-QA-45.

##### Differenzengleichung am Rand

Bei normiertem Nenner 1 − p · z⁻¹ ergibt ein Schritt y[n] = b₀ · x[n] + b₁ · x[n−1] + p · y[n−1]. Für K = 1
verschwindet p. Ein Einheitsimpuls erzeugt im Tiefpass 0,5 und 0,5, im Hochpass 0,5 und −0,5. Beide Summen
ergeben zusammen den Originalimpuls. Das Kontrollprofil setzt die beiden Vergangenheitswerte zunächst auf
null.

##### Kontrollfall 78

**Einheitsimpuls mit definiertem Speicher**

Bei einem Viertel der Abtastrate als Grenzfrequenz ist der normierte K-Wert eins und der Pol null.
Der Tiefpass liefert für (1,0,0) aus Ruhe die Antwort (0,5, 0,5, 0). Der Hochpass liefert (0,5, −0,5, 0).
Beide Summen ergeben pro Frame die Eingangswerte. Ein gespeicherter vorheriger Eingang 0,25 bei aktuellem
Eingang null ergibt im Tiefpass zunächst 0,125.
Bei Sollfrequenz Nyquist wäre der Tangens singulär. Das Profil verweigert die Koeffizientenbildung.
Ein Import mit unterschiedlicher Historie je Kanal muss die beiden Anfänge unterscheidbar erhalten.

#### LH-FA-79.a — Filter zweiter bis vierter Ordnung und Flankensteilheit

Das monotone Referenzprofil nutzt Butterworth-Prototypen der Ordnungen zwei bis vier. Konjugierte Pole
bilden reelle Zweiersektionen, der verbleibende reelle Pol bei Ordnung drei eine Einzelstufe. Der Gesamtgang
definiert den Cutoff. Für kaskadierte identische Pole wird der gemeinsame Grenzpunkt aus der gesamten
Antwort bestimmt. Instabile Pole verhindern die Freigabe.

##### Betragsreferenz

Für den digitalen Butterworth-Tiefpass der Ordnung $p$ ergibt die bilineare Abbildung

```math
|H(f)|^2=\frac{1}{1+(\tan(\pi f/f_s)/\tan(\pi f_c/f_s))^{2p}}.
```

Für den digitalen Butterworth-Hochpass derselben Ordnung vertauschen sich Zähler und Nenner des Verhältnisses.

```math
|H_{HP}(f)|^2=\frac{1}{1+(\tan(\pi f_c/f_s)/\tan(\pi f/f_s))^{2p}},\qquad 0\lt f\lt f_s/2.
```

Bei DC ist der Hochpassbetrag null, bei Nyquist eins. Am Cutoff ergibt sich in beiden Fällen halbe Leistung.
Bei identischen Einzelpolen gilt für das Betragsquadrat $(1+r^2)^{-p}$
mit dem Tangensverhältnis $r$.

##### Sektionen aus den Polen

Für j ab null bis p − 1 verwendet der Tiefpass die Polwinkel π · (2j + p + 1) / (2p). Er multipliziert die
komplexen Einheitszeiger mit tan(π · f_c / fₛ) und bildet aus jedem Ergebnis u den Pol (1 + u) / (1 − u). Für
das Paar z und sein Konjugiertes gilt der Nenner (1, −2 · Realteil(z), Betrag(z)²). Zwei Nullstellen bei −1
liefern (1, 2, 1). Die Normierung erfolgt bei DC. Bei ungerader Ordnung bleibt der einzelne reelle Pol mit
einer Nullstelle.

Der Hochpass verwendet dieselben Pole. Zwei Nullstellen bei +1 liefern je Paar (1, −2, 1), der einzelne reelle
Pol erhält eine Nullstelle bei +1. Die Normierung erfolgt bei Nyquist. Für Ordnung zwei und f_c = fₛ / 8
ergeben sich die Zählerkoeffizienten 0,569036, −1,138071 und 0,569036 sowie der Nenner (1, −0,942809,
0,333333). Der Betrag beträgt bei DC null, am Cutoff 0,707107 und bei Nyquist eins.

##### Kontrollfall 79

**Einzelpole gegen vorgegebenen Gesamtpunkt**

Bei zwei identischen linearisierten Einpolstufen mit Grenzfrequenz je 1000 Hz liegt der Gesamtbetrag dort
bei 0,5, also rund −6,0206 dB. Der Butterworth-Vergleich zweiter Ordnung am eigenen Cutoff liefert dagegen
$1/\sqrt{2}$ und damit rund −3,0103 dB. Die Abnahme verwendet die Gesamtantwort des bestellten Profils.
Für die ungerade dritte Ordnung meldet der Export eine Einzelstufe und ein konjugiertes Paar.
Bei zwei solchen Paaren und einer weiteren Einzelstufe liegt Ordnung fünf vor. Sie überschreitet den
Geltungsbereich dieses Vergleichs und benötigt das allgemeine Profil LH-FA-94.a.

#### LH-FA-80.a — Transistor-Ladder-Filter (Moog-artig)

Das Transistormodell koppelt vier Tiefpasszustände mit Rückführung des letzten Ausgangs an den Eingang. Der
Referenzzweig verwendet je Stufe die Differenz der gesättigten Eingangs- und Zustandsspannung mit einer
tanh-Kennlinie. Die Linearisierung verwendet deren lokale Steigung im Arbeitspunkt. Drive und Rückkopplung
werden getrennt geführt. Ein ungültiger Zustand löst den Schutzpfad aus.

##### Stufenbilanz

Im symmetrischen Kontrollmodell mit $v_0=x-ky_4$ und $v_i=y_i$ beträgt der Zustandsanstieg je Stufe

```math
\dot y_i=2\pi f_c(\tanh(v_{i-1})-\tanh(v_i)).
```

Alle vier Gleichungen verwenden denselben Zeitstand. Bei gleichen Eingangswerten und Zuständen ruht die
Stufe.

##### Zeitdiskrete Lösung der Leiter

Für LH-FA-80.a bis LH-FA-82.a verwendet die unabhängige Kleinprobe denselben impliziten Mittelpunkt wie
LH-FA-84.a. Für Zustand s und normierten Bilanzterm F löst sie v − s − g · F(v) = 0 mit Start v = s und dem
vorverzerrten Schritt g = tan(π · f_p / f_i). Der Ausgang ist der Mittelpunkt v. Der Folgezustand lautet
z = 2v − s. Pro Newtonschritt löst sie das System mit Matrix Einheitsmatrix minus g mal Jacobi-Matrix von F und
zieht die Lösung für das aktuelle Residuum ab. Rückführung zählt zur Matrix. f_i ist die interne Rate. Nur bei erfüllter
Profiltoleranz vor dem Iterationslimit übernimmt sie alle Stufen gemeinsam. Für tanh gilt die Steigung 1 −
tanh².

Die kleine Referenz verwendet höchstens 32 Schritte und verlangt eine maximale absolute Restkomponente von
höchstens 10⁻¹² in normierten Zustandswerten. Bei nicht sinkender Restnorm halbiert sie den Korrekturvektor
bis zu achtmal. Ein singuläres System, fehlende Verbesserung oberhalb der Grenze oder ein nicht endlicher
Zwischenwert beendet die Probe mit Diagnose und erhält den letzten gültigen Stand.

##### Kontrollfall 80

**Arbeitspunkt der Transistorstufe**

Für zwei gleiche normierte Spannungen vor und hinter einer Stufe ist der Strom null. Bei beiden Werten eins
beträgt die lokale Steigung je Einzelkennlinie rund 0,419974. Eine Störung nur der Eingangsspannung um 0,001
erzeugt in erster Näherung 0,000419974 Stromänderung. Dieselbe Differenz bei Arbeitspunkt null erzeugt
in erster Näherung 0,001. Das erklärt den Unterschied zum reinen Differenzstrom aus LH-FA-82.a.
Der Kontrolllauf vergleicht zusätzlich die vollständigen vier Spannungen nach LH-FA-84.a.
Ein verworfener Versuch behält den letzten freigegebenen Zustand samt Rückkopplung bei.

#### LH-FA-81.a — Dioden-Ladder-Filter

Das Diodenprofil modelliert Ströme zwischen benachbarten Stufen als Funktion ihrer Spannungsdifferenz mit
antiparalleler Diodenkennlinie. Jede interne Stufe bilanziert ein- und ausfließenden Strom. Das
Kleinsignalprofil verwendet die differentielle Leitfähigkeit am Arbeitspunkt. Der Vergleich gegen die unabhängige
Modellreferenz umfasst mehrere Pegel. Außerhalb des stabilen Bereichs wird die Konfiguration abgewiesen.

Der Referenzvergleich nach LH-QA-46 variiert Drive und Resonanz bei konstanter Anregungsfolge. Der Score
verwendet die jeweilige Modellfamilie als Bezug. Eine lediglich umbenannte Transistorkennlinie trifft
dadurch die Diodenreferenz nur bei tatsächlich äquivalenter Antwort.

##### Knotenbilanz

Für das symmetrische Diodenpaar des Kontrollmodells mit Skala $V$ und Strom $I_s$ gilt

```math
I_i=2I_s\sinh((v_{i-1}-v_i)/V),\quad C_i\dot v_i=I_i-I_{i+1}.
```

Am offenen Ende ist der ausgehende Strom null. Das Profil bindet die Spannungsnormierung vor der Auswertung.

##### Ableitung der Kopplung

Der differentielle Leitwert der antiparallelen Kennlinie ist 2 · Iₛ · cosh(Δv / V) / V. Je Strom liefert die
Ableitung nach der linken Spannung diesen Wert und nach der rechten sein Negatives. Am Ursprung mit Iₛ = 0,5
und V = 2 beträgt der Leitwert 0,5 in den gebundenen Einheiten. Die Knotenbilanz teilt die Differenz der
Ströme durch die jeweilige Kapazität vor dem Schritt nach LH-FA-80.a.

Die Leitfähigkeit geht in die Diagonalpositionen beider beteiligten Knoten mit dem negativen und in die
jeweils gekoppelte Spalte mit dem positiven Vorzeichen ein. Die Skalierung der beiden Zeilen erfolgt
getrennt nach ihrer Kapazität. Am offenen Ende entfällt der Beitrag eines weiteren Nachbarn.

##### Kontrollfall 81

**Belastete Innenstufe gegen offenen Abschluss**

In der lokalen Bilanzprobe sind die Spannungen von Eingang, erster und zweiter Stufe 0,3, 0,2 und 0,1.
Die Probe bindet Iₛ = 0,5 und V = 1.
An beiden benachbarten Übergängen entsteht derselbe Strom sinh(0,1) von rund 0,10016675. Die erste Stufe hat daher
die Bilanz null. Wird die zweite Stufe bei unverändertem Eingang auf 0,2 gesetzt, entfällt der Ausstrom.
Die erste Stufe besitzt nun die positive Bilanz von rund 0,10016675.
Die letzte Stufe bilanziert ihren Eingang gegen den offenen Abschluss. Ein Modell, das denselben Strom
in allen Fällen als reine Vorwärtsanregung übernimmt, verletzt diese Nachbarprobe.

#### LH-FA-82.a — OTA-Filtermodelle

Das OTA-Profil integriert pro Stufe einen durch Transkonduktanz skalierten, sättigenden Differenzstrom. Zwei
Polstufen bilden den Grundtiefpass, zwei solche Abschnitte das 24-dB-Profil. Der lineare Modus verwendet die
Tangentensteigung im Ursprung. Cutoff-Modulation aktualisiert die Koeffizienten auf der Steuerzeitachse.
Unzulässige Transkonduktanz wird vor dem Zustandsupdate abgelehnt.

Die kaskadierte Variante führt die Zustände der beiden Zweipolabschnitte separat. Im linearen Testmodus
entspricht ihr Gesamtgang dem Produkt der Abschnittsantworten. Eine zeitvariable nichtlineare Ansteuerung
wird im selben Pegel- und Zeitprofil wie die unabhängige Modellreferenz verglichen.

##### Differenzstrom

Für die OTA-Kontrollstufe mit Steilheit $g_m$, Sättigungsspannung $V$ und Kapazität $C$ gilt

```math
C\dot y=g_mV\tanh((x-y)/V).
```

Die Kleinsignalzeitkonstante beträgt $C/g_m$. Nur positive Bauteilwerte sind zulässig.

##### Kalibrierung der Steilheit

Im linearen Einzelpol mit implizitem Mittelpunkt gilt gₘ = 2 · C · fᵢ · tan(π · fₚ / fᵢ) bei interner Rate fᵢ
und Polfrequenz fₚ. Für p gleiche Stufen teilt der Plan den Tangens am Gesamtcutoff durch √(2 hoch (1/p) − 1)
und setzt diesen Quotienten anstelle des Einzeltangens ein. Bei zwei Stufen hat jede am Gesamtcutoff die
Leistung 1 / √2. Gemeinsam ergeben sie 0,5.

##### Kontrollfall 82

**Verdopplung der Transkonduktanz**

Bei gleicher Spannungsdifferenz 0,1 und normiertem Leitwert eins beträgt der Strom rund 0,099667995.
Bei Leitwert zwei sind es rund 0,199335989. Eine gleichzeitige Verschiebung beider Spannungen
um 0,5 lässt die Differenz und damit den Strom unverändert. Der Vergleich erfolgt vor der Integration.
Eine nicht positive Transkonduktanz scheitert vor Änderung der Filterhistorie.
Die Kaskadenprobe verwendet den getrennten Zweierzustand. Die Selbstoszillationsprobe prüft die gemeinsame
Viererstufe gemäß LH-FA-84.a mit ihrem eigenen Profil.

#### LH-FA-83.a — Kaskadierte und multimodale Filter

Ein gemeinsames Zustandsvariablenmodell liefert gleichzeitig Tief-, Hoch- und Bandpass. Notch und Allpass
werden über die profilierte Kombination der Zustandsausgänge gebildet. Jeder Frame aktualisiert die Zustände
einmal für alle Ausgänge. Ein Moduswechsel ändert die Ausgangsauswahl bei erhaltenem Zustand. Unbekannte
Modi verhindern die Umschaltung.

##### Abgriffvergleich

Für gleichzeitige Ausgänge Tiefpass $L$, Hochpass $H$ und Bandpass $B$ des Zustandsvariablenfilters gilt

```math
N=L+H,\qquad y=g_L L+g_H H+g_B B.
```

Die Kerbe verwendet die Summe der beiden äußeren Abgriffe. Alle Abgriffe teilen denselben
Integrationsschritt.

##### Abgriff mit Dämpfung

Ist B der unskalierte Bandzustand und k sein Dämpfungsfaktor mit x = L + k · B + H, gelten Notch = x − k · B
und Allpass = x − 2 · k · B. Bei x = 1 und k · B = 0,25 ergeben sich 0,75 und 0,5. Das Referenzprofil prüft
die Allpassamplitude über das Frequenzraster und den einmaligen Zustandsschritt unabhängig voneinander.

##### Kontrollfall 83

**Gemeinsame Abgriffe und Modusänderung**

Die Eingabe mit Impuls aus Ruhe verwendet die Sollwerte der Integratorpaarprobe aus LH-FA-84.a.
Der Prüfer liest LP, BP, HP und den Notch-Ausgang zuerst in Vorwärts-, danach in umgekehrter Portfolge.
Bei identischem Frame muss das Ergebnis je Ausgang identisch bleiben. Eine Modusänderung nur des Abgriffs
nach dem ersten Frame erhält beide Integratorspeicher. Beim folgenden Nullsample liefert der Tiefpass 2/3.
Ein Wechsel in einen unbekannten Modus liefert SPEC-011 und belässt den letzten gebundenen Ausgang.
Die Diagnose unterscheidet den abgelehnten Moduswechsel von einem kontrolliert gemeldeten Reset.

#### LH-FA-84.a — Resonanz und kontrollierte Filter-Selbstoszillation

Das Selbstoszillationsprofil führt Startanregung, Rückkopplung und stationären Pegelbereich für
Transistor-Ladder und OTA getrennt. Ohne Anregung bleibt der deaktivierte Nullzustand erhalten. Eine
Grenzverletzung stoppt den Lauf oder aktiviert die explizit gewählte und gemeldete Begrenzung. Nach dem
Einschwingen zählen RMS und Frequenz gemäß LH-QA-48.

##### Zustandsvariablenfilter mit gemeinsamem Integratorpaar

Das lineare Zweipolprofil aus LH-FA-83.a bindet die Güte $Q>0$, die interne Rate $f_s$ und den Cutoff
$0\lt f_c\lt f_s/2$. Bei jedem Frame liegen die beiden alten Integratorzustände $s_1,s_2$ je Kanal vor.
Die Eingabe $x$ und alle Ausgänge verwenden dieselbe Frameposition. Die Planung prüft das Profil vor
der ersten Berechnung. Die Ausführung speichert je Stimme und Kanal genau ein Zustandspaar pro Abschnitt.

```math
g = \tan(\pi f_c/f_s), \qquad k=1/Q
```

```math
B = \frac{s_1+g(x-s_2)}{1+g(k+g)}
```

```math
L = s_2+gB, \qquad H=x-kB-L
```

```math
s'_1 = 2B-s_1, \qquad s'_2=2L-s_2
```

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

```math
v_0=d\,x-kv_m, \qquad
g=\tan\left(\frac{\pi f_p}{f_i}\right), \qquad 0\lt f_p\lt f_i/2.
```

Die folgenden Bilanzterme $F_j$ sind je Modell getrennt aus derselben vollständigen Zustandsprobe zu bilden.
Das Prüfprofil verwendet normierte Spannungen und eine thermische Bezugsspannung von einer Modelleinheit.

```math
F_j^{\mathrm{Transistor}} = \tanh(v_{j-1})-\tanh(v_j)
```

```math
F_j^{\mathrm{OTA}} = \gamma_j\tanh(v_{j-1}-v_j)
```

```math
I_j^{\mathrm{Diode}} = \sinh(v_{j-1}-v_j), \qquad I_{m+1}^{\mathrm{Diode}}=0
```

```math
F_j^{\mathrm{Diode}} = I_j^{\mathrm{Diode}}-I_{j+1}^{\mathrm{Diode}}
```

Der positive Faktor $\gamma_j$ beschreibt die relative Transkonduktanz und beträgt im Kontrolllauf eins.
Die Diodenbilanz belastet die vorgeschaltete Stufe mit dem Strom der nächsten Stufe. Die letzte Stufe hat
einen offenen Abschluss. Der OTA-Vergleich mit vier Stufen bindet zwei Zweiergruppen in eine gemeinsame
Rückführung. Zwei unabhängig rückgekoppelte Zweiergruppen erhalten eigene Profilkennungen.

**Zeitschritt.** Der Speicher $s$ enthält den Integratorzustand vor dem internen Frame. Die Ausführung
bestimmt den Spannungsvektor $v$ implizit und berechnet danach den neuen Speicher $s'$.

```math
R(v) =v-s-g F(v)
```

```math
R(v) =0
```

```math
s' =2v-s
```

Der Tiefpass liefert $v_m$. Beim ersten Start sind alle Speicher und die letzte gültige Lösung null.
Beim nächsten Frame verwendet die Suche die vorige Lösung als Startpunkt. Bei einem Snapshot werden sowohl
$s$ als auch die letzte Lösung und die Position im Oversamplingraster gesichert.

##### Newton-Schritt und Schutz bei fehlender Konvergenz

Für die Iteration $q$ löst der Renderer ein reelles lineares System mit partieller Pivotisierung.
Die Identität $I$ hat die Dimension der Stufenzahl. Die Ableitung umfasst den Rückkopplungsterm
$\partial v_0/\partial v_m=-k$ und beim Diodenmodell beide Stromrichtungen.

```math
\left(I-g\,\frac{\partial F}{\partial v}(v_q)\right)\Delta_q =-R(v_q)
```

```math
v_{q+1} =v_q+\alpha\Delta_q
```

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

| Kennlinie  |        Stufe 1 |        Stufe 2 |        Stufe 3 |        Stufe 4 |
| ---------- | -------------: | -------------: | -------------: | -------------: |
| Transistor | 0,092243956973 | 0,018397057326 | 0,003678999740 | 0,000735796655 |
| Diode      | 0,087607082047 | 0,015044052223 | 0,002593857359 | 0,000518771770 |
| OTA        | 0,095600908988 | 0,019090392763 | 0,003817841086 | 0,000763566318 |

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

```math
q_j = \frac{v_j-s_j}{g}
```

```math
v_{j-1}^{\mathrm{Transistor}} = \mathrm{artanh}\left(q_j+\tanh(v_j)\right)
```

```math
v_{j-1}^{\mathrm{OTA}} = v_j+\mathrm{artanh}\left(\frac{q_j}{\gamma_j}\right).
```

Für die Probe ist $\gamma_j=1$. Das aus der Kette berechnete $v_0$ muss mit der externen Anregung und
der Rückführung übereinstimmen. Der unabhängige Prüfer sucht deshalb die Nullstelle von

```math
B(u)=v_0(u)+k_{\mathrm{Res}}u-d x.
```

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

```math
c_n = n-1-\frac{y[n-1]}{y[n]-y[n-1]}, \qquad y[n-1]<0\le y[n]
```

```math
f_{\mathrm{mess}} = f_s\,\frac{J-1}{c_{\mathrm{letzte}}-c_{\mathrm{erste}}}
```

```math
\Delta L =20\log_{10}\left(\frac{\mathrm{RMS}(y)}{\mathrm{RMS}_{\mathrm{Soll}}}\right)
```

$J$ zählt die positiven Durchgänge, deren beide beteiligte Frames innerhalb des Messintervalls liegen.
Die Interpolation liefert die Durchgangsposition $c_n$ in Frames. Eine stumme Messung erhält den Status
„keine Oszillation“. Das Pegelverhältnis setzt positive Soll- und Istwerte voraus.

| Modell                          | Sollfrequenz in Hz | Soll-RMS vor VCA | Maximalbetrag im Kontrolllauf |
| ------------------------------- | -----------------: | ---------------: | ----------------------------: |
| Transistor-Ladder               |         979,599845 |      0,105586853 |                 rund 0,658587 |
| OTA mit gemeinsamer Rückführung |         803,747745 |      0,395575505 |                 rund 2,465331 |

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

**Numerische Vergleichswerte für die Dauerprobe.** Die folgenden nach außen gerundeten Intervalle
beziehen sich auf die numerische Referenzrechnung im Kontrollauftrag. Sie dienen als Diagnose vor der
Abnahme. Der abgeleitete Frequenzfehler und die Pegeldifferenz verwenden weiterhin LH-QA-48.

| Familie    | Frequenz über die 59 Fenster in Hz | RMS über die 59 Fenster | Maximalbetrag im Gesamtverlauf |
| ---------- | ---------------------------------: | ----------------------: | -----------------------------: |
| Transistor |            979,59983 bis 979,59986 |   0,105577 bis 0,105588 |                         <0,659 |
| OTA        |            803,74773 bis 803,74777 |   0,395575 bis 0,395651 |                         <2,466 |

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

| Anregung oder Zustand                                                                                   | Erwartete Entscheidung                                   |
| ------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Selbstoszillation deaktiviert und Rückführung 4,4 im stabilen Kleinsignalprofil der vier Einheitsstufen | Planung verweigert die Aktivierung vor dem ersten Frame. |
| Endlicher interner Zustand 16,125 im Standardprofil                                                     | Schutzdiagnose gemäß LH-QA-37 vor Freigabe des Frames    |
| Ungültige gespeicherte Zahl beim Import                                                                 | Snapshot gemäß SPEC-016 vor Aktivierung verwerfen        |
| Kein akzeptabler Newton-Schritt im vorgegebenen Suchraster                                              | Technische Diagnose mit letztem gültigem Frame und Grund |
| Nullzustand und Nullanregung ohne Selbstoszillation                                                     | Kein künstlicher Startimpuls und RMS höchstens 10⁻⁶      |

##### Oszillationsnachweis

Nach Abschalten der Startanregung erfasst der Prüfer aufsteigende Nulldurchgänge mit linear interpolierter
Position. Für m komplette Perioden zwischen erster und letzter Position beträgt f = m · fₛ / (letzte −
erste). Er berechnet den stationären RMS ausschließlich im vorab gebundenen Auswertefenster. Ohne zwei
geeignete Durchgänge fehlt die Frequenz. Ein Schutzereignis bleibt bei gültigem Ton sichtbar.

Für die Gegenprobe mit konstanter Periodendauer D und einer Anregung am Frame null liefert der Schätzer nach
21 verwertbaren Nulldurchgängen den Quotienten 20 · fₛ / (20 · D). Der Pegelvergleich schließt die
Startanregung aus. Ein zerfallender Pegelpfad wird getrennt von stabiler Selbsterregung ausgewiesen.

##### Kontrollfall 84

**Kontrollgrenze der internen Schrittfreigabe**

Der Prüfer bindet die stationären Sollwerte aus der 48-kHz-Kontrolle und überwacht getrennt die vier Stufen,
den Speicher und die rückgeführte Spannung. Bei Eingang null, Rückführung 4,4 und Kandidat für die letzte
Stufenspannung vier wäre der rückgeführte Betrag 17,6. Der Standardgrenzwert 16 wird schon am Eingang
der ersten Stufe verletzt. Ein endlicher letzter Tiefpasswert genügt damit nicht für eine Freigabe.
Die Schutzprobe beobachtet die letzte freigegebene externe Position gemäß LH-FA-67.a.
Das gültige Vergleichsprofil bleibt bei deaktivierter Anregung und komplett geleertem Zustand still.

#### LH-FA-85.a — Filter-Keytracking und Filterhüllkurven

##### Keytracking in Oktaven

```math
f_{\mathrm{Ziel}}=f_{\mathrm{ref}}\,2^{k(n-69)/12 + \Delta_{\mathrm{Okt}}}
```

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

| Quelltyp                            | Ausgangswerte | Wert bei invertierter Polarität |
| ----------------------------------- | ------------- | ------------------------------- |
| Unipolar                            | 0 ≤  u ≤ 1    | 1-u                             |
| Bipolar                             | -1 ≤  u ≤ 1   | -u                              |
| MIDI-Velocity eines aktiven Note-on | u=v/127       | 1-u                             |

Die Planung prüft jede Verbindung des vorliegenden Patches auch bei Tiefe null.
Eine Bindung speichert die Transformation, die Rasterrate, die Phasenlage des Rasters und den Zielbereich.
Für die Quelle nach Polaritätswahl $p_j$, die Skalierung $s_j$, den Offset $o_j$ und die Tiefe $a_j$ gilt
mit der Basisfrequenz $f_{\mathrm{ref}}>0$ und der Notennummer $n$

```math
m_j = a_j(s_j p_j+o_j)
```

```math
b = k_{\mathrm{Note}}\frac{n-69}{12}+\sum_j m_j
```

```math
f_{\mathrm{nom}} = f_{\mathrm{ref}}\,2^b
```

```math
f_{\mathrm{wirksam}} = \min\left(f_{\max},\max(f_{\min},f_{\mathrm{nom}})\right).
```

Alle $m_j$ stehen vor der Addition in Oktaven. Den Grundwert, eine direkt gebundene Hüllkurve und den
entsprechenden Matrixweg zählt die Planung jeweils genau einmal. Eine identische Verbindung mit derselben
Kennung ist ein Konfigurationsfehler. Zwei bewusst getrennte Kennungen dürfen auf dasselbe Ziel wirken.
Der Renderer prüft auf Endlichkeit vor der Bereichsbegrenzung. Nur der endliche, zulässig begrenzte Wert
erreicht die Koeffizientenbildung. Die Diagnose enthält die ursprüngliche Position, Voice-ID, Sollwert,
verwendeten Wert und Modellkennung.

**Schrittfolge pro Frame.** Das Audiozeitprofil hat einen Hop von eins. Es gilt für alle Messungen nach
LH-QA-36 und LH-QA-49. Das Sparprofil für Steuerraten hat einen Hop von 48 externen Frames bei 48 kHz und hält
den Wert dazwischen. Der Plan weist es aus. Bei einem LFO mit 5 Hz und einer Oktave Tiefe weicht der gehaltene
Wert bis 2,15 % vom laufenden Sollwert ab. Der Prüfer vergleicht das Sparprofil daher mit dem gehaltenen Sollwert
und wertet es nicht für diese Abnahmegrenzen. Die Rastergrenzen beziehen sich auf den Abschnittsbeginn.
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
| -------------: | -------------: |
|             −1 |            500 |
|              0 |           1000 |
|            0,5 |    1414,213562 |
|              1 |           2000 |
|              2 |           4000 |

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

```math
u_c = \tan(\pi f_c/f_i)
```

```math
g = \frac{u_c}{\sqrt{2^{1/m}-1}}
```

```math
f_p = \frac{f_i}{\pi}\arctan(g).
```

Bei 1000 Hz Gesamtgrenze und vier Stufen ergibt sich für 48 kHz intern eine Stufenfrequenz von
2285,056946 Hz. Bei 96 kHz intern sind es 2295,452887 Hz. Der Wechsel der internen Rate erfordert somit
eine erneute Berechnung. Ein unverändert kopierter digitaler Pol würde den Frequenzbezug verschieben.

**Resonanzkorrektur.** Für die vier Einheitsstufen mit $0\le k_{\mathrm{Res}}<4$ bildet der Prüfer die
normierte geschlossene Antwort für die dimensionslose Frequenz $u$. Er setzt die abfallende Flanke nach
dem Resonanzmaximum als Gesamtgrenze fest.

```math
H_{\mathrm{rel}}(u) =\frac{1+k_{\mathrm{Res}}}{(1+i u)^4+k_{\mathrm{Res}}}
```

```math
P(z) =(1-6z+z^2+k_{\mathrm{Res}})^2+16z(1-z)^2-2(1+k_{\mathrm{Res}})^2,
\qquad z=u^2.
```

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
| ----------: | -------------------------------------------: | -------------------: |
|           0 |                                  0,434979442 |          2285,056946 |
|           1 |                                  0,977901512 |          1022,531193 |
|           2 |                                  1,207353780 |           828,628972 |
|         3,8 |                                  1,428388298 |           700,599674 |

Der unabhängige Prüfer setzt die aus der letzten Spalte zurückgerechnete Stufenfrequenz in die komplexe
Antwort ein. Am Sollpunkt muss das Quadrat des normierten Betrags 0,5 betragen. Er misst die beiden
Nachbarn mit einer Frequenzabstufung von einem Hz. Unterhalb liegt der Betrag höher, oberhalb niedriger.
Damit erkennt die Kontrolle auch eine Verwechslung der beiden Flanken eines Resonanzmaximums.

Bei gewollter Selbstoszillation bezeichnet die Frequenz des Kontrollprofils ausdrücklich $f_p$.
Eine stationäre DC-Normierung des instabilen linearen Ursprungs wäre dort fachlich unzulässig.
Für die Diodenleiter mit Nachbarlasten berechnet die Prüfroutine die Kleinsignalantwort aus der vollständigen
Stufenbilanz bei derselben digitalen Frequenz. Die vereinfachte Produktgleichung gilt nur für die oben
benannten Profile. Das Prüfprotokoll nennt Frequenzmodus und Arbeitsbereich für jeden Vergleich.

##### Getrennte Fehleranteile

Der Prüfer rekonstruiert aus den Zeitmarken zuerst die ungeklemmte Sollfrequenz und danach die begrenzte
Steuergröße. Für 2000 Hz und +1,5 Oktaven folgen 5656,85425 Hz. Bei Profilmaximum 5000 Hz stehen 5000 Hz am
Ziel und der Begrenzungsstatus ist aktiv. Die nominale Fehlerquote nach LH-QA-49 verwendet die vorab
unbeschränkten Fälle.

Bei veränderlicher Hüllkurve liest der Plan die Steuersumme am Beginn jedes ausgewiesenen Kontrollschritts.
Der Prüfer vergleicht vor der Begrenzung jede gültige Position über abs(Ist − Soll) / Soll bei positivem
Sollwert. Für 1000 und 1005 Hz liegt der relative Fehler bei genau 0,005. Der interne Stützzeitpunkt und
das tatsächlich wirksame Sample erhalten getrennte Marker.

##### Kontrollfall 85

**Unabhängigkeit zweier gebundener Hüllkurven**

Das Prüfprofil verwendet zwei Stimmen gleicher Note 69 mit 1000 Hz Basiswert und Modulationstiefe einer Oktave.
Stimme A besitzt Hüllkurvenwert eins und Stimme B den Wert null. Damit liegen die Zielwerte zugleich bei
2000 und 1000 Hz. Der Prüfer ordnet beide Werte über die Voice-ID zu und vertauscht die Portreihenfolge.
Eine Freigabe in A darf den Zielverlauf von B nicht vorzeitig starten.
Eine ungültige Trackingdefinition scheitert bei der Bindung. Der getrennte Grenzlauf prüft eine überschrittene
obere Zielgrenze über den Begrenzungsstatus und den tatsächlich verwendeten Wert gemäß LH-QA-49.

#### LH-FA-86.a — Serielle und parallele Filtertopologien

Der lineare Referenzrechner multipliziert komplexe Antworten in Serie und addiert sie parallel mit
vorzeichenbehafteten Gewichten und den Phasen ihrer Laufzeiten. Ein Bypass führt den ausgerichteten Eingang.
Bei Auslöschung greift die absolute Toleranz aus LH-QA-50. Für nichtlineare Stufen vergleicht der Prüfer
gerenderte Signale bei gleichem Anfangszustand.

##### Komplexe Zusammensetzung

Für komplexe Stufenantworten und Zweiggewichte mit zusätzlichen Verzögerungen $d_j$ in Frames gilt

```math
H=\sum_j g_j e^{-2\pi i f d_j/f_s}\prod_k H_{jk}(f).
```

Erst nach der Summation bildet der Prüfer den Betrag. Gleiche Zweige mit entgegengesetztem Gain löschen sich
aus.

##### Unabhängige Zeitprobe

Der Prüfer regt jeden Eingang einzeln mit einem Einheitsimpuls an. Er faltet serielle Antworten vollständig
aus und addiert parallele Pfade mit den deklarierten Verzögerungen. Die Zweige (1, 0,5) und (1, −0,5) ergeben
bei Gewicht ½ je Zweig die Antwort (1, 0). Ein destruktiv ausgelöschtes Bin hat keine auswertbare Phase.

Bei gültigem Sollbetrag oberhalb der Auslöschgrenze bildet der Prüfer die Pegeldifferenz gemäß SPEC-065 und
die Phasendifferenz als Argument von Ist mal konjugiertem Soll nach LH-QA-50. Für das Soll null und die
komplexe Antwort (0,0006; 0,0008) beträgt die absolute Abweichung genau 0,001. Ein Winkelvergleich wäre bei
diesem Sollwert unbestimmt.

##### Kontrollfall 86

**Gegenphasige Parallelpfade**

Der Betrag einer einzelnen linearen Stufe sei am Prüfpunkt 0,5 mit Phase null. Zwei identische Stufen
in Serie liefern Betrag 0,25. Im Parallelzweig werden zwei gleiche Antworten mit Gewichten eins und minus
eins bei gleicher Laufzeit exakt ausgelöscht. Der absolute Restpegel ist die relevante Prüfgröße.
Eine zuvor unausgeglichene Differenz von einem Frame ergibt bei einem Viertel der Rate einen Winkel von 90°.
Vor Kompensation beträgt der Betrag der gewichteten Differenz an diesem Punkt rund 0,707107.
Nach Kompensation erwartet der Prüfer erneut null gemäß LH-QA-50.

### Inverse Filteranalyse

#### LH-FA-87.a — Inverse Filterparameteranalyse mit Referenzsignal

##### Übertragung aus dem Kreuzspektrum

```math
H = \frac{\mathbb{E}[Y\,\overline{X}]}{\mathbb{E}[|X|^2]}
```

Der Paarmodus prüft Zeitbezug und Anregung vor der Schätzung. In beobachtbaren Bändern liefert der Quotient
die lineare Antwort. Die Mittelung verwendet dieselben Ausschnitte für Eingang $X$ und Ausgang $Y$.
Der Balken kennzeichnet die komplexe Konjugation. Die Laufzeit
folgt aus Impulsposition und Phasenverlauf. Unangeregte Bänder bleiben maskiert. Zeitvariable und
nichtlineare Profile werden über bekannte Eingänge vorwärts angepasst.

Ein Messpunkt mit fehlender Anregung bleibt auch im Zeitbereichsbericht unsicher. Im linearen Vergleich
werden Phase und Amplitude nur dort gemeinsam geprüft, wo auch die Referenzantwort über der festgesetzten
Gültigkeitsschwelle liegt. Die Laufzeit bleibt ein separater Parameter.

##### Gebundener Fit

Für jede gemessene Stützstelle berechnet der Prüfer die Summe der gewichteten Betragsquadrate aus gemessener
minus modellierter komplexer Übertragung. Die Mittelpunktfrequenz variiert logarithmisch, der Gain in dB. Der
Fit arbeitet nur auf der vorab gültigen Maske. Fallen zwei Parametersätze in dieselbe
Antworttoleranz, protokolliert der Prüfer ihre getrennten Parameterbereiche.

**Auswahl von Typ, Ordnung und Güte.** Der Fit prüft diese feste Liste:

| Typ | Ordnung | Freie Form |
|---|---|---|
| Tiefpass, Hochpass, Allpass | 1 | keine |
| Tiefpass, Hochpass | 2 | Güte 0,1 bis 20 |
| Bandpass, Notch, Allpass | 2 | Güte 0,5 bis 20 |
| Tiefpass, Hochpass nach Butterworth | 3 und 4 | keine |
| Tiefpass, Hochpass als Leiter gleicher Stufen | 3 und 4 | Rückführung 0 bis 0,99 |
| Tiefpass als lineare Diodenleiter gleicher Kapazitäten | 3 und 4 | Rückführung 0 bis 0,99 |
| Tiefpass, Hochpass, Bandpass, Notch, Allpass als zwei gleiche Stufen zweiter Ordnung | 4 | Güte 0,5 bis 20 |
| Bandpass aus Hochpass und Tiefpass in Reihe, je Stufe Ordnung 1 oder 2 nach Butterworth | 2 und 4 | Abstand der Grenzen 0 bis 9 Oktaven |

Für die normierte Variable s des Tiefpasses mit Stufenfrequenz eins lautet die Leiter der Ordnung n
1 / ((1 + s)ⁿ + k). Die Diodenleiter lautet 1 / (D(s) + k) mit den Nennern

```math
D_3=s^3+5s^2+6s+1,\qquad D_4=s^4+7s^3+15s^2+10s+1.
```

Ein Hochpass entsteht durch den Ersatz von s durch 1 / s. Die Tabelle führt die Rückführung als Anteil r der
Stabilitätsgrenze. Diese beträgt k = 8 und 4 für die Leiter dritter und vierter Ordnung, 29 und 18,39 für
die Diodenleiter. Bei r = 0 ist die Leiter eine Kaskade gleicher Pole. Zwei verschiedene RC-Stufen in Reihe
entsprechen dem Eintrag zweiter Ordnung mit einer Güte unter 0,5. Die digitale Antwort folgt aus der
bilinearen Abbildung mit Vorverzerrung an der gesuchten Frequenz.

Die zweistufige Leiter mit Stufenfrequenz f und Rückführung k ist mit dem resonanten Tiefpass zweiter Ordnung
identisch. Dessen Eckfrequenz beträgt f · √(1 + k), die Güte √(1 + k) / 2. Der Bericht führt sie unter diesem Typ.

Die Stützstellen liegen ab 20 Hz bis 20 kHz im Abstand einer Zwölfteloktave und zählen gleich. Damit wiegt
ein Fehler bei 80 Hz so viel wie bei 8 kHz. Der reelle Gain folgt je Versuch aus der Projektion und darf
negativ sein. Der relative Fehler F ist der gewichtete Fehler geteilt durch die gewichtete Energie der
gemessenen Übertragung.

**Startwerte ohne Frequenzraster.** Die Suche unterliegt dem Budget aus LH-QA-27 mit höchstens 256
Auswertungen je Auftrag. Eine Auswertung ist jede Berechnung einer Modellantwort über alle Stützstellen. Die
Startfrequenz folgt deshalb direkt aus der Messung. Der Prüfer bildet den Schwerpunkt der Stützstellenmitten
auf der Oktavachse, gewichtet mit dem Betragsquadrat der komplexen Differenz benachbarter Werte. Je Eintrag
und Startform hält das Profil den Abstand dieses Schwerpunkts von der Eckfrequenz als feste Zahl. Sie stammt
einmalig aus dem Modell bei 632 Hz. Schwerpunkt minus Abstand ergibt die Startfrequenz, begrenzt auf 20 Hz
bis 20 kHz.

Startformen sind die Güten 0,6, 1,2, 3 und 9, die Rückführungen 0, 0,15, 0,5 und 0,9 sowie die Abstände 1,
3, 5 und 7 Oktaven. Bei der Reihe aus Hoch- und Tiefpass ist die Eckfrequenz die geometrische Mitte beider
Grenzen. Jede Grenze ist auf 0,49 · fₛ beschränkt. Alle Einträge zusammen benötigen 79 Auswertungen. Je
Eintrag bleibt die beste Startform.

**Verfeinerung.** Die sechs Einträge mit dem kleinsten Fehler verfeinert der Prüfer reihum mit je einem
gedämpften Gauß-Newton-Schritt. Freie Größen sind der Zweierlogarithmus der Eckfrequenz und die Form, bei
der Güte ebenfalls als Zweierlogarithmus. Die Ableitung ist ein Differenzenquotient mit Weite 10⁻⁴, an der
oberen Grenze rückwärts. Ihr Anteil in Richtung der Modellantwort entfällt, weil der Gain ihn bereits
erfasst. Die Dämpfung λ multipliziert die Diagonale der Normalgleichung mit 1 + λ. Sie beginnt bei 10⁻³,
sinkt nach einer Verbesserung auf ein Zehntel und steigt sonst auf das Zehnfache. Jede Komponente eines
Schritts ist auf ± 1 begrenzt, Werte außerhalb des Bereichs rücken auf die Grenze. Nur eine Verbesserung
ersetzt den Stand.

Ein Schritt mit seinen zwei oder drei Auswertungen ist ein bewerteter Schritt nach LH-FA-38. Ein Eintrag
endet nach drei aufeinanderfolgenden Schritten mit weniger als 0,1 % Verbesserung, nach 32 Schritten oder
bei F unter 10⁻¹³. Die Verfeinerung endet spätestens nach insgesamt 248 Auswertungen. Acht Auswertungen
bleiben für die Gegenprobe zur Identifizierbarkeit reserviert. Reicht das Budget für keinen weiteren
Schritt, gilt der beste gültige Stand.

Liegt der kleinste Fehler der sechs Einträge über 3 · 10⁻³, bleiben Typ und Ordnung unbestimmt. Andernfalls
sind alle Einträge mit F bis zum größeren Wert aus 10⁻⁸ und dem Doppelten des kleinsten Fehlers zulässig.
Unter ihnen gewinnt die kleinste Ordnung, danach der kleinere Fehler. Bleiben verschiedene Typen gleicher
Ordnung zulässig, meldet der Bericht beide und lässt den Typ unbestimmt.

Ein Filter außerhalb der Liste bleibt oberhalb der Fehlerschwelle unbestimmt. Ein Ergebnis bezeichnet den
nach dieser Rangfolge gewählten Eintrag der Liste. Der Bericht nennt dazu die geprüfte Liste und den
Restfehler. Das Manifest zu LH-QA-51 wählt seine Referenzfilter aus LH-FA-78 bis LH-FA-83 unabhängig von
dieser Liste. Ein Referenzfilter ohne passenden Eintrag zählt dort als nicht getroffen.

**Auswahlprobe.** Ein Hochpass dritter Ordnung bei 80 Hz erreicht mit eigener Ordnung einen Fehler unter
10⁻⁸ und behält Ordnung drei. Die vierstufige Leiter mit k = 1 oder 3,8 behält Ordnung vier, ebenso die
Diodenleiter vierter Ordnung mit k = 2 oder 8. Eine reine Rauschantwort liefert über 80 % Restfehler und
bleibt unbestimmt.

Zur Prüfung der Identifizierbarkeit verschiebt die Gegenprobe jeden freien Parameter wie in LH-FA-53.a. Sie
stapelt für jede Richtung die realen und imaginären Differenzen der gültigen Bins. Linear abhängige Spalten
verhindern im lokalen Test eine eindeutige Trennung der beteiligten Parameter.

##### Kontrollfall 87

**Beobachtbares Band mit gültiger Referenz**

Eine Kontrollposition mit Eingangsspektrum zwei und Ausgangsspektrum eins ergibt im Kreuzspektrum zwei und
in der Eingangsleistung vier. Der Betrag der geschätzten Übertragung beträgt 0,5 bei Phase null.
Eine zweite Position ohne Anregung hat den Nenner null und bleibt unbestimmt.
Die Laufzeitprobe vergleicht zusätzlich eine Verzögerung von zwölf Frames bei 48 kHz mit 0,25 ms.
Ein Paarauftrag ohne Referenz scheitert vor der ersten Anpassung. Der explizite Blindauftrag trägt
eine andere Betriebskennung und folgt LH-FA-88.a.

#### LH-FA-88.a — Blinde inverse Filter- und Topologieanalyse

Der Blindmodus erzeugt Quell- und Filterhypothesen mit bis zu drei Stufen einschließlich gemischter Zweige.
Er gruppiert vertauschbare lineare Kaskaden und austauschbare Quellfärbungen nach beobachtbarer Antwort. Die
drei besten tatsächlich ausgewerteten Kandidaten tragen Score und Suchabdeckung. Bei fehlender Anregung
entfällt die eindeutige Familienbehauptung.

##### Blinder Modellvergleich

Für jede zulässige Topologie $T$ minimiert der Prüfpfad über Quellen $s$ und Parameter $p$ den gebundenen
Score

```math
J_T=\min_{s,p}J(x,F_T(s,p)).
```

Die praktische Suche berichtet den besten erreichten Wert und ihr Budget. Gleichwertige Quellmodelle bleiben
sichtbar.

##### Treffer je Topologie

Nach dem Zusammenfassen äquivalenter Antworten zählt der Prüfer eine Zielklasse höchstens einmal je Fall. Bei
120 gültigen Fällen sind für die beiden Grenzen von LH-QA-52 mindestens 72 erste und 96 Treffer in den ersten
drei nötig. Die Menge der alternativ erklärbaren Fälle wird vor dem Fit getrennt fixiert.

Die Blindprobe erzeugt zuerst die Nulltopologie mit Quellmodell allein. Für jeden weiteren Kandidaten
rendert sie dieselbe beschränkte Quellfamilie durch die gebundene Reihenfolge und führt den Vergleich aus
LH-FA-49.a aus. Das Protokoll weist die beste tatsächlich beobachtete Zielfunktion je Topologie aus. Ein
Suchabbruch lässt das mathematische Minimum offen.

Im minimalen Raster für die Quellgegenprobe verwendet der Prüfer eine weiße und eine spektral geneigte
Quellklasse mit dem jeweils durch LH-FA-74.a gebundenen linearen Pegel, soweit das Modell linear im Pegel
ist. Beide Klassen durchlaufen jede kompatible Topologie. Erst der Vergleich mit bekanntem Sollmodell
bewertet Top-1 und Top-3.

##### Kontrollfall 88

**Gleichwertige Quell- und Filterantworten**

Der anregbare Bereich enthält drei Kontrollpositionen. Für die erste Hypothese liefert die Modellquelle
die Beträge (1, 2, 1) und das Filter (1, 0,5, 1). Eine zweite Hypothese besitzt Quelle (1, 1, 1) und
Filter (1, 1, 1). Bei gleicher Phase ergeben beide die Beobachtung (1, 1, 1).
Die Suche prüft die Kandidaten mit denselben Beobachtungsbereichen und bewahrt die nicht unterscheidbaren
Familien als Alternativen. Ein ausgelassenes Band wird im Bericht mit seiner Grenze markiert.
Ein Budgetende nach der zweiten Hypothese behält die beiden Teilstände gemäß SPEC-014.

#### LH-FA-89.a — Adaptive Filterrekonstruktion und Parameterverläufe

Die Verfeinerung rendert stückweise definierte Cutoff-, Drive-, Resonanz- und Hüllkurvenverläufe gegen
dieselbe Beobachtung. Das Prüfraster aus LH-QA-53 wertet identifizierbare Abschnitte im Abstand von 10 ms
aus. Divergente Schritte lassen das beste Patchfragment samt Residuum verfügbar. Bei gelieferter
Kompensation begrenzt das Profil den Korrekturgain und kennzeichnet spektrale Nullstellen.

Die Bewertung nutzt für jeden gültigen Verlauf den Median der relativen Cutoff-Abweichung. Bei den übrigen
Zielparametern werden absolute Abweichungen vom jeweiligen Soll ausgewertet. Das Prüfprofil trennt bekannte
Anregung und blinden Eingang. Eine gelieferte Korrektur startet mit maximal +12 dB normierter Verstärkung
und bleibt bei nicht invertierbaren Stellen begrenzt.

##### Verlaufsraster

Für aufeinanderfolgende Stützframes $a,b$ verwendet das logarithmische Cutoff-Profil

```math
u=(n-a)/(b-a),\quad f_n=f_a(f_b/f_a)^u.
```

Positive Frequenzen und streng steigende Stützzeiten sind erforderlich. Die Mitte liefert das geometrische
Mittel.

##### Glättungsprobe

Für logarithmische Cutoff-Werte c in Oktaven und Abstand T in Sekunden lautet der quadratische
Glättungsbeitrag je Intervall w · (c₂ − c₁)² / T. Zwei gleiche halbe Schritte über je T / 2 ergeben zusammen
denselben Beitrag wie der ganze lineare Schritt. Die Prüfung tastet die resultierende Kurve auf der
Originalzeitachse ab und trennt unidentifizierbare Intervalle.

##### Kontrollfall 89

**Zeitraster der Verfeinerung und begrenzte Inversion**

Bei Prüfabstand 10 ms und 48 kHz liegen die Stützstellen eines 25-ms-Intervalls bei den Frames 0, 480 und 960.
Bei Sollwerten 1000, 2000 und 4000 Hz sowie Schätzungen 1020, 2100 und 3600 Hz entstehen relative Fehler
2 %, 5 % und 10 % mit Median 5 %. Ein im Voraus als unbeobachtbar gebundener Bereich erhält seinen Grund.
Eine technisch fehlgeschlagene Messung innerhalb des gültigen Pflichtrasters erhält den Ausfallstatus.
Eine Nullstelle der Übertragung besitzt keine sichere Inverse. Die maximalen +12 dB des begrenzten
Kontrollpfads entsprechen einem Amplitudenfaktor von rund 3,98107. Divergenz beendet nur den betroffenen Versuch.

### Transformationen und Grundoperationen

#### LH-FA-90.a — Fourier- und Zeit-Frequenz-Transformation · Muss

Das Profil trägt Fenster, Hop, Transformationslänge, Randauffüllung und gültige Originalframezahl gemeinsam
mit den komplexen Koeffizienten.

##### Diskrete Fourier-Transformation und Inverse

```math
X[k] = \sum_{n=0}^{N-1} x[n] e^{-2\pi i kn/N}
```

```math
x[n] = \frac{1}{N}\sum_{k=0}^{N-1} X[k] e^{2\pi i kn/N}
```

$N$ ist die Transformationslänge. Für reelle Eingabe sind DC und ein vorhandener Nyquistwert reell.
Die lokale Phase bezieht sich auf den Fensterbeginn.

##### Periodisches Hann-Fenster

```math
w[n]=\frac{1-\cos(2\pi n/N)}{2}, \qquad 0\le n\lt N
```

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

| Eingabe in Framefolge | Erwartete DFT in Binfolge | Geprüfte Eigenschaft                 |
| --------------------- | ------------------------- | ------------------------------------ |
| (1,0,0,0)             | (1,1,1,1)                 | Unskalierte Vorwärtstransformation   |
| (0,1,0,0)             | (1,-i,-1,i)               | Negatives Vorzeichen im Exponenten   |
| (1,1,1,1)             | (4,0,0,0)                 | Gleichanteil und Fenstersumme        |
| (1,-1,1,-1)           | (0,0,4,0)                 | Nyquist-Komponente bei gerader Länge |

Die inverse Transformation jedes Sollspektrums liefert die ursprüngliche Eingabe. Ein bloßer Roundtrip
könnte zwei vertauschte Vorzeichen oder zwei sich aufhebende Skalierungsfehler verdecken.
Bei der zweiten Probe besitzt der erste positive Bin die Phase von $-\pi/2$. Eine reine Betragsprüfung
kann die Position des Einheitsimpulses nicht unterscheiden.

##### Synthesenormierung

Die Inverse transformiert jeden Frame, multipliziert ihn mit dem Synthesefenster und addiert an der
Originalposition. Parallel addiert sie die Produkte aus Analyse- und Synthesefenster. Sie teilt je gültiger
Position die erste Summe durch die zweite. Zwei Beiträge mit Produkten ¼ und ¾ ergeben Nenner eins. Eine
unbedeckte Pflichtposition macht die Inverse ungültig.

Für eine reelle Analyse der Länge N spiegelt die Rückrechnung jeden positiven inneren Bin k auf N − k mit
konjugiertem Wert. Bei N = 5 liefern die Bins 1 und 2 die Partner 4 und 3. Bei N = 4 erhält nur Bin 1 einen
Partner. DC und der vorhandene Nyquist-Wert müssen für eine reelle Ausgabe die Realitätsprüfung bestehen.

##### Kontrollfall 90

**Rückweg mit getrennter Skalierungsprobe**

Der Kontrolllauf wertet einen konstanten Eingang mit 2049 gültigen Frames auf dem 2048er Raster mit Hop 512 aus.
Die äußersten Zentren liegen bei 0 und 2560 gemäß LH-FA-90.a. Der letzte teilweise belegte Abschnitt speichert
seine Originalframezahl. Die Inverse gibt genau die Positionen 0 bis 2048 zurück.
Die Überlappungsprüfung misst für jeden gültigen Frame den Nenner der Fensterquadrate und den Samplefehler.
Ein zweiter Lauf mit Hop 2048 und einem periodischen Hann besitzt an den Fensternulldurchgängen ungedeckte
Positionen. Die Planung sperrt für diesen Fall die Rekonstruktionszusage vor dem Rückweg.

#### LH-FA-91.a — Musikalische und mehrskalige Transformationen · Soll

Das CQT-Profil verwendet $B$ Bänder je Oktave. Die Bandmitten ab der unteren Frequenz $f_{\min}$ sind

```math
f_k=f_{\min}\,2^{k/B}.
```

Die Inverse verwendet die zum
Analyseprofil gehörigen dualen Fenster einschließlich Randbändern. Fehlende Abdeckung markiert das Profil
als rein analytisch. Das Haar-Profil bildet orthonormale Summen und Differenzen benachbarter Frames. Eine
ungerade Restlänge wird je Ebene festgehalten und beim Rückweg wiederhergestellt.

##### Dual und Haar-Rückweg

Für die endliche Analysematrix A samt Randzeilen löst der kleine Sollrechner das System A* A x = A* c mit
konjugierter Transposition und prüft zuvor vollen Spaltenrang. Der Haar-Zweig berechnet aus dem Paar a,b die
Summe und Differenz jeweils geteilt durch √2. Die gleiche Abbildung kehrt das Paar um. Das Prüfprofil reicht
den ungeraden letzten Wert separat durch und hängt ihn nach der Paarrekonstruktion an.

Im direkten CQT-Gegenlauf setzt der Prüfer Q = 1 / (2 hoch (1 / B) − 1) und die Stützlänge auf aufgerundet(Q
· fₛ / fₖ). Die Zeile je Zentrum ist das auf Fenstersumme eins normierte Hann-Fenster multipliziert mit
exp(−2πi · fₖ · Abstand / fₛ). Die Gegenprobe bindet negative Partner und Randkanäle explizit. Für das reelle
Inversionsproblem stapelt sie Real- und Imaginärzeilen mit den entsprechenden Zielwerten.

##### Kontrollfall 91

**Halbierung des Rasters und Rest bei ungerader Länge**

Bei zwölf Bändern pro Oktave, unterer Frequenz 125 Hz und Bandindex 24 liegt die Bandmitte bei 500 Hz.
Ein Erreichen von Nyquist außerhalb des gebundenen Endbands schließt die betreffende Stützstelle aus.
Der Bericht führt die letzte tatsächlich auswertbare Bandmitte und den gewählten Dualfenstersatz.
Eine Aufnahme mit weniger gültigen Werten als dem Pflichtfenster erhält die Diagnose nach SPEC-049.

Die Haar-Gegenprobe zerlegt (2, 0, 3) zunächst in Summe und Differenz der ersten beiden Werte geteilt durch
die Quadratwurzel aus zwei. Beide Koeffizienten sind $\sqrt{2}$. Die Restprobe 3 bleibt mit Endkennung verfügbar.
Die Inverse rekonstruiert (2, 0, 3). Ohne gültige Restlänge ist der Vergleich eingeschränkt.

#### LH-FA-92.a — Hilbert-, Korrelations- und Cepstrumanalyse · Muss

##### Analytisches Signal und Hilbert-Maske

Die Blockreferenz verwendet die DFT-Konvention aus LH-FA-90.a für $N>0$ reelle Samples.
Die Maske $H_N$ wirkt auf das vollständige komplexe Spektrum $X$ in natürlicher Binreihenfolge.

```math
H_N[k]=
\begin{cases}
1 & k=0 \\
2 & 1\le k\le \lfloor(N-1)/2\rfloor \\
1 & N\text{ gerade und }k=N/2 \\
0 & \text{sonst}
\end{cases}
```

```math
z[n]=\mathrm{IDFT}\left(H_N X\right)[n],
\qquad x[n]=\mathrm{Re}z[n],
\qquad \mathcal H\lbrace x\rbrace[n]=\mathrm{Im}z[n].
```

Die Multiplikation erfolgt binweise. Die Inverse liefert komplexe Samples. Die Maske bezieht sich auf die
Transformationslänge des Referenzausschnitts. Bei Wechsel der Übergabeblockgröße bleibt der Ausschnitt gleich.
Eine leere Eingabe liefert leere Werte und Masken.

| Länge | Gewichte ab Bin 0           | Kontrollpunkt                |
| ----: | --------------------------- | ---------------------------- |
|     1 | (1)                         | Nur Gleichanteil             |
|     2 | (1, 1)                      | Gleichanteil und Nyquist     |
|     8 | (1, 2, 2, 2, 1, 0, 0, 0)    | Bin 4 bleibt einfach         |
|     9 | (1, 2, 2, 2, 2, 0, 0, 0, 0) | Bin 4 erhält den Faktor zwei |

**Vorzeichenprobe.** Für den reellen Vektor $(1,0,-1,0)$ ist $z=(1,i,-1,-i)$.
Die Imaginärteile bilden die positiv orientierte Sinusfolge. Die Hüllkurve ist an allen vier Stellen eins.
Die Folge $(1,-1,1,-1)$ bleibt dagegen rein reell und unverändert. Eine Verdopplung von Nyquist
würde ihren Betrag fälschlich auf zwei anheben.

##### Phase und Momentanfrequenz

```math
A[n] = |z[n]|
```

```math
\varphi[n] = \arg z[n]
```

```math
\Delta\varphi[n] = \arg\left(z[n]\,\overline{z[n-1]}\right)
```

```math
f_{\mathrm{inst}}[n] = \frac{f_s}{2\pi}\Delta\varphi[n]
```

Die Phase steht in Radiant im Hauptintervall $(-\pi,\pi]$. Die Frequenz in Hz gehört zum rechten Frame
des Paares. Für die entfaltete Phase summiert die Auswertung die gültigen Schritte ab dem ersten gültigen
Phasenwert eines zusammenhängenden Abschnitts. Ein Übergang von 179° nach −179° liefert einen Schritt von +2°.
Bei 48 kHz entspricht dieser Schritt rund 266,67 Hz.

| Zustand am Frame n                                     | Hüllkurve    | Phase           | Momentanfrequenz                          |
| ------------------------------------------------------ | ------------ | --------------- | ----------------------------------------- |
| Analytischer Betrag null                               | Gültige Null | Unbestimmt      | Unbestimmt                                |
| Erster gültiger Wert nach Start, Lücke oder Nullbetrag | Betrag       | Neuer Hauptwert | Unbestimmt                                |
| Zwei benachbarte gültige Werte im selben Abschnitt     | Betrag       | Gültig          | Aus der Phasendifferenz                   |
| Ende eines Übergabeblocks mit gültigem Anschluss       | Betrag       | Fortlaufend     | Vorwert aus demselben Abschnitt verwenden |

Die Referenz prüft den Betrag des komplexen Signals. Ein Nulldurchgang des reellen Eingangs kann mit
einem gültigen Imaginärteil zusammenfallen. Die Maskierung erfolgt vor jeder Phasenauswertung.
Fehlende Phase und Frequenz erhalten getrennte Gültigkeitsfelder gemäß SPEC-003. Das Modul erhält die
zuletzt gültige komplexe Probe nur bis zur nächsten Unterbrechung der Evidenz.

**Maskenprobe.** Die Eingabe $(2,0,0,0)$ ergibt $z=(2,i,0,-i)$. Die folgende Tabelle gilt bei 48 kHz.

| Frame | Betrag in FS | Phase in Radiant | Momentanfrequenz in Hz |
| ----: | -----------: | ---------------: | ---------------------: |
|     0 |            2 |                0 |             unbestimmt |
|     1 |            1 |              π/2 |                 12 000 |
|     2 |            0 |       unbestimmt |             unbestimmt |
|     3 |            1 |             -π/2 |             unbestimmt |

Der letzte Frame beginnt einen neuen Phasenverlauf. Eine Differenz zwischen Frame 1 und Frame 3 würde
die Nullstelle überbrücken. Bei vollständiger Stille bleiben alle Beträge null und beide Masken zeigen
an jeder Position ungültig. Der Abnahmevergleich prüft die Masken getrennt vom RMS-Fehler aus LH-QA-56.

##### Hüllkurve und Amplitudenmodulation

Für einen reinen Kosinusträger und eine reelle Amplitudenfunktion $a(t)$ gilt bei strikter spektraler
Trennung nach Bedrosian die folgende Identität. Das Spektrum von $a$ liegt vollständig unterhalb der
Trägerfrequenz $f_c$ im Betrag. Im diskreten Kontrollfall bleiben alle Seitenbänder unter Nyquist.

```math
x(t)=a(t)\cos(2\pi f_c t)
\quad\Longrightarrow\quad
z(t)=a(t)e^{2\pi i f_c t},
\qquad |z(t)|=|a(t)|.
```

Für eine nichtnegative Modulation stimmt der Betrag mit $a(t)$ überein. Bei einem Vorzeichenwechsel verliert
der Betrag das Vorzeichen. Bei überlappenden Spektren kann schon die Trennung von Modulator und Träger
scheitern. Die Anwendung als Effektmerkmal folgt der Gegenprobe aus LH-FA-18.a.

##### Normierte Korrelation

Die normierte Korrelation nutzt die Menge $I_k$ aller gültigen Paare beim Lag $k$. Bei positiven Normen gilt

```math
\rho[k]=\frac{\sum_{n\in I_k}x[n]y[n+k]}
{\sqrt{\sum_{n\in I_k}x[n]^2}\,\sqrt{\sum_{n\in I_k}y[n+k]^2}}.
```
Für $N$ und $M$ Samples umfasst ein Lag $k$ genau die ganzen $n$ mit $0\le n\lt N$ und $0\le n+k\lt M$.
Beide Normen verwenden ausschließlich diese Paare. Das Ergebnis je Lag trägt k, Paarzahl und Status.

| Bedingung in Prüfpriorität    | Status            | Wert                           |
| ----------------------------- | ----------------- | ------------------------------ |
| Keine Paare                   | keine Überdeckung | null (JSON)                    |
| Mindestens eine Norm ist null | Nullnorm          | null (JSON)                    |
| Beide Normen positiv          | gültig            | Quotient, auf [−1, 1] begrenzt |

**Verzögerungsschätzung.** Die vollständige Korrelationsfolge bleibt einschließlich Randwerten verfügbar.

##### Mindestüberdeckung

Für die Suche legt das Profil vor der Messung ein inklusives Lagintervall und eine Mindestpaarzahl fest.
Ohne Einschränkung gilt $[1-N,M-1]$ für nichtleere Eingaben. Die Standarduntergrenze beträgt

```math
P_{\min}=\max\left(2,\left\lceil\frac{\min(N,M)}{2}\right\rceil\right).
```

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

##### Reelles Cepstrum

Der Prüfer bildet das vollständige symmetrische Logbetragsspektrum mit positiver Profiluntergrenze und
invertiert nach LH-FA-90.a. Ein konstanter Betrag zwei liefert bei natürlichem Logarithmus den Wert ln(2) auf
Position null und sonst null. Die Quefrenz eines Index j beträgt j / fₛ Sekunden in der positiven Hälfte. Die
periodische Spiegelposition zählt einmal je Paar.

Für das analytische Signal vergleicht der Prüfer den Hilbert-Pfad zusätzlich mit dem Faltungswert der
gebundenen FIR-Näherung innerhalb ihres gültigen Nutzbands nach Abzug der deklarierten Laufzeit. Den
Phasenzuwachs ordnet er dem Paar aus Vorgänger und aktuellem Frame zu. Hinter einer Lücke benötigt der Pfad
erneut zwei gültige Werte.

##### Kontrollfall 92

**Positive und negative Lagachse**

Die technische Probe verwendet die kurze Folge (0, 1, 0, 0, 0) und das Gegenstück (0, 0, 0, 1, 0).
Bei Lag zwei sind die drei überdeckten Werte identisch. Der Quotient beträgt eins und die Paarzahl erreicht
die Standardgrenze drei. Der Austausch der Argumente ergibt Lag minus zwei.
Bei einer auf [−1,1] begrenzten Suche liegt der ursprüngliche Treffer außerhalb des vereinbarten Bereichs.
Die Auswertung prüft den maximalen Lag nur innerhalb der gültigen Werte.
Die Phasenprobe setzt einen Nulldurchgang des Realteils neben die vollständige Nullstelle aus LH-FA-92.a.
Ein Lagintervall [2,−2] scheitert gemäß SPEC-049 vor der ersten Produktsumme.

#### LH-FA-93.a — Faltung und lange Impulsantworten · Muss

Für jeden Ausgang summiert der Operator die linearen Faltungen aller zugeordneten Eingangskanäle mit ihren
jeweiligen Impulsantworten. Partitionen tragen den Zeitversatz des ersten IR-Frames. Überlappungen werden
addiert und der Rest bei EOF einmal ausgegeben. Eine Impulsantwort umfasst höchstens die Länge aus SPEC-080,
bei 48 kHz also 480 000 Frames je Kanal. Eine längere Antwort weist die Planung mit SPEC-011 samt Länge und
Grenze ab. Für positive Längen N und M entstehen N+M−1 Frames, bei
leerem Operanden null. Ein Einheitsimpuls dient als Ausrichtungsprobe.

##### Partitionssumme

Bei Teilstücken der Länge $B$ und auf mindestens $2B-1$ aufgefüllten DFTs gilt pro Ausgang $o$ und Block $m$

```math
V_{om}=\sum_i\sum_{j=0}^{P-1}H_{oij}X_{i,m-j}.
```

Negative Eingangsindizes liefern null. Die inverse DFT addiert ihren Überhang zum Folgeblock und leert den
letzten Rest.

##### Blockübergang

Die Kontrolle faltet die Werte (1, 2, 3) mit (1, −1) direkt zu (1, 1, 1, −3). Bei Partition zwei trägt der
erste Block −2 zum Index 2 bei. Der zweite addiert dort 3. Erst der Flush gibt den letzten Wert −3 frei. In
einer Kanal-Matrix zählt jeder gebundene Eingang genau einmal pro Ziel und Partition.

##### Kontrollfall 93

**Blockfaltung mit ausstehendem letzten Frame**

Die Gegenrechnung verwendet Eingang (1, 2, −1) und Antwort (1, 0,5). Das erste Ausgangssample übernimmt eins,
das zweite summiert 2 und 0,5. Der dritte Wert ist −1 plus eins und der Restbeitrag −0,5.

```math
(1,2,-1)*(1,0{,}5)=(1,2{,}5,0,-0{,}5).
```

Bei Blockteilung direkt vor dem letzten Eingangswert muss der Dienst die noch offene Eins in die Position
zwei addieren. Ein zweites EOF fügt keine weitere Kopie des Restwerts an.
Die Probe mit leerem Operanden liefert null gültige Frames. Eine unvereinbare Matrix scheitert vor Berechnung
der einzelnen Kanalantworten.

#### LH-FA-94.a — Allgemeines FIR-/IIR-Filterdesign und Filterbänke · Muss

Das Entwurfsprofil erzeugt linearphasige FIR-Koeffizienten durch gewichtete Approximation und IIR-Abschnitte
aus transformierten Prototypen. Der Import normiert den führenden Nennerkoeffizienten und prüft Polradien
vor Aktivierung. Der Export enthält Rate, Koeffizientenreihenfolge und Verzögerung. Im rekonstruierbaren
Profil bilden 2–8 Bänder durch Differenzen benachbarter laufzeitgleicher Tiefpässe und einen komplementären
Rest die verzögerte Eingangssumme.

##### Rekonstruktion der Filterbank

```math
H_1 = T_1
```

```math
H_i = T_i-T_{i-1}, \qquad 2\le i\lt B
```

```math
H_B = D-T_{B-1}
```

```math
\sum_{i=1}^{B}H_i = D
```

Bei $B$ Bändern sind die $T_i$ Tiefpässe und $D$ die gemeinsame Verzögerung.
Bei zwei Bändern gilt direkt $T_1+(D-T_1)=D$. Die Messung erfolgt ohne nachträgliche Verstärkungskorrektur.

##### Differenzengleichung des normierten Filters

```math
y[n] = \sum_{k=0}^{M} b_k x[n-k] - \sum_{k=1}^{N} a_k y[n-k]
```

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

```math
A_p =20\log_{10}\left(
\frac{\max_{0\le f\le f_p}|H(f)|}{\min_{0\le f\le f_p}|H(f)|}\right) \le 0{,}5\,\mathrm{dB}
```

```math
A_b =-20\log_{10}\left(\max_{f_b\le f\le f_s/2}|H(f)|\right) \ge 60\,\mathrm{dB}
```

Ein Durchlassminimum null verletzt die erste Grenze. Bei exakt verschwindendem Sperrmaximum trägt das
Protokoll den Status „vollständig unterdrückt“. Die Prüfung vergleicht direkt mit der linearen Grenze
$10^{-3}$. Laufzeitdiagnosen speichern hierfür keine unendliche Zahl.

Die Planung prüft $0\lt f_p\lt f_b\lt f_s/2$, positive endliche Toleranzen und die maximal zulässige Länge oder
Ordnung. Das Prüfprofil bindet alle Werte vor dem Lauf. Eine unzulässige Eingabe liefert SPEC-011.
Ein erschöpftes Entwurfsbudget liefert SPEC-014 samt zuletzt geprüfter Länge und verfehlter Messgröße.

##### FIR-Entwurf mit gewichteter Fehlerenergie

Die Referenz prüft ungerade Längen $L=2M+1$ aufsteigend ab drei bis einschließlich 255.
Die Impulsantwort ist symmetrisch. Das lineare Phasenglied enthält $M$ Frames Gruppenlaufzeit.
Die reelle Amplitudenfunktion $A$ besitzt pro Ordnung genau einen freien Kosinuskoeffizienten.

```math
H(e^{i\omega}) = e^{-iM\omega} A(\omega)
```

```math
A(\omega) = \sum_{j=0}^{M} c_j \cos(j\omega)
```

```math
h[M] = c_0, \qquad h[M-j]=h[M+j]=\frac{c_j}{2},\quad 1\le j\le M
```

Das Profil gewichtet den Fehler im Sperrband vor dem Quadrieren mit 25 und den im Durchlassband mit eins.
Die Zielfunktion integriert beide Bereiche unabhängig vom Raster der nachfolgenden Abnahme.
Für die beiden Kreisfrequenzen $\omega_p$ und $\omega_b$ gilt

```math
J_{\mathrm{FIR}} =
\int_0^{\omega_p}(A(\omega)-1)^2\,\mathrm d\omega
+625\int_{\omega_b}^{\pi}A(\omega)^2\,\mathrm d\omega.
```

**Koeffizientenbildung.** Die Hilfsfunktion $U_j$ integriert die jeweilige Kosinusfunktion von null bis $w$.
Die gerade Symmetrie des Kosinus erlaubt negative Differenzindizes.
Für Zeilen und Spalten $0\le i,j\le M$ entsteht das System $Gc=b$.

```math
U_j(w) =\begin{cases}w & j=0 \\ \sin(jw)/j & j\ne 0\end{cases}
```

```math
V_j =U_j(\omega_p)+625\left(U_j(\pi)-U_j(\omega_b)\right)
```

```math
G_{ij} =\frac{V_{i-j}+V_{i+j}}{2}, \qquad b_i=U_i(\omega_p)
```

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

| Kontrollgröße bei 48 kHz               | Erwarteter Wert im Referenzentwurf |
| -------------------------------------- | ---------------------------------: |
| Erste geeignete Länge                  |                            37 Taps |
| Ordnung und Gruppenlaufzeit            |     36 und 18 Frames bzw. 0,375 ms |
| Mittlerer Tap                          |                     0,233358601613 |
| Je erster Nachbar der Mitte            |                     0,211816426905 |
| Je zweiter Nachbar der Mitte           |                     0,154853774343 |
| Durchlasswelligkeit auf dem Prüfraster |                   rund 0,252512 dB |
| Sperrdämpfung auf dem Prüfraster       |                  rund 61,652335 dB |

Die gerundeten Kontrollwerte dienen der Diagnose. Für die Berechnung des Gesamtgangs verwendet der Prüfer
alle exportierten Koeffizienten mit ihrer tatsächlichen Präzision.
Ein Impuls ab Frame null liefert zuerst $h[0]$, den mittleren Tap an Frame 18 und den letzten an Frame 36.

##### Butterworth-Entwurf aus zwei Bandkanten

Der freie IIR-Entwurf nach LH-FA-94.a bestimmt die erforderliche Ordnung aus den beiden Pegelgrenzen.
Die Syntheseprofile LH-FA-79.a mit fest bestellter Ordnung zwei bis vier behalten ihre eigene Vorgabe.
Für die Durchlassgrenze $A_p$ und die Sperrdämpfung $A_b$ in dB rechnet der Entwurf beide Frequenzen vor.

```math
u_p =\tan(\pi f_p/f_s), \qquad u_b=\tan(\pi f_b/f_s)
```

```math
N =\left\lceil
\frac{\ln\left((10^{A_b/10}-1)/(10^{A_p/10}-1)\right)}
{2\ln(u_b/u_p)}
\right\rceil
```

```math
u_c =\frac{u_p}{(10^{A_p/10}-1)^{1/(2N)}}, \qquad
f_c=\frac{f_s}{\pi}\arctan(u_c)
```

Die Referenz verwendet die niedrigste positive Ordnung, die die Vorgaben erfüllt.
Eine zu niedrige freigegebene Maximalordnung verhindert die Bindung. Der Entwurf kontrolliert die Grenzen
nochmals am fertigen Filter. Für die konjugierten Pole der linken Halbebene gilt

```math
p_j=u_c\exp\left(i\pi\frac{2j+N+1}{2N}\right),
\qquad z_j=\frac{1+p_j}{1-p_j}, \qquad 0\le j\lt N.
```

Ein konjugiertes Paar mit digitalem Pol $z_j$ bildet den Nenner $(1,-2\mathrm{Re}z_j,|z_j|^2)$
und den Zähler $(1,2,1)$. Ein verbleibender reeller Pol bildet den Nenner $(1,-z_j)$ und den Zähler $(1,1)$.
Jede Sektion multipliziert ihren Zähler mit dem Quotienten aus Nennersumme und Zählersumme.
Die Sektionen laufen in aufsteigender Folge der Polradien. Bei gleichen Radien entscheidet der positive Polwinkel.

**Kontrollfall.** Das 4-/8-kHz-Profil bei 48 kHz liefert Ordnung 11, fünf Zweiersektionen und eine Einzelstufe.
Die gemeinsame Grenzfrequenz beträgt rund 4380,6253 Hz. Die unabhängige Kontrolle verwendet anstelle der
rekursiven Ausführung die direkte Dämpfung in dB.

```math
A(f)=10\log_{10}\left(1+\left(\frac{\tan(\pi f/f_s)}{u_c}\right)^{2N}\right).
```

Bei 4 kHz ergeben sich 0,5 dB, bei 8 kHz rund 64,20938 dB. Bei Nyquist gilt der Grenzwert der Übertragung null.
Im Gegensatz zum symmetrischen FIR trägt der IIR-Export eine frequenzabhängige Gruppenlaufzeit.
Der Bericht nennt Referenzfrequenz und Laufzeit je Messpunkt in Frames.

##### Sektionen, Import und Wiederaufnahme

Pro Zweiersektion führt die transponierte Direktform II zwei getrennte Zustände $s_1,s_2$ je Kanal.
Der Renderer bildet die beiden neuen Werte aus demselben alten Zustand. Die folgende Sektion erhält den
aktuellen Ausgang der vorigen Sektion.

```math
y = b_0 x+s_1
```

```math
s'_1 = b_1x-a_1 y+s_2
```

```math
s'_2 = b_2x-a_2 y
```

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

##### Entwurfskontrolle

Die lineare Kleinprobe bildet auf dem festen Raster je Frequenzpunkt eine Zeile der Cosinusbasis. Sie
multipliziert Zeile und Sollwert mit der Wurzel des Fehlergewichts und löst per QR. Bei Gewicht vier
verdoppeln sich beide. Für IIR prüft der Prüfer jede Polstelle nach Diskretisierung. Ein Gegenversuch addiert
die Filterbank mit komplexer Phase vor dem Vergleich mit dem verzögerten Impuls.

Für den IIR-Tiefpass der Gegenprobe löst der Plan die Ungleichung aus LH-FA-79.a nach p auf. Für positive
Dämpfungen Aₛ > Aₚ und vorverzerrte Frequenzen uₛ > uₚ > 0 ist p mindestens ln((10 hoch (Aₛ / 10) − 1) /
(10 hoch (Aₚ / 10) − 1)) geteilt durch (2 · ln(uₛ / uₚ)). Die erste zulässige ganze Ordnung bestimmt den
Versuch. Der Referenzcutoff hat den vorverzerrten Wert uₚ geteilt durch (10 hoch (Aₚ / 10) − 1) hoch (1 /
(2p)). Die Rückabbildung ist fₛ · atan(Wert) / π. Die Stufen folgen LH-FA-79.a.

##### Kontrollfall 94

**Polgrenze nach der Normierung**

Die Importprobe skaliert alle Koeffizienten der Rückleseprobe dieses Abschnitts mit demselben Faktor zwei.
Die normierte Impulsfolge bleibt unverändert. Zwei komplexe Pole mit Radius 0,999 besitzen noch gültige
Kleinsignalstabilität. Ein Pol mit Radius eins sperrt den Import gemäß LH-FA-94.a.
Die Prüfung wiederholt die Entscheidung nach der Umwandlung in die vorgesehene Zielgenauigkeit.
Ein auf eins gerundeter Pol ist im Zielprofil ungültig. Die zugehörigen Koeffizienten bleiben zusammen mit
Eingangsgenauigkeit, Zielpräzision und Sektionskennung im Diagnosebericht verfügbar.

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

```math
R(x) = \left\lfloor x+\frac{1}{2}\right\rfloor, \qquad x\ge 0
```

```math
B(n) = R\left(n\,\frac{f_{\mathrm{out}}}{f_{\mathrm{in}}}\right)
```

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

##### Interpolationskern

Das Kontrollprofil verwendet m = min(1, Ausgangsrate / Eingangsrate) und c = 0,9 · m. Für Abstand d vom
gebrochenen Lesepunkt ist das Gewicht c · sinc(c · d) · w(d) mit sinc(x) = sin(πx) / (πx) und sinc(0) = 1. Das
Fenster w ist ein Kaiser-Fenster mit β = 7 und halber Länge 24 / m Eingangsframes. Außerhalb ist es null.
Der Kern dividiert durch die volle Gewichtssumme vor Nullfortsetzung.

Der Durchlassbereich endet bei 0,8 der kleineren Nyquistfrequenz. Der −6-dB-Punkt liegt bei 0,9 der
kleineren Nyquistfrequenz. Der Sperrbereich beginnt an der kleineren Nyquistfrequenz. Dort und darüber
gelten die 60 dB aus LH-FA-95. Bei je 16 Lesephasen für 48 auf 44,1 kHz, 48 auf 16 kHz, 192 auf 8 kHz und
gleiche Raten beträgt die Abweichung im Durchlassbereich höchstens 0,004 dB und die Dämpfung mindestens 66
dB. Der Test vergleicht gegen direkte Auswertung für jede rationale Phase.

Für den Frequenzgang der gebundenen Polyphase wertet der Prüfer an jedem Messpunkt die Summe der Gewichte
mal exp(−2πi · f · d / Eingangsrate) aus. Bei fehlender DC-Summe sperrt er die Phase. Bei Normalisierung
bleibt ein konstantes Signal im vollständig gestützten Innenbereich konstant. Außerhalb des Intervalls gilt
die deklarierte Randregel.

##### Kontrollfall 95

**Absolute Phase beim Restblock**

Bei 44,1 auf 48 kHz ist das gekürzte Verhältnis 160/147. Ein Intervall mit 147 Frames erzeugt 160 Frames.
Die drei aufeinanderfolgenden Eingabeteile mit Längen 49, 49 und 49 enden bei Zielgrenzen 53, 107 und 160.
Die gültigen Ausgangslängen sind deshalb 53, 54 und 53. Eine unabhängige Rundung jedes Teilblocks würde
einen Frame verlieren. Bei gleicher Rate und Versatz null bleibt ein einzelner Frame erhalten.
Für eine vorgezogene Zielposition um 0,5 Frames benötigt die Verarbeitung einen ausgewiesenen Vorlauf.
Fehlt diese Bindung, scheitert der Auftrag vor Freigabe des ersten Samples.

#### LH-FA-96.a — Quantisierung, Dither, Noise Shaping und DC-Korrektur · Soll

Die DC-Messung bildet den Mittelwert je Kanal des gewählten Intervalls. Bei aktivierter Korrektur wird
dieser vor der Quantisierung abgezogen. Das TPDF-Profil addiert die Differenz zweier unabhängiger
gleichverteilter Zufallswerte in LSB. Noise Shaping führt den profiliert gefilterten Quantisierungsfehler
zurück. Ein neutraler Floatpfad umgeht alle drei Stufen. Seed und Übersteuerungsstatus begleiten die
Ausgabe.

##### Fehlerrückführung

Für Schrittweite $q$, zentrierten Eingang $x$, Dither $d$ in LSB und kausale Rückführung gilt im Prüfprofil

```math
v_n=x_n+qd_n-\sum_{i=1}^p b_i e_{n-i},\quad y_n=q\mathrm{clip}(\mathrm{round}(v_n/q),l,h),\quad e_n=y_n-v_n.
```

Die Codegrenzen sind ganze Zahlen. Der Fehlerspeicher startet bei null. Übersteuerung wird vor Begrenzung
erfasst.

##### Dither-Gegenlauf

Zwei gleichverteilte unabhängige Zufallszahlen mit Varianz 1/12 liefern als Differenz Varianz 1/6 in LSB².
Für den Vergleich mit und ohne Rückführung verwendet der Prüfer denselben Startzustand und dieselbe
Ditherfolge. Er integriert die Fehlerleistung auf der gleichen Bandmaske. Bei Sättigung prüft er zusätzlich
den Status und den tatsächlich gespeicherten Fehler.

Im Prüfprofil erster Ordnung mit b₁ = 1, Schritt eins, Eingang 0,25, Dither null und leerem Zustand ergeben
die ersten beiden ungerundeten Werte 0,25 und 0,5. Die Rundung zur geraden Zahl liefert zweimal null. Der
dritte Wert 0,75 ergibt eins. Der Sollprüfer kontrolliert damit das Vorzeichen der Rückführung und die
Erhaltung des Zustands bei Blockwechsel.

##### Kontrollfall 96

**Reihenfolge bei DC und Dither**

Für die Folge (0,5, 0,25, 0, −0,25) beträgt der Mittelwert 0,125.
Nach Subtraktion liegen die vier Werte bei 0,375, 0,125, −0,125 und −0,375. Der neue Mittelwert ist null.
Ein Testadapter gibt als unabhängige Zufallsziehungen 0,75 und 0,25 vor. Die Dreiecksstörung ist dann
+0,5 Zielstufen. Bei umgekehrter Reihenfolge ergibt sich −0,5. Die beiden Ziehungen erfolgen je tatsächlich
quantisierter Probe mit getrenntem Kanalbezug. Der unveränderte Pfad aus LH-FA-27.a verbraucht für
ausgeschaltete Ditherung keine der beiden Zufallsziehungen.

### Klangmerkmale und Trennung

#### LH-FA-97.a — Oberton-, Inharmonizitätsanalyse und Partial Tracking · Muss

Eine Zuordnung mit Kosten für Frequenz-, Phasen- und Pegelsprünge verbindet Peaks benachbarter Fenster. Je
Spur erscheinen ID, Intervall, Frequenz, Pegel, gültige Phase und Abweichung vom Sollpartial.

```math
\Delta_{\mathrm{Cent}}=1200\log_2\left(\frac{f_{\mathrm{partial}}}{k f_0}\right)
```

$k$ ist die Ordnung des Teiltons zur Grundfrequenz $f_0$.
Als Ordnung gilt die nächste positive Ganzzahl zu $f_{\mathrm{partial}}/f_0$ bis 32. Ein Teilton zählt als
harmonisch, wenn der Betrag des Medians seiner Abweichung über die Spur höchstens 25 Cent beträgt. Andernfalls und
bei höherer Ordnung zählt er als inharmonisch. Ohne gesicherte Grundfrequenz bleibt die Klasse unbestimmt.
Beide Klassen erscheinen in getrennten Listen. Bei 200 Hz Grundfrequenz ist ein Teilton mit 604 Hz bei rund
11,5 Cent harmonisch, einer mit 612 Hz bei rund 34,3 Cent inharmonisch.
Kreuzungen mit gleichwertigen Zuordnungen bleiben mehrdeutig. In den 100-ms-Fenstern nach LH-QA-58
zählt jeder Referenzpartial höchstens einmal.

##### Zuordnungskosten

Für eine aktive Spur bildet der Prüfer die Prognosephase als alte Phase plus 2π · alte Frequenz · Hop / fₛ.
Die Kosten addieren gewichtete Beträge des Centsprungs, des auf ±π reduzierten Phasenrests und der
dB-Änderung jeweils geteilt durch die gültige Skala. Die Zuordnung minimiert die Gesamtkosten unter den
zulässigen Paarungen maximaler Paarzahl. Die Abweichung der Ordnung j bezieht sich auf j mal Grundfrequenz.

Das kleine Kontrollprofil prüft alle Teilpaarungen der gültigen Nachbarpeaks mit den zugelassenen
Sprunggrenzen. Es maximiert die Anzahl zulässiger Paare und minimiert unter diesen die Summe der genannten
Kosten. Ein Rest von vier Cent bei Skala acht Cent trägt mit Einheitsgewicht 0,5 bei. Neue Peaks starten neue
IDs, ausgelaufene Spuren erhalten ein exklusives Ende. Abnahmekosten und interne Spurkosten bleiben getrennt.

##### Kontrollfall 97

**Partialzuweisung bei Kreuzung**

Im gebundenen Zweifenstervergleich haben die Spuren A und B bei gleicher Pegel- und Phasenlage die Frequenzen
990 und 1010 Hz. Im Folgeraster existiert nur ein gemeinsamer Peak bei 1000 Hz.
Beide absoluten Frequenzabstände ergeben 10 Hz. Im isolierten Hz-Kostenprofil ohne weiteren Beitrag herrscht
Gleichstand. Nur ein Peak mit zwei möglichen Bindungen geht in die Evidenz ein.
Die anschließende Trennung bei 990 und 1010 Hz beweist für sich allein keine frühere Spuridentität.
Bei Stille entstehen null bestätigte Partialspuren, eine negative Rasterdauer scheitert an der Planung.

#### LH-FA-98.a — Formant-, LPC- und spektrale Hüllkurvenanalyse · Muss

Die Analyse löst die normalisierten Autokorrelationsgleichungen per Levinson-Durbin und prüft die
Reflexionskoeffizienten auf Betrag kleiner eins. Für einen komplexen Pol p liefern Winkel und Radius die
Resonanzfrequenz und die Bandbreite in Hz.

```math
B=-\frac{f_s}{\pi}\ln |p|
```

Schwach angeregte Formanten bleiben maskiert. Stille
liefert keine belastbare Schätzung. Instabile Modelle werden zur Rücksynthese abgewiesen.

Die LPC-Ordnung ist kleiner als die Zahl der gültigen Beobachtungen. Die Modellantwort $1/A(z)$ liefert die
spektrale Hülle auf dem Frequenzraster. Die ersten drei belegbaren Formanten werden aufsteigend ausgegeben.
Ein unzureichend angeregter Resonanzbereich trägt einen eigenen Grund.

Die Hüllkurve des Referenzprofils wird aus der stabilen Vorhersageantwort je Kanal berechnet. Für die drei
ersten identifizierbaren Resonanzen liefert der Bericht Polwinkel, Bandbreite und Evidenz im angeregten
Frequenzbereich. Fehlende Anregung bleibt von einer tatsächlich fehlenden Resonanz unterscheidbar.

##### Polgeometrie

Für die positiv drehende Hälfte eines konjugierten Polpaars mit Radius zwischen null und eins gilt

```math
f=f_s\arg(p)/(2\pi),\qquad B=-f_s\ln|p|/\pi.
```

Reelle Pole liefern keine eigenständige Formantpaarung. Instabile Modelle scheiden vor der Zuordnung aus.

##### Rekursion der Prädiktion

Für A(z) = 1 + Σ aⱼ z⁻ʲ beginnt der Löser bei Fehlerenergie r[0] der Autokorrelation. In Ordnung m ist der
neue Reflexionswert κ = −(r[m] + Σ aⱼ · r[m−j]) / Fehlerenergie mit den bisherigen Indizes 1 bis m−1. Er
setzt aₘ = κ und aktualisiert jeden alten Wert aus dem alten Stand um κ · aₘ₋ⱼ. Die Energie wird mit 1 − κ²
multipliziert. Bei r[0] = 1 und r[1] = 0,5 ergibt sich κ = −0,5 und Restenergie 0,75.

Für den zugehörigen positiven Polwinkel θ ist die Frequenz θ · fₛ / (2π). Das Modell liefert die
Leistungshülle als Restenergie dividiert durch das Betragsquadrat des Prädiktionspolynoms am Einheitskreis.
Für positive Startenergie mit Betrag von κ ab eins sperrt der Plan die betroffene Ordnung vor der nächsten
Division.

Für den Referenzlöser gilt r[k] = Summe über die Produkte x[n] · x[n − k] für n ab k bis zum letzten
Fensterwert. Die Normierung teilt alle Einträge durch denselben positiven Wert r[0] und speichert diesen
für die Rückskalierung der Restenergie. Nach der Nullstellenbestimmung prüft die Gegenprobe den Polynomrest
vor der Zuordnung zur Resonanz.

Im direkten Kontrollpfad setzt der Prüfer vor der Rekursion die Fensterwerte ein und prüft nach jeder
Ordnung die Rekursion durch Multiplikation der Toeplitzmatrix mit dem aktuellen Koeffizientenvektor. Bei
Restenergie null endet die Erweiterung. Für ein konjugiertes Paar berichtet er nur den Pol mit positivem
Winkel.

##### Kontrollfall 98

**Polpaar und fehlende Anregung**

Bei 48 kHz, Polwinkel $\pi/8$ und Betrag $\exp(-\pi/480)$ liefert die Referenz 3000 Hz Mittenfrequenz und
100 Hz Bandbreite. Den Betrag teilt der Bericht als rund 0,993476 mit. Eine Eingabe mit ausschließlich
tiefen Anteilen kann den Sollpol formal enthalten, ohne ihn in der Schätzung hinreichend anzuregen.
Solche Bereiche erhalten eine Gültigkeitsmaske. Bei 16 gültigen Samples und Ordnung 16 fehlt der geforderte
Freiheitsgrad. Ein Pol auf dem Einheitskreis verhindert die Nutzung zur Rücksynthese.

#### LH-FA-99.a — Mel-Spektrogramm und MFCC · Soll

##### Mel-Skala

Das Profil projiziert das Leistungsspektrum auf dreieckige Mel-Bänder. Für $f$ in Hz gilt

```math
m(f)=2595\log_{10}\left(1+\frac{f}{700}\right).
```

Das Profil hält Bandkanten, Fenster und Referenzleistung fest. Jedes Dreieck hat die Spitzenhöhe eins wie in
LH-FA-136.a. Eine Flächennormierung entfällt. Die orthonormale DCT-II verarbeitet den
natürlichen Logarithmus der auf den Profilboden begrenzten Bandenergien. Bei Stille bleibt der Vektor
endlich. Delta-Werte benötigen ihr eigenes Zeitfenster.

##### Cepstrale Projektion

Für $M$ positive Mel-Bandenergien nach Profiluntergrenze lautet die orthonormale DCT zweiter Art

```math
c_k=a_k\sum_{j=0}^{M-1}\ln(E_j)\cos(\pi k(j+1/2)/M).
```

Der Faktor beträgt bei null $1/\sqrt M$, sonst $\sqrt{2/M}$. Konstante Logenergie trägt nur zum Gleichanteil
bei.

##### Bandintegration

Jedes Dreieck mit Grenzen l < m < h erhält links (f − l) / (m − l) und rechts (h − f) / (h − m), außerhalb
null. Bei f = m zählt der Wert eins genau einmal. Die Summe aus Binleistung mal Gewicht ergibt die
Bandenergie. Die unabhängige Mel-Probe in LH-FA-141.a verwendet ihre eigene Skalierung. Bei identischen
Grenzen scheitert die Profilbindung vor dem Logarithmus.

##### Kontrollfall 99

**Logarithmus und erste Cepstralkomponente**

Die Kontrollgruppe injiziert vier bereits normierte Bandenergien mit demselben Wert $e$ als Eulersche Zahl.
Nach natürlichem Logarithmus liegen vier Einsen vor. Die orthonormale DCT-II liefert als konstanten Anteil
zwei. Alle drei übrigen Komponenten verschwinden aufgrund der Orthogonalität.
Eine Folge aus vier Nullen erreicht zuerst den gebundenen Log-Floor und ergibt nur einen endlichen konstanten
Anteil. Fehlt bei der ersten Position ein linker Nachbar für das Deltafenster, erhält die Ableitung ihren
eigenen Gültigkeitsstatus. Eine Bandzahl null scheitert vor der Matrixbildung.

#### LH-FA-100.a — Spektrale Klangmerkmale · Muss

Der Schwerpunkt ist die Summe der mit Leistung gewichteten Frequenzen geteilt durch die Gesamtleistung. Flux
ist die euklidische Distanz aufeinanderfolgender auf Summe eins normierter Leistungsspektren. Flatness teilt
geometrisches durch arithmetisches Mittel, bei einzelnen Nullbins ist das geometrische Mittel null. Bei
Stille bleibt die Normierung unbestimmt. Das erste Fenster besitzt keinen Vorgänger für Flux.

##### Leistungsgewichtung

Für $K$ Leistungsbins $P_k$ mit positiver Summe bildet der Rechner $p_k=P_k/\sum_j P_j$ und berechnet

```math
C=\sum_k f_k p_k,\qquad F=\|p_t-p_{t-1}\|_2,\qquad G=K\exp(\sum_k\ln(p_k)/K).
```

Eine Nullkomponente setzt die Flatness auf null. Das erste gültige Fenster besitzt noch keinen
Flux-Vergleich.

##### Zweibinprobe

Bei gleichen Leistungen auf 100 und 300 Hz beträgt der Schwerpunkt 200 Hz und die Flatness eins. Das folgende
Leistungsprofil (1, 0) ergibt gegenüber (½, ½) einen Flux von √0,5 und Flatness null. Der Prüfer nutzt für
das geometrische Mittel die Summe der Logarithmen erst nach der Nullprüfung. Ein Wechsel des Frequenzrasters
beendet den Fenstervorgänger.

Für das rechteckige Bandprofil summiert der Prüfer die Leistungen der Bins mit Mittenfrequenz ab der unteren
bis exklusiv zur oberen Grenze. Die letzte deklarierte Nyquistgrenze darf den Endbin einschließen. Der Anteil
ist die Bandsumme geteilt durch Gesamtleistung. Das Beispiel mit Leistungen eins und eins hat je getrenntem
Band den Anteil 0,5.

##### Kontrollfall 100

**Zwei Bins mit bekanntem Schwerpunkt**

Die Frequenzstützen 100 und 300 Hz besitzen lineare Leistungen 1 und 3. Die Kontrolle ergibt einen Schwerpunkt
von 250 Hz und das Verhältnis der beiden Mittelwerte $\sqrt{3}/2$ für die Flatness.
Das vorherige Fenster mit denselben Leistungen besitzt die Flux-Distanz null. Beim Wechsel der Anteile
von (0,25, 0,75) nach (0,75, 0,25) beträgt die euklidische Distanz $\sqrt{0{,}5}$.
Ein erster Frame ohne Vorgänger erhält fehlenden Flux. Ein negativer Bin scheitert unabhängig vom positiven
Gesamtpegel gemäß SPEC-049.

#### LH-FA-101.a — Transienten-, Onset- und harmonisch-perkussive Analyse · Muss

Positive spektrale Änderungen mit lokalem Maximum markieren Einsätze. Die Attackzeit reicht vom Einsatz bis
zum zugeordneten Hüllkurvenmaximum. Zeit- und Frequenzmediane liefern harmonische und perkussive Evidenz.
Nichtnegative Masken teilen die Energie auf beide Klassen und eine Restspur auf. Die Restspur ergänzt die
rücktransformierten Anteile zur Eingangssumme gemäß LH-QA-16. Stationäre Abschnitte lösen keine wiederholten
Einsätze aus.

##### Einsatz und Aufteilung

Für Beträge $A$ und horizontale bzw. vertikale Medianwerte $H,P$ verwendet das Kontrollprofil

```math
O_t=\sum_k\max(0,A_{tk}-A_{t-1,k}),\quad (w_H,w_P,w_R)=\frac{(H^2,P^2,r)}{H^2+P^2+r}.
```

Die Profilreserve $r$ ist nichtnegativ. Bei Nenner null übernimmt die Restspur die Zelle vollständig.

##### Trennung und Rückweg

Im Kontrollbild mit H = 2, P = 1 und r = 0 sind die Masken 0,8 und 0,2. Der Rechner multipliziert beide mit
derselben komplexen Zelle, addiert die Restzelle und kontrolliert per LH-FA-90.a die zeitgleiche Summe. Für
die Einsatzprobe ordnet er jedem Peak höchstens einen Beginn innerhalb der Toleranz aus LH-FA-101 zu. Zwei
Treffer auf denselben Sollbeginn zählen einmal.

Das kleine Onsetprofil verwendet beidseits einen gültigen Vorgänger und Nachfolger. Es akzeptiert den
ersten Wert eines Maximums oberhalb der gebundenen lokalen Schwelle, wenn der Anstieg gegenüber dem
Vorgänger positiv ist. Bei zwei Kandidaten innerhalb der Sperrzeit bleibt der höhere, bei gleichen Höhen
der frühere. Die Attackdauer ist der Abstand zum ersten Maximum vor dem nächsten Beginn oder dem gültigen
Fensterende.

##### Kontrollfall 101

**Einsatzzeit und Zuordnung im Toleranzbereich**

Ein markiertes Maximum bei 4800 Frames erreicht seinen zugeordneten Hüllkurvenscheitel bei Frame 5280.
Die Anstiegsdauer beträgt bei 48 kHz exakt 10 ms. Der Ereignisvergleich mit 30 ms Zeitgrenze lässt eine
Abweichung um 1440 Frames zu. Bei 1441 Frames scheitert die Zuordnung.
Für zwei Meldungen zu einem einzigen Sollereignis erhält nur die nähere Meldung einen Treffer entsprechend
dem eindeutigen Paarverfahren aus LH-FA-143.a mit der hier gültigen Zeitgrenze.
Eine konstante Folge gleicher Spektren hat keinen positiven Anstieg. Unzulässige Zeitbereiche stoppen den Lauf.

#### LH-FA-102.a — Rauschprofil- und Modulationsspektrumanalyse · Soll

Das Modul bildet je Band ein robustes Geräuschprofil aus störungsdominierten Fenstern und meldet die
Streuung. Eine feste Referenz friert das Profil ein, ein adaptiver Lauf aktualisiert es nur bei gültiger
Evidenz. Die Modulationsanalyse entfernt den Gleichanteil gültiger Merkmalsfolgen und misst ihren spektralen
Peak über mindestens drei Perioden. Zu kurze Verläufe bleiben unbestimmt.

##### Modulationsraster

Für $N$ aufeinanderfolgende Bandpegel $a_n$ im Abstand $H$ Frames gilt nach Mittelwertabzug

```math
M_k=\left|\sum_n(a_n-\bar a)e^{-2\pi i kn/N}\right|,\quad f_k=kf_s/(NH).
```

Ein konstanter Pegel liefert keine Modulationslinie. Über Lücken hinweg beginnt ein neues Raster.

##### Bandrauschen

Das Medianprofil sortiert je Band die Leistungen der als störungsdominiert freigegebenen Fenster. Bei den
Werten 1, 9 und 2 ergibt sich 2 als Schätzwert. Der RMS-Anteil beträgt √2 in der gebundenen Bezugseinheit.
Die stationäre Bandmessung und die zeitliche Modulation führen getrennte Gültigkeitsmasken. Eine fehlende
Rauschprobe lässt den absoluten Rauschpegel offen.

Für das adaptive Prüfprofil setzt der Schätzer auf jedem gültigen Störfenster den neuen Leistungswert auf α
· Vorwert + (1 − α) · Messung. Den ersten gültigen Wert übernimmt er direkt. Die Unsicherheit des
stationären Medianprofils verwendet den Median der absoluten Abstände zum Bandmedian. Für die Folge 1, 9, 2
betragen diese Abstände 1, 7 und 0 und der Median eins.

##### Kontrollfall 102

**Bandstörung und statistische Bindung**

Die Kontrollmessung verwendet für ein Band die fünf linearen Leistungswerte 1, 1, 2, 2 und 100 in derselben
Bezugseinheit. Im robusten Medianprofil ist der Hintergrund zwei mit Medianabweichung eins.
Ein arithmetisches Mittel von 21,2 würde die einzelne Spitze in das Grundprofil übernehmen.
Im gebundenen Vergleich bleibt das stationäre Profil bei zwei.
Bei einer Modulationsrate von 4 Hz verlangen drei Perioden 0,75 s gültigen Kontext. Ein Verlust an der
ersten Abschnittsgrenze trennt die Zählungen. Eine negative Banduntergrenze stoppt die Messung vor der Projektion.

#### LH-FA-103.a — Klangähnlichkeit und Audio-Fingerprinting · Kann

Lokale Zeit-Frequenz-Peakpaare bilden Schlüssel aus beiden Frequenzindizes und ihrem Zeitabstand. Der
Abgleich zählt übereinstimmende Positionen je lokaler Quell-ID und Versatz. Nur kompatible Profilversionen
sind vergleichbar. Gleichwertige Treffer liefern Alternativen. Die False-Match-Rate verwendet alle vorab
festgelegten Nichttreffer gemäß LH-QA-59.

##### Versatzhistogramm

Für Trefferpaare mit identischem Schlüssel und Quellkennung $s$ zählt die Suche je Frameversatz $d$

```math
V_s(d)=\sum_{(i,j)\in P_s}\mathbf1_{j-i=d}.
```

Jedes Positionspaar zählt einmal. Das Maximum bestimmt den Versatz. Gleiche Maxima bleiben als Alternativen
erhalten.

##### Fehlalarmrate

Der Prüfer ermittelt zuerst je Anfrage das größte zulässige Versatzvotum. Bei negativer Referenz zählt jede
fälschlich freigegebene Identifikation höchstens einmal je Anfrage. Zwei Fehlentscheidungen unter 500
negativen Anfragen ergeben 0,004. Schlüsselkollisionen innerhalb einer Anfrage vergrößern den Nenner nicht.
Ein leerer Negativsatz liefert keine Quote.

Im Vektorpfad bildet die Gegenprobe pro gültigem Zeitabschnitt den Mittelwert je Deskriptor. Sie zieht die
gebundene Trainingsmitte ab und dividiert durch die positive Trainingsstreuung. Die Summe der Quadrate der
Koordinatendifferenzen liefert nach der Wurzel den Abstand. Ein Vergleich verwendet dieselbe Version und
Dimensionsmaske auf beiden Seiten.

Im kleinen Paarprofil verknüpft der Extraktor jeden Anker nur mit den nächsten zugelassenen zeitlich
späteren Peaks bis zur gebundenen Maximalzahl. Der Prüfer sortiert bei gleichem Abstand zuerst nach
Frequenzindex, dann nach Kennung. Für jeden Schlüssel bildet er das kartesische Produkt der gespeicherten
und angefragten Ankerzeiten und zählt identische Positionspaare einmal.

Im Paarvergleich entstehen die drei Schlüsselwerte aus Ankerbin, Partnerbin und positiver Hopdifferenz. Der
Index speichert dazu Quellkennung und absoluten Ankerhop. Das Labor wandelt den Versatz d durch
Multiplikation mit der Schrittweite in Frames und anschließende Division durch die Abtastrate in Sekunden
um.

##### Kontrollfall 103

**Fingerprint über gemeinsame Zeitverschiebung**

Drei voneinander verschiedene Schlüssel treten in der Suchprobe an den Positionen 5, 9 und 15 auf.
Die kompatible lokale Ressource enthält sie bei 25, 29 und 35. Alle drei ergeben denselben Versatz
von 20 Rasterpositionen. Die Gegenquelle bei 25, 29 und 36 erzeugt nur zwei Stimmen für diesen Versatz.
Bei identischem Votum zweier unterschiedlicher Quellkennungen bleiben beide Ergebnisse sichtbar.
Eine in der Indexversion fremde Zeitbasis kann nicht an dieser Abstimmung teilnehmen.
Die Diagnose unterscheidet den fehlenden kompatiblen Index von einem regulären Nichttreffer.

### Dynamik

#### LH-FA-104.a — Parametrischer Kompressor · Muss

Im Hard-Knee-Profil oberhalb der Schwelle $T$ gilt für den Eingangspegel $L$ und die Ratio $R$

```math
G_{\mathrm{Reduktion}}=(L-T)\left(1-\frac{1}{R}\right)\quad\text{in dB}.
```

Im Soft-Knee-Bereich interpoliert ein quadratischer Übergang zwischen beiden Geraden. Der Peak- oder
RMS-Detektor liefert den Pegel für die Kennlinie. Attack, Hold und Release wirken anschließend auf die
Gainreduktion in dB. Das RMS-Fenster ist ein eigener Parameter der Detektorstufe. Die Ausgabe trennt
Reduktion und Makeup. Bei Ratio 1:1 und neutralem Makeup bleibt der Signalweg neutral.

Bei einem stationären Eingang 12 dB über der Schwelle und Ratio 4:1 reduziert das harte Profil den Pegel um
9 dB vor Makeup.

##### Gedächtnisfaktor der Glättung

```math
\alpha =
\begin{cases}
\exp\left(-\frac{1}{f_s\tau}\right) & \tau>0 \\
0 & \tau=0
\end{cases}
```

Die Zeitkonstante $\tau$ steht in Sekunden, die Rate $f_s$ in Hz. Für die Sollreduktion $G[n]$ aus der Kennlinie
gilt die geglättete Reduktion $s[n]=\alpha s[n-1]+(1-\alpha)G[n]$ in dB. Bei $G[n]>s[n-1]$ gilt der Faktor für
Attack, sonst der Faktor für Release. Bei Zeitkonstante null folgt die Reduktion sofort dem Sollwert. Steigt die
Sollreduktion bei einem Peak-Detektor von 0 auf 9 dB, erreicht die Reduktion nach einer Attack-Zeitkonstante rund
5,689 dB. Hold zählt ab dem letzten Überschreiten der Freigabebedingung.

Bei aktivem Hold führt eine erneute Pegelüberschreitung zu einem neuen Start des Halteintervalls. Die
Kennlinienmessung erfolgt nach dem Einschwingen je Pegelstufe und der Zeitvergleich gegen eine getrennt
berechnete Sollkurve. Der Parameterrückschluss erhält die Detektorauswahl ausschließlich im deklarierten
Paarprofil.

##### Weiches Knie

Im symmetrischen Referenzknie der Breite W > 0 gilt für die dB-Verstärkung zwischen T − W / 2 und T + W / 2
der Wert (1 / R − 1) · (L − T + W / 2)² / (2W). Am unteren Rand ist er null, am oberen Rand (1 / R − 1) · W /
2. Außerhalb gelten die geraden Äste. Bei W = 0 entscheidet unmittelbar das harte Knie.

##### Kontrollfall 104

**Statische Kennlinie und Glättung getrennt prüfen**

Mit Schwelle −18 dBFS, stationärem Eingang −6 dBFS, Ratio 4:1 und Makeup +2 dB reduziert der Kontrollpfad
zunächst um 9 dB. Der Ausgang liegt vor Makeup bei −15 und danach bei −13 dBFS.
Das Testprofil verwendet einen ausreichend eingeschwungenen Zustand und kontrolliert den Beitrag vor Makeup.
Bei Ratio eins und ausgeschaltetem Makeup bleibt der Pegel gleich. Eine Attackzeit null übernimmt den
Zielwert direkt. Bei negativer Dauer erreicht kein neuer Gain den laufenden Pfad.

#### LH-FA-105.a — Limiter, Expander, Noise Gate und AGC · Soll

Der Limiter begrenzt die benötigte Verstärkung anhand der Samplepeaks. Der Expander erhöht die Absenkung
unterhalb der Schwelle, das Gate nutzt getrennte Öffnungs- und Schließschwellen. Die AGC regelt die
Differenz zwischen Ziel- und gemessenem RMS innerhalb ihrer Gainlimits. Bei Stille wird keine Division durch
null ausgeführt. Inkonsistente Hysterese verhindert den Start.

##### Statische Kennlinien

Für dB-Pegel $L$, Schwelle $T$, Expansionsverhältnis $R$ und AGC-Ziel $Z$ gilt vor der Glättung

```math
G_{lim}=\min(0,T-L),\quad G_{exp}=(R-1)\min(0,L-T),\quad G_{AGC}=\mathrm{clip}(Z-L,l,h).
```

Die AGC verwendet RMS, der Limiter den Spitzenpegel. Zwischen den Gate-Schwellen bleibt der vorherige Zustand
aktiv.

##### Haltezähler

Das Gate lädt beim letzten Überschreiten der Öffnungsschwelle die konfigurierte Haltezeit in Frames. Das
Kontrollprofil zählt erst aufeinanderfolgende Werte höchstens gleich der Schließschwelle. Bei zwei Halteframes bleiben
die ersten zwei niedrigen Frames offen. Am dritten beginnt die Absenkung. Erneutes Öffnen setzt die Folge
zurück. Der Limiter begrenzt den linearen Gain zusätzlich am tatsächlichen Spitzenwert.

Für die statische Limiterprobe mit Peak 0,8 und Ceiling 0,5 beträgt die erforderliche lineare Verstärkung
0,625. Nach dem Gain ergibt sich genau 0,5. Bei aktivierter Glättung prüft der Sollrechner zusätzlich die
obere Schranke je gültigem Frame. Die Releasephase darf diese Grenze beim nächsten Peak erneut
unterschreiten.

##### Kontrollfall 105

**Gate-Hysterese und numerische Schutzprobe**

Ein geschlossenes Gate öffnet ab einschließlich −30 dBFS. Das geöffnete Gate schließt bei höchstens
−36 dBFS nach Ablauf der Haltezeit. Für die Detektorwerte −40, −29, −33, −37 dBFS ergibt das Referenzprofil
bei Hold null die Folge geschlossen, offen, offen, geschlossen. Der Eingang −33 dBFS behält somit den
vorherigen Zustand. Die zweite Probe beginnt geschlossen direkt bei −33 dBFS und bleibt geschlossen.
Bei digitaler Stille friert die AGC die Verstärkung innerhalb ihrer Grenze ein. Eine Schließschwelle
oberhalb der Öffnungsschwelle sperrt den Plan vor der ersten Pegelmessung.

#### LH-FA-106.a — Multiband-Dynamik und De-Esser · Soll

Der Crossover liefert zwei bis vier phasenbezogene Teilbänder. Dynamik und Bypass verwenden jeweils dieselbe
Pfadverzögerung. Der De-Esser misst das Triggerband und steuert den Zielzweig. Der Vergleich prüft bei
neutraler Einstellung den ausgerichteten Summenfehler und bei Aktivierung Ziel- und Nichtzielpegel getrennt.
Ungeordnete Übergangsfrequenzen sind ungültig.

##### Bandbilanz

Für laufzeitgleiche Teilbänder $x_b$ und zeitabhängige Verstärkungen in dB gilt

```math
y[n]=\sum_b10^{G_b[n]/20}x_b[n].
```

Im De-Esser greift die Absenkung nur im gewählten Zischband. Bei neutralen Gains dient die Crossover-Summe
als Referenz.

##### Komplementäre Aufteilung

Die Zweibandprobe berechnet das obere Band als laufzeitgleiches Original minus Tiefpass. Für verzögertes
Original 0,8 und Tiefpass 0,3 folgen 0,5 im Hochband. Mit Gain 0,5 im oberen Band entsteht 0,55. Das
unkomprimierte Summensignal muss 0,8 treffen. Mehrbänder verwenden die Differenzen aus LH-FA-94.a.

Die binäre Kontrollteilung kann mit drei geordneten Tiefpässen L₁, L₂, L₃ auf vier Bänder erweitert werden.
Die Summe L₁ + (L₂ − L₁) + (L₃ − L₂) + (Original − L₃) ergibt das verzögerte Original. Für eine andere
deklarierte Crossoverfamilie verwendet die Probe deren vollständige Phasenantwort.

##### Kontrollfall 106

**Neutrale Summe mit einem dynamischen Band**

Drei bereits zeitlich ausgerichtete Kontrollausgänge von 0,25, 0,5 und −0,125 FS ergeben zusammen 0,625 FS.
Bei Faktor 0,5 nur im Mittelfeld ergibt sich 0,375 FS. Ein deaktivierter mittlerer Prozessor stellt den
Vergleichswert 0,625 FS wieder her. Die Gegenrechnung verwendet genau dieselbe neutrale Filterbank mit
identischer Laufzeit gemäß SPEC-049. Zwei vorgegebene Trennstellen 3000 und 1000 Hz in dieser Reihenfolge
verhindern die Aktivierung. Der Bericht weist bei einem De-Esser den Ziel- und Restbereich getrennt aus.

#### LH-FA-107.a — Transient Shaper · Soll

Die Differenz einer schnellen und einer langsamen Hüllkurve markiert Attack- und Sustain-Bereiche. Getrennte
Gainverläufe bilden den Eingriff je Zeitsegment ab. Ohne erkannten Einsatz bleibt die Attack-Anhebung
inaktiv. Neutrale Parameter ergeben Verstärkung eins. Der Referenzvergleich misst die beiden Segmentpegel
getrennt.

##### Hüllkurvendifferenz

Für schnelle und langsame Betragsfolger $F,S$ nutzt das lineare Prüfprofil bei positiver Summe

```math
u=(F-S)/(F+S),\quad g=1+a\max(u,0)+b\max(-u,0).
```

Der Attack-Term $a\max(u,0)$ gilt nur vom erkannten Einsatz bis zum Ende seines Attack-Segments. Ohne erkannten
Einsatz ist er null. Bei Stille gilt Verstärkung eins. Die beiden Faktoren steuern Anstieg und Ausklang getrennt.

##### Kontrolle der Segmentenergie

Für F = 0,6 und S = 0,2 beträgt u exakt 0,5. Bei a = 1 ergibt sich g = 1,5. Bei konstantem Gain im
Attackfenster beträgt die RMS-Änderung 20 · log₁₀(1,5) ≈ 3,522 dB. Für zeitabhängigen Gain misst der Prüfer
die bearbeiteten Werte erneut über dasselbe Fenster. Eine negative Freigabeverstärkung scheitert im
unipolaren Profil.

##### Kontrollfall 107

**Einsatzerkennung unabhängig von der Bearbeitungsstärke**

Bei einem schnellen Hüllkurvenwert 0,75 und langsamer Größe 0,25 ergibt sich ein Attackindikator von 0,5.
Im Kontrollprofil wird ein bereits als Anstieg identifiziertes Segment mit Faktor 0,5 bearbeitet.
Die Soll-RMS fällt bei identischer Stütze von 0,4 auf 0,2 FS. Das anschließende neutrale Sustain verbleibt
bei 0,4 FS. Bei zwei identischen konstanten Verläufen entfällt der neue Trigger vollständig.
Ein nicht endlicher Gain im nachfolgenden Segment erzeugt vor dem betroffenen Frame eine Diagnose.
Die Prüfung verwendet Grenzposition und Segmentpegel getrennt gemäß LH-QA-60.

#### LH-FA-108.a — Sidechain und Lookahead · Muss

Ein expliziter Detektorport wählt den externen oder internen Steuerpfad. Lookahead von L Frames verzögert
das Nutzsignal um L Frames gegenüber dem Detektor. Der Bericht weist Trigger, resultierende Gainänderung und
Ausgangszeit getrennt aus. Fehlt die optionale Quelle, gilt nur der deklarierte Ersatzpfad. Ungültige
Zeitachsen werden vor der Verarbeitung abgelehnt.

Zwei auf demselben Eingang ausgelöste Pfade mit 96 und 144 Frames Vorausschau melden bei 48 kHz 2 ms und 3
ms. Der parallele Pfad mit 96 Frames erhält 48 Frames Laufzeitausgleich. Der Triggervergleich nutzt die
ausgewiesene Detektorzeit vor interner Pufferung.

##### Vorgriff

Für Vorgriff $D$ in ganzen Frames und laufzeitbereinigten Detektorgain $g$ gilt im verzögerten Ausgang

```math
y[n]=g[n]x[n-D].
```

Der Anfang liest null. Beim Leeren folgen die letzten $D$ Nutzframes mit der gebundenen Detektorfortsetzung.

##### Pfadgrenzen

Nach Angleichung von Sidechain und Hauptweg kommt ein Hauptimpuls auf Frame 80 bei Vorgriff 12 am Ausgang auf
92 an. Der Prüfer legt den Steuerimpuls getrennt auf 88. Die erwartete Verstärkung stammt aus der Steuerfolge
auf Frame 92. Bei getrennten Kanälen kontrolliert er zusätzlich einen nicht adressierten Ausgang mit
neutralem Gain.

Ein interner Impuls im Hauptzweig dient zusätzlich als Negativkontrolle des gewählten externen Detektors.
Bei stummem externem Port und unverändert aktivem externem Modus darf dieser Impuls keinen neuen Trigger
auslösen.

##### Kontrollfall 108

**Lookahead auf der ursprünglichen Zeitachse**

Ein Sidechainereignis auf Quellframe 1000 trifft den internen Detektor an derselben fachlichen Position.
Bei 240 Frames Lookahead und 48 kHz erscheint der zugehörige Nutzframe 5 ms später an Geräteposition 1240.
Eine sofortige Reaktion steuert ab Geräteframe 1000 bereits den dort anliegenden Nutzframe 760.
Der Bericht trennt die drei Positionen.
Fehlt bei optionalem Sidechain der erklärte Ersatz, verweigert die Planung die Aktivierung dieses Pfads.
Ein falscher Kanalbezug darf keine zufällige Umschaltung auf einen anderen Steuerkanal auslösen.

#### LH-FA-109.a — Inverse Dynamikparameteranalyse · Muss

Der Paarmodus bildet bei hinreichendem Eingang den Pegelunterschied zwischen ausgerichtetem Ausgang und
Eingang. Stabile Segmente liefern Schwelle, Ratio, Knee und Makeup, Pegelsprünge die Steuerzeiten. Der
Blindmodus vergleicht Quell- und Detektorhypothesen ohne trockene Spur. Eine nicht angeregte Kennlinie lässt
Ratio und Zeitkonstanten offen. Beide Korpora werden getrennt gemäß LH-QA-61 bewertet.

Im Referenzprofil werden Peak- und RMS-Detektoren getrennt gerendert. Ein Grid über Knee und Hold vergleicht
Gain-Reduction-Kurven bei gleichem Zeitursprung. Hinweise auf einen unbekannten Sidechain werden als
Hypothese ausgewiesen.

##### Statische Rückschätzung

Für stationäre ausgerichtete Pegelpaare oberhalb des harten Knies ohne Makeup löst die Probe

```math
b=\frac{\sum_i(L_i-\bar L)(Y_i-\bar Y)}{\sum_i(L_i-\bar L)^2},\quad R=1/b,\quad T=(\bar Y-b\bar L)/(1-b).
```

Nur eine Steigung zwischen null und eins mit positiver Eingangsvarianz identifiziert beide Größen.

##### Zeitkonstante aus dem Sprung

Für konstantes Ziel z und zwei benachbarte geglättete Werte a,b folgt der Gedächtnisfaktor α = (b − z) / (a −
z). Bei 0 < α < 1 ist τ = −1 / (fₛ · ln α). Der Prüfer bildet den Median getrennt für Attack und Release in
der deklarierten Glättungsdomäne. Bei a = z fehlt eine auswertbare Differenz.

Für den Sprungversuch mit Makeup M zieht der Prüfer zuerst M vom Ausgangspegel ab. Bei mehreren stationären
Punkten oberhalb des Knies berechnet er die Regressionssteigung b nach LH-FA-112.a mit Eingangspegel als
unabhängiger Größe. Die Ratio ist 1 / b und der Schnitt mit der Diagonalen ergibt die Schwelle. Bei
unbekanntem M liefert ein zweites unkomprimiertes Intervall die Pegeldifferenz. Eine einzelne Gerade bestimmt
M und Schwelle gemeinsam nur bis auf Alternativen.

Für einen positiven Pegelanstieg um 12 dB bei gleichzeitigem Ausgangsanstieg um 3 dB oberhalb des Knies
folgt b = ¼ und damit Ratio vier. Bei korrigiertem Eingangs- und Ausgangspaar −8 und −17 dB ergibt sich der
Schnitt bei (−17 + 2) / 0,75 = −20 dB. Der Test wiederholt den Verlauf mit geänderter Reihenfolge der
Plateaus zur Kontrolle des Zustands.

##### Kontrollfall 109

**Inversion zweier stationärer Punkte**

Bei neutralem Makeup und Hard-Knee liegen die gültigen Eingangswerte bei −12 und −4 dBFS.
Die Ausgänge sind −18 und −16 dBFS. Die Steigung beträgt 2/8, damit ist die Ratio vier.
Der Schnitt der oberen Geraden mit der neutralen unteren Kennlinie liegt bei −20 dBFS.
Ein dritter Messpunkt bei −24 dBFS muss unverändert sein.
Bei ausschließlich zwei derartigen Punkten unterhalb der Schwelle lässt sich die obere Steigung beliebig
ändern. Sie bleibt unbestimmt. Das Entfernen der Pflichtreferenz aus dem Paarauftrag ergibt SPEC-011.

#### LH-FA-110.a — Inverse Dynamikbearbeitung · Soll

Die Bearbeitung begrenzt den inversen Gain vor der Anwendung und rendert eine gewünschte neue Dynamikkurve
auf der geschätzten Spur. Der Bericht enthält ursprünglichen und angewandten Gain sowie Bereiche mit
zerstörter Information. Ein geschlossenes Gate und Clipping lassen keine eindeutige Rückgewinnung zu.
Divergenz beendet die Bearbeitung kontrolliert.

##### Begrenzte Rückrechnung

Für geschätzten positiven linearen Gain $g_n$ und maximale inverse Anhebung $B$ in dB gilt

```math
u_n=x_n\min(1/g_n,10^{B/20}),\qquad y_n=g_{neu}(u)_n u_n.
```

Vor der neuen Dynamikstufe markiert die Verarbeitung begrenzte Frames. Bei geschlossenem Gate entfällt die
Division.

##### Fehlerreduktion gegen die Quelle

Die Grenzprobe misst die normierten Fehler vor und nach der Rückrechnung gegen dieselbe verdeckte Referenz.
Bei positivem Vorfehler 0,20 und Nachfehler 0,14 ergibt sich 30 % Abnahme. Jeder Blindfall nutzt nur die
gebundenen Beobachtungen für die Schätzung. Die Sollspur wird erst zum unabhängigen Vergleich geöffnet.

##### Kontrollfall 110

**Gewinnbegrenzung statt ungeprüfter Rückskalierung**

Die Kontrollhypothese enthält einen geschätzten linearen Faktor 0,1. Der uneingeschränkte Rückweg bräuchte
Gain zehn. Bei einem im Testfall vorab festgelegten maximalen Faktor vier gilt nur vier.
Der beobachtete Wert 0,05 ergibt dadurch 0,2. Der Bericht nennt sowohl die benötigte Anhebung von 20 dB
als auch die tatsächliche von rund 12,0412 dB. Bei exakt geschlossenem Gate fehlt die eindeutige Eingabe.
Eine divergierende Proberechnung verwirft den Schritt samt seiner Historie und stellt die letzte gültige
Fassung für den Bericht bereit. Das Original bleibt erhalten.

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

##### Laufzeit und komplexer Frequenzgang

Für Eingang $x$, Ausgang $y$ und gemeinsame Rate $f_s$ setzt der Schätzer beide Folgen außerhalb
der Aufnahme auf null. Er sucht im vereinbarten Laufzeitbereich nach dem größten Korrelationsbetrag.
Bei Gleichstand führt er alle Maxima auf und verwendet den kleinsten Lag für die Gegenprobe.

```math
r[k]=\sum_n x[n]y[n+k],\qquad d=\arg\max_k |r[k]|,\qquad \tau=d/f_s.
```

Für eine kausale Antwort mit $L$ Frames einschließlich Vorlauf beträgt die Transformationslänge mindestens
$N_x+L-1$. Die Aufnahme muss diesen Nachlauf abdecken. Der Schätzer ergänzt die Eingabe mit Nullen.
Für vollständige Messwiederholungen $j$ mit gleichem Zeitbezug und DFT-Bin $b$ gilt

```math
P_b=\sum_j |X_{jb}|^2,\qquad
H_b=\frac{\sum_j\overline{X_{jb}}Y_{jb}}{P_b},\qquad
h[n]=\frac1N\sum_{b=0}^{N-1} H_b e^{2\pi i bn/N}.
```

Nur Bins oberhalb der im Messprofil gebundenen Anregungsleistung und innerhalb des Messbands gehen
in den Quotienten ein. Die inverse DFT setzt gesperrte Bins auf null und liefert dann eine bandbegrenzte IR.
Die Maske begleitet den Export. Eine leere Maske ergibt keine Schätzung. Die Phase enthält bereits die Laufzeit.
Der Prüfer vergleicht die ersten $L$ Werte mit der zeitgleichen Referenz und wertet je gültigem Bin
$20\log_{10}(|H_b|/|H_{ref,b}|)$ aus. Referenznullstellen erhalten einen separaten Hinweis.

Beim Einzelimpuls kürzt sich die Rechnung auf $h[k]=y[10+k]/0{,}5$.
Damit ergeben sich $r[12]=0{,}125$ und $r[13]=-0{,}0625$.

##### IR-Vergleich und Gegenfaltung

Die Gegenprobe ersetzt in SPEC-065 das Original durch die Soll-IR und die Rekonstruktion durch die gemessene
IR einschließlich Vorlauf. Für Sollwerte 1 und 0,5 und Istwerte 1 und 0,4 folgt IR-E = 0,01 / 1,25 = 0,008.
Der Prüfer vergleicht die Laufzeit vor jeder Verschiebung. Bei mehreren Pfaden bildet er je Eingangskanal das
Faltungsprodukt und summiert gemäß LH-FA-93.a.

Für eine gemessene Vollbandantwort mit Sollbetrag 0,5 und Istbetrag 0,55 folgt 20 · log₁₀(1,1) ≈ 0,82785 dB.
Eine Sollposition 12 und Istposition 13 liefern einen Frame Laufzeitfehler. Energie, Laufzeit und
Frequenzgang müssen am selben Versuch jeweils die eigene Grenze treffen. Die Bandmaske wird vor dem Vergleich
fixiert.

##### Kontrollfall 111

**Impulsbezug im Paarversuch**

Ein Einzelimpuls mit Amplitude 0,5 liegt bei Frame 10. Seine ausgerichtete Antwort besitzt die Werte
0,25 und −0,125 auf den Frames 22 und 23. Die ermittelte Übertragung trägt an den relativen Positionen
12 und 13 die Werte 0,5 und −0,25. Bei 48 kHz entspricht der erste Versatz exakt 0,25 ms.
Ein Export mit auf null verschobenem erstem Impuls benötigt denselben separaten Zeitbezug vor der Gegenfaltung.
Fehlt die Eingangsreferenz, verhindert die Planung den Start im Paarmodus. Unangeregte Frequenzregionen
bleiben von der Übertragungsanpassung gemäß LH-FA-87.a ausgenommen.

#### LH-FA-112.a — Raumakustische Faltung und Nachhallmerkmale · Muss

Der direkte Pfad definiert den Ursprung für frühe Reflexionen und späten Nachhall. Pro Band liefert die
rückwärts integrierte Energie die Abklingkurve. Im Referenzprofil werden die Steigungen von 0 bis −10 dB für
EDT und von −5 bis −35 dB für die RT60-Schätzung auf 60 dB extrapoliert. DRR vergleicht Direkt- und
Restenergie im vereinbarten Fenster. Ein zu kurzer Tail erhält den Status nach der folgenden Tabelle. Die Faltung erhält
den vollständigen Nachlauf.

Der Bericht trennt direkte Energie, frühe Reflexionen und späte Energie. Für 2 s RT60 beträgt die erlaubte
absolute Abweichung 0,3 s. Ein EDT-Soll von 0,5 s ergibt unabhängig davon 0,1 s Toleranz. Resonanzen werden
nur innerhalb gültiger Anregungsbänder ausgewiesen.

##### Energieintegration und Ausgleichsgerade

Die lineare Faltung eines Eingangs der Länge $N$ mit einer IR der Länge $L$ liefert für
$0\le n\lt N+L-1$ bei Nullfortsetzung

```math
y[n]=\sum_{k=0}^{L-1} h[k]x[n-k].
```

Das Messprofil bindet Direktankunft $d$, Ende des Direktfensters $a$, Beginn des späten Tails $b$
und exklusives Messende $K$ mit $d\lt a\le b\le K$. Alle Grenzen sind Frames nach Ausgleich der
Bandfilterlaufzeit. Für die bandgefilterte Antwort $u$ gilt

```math
S[K]=0,\qquad S[n]=u[n]^2+S[n+1],\qquad
D[n]=10\log_{10}\frac{S[n]}{S[d]}.
```

Direktenergie, frühe und späte Energie ergeben sich als $S[d]-S[a]$, $S[a]-S[b]$ und $S[b]$.
Für positive Direkt- und Restenergie gilt

```math
DRR=10\log_{10}\frac{S[d]-S[a]}{S[a]}.
```

In der Kurzprobe mit nur dem ersten Wert im Direktfenster ergibt sich
$10\log_{10}(1/0{,}3125)=5{,}0515$ dB. Bei verschwindender Restenergie meldet der Bericht
„nur Direktanteil“. Ein energieloses Band liefert keine Messwerte.

Pro Messintervall zählen alle gültigen Punkte zwischen den beiden Pegelgrenzen einschließlich.
Die Zeit $t_n=(n-d)/f_s$ steht in Sekunden. Die Balken bezeichnen Mittelwerte dieser Punkte.

```math
m=\frac{\sum_n(t_n-\bar t)(D[n]-\bar D)}{\sum_n(t_n-\bar t)^2},
\qquad T_{60}=-\frac{60}{m}.
```

EDT und RT60 verwenden jeweils ihre eigene Steigung in dB/s. Der erreichte Pegel entscheidet nach der
folgenden Statustabelle. Bei weniger als zwei verschiedenen Zeiten, einer Steigung ab null oder fehlender
Intervallabdeckung nach der Statustabelle bleibt die jeweilige Schätzung unbestimmt. Nullenergie endet die
Logarithmusauswertung. Der Bericht nennt stets das tatsächlich genutzte Intervall.

Wegen $S[K]=0$ fällt $D$ am Messende immer steil ab, auch bei abgeschnittenem Nachhall. Der Prüfer bestimmt
deshalb vor der Integration das nutzbare Ende $K$ in drei Schritten.

1. $K$ rückt in der ungefilterten Antwort hinter den letzten von null verschiedenen Wert.
2. Ab 20 ms nach $b$ vergleicht er in der ungefilterten Antwort alle 5 ms die mittlere Leistung der 20 ms
   davor mit der mittleren Leistung der 50 ms danach. Vor dem Ende darf das hintere Fenster bis auf 10 ms
   schrumpfen. Die Antwort endet an der ersten Stelle mit einem Abfall um mehr als 20 dB. Ein Abfall um mehr
   als 10 dB genügt, wenn dahinter ein ebener Rest folgt. Eben ist ein Rest, der ab der Stelle mindestens
   100 ms lang ist und dessen mittlere Leistung nach den ersten 50 ms zwischen der Hälfte und dem Doppelten
   der Leistung dieser 50 ms liegt. Aufgefüllte Nullen und ein nach dieser Regel erkannter Rest gehören
   nicht zur Auswertung. Der Bandfilter erhält nur die Werte bis $K$, sein Ausklang zählt nicht.
3. Im gefilterten Band vergleicht er die mittlere Leistung der letzten beiden Zehntel. Erreicht das letzte
   mindestens 66 % des vorletzten, gilt sein Mittel als Rauschboden. $K$ rückt dann an das Ende des letzten
   ausreichenden Abschnitts. Die Abschnitte sind 50 ms lang und beginnen ab $d$ alle 10 ms. Ausreichend ist
   eine mittlere Leistung ab dem Zehnfachen des Rauschbodens. Die Suche endet nach mehr als zehn
   aufeinanderfolgenden nicht ausreichenden Abschnitten. Eine kürzere Lücke zwischen Direktschall und
   Nachhall bleibt Teil der Auswertung. Genügt schon der erste Abschnitt nicht, scheidet die Antwort für
   RT60 und EDT aus.

Der Status folgt aus der Energie im letzten Zehntel des Abschnitts von $d$ bis $K$. Mit
$z=\lfloor (K-d)/10\rfloor$, mindestens eins, gilt für den erreichten Pegel

```math
G=10\log_{10}\frac{S[K-z]}{S[d]}+10.
```

Der Zuschlag von 10 dB hält die Auswertung vom Ende $K$ fern. Die Auswertung setzt eine Antwort ohne
nachträgliche Ausblendung voraus.

| Größe | Erreichter Pegel G | Status und Rechnung |
|---|---|---|
| RT60 | −35 dB oder tiefer | `valid`, Gerade von −5 bis −35 dB |
| RT60 | −25 dB oder tiefer, aber nicht −35 dB | `extrapolated`, Gerade von −5 dB bis G |
| RT60 | nicht −25 dB | `undetermined` |
| RT60 | beliebig, Rechenwert unter 0,1 s | `undetermined` mit Vorrang, Grund „unter dem Auswertebereich“ |
| EDT | −10 dB oder tiefer, Streuungsprüfung erfüllt | `valid`, Gerade von 0 bis −10 dB |
| EDT | −10 dB oder tiefer, Streuungsprüfung nicht erfüllt | `undetermined` |
| EDT | nicht −10 dB | `undetermined` |

**Streuungsprüfung der EDT.** Die erwartete Streuung der EDT folgt aus Bandbreite, Abklingzeit und Zahl der
Antworten. $B$ ist die Bandbreite in Hz, bei Oktaven die Mittenfrequenz geteilt durch √2 und ungefiltert die
halbe Abtastrate. $T$ ist die berechnete EDT in Sekunden, $M$ die Zahl der gemittelten Antworten. Ein
gültiger Wert für den Raum verlangt $B\cdot T\ge 50$ und $M\cdot B\cdot T\ge 400$. Die erste Bedingung hält
den Ausklang des Bandfilters aus dem Ergebnis, die zweite begrenzt die Streuung. Der Bericht nennt als
erwartete relative Streuung $1{,}7/\sqrt{M\cdot B\cdot T}$, an der Grenze 8,5 %. Bei verfehlter Prüfung
nennt der Grund beide Produkte und den Rechenwert der vorliegenden Antworten.

**Mittelung.** Mehrere Antworten desselben Raums von verschiedenen Messpositionen gehen gemeinsam ein.
Bibliothek und CLI erhalten sie als geordnete Liste im Messprofil. Der Prüfer bestimmt $K$ und $G$ je
Antwort und mittelt für RT60 und EDT getrennt. In die EDT gehen Antworten mit $G\le-10$ dB ein, in RT60
Antworten mit $G\le-25$ dB. Antworten mit höherem G scheiden für die jeweilige Größe aus. Der Bericht nennt
jede ausgeschiedene Antwort mit Grund. $M$ zählt die Messpositionen, die in die EDT eingehen. Bleibt für
eine Größe keine Antwort übrig, ist sie unbestimmt.

Der Prüfer richtet die Kurven $S[n]/S[d]$ der verbleibenden Antworten an der Direktankunft aus, kürzt sie
auf die kleinste nutzbare Länge und mittelt sie vor dem Logarithmus. Für den Status jeder Größe zählt das
größte $G$ ihrer verbleibenden Antworten. Kanäle einer Datei bilden eine Messposition. Jeder Kanal kann
einzeln ausscheiden, die Kurven der übrigen werden zuerst untereinander gemittelt. Kopien derselben Antwort
zählen einmal. DRR steht je Antwort, bei mehreren Antworten enthält der Name des Werts die laufende Nummer
der Messposition.

Für das Oktavband 125 Hz beträgt $B$ rund 88 Hz. Bei einer EDT von 1 s sind fünf Antworten nötig, bei 2 s
drei. Eine einzelne Antwort genügt im Oktavband 1 kHz ab 0,57 s.

**Sollwert.** Bei bekannter Impulsantwort berechnet der Prüfer den Sollwert unabhängig aus genau diesen
Antworten. Die zur Erzeugung eingestellte Nachhallzeit ist kein Sollwert, weil jede einzelne Antwort davon
abweicht.

**Identifizierbare Bänder.** Das Manifest zu LH-QA-62 legt je Raum und Band vor dem Test fest, welche Werte
identifizierbar sind. Grundlage sind nur Sollwert und Konstruktion der Referenz. Der nutzbare Abfall ist ein
Pegelunterschied des erzeugten Nachhalls im jeweiligen Band, ohne Direktschall und Rauschen. Pegel sind
mittlere Leistungen der erzeugten, bandgefilterten Nachhallfolge vor Schnitt und Rauschzusatz. Der
Anfangspegel gilt für die ersten 10 ms ab dem Einsatz des Nachhalls, frühestens ab dem Ende $a$ des
Direktfensters. Der Endpegel gilt für den letzten 50-ms-Abschnitt vor dem Ende der Strecke. Die Strecke
endet am Schnitt, am Ende der Antwort oder am Ende des letzten 50-ms-Abschnitts, der mindestens 10 dB über
dem Rauschpegel desselben Bands liegt. Die Abschnitte beginnen ab dem Einsatz des Nachhalls alle 10 ms,
Lücken zählen wie in Schritt 3. Es gilt die früheste dieser Stellen. Die Spitze des Direktschalls zählt
nicht. Bei mehreren Messpositionen gilt die Bedingung für jede einzelne.

| Größe | Identifizierbar, wenn alle Bedingungen gelten |
|---|---|
| RT60 und EDT | Einsatz des Nachhalls höchstens 100 ms nach $d$ |
| RT60 | nutzbarer Abfall mindestens 55 dB, Sollwert mindestens 0,12 s |
| EDT | nutzbarer Abfall mindestens 30 dB, B · T mindestens 60 und M · B · T mindestens 480 mit T als Sollwert |

Die Produkte liegen 20 % über den Grenzen der Streuungsprüfung. Ein Rechenwert innerhalb von 15 % des
Sollwerts besteht sie damit, solange keine Messposition ausscheidet. Jeder identifizierbare Wert zählt in
die Quote von 85 %, ein unbestimmtes Ergebnis zählt dort als verfehlt. Die Räume enthalten so viele
Messpositionen, dass die EDT in jedem Oktavband von 125 Hz bis 4 kHz bei mindestens 20 Räumen
identifizierbar ist. Der Bericht nennt je Band die Zahl der identifizierbaren und der übrigen Werte.

**Schnittprobe.** Eine glatte exponentielle Antwort endet nach 20 dB Abfall. G beträgt −12,3 dB. RT60 bleibt
unbestimmt, EDT ist gültig. Nach 40 dB beträgt G −28,2 dB, und RT60 ist hochgerechnet. Nach 50 dB beträgt G
−36,7 dB, und RT60 ist gültig.
Aufgefüllte Nullen oder ein Rest bei −80 dB hinter dem Schnitt ändern den Status von RT60 nicht.

Für Resonanzen sucht der Prüfer lokale Betragsmaxima mit zwei gültigen Nachbarn im Messband.
Ein Plateau zählt einmal mit seiner Mitte. Für Bin $k$ gilt $f_k=k f_s/N_{FFT}$.

##### Gerade und Kreuzung

Für Pegelverlauf D mit Zeiten t ist die Steigung die Summe der Produkte beider Mittelwertabweichungen geteilt
durch die Summe der quadrierten Zeitabweichungen. Der Achsenabschnitt beträgt Mittelwert(D) minus Steigung
mal Mittelwert(t). Bei −100 dB/s im frühen Intervall folgen EDT = 0,6 s und bei −50 dB/s im späten Intervall
RT60 = 1,2 s. Die beiden Gültigkeitsentscheidungen sind unabhängig.

Für das direkte Faltungsprofil addiert der Prüfer die Nullfortsetzungen vor dem Direktschall, den
Direktbereich, die frühen Reflexionen und den späten Anteil am unveränderten Index. Für den Bandvergleich
bei 48 kHz liegen die Zentren einer 4800-Punkte-DFT 10 Hz auseinander. Ein inneres lokales Maximum bei Bin
50 liefert 500 Hz. Bei zwei gleich hohen Nachbarbins 50 und 51 ergibt die Plateaumitte 505 Hz.

Für die Resonanzzuordnung bildet das Labor aus der gewählten IR die DFT nach LH-FA-90.a und verwirft
Stützstellen ohne verlässliche Anregung vor der Maximumsuche. Die Vergleichsprobe mit vier Restenergien 1,
0,1, 0,01 und 0,001 entspricht den vier Pegeln 0, −10, −20 und −30 dB. Die verfügbare Strecke trägt nur die
zulässigen Teilurteile.

##### Kontrollfall 112

**Abklingstrecke und direkte Ankunft**

Bei einem Impulsantwortprofil mit erstem direktem Beitrag auf Frame 72 und nächster Reflexion auf Frame 312
besitzt die Reflexion bei 48 kHz relativ zum Direktpfad die Position 5 ms. Die rückwärts summierte Restenergie
beträgt bei Impulswerten 1, 0,5 und 0,25 in der separaten Kurzprobe zunächst 1,3125, dann 0,3125 und 0,0625.
Eine Messstrecke mit Abfall von −5 auf −35 dB innerhalb einer halben Sekunde ergibt bei gültiger linearer
Abnahme einen Nachhallwert von einer Sekunde mit dem Status `valid`. Der erreichte Pegel G liegt
dabei unter −35 dB. Bei G = −28 dB lautet der Status `extrapolated`.
Ein bis −8 dB nutzbarer Verlauf deckt das vollständige Intervall bis −35 dB nicht ab und bleibt gemäß SPEC-049 offen.

#### LH-FA-113.a — Dereverberation, akustische Entfaltung und Raumkorrektur · Soll

Für die Übertragung $H$ und das Ziel $T$ lautet der Korrekturfilter

```math
G=\frac{T\,\overline{H}}{|H|^2+\lambda}.
```

Der Balken kennzeichnet die komplexe Konjugation. Das Profil arbeitet mit positiver
Regularisierung und Bandmaske. Der Standard begrenzt die Anhebung auf +12 dB. Der Blindmodus schätzt
Nachhall aus zeitlicher Evidenz und weist die Modellgrenzen aus. Nullstellen bleiben unrekonstruierbar. Der
Vergleich misst den Fehler zur trockenen Spur vor und nach der Korrektur.

##### Betragsgrenze und Wirksamkeit

Für gültige Bins mit positivem Betrag skaliert der Plan den komplexen Filter phasentreu.
$g$ bezeichnet die zulässige Anhebung in dB.

```math
G_c=G\min\left(1,\frac{10^{g/20}}{|G|}\right),\qquad Y_c=G_cY.
```

Bei $G=0$ entfällt die Division und der Filterwert bleibt null. Außerhalb des Korrekturbands
gilt Durchleitung. Bei $g=12$ wird ein reeller Wert fünf auf rund 3,981072 begrenzt.
Die inverse Transformation und lineare Faltung erzeugen eine eigene Ergebnisspur.
Im blinden Referenzversuch schätzt der Plan die Steigung aus isolierten Ausklängen nach LH-FA-112.a.
Für ein Zeitintervall $\Delta t$ fällt die geschätzte Restleistung um den Faktor
$10^{m\Delta t/10}$. Bei −60 dB/s und 50 ms verbleiben rund 50,12 %.
Ohne gültigen Abfall bleibt die Schätzung offen.

Für dieselbe trockene Referenz und denselben Ausschnitt berechnet der Prüfer

```math
q=1-\frac{E_{nach}}{E_{vor}}.
```

Bei 0,10 vor und 0,07 nach der Korrektur ist die Grenze von 30 % erreicht.
Bei Ausgangsfehler null bleibt der Quotient undefiniert. Der Bericht führt diesen Fall separat.

##### Begrenzte Entfaltung

Der Prüfer berechnet zuerst die regularisierte Inverse, faltet sie mit der trockenen Mess-IR und vergleicht die
komplexe Antwort mit dem Ziel auf der gültigen Maske. Bei Betrag zwei und Ziel eins beträgt der exakte reelle
Kehrwert 0,5. Positive Regularisierung verringert den Betrag. Eine technische Probe mit reinem Laufzeitglied
verlangt einen gebundenen Vorlauf für eine frühere Zielantwort.

Die kleine Blindprobe passt pro gültigem Ausklang eine Gerade an den Pegel an. Bei Steigung m in dB/s und
Hopdauer H in Sekunden multipliziert der Prüfer die letzte geschätzte späte Leistung mit 10 hoch (m · H /
10). Die beobachtete Leistung abzüglich dieser Prognose ergibt nach Begrenzung auf null die geschätzte
Direktleistung. Bei positiver beobachteter Leistung multipliziert der Pfad den komplexen Eingang mit der
Wurzel des geschätzten Direktanteils an dieser Leistung. Die Schutzmaske aus SPEC-049 hat Vorrang.

Bei der Blindprobe initialisiert der Prüfer den Schätzer für den späten Anteil mit der Leistung am
festgelegten ersten Punkt des späten Ausklangs. Für den nächsten Zeitpunkt übernimmt er die Prognose als
neuen Zustand. Ein neuer direkter Einsatz beendet diesen isolierten Ausklang vor der nächsten Schätzung.

##### Kontrollfall 113

**Regularisierung am Rand der Anregung**

Bei Übertragung 0,5, Ziel eins und positiver Regularisierung 0,01 entsteht vor der Gainbegrenzung
$0{,}5/(0{,}25+0{,}01)=1{,}923076923$. Die wieder zusammengesetzte Antwort beträgt rund 0,96153846.
Bei verschwindender Übertragung ist der Zähler null und der Regularisierungsterm bleibt positiv.
Das verlorene Band erhält den Status „fehlende Evidenz“. Eine instabile zeitliche Rückrechnung verwirft
die Modellhypothese, bevor die Ergebnisfreigabe erfolgt. Die fehlende Nachweisbarkeit eines Frequenzbands
bleibt im Bericht getrennt von einer technisch ungültigen Zeitfolge.

#### LH-FA-114.a — Stereoanalyse, Panning und Mid/Side · Muss

Mid und Side verwenden die halbe Summe bzw. Differenz der Kanäle. Links ergibt sich aus M+S, rechts aus M−S.
Die Korrelation teilt das Skalarprodukt durch beide Normen. Pegeldifferenz und Laufzeit verwenden die
Reihenfolge rechts relativ zu links. Die Pan-Matrix liefert getrennte Zielkanäle und den Monovergleich. Ein
stummer Kanal verhindert eine gültige Korrelation.

##### Kanalenergie und Pan-Matrix

Für zeitgleiche Vektoren $L,R$ gelten $A=\sum_n L[n]^2$ und $B=\sum_n R[n]^2$.
Das Referenzprofil verwendet folgende Normierung und eine energiebasierte Balance.

```math
M=(L+R)/2,\quad S=(L-R)/2,\quad
\rho=\frac{\sum_n L[n]R[n]}{\sqrt{AB}},\quad
p_E=\frac{B-A}{A+B},\quad \Delta L=10\log_{10}(B/A).
```

Die Laufzeit folgt LH-FA-111.a mit links als Eingang und rechts als Antwort. Maßgeblich ist der Lag des größten
Korrelationsbetrags. Das Vorzeichen der Korrelation an diesem Lag weist die Polarität aus. Positive Lags
bedeuten spätere Ankunft rechts. Bei einem einzelnen stummen Kanal ist die Balance gültig und beträgt −1 oder +1.
Korrelation, Laufzeit und Pegeldifferenz bleiben dann unbestimmt. Bei Stille beider Kanäle entfällt auch die Balance.
Der Monobericht vergleicht $\sum_n M[n]^2$ mit $(A+B)/2$ und meldet vollständige Auslöschung separat.

Für jede Eingangsquelle $j$ mit Panposition $p_j$ zwischen −1 und +1 enthält Spalte $j$
der Matrix die beiden Verstärkungen

```math
\theta_j=\pi(p_j+1)/4,\qquad
P_{Lj}=\cos\theta_j,\qquad P_{Rj}=\sin\theta_j,\qquad y[n]=P x[n].
```

In der Mitte liefert ein Einzelwert eins zweimal $1/\sqrt{2}$ und damit Gesamtenergie eins.
Die Endpositionen legen die gesamte Energie auf jeweils einen Kanal. Werte außerhalb des Bereichs
scheitern bei der Profilprüfung.

##### Panning und Laufzeit

Für die normierte Position p von links null bis rechts eins verwendet das Equal-Power-Profil cos(π · p / 2)
und sin(π · p / 2). In der Mitte beträgt die Leistung je Kanal die Hälfte. Für die Laufzeit sucht die
Gegenprobe das Betragsmaximum der normierten Korrelation gemäß LH-FA-92.a und notiert dessen Vorzeichen.
Gleiche periodische Maxima ergeben mehrere mögliche Versätze.

Der Fall mit identischem Signal in beiden Kanälen ergibt M gleich diesem Eingang und S gleich null. Bei nur
linkem Signal und stummem rechten Kanal folgen für den Kontrollpegel eins M = S = ½. Der Prüfer bildet
daraus für jeden Kanal den maximalen absoluten Rücklauffehler auf den ursprünglichen Samplepositionen.

##### Kontrollfall 114

**Rückweg aus Mitte und Seite**

Ein Stereoframe mit links 0,75 und rechts −0,25 liefert Mitte 0,25 und Seite 0,5. Die Rückrechnung liefert
wieder links 0,75 und rechts −0,25. Zwei Spuren (1, −1) und (−1, 1) besitzen normierte Korrelation minus eins
und löschen sich in der halben Monosumme aus. Eine stumme rechte Spur liefert keine positive Norm.
Korrelation, Laufzeit und Pegeldifferenz bleiben damit unbestimmt. Die Balance beträgt −1 und ist gültig.
Ein nicht deklariertes drittes Kanalziel scheitert bei der Portbindung.

#### LH-FA-115.a — Binaurale Synthese, HRTF/HRIR und Ambisonics · Soll

Das räumliche Profil transformiert die Richtung in das lokale Kopfsystem und wählt ein geprüftes HRIR-Paar.
Beide Faltungen bewahren ihre relative Laufzeit. Bei fehlender Abdeckung kennzeichnet der Adapter die
Interpolation oder das fehlende Profil. Das Referenzprofil erster Ordnung verwendet ACN/SN3D mit den Kanälen
W,Y,Z,X und einer dokumentierten Dekodiermatrix für Stereo oder binaurale Filter.

##### Richtungsvektor und Dekodierung

Die Spalten der orthonormalen Kopfmatrix $R$ zeigen nach vorn, links und oben in Weltkoordinaten.
Für Quelle $s$ und Kopfzentrum $o$ ergibt sich die lokale Einheitsrichtung

```math
u=R^\top(s-o)/\|s-o\|,\qquad
a[n]=x[n] \cdot (1,u_y,u_z,u_x)^\top.
```

Bei identischen Positionen fehlt die Richtung. Für eine frontale Quelle mit Wert eins ergibt sich
$(1,0,0,1)$, für eine linke $(1,1,0,0)$. Der Stereo-Kontrolldekoder verwendet

```math
L[n]=(a_0[n]+a_1[n])/2,\qquad R_{out}[n]=(a_0[n]-a_1[n])/2.
```

Die linke Probe ergibt damit $(1,0)$. Für binaurale Dekodierung faltet jedes Ohr seine vier
Profilfilter mit den entsprechenden Komponenten und summiert die Ergebnisse.
Im direkten HRIR-Modus bildet der Plan pro Ohr $e$ die Antwort aus den drei Eckpunkten des
abdeckenden Richtungsdreiecks. Die baryzentrischen Gewichte am Schnitt des Richtungsstrahls mit
der Dreiecksfläche erfüllen

```math
\sum_j w_j u_j=\alpha u,\qquad \sum_j w_j=1,\qquad
w_j\ge0,\quad \alpha>0,\qquad h_e[k]=\sum_j w_j h_{ej}[k].
```

Beide Ohren verwenden dieselben Gewichte und denselben Zeitursprung. Bei exaktem Treffer gilt Gewicht
eins für den Messpunkt. Außerhalb der Abdeckung entfällt die Interpolation. Die Faltung folgt LH-FA-112.a.

##### Interpolation eines Ohrpaars

Der Prüfer schneidet den Richtungsstrahl mit der Ebene der drei HRIR-Stützpunkte. Er löst die drei
Koordinatengleichungen zusammen mit Gewichtssumme eins für drei Gewichte und positiven Strahlfaktor. Die
Druckwerte der Eckpunkte 1, 0 und −1 ergeben mit Gewichten ½, ¼ und ¼ den Wert ¼. Degenerierte Dreiecke
scheiden vor der Wahl aus. Die Impulsprobe prüft beide Ohren einzeln.

##### Kontrollfall 115

**Laufzeitdifferenz eines gebundenen Ohrpaars**

Die Laborprobe bindet zwei unabhängige Impulsantworten mit einmaligem Peak an den Indizes zwei und fünf.
Beim monophonen Einheitsimpuls ergeben sich dieselben Peakpositionen auf den beiden Ausgängen.
Die relative Laufzeit beträgt drei Frames bzw. 62,5 µs bei 48 kHz. Eine gemeinsame Verzögerung von 20 Frames
verschiebt beide Positionen, belässt jedoch die Differenz.
Ein fehlender Richtungseintrag verwendet ausschließlich die im Profil erlaubten benachbarten Ressourcen.
Bei unbekannter Pflichtressource fehlt die Freigabe. Die Ausgabe trennt interpolierte und direkt gebundene Winkel.

#### LH-FA-116.a — Mehrkanalige Ortung und Beamforming · Kann

Der Plan validiert Mikrofonkoordinaten, gemeinsame Uhr und positive Schallgeschwindigkeit. Für jedes Paar
begrenzt der Abstand geteilt durch die Schallgeschwindigkeit die mögliche Zeitdifferenz. Der
Richtungsschätzer vergleicht gemessene Lags mit geometrischen Laufzeiten. Der Strahlformer verzögert und
summiert ausgerichtete Kanäle. Symmetrische Lösungen bleiben Alternativen. Fehlende Synchronisierung
verhindert den Lauf.

##### Paarmessung und gerichtete Summe

Für den Einheitsvektor $u$ vom Array zur Quelle, Mikrofonpositionen $r_i$ und Geschwindigkeit $c$
lautet der erwartete Ankunftsversatz von Kanal $j$ gegenüber $i$ in Frames

```math
d_{ij}(u)=f_s(r_i-r_j)^\top u/c.
```

Der Plan sucht gemäß LH-FA-111.a innerhalb der Paargrenze nach dem Korrelationsmaximum.
Die Referenzsuche prüft im ebenen Profil jeden ganzen Grad über den Vollkreis.
Für gemessene Lags $l_{ij}$ der gültigen Paare $P$ minimiert sie

```math
J(u)=\frac1{|P|}\sum_{(i,j)\in P}(l_{ij}-d_{ij}(u))^2.
```

Der Bericht nennt $\sqrt{J}$ in Frames und alle Richtungen innerhalb der gebundenen Fehlertoleranz
zum Minimum. Ohne gültiges Paar entfällt die Schätzung. Im ebenen Zweikanalfall ergibt sich der
Winkel zur Normalen aus $\arcsin(l_{12}c/(f_s\|r_1-r_2\|))$ bei positiver Achse von Mikrofon zwei zu eins.

Für $M$ Kanäle setzt der Strahlformer $d_i=d_{1i}(u)$ und $q_i=\max_j d_j-d_i$.
Mit $k_i=\lfloor q_i\rfloor$ und $v_i=q_i-k_i$ gilt bei Nullfortsetzung

```math
y[n]=\frac1M\sum_i\left((1-v_i)x_i[n-k_i]+v_i x_i[n-k_i-1]\right).
```

Bei Ankünften auf 0, 4, 8 und 12 verzögert der Plan um 12, 8, 4 und 0 Frames.
Vier Einheitsimpulse ergeben einen Einzelimpuls der Höhe eins auf Frame 12.
Der Prüfer rendert Ziel und Störer getrennt mit denselben festgehaltenen Verzögerungen.
Er vergleicht das Verhältnis ihrer Energien am Ausgang mit dem am ersten Mikrofon.
Bei positiven Energien ergibt sich für die Verbesserung

```math
\Delta SIR=10\log_{10}\frac{E_{Z,out}E_{S,in}}{E_{S,out}E_{Z,in}}.
```

Ein Anstieg von eins auf zwei ergibt 3,0103 dB. Der Winkelfehler ist der Arkuskosinus des auf
$[-1,1]$ begrenzten Skalarprodukts aus Soll- und Schätzrichtung in Grad. Beide Mediane entstehen
getrennt über die vorab unterscheidbaren Fälle.

##### Fehler am Winkelübergang

Im ebenen Profil ist die Differenz der Betrag des auf −180° bis unter 180° reduzierten Winkelrests. Zwischen
358° und 3° ergeben sich 5°. Für Raumvektoren gilt die Skalarproduktregel. Je Lauf werden Ziel und Störer mit
derselben eingefrorenen Richtungswahl summiert. Eine erneute Suche je Einzelquelle würde die SIR-Gegenprobe
verfälschen.

Für die dreidimensionale Gegenprobe normiert der Prüfer beide Richtungsvektoren, begrenzt ihr Skalarprodukt
auf −1 bis +1 und wandelt dessen Arkuskosinus durch Multiplikation mit 180 / π in Grad um. Die
Laufzeitsumme gleicht auf den spätesten Kanal aus. Zwei identische Impulse auf den ausgerichteten
Positionen jedes einer Zweiergruppe zugeordneten Kanals liefern nach Division durch zwei wieder einen
Einheitsimpuls.

##### Kontrollfall 116

**Geometrische Grenze einer Laufzeit**

Bei Mikrofonabstand 0,1715 m und Schallgeschwindigkeit 343 m/s beträgt die maximale Laufzeitdifferenz
0,5 ms und bei 48 kHz 24 Frames. Eine Beobachtung mit zwölf Frames entspricht im Fernfeld der Hälfte der
maximalen Projektion und damit 30 Grad zur Flächennormalen im gewählten ebenen Messprofil.
Der symmetrische Gegenfall weist die zweite geometrisch mögliche Richtung als Alternative aus.
Eine Zuordnung von 25 Frames verletzt die physikalische Paargrenze dieses idealen Testaufbaus.
Nicht synchronisierte Zeitbasen verhindern das gemeinsame Rendering vor der Summierung.

### Zeit- und Tonhöhenbearbeitung

#### LH-FA-117.a — Time Stretching · Muss

Der Phasenvocoder schätzt die Frequenz aus der um den erwarteten Phasenschritt bereinigten Phasendifferenz.
Er integriert sie am Syntheseraster und verankert Transienten an der Zielzeit. Die Länge ergibt sich durch
einmalige Rundung der skalierten Gesamtzahl der Frames. Faktor eins nutzt den direkten Pfad. Der Bericht
führt Ereignisse auf beiden Zeitachsen. Nicht endliche, nicht positive und außerhalb des Profilbereichs aus
SPEC-081 liegende Zeitfaktoren weist die Planung vor dem Rendern mit SPEC-011 ab.

Das Referenzprofil akkumuliert pro Bin den erwarteten Phasenschritt $2\pi kH/N$ plus die auf das Hauptintervall
gefaltete Restabweichung und skaliert ihn mit dem Verhältnis von Synthese- zu Analysehop. Markierte
Attackpositionen dienen als lokale Phasenanker. Die Randbehandlung verkürzt nur den letzten gültigen
Teilblock auf die Sollzahl.

##### Phasenfortschreibung

Für Binfrequenz $w=2\pi k/N$, Analysehop $A$ und tatsächlichen Synthesehop $B$ in Frames gilt

```math
\hat w=w+\mathrm{wrap}_{[-\pi,\pi)}(\phi_m-\phi_{m-1}-wA)/A,\quad p_m=p_{m-1}+B\hat w.
```

Die erste gültige Analysephase initialisiert den Ausgang. Bei neuem Transientenanker startet die Integration
dort neu.

##### Integration auf ganzen Hops

Für nominellen Stretch s und Analysehop A setzt das Prüfprofil die Syntheseposition auf R(m · s · A) gemäß
LH-FA-95.a. Die Differenz aufeinanderfolgender Positionen ergibt B. Bei s · A = 2,5 entstehen Positionen 0,
3, 5 und 8. In der Synthese folgen die Phasenschritte genau diesen Abständen. Der Rückweg normalisiert mit
der tatsächlichen Fensterdeckung.

Im Kontrollpfad für markierte Transienten übernimmt der Renderer am Anker die Analysephase und hält in
benachbarten gültigen Bins die gewickelte Differenz zur zugeordneten lokalen Spitze fest. Der Zeitplan
begrenzt die Stütze auf den Abstand zum nächsten Anker. Ein leeres Spektrum erzeugt keine neue
Phasenreferenz.

Im technischen Neutralversuch haben Analyse und Synthese denselben Hop. Der Rest nach Abzug der nominalen
Binbewegung wird auf das Intervall von −π einschließlich bis π exklusiv abgebildet. Bei positivem Binbetrag
ergibt die Integration wieder die gemessene Phase modulo 2π. Dies prüft den internen Pfad unabhängig von
der direkten Weiterleitung.

##### WSOLA-Alternative · Soll

Das Zeitbereichsprofil verwendet Hann-Fenster mit 1024 Frames und Synthesehop 512. Segment m beginnt nominell bei
R(m · 512 / s) für Stretch s. Innerhalb von ±256 Frames um diese Position wählt es den Beginn mit der größten
normierten Korrelation zur natürlichen Fortsetzung des vorigen Segments über 512 Frames. Bei Gleichstand gewinnt
der kleinere Betrag des Versatzes, danach der negative Versatz. Ohne positive Norm gilt Versatz null.
Alle Kanäle verwenden denselben Versatz. Ziellänge und Zeitabbildung entsprechen dem Phasenvocoder.
Fehlt das Profil in der Auslieferung, weist der Bericht die Alternative als nicht geliefert aus.

##### Kontrollfall 117

**Phasentransport mit geändertem Hop**

Die Referenz nutzt Fensterlänge 1024, Frequenzbin acht, Analysehop 256 und Synthesehop 384.
Der erwartete Phasenzuwachs beträgt zwei Perioden. Bei zusätzlicher Restdifferenz 0,2 Radiant erfolgt die
Hochrechnung auf drei Perioden plus 0,3 Radiant. Die Ziellänge für 1001 Eingangsframes und Zeitfaktor 1,5
beträgt nach der gemeinsamen Rundung 1502 Frames. Die Gesamtlänge wird vor jedem Zuschnitt genau einmal gebunden.
Bei Faktor eins verbleibt die ungestreckte Eingabe. Ein fehlender verbindlicher Zeitanker für ein obligatorisches
Transientenereignis erzeugt eine Diagnose vor Veröffentlichung des Ergebnisses.

#### LH-FA-118.a — Pitch Shifting · Muss

Für Tonhöhenfaktor p und Dauerfaktor d streckt der Renderer zunächst um $d\,p$ und liest danach mit Schritt p
auf der Zielachse. Die Endlänge wird aus d und der ursprünglichen Framezahl ermittelt. Der Bandfilter
berücksichtigt die Transposition. Bei $p=d=1$ bleibt der Pfad neutral. Nicht positive oder nicht endliche
Faktoren scheitern vor dem Rendern.

##### Getrennte Zielachsen

Bei Verschiebung $c$ in Cent und Dauerfaktor $d$ berechnet das Kontrollprofil

```math
p=2^{c/1200},\quad u_j=jp,\quad N_{out}=R(Nd).
```

Die Rundung $R$ folgt LH-FA-95.a, halbe Frames werden aufgerundet.

Die Zwischenstreckung um $dp$ liefert den Lesebereich für $u_j$. Die endgültige Länge folgt direkt aus der
Eingabe.

##### PSOLA-Alternative · Soll

Das Profil für einstimmige Quellen setzt Periodenmarken anhand der Grundfrequenz aus LH-FA-05.a auf das lokale
Betragsmaximum gleicher Polarität. Je Zielmarke übernimmt es ein Hann-gefenstertes Segment von zwei Perioden um die
zeitlich nächste Quellmarke. Der Abstand der Zielmarken beträgt die lokale Periode geteilt durch p. Der Dauerfaktor
d bildet Zielzeiten vor der Auswahl auf Quellzeiten ab. Bei gleichem Abstand gewinnt die frühere Marke.
Stimmlose Abschnitte verwenden Marken im Abstand von 10 ms und Tonhöhenfaktor eins. Bei mehrstimmigem
Material bleibt das Profil gesperrt und meldet den Grund. Fehlt es in der Auslieferung, weist der Bericht die
Alternative als nicht geliefert aus.

##### Achsenprobe in beiden Richtungen

Bei p = 2, d = 0,75 und 800 Frames entstehen nominal 1200 Zwischenframes und 600 Zielframes. Die letzte
Leseadresse ist 1198. Das Interpolationsprofil begrenzt vor dem Lesen auf das zulässige Band aus LH-FA-95.a.
Der Sollprüfer misst Frequenz und Länge separat nach der Laufzeitbereinigung.

##### Kontrollfall 118

**Zwei unabhängige Stellgrößen**

Eine Eingangsspur besitzt 4800 Frames. Der Auftrag fordert Dauerfaktor 1,25 und Frequenzfaktor zwei.
Die Vorstufe erzeugt im isolierten Kontrollprofil 12 000 Frames. Danach führt der Schritt zwei zu 6000 Frames.
Die elektronische Frequenzreferenz bei 500 Hz erscheint bei 1000 Hz. Mit Dauerfaktor eins ergeben sich bei
gleichem Frequenzfaktor 4800 Ausgangsframes. Bei beiden Faktoren eins ist der Pfad neutral.
Negative Transposition als Halbtöne ist zulässig und ergibt einen positiven Faktor.
Ein negativer linearer Transpositionsfaktor scheitert vor dem ersten Filterzugriff.

#### LH-FA-119.a — Formant Shifting und Formant Preservation · Soll

Der Bearbeiter trennt spektrale Hüllkurve und Anregung. Im Verschiebungsmodus verschiebt er die Resonanzen
und hält die Anregungsperiode fest. Zur Formanterhaltung bei Transposition ersetzt er die verschobene
Hüllkurve durch die ursprüngliche. Nicht identifizierbare Mischungen bleiben markiert. Ein instabiles
Zielmodell wird vor Synthese abgelehnt.

##### Hüllkurventransport

Für positive Hüllkurve $H$, Spektrum $X$ und Formantfaktor $q$ lautet die spektrale Kontrollprobe

```math
Y(f)=\frac{X(f)}{H(f)}H(f/q).
```

Der Renderer interpoliert logarithmische Pegel innerhalb des gültigen Bands. Bei Erhaltung nutzt er die
ursprüngliche Hülle am Zielbin.

##### Erhaltung mit verschobenem Träger

Bei Pitchfaktor p und gewünschtem Hüllkurvenfaktor q ersetzt der Prüfer im bereits transponierten Spektrum
den Faktor H(f / p) durch H(f / q). Für p = 2 und q = 1 folgt bei 1000 Hz die Korrektur H(1000) / H(500). Nur
bei gültigem Nenner und innerhalb des gemeinsamen Stützbereichs ist dieser Quotient messbar.

Bei Formanterhaltung und verstimmter Quelle setzt der Prüfer den Zielhüllkurvenfaktor auf eins. Nach der
Rücktransformation misst er die Formanten erneut nach LH-FA-98.a. Damit erfasst er auch Fehler der Synthese
außerhalb der ursprünglichen Analysebins.

##### Kontrollfall 119

**Resonanzbewegung bei erhaltener Anregung**

Im Quellenpaar mit Referenzperiode 240 Frames bei 48 kHz beträgt die Grundrate 200 Hz.
Der Kontrollauftrag verschiebt die Resonanzen 500 und 1500 Hz mit Faktor 1,2 auf 600 und 1800 Hz.
Die Anregungsperiode bleibt 240 Frames. Der separate Erhaltungsmodus hält bei einer Transposition
der Anregung um Faktor zwei beide ursprünglichen Resonanzziele fest.
Eine fehlende verlässliche Hülle sperrt die gesicherte Verschiebungsangabe. Bei einem Polradius mindestens
eins scheitert die Bindung vor der Synthese gemäß LH-FA-98.a.

#### LH-FA-120.a — Pitch Correction und Harmonizer · Soll

Die Korrektur wählt das nächste zulässige Ziel in Cent zur konfigurierten Stimmung. Die Stärke skaliert das
Intervall, die Übergangskurve glättet die Änderung über die vorgegebene Dauer. Bei gleichwertigen Zielen
bleibt die Quelle ohne explizite Vorgabe erhalten. Jede Harmoniestimme rendert eine separate Spur mit dem
Zeitraster der Eingabe.

##### Intervallregel

Für gültige Ziele $S$ in Cent, gemessenen Wert $c$ und Stärke $a$ gilt vor der zeitlichen Glättung

```math
t=\arg\min_{s\in S}|s-c|,\qquad p=2^{a(t-c)/1200}.
```

Bei gleichen Abständen ohne explizite Vorgabe entfällt das Ziel und es gilt $p=1$. Jeder zusätzliche
Harmoniepfad multipliziert mit seinem eigenen Intervallfaktor.

##### Entscheidung an der Skalenmitte

Das Prüfprofil rechnet jeden erlaubten Ton relativ zur gleichen positiven Bezugsfrequenz in Cent um. Bei
Gleichstand behält es die Originalhöhe bei und meldet beide Ziele mit dem Status mehrdeutig. Der Auftrag kann
stattdessen ausdrücklich „bisheriges Ziel“, „tieferes Ziel“ oder „höheres Ziel“ vorgeben. Fehlt beim Wert
„bisheriges Ziel“ ein Vorgänger, bleibt ebenfalls die Originalhöhe. Am ersten ungestimmten Frame endet der
aktuelle Zielpfad. Eine Harmonisierung übernimmt die korrigierte Zeitachse und fügt pro Zweig das gebundene
Intervall vor der Frequenzumrechnung hinzu.

Das lineare Übergangsprofil interpoliert die Zielabweichung in Cent nach LH-FA-150.a und führt die Ratio erst
dem Pitchpfad zu. Mit Korrekturanteil ½ und gemessener Abweichung +80 Cent zur einzigen Zielposition beträgt
der angewandte Schritt −40 Cent. Der verbleibende Abstand ist +40 Cent. Unstimmhafte Regionen umgehen die
logarithmische Umrechnung.

##### Kontrollfall 120

**Gleicher Abstand zu benachbarten Stufen**

Ein Steuerwert liegt 35 Cent über dem ersten zulässigen Ziel. Bei Korrekturstärke 0,6 verschiebt er sich
um 21 Cent nach unten, sodass 14 Cent verbleiben. Bei einem Ausgangswert exakt zwischen zwei Zielen mit
Abstand 100 Cent entstehen zwei zulässige Alternativen zu je 50 Cent.
Ohne explizite Vorgabe bleibt die Originalhöhe erhalten. Ein fest gewähltes Ziel löst den Gleichstand mit
dokumentierter Entscheidung auf. Die Diagnose trennt diese Entscheidung von einer automatischen Erkennung.
Eine ungültige Stimmung scheitert vor dem Binden der zusätzlichen Stimmen.

#### LH-FA-121.a — Vocoder · Soll

Im Referenzprofil teilen 8–32 Bänder Modulator und Träger mit denselben Bandkanten. Die geglättete
RMS-Hüllkurve je Modulatorband steuert das entsprechende Trägerband mit dokumentiertem Bezugspegel. Ein
stummer Träger ergibt standardmäßig Stille. Ein aktivierter Rauschträger trägt eine eigene Kennung. Nicht
ausgerichtete Eingänge werden zurückgewiesen.

##### Bandsteuerung

Für $W$ Modulatorwerte $m_b$ je Band mit positivem Bezugswert $r_b$ und Trägerband $c_b$ gilt

```math
e_b[n]=\sqrt{\sum_{j=0}^{W-1}m_b[n-j]^2/W},\quad y[n]=\sum_b c_b[n]\tilde e_b[n]/r_b.
```

Die Tilde bezeichnet die geglättete Hüllkurve gemäß LH-FA-104.a. Der Kaltstart verwendet Nullfortsetzung.

##### Unabhängige Bandprobe

Für Modulatorwerte 0, 1, 0, −1 im Fenster der Länge vier ergibt sich √0,5. Bei stationärem Hüllwert,
Bezugspegel √0,5 und Trägerwert 0,25 folgen 0,25 als Beitrag. Der Prüfer bandfiltert den Summenausgang erneut
und vergleicht je Band die RMS-Folge mit der unabhängigen Zielspur auf laufzeitgleichen Fenstern.

##### Kontrollfall 121

**Bandanregung mit stummem Träger**

Das Testprofil mit acht Bändern definiert je Band einen RMS-Bezug von 0,5 FS.
Ein geglätteter Modulatorwert 0,25 FS liefert im linearen Kontrollzweig den Faktor 0,5 für dieses Band.
Eine Trägerspur von 0,2 FS erhält hier den Wert 0,1 FS vor der Bandsumme. Ein stummer unveränderter Träger
bleibt bei jedem positiven Steuersignal stumm. Der separate Rauschpfad braucht eine explizite Wahl und Seed.
Eine Eingangsspur bei 44,1 kHz und die andere bei 48 kHz dürfen nur mit gebundenem Ratenübergang dieselben
Bandgrenzen belegen. Andernfalls scheitert die Ausrichtung gemäß SPEC-046.

#### LH-FA-122.a — Spektrales Morphing · Kann

Die Eingänge werden vor der Überblendung auf gemeinsame Zeit- und Frequenzraster abgebildet. Der Betrag je
Bin ergibt sich aus $(1-w)A+wB$. Die Phase folgt dem vereinbarten kontinuierlichen Phasenprofil. Für $w=0$ und
$w=1$ wird das jeweilige vollständige Modell verwendet. Die beiden Originale bleiben getrennt. Ohne gültige
Ausrichtung oder bei w außerhalb [0,1] endet der Auftrag mit Fehler.

##### Phasenmischung

Im kürzesten Phasenbogen des Kontrollprofils gilt pro gültiger Spektralzelle

```math
p=\phi_A+w\mathrm{wrap}_{[-\pi,\pi)}(\phi_B-\phi_A),\quad X=((1-w)A+wB)e^{ip}.
```

Der Renderer führt die resultierende Phase über die Zeit fort. Bei einer stummen Seite gilt die Phase der
belegten Seite.

##### Phasenrand

An der halben Umdrehung bildet die Kontrollregel +π auf −π ab. Für einen stummen Bin und einen belegten Bin
übernimmt sie im Inneren die Phase des belegten Bins. Bei zwei stummen Bins ist die komplexe Ausgabe null.
Die Endpunkte kopieren die jeweils gewählte Eingangsrepräsentation vor der Interpolation. Die Probe
vergleicht anschließend die rekonstruierte Wellenform.

##### Kontrollfall 122

**Übergang zwischen komplexen Spektren**

Die Vergleichsprobe wählt Beträge zwei und sechs sowie Gewicht 0,25. Der resultierende Betrag ist drei.
Für das technische Phasenprofil mit kürzestem Kreisbogen zwischen 170 und −170 Grad erfolgt die Bewegung
über die positive 180-Grad-Grenze. Bei Gewicht 0,25 beträgt der Wert 175 Grad.
Ein exakt entgegengesetztes Paar erfordert die vorab erklärte Richtungsregel.
Bei Gewicht null folgt die gesamte Ausgabe der ersten Quelle samt ihrer Phasenhistorie.
Eine fehlende gemeinsame Zeitabbildung sperrt den Vergleich. Extrapolation außerhalb des Gewichtbereichs
ist im deklarierten Einheitsprofil unzulässig.

### Rhythmus und musikalische Struktur

#### LH-FA-123.a — Tempo-, BPM- und Beat-Tracking · Muss

Die Pulssuche vergleicht periodische Maxima der Einsatzstärke und verbindet Pulspositionen über einen
zeitabhängigen Pfad mit Kosten für abrupte Tempoänderungen. Bei Abstand Δt in Sekunden gilt $\mathrm{BPM}=60/\Delta t$.
Halbes und doppeltes Tempo bleiben explizite Kandidaten. Stille setzt keine Beats. Die 1:1-Zuordnung nach
LH-QA-66 zählt jede Schätzung höchstens einmal.

##### Pulspfad

Für nichtnegative Einsatzstärken $e_n$ im Abstand $H$ Frames bezieht das Prüfprofil jeden Wert auf den Pegel
seiner Umgebung. $G_n$ ist das Maximum von $e$ innerhalb von 0,75 s um $n$. $U_n$ umfasst die Positionen
innerhalb von 1,5 s um $n$. Unter den Werten $G_i$ mit $i\in U_n$, die mindestens 20 % des größten
erreichen, ist $q_n$ das untere Quartil. Bei $z$ aufsteigend sortierten Werten ist das der Wert mit Index
$\lfloor (z-1)/4\rfloor$ ab null. Für einen Auswerteabschnitt mit $N$ Werten gilt

```math
c_n=\min\left(1,\frac{e_n}{\max(q_n,\;0{,}05\max_i e_i)}\right),\qquad
\bar c=\frac1N\sum_i c_i,\qquad o_n=\frac{c_n-\bar c}{\max_i c_i-\bar c}.
```

Der örtliche Bezug hält leise Abschnitte neben lauten auswertbar. Einzelne starke Akzente bestimmen ihn
nicht. Bei Stille oder gleichem Maximum und Mittelwert von $c$ bleibt das Tempo offen. Der Wert $p(x)$ ist
die größte Stärke $o$ innerhalb von 20 ms um Position $x$, mindestens null. Für den Abstand $d$ misst $m$
die stärkste regelmäßige Teilung zwischen zwei Pulsen:

```math
m(n,d)=\max_{M\in\{2,3,5\}}\frac1{M-1}\sum_{j=1}^{M-1}p\left(n-\frac{jd}{M}\right)
```

```math
V(n,d)=\frac{dH}{f_s}\left(o_n-\frac{m(n,d)}2\right)+\max_b\left(V(n-d,b)-\lambda\ln^2\frac db\right),
\qquad BPM=\frac{60f_s}{Hd}.
```

Der Faktor $dH/f_s$ in Sekunden bewertet jede Strecke nach ihrer Dauer. Ein doppeltes Tempo gewinnt dadurch
nicht allein durch mehr Pulse. Der Abzug von $m/2$ verhindert ein zu langsames Tempo, das Pulse überspringt.
Ein Pfad beginnt mit Wert null an einem lokalen Maximum mit $o_n\ge 0{,}25$. Rückzeiger führen vom besten
Endpunkt zur Pulsfolge. Ohne positiven Pfadwert bleibt das Tempo offen.

**Teilungsprobe.** Ohne Grundpegel und Mittelwertabzug haben Pulse die Stärke eins und die Achtel dazwischen
die Stärke r. Der Wert je Sekunde beträgt für das Pulstempo 1 − r/2 und für das doppelte Tempo (1 + r)/2. Bei
r = 0,05 stehen 0,975 gegen 0,525. Bei r = 0,5 sind beide gleich 0,75.

##### Rückweg zum Puls

Der Prüfer speichert zu jeder Pulspfadposition den vorigen Abstand und den zugehörigen Frame. Er startet beim
größten gültigen Endwert und folgt den Zeigern rückwärts bis zur Startmarke. Bei 48 kHz und Hop 480
entsprechen 50 Schritte 0,5 s. Das Gitter enthält dann auch 25 und 100 Schritte, soweit der Tempobereich sie
zulässt.

**Belastbarer Puls.** Der Prüfer sammelt zwischen erstem und letztem Beat alle lokalen Maxima von $c$, die
mindestens die Hälfte des Medians der Beatwerte erreichen. Ein Beatwert ist das größte $c$ innerhalb von 20
ms. Ein Maximum liegt im Raster, wenn es höchstens 20 ms von einem Beat oder von einer Teilung des
Beatabstands in zwei, drei, vier oder fünf gleiche Teile entfernt ist. Liegen mehr als 25 % der Maxima
außerhalb, bleibt das Tempo offen, und die Ausgabe enthält keine Beats. Tonloses Rauschen verfehlt diese
Grenze, weil seine Maxima unregelmäßig fallen.

**Pausen.** Der Grundpegel folgt aus allen Werten $e$ des Abschnitts. $Q_1$ und $Q_3$ sind die Werte mit
Index $\lfloor N/10\rfloor$ und $\lfloor 3N/10\rfloor$ der aufsteigend sortierten Folge, gezählt ab null.
Ein Beat hat einen Einsatz, wenn das Maximum von $e$ innerhalb von 20 ms das Doppelte des Medians von $e$ in
$U_n$ und den Wert $Q_3+14\,(Q_3-Q_1)$ übersteigt. Unabhängig davon genügt ein starker Einsatz. Stark ist
ein Maximum über der Hälfte des Werts mit Index $\lfloor 0{,}9L\rfloor$ der aufsteigend sortierten Maxima
aller $L$ Beats, gezählt ab null. Das erhält dichte Folgen mit langem Ausklang und gilt auch, wenn Pausen
bis zu 80 % der Beats belegen. Leise Abschnitte bleiben erhalten, soweit ihre Pulse eine der beiden
Bedingungen erfüllen.

Eine Pause umfasst jede Folge von drei Beats ohne Einsatz und jede Folge von fünf Beats, von denen
mindestens vier keinen Einsatz haben und keiner einen starken Einsatz hat. Beats mit Einsatz am Rand einer
solchen Folge gehören nicht dazu. Überlappende und aneinandergrenzende Folgen bilden eine Pause. Sie muss
mindestens drei aufeinanderfolgende Beats ohne Einsatz enthalten. Alle Beats einer Pause entfallen aus der
Ausgabe, das Tempo bleibt dort unbesetzt. Einzelne und doppelte Lücken zwischen starken Einsätzen behalten
ihre Beats. Bei 120 BPM und einer Pause von 4 s mit Stille oder konstantem Grundpegel von 1 % entstehen
keine Beats in der Pause.

Bei λ = 5, Pulsen der Stärke eins alle 50 Schritte und 1 % Grundpegel gewinnt 120 BPM, auch mit Achteln von
5 % Pulsstärke. Eine Fortsetzung setzt einen erreichbaren Vorgängerabstand voraus. Tempi im Verhältnis ¼, ⅓,
½, 2, 3 und 4 zum gewählten Tempo führt der Bericht als Alternativen mit ihrem eigenen Wert je Sekunde,
soweit der Tempobereich sie enthält. Liegt ein solcher Wert höchstens 20 % unter dem des gewählten Pfads, bleibt die
Zuordnung mehrdeutig und der Bericht führt alle betroffenen Kandidaten nach SPEC-045.

Schläge mit abwechselnder Stärke 0,4 und 1,0 sind von einem halb so schnellen Puls mit Achteln der Stärke
0,4 nicht unterscheidbar. Nach der Teilungsprobe stehen 0,8 für das langsame gegen 0,7 für das schnelle
Tempo. Der Abstand beträgt 12,5 %, der Bericht meldet die Mehrdeutigkeit.

##### Kontrollfall 123

**Pulsraster und Zählung knapp vor einer Grenze**

Der Kontrollauftrag verwendet gleichbleibenden Pulsabstand von 24 000 Frames bei 48 kHz. Die Referenz ergibt
120 BPM. Ein zweiter Kandidat bei 12 000 Frames entspricht 240 BPM und gehört zur Doppeldeutung.
Eine Schätzung 123,6 BPM erreicht bei Soll 120 BPM die positive Toleranz aus LH-FA-123 genau.
Ein Versatz von 3360 Frames liegt exakt bei 70 ms. Ein weiterer Frame verhindert die Ereignisbindung.
Bei nur einem belegten Puls ohne plausibles Folgeraster fehlt eine gesicherte Periodendauer.
Die Negativprobe ohne nachweisbare Aktivität liefert keine zusätzlichen Beats.

#### LH-FA-124.a — Downbeat-, Taktart- und Tempokartenanalyse · Soll

Die Metrumsuche bewertet zyklische Akzentfolgen für 2/4, 3/4, 4/4 und 6/8 auf dem Pulsraster. Die Ausgabe
trennt Gruppierung, Zähleinheit, Downbeat und Taktintervall. Im 6/8-Profil sind zwei Dreiergruppen von sechs
Achtelpulsen unterscheidbar. Bei Lieferung der Soll-Erweiterung kommen 5/4 und 7/8 hinzu. Für 5/4 prüft das
Profil die Gruppierungen 3+2 und 2+3 auf Viertelpulsen, für 7/8 die Gruppierungen 2+2+3, 2+3+2 und 3+2+2 auf
Achtelpulsen. Die Vorlage trägt eins am Taktanfang, 0,5 an jedem weiteren Gruppenanfang und null auf den
übrigen Pulsen. Ohne Lieferung meldet der Bericht diese Taktarten als nicht geprüft. Nicht vereinbare feste
Anker erzeugen einen Fehler. Uneindeutige Gruppierungen bleiben Alternativen.

##### Taktphase

Für Akzentwerte $a_i$, zyklische Vorlage $v$ der Länge $L$ und Phase $p$ gilt im Kontrollprofil

```math
C(p)=\sum_i a_i v_{(i-p)\bmod L}/(\|a\|_2\|v_{wiederholt}\|_2).
```

Die wiederholte Vorlage umfasst exakt den Beobachtungsbereich. Nullnorm oder gleiche Maxima verhindern eine
eindeutige Wahl.

##### Taktkarte

Je Kandidatenphase p liegt ein Taktanfang genau bei einem Pulsindex i mit Rest null für (i − p) geteilt durch
L. Für L = 3 und p = 1 sind 1, 4 und 7 Anfänge. Das Prüfprofil bindet für 6/8 zwei Dreiergruppen auf dem
Achtelraster. Die Tempokarte speichert zusätzlich die Pulsdauer und die Bezugsnote, damit eine andere
Zähleinheit denselben Zeitpunkt beschreibt.

Für ein kurzes Referenzraster mit drei Taktpositionen und Akzenten 1, 0, 0, 1, 0, 0 ergibt die wiederholte
Einheitsvorlage auf den Positionen 0 und 3 den Score eins. Die beiden anderen zyklischen Verschiebungen
liefern null. Das Labor vergleicht die zusammengesetzte Taktart zusätzlich auf der feineren Unterteilung.

##### Kontrollfall 124

**Unterschied zwischen Pulszahl und Gruppierung**

Der Zeitvergleich setzt sechs aufeinanderfolgende Achtelabstände von 250 ms zu 1,5 s Gesamtlänge zusammen.
Das gebundene 6/8-Profil legt die beiden übergeordneten Anker auf die Positionen 0 und 750 ms.
Drei Zweiergruppen verwenden im Kontrollfall die Positionen 0, 500 und 1000 ms.
Die Probe mit sechs gleich gewichteten Positionen und ohne Taktanker lässt beide Erklärungen offen.
Ein erzwungener Start auf demselben Quellframe mit widersprechender Taktposition endet vor der Pfadauswahl
mit SPEC-011. Die Auswertung protokolliert die verlangte Zähleinheit neben dem Taktlabel.

#### LH-FA-125.a — Swing-, Groove- und Timinganalyse · Soll

Für den Swing-Anteil in Prozent bei drei aufeinanderfolgenden Rasterereignissen $t_0\lt t_1\lt t_2$ gilt

```math
\mathrm{Swing}=100\,\frac{t_1-t_0}{t_2-t_0}.
```

Mikro-Timing ist die signierte Differenz zum zugeordneten Raster in ms. Die Zusammenfassung
speichert Akzent und Streuung je Position. Ohne verlässliche Paargrenzen bleibt Groove unbestimmt. Ein nicht
steigendes Nutzerraster ist ungültig.

##### Signierte Abweichung

Für die mittlere Position eines Paars ergibt sich der Versatz gegenüber gerader Unterteilung als t₁ − (t₀ +
t₂) / 2. Bei Zeiten 0, 0,3 und 0,5 s sind das +50 ms und 60 % Swing. Das Profil gruppiert die Reste nach
Rasterposition. Die Streuung der vollständigen Probe ist die Wurzel der mittleren quadratischen Abweichung
vom Gruppenmittel.

Für ein gewünschtes Swing-Verhältnis als langer zu kurzem Abstand teilt der Prüfer den Swing-Prozentwert
durch 100 minus diesen Wert. 60 % ergeben 60 / 40 = 1,5. Bei nicht aufeinanderfolgenden Ereignissen bleibt
die Zuordnung zum Paar offen.

##### Kontrollfall 125

**Abweichung vom geraden Raster**

Drei Kontrollpositionen liegen bei 0, 320 und 500 ms. Der Anteil der ersten Teilung beträgt 64 %.
Gegen das gerade Soll von 250 ms ergibt sich in der Mitte eine Verspätung von 70 ms.
Bei unverändertem ersten und letzten Zeitpunkt und Mitte 250 ms ergibt sich 50 % und Mikroversatz null.
Bei einem gemeinsamen Zeitversatz von 40 ms ändern sich die Quotienten nicht.
Ein Nutzerraster mit zwei identischen aufeinanderfolgenden Marken scheitert vor Division.
Ein fehlender belastbarer Puls hält die Auswertung gemäß LH-FA-123.a offen.

#### LH-FA-126.a — Tonart-, Tonleiter- und Modalitätsanalyse · Muss

Zeitlich gewichtete Tonklassenprofile liefern pro Abschnitt Kandidaten für alle Transpositionen der sieben
diatonischen Modi. Eine Übergangsstrafe stabilisiert Wechsel über Fenster hinweg. Die Ausgabe führt Rang,
Grundton, Modus und ggf. alternative Schreibweisen. Bei einem isolierten Ton oder Stille fehlt ein
gesichertes Zentrum. Die zeitgewichtete Dur/Moll-Auswertung und die Moduswertung verwenden getrennte
Korpora.

Das Auswerteprofil unterscheidet die zwölf möglichen Grundtöne von der Modusklasse. Die Klassenreferenz
umfasst Ionisch, Dorisch, Phrygisch, Lydisch, Mixolydisch, Äolisch und Lokrisch. Der Bericht veröffentlicht bis
zu drei verschiedene Modusvorschläge. Bei gleicher Evidenz haben sie denselben Rang. Jede Modusklasse kommt dabei
höchstens einmal vor. Die Zuordnung zu Dur und Moll
erfolgt zeitgewichtet im eigenen Korpus.

##### Tonklassenrotation

Für Dauer $t_i$, Evidenz $e_i$ und Klasse $k_i$ berechnet der Prüfer pro Abschnitt

```math
x_k=\sum_{i:k_i=k}t_i e_i,\qquad s_r=\sum_k x_k m_{(k-r)\bmod12}/(\|x\|_2\|m\|_2).
```

Das Profil vergleicht jede Modusmaske $m$ bei gleicher Evidenz. Identische Mengen benötigen zusätzliche
Zentrumsevidenz.

##### Zeitgewichteter Treffer

Der Prüfer vereinigt die Intervallgrenzen der Schätzung und der gültigen Referenz. Er zählt die Länge jeder
Teilstrecke genau einmal, wenn die Sollklasse unter den ersten k verschiedenen Kandidaten liegt. Sieben
passende und drei verfehlte Sekunden ergeben 70 %. Bei nicht belegten gültigen Abschnitten bleibt die Dauer
im Nenner.

Im kleinen Erkennungsprofil ist die Modusmaske auf den sieben Stufen eins und sonst null. Die erste Stufe
erhält zusätzlich das gebundene Grundtongewicht. Die zeitliche Rekursion folgt LH-FA-12.a mit dem Paar aus
Zentrum und Modus als Zustand. Ohne Grundtongewicht ergeben rotierte Modi gleicher Tonmenge eine gemeinsame
Evidenzgruppe.

##### Kontrollfall 126

**Gewichtung eines tonalen Wechsels**

In einem 10-s-Abschnitt liegt sechs Sekunden lang das erste gültige Zentrum vor und danach vier Sekunden
das zweite. Eine konstante Schätzung des ersten Zentrums hat bei vollständiger Gegenbeschriftung 60 %
zeitlichen Erfolg. Eine Segmentierung der ersten sechs Sekunden in drei Teile ändert die Gewichtung nicht.
Bei exakt gleichwertigen relativen Profilen ohne gesicherte Stufe erhält der Bericht beide Alternativen.
Die kurze Einzelspur mit nur einer belegten Klasse lässt die Alteration anderer Stufen unbestimmt.
Die leere Beobachtung trägt keine erzwungene Tonart.

#### LH-FA-127.a — Harmonische Funktionsanalyse · Soll

Die Funktion ordnet Akkordgrundtöne und Qualitäten relativ zum jeweils gültigen tonalen Zentrum ein. Das
Basisprofil vergleicht Stufen I, IV und V mit Tonika, Subdominante und Dominante. Übergänge wie V nach I
erzeugen Kadenzkandidaten mit Zeitgrenzen. Bei Modulation bleiben beide Bezugsrahmen sichtbar. Ohne tonale
Evidenz entfällt das Funktionslabel.

##### Stufenzuordnung

Für Akkordgrundton $r$, Zentrum $z$ und geordnete Skalenabstände $s_i$ prüft das Profil

```math
d=(r-z)\bmod12,\qquad I=\lbrace i:s_i=d\rbrace.
```

Bei eindeutigem Index prüft der Rechner die Qualität der zugehörigen Stufe. Skalenfremde Fälle bleiben
gesondert sichtbar.

##### Funktionsfolge

Das einfache Durprofil ordnet den Grundabständen 0, 5 und 7 bei passender Qualität die Funktionen T, S und D
zu. Beim Übergang von Abstand 7 auf 0 prüft es vor dem Kadenzentscheid das unveränderte Zentrum. Für die
Vergleichsdauer schneidet es die beiden Akkordabschnitte an jeder Zentrumgrenze. Ein Wechsel innerhalb der
Folge teilt den Befund.

##### Kontrollfall 127

**Wechsel des Bezugsrahmens**

Das technische Klassenschema bindet eine unveränderte Dur-Qualität mit beobachteter Grundklasse sieben.
Relativ zu Grundklasse null beträgt der Abstand sieben Halbtonschritte, relativ zu Klasse sieben beträgt
er null. Im einfachen Hauptfunktionsprofil folgt daraus zuerst die Dominante und danach die Tonika.
Die Abschnittsgrenze gehört zur zweiten Bewertung. Beide Zuordnungen besitzen ihre eigene lokale Zentrumkennung.
Bei unklarem Zentrum bleiben die beiden Ableitungen jeweils als bedingte Annahme sichtbar.
Ohne tonalen Nachweis entsteht kein Funktionsurteil gemäß SPEC-045.

#### LH-FA-128.a — Musikalische Struktur-, Percussion- und Instrumentenanalyse · Soll

Neuigkeitsmaxima im Selbstähnlichkeitsbild begrenzen Abschnitte, wiederholte Teilfolgen bilden Gruppen. Ein
getrennter Ereignispfad klassifiziert Kick, Snare und Hi-Hat anhand von Einsatz, Bandverlauf und Ausklang.
Die erweiterte Zuordnung prüft Bass, Schlagzeug, Streicher und Bläser sowie die unbekannte Klasse. Leere
Eingabe liefert leere Listen. Die eigenständige Refrainsuche bleibt unabhängig verfügbar.

##### Abschnittswechsel

Für je $W$ normierte Merkmalsvektoren vor und ab Position $n$ berechnet der Kontrollpfad

```math
D_n=\left\|\frac1W\sum_{i=1}^W(v_{n-i}-v_{n+i-1})\right\|_2^2.
```

Lokale Maxima über der Profilschwelle bilden Grenzen. Nur vollständige beidseitige Fenster zählen.

##### Getrennte Ereignisspuren

Für gleichzeitige Treffer verschiedener Schlagklassen erfolgt der 1:1-Abgleich innerhalb der Klasse. Eine
Vertauschung zweier verschiedener Sollklassen bei getrennten Zeitpunkten außerhalb der Toleranz ergibt zwei
fehlende und zwei zusätzliche Ereignisse. Für Abschnittsgrenzen benutzt der Prüfer eine separate Paarung.
Instrumentenlabels verwenden den Mengentest aus LH-FA-73.a.

Der kleine Klassifikator bildet pro Einsatz den normierten Energievektor aus tiefem, mittlerem und hohem Band
und ergänzt die Zeit bis zum Hüllkurvenmaximum und die Dauer bis zum ersten Unterschreiten der Halbleistung.
Für jede vorab gebundene Klasse bestimmt er den Abstand gemäß LH-FA-73.a. Bei Überschreitung der jeweiligen
Annahmegrenze bleibt die Klasse offen. Getrennte Masken erlauben gleichzeitige Treffer.

##### Kontrollfall 128

**Eindeutige Paarung von Abschnittsgrenzen**

Eine Sollgrenze bei 10 s besitzt im technischen Referenzfall einen Treffer bei 12 s.
Bei 48 kHz liegen genau 96 000 Frames dazwischen. Die weitere Detektion bei 12 s plus einem Frame kann
dieselbe Sollgrenze nicht nochmals belegen. Für den Perkussionsvergleich gilt stattdessen die Toleranz
von 2400 Frames bei 48 kHz mit getrennter Klassenbindung.
Eine Meldung mit richtiger Zeit und falscher Klasse zählt auf der Zielseite als Auslassung und in der
gemeldeten Klasse als Fehlalarm. Der Bericht hält die Zugehörigkeiten überlappender Instrumente gemäß
SPEC-045 getrennt. Bei leerem Quellabschnitt entstehen keine automatischen Abschnittskennungen.

### Klangmodelle und Spielweisen

#### LH-FA-129.a — Formant-, LPC- und Source-Filter-Synthese · Muss

Das Quellenprofil erzeugt periodische Impulse, ungepulstes Rauschen oder eine instrumentelle Anregung.

##### Radius und Winkel eines Resonanzpaars

```math
r=e^{-\pi B/f_s},\qquad \theta=\frac{2\pi f_{\mathrm{Formant}}}{f_s}
```

Die Resonanzpaare formen die Hülle. Bandbreite $B$, Formantfrequenz und Rate $f_s$ stehen in Hz. Der
LPC-Pfad prüft das Nennerpolynom vor dem Rendern. Ohne Anregung und mit Nullzustand entsteht Stille. Der
deterministische Vergleich hält Seed und Filterzustand fest.

##### Reelle Resonanzstufe

Ein konjugiertes Paar mit Radius r und Winkel θ liefert den Nenner 1 − 2r · cos(θ) · z⁻¹ + r² · z⁻². Der
Prüfpfad führt je Resonanz zwei eigene Vorgängerwerte und normiert den Zähler am vereinbarten Bezugspunkt.
Die Rückrechnung mit LH-FA-98.a liefert aus −fₛ · ln(r) / π wieder B. Bei positivem B liegt r unter eins.

##### Kontrollfall 129

**Resonator aus Bandbreite und Phase**

Für einen Formant bei 3000 Hz, eine Bandbreite von 100 Hz und die Rate 48 kHz beträgt der Radius rund
0,993476. Der Winkel ist $\pi/8$. LH-FA-98.a muss aus diesem Polpaar bei ausreichender Anregung dieselben
beiden Größen innerhalb des Messprofils zurückliefern.
Der Kontrolllauf mit Eingabe null und Nullzustand liefert null. Ein gespeicherter gültiger Startzustand
darf dagegen den eigenen Ausklang produzieren.
Eine negative Bandbreite würde zu einem Polbetrag oberhalb von eins führen und sperrt die Bindung
vor Veröffentlichung der ersten rekonstruierten Probe.

#### LH-FA-130.a — Pulse-Density- und Phase-Distortion-Synthese · Soll

Die Pulsdichtesteuerung addiert den Sollanteil je internem Schritt zum Akkumulator und gibt bei Überlauf
einen Puls aus. Die Messung zählt Pulse im Profilfenster vor der Bandbegrenzung. Phase Distortion bildet die
normierte Phase stückweise monoton innerhalb einer Periode ab. Die neutrale Kurve ist die Identität. Eine
unstetige Periodenzuordnung ohne gültiges Profil wird abgelehnt.

##### Akkumulator

Für Sollanteil $u_n$ zwischen null und eins und Anfangsrest null gilt

```math
b_n=\lfloor r_{n-1}+u_n\rfloor,\quad r_n=r_{n-1}+u_n-b_n.
```

Die Pulszahl entspricht dem ganzzahligen Anteil der kumulierten Vorgabe. Der Rest überlebt die Blockgrenze.

##### Stückweise Phasenabbildung

Im Zweisegmentprofil verbindet die Kurve die Punkte (0,0), (a,b) und (1,1) mit 0 < a < 1 und 0 ≤ b ≤ 1. Bis a
gilt b · p / a. Darüber gilt b + (1 − b) · (p − a) / (1 − a). Bei a = ¼ und b = ½ erhält die Quellenfunktion
für p = ⅝ die Phase ¾. Beide Äste treffen am selben Wert b zusammen.

Die Gegenprobe summiert die ersten n Sollanteile unabhängig von den einzelnen Überträgen. Nähe zu einer
Ganzzahl behandelt sie mit dyadischen Sollanteilen im Kurzversuch. Für vier Werte 0,5 ab Rest null ergeben
sich zwei Pulse und ein Endrest null. Nach Downsampling bleibt die Dichtemessung an die interne Achse
gebunden.

##### Kontrollfall 130

**Übertrag des Pulszählers**

Das Testprofil startet mit Rest null. Pro internem Schritt addiert es den Anteil 0,25. Die ersten acht
Entscheidungen vor der Bandbegrenzung lauten 0, 0, 0, 1, 0, 0, 0, 1.
Nach den ersten drei Schritten trägt der Speicher 0,75. Die Wiederaufnahme am vierten Schritt erzeugt
den ersten Übertrag genau dort. Bei Dichte eins entsteht in jedem Schritt ein Puls, bei null keiner.
Die neutrale Phasenverzerrung bildet die Kontrollpositionen 0, 0,25 und 0,75 auf sich selbst ab.
Eine abnehmende Teilkennlinie im monotonen Profil sperrt die Aktivierung.

#### LH-FA-131.a — Chaotische, stochastische und Geräuschsynthese · Kann

Das chaotische Referenzprofil verwendet die beschränkte Folge

```math
x_{n+1}=r\,x_n(1-x_n), \qquad x_0\in[0,1],\quad r\in[0,4].
```

Stochastische Quellen verwenden getrennte Zufallszustände und Bandhüllen für Atem-
und Reibelaute. Zustandsverletzungen stoppen den Lauf vor Ausgabe ungültiger Werte. Die statistische Prüfung
gruppiert die Seeds je Profil gemäß LH-QA-68.

##### Unabhängige Zufallszweige

Die Kontrollquelle bildet aus einem vorzeichenlosen 32-Bit-Wort w den Wert (w + 0,5) / 4294967296 und
zentriert mit dem Faktor zwei und anschließender Subtraktion von eins. Der Sollrechner filtert die Folge pro
Band mit festem Anfangszustand. Er bestimmt je Seed Mittelwert und Leistung vor der Gruppenstatistik. Eine
andere Blockaufteilung verbraucht pro gültigem Schritt dieselbe Zahl von Wörtern.

Der Seed-Gegenversuch führt die Zustandsprobe aus LH-FA-152.a bei gleichem Generatorprofil auf dem nächsten
noch ungelesenen Wort durch. Für das chaotische Profil berechnet er die ersten Schritte in der festgelegten
Auswertungsreihenfolge und vergleicht längere Folgen über die gebundenen statistischen Merkmale, sobald das
Profil einen statistischen Vergleich vorsieht.

##### Kontrollfall 131

**Wiederholung einer beschränkten Folge**

Die Startprobe setzt die logistische Folge bei 0,25 und den Kontrollparameter auf vier.
Die erste Aktualisierung erreicht 0,75 und die zweite bleibt bei 0,75. Der Prüfer verwendet zusätzlich
den Anfangswert 0,125 mit erstem Folgewert 0,4375 und zweitem 0,984375. Damit kann ein eingefrorener
Generator den ersten Vergleich allein nicht bestehen.
Eine Änderung des Rausch-Seeds darf den deterministischen Zweig nicht verschieben.
Bei einem Start außerhalb des Einheitsintervalls scheitert die Planung vor Freigabe.
Die Berichtsstatistik trennt die zeitliche Wiederholung von der Spektralwertung über die 20 Seeds nach LH-QA-68.

#### LH-FA-132.a — Multisampling · Soll

Eine Zone enthält inklusive Noten- und Velocitygrenzen, Artikulation, lokale Ressourcenkennung, Priorität
und Mischbereich. Bei gleicher Priorität entscheidet außerhalb eines Mischbereichs die stabile Zonenkennung.
Im Überlappungsprofil ergänzen sich die linearen Gewichte zu eins. Die Auswahl erfolgt vor der
Stimmaktivierung. Eine fehlende Pflichtdatei verhindert den Trigger mit Diagnose.

##### Zonenüberblendung

Bei gemeinsamem Mischintervall von $a$ bis $b$ und Steuerwert $v$ berechnet der Plan

```math
w=\mathrm{clip}((v-a)/(b-a),0,1),\qquad y=(1-w)x_1+w x_2.
```

Eine Mischspanne benötigt $b>a$. Ein einzelner gemeinsamer Punkt folgt der Prioritätsregel.

##### Zonenstimmung

Für Sollfrequenz f, Wurzelfrequenz g und Ressourcenrate R beträgt der Leseschritt R · f / (fₛ · g). Bei 24
kHz und 48 kHz sowie dem Verhältnis zwei folgt Schritt eins. Jede überblendete Zone erhält ihren eigenen
Schritt und Loopzustand. Die Komponenten werden erst nach dem Ratenabgleich mit den Zonengewichten
multipliziert.

Vor der Gewichtung schneidet der Plan die zulässigen Bereiche aller Kriterien. Bei gebundenem Intervall von
Velocity 48 bis 80 und Velocity 56 beträgt der normierte Abstand (56 − 48) / 32 = ¼. Die Gewichte betragen
¾ und ¼. Die zweite Ressource muss auch dann gültig sein, wenn ihr Beitrag erst im nächsten Schritt positiv
wird und sie als Pflichtressource gebunden ist.

##### Kontrollfall 132

**Überblendung zweier lokaler Zonen**

Im linearen Testprofil deckt der Mischbereich Velocity 60 bis einschließlich 80 ab.
An den Positionen 60, 65, 70 und 80 beträgt das Gewicht der oberen Zone jeweils 0, 0,25, 0,5 und eins.
Die untere Zone trägt das jeweilige Komplement. Bei zwei Quellwerten 0,2 und 0,6 ergibt Position 65 den Wert
0,3 vor dem Stimmenfilter. Eine Note genau am gebundenen oberen Tastenwert gehört noch zur Zone.
Eine fehlende Pflichtressource der tatsächlich beteiligten Zone stoppt den Trigger vor Stimmenreservierung.
Die Gegenprobe vertauscht außerhalb der Blendregion die Dokumentreihenfolge bei unveränderten Zonenkennungen.

#### LH-FA-133.a — Unison, Supersaw, Portamento und Glide · Soll

Ein Trigger bildet eine Gruppe mit gemeinsamem Beginn und individuellen Phasen und Stereogewichten.

##### Verstimmung in Cent

```math
f_{\mathrm{Stimme}}=f\,2^{\Delta_{\mathrm{Cent}}/1200}
```

$f$ bezeichnet die Ausgangsfrequenz in Hz. Bei einer Stimme entfällt die Spreizung. Glide
interpoliert logarithmisch von der aktuellen zur neuen Frequenz bis zum Zielframe. Bei Glidedauer null gilt die
neue Frequenz unmittelbar ab dem Ereignisframe. Die Verwaltung rechnet
alle Unterstimmen auf das gemeinsame Stimmenlimit an.

##### Verteilung der Unterstimmen

Bei M > 1 und halber Breite c in Cent erhält die nullbasierte Stimme j den Offset c · (2j / (M − 1) − 1). Für
M = 3 ergeben sich −c, 0 und +c. Jede Stimme verwendet denselben interpolierten Grundwert des Glides vor der
Verstimmung. Das Prüfprofil teilt die kohärente Summe durch M. Für eine Einzelstimme entfällt der Offset.

##### Kontrollfall 133

**Stimmenbudget und Interpolation der Frequenz**

Bei einem nominellen Wert von 440 Hz und symmetrischer Spreizung um zehn Cent liegen die beiden Randfrequenzen
bei rund 437,46579 und 442,54889 Hz. Ihr geometrisches Mittel bleibt 440 Hz.
Ein logarithmischer Übergang zwischen 220 und 880 Hz über 4800 Frames erreicht nach 2400 Frames 440 Hz.
Eine Unterstimme allein erhält die Ausgangsfrequenz ohne Spreizung.
Bei einem gebundenen Limit von 16 Unterstimmen benötigen vier gleichzeitige Vierergruppen alle Plätze.
Ein Patch mit 17 Unterstimmen je Trigger überschreitet das gesamte Limit. Die Planung lehnt ihn mit SPEC-011 ab.
Ein fünfter Trigger mit vier Unterstimmen passt in das Limit und ersetzt nach LH-FA-68.a die älteste Gruppe
vollständig. Eine teilweise aktivierte Gruppe entsteht in keinem Fall.

#### LH-FA-134.a — Microtuning und MPE · Soll

Das lokale Textprofil enthält eine Referenzzeile mit Notennummer und Hz sowie eindeutige Paare aus
Notennummer und Cent-Abweichung. Leerzeilen und mit # beginnende Kommentarzeilen werden übergangen. Im
MPE-Profil bindet ein Mitgliedskanal Bend, Pressure und Timbre an die aktive Note. Beim Kanalwechsel endet
die frühere Bindung. Überschneidende Zonen und ungültige Referenzfrequenzen verhindern die Aktivierung.

##### Stimmungsbezug

Für tabellierte Centpositionen $c_i$ relativ zum gemeinsamen Ursprung und Ausdruck $b$ in Cent gilt

```math
f_i=f_r2^{(c_i-c_r+b)/1200}.
```

Bei gespeicherten Abweichungen zur Gleichstufigkeit addiert der Leser vorab 100 Cent je Notenschritt zur
Abweichung.

##### Kanalbezogener Ausdruck

Eine Änderung um 25 Cent am Mitgliedskanal und −10 Cent am Master ergibt im additiven Profil +15 Cent für die
betroffene Stimme. Bei den übrigen Mitgliedern ohne eigenen Bend bleiben −10 Cent. Note-off entfernt die
Bindung der Ereigniskennung. Der Prüfer wertet jede Sollzeit auf der vorab festgelegten Ausdrucksspur aus.

##### Kontrollfall 134

**Bezugston und Ausdruck am Mitgliedskanal**

Das Referenzprofil bindet Note 69 an 440 Hz und die Abweichung der Nummer 70 an +25 Cent.
Der Sollwert von 70 liegt damit 125 Cent oberhalb von 440 Hz und beträgt rund 472,94427 Hz.
Eine gleichzeitige Änderung auf einem anderen Mitgliedskanal verbleibt bei dessen gebundener Stimme.
Die Standardprobe ohne Abweichung ergibt für die Nummer 70 rund 466,163762 Hz.
Zwei überlappende Pflichtzonen oder eine Tonreferenz null scheitern vor der ersten Bindung.
Eine zweite widersprechende Zeile für denselben Schlüssel darf den ersten Wert nicht still überschreiben.

#### LH-FA-135.a — Arpeggiator · Kann

Eine geordnete Liste gehaltener Noten speist Aufwärts-, Abwärts-, Pendel- und Seed-Zufallsfolgen. Im
Pendelprofil zählen die beiden Umkehrpunkte einmal. Die Tempokarte bestimmt die absolute Startposition jedes
Schritts. Die Gatezeit bestimmt das zugehörige Ende. Reset beendet laufende Gates und setzt Zähler und
Zufallszustand zurück. Bei leerer Liste entstehen keine neuen Trigger.

##### Pendelindex

Für $N$ gehaltene Einträge mit $N>1$ und Schritt $k$ ab null gilt

```math
P=2(N-1),\quad j=k\bmod P,\quad i=\min(j,P-j).
```

Eine einzelne Belegung nutzt immer Index null. Eine leere Belegung erzeugt kein neues Gate.

##### Oktavenbereich

Der Bereich umfasst eine bis vier Oktaven. Für O Oktaven und N gehaltene Noten entsteht die Liste aus N · O
Einträgen. Eintrag i trägt die Note i mod N plus zwölf Halbtöne mal abgerundet(i / N). Die gewählte Folge läuft über
diese erweiterte Liste. Einträge über MIDI-Note 127 entfallen mit Meldung. Bei den Noten 60 und 64 und zwei Oktaven
lautet die Aufwärtsfolge 60, 64, 72, 76. Die Pendelfolge lautet 60, 64, 72, 76, 72, 64 und beginnt dann erneut.

##### Export der erzeugten Ereignisse

Der Arpeggiator schreibt seine Trigger und Gates auf Wunsch als eigene Ereignisspur. Als Formate dienen SMF nach
LH-FA-13.a und die Austauschformate nach SPEC-027. Der Export trägt je Ereignis Note, Beginn, Ende, Velocity und die
Kennung der auslösenden gehaltenen Note. Die Eingangsereignisse bleiben in ihrer eigenen Spur unverändert.
Die Rücklesung prüft Anzahl, Reihenfolge und Zeitgrenzen gegen den internen Ereignisplan.

##### Gate über Tempowechsel

Für Schrittlänge z in Ticks und Gateanteil g bestimmt der Plan den zweiten Zeitpunkt aus Starttick plus g ·
z. Beide absoluten Positionen durchlaufen getrennt die Integration aus LH-FA-69.a. Bei 240 Ticks und g = ¾
liegen 180 Ticks zwischen Beginn und Ende. Der Pedalzustand der nachgelagerten Stimme ändert den
protokollierten Gatezeitpunkt nicht.

##### Kontrollfall 135

**Endpunktzählung und Freigabe des letzten Triggers**

Die Steuerprobe verwendet drei abstrakte Kennungen A, B und C in aufsteigender Belegung.
Der Pendelmodus besucht innerhalb von acht Schritten A, B, C, B, A, B, C, B.
An den Umkehrpositionen entstehen jeweils einzelne Trigger. Bei einem Element bleibt die Folge konstant.
Bei einem halben Viertel als Schritt, 120 BPM und 48 kHz beträgt der Abstand 12 000 Frames.
Ein Gate von einem Viertel der Schrittdauer endet jeweils 3000 Frames nach dem Trigger.
Bei leerer Liste bleiben ausstehende notwendige Freigaben erhalten. Ein Reset stellt die erklärte Startfolge
wieder her. Eine unzulässige Taktteilung stoppt die Planung.

### Bewertung und Optimierung

#### LH-FA-136.a — Spektrale und mehrskalige Rekonstruktionsmetriken · Muss

Das Referenzprofil nutzt periodische Hann-Fenster der Längen 512, 1024 und 2048 mit Hop $N/4$ und gleicher
Randregel wie im Fourier-Profil aus Abschnitt 1. Je Raster vergleicht es Beträge über die mittlere absolute
Differenz und Logpegel über die RMS-Differenz der folgenden Werte nach Fensternormierung.

```math
L[k]=20\log_{10}\left(\max\left(|X[k]|,10^{-8}\right)\right).
```
Der mehrskalige Verlust mittelt die drei Betragsdistanzen gleichgewichtet.

**Mel-Referenzprofil.** Für gleiche Rate $f_s$, Kanalzahl und Länge verwendet die Auswertung das
1024er Raster mit Hop 256 aus diesem Abschnitt. Ungleiche Raster erfordern vorab eine dokumentierte
Angleichung. Ein leerer Vergleich liefert den Status „keine Frames“. Für jeden Kanal und Frame gilt:

**1. Leistung.** Bilde für $0\le k\le512$ die Leistung aus der unskalierten Vorwärts-DFT.

```math
P[k]=\left(\frac{|X[k]|}{512}\right)^2
```

Die Fenstersumme beträgt 512. Innere Bins erhalten keinen zusätzlichen Faktor zwei.

**2. Mel-Stützstellen.** Berechne die 42 Stützstellen aus der Mel-Abbildung gemäß LH-FA-99.a für $0\le i\le41$.

```math
f_i=700\left(10^{\frac{i\,m(f_s/2)}{41\cdot2595}}-1\right)
```

Die beiden Randpunkte sind exakt 0 und $f_s/2$.

**3. Bandgewichte.**
Für Band $i=1$ bis $40$ steigt das Gewicht linear in Hz von 0 bei $f_{i-1}$ auf 1 bei $f_i$ und fällt
linear auf 0 bei $f_{i+1}$. Außerhalb gilt 0. Werte die Flanken direkt bei $k f_s/1024$ aus.
Die Spitze hat Höhe eins. Es erfolgt weder Flächen- noch Summennormierung.

**4. Mittlere Abweichung.**
Summiere Gewicht mal $P[k]$ je Band. Bilde den Betrag der Differenz beider Bandsummen vor der Mittelung.
Dividiere die Gesamtsumme durch 40 mal Framezahl mal Kanalzahl. Der Log-Floor gilt nur für Logpegel.

**Kontrollwerte.** Identische Signale einschließlich Stille ergeben 0. Bei einem Frame und Kanal
gegen Stille ergibt eine isolierte Leistung 1 zwischen zwei inneren Bandspitzen $1/40=0{,}025$,
da sich die beiden Gewichte zu eins ergänzen. Ein isolierter DC-Bin liefert 0.

##### Kontrolle des Logterms

Für normierte Beträge eins und 0,1 liegt die Logdifferenz bei 20 dB. Bei einer einzigen solchen Abweichung in
M Zellen und sonst identischen Werten beträgt die RMS-Differenz 20 / √M. Der Prüfer zählt die gültigen Zellen
je Auflösung separat und aggregiert erst nach der Division. Die Mel-Kontrolle verwendet die linearen
Leistungswerte.

Je STFT-Raster summiert der Prüfer zunächst die absoluten linearen Betragsdifferenzen und die quadrierten
Logdifferenzen getrennt. Nur für den zweiten Mittelwert zieht er die Wurzel. Bei zwei gültigen Zellen mit
Beträgen (1, 0,1) und (1, 1) betragen die lineare Distanz 0,45 und die Logdistanz √200 dB. Das Rastergewicht
im linearen Gesamtverlust beträgt genau ein Drittel.

##### Kontrollfall 136

**Unabhängige Kontrolle am Gleichanteil**

Das Prüfprofil vergleicht zwei sonst leere Spektren direkt am Distanzport des 1024er Rasters.
Ein Beitrag mit Betrag 512 in Bin null ergibt normierten Betrag eins. Die zweite Seite besitzt nur Nullen.
Die mittlere absolute Amplitudendifferenz ist 1/513. Bei den übrigen beiden Rastern identisch null beträgt
die resultierende dreiskalige Betragsdistanz 1/1539. Der DC-Wert besitzt im Dreiecksprofil Melgewicht null.
Der Prüfer kontrolliert im selben Fall die getrennten Ergebnisfelder.
Bei unterschiedlich gebundenem Abschnittsanfang meldet SPEC-046 einen Ausrichtungsfehler vor der Normierung.
Eine technische PCM-Gegenrechnung für alle drei tatsächlichen Fensterlagen enthält LH-FA-141.a.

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

##### Blockleistung und Gates

Für K-gewichtete Kanäle $y_i$, Profilgewichte $G_i$ und Fensterlänge $N$ gilt bei positiver Leistung

```math
P_j=\sum_i G_i\sum_{n\in j}y_i[n]^2/N,\quad L(P)=-0{,}691+10\log_{10}P.
```

Für integrierte Lautheit passieren 400-ms-Blöcke im 100-ms-Raster zuerst die Schwelle von −70 LUFS. Der
zweite Durchgang verlangt zusätzlich mehr als die Lautheit der ersten mittleren Leistung minus 10 LU. Das
Ergebnis ist die Lautheit der verbleibenden mittleren Leistung. True Peak verwendet das Maximum der
Absolutwerte aller interpolierten Kanäle und den Faktor 20 vor dem dekadischen Logarithmus.

##### Lineare Gegenprobe der Gates

Der relative Grenzwert in Leistungseinheiten ist ein Zehntel der mittleren Leistung der absolut zugelassenen
Blöcke. Für 1 und 0,01 ergibt sich 0,0505. Nur der erste Block passiert das zweite Gate, seine Lautheit
beträgt −0,691 LUFS. Für den Spitzenwert 1,25 im Interpolator folgt 20 · log₁₀(1,25) ≈ 1,9382 dBTP. Die
Zeitfenster laufen unabhängig vom Geräteblock.

Das Labor führt den 400-ms- und 3-s-Pfad auf den kalibrierten Kanalenergien ohne integriertes Gate. Im
True-Peak-Pfad faltet es je Oversamplingphase mit den zugehörigen Koeffizienten aus dem gebundenen
unabhängigen Messprofil und vergleicht alle Phasen einschließlich des Nutzendes. Eine valide Nullfolge
erhält ihren Stillegrund vor dem Logarithmus.

Das Labor vergleicht zwei gültige integrierte Werte durch Subtraktion im logarithmischen Maß. −19 LUFS
gegenüber −23 LUFS entsprechen +4 LU. Bei einer fehlenden Messung ist auch die Differenz unbestimmt. Das
Labor prüft diese Entscheidung zusätzlich an einem leeren und an einem vollständig stillen Messintervall.

Die Kontrollauswertung bildet den relativen Pegel aus der mittleren Blockleistung erst nach Anwendung des
absoluten Gates. Von fünf gleichen gültigen Kanälen mit deklarierten Gewichten geht jeder gewichtete Term
genau einmal in die Summe ein. Die technische Probe eines Kanals mit Gewicht null verändert die Lautheit um
null. Der True-Peak-Pfad prüft die freigegebenen Ausgabekanäle separat.

##### Kontrollfall 137

**Fensterbelegung vor dem absoluten Gate**

Im Referenzprofil mit 48 kHz umfasst die momentane Messung 19 200 und das kurze Zeitfenster 144 000 Frames.
Bei 100 ms Fortschritt passen in genau eine Sekunde sieben vollständige 400-ms-Fenster mit Startzeiten
von null bis einschließlich 600 ms. Der Kurzzeitwert bleibt bis zum ersten vollständigen Dreisekundenintervall
eigenständig markiert. Kein vollständiger gegateter Block mit positiver wirksamer Energie führt zum
fehlenden integrierten Wert mit Grund.
Die Gegenprobe mit einem dokumentierten gültigen Sollpaar −23 und −20 LUFS ergibt einen Abstand von 3 LU.
Der Prüfer bindet die Kanalgewichte und den True-Peak-Vergleich separat gemäß LH-QA-70.

#### LH-FA-138.a — Gehörorientierte Filterbänke und Maskierungsmodelle · Soll

Das Modell integriert die Bandenergien über das deklarierte Bark- oder ERB-Raster und verteilt die
Maskierungsbeiträge mit profilierten frequenzabhängigen Flanken und zeitlichem Abklingen. Die Ausgabe
enthält Mitten, Schwellen, Beobachtungsintervall und Kalibrierstatus. Ohne Schalldruckbezug sind nur
relative Modellwerte zulässig. Außerhalb des Modellbereichs entfällt die Bewertung.

##### Maskierungsbilanz

Für absolute Schwellenleistung $A_i$, Bandenergien $P_j$ und nichtnegative Streugewichte $S_{ij}$ gilt im
additiven Prüfprofil

```math
T_i=A_i+\sum_j S_{ij}P_j,\qquad M_i=10\log_{10}(P_i/T_i).
```

Positive Differenz bedeutet Überschreitung der Schwelle. Ein stummes Band bleibt unter jeder positiven
Schwelle.

##### Zeitlicher Maskierungsrest

Im maximal haltenden Kontrollprofil ist der gebundene Schwellenwert je Schritt das Maximum aus aktueller
Schwelle und letztem Wert mal 10 hoch (−Abfall in dB/s · Schrittzeit / 10). Für 20 dB/s und 50 ms verbleibt
der Faktor 0,794328. Nach einem Reset startet die Rechnung bei der aktuellen Schwelle. Alle Beiträge stehen
vor der Addition in derselben Leistungseinheit.

Das ERB-Kleinprofil bildet für positive Frequenzen in Hz die Achse 21,4 · log₁₀(1 + 0,00437 · f). Die
inverse Abbildung ist (10 hoch (Position / 21,4) − 1) / 0,00437. Das Bark-Kleinprofil verwendet 13 ·
atan(0,00076 · f) + 3,5 · atan((f / 7500)²). Die monotone Umkehr halbiert das Intervall zwischen null und
Nyquist bis zur vorgegebenen Frequenzauflösung. Beide Achsen nutzen die Dreiecksbildung aus LH-FA-99.a in
der jeweils gebundenen Einheit.

##### Kontrollfall 138

**Summierung zweier Maskierungsbeiträge**

Der unabhängige Messfall arbeitet bereits am Ausgang der gebundenen Flankenberechnung in derselben Bandposition.
Zwei gleich starke, energetisch addierte Beiträge mit jeweils 0,001 FS² ergeben insgesamt 0,002 FS².
Die Erhöhung gegenüber einer einzelnen Komponente beträgt rund 3,0103 dB.
Die Referenz prüft zusätzlich die erste gültige und die erste nicht mehr abgedeckte Bandmitte.
Bei fehlender absoluter Kalibrierung bleibt das Ergebnis eine relative Modellprognose.
Ein negativer Frequenzanker oder eine nicht endliche Kalibrierung scheitert vor der Berechnung des Modells.

#### LH-FA-139.a — Transienten- und räumliche Fehlerbewertung · Muss

Der Vergleich verbindet Einsätze auf derselben Zeitachse und misst die Differenz von Start, Attackdauer und
Pegelverlauf. Für Stereo werden Side/Mid-RMS, Korrelation und Kanalversatz je gültigem Fenster einzeln
verglichen. Mono und stumme Bereiche tragen einen Anwendbarkeitsstatus. Bei geänderter Dauer benötigt der
Vergleich die deklarierte Zeitabbildung vor dem Matching.

##### Ereignisvergleich

Für eindeutig gepaarte Einsätze $a,b$ und zugehörige Maxima $p,q$ in Frames bildet der Prüfer

```math
\Delta t=(b-a)/f_s,\quad \Delta T=((q-b)-(p-a))/f_s.
```

Als Paarkandidaten gelten Einsätze mit höchstens 50 ms Abstand nach der deklarierten Zeitabbildung. Die
eindeutige Zuordnung folgt SPEC-025. Der Ortsvergleich subtrahiert die relativen Kanallags gemäß
LH-FA-114.a. Fehlende Partner zählen separat.

##### Fehler der räumlichen Differenz

Der Zeitversatzfehler in Sekunden ergibt sich aus der Differenz beider Paarlags geteilt durch die Rate. Zwei
Frames statt drei bedeuten bei 48 kHz eine Abweichung von −20,8333 µs. Bei gleichem Versatz beider Kanäle
verschwindet dieser räumliche Fehler. Die absolute Onsetabweichung bleibt separat erhalten. Die Statistik
führt unpaarbare Starts als Ausfälle.

##### Kontrollfall 139

**Getrennte Abweichung von Mess- und Störwert**

Eine künstliche Verzögerung von 96 Frames bei 48 kHz bedeutet einen tatsächlichen Versatz von 2 ms.
Der Schätzer meldet 98 Frames. Sein Messfehler beträgt zwei Frames bzw. rund 0,041667 ms.
Die Kontrolle vergleicht die Messabweichung mit der Ein-Millisekunden-Grenze.
Eine bekannte Änderung der Korrelation von 0,8 auf 0,6 und eine gemeldete Änderung von 0,19 im Betrag besitzen
einen Messfehler 0,01. Bei Mono entfällt diese räumliche Teilmessung gemäß SPEC-049.
Die verbleibende Zeitmessung benötigt weiterhin ihre eigene gültige Basis.

#### LH-FA-140.a — Signalqualitätsmetriken SNR, SDR und SI-SDR · Muss

Die Auswertung vergleicht die Referenz $s$ mit der Schätzung $y$ auf derselben Zeitachse.

##### SDR und SNR in dB

```math
\mathrm{SDR}=10\log_{10}\left(\frac{\lVert s\rVert^2}{\lVert y-s\rVert^2}\right),
\qquad
\mathrm{SNR}=10\log_{10}\left(\frac{\lVert s\rVert^2}{\lVert v\rVert^2}\right)
```

Die quadrierte Norm ist die Summe der Samplequadrate. Für SNR liefert die explizite Störspur $v$ den Nenner.

##### Skalierungsinvariante Rekonstruktion (SI-SDR)

```math
p = s\,\frac{\langle y,s\rangle}{\langle s,s\rangle}
```

```math
\mathrm{SI\text{-}SDR} = 10\log_{10}\left(\frac{\lVert p\rVert^2}{\lVert y-p\rVert^2}\right)
```

Die Projektion $p$ ist der Anteil der Schätzung entlang der Referenz. Die Differenz $y-p$ bildet das Residuum.

Der Gesamtwert verwendet verkettete Kanalvektoren, Einzelkanäle werden
separat ausgewiesen. Nullreferenz, perfekte Rekonstruktion und verschwindende Projektion erhalten eigene
Zustände. JSON enthält dabei einen fehlenden Zahlenwert.

Die Auswertung prüft zuerst die Referenzenergie und danach die Ausgabeenergie. Bei Nullreferenz
ist das Paar ausgeschlossen, bei stummer Ausgabe und aktiver Referenz fehlgeschlagen.
Für die übrigen Paare gilt der obere Grenzwert, wenn die Residualenergie höchstens 10⁻¹² der Ausgabeenergie
beträgt. Der untere Grenzwert gilt, wenn die Projektionsenergie höchstens 10⁻¹² der Ausgabeenergie beträgt.
Sonst gilt die SI-SDR-Gleichung. Die Rechnung verwendet doppelte Genauigkeit.

Für SDR und SNR gelten dieselben Schranken bezogen auf die Referenzenergie. Bei stummer Ausgabe und aktiver
Referenz gleicht die Fehlerenergie der Referenzenergie. Die SDR beträgt dann gültig 0 dB, die SI-SDR gilt als
fehlgeschlagen. Eine vorhandene stumme Störspur liefert für die SNR den oberen Grenzwert. Ohne gelieferte
Störspur ist die SNR nicht anwendbar.
Die Zuordnung aus LH-FA-14.a verwendet diese Zustände direkt. Für s = (1, −1) gilt bei y = 2s
perfekte skalierungsinvariante Rekonstruktion und bei y = (1, 1) verschwindende Projektion.

##### Unabhängige Orthogonalprobe

Für Referenz (1, 0) und Schätzung (2, 1) beträgt die Projektion (2, 0) und der orthogonale Rest (0, 1). Die
SI-SDR beträgt 10 · log₁₀(4) ≈ 6,0206 dB. Die SDR bei festem Pegelbezug liefert 10 · log₁₀(1 / 2) ≈ −3,0103
dB. Das Prüfprofil dieser Probe enthält keinen Mittelwertabzug. Die beiden Ergebnisse müssen getrennt
erscheinen.

Die Stilleprobe bewertet die einzelnen Nenner und die Referenzenergie vor der Umrechnung in dB. Im Beispiel
mit unveränderter sauberer Spur und einer exakt halbierten Schätzung ergibt der feste Bezug das Verhältnis
vier. Die Projektion im skaleninvarianten Pfad hebt den gesamten reinen Skalierungsunterschied auf.

##### Kontrollfall 140

**Pegelfehler bei gleichem Richtungsvektor**

Bei $s=(1,-1)$ und $y=(0{,}5,-0{,}5)$ beträgt die Restenergie 0,5 und die Bezugsenergie zwei.
Das gewöhnliche SDR beträgt daher $10\log_{10}(4)$, also rund 6,0206 dB.
Die Projektion des SI-SDR stimmt mit der Schätzung überein. Das skalierungsinvariante Urteil ist perfekt.
Bei $y=(1,1)$ bleibt die Projektion null und der zugehörige Status kennzeichnet den unteren Grenzfall.
Ein stummer Sollvektor erhält den Ausschlussgrund vor der Projektion. Ein um einen Frame verschobener
Vektor mit anderer gültiger Originalposition scheitert vor Energievergleich gemäß LH-FA-35.a.

#### LH-FA-141.a — Wahrnehmungsorientierte kombinierte Optimierung · Muss

Der Auftrag wählt genau einen der drei Modi. Die Wahl bleibt für einen Vergleichslauf fest.
Ein kleinerer gültiger Wert ist in allen drei Modi besser. Jede Ausgabe nennt Modus und Profilversion.

| Modus         | Aktives Ziel               | Verwendung                                                               |
| ------------- | -------------------------- | ------------------------------------------------------------------------ |
| `error`       | E nach LH-FA-47.a          | Reine Rekonstruktion gemäß LH-FA-37.a                                    |
| `regularized` | J nach LH-FA-47.a          | Klassische Hypothesenbewertung mit den bisherigen Standardgewichten      |
| `combined`    | J_mix aus diesem Abschnitt | Vergleich mit expliziter spektraler und wahrnehmungsbezogener Gewichtung |

Die kombinierte Suche übernimmt aus dem klassischen Verfahren die **ungewichteten** Größen E, R, P und C.
Sie bildet den Zeitfehler aus E und ergänzt den Spektralvergleich und eine gewählte Wahrnehmungsmetrik.
Der Renderer liefert je Kandidat genau eine Rekonstruktion für alle aktiven Audiodistanzen.
Ein kleinerer Wahrnehmungsterm bezeichnet eine geringere Abweichung im gewählten Modell. Aussagen über
subjektive Hörpräferenzen erfordern einen eigenen Nachweis.

##### Kombinierte Zielfunktion

```math
D_{\mathrm{Zeit}} = E,\qquad D_{\mathrm{Spektrum}} = S,\qquad D_{\mathrm{Wahrnehmung}} = W
```

```math
D_{\mathrm{Plausibilität}} = R+P,\qquad D_{\mathrm{Komplexität}} = C
```

```math
b_i = w_i \, \frac{D_i}{s_i},\qquad J_{\mathrm{mix}} = \sum_{i\, :\, w_i>0} b_i
```

$D_i$ ist der Rohwert, $s_i$ seine Bezugsskala in derselben Einheit, $w_i$ das dimensionslose Gewicht
und $b_i$ der dimensionslose Beitrag. Die Auswertung dividiert vor der Gewichtung und summiert in der
Reihenfolge der nachstehenden Tabelle. Die Summe der Gewichte darf von eins abweichen. Eine nachträgliche
Division durch die Gewichtssumme entfällt. Der Wert kann größer als eins sein.

**Festes Vergleichsprofil `combined-mel-v1`.** Diese Profilversion bindet folgende Ausgangswerte.
Ohne explizite Wahl gilt im Hypothesenmodus das klassische J und bei reiner Fehleroptimierung E.
Bei expliziter Auswahl
von `combined` ohne weiteren Profilnamen bindet die Planung die vollständige folgende Tabelle.

| Schlüssel      | Rohwert                                         | Einheit           | Skala | Gewicht |
| -------------- | ----------------------------------------------- | ----------------- | ----: | ------: |
| `time`         | E nach LH-QA-15 bei positiver Referenzenergie   | Energieverhältnis |  0,01 |     0,5 |
| `spectrum`     | S als Mittel der drei Betragsdistanzen          | FS                |   0,1 |     0,2 |
| `perception`   | W als Mel-Leistungsdistanz nach LH-FA-136.a     | FS²               | 0,025 |     0,2 |
| `plausibility` | Summe der getrennt ausgewiesenen Mittel R und P | dimensionslos     |     1 |    0,01 |
| `complexity`   | C aus den drei Rohzählern gemäß LH-FA-52.a      | dimensionslos     |     1 |   0,001 |

Das Referenzprofil verwendet bei exakt stummem Original für den Zeitanteil den absoluten RMS-Fehler
und als dazugehörige zweite Skala $10^{-6}$ FS. Die Auswahl des Zeitmaßes hängt ausschließlich von der
unveränderten Eingabe ab. Beide Skalen sind vorab gebunden. Bei einem stummen Referenzkanal in einem sonst
aktiven Auftrag gilt der gemeinsame Energiequotient aus LH-FA-47.a über alle Kanäle.

Der Wahrnehmungsanteil des Alternativprofils `combined-lu-v1` verwendet die absolute Differenz der integrierten
Lautheit nach LH-FA-137.a in LU mit der Skala 1 LU und dem Gewicht 0,2. Die übrigen vier Zeilen bleiben gleich.
Beide Messungen führen ihre Gates gemäß demselben Normprofil auf dem jeweils gemessenen Signal aus.
Ein Wert von −20 LUFS gegenüber −23 LUFS liefert 3 LU und damit einen Beitrag von 0,6.
Eine fehlende integrierte Lautheit sperrt die betreffende Bewertung. Ein Wechsel zu Mel eröffnet eine eigene
Vergleichsgruppe mit neu bewerteter Anfangsrevision.

**Profilentscheidung.** Die beiden Kennungen sind versionierte Referenzvorgaben für die technische Umsetzung.
Abweichende Gewichte, Skalen, Strafterme oder Fenster erzeugen ein eigenes effektives Profil. Der Bericht
enthält dessen aufgelöste Werte. Die Profilkennung allein genügt zum Vergleich nur bei identischem Inhalt.
Der optionale Maskierungspfad erfordert bei Lieferung eine eigene ausgewiesene Variante mit definierter
Messgröße, Skala und gültigem Bandbereich. Im kombinierten Profil bleibt Mel oder Lautheit als Basis gebunden.

##### Spektralterm auf drei Zeitrastern

Original $x$ und gerenderte Schätzung $h$ besitzen dieselben Framegrenzen, Abtastraten und Kanalpositionen.
Ein profilgebundener Laufzeitausgleich erfolgt einmal vor der Messung. Die Optimierung bindet denselben
Ausschnitt vor der ersten Kandidatenbewertung und behält ihn bei. Eine nachträgliche Verschiebung oder
Pegelanpassung je Kandidat würde den Vergleichsvertrag verletzen.

Für die Fensterlänge $N$ aus 512, 1024 und 2048 gelten der periodische Hann und Hop $N/4$ gemäß LH-FA-136.a.
Die Vorwärts-DFT verwendet Länge $N$. Das Fensterzentrum liegt an Position $tN/4$ für ganzzahlige $t$ ab null
bis einschließlich der aufgerundeten Hop-Grenze der gültigen Länge. Die Erweiterung außerhalb des Ausschnitts
besteht aus Nullen. Jedes Raster zählt seine eigene Zahl $T_N$ von Fenstern. $K$ bezeichnet die Kanalzahl.
Für nichtleere zusammenhängende Eingabe gilt mit den unskalierten Fenstertransformierten $X$ und $H$

```math
A_N(X,c,t,k) = \frac{|X_{N,c,t}[k]|}{N/2}
```

```math
S_N = \frac{\displaystyle\sum_{c=0}^{K-1}\sum_{t=0}^{T_N-1}\sum_{k=0}^{N/2}
\left| A_N(X,c,t,k)-A_N(H,c,t,k)\right|}
{K\,T_N\,(N/2+1)}
```

```math
S = \frac{S_{512}+S_{1024}+S_{2048}}{3}.
```

Der Vergleich verwendet die Fenstersumme und zählt jede einseitige Stützstelle einmal einschließlich DC
und Nyquist. Die drei Raster erhalten gleiches Gewicht trotz unterschiedlicher Fenster- und Binzahlen.
Die Mel-Berechnung übernimmt die komplexen 1024er Koeffizienten vor der Betragsdifferenz.
Sie summiert Leistungen je Band für jedes Signal getrennt. Der Logpegel aus LH-FA-136.a bleibt eine eigene
Berichtsgröße. Er trägt im Referenzprofil keinen zweiten Spektralterm bei.

**Probe mit isoliertem Rasterwert.** Ein einzelner Kanal und ein einzelnes 1024er Fenster enthalten
auf der Referenzseite in Bin 64 den Betrag 512 und sonst null. Die Schätzung ist überall null.
Der normierte Unterschied beträgt eins in einem von 513 Bins. Damit ist die Rasterdistanz $1/513$.
Der Mel-Beitrag derselben Probe vor Gewichtung beträgt bei vollständiger Abdeckung durch die beiden
inneren Dreiecke $1/40$. Die Probe setzt die Koeffizienten direkt am Messeingang ein.
Ein unabhängiger PCM-Vergleich prüft zusätzlich Fensterung und Randlage.

##### Quellenstrafen und Einheitenumrechnung

Das quadratische Teilprofil aus LH-FA-47.a bildet für jede vorab gebundene weiche Vorgabe eine dimensionslose
Abweichung. Für jeden Zielparameter legt die Planung physikalische Einheit, Vergleichsraum, Präferenz
und positive Bezugsspanne vor der Bewertung fest. Das Prüfprofil ordnet jede Vorgabe nach stabiler Kennung
entweder der Quelle oder einem sonstigen Modellparameter zu. Die beiden Kennungsmengen sind disjunkt.

```math
q_j = \left(\frac{u_j-u_{j,\mathrm{Soll}}}{\sigma_j}\right)^2
```

```math
R = \frac{1}{|Q_R|}\sum_{j\in Q_R} q_j, \qquad
P = \frac{1}{|Q_P|}\sum_{j\in Q_P} q_j
```

Eine leere Menge ergibt für das jeweilige Mittel null. Bei nicht leerer Menge ist eine fehlende
Pflichtbeobachtung ein ungültiger Teilwert. Die Prüfung fixiert vor dem Lauf die Behandlung optionaler
Quellkomponenten. So kann das Entfernen eines Parameters keinen unbegründeten Wechsel der Bezugsmenge bewirken.

| Profilgröße                        | Eingabe und Präferenz                   | Rechnung im Vergleichsraum                                     | Ergebnis |
| ---------------------------------- | --------------------------------------- | -------------------------------------------------------------- | -------: |
| Laufzeit                           | 0,012 s gegenüber 10 ms bei 4 ms Spanne | Differenz 2 ms geteilt durch 4 ms, quadriert                   |     0,25 |
| Linearer Gain als Amplitudenfaktor | 0,5 gegenüber 1, Spanne 0,5             | Differenz −0,5 geteilt durch 0,5, quadriert                    |        1 |
| Anteil                             | 30 % gegenüber 0,25 bei 0,1 Spanne      | Differenz 0,05 geteilt durch 0,1, quadriert                    |     0,25 |
| Freie Phase                        | 179° gegenüber −179° bei 4° Spanne      | Kürzester Kreisbogen im Betrag 2°, geteilt durch 4°, quadriert |     0,25 |

Eine Zeitangabe in Frames nutzt die gebundene Rate. Ein Amplitudenpegel in dB wird im linearen Gainprofil
über $10^{L/20}$ umgerechnet. Das Leistungsverhältnis verwendet $10^{L/10}$. Die Planung unterscheidet
den logarithmischen Pegelabstand in LU von einem linearen Mischanteil. Eine unvereinbare Einheit scheitert
mit SPEC-011. Die Skala einer weichen Annahme gehört zur Berechnung von $q_j$, die Skala des Gesamterms
zur Berechnung von $b_i$. Beide erscheinen mit ihrer jeweiligen Einheit im Protokoll.

**Einmalige Gewichtung.** Der kombinierte Vergleich übernimmt die drei Zähler aus LH-FA-52.a sowie die
beiden ungewichteten Strafmittel. Das klassische J dient ausschließlich der parallelen Berichterstattung.
Die bisherigen Lambda-Faktoren aus LH-FA-47.a dürfen beim Aufbau der fünf Beiträge kein zweites Mal wirken.
Bei unveränderten Rohwerten und Skalen ändert allein ein Wechsel des klassischen Komplexitätsgewichts
ausschließlich das klassische J. Jede harte Bedingung bleibt unabhängig vom Modus verbindlich.

##### Profilbindung und fehlende Werte

Die technische Prüfung nach SPEC-047 erfolgt vor Reservierung des ersten Renderbudgets.
Die Konfiguration enthält je Term einen expliziten Status über sein Gewicht. Ein benutzerdefiniertes Profil
muss sämtliche fünf Gewichte ausweisen. Ein fehlender Schlüssel ist von einem expliziten Nullgewicht zu
unterscheiden. Jede angegebene Skala muss positiv und endlich sein. Für inaktive Terme darf sie fehlen.
Bei aktivem Zeitanteil gehören beide Zeitmaßstäbe zum Profil. Eine fehlende oder unbekannte Metrik für einen
aktiven Term verhindert den Start.

| Situation                                                     | Fachliche Wirkung                                       | Wirkung auf die Suche                                     |
| ------------------------------------------------------------- | ------------------------------------------------------- | --------------------------------------------------------- |
| Gewicht null                                                  | Status inaktiv, Beitrag exakt null, Rohwert darf fehlen | Keine Anforderung an die einzelne Messung für diesen Term |
| Alle Gewichte null                                            | SPEC-011 mit betroffener Profilkennung                  | Vor Planung des Renderlaufs ablehnen                      |
| Negatives oder nicht endliches Gewicht, fehlende aktive Skala | SPEC-011 mit Feldpfad und Einheit                       | Ablehnen vor erster Bewertung                             |
| Fehlender Mel- oder LU-Anteil bei deaktivierter Wahrnehmung   | Status inaktiv                                          | Explizite Nullgewichtprobe bleibt zulässig                |
| Unmessbare Lautheit bei aktiver LU-Bewertung                  | Status unbestimmt mit Gate-Grund und fehlendem Score    | Versuch ohne Rang verwerfen                               |
| Leere Referenz oder Lücke im Pflichtintervall                 | Keine gemeinsame gültige Messstrecke                    | Vor Start SPEC-012 für diesen Auftrag                     |
| Kandidat verletzt eine harte Vorgabe                          | Kennung und geprüfte Grenze melden                      | Vor der Rangbildung verwerfen, auch bei Strafgewicht null |
| Nicht endlicher Teilwert oder Überlauf bei der Summe          | Technischer Bewertungsfehler mit Termkennung            | Kein Zustandswechsel, gestarteten Versuch zählen          |
| Andere Profilrevision oder geänderte Fallbasis                | Getrennte Vergleichskennung                             | Neuen Lauf mit neuem Startwert anlegen                    |

Eine aktive Wahrnehmungsmessung ist im gelieferten kombinierten Referenzprofil voreingestellt.
Ein ausdrücklich auf null gesetztes Wahrnehmungsgewicht deaktiviert die Messung dieses Terms.
Die Ergebnisdarstellung kennzeichnet den Lauf dann als Vergleich ohne Wahrnehmungsbeitrag.
Ein fehlender Wert bei positivem Gewicht führt zu keiner automatischen Umschichtung der Gewichte.

**Vergleichsschlüssel.** Die Auswertung bindet Eingabeprüfsumme, Abschnitt und Framegrenzen, Kanalreihenfolge,
Rate, Zeitabbildung, Metrikversionen, Fensterprofile, Normausgabe, Strafenprofil, gebundene Skalen und Gewichte,
Einheiten und Version des Referenzdatensatzes. Zwei Schlüssel stimmen nur bei Gleichheit aller dieser Angaben
überein. Das Modell und seine freien Parameter gehören zur Kandidatenkennung. Bei abweichendem Seed eines
stochastischen Prüfpfads erfordert der Vergleich das vorab gebundene gemeinsame Wiederholungsprofil.

**Startprüfung für Lautheit.** Die Planung misst die feste Referenz bei aktivem LU-Term genau einmal.
Ohne gültige integrierte Lautheit endet die fachliche Bewertung dieses Auftrags vor der ersten Kandidatenprobe
mit dem Grund „Referenzlautheit unbestimmt“. Bei messbarer Referenz und stummer Rekonstruktion scheitert
ausschließlich die jeweilige Kandidatenbewertung. Bei deaktiviertem Term entfällt diese Vorprüfung.
Ein bei beiden Messungen gültiger gleicher LUFS-Wert liefert exakt null LU Abstand.

**Zähler und Reihenfolge.** Pro Suchverlauf ist höchstens eine offene Probe zur Übernahme berechtigt.
Die Steuerung prüft die Elternkennung unmittelbar vor der Übernahme. Ein zwischenzeitlich ersetzter Elternstand
macht die Probe veraltet. Die Diagnose verweist auf beide Revisionen. Eine erneute Bewertung braucht einen
eigenen Budgetplatz. Unabhängige Hypothesen dürfen parallel laufen. Ihr Ergebnisbericht verwendet die
reservierten Versuchsnummern. Jeder Lauf summiert Rohdaten in Kanal-, Fenster- und Binreihenfolge,
R und P jeweils nach aufsteigender Vorgabenkennung. Die gewichtete Summe folgt der Reihenfolge des Profils.

##### Annahmegrenze für kombinierte Revisionen

Der Start bindet den ersten zulässigen, auswertbaren Stand an die Abschnittskennung.
Bei technisch ungültigem Start fehlt eine Ausgangsrevision. Der Auftrag meldet den Grund und endet ohne
gültiges Modell. In der Suche nach mehreren Hypothesen betrifft dies zunächst nur den jeweiligen Kandidaten.
Der gemeinsame Vergleich führt nur gültige Hypothesen mit identischem Vergleichsschlüssel.

Der Dienst prüft eine abgeschlossene Probe gegen den unmittelbar letzten akzeptierten Wert $J_{\mathrm{akt}}$
und den niedrigsten bisher akzeptierten Wert $J_{\mathrm{best}}$ desselben Verlaufs. Die folgenden Grenzen
gelten gleichzeitig für das kombinierte Profil. Die intern strengere Schranke verhindert eine Addition vieler
einzeln tolerierter Verschlechterungen.

```math
\varepsilon_{\mathrm{Annahme}} =10^{-8}
```

```math
J_{\mathrm{Probe}} \le J_{\mathrm{akt}}+\varepsilon_{\mathrm{Annahme}}
```

```math
J_{\mathrm{Probe}} \le J_{\mathrm{best}}+\varepsilon_{\mathrm{Annahme}}
```

Vor dieser Prüfung müssen der Vergleichsschlüssel, alle harten Grenzen und sämtliche aktiven Messwerte gültig
sein. Bei Annahme wechselt der Dienst den Zustand atomar gemäß SPEC-066. Das numerische Minimum ersetzt
den Beststand nur bei strikter Verbesserung. Bei exakt gleichem Wert bleibt die frühere beste Revision erhalten.
Die Sortiergruppe aus LH-FA-47.a entscheidet über die Darstellung mehrerer Hypothesen. Die Annahme verwendet
ausschließlich die obige absolute Schranke. Am regulären und am vorzeitigen Ende wird der Beststand ausgegeben.

Eine angenommene minimale Verschlechterung bleibt ein erfolgloser Schritt nach SPEC-007.
Bei positivem letztem akzeptiertem Wert muss die Verbesserung für den Erfolgszähler mindestens 0,1 % betragen.
Bei einem aktiven Wert null ist keine weitere positive Verbesserung möglich. Ein Zeitfehler null allein
beendet die kombinierte Suche bei noch positiver Gesamtsumme nicht. Jeder bewertete Versuch belastet das
gemeinsame Budget. Der Abbruch nach drei erfolglosen Schritten gilt auch bei angenommenen Gleichständen.

| Revision | Kombinierter Wert | Entscheidung                                        | Aktiver Wert nach Prüfung |    Bestwert |
| -------- | ----------------: | --------------------------------------------------- | ------------------------: | ----------: |
| Start    |       0,200000000 | Ausgangsstand                                       |               0,200000000 | 0,200000000 |
| A        |       0,200000007 | Innerhalb beider Grenzen annehmen                   |               0,200000007 | 0,200000000 |
| B        |       0,200000014 | Über der Bestgrenze verwerfen                       |               0,200000007 | 0,200000000 |
| C        |       0,190000000 | Verbesserung annehmen und Fehlerzähler zurücksetzen |               0,190000000 | 0,190000000 |

Der Vergleich erfolgt in binärer 64-Bit-Gleitkommaarithmetik vor jeder Rundung für die Anzeige.
Der Prüfer verwendet dieselbe Additionsreihenfolge für die absolute Grenze. Die Nachrechnung einer einzelnen
Bewertung nach LH-QA-24 verwendet dagegen die zulässige absolute oder relative Messabweichung.
Eine Differenz von 0,0000004 bei einem Sollscore von eins erfüllt die relative Nachrechnungstoleranz.
Als Verschlechterung einer akzeptierten Revision überschreitet sie die absolute Grenze aus LH-QA-70.

**Gegenrechnung gemäß LH-QA-24.** Der unabhängig berechnete Sollwert $J_{\mathrm{Soll}}$ legt den
Bezugsbetrag für die relative Abweichung fest. Für die Metrikprüfung des protokollierten Gesamtwerts gilt

```math
\left|J_{\mathrm{Protokoll}}-J_{\mathrm{Soll}}\right|
\le \max\left(10^{-8},10^{-6}\left|J_{\mathrm{Soll}}\right|\right).
```

Die Prüfung der Revisionsfolge verwendet die ursprünglichen Bewertungswerte vor Ausgabeformatierung.
Dabei gilt immer die absolute Schranke. Ein zusätzlicher Versuch mit genau dem Bestwert plus der in
Binär64 berechneten Toleranz ist bei identischem aktivem und bestem Stand zulässig. Der nächstgrößere
darstellbare Wert scheitert. Diese beiden Versuche starten jeweils getrennt von derselben Ausgangsrevision.

##### Vollständige Score-Rechnung

Die folgende Probe beginnt an der Schnittstelle für bereits bestimmte Teilwerte. Sie trennt einen Fehler
in der Kombination von einem Fehler beim Berechnen der Spektren. Die Rohwerte sind vorgegeben.
Die Quelle hat eine weiche Abweichung von einer halben Skala. Die beiden Parameterstrafen betragen
null und eins. Die Komplexität ergibt sich aus zwei aktiven Stufen, einer aktiven Quelle und einem freien Wert.

| Term            |    Rohwert | Skala | Gewicht | Quotient |    Beitrag |
| --------------- | ---------: | ----: | ------: | -------: | ---------: |
| Zeit            |       0,01 |  0,01 |     0,5 |        1 |        0,5 |
| Spektrum        |       0,01 |   0,1 |     0,2 |      0,1 |       0,02 |
| Wahrnehmung Mel |      0,025 | 0,025 |     0,2 |        1 |        0,2 |
| Plausibilität   | 0,25 + 0,5 |     1 |    0,01 |     0,75 |     0,0075 |
| Komplexität     |        2,2 |     1 |   0,001 |      2,2 |     0,0022 |
| Gesamtsumme     |            |       |         |          | **0,7297** |

Mit denselben Teilwerten ergibt die reine Fehlerbewertung 0,01 und das klassische Standardprofil
$0{,}01+0{,}0025+0{,}0022+0{,}005=0{,}0197$. Bei deaktiviertem Wahrnehmungsgewicht beträgt die kombinierte
Summe 0,5297. Bei aktiver Lautheit mit 3 LU statt Mel beträgt sie 1,1297. Bei Stillereferenz und einer
stillen Rekonstruktion ergeben die drei Signaldistanzen im Mel-Profil exakt null. Modellstrafen bleiben
bei unveränderten Strukturdaten zusammen 0,0097.

**Gegenprobe zur Rangfolge.** In einem eigenen Vergleichsprofil haben Zeit und Mel jeweils Gewicht eins.
Die Zeitbezugsskala beträgt eins. Alle anderen Gewichte sind null. Eine Skalenänderung eröffnet einen
neuen Vergleich. Beide Kandidaten werden darin erneut aus denselben Rohwerten berechnet.

| Kandidat | Zeitwert | Mel-Wert | Score bei Mel-Skala 1 | Score bei Mel-Skala 100 |
| -------- | -------: | -------: | --------------------: | ----------------------: |
| A        |     0,01 |     0,20 |                  0,21 |                   0,012 |
| B        |     0,04 |     0,05 |                  0,09 |                  0,0405 |

Bei Skala eins gewinnt B, bei Skala 100 gewinnt A. Eine Auswahl über die vier Scorefelder gemeinsam
würde verschiedene Vergleichsdefinitionen vermengen.

##### PCM-Kontrollfall bis zur Revisionswahl

Bei 48 kHz mono besteht der Sollabschnitt aus genau einem gültigen Frame $x[0]=1$.
Die Kandidaten liefern jeweils einen Frame mit $h[0]=a$. Die Probe setzt pro Kandidat eine aktive
Quellkomponente, keine Effektstufe und keinen freien Parameter an. Der Pegel ist für jede Hypothese fest
vorgegeben. Beide weichen Mengen sind leer. Damit gilt $C=0{,}1$ und $R=P=0$.
Das verwendete Profil ist `combined-mel-v1`. Das Beispiel prüft die Messung eines kurzen Rests.

Auf jedem Raster liegen genau zwei Fensterzentren bei null und einem Hop. Der einzige Eingangswert
trifft die Fensterwerte eins und ein Halb. Die DFT des einzelnen belegten Samples liefert in allen Bins
denselben Betrag pro Fenster. Das Mittel der beiden
Betragsfaktoren ist 0,75. Die Leistungsmessung verwendet das Mittel der Quadrate mit 0,625.
Der Kontrollrechner bestimmt für das Mel-Raster die Summe $U$ aller
40 Dreiecksgewichte über die 513 Binpositionen aus LH-FA-136.a. Für die Rate 48 kHz gilt
$U\approx489{,}304068102293$. Daraus folgen unabhängig von der Renderingimplementierung

```math
E = (1-a)^2
```

```math
S = \frac{\bigl|1-|a|\bigr|}{2}\left(\frac{1}{512}+\frac{1}{1024}+\frac{1}{2048}\right)
```

```math
W = \frac{(1+1/4)U}{2\cdot40\cdot512^2}\,|1-a^2|
```

```math
J_{\mathrm{mix}} = 50E+2S+8W+0{,}0001.
```

| Hypothese              | Ausgang a in FS |    E |        S in FS |       W in FS² | Kombinierter Sollwert |
| ---------------------- | --------------: | ---: | -------------: | -------------: | --------------------: |
| Originalgetreu         |               1 |    0 |              0 |              0 |                0,0001 |
| Halber Pegel           |             0,5 | 0,25 | 0,000854492188 | 0,000021873596 |       12,501983973146 |
| Stumme Schätzung       |               0 |    1 | 0,001708984375 | 0,000029164795 |       50,003751287111 |
| Umgekehrtes Vorzeichen |              −1 |    4 |              0 |              0 |              200,0001 |

Der Prüflauf startet mit stummer Schätzung, übernimmt den halben Originalpegel, verwirft die invertierte
Spur und übernimmt schließlich die originalgetreue Schätzung. Beim Abbruch unmittelbar nach der Verwerfung
liefert der Dienst den halben Pegel als Beststand. Bei vollständigem Lauf verbleibt trotz perfekter Übereinstimmung
der Beitrag der aktiven Quellkomponente. Eine geänderte externe Blockteilung eines längeren Signals erzeugt
bei gleichbleibendem Auswerteabschnitt dieselben Rasterzentren.

**Gegenprobe für harte Grenzen.** Im selben Messaufbau erzwingt das Annahmenprofil einen festen Gain von
0,5 und deaktiviert die beiden weichen Strafterme. Die Probe mit Gain eins verletzt diese feste Bindung.
Die Planung der Probe meldet den betroffenen Parameter vor dem Rendering. Der Kandidat erhält keinen Rang.
Der vorherige Stand mit Gain 0,5 bleibt erhalten. Der Versuch zählt als abgelehnter Vorschlag vor der
Bewertung. Die Zahl der begonnenen Renderbewertungen bleibt gleich.

##### Bewertungsprotokoll und unabhängige Gegenrechnung

Der Auftrag speichert je Versuch den Vergleichsschlüssel, Revisions- und Elternkennung, Abschnitt,
Versuchsnummer und die getrennten Felder der folgenden Tabelle. Die unabhängige Auswertung liest die
Teilgrößen und Gewichte vor der Bildung des Gesamtergebnisses.

| Feld                                     | Inhalt                                                                                          |
| ---------------------------------------- | ----------------------------------------------------------------------------------------------- |
| mode, profile_version, objective         | Gewählter Modus, Profilversion und maßgebliche Bewertungsgröße                                  |
| terms                                    | Geordnete Folge aus Termkennung, Status, Rohwert, Einheit, Skala, Gewicht, Quotient und Beitrag |
| raw_penalties                            | R, P, C samt Anzahl der Annahmen, Stufen, Quellen und Freiheitsgrade                            |
| hard_checks                              | Geprüfte Kennungen, Grenzwert, Istwert und erster Verletzungsgrund                              |
| previous_score, best_before, trial_score | Letzter akzeptierter Stand, bisheriges Minimum und Probe vor Entscheidung                       |
| accepted, reason, best_after             | Entscheidung, Begründung und Minimum nach Entscheidung                                          |
| returned_revision                        | Bei Abschluss die Kennung des tatsächlich ausgegebenen Modells                                  |

Bei einer abgelehnten Probe protokolliert der Dienst soweit vorhanden die fehlerauslösende Kennung,
den Versuchszähler und die unveränderte Bestkennung. Ein aktiver, unmessbarer Wert trägt den fachlichen
Grund. Ein inaktiver Wert trägt den Status inaktiv. Eine physikalisch gemessene Null bleibt gültig.
Das Prüfwerkzeug berechnet die Summe aus den Einzelfeldern neu und prüft die Annahmekette ab der
Anfangsrevision. Der Vergleich prüft auch den Fall eines manuellen Abbruchs direkt nach Probe B.
Er erwartet den Ausgangsstand mit Score 0,2 und den Status unvollständig.

Das eingefrorene Prüfmanifest enthält mindestens 50 Metrik- und Score-Rechnungen einschließlich Stille,
Pegeländerung, Versatz, Transienten, Stereo, Spektralstörung und Nullreferenz. Es benennt je Fall die
unabhängige Sollrechnung und die erwartete Entscheidung. Die Gruppen und Zusatzumfänge für LUFS, dBTP und
gegebenenfalls Maskierung bleiben gemäß LH-QA-70 eigenständig. Die dokumentierten Kontrollfälle prüfen
die Rechenregeln. Der Nachweis der Optimierung verwendet zusätzlich die tatsächliche Skalierungs- und
Spektralsuche mit vollständig protokollierter Revisionsfolge.

##### Änderung eines Bewertungsmaßstabs

Bei gleicher Rohdistanz 0,2 und Referenzskalen 0,5 und 1 entstehen normierte Beiträge 0,4 und 0,2 vor
Gewichtung. Der Prüfer verlangt bei erneutem Vergleich eine gemeinsame Neuberechnung beider Stände auf
derselben Skala. Ein einzelner neu gerechneter Kandidat bleibt außerhalb der alten Ranggruppe. Ein
Nullgewicht spart nur die optionale Messung dieses Terms.

##### Kontrollfall 141

**Identischer Score bei vertauschter Arbeitsteilung**

Das Labor bindet die vier PCM-Vergleiche aus dem PCM-Kontrollfall zur Revisionswahl gleichzeitig als
unabhängige Startaufträge. Die Ausgabe des zweiten Versuchs trifft kontrolliert vor dem ersten ein.
Die Gegenrechnung ordnet die datensatzgebundenen Sollwerte zu und vergleicht anschließend die technische
Berichtsfolge nach Versuchsnummer. Die Sollreihenfolge nach dem kombinierten Ziel lautet Original,
halber Pegel, stumme Schätzung und invertierte Schätzung. Das abgeschlossene Modell zum Minimum hat die
Kennung der originalgetreuen Spur. Eine neue Skala unter demselben Anzeigenamen erhält einen eigenen
Vergleichsschlüssel. Auch eine perfekt passende, aber hart ausgeschlossene Variante bleibt ohne Rang.

### Restaurierung und Messung

#### Gemeinsamer Auftrag für Restaurierung und Messung

Für LH-FA-142 bis LH-FA-147 bezeichnet $x$ die unveränderte Beobachtung, $y$ die Bearbeitung und $s$ die
unabhängige saubere Referenz des Messlabors. Alle lokalen Vergleiche verwenden die originale Kanalreihenfolge,
denselben Zeitursprung und dieselben gültigen Frames. Das Referenzprofil arbeitet bei 48 kHz mit normiertem
PCM. Für Zeiten in ms entscheidet der Prüfer über die ursprünglichen Framepositionen vor der Anzeige in ms.
Die folgenden Zahlen für Detektoren und Bearbeitung sind Vorgaben des technischen Vergleichsprofils
`restore-48-v1`. Maßgeblich für die Abnahme sind die Grenzen der jeweiligen LH-FA und LH-QA.

**Getrennte Eingaben.** Im Blindlauf erhält der Auftrag die Beobachtung und die deklarierten Metadaten.
Bestätigte Verluste aus dem Quellprotokoll besitzen einen eigenen Eingang. Die Sollmaske und die isolierten
Spuren des Messlabors bleiben während dieses Laufs im Messlabor. Ein zweiter, eigenständiger Reparaturlauf
darf eine bekannte Verlustposition gemäß LH-QA-29 erhalten. Der Bericht hält beide Laufkennungen auseinander.

| Menge                 | Entstehung                                                                                  | Zulässige Verwendung                            |
| --------------------- | ------------------------------------------------------------------------------------------- | ----------------------------------------------- |
| D Detektion           | Automatischer Befund mit Klasse und Evidenz vor manueller Freigabe                          | Treffervergleich gegen die verdeckte Sollmaske  |
| L Bestätigter Verlust | Explizite Meldung mit Quellposition oder belegte Verlustmarkierung                          | Separater Auftrag mit bekannter Maske           |
| A Freigabe            | Validierte Auswahl aus Befunden, bestätigten Verlusten oder gekennzeichneten Nutzervorgaben | Erlaubte Änderung im lokalen Pfad               |
| B Bearbeitung         | Tatsächlich ersetzte Positionen mit Modell- und Revisionskennung                            | Ursachennachweis und Prüfung des Schutzbereichs |
| G Sollmaske           | Vorab eingefrorene Schadenspositionen des Messlabors                                        | Ausschließlich unabhängige Auswertung           |

Ein Maskeneintrag enthält Abschnitt, Kanalindex ab null, Start inklusive, Ende exklusiv, Schadenstyp,
Herkunft, Entscheidungsstatus, Konfidenz mit Gültigkeit und Kennung des Eingabestands.
Die Freigabe verweist auf den geprüften Maskenstand. Ein geänderter Quellfingerabdruck verlangt eine neue Bindung.
Die Validierung aus SPEC-049 läuft über die gesamte Maske vor der ersten Änderung. Die Auswertung sortiert
je Abschnitt und Kanal nach Beginn und Ende. Überlappende oder angrenzende Bereiche derselben Klasse mit
gleicher Entscheidung bilden für die Zählung eine Vereinigung. Ursprüngliche Kennungen bleiben abrufbar.
Bei widersprüchlichen Freigaben scheitert die Verarbeitung mit SPEC-012.

**Schreibschutz.** Im lokalen Pfad gilt $B\subseteq A$. Der Renderer übernimmt außerhalb von $A$ die
ursprünglichen PCM-Werte direkt. Die unabhängige Kontrollprobe vergleicht dort alle Kanäle nach LH-QA-16.
Bei zeitvariablen spektralen Eingriffen protokolliert der Dienst zusätzlich die wirksame Zeitstütze sämtlicher
geänderter Fenster einschließlich der Überlappung. Das Schutzziel bezieht sich auf diese vorab freigegebene
Stütze. Im globalen Modellmodus trägt die gesamte Ausgabe die Kennzeichnung „modelliert“.
Die Beobachtung bleibt in beiden Varianten unverändert erhalten.

Die Restspur ist $r=x-y$ vor Dateiquantisierung. Für den lokalen Ersatz eines fehlenden Wertes führt der
Auftrag die vereinbarte Eingangsrepräsentation mit Verlustmaske. Die Identität $x=y+r$ bezieht sich nur
auf vorhandene numerische Eingabewerte. Ein unbekannter verlorener Originalwert bleibt unbekannt.
Die Gegenprobe prüft bei jedem Export die Gültigkeitsmaske der Restspur gesondert.

**Verbindliche Rasterlage.** Alle Verfahren verwenden die absolute Frameachse des Abschnitts.
Die Kurzzeitanalyse aus LH-FA-142.a und LH-FA-145.a beginnt mit dem Zentrum am ersten Frame und setzt die
periodischen Hann-Fenster nach LH-FA-90.a über Blockgrenzen fort. Die Synthese multipliziert mit demselben
Fenster, summiert und teilt durch die Summe der Fensterquadrate. Die Messung des Vorlaufs folgt LH-FA-149.a.
Randauffüllung dient der Synthese. Eine positive Entscheidung benötigt vollständigen gültigen Pflichtkontext.
Ein Kandidatenlauf, der am Blockende noch offen ist, geht mit seiner Originalposition in den nächsten Block ein.
Ein bestätigter Verlust trennt beide Kontexte. Für das technische Vergleichsprofil gilt Dateibetrieb mit
ausgewiesener Vorschau. Die Steuerung meldet bei Livebetrieb den erforderlichen Puffer vor dem Start.

##### Maskenfehler und Verbesserung gegenüber der Basislinie

Für jede nichtleere Sollmenge $G$ berechnet das Labor mit der Sollspur $s$ und einer zu prüfenden Spur $v$
zunächst die Fehlerenergie $Q_G$. Die Paare $(c,n)$ bezeichnen Kanal und Originalframe. Alle drei Auswertungen
für Eingabe, Basislinie und Ergebnis verwenden dieselben Positionen.

```math
Q_G(v) =\sum_{(c,n)\in G}\left(v_c[n]-s_c[n]\right)^2
```

```math
E_G(v) =\frac{Q_G(v)}{\sum_{(c,n)\in G}s_c[n]^2}
```

```math
V_G =1-\frac{Q_G(y)}{Q_G(b)}
```

$b$ ist die vorab festgelegte Basislinie. Bei gleicher positiver Sollenergie kürzt sich der Nenner der
normierten Fehler im Verhältnis heraus. Die Klickprüfung verwendet unmittelbar die Fehlerenergien.
Bei einer stummen Sollmenge bleibt die absolute Fehlerenergie sichtbar. Bei Basisfehler null fehlt die
relative Verbesserung. Die identifizierbaren Pflichtfälle nach LH-QA-29 besitzen vorab positive Sollenergie
und positiven Basisfehler. Ein späterer technischer Ausfall oder eine unterlassene Pflichtreparatur bleibt
ein Fehlschlag im zugehörigen Korpus. Eine leere automatische Maske verkleinert die Sollmenge nicht.

| Probe                              | Basisenergie des Fehlers | Fehlerenergie nach Bearbeitung | Verbesserung | Entscheidung                  |
| ---------------------------------- | -----------------------: | -----------------------------: | -----------: | ----------------------------- |
| Kurzer Impuls                      |                     0,08 |                           0,04 |         50 % | Grenze aus LH-FA-143 erreicht |
| Übersteuerung                      |                     0,10 |                           0,07 |         30 % | Grenze aus LH-QA-29 erreicht  |
| Lücke                              |                     0,10 |                          0,071 |         29 % | Grenze aus LH-QA-29 verfehlt  |
| Identische fehlerbehaftete Ausgabe |                     0,10 |                           0,10 |          0 % | Keine Verbesserung            |

Die Entscheidung verwendet die ungerundeten Energien. Bei einer erforderlichen Senkung um 30 % vergleicht
der Prüfer $10Q_G(y)\le7Q_G(b)$. Die Klickprobe verlangt $2Q_G(y)\le Q_G(b)$.

#### LH-FA-142.a — Denoise und De-Hum · Soll

##### Rauschprofil und Brummspur

Das Vergleichsprofil verwendet für die breitbandige Analyse einen periodischen Hann mit 2048 Frames,
Hop 512 und der Randregel aus LH-FA-90.a. Die Analyse bildet je Kanal und Bin die Leistung bezogen auf
die quadrierte Fenstersumme. Ein bestätigter reiner Störabschnitt mit mindestens acht vollständigen
Analysefenstern liefert je Bin den Median der Leistungen. Das Profil speichert die Quelle der Freigabe,
die Fensterpositionen, die Version und den effektiven Leistungsvektor.

Im eingefrorenen Modus bleiben diese Werte über den Auftrag fest. Im nachgeführten Modus gilt für ein
explizit als störungsdominiert freigegebenes Fenster die folgende Aktualisierung. $P_t$ ist die beobachtete
Leistung und $N_t$ die geschätzte Störleistung je Bin. Die neue Schätzung steht ab dem folgenden Fenster bereit.

```math
N_{t+1}=0{,}98 N_t+0{,}02P_t.
```

Bei fehlender Freigabe, bestätigtem Anschlag oder Lücke bleibt das Profil im betreffenden Schritt unverändert.
Nach einer Lücke benötigt der Pfad erneut vollständige Beobachtungsfenster. Ohne gültiges Startprofil bleibt
der breitbandige Zweig neutral. Ein gesondert identifizierter Brummanteil kann weiterhin bearbeitet werden.
Bei $N_t=0{,}01$ und $P_t=0{,}04$ liefert ein freigegebener Schritt 0,0106. Im Schutzfall bleibt der Wert 0,01.

**Brummsuche.** Die Referenz prüft pro zusammenhängender Sekunde im Raster von 0,1 Hz die Intervalle
49–51 Hz und 59–61 Hz. Je Kandidat untersucht sie den Grundton und die Ordnungen zwei bis fünf.
Die Schätzung verwendet komplexe Projektionen bei der tatsächlichen Prüffrequenz. Der Vergleichspegel ist
der Median der Leistungen bei Abständen von ±3 und ±4 Hz zur jeweiligen Linie. Im Referenzprofil muss die
Grundlinie und mindestens eine weitere Linie je 12 dB über ihrem lokalen Vergleichspegel liegen.
Die stärkste zulässige Summe der Linienenergien gewinnt. Bei Gleichstand gewinnt die kleinere Frequenz.
Ein alleinstehender stabiler Bassanteil ohne zusätzliche Evidenz liefert einen unbestimmten Befund.

Eine positive Entscheidung verlangt zusätzlich zur lokalen Schwelle einen RMS der Linie über $10^{-6}$ FS.
Bei positivem Linienpegel und Vergleichsleistung null gilt die relative Prüfung als erfüllt.
Das Vergleichsprofil bindet ein explizit freigegebenes Brummprofil oder einen bestätigten stördominierten
Abschnitt mit denselben Linien. Ohne diesen Herkunftsnachweis bleibt eine stabile harmonische Quelle ein
möglicher Verursacher. Die automatische Absenkung bleibt dann gesperrt.

**Absenkung.** Die Schätzung verwendet die ursprüngliche Beobachtung. Bei gesicherter Brummspur entfernt
der erste Pfad pro Sekunde den freigegebenen Anteil der gemeinsam angepassten Sinus- und Kosinusprojektionen
der bestätigten Linien. Die Referenz begrenzt die Absenkung dieser Anteile auf 18 dB.
Benachbarte Schätzungen verwenden 50 % Überlappung und gewichtete Übernahme mit normierten Hann-Gewichten.
Im isolierten Kontrollfall ohne fremde Anteile verbleibt der Amplitudenfaktor $10^{-18/20}$.
Die Sekundenfenster beginnen im Abstand von 24 000 Frames. Die Randnormalisierung verwendet nur gültige
Beiträge und reicht bei Gewichtssumme null die Beobachtung durch. Bei freigegebener Linie zieht der Pfad
den Anteil $1-10^{-18/20}$ des angepassten Linienwertes ab. Bei fehlender Freigabe ist der Abzug null.
Die danach gemessene Leistung $P$ und die geschätzte breitbandige Leistung $N$ bestimmen den zweiten Gain.

```math
G=\begin{cases}
1 & P=0\ \text{oder kein gültiges Störprofil} \\
\sqrt{\max\left(10^{-12/10},1-N/P\right)} & P>0
\end{cases}
```

Bei Leistung vier und Rauschleistung eins ist $G=\sqrt{3/4}$. Der breitbandige Eingriff endet bei 12 dB
Absenkung. Das Profil führt die Reduktionen beider Zweige und deren Gesamtwirkung getrennt.
Negative Leistungswerte, ungültige Grenzen oder unpassende Raster sperren die Aktivierung.
Bei fehlender gültiger Evidenz in beiden Zweigen bleibt $y=x$ und die Restspur ist null.

**Abnahme.** Das Messlabor vergleicht die saubere Nutzspur $s$ mit der Mischung $x$ und der Ausgabe $y$.
Die SNR-Verbesserung ergibt sich aus dem Verhältnis der Fehlerenergien vor und nach der Bearbeitung.
Die Brummmessung verwendet die vorab gebundenen Sollfrequenzen und dieselben Zeitbereiche für beide Spuren.
Sie berücksichtigt auch die Verzerrung des Nutzanteils an den betroffenen Frequenzen.

```math
\Delta\mathrm{SNR}=10\log_{10}\left(\frac{\|x-s\|^2}{\|y-s\|^2}\right),\qquad
A_{\mathrm{Brumm}}=10\log_{10}\left(\frac{\|P_H(x-s)\|^2}{\|P_H(y-s)\|^2}\right).
```

$P_H$ ist die orthogonale Projektion auf die gebundenen harmonischen Sinus- und Kosinuspaare.
Für stationäre saubere Kontrollabschnitte zählt der Betrag der RMS-Pegeldifferenz in dB je Kanal.
Der Bericht prüft den Median der SNR-Verbesserung gegen 3 dB, die Brummabsenkung je gültigem Brummfall
gegen 15 dB und die Pegeländerung je stationärem Nichtzielabschnitt gegen 1 dB.
Ein ungültiger Bezugspegel erhält einen Grund. Die Sonderfälle der Energiemessung folgen LH-FA-140.a.

**Pegelkontrolle.** Für gültige Soll-RMS-Werte berechnet der Prüfer den Betrag von
$20\log_{10}(\mathrm{RMS}(y)/\mathrm{RMS}(s))$ auf den vorher als störungsfrei gebundenen Segmenten.
Bei 0,5 FS Soll und 0,45 FS Ist beträgt die Abweichung rund 0,91515 dB. Bei einer Absenkung auf 0,4 FS
beträgt sie rund 1,93820 dB und überschreitet die Grenze.

##### Getrennte Effektbilanz

Der Prüfer rendert für die Ablationsprobe mit demselben Eingang einmal nur die gebundene Brummstufe und
einmal den vollständigen Auftrag. Bei Restleistungen 0,04 und 0,01 auf denselben Bins beträgt die zusätzliche
Abnahme 10 · log₁₀(4) ≈ 6,0206 dB. Die fachliche Quote richtet sich weiterhin nach dem Gesamtvergleich mit
der festgelegten Basis aus LH-QA-71.

Die Summenprobe prüft kanalweise den maximalen Fehler zwischen Original und freigegebenem Ausgang plus
tatsächlicher Restspur gemäß LH-QA-16. Das Messlabor vergleicht alle Harmonischen vor und nach dem Eingriff
auf derselben Frequenzmaske je Netzprofil. Ein Messbin kann trotz Überlappung zweier Suchbereiche nur einmal
in die Leistungsbilanz eingehen.

#### LH-FA-143.a — De-Click und De-Crackle · Soll

##### Impulsdetektor und Transientenschutz

Der Detektor untersucht je Kanal die Differenz zwischen einer Probe und dem Median der vier unmittelbar
benachbarten gültigen Samples links sowie getrennt rechts. Als Fehler $e[n]$ gilt der kleinere der beiden
absoluten Unterschiede. Der Mittelpunkt selbst fehlt in beiden Schätzungen.
Für einen geraden Stichprobenumfang gilt das Mittel der beiden mittleren sortierten Werte.

Über die 64 benachbarten auswertbaren Fehler je Richtung ohne den aktuellen Frame bestimmt das Profil
den Median $m$ und den Median der absoluten Abweichungen davon. Die folgende Schwelle ist in FS angegeben.

```math
\sigma=\max(10^{-6},1{,}4826\,\mathrm{median}|e-m|),
\qquad T=m+8\sigma.
```

Bei $e[n]>T$ entsteht ein Kandidat. Fehlender Pflichtkontext am Rand oder nach einer Lücke liefert einen
unbestimmten Status. Die Referenz fasst unmittelbar benachbarte Kandidaten zusammen. Innerhalb eines Kanals
verbindet sie Gruppen mit höchstens zwei freien Frames Abstand zu einer Crackle-Folge. Der Bericht bewahrt
die ursprünglichen Einzelimpulse. Die Zwischenräume behalten ihren Originalwert.

**Gegenhypothese Anschlag.** Die Kontrolle vergleicht die mittlere Leistung der 48 gültigen Frames vor
und nach dem Kandidatenintervall. Erreicht der positive Nachlauf mindestens das
Vierfache der Vorleistung, gilt der Anschlag als plausible Erklärung. Eine gesperrte Position, fehlender Kontext
oder eine solche Gegenhypothese verhindert den automatischen Eingriff. Der Befund bleibt als unbestimmt sichtbar.

Bei gültigem Kontext und eindeutiger Freigabe interpoliert der Renderer zwischen den beiden ersten gültigen
Randwerten gemäß LH-FA-144.a. Für die Detektionskonfidenz des technischen Referenzprofils verwendet er
$e/(e+T)$ am größten Fehler des Intervalls. Die Kennung bezeichnet einen Evidenzwert ohne statistische
Kalibrierung. Eine unzulässige Eingriffsmaske folgt SPEC-049.

**Isolierte Gegenprobe.** Ein konstantes Umfeld von 0,1 FS enthält einen einzigen abweichenden Frame
mit 0,9 FS. Beide Prädiktoren liefern 0,1 FS, der Fehler ist 0,8 FS. Bei Median null und verschwindender
Streuung gilt die Schwelle $8\cdot10^{-6}$ FS. Beide Kontextleistungen betragen 0,01 FS².
Die Freigabe ersetzt den Impuls durch 0,1 FS. Ein zweiter Fall mit gleichem ersten Impuls und dauerhaft
angehobenem Nachlauf aktiviert bei ausreichender Differenz die Anschlagssperre.

##### Eindeutige Zuordnung von Klickereignissen

Die Position eines Ereignisses ist sein erster markierter Frame je Kanal und Abschnitt. Ein Paar ist nur
bei gleicher Kanal- und Abschnittskennung sowie einem Abstand von höchstens 2 ms zulässig. Der Vergleich
auf der Originalachse erfolgt vor jeder Millisekundenrundung.

```math
1000\,|n_{\mathrm{ist}}-n_{\mathrm{soll}}|\le 2 f_s.
```

Bei 48 kHz sind 96 Frames zulässig, 97 Frames liegen außerhalb. Bei 44,1 kHz bleiben 88 Frames zulässig.
Die Auswertung ordnet die Starts nach Zeit und danach nach Kennung. Für die ersten $i$ Sollpositionen und
$j$ Meldungen speichert sie ein Paar aus Trefferzahl und Summe der absoluten Frameabstände.
Der Rand mit einer leeren Seite enthält jeweils null Treffer und Distanz null.

1. Vergleiche das Auslassen der letzten Sollposition und das Auslassen der letzten Meldung mit ihren jeweiligen
   Vorgängerzellen. Bei zulässigem Paar kommt die Diagonale mit einem zusätzlichen Treffer und dem Abstand hinzu.
2. Wähle die größte Trefferzahl und bei Gleichstand die kleinste Gesamtdistanz. Bei weiterem Gleichstand gilt
   die Reihenfolge Diagonale, letzte Meldung auslassen, letzte Sollposition auslassen.
3. Verfolge die Entscheidungen zurück. Jeder Sollklick und jede Meldung dürfen in höchstens einem Paar vorkommen.
   Überzählige Meldungen zählen als Fehlalarme. Eine unbestimmte Pflichtposition bleibt ohne Treffer.

Bei Sollstarts 100 und 200 und erkannten Starts 4 und 110 lässt sich 100 mit 4 und 200 mit 110 verbinden.
Die lokale Wahl 100 zu 110 würde den zweiten Treffer verhindern. Bei einem einzigen Sollstart 100 und zwei
Meldungen 99 und 101 entstehen ein Treffer und ein Fehlalarm. Die F1-Regel aus LH-FA-144.a liefert 2/3.
Für die Ereigniswertung zählt jeder vorab bezeichnete Einzelimpuls. Ein zusätzlicher Gruppenbericht über
Crackle zählt dieselben Impulse im Gesamtergebnis kein zweites Mal.

Abnahme gemäß LH-QA-71 verlangt F1 mindestens 0,85 sowie in mindestens 80 % der positiven Fälle mindestens
50 % weniger Fehlerenergie innerhalb der Sollmaske als bei der gestörten Eingabe.
Bei einer echten Transiente bleibt die unbearbeitete Beobachtung als Gegenprobe erhalten.

##### Randprobe der Mediane

Vier linke Werte 0, 0, 0,2 und 0,2 ergeben Median 0,1. Vier rechte Werte 0, 0, 0 und 0 ergeben null. Für
einen Samplewert von 0,9 ergeben sich die beiden Beträge 0,8 und 0,9. Der Detektor verwendet 0,8. Bei einem
dauerhaften Übergang auf 0,9 ergibt der rechte Median ebenfalls 0,9 und der kleinere Fehler null.

#### LH-FA-144.a — Clipping- und Dropout-Analyse mit Reparatur · Muss

##### Schadensklassen und Entscheidungsreihenfolge

Der Auftrag prüft die PCM-Werte je Kanal vor Pegeländerung, Ratenwandlung und Modellanpassung.
Das Profil unterscheidet den digitalen Grenzcode, einen bekannten früheren Begrenzerpegel und eine bloße
Beobachtung gleicher Spitzenwerte. Ein einzelner Messwert am höchsten darstellbaren Code liefert in
LH-FA-147.a einen zählbaren Grenztreffer. Für die Feststellung verlorener Information gelten zusätzlich
die nachstehenden Evidenzregeln. Das Ereignis führt unabhängig voneinander Befund und Sicherheit der Ursache.

| Beobachtung                                                          | Befund                                       | Auswirkung auf die Freigabe                                                  |
| -------------------------------------------------------------------- | -------------------------------------------- | ---------------------------------------------------------------------------- |
| Explizite Verlustmeldung mit Originalintervall und Kanal             | Bestätigter Dropout in L                     | Für die Reparatur wählbar, gesonderter Nachweis                              |
| Zwei oder mehr aufeinanderfolgende Werte am selben belegten Anschlag | Clippingkandidat mit Polarität und Grenzwert | Bei bekanntem Begrenzungsprofil und gültigen Flanken lokal freigebbar        |
| Gleichbleibende Spitze bei unbekannter Herkunft                      | Verdacht mit offener Ursache                 | Technischen Verdacht ausweisen, automatische Reparatur sperren               |
| Abrupter Einbruch mit konsistenter Fortsetzung auf beiden Seiten     | Dropoutkandidat                              | Nur bei bestandener Kontextprobe zur lokalen Reparatur anbieten              |
| Ruhiger Abschnitt ohne Grenz- oder Verlustbeleg                      | Kein gesicherter Aussetzer                   | PCM beibehalten, Stille zulassen                                             |
| Fehlender Nachbar am Dateirand                                       | Vorhandene Evidenz mit einseitigem Kontext   | Bestätigter Schaden bleibt sichtbar, zweiseitiges Referenzverfahren gesperrt |

**Grenzprüfung.** Das digitale PCM-Profil verwendet die tatsächlichen positiven und negativen Codes gemäß
LH-FA-27.a. Bei bekanntem, separat vereinbartem hartem Clipping verwendet der Detektor die an das Eingaberaster
angepassten zwei Schwellen. Im jeweiligen Kanal gehören alle aufeinanderfolgenden Werte derselben Polarität
an oder jenseits der Schwelle zum selben maximalen Lauf. Ein Polaritätswechsel trennt die Läufe.
Eine Unterbrechung durch eine echte Lücke schließt den Lauf an der Lückengrenze.
Bei bekannter Schwelle zählt auch ein einzelner betroffener Frame als Detektionskandidat.
Die automatische Freigabe verlangt die in der Tabelle genannte zusätzliche Evidenz.

Ein positiver Lauf $[a,b)$ besitzt im Referenzfall eine ansteigende linke und eine abfallende rechte Flanke,
wenn der unmittelbar vorherige und der unmittelbar folgende gültige Wert unterhalb der positiven Schwelle
liegen. Bei negativem Clipping verwendet der Prüfer die umgekehrten Vergleiche. Der Bericht hält die tatsächlich
beobachteten Randwerte fest. Bei einem isolierten Peak mit unbekannter Sättigung bleibt der Ursachenstatus offen.

**Dropout ohne Verlustmeldung.** Das Vergleichsprofil sucht maximal zusammenhängende Bereiche mit absolutem
Pegel höchstens $10^{-6}$ FS. Die Referenz prüft kurze Kandidaten von 1 bis 20 ms einschließlich.
Zu beiden Seiten verlangt sie unmittelbar angrenzende störungsfreie Fenster von je 20 ms mit RMS mindestens
0,01 FS. Der nachfolgend definierte Kontextfit muss auf beiden Seiten die unabhängige Gegenprobe bestehen.
Im vermuteten Intervall muss die vorhergesagte RMS mindestens 0,01 FS erreichen. Die Kombination liefert
einen Verdacht mit rekonstruierbarer Umgebung. Eine digitale Pause zwischen zwei exakt passenden Verläufen
bleibt ohne Verlustmeldung hinsichtlich ihrer Ursache unsicher. Die Analyse führt solche Kandidaten getrennt
von bestätigten Ausfällen. Längere bekannte Verluste behalten unabhängig vom Detektor ihre Markierung.

Im Blindvergleich zählt $D$ die nach fester Profilregel detektierten positiven Kandidaten einschließlich
des ausgewiesenen technischen Verdachts. Ein unbestimmter Befund ohne positive Detektionsentscheidung trägt
keinen Treffer bei. Die manuelle Auswahl, eine zusätzliche Verlustmeldung und die spätere Reparatur ändern
den gespeicherten Blindbefund nicht. Das Manifest enthält für jeden Fall den Modus „blind“ oder „gemeldet“.
Die Pflichtquote der Blindmessung verwendet ausschließlich die automatisch ermittelte Maske.

##### Masken-F1 je Kanal und Frame

Für die Abnahme berechnet das Labor je Schadenstyp und Kanal die Längen der Überschneidungen zwischen $D$
und $G$. Der Intervallvergleich misst die Zahl gültiger Originalframes. Die Zeitnachsicht für Klicks aus
LH-FA-143.a gilt ausschließlich dort. Die Zuordnung falscher Klassen erzeugt zugleich einen Fehlalarm in der
gemeldeten und eine Auslassung in der gesuchten Klasse.

```math
\mathrm{TP} =|D\cap G|,\qquad \mathrm{FP}=|D\setminus G|,\qquad \mathrm{FN}=|G\setminus D|
```

```math
F_1 =\frac{2\,\mathrm{TP}}{2\,\mathrm{TP}+\mathrm{FP}+\mathrm{FN}}.
```

Der Prüfer führt die beiden sortierten Intervalllisten mit je einem Cursor zusammen. Für das aktuelle Paar
zählt er die positive Länge zwischen dem größeren Beginn und dem kleineren Ende. Dann rückt der Cursor der
früher endenden Seite vor, bei gleichem Ende rücken beide vor. Die beiden Mengendifferenzen folgen aus den
Gesamtlängen abzüglich der Schnittlänge. Die Auswertung summiert die drei Zähler vor der Berechnung von F1
über alle Kanäle und Testfälle je Schadenstyp. Sie berichtet zusätzlich je Fall und Kanal die Einzelzähler.

| Soll und Meldung auf derselben Spur                              |   TP |   FP |   FN |                    F1 |
| ---------------------------------------------------------------- | ---: | ---: | ---: | --------------------: |
| Soll [100,200), erkannt [100,180)                                |   80 |    0 |   20 |              0,888889 |
| Soll [100,200), erkannt [110,210)                                |   90 |   10 |   10 |                  0,90 |
| Soll [100,200), erkannt [200,300)                                |    0 |  100 |  100 |                     0 |
| Soll links [100,200), erkannt rechts [100,200) über beide Kanäle |    0 |  100 |  100 |                     0 |
| Zwei leere Masken                                                |    0 |    0 |    0 | Ohne positiven Nenner |

Der letzte Fall zählt als geprüfte Negativkontrolle mit separat ausgewiesener Fehlalarmzahl.
Eine Meldung auf einer leeren Sollspur trägt ihre volle Länge zum FP-Zähler bei.
Eine auf zwei Transportblöcke aufgeteilte Detektion [100,128) und [128,200) ergibt nach Vereinigung
genau dieselbe Zählung wie [100,200). Die Abnahme verlangt gemäß LH-FA-144 je Schadensklasse mindestens 0,90.

**Zählprobe mit gleichen Gesamtlängen.** Eine Stereoreferenz markiert links [10,14) und rechts [20,24).
Die Analyse meldet links [10,14) und rechts [21,25). Links entstehen vier Treffer. Rechts gibt es drei
Treffer, eine Auslassung und einen Fehlalarm. Die vereinigten Zähler ergeben $14/(14+1+1)=0{,}875$.
Ein reiner Längenvergleich würde acht gemeldete gegen acht verlorene Frames sehen und den Versatz übersehen.

##### Basislinie für eine bekannte Lücke

Bei Clipping ist $b$ das unveränderte geclippte Signal. Bei einem bekannten Ausfall der Länge $L=b_e-a$
verwendet das Labor den gültigen Frame $a-1$ links und den ersten gültigen Frame $b_e$ rechts.
Die Gewichte folgen der Anzahl der Schritte zwischen diesen beiden beobachteten Punkten.

```math
b[a+j]=x[a-1]+\frac{j+1}{L+1}\left(x[b_e]-x[a-1]\right),\qquad 0\le j\lt L.
```

Mit dem linken Wert 0,1 und dem rechten Wert 0,9 ergeben sich für drei fehlende Frames exakt 0,3, 0,5 und 0,7.
Für einen fehlenden Frame gilt das arithmetische Mittel. Die Basislinie wird nur vom unabhängigen Prüfer
aus der Beobachtung und den vorgegebenen Verlustpositionen gebildet. Bei einem fehlenden Randwert trägt der
Fall den Grund „Basislinie einseitig“. Er gehört in die Randproben. Das Pflichtkorpus aus LH-QA-29 bindet
seine beidseitig prüfbaren Fälle vor dem Lauf. Eine zur Laufzeit verlorene Pflichtreferenz ist ein Prüffehler.

**Verlust an der Abschnittsgrenze.** Bei 48 kHz entspricht eine Lücke [0,48) einer Millisekunde.
Es fehlt der linke Randwert. Die Analyse übernimmt eine bestätigte Meldung mit diesen Grenzen.
Die Referenz gibt für das zweiseitige Verfahren „links fehlt“ aus und setzt die Bearbeitungsmaske auf leer.
Das Labor verbietet einen Zugriff auf den letzten Frame der Aufnahme als vermeintlichen linken Nachbarn.
Spiegelbildlich gilt bei [952,1000) in einem Abschnitt von 1000 Frames „rechts fehlt“.
Ein getrennt beauftragtes einseitiges Modell muss seine Annahme mit einer eigenen Modellkennung ausweisen.

##### Harmonische Fortsetzung für eine freigegebene Maske

Das lokale Profil verarbeitet jede erkannte oder bestätigte Lücke auf dem Quellraster. Die Eingangskopie
ist für alle Schätzungen derselben Revision identisch. Bereits reparierte Werte dürfen keine nachträgliche
Evidenz für einen benachbarten Schaden liefern. Beobachtete Abschnitte und die Freigabemaske liefern alle
fachlichen Eingaben des Modells. Die verdeckte saubere Prüfspur erreicht ausschließlich den Prüfer.

**Kontext auswählen.** Der Dienst verwendet auf jeder Seite die Zeitspanne von bis zu 100 ms neben der
Lücke. Der Abschnittsrand und gemeldete Verlustintervalle begrenzen die Spanne. Weitere durch Clipping oder
Klicks gesperrte Intervalle innerhalb der Spanne beenden sie nicht. Ihre Frames fehlen in Anpassung und
Kontrolle, die gültigen Frames dazwischen behalten ihre Originalposition. Die äußeren 80 % der gültigen
Frames jeder Seite dienen der Anpassung, die inneren 20 % der unabhängigen Kontrolle nahe der Lücke. Die
Zahl der Kontrollframes je Seite wird aufgerundet. Bei weniger als 20 ms Zeitspanne je Seite bleibt das
lokale Referenzmodell unbestimmt. Das Klickprofil aus LH-FA-143.a darf weiterhin seine gesonderte
Interpolation anwenden.

**Modellraum.** Die Tonkandidaten gemäß LH-FA-05.a stammen ausschließlich aus den beiden gültigen Kontexten.
Das Profil prüft bis zu vier Grundtöne. Die gemeinsame Höchstordnung K läuft von eins bis acht, Teiltöne ab
Nyquist entfallen. Je Kandidatenmenge prüft es zusätzlich einen gemeinsamen Frequenzversatz des ersten Grundtons
von −0,5 bis +0,5 Hz in Schritten von 0,05 Hz. Die übrigen Grundtöne folgen im selben Verhältnis. Zusammenfallende
Frequenzen erhalten genau ein Spaltenpaar. Der Plan sortiert nach steigender Frequenz und verwendet für beide
Seiten dieselbe absolute Phase bezogen auf den linken Beginn der Maske. Die konstante Spalte enthält den Offset.

```math
h[n]=d+\sum_{j=1}^{K}\left(
a_j\cos\left(2\pi f_j\frac{n-a}{f_s}\right)
+b_j\sin\left(2\pi f_j\frac{n-a}{f_s}\right)\right).
```

Für jede Kandidatenmenge minimiert die Referenz die Summe der quadratischen Abweichungen auf dem Fitbereich.
Sie löst das System durch QR-Zerlegung mit Spaltenpivotisierung. Bei gleich großen Spaltennormen gewinnt der
kleinere ursprüngliche Spaltenindex. Ein Betrag auf der Diagonalen bis $10^{-10}$ des größten Diagonalbetrags
meldet fehlenden Rang. Die Probe erfordert mindestens doppelt so viele Fitwerte wie freie Koeffizienten.
Eine leere Grundtonmenge liefert im harmonischen Referenzprofil keine sichere Ergänzung.

**Auswahl.** Die Kontrolle berechnet $E$ nach LH-FA-47.a auf beiden zurückgehaltenen Randstücken getrennt.
Das technische Vergleichsprofil fordert je Seite höchstens 0,01 bei positiver Referenzenergie. Für einen
Dropoutkandidaten verbraucht die kurze Vorprüfung die beiden 20-ms-Fenster aus dem Detektor. Die
abschließende Anpassung nutzt die vollständigen verfügbaren Kontexte bis zur Obergrenze. Der Suchraum prüft
jede nichtleere Teilmenge der höchstens vier gebundenen Grundtöne. Das ergibt bei vier unterschiedlichen
Kandidaten 15 Mengen und mit acht Höchstordnungen und 21 Versatzwerten höchstens 2520 Modelle. Eine
kontrollierte Wiederholung verwendet den eingefrorenen Satz. Maßgeblich ist je Modell die schlechtere
Seitenabweichung. In die Auswahl kommen Modelle bis zum Doppelten der kleinsten Abweichung, mindestens
jedoch bis 10⁻⁴. Unter ihnen gewinnt die kleinste Zahl freier Koeffizienten, danach die kleinere Abweichung,
dann die aufsteigende Frequenzfolge. Fehlgeschlagene oder unterbestimmte Modelle melden ihren Grund. Der
blinde Pflichtlauf wertet einen fehlenden Pflichtbefund weiterhin als Fehlschlag.

**Werte übernehmen.** Bei einer Lücke liest der Renderer $h[n]$ an den freigegebenen Positionen.
Falls die rechte oder linke Modellkontrolle scheitert, bleibt die betroffene Stelle unverändert.
Bei positiver Übersteuerung übernimmt er dort das Maximum aus bekanntem Grenzwert und Modellwert, bei
negativer Übersteuerung das Minimum. Die so gewählte Richtung erhält den beobachteten Sättigungsbefund.
Das reine Reparaturprofil lässt den Ursprung und alle übrigen Samples unverändert.
Eine spätere Begrenzung auf das Exportformat wird gesondert nach LH-FA-31.a ausgewiesen.

**Zwei getrennte Nachweise.** Die Prüfung nach LH-QA-72 umfasst je 50 Clipping- und Dropoutvektoren.
Die Prüfung nach LH-QA-29 benötigt zusätzlich die festgelegten identifizierbaren Gruppen mit je 40 Fällen.
Mindestens 32 pro Gruppe erreichen die relative Verbesserung von 30 % im Sollbereich. Der Prüfer weist den
Erhalt außerhalb der Zielbereiche unabhängig nach LH-QA-16 aus. Ein perfektes Maskenergebnis kann mit einer
unbrauchbaren Rekonstruktion zusammenfallen. Der Bericht enthält deshalb beide Urteile und die jeweilige Basis.

**Kontextprobe bei periodischem Clipping.** Ein bei 0,8 des Spitzenwerts geclippter Sinus mit 440 Hz und 48 kHz
behält rund 59 % gültige Frames. Zwischen zwei Übersteuerungen liegen nur etwa 0,67 ms. Die 100 ms breite Spanne
liefert trotzdem rund 2800 gültige Frames je Seite. Die Reparatur bleibt damit möglich.

**Kleine Rechenprobe.** Für eine Sollfolge (0,5 und 0,75) im verlorenen Bereich und eine geclippte
Eingabe (0,5 und 0,5) ist die Basisfehlerenergie 0,0625. Die Ausgabe (0,5 und 0,625) hat den Fehler 0,015625.
Die Verringerung beträgt 75 %. Wird dieselbe Änderung im falschen Kanal ausgeführt, verletzt der Lauf den
Schutzbereich und verfehlt die Freigabe trotz einer rechnerisch plausiblen Teilspur.

##### Kontrolle der Maskenunion

Für Schadensintervalle [2,6) und [4,8) desselben Kanals sind sechs Positionen betroffen. Der Prüfer ordnet
die Schnittmenge [4,6) vor der Reparatur nach folgender Priorität zu: bestätigter Dropout, Clipping, Klick oder
Crackle, unbestätigter Dropoutkandidat. Die höhere Klasse bestimmt das Reparaturverfahren, beide Befunde bleiben
im Bericht. Er bildet den Gesamtfehler über
die Vereinigungsmenge und den Schutzfehler auf ihrem Komplement. Die zwei mehrfach gemeldeten Positionen
zählen je Kanal einmal.

#### LH-FA-145.a — Wind- und Plosivlautreduktion · Kann

##### Klassifikation tieffrequenter Störungen

Das Vergleichsprofil verwendet die Achse des 2048er Hann-Rasters aus LH-FA-142.a. Pro Fenster bestimmt die
Analyse die Leistung von 20 bis unter 180 Hz, die Vergleichsleistung von 180 bis unter 1000 Hz und den
Pegelanstieg gegenüber dem Median der acht vorherigen gültigen Tieftonfenster. Mit dem ersten Kandidatenfenster
friert die Analyse diesen Bezugsmedian ein. Er gilt bis zum Ende des zusammenhängenden Kandidatenlaufs.
Kandidatenfenster gehen in keinen späteren Median ein.

Alle Leistungen stehen in FS². Je Bin gilt $|X[k]|^2/(N\sum_n w[n]^2)$, innere Bins zählen doppelt. Die Summe
über ein Band ist dessen mittlere Leistung im Fenster. Ein Sinus mit Amplitude 0,1 FS bei 100 Hz liefert rund
0,005 FS². Bei fehlender Vorgeschichte meldet
das Modul „Beobachtung zu kurz“. Ein Bereich ohne verwertbare Energie erhält keine positive Störentscheidung.

Ein Kandidat erfordert mindestens 6 dB Tieftonanstieg und mindestens das Vierfache der Vergleichsleistung
bei positiver Tieftonenergie. Die Schwelle bezieht sich bei verschwindender Vorgeschichte auf den gebundenen
Boden $10^{-12}$ FS². Die Auswertung zählt zusammenhängende Kandidatenfenster je Kanal.
Sie prüft die folgenden Gegenhypothesen, bevor sie eine Bearbeitung freigibt.

| Beobachtung                                                                                                               | Entscheidung im technischen Vergleichsprofil                                             |
| ------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| Fortgesetzte stabile Partialspur in der Zielregion mit mindestens drei passenden harmonischen Ordnungen innerhalb 25 Cent | Das belegte Nutzband schützen. Bei untrennbarer Konkurrenz den Befund unbestimmt lassen. |
| Ein bis acht Kandidatenfenster mit folgendem Sprachabschnitt                                                              | Plosivkandidat mit markiertem Einsatz und Ende                                           |
| Mindestens neun Kandidatenfenster mit breit verteilter, wechselnder Tieftonenergie                                        | Windkandidat mit ausgewiesener Stütze                                                    |
| Mehrdeutige Zuordnung zwischen Nutzbass und Luftstrom                                                                     | Unbestimmt melden und den betroffenen Bereich durchreichen                               |

Die Sprachprobe verlangt innerhalb der folgenden zehn Fenster ein aktives, identifizierbares Sprachsegment
der gebundenen Sprachspur. Die Windprobe verlangt in mindestens der Hälfte der Kandidatenfenster mindestens
drei Tieftonbins mit mindestens einem Zehntel der jeweiligen maximalen Tieftonleistung. Der stärkste Bin
muss über den Verlauf mindestens einmal wechseln. Fehlt die nötige Evidenz, bleibt das Urteil unbestimmt.
Bei gemeinsamem Befund mehrerer Kanäle führt der Stereopfad die stärkste freigegebene gemeinsame Absenkung
unter Beachtung der Schutzbänder beider Kanäle aus.

**Verstärkung.** Das Referenzprofil setzt in freigegebenen Tieftonbins die gewünschte Absenkung auf den
gemessenen positiven Anstieg, begrenzt auf 12 dB. Bei einer Folge aus $L$ freigegebenen Fenstern und
nullbasiertem Index $j$ skaliert das Profil die Absenkung mit dem Faktor
$\min(1,(j+1)/2,(L-j)/2)$. Die Umrechnung einer Absenkung $a$ in dB ergibt $10^{-a/20}$.
Die übrigen Bins behalten Gain eins. Der Renderer verwendet die ursprüngliche Phase und die normierte
Überlappungsaddition aus LH-FA-90.a. Ungültige Bandgrenzen und inkonsistente Masken scheitern vor Verarbeitung.

##### Störenergie beim zeitvariablen Eingriff

Für die unabhängige Gegenrechnung schreibt der Dienst ausschließlich die bereits aus der Mischung bestimmte
Gainfolge mit Raster und Randregel fest. Das Messlabor wendet diese unveränderte Folge $F_x$ auf die
isolierte Störspur $d$ und die Nutzspur $s$ an. Die getrennten Prüfpfade verwenden denselben Zeitursprung,
dieselbe Latenz und leere Anfangspuffer. Die Klassifikation läuft ausschließlich auf der Mischung $x=s+d$.

```math
A_d=10\log_{10}\left(\frac{\|d\|^2}{\|F_x(d)\|^2}\right),\qquad
\Delta_{\mathrm{Nutz}}=\mathrm{SI\text{-}SDR}(s,y)-\mathrm{SI\text{-}SDR}(s,x).
```

Die erste Größe misst die tatsächliche Absenkung der Störspur. Die zweite vergleicht die gesamte Ausgabe
mit dem unveränderten Nutzsignal nach LH-FA-140.a. Der Prüfer kontrolliert zusätzlich die Zerlegung
$y=F_x(s)+F_x(d)$ innerhalb der Rechentoleranz aus LH-QA-16. Bei einer nichtlinearen Zusatzstufe benötigt
dieser Vergleich ein unabhängig vereinbartes Prüfprofil. Das lineare Kontrollprofil sperrt diese Stufe.

Eine Halbierung der Störamplitude senkt die Energie auf ein Viertel und ergibt rund 6,0206 dB.
Eine gleichzeitige Halbierung der gesamten Mischung lässt deren SI-SDR unverändert. Damit besteht dieser
Kontrollfall die erste Grenze und verfehlt das zweite Ziel. Die Abnahme verlangt beide Mediane von
mindestens 6 dB und mindestens 2 dB gemäß LH-FA-145. Das Labor protokolliert die beiden Falllisten getrennt.

##### Bandgrenzen auf dem Raster

Mit 48 kHz und 2048 Punkten beträgt die Schrittweite 23,4375 Hz. Im Profil mit Zuordnung über die Binmitte
umfasst das untere Band die Bins 1 bis 7 und das Vergleichsband 8 bis 42. Bin 43 liegt bei 1007,8125 Hz und
bleibt außerhalb. Eine Leistungserhöhung um Faktor vier entspricht rund 6,0206 dB. Beide Detektorbedingungen
erhalten eigene Messwerte.

#### LH-FA-146.a — Bandbreiten- und Quantisierungsrauschrekonstruktion · Kann

Der Restaurierungsauftrag bindet die Eingabe, die beobachteten Einschränkungen und die geforderte
Zielrepräsentation vor der Modellwahl. Das Vergleichsprofil prüft die beiden folgenden Modi getrennt.

##### Beobachtetes Band und modellierte Ergänzung

Das Bandprofil bindet Eingaberate, Zielrate, letzte gesicherte Frequenz, Beginn des Ergänzungsbands und
obere Zielgrenze. Die Planung verlangt positive endliche Raten, eine beobachtete Obergrenze bis zur
Eingangsnyquistfrequenz und ein nichtleeres Ergänzungsband unter der Zielnyquistfrequenz. Ein unerfüllbares
Profil ergibt SPEC-011. Die Auswertung gleicht die Basislinie einmal gemäß LH-FA-95.a auf die Zielrate ab.

Das Labor bindet für die Bandergänzung zwei disjunkte Mengen von DFT-Stützstellen $O$ und $T$ für Original und Ergänzung
einschließlich der Spiegelbins. Die Messung arbeitet auf einem zugeschnittenen Prüfabschnitt mit gemeinsamem
Raster. Der Dienst übernimmt in $O$ die Koeffizienten der unveränderten, laufzeitkompensierten Basislinie.
Im Übergangsbereich verbleibt die Basislinie. Eine modellierte Ergänzung in $T$ erhält eine eigene Spurenkennung,
Modellannahme und Gültigkeitsmaske. Die reelle Rücktransformation erhält die konjugierte Symmetrie.

**Identifizierbare Fortsetzung.** Der technische Vergleichsfall verwendet aus LH-FA-97.a mindestens drei
bestätigte aufeinanderfolgende Partialordnungen derselben Grundspur in drei benachbarten gültigen Fenstern.
Eine lineare Anpassung der logarithmischen Amplitude an die Partialordnung schätzt die spektrale Neigung.
Die Fortsetzung nutzt die nächste ganzzahlige Ordnung im Zielband mit fortgeführter Phase des gebundenen
Quellmodells. Ein fehlender Phasenbezug, konkurrierende Grundtöne oder eine positive unbeschränkte Pegelneigung
sperren die automatische Fortsetzung. Die Ausgabe behält dann die Basislinie und weist fehlende Evidenz aus.
Bei tatsächlich gelieferter Ergänzung bleibt die Kennzeichnung „modelliert“ auch nach bestandenem Sollvergleich.

Für eine Bandmenge $U$ bezeichnet $P_U$ den Projekteur, der alle übrigen Koeffizienten auf null setzt
und anschließend mit der vorgegebenen inversen DFT zurückkehrt. Das Labor vergleicht das ergänzte Band mit
der sauberen Sollspur $s$ und das Originalband mit der ausgerichteten Basislinie $b$.

```math
E_T(v) =\frac{\|P_T(v-s)\|^2}{\|P_T s\|^2}
```

```math
E_O(y) =\frac{\|P_O(y-b)\|^2}{\|P_O b\|^2}
```

Die Zielverbesserung verlangt $E_T(y)\le0{,}7 E_T(b)$, die Erhaltung des Originalbands $E_O(y)\le0{,}01$.
Bei verschwindender Bezugsenergie meldet der Prüfer den fehlenden normierten Wert und die absolute
Fehlerenergie. Das Testmanifest bindet die positiven Fälle mit auswertbaren Nennern vor der Bewertung.
Bei Zielbandfehler 0,8 vor und 0,56 nach dem Eingriff ist die 30-%-Grenze erreicht.
Eine gleichzeitige Originalbandabweichung 0,011 verletzt trotzdem den Schutzvertrag.

Der Auftrag bindet die Partialidentität und das verwendete Startfenster. Bei den Ordnungen eins, zwei und
drei mit den linearen Beträgen 0,8, 0,4 und 0,2 ergibt die logarithmische Gerade für Ordnung vier den
Betrag 0,1. Die Ergänzung ist nur bei belegtem Phasenbezug und gültigem Zielband zulässig.
Für identische Eingabe und Profil darf eine andere Blockteilung den Startzeitpunkt der Ergänzung nicht ändern.

##### Quantisierungszellen und Rückkodierung

Der Auftrag bindet bekannte Schrittweite $\Delta>0$, Nullpunkt, Rundungsart, Sättigung und Codebereich.
Im linearen Vergleichsprofil ist der Nullpunkt null. Ein Code $q$ bezeichnet den rekonstruierten
Pegel $q\Delta$. Die Rekonstruktion einer gültigen Beobachtung liegt innerhalb der Menge aller Eingaben,
die derselbe Quantisierer wieder auf $q$ abbildet.

```math
I_q=\lbrace u:\;\mathrm{clip}\left(R(u/\Delta),q_{\min},q_{\max}\right)=q\rbrace.
```

$R$ ist die ausdrücklich gebundene Rundungsregel des Quellformats.
Bei nächster Rundung mit Gleichstand zur geraden Zahl gehören beide halben Stufen zur geraden Zelle.
Bei einem ungeraden inneren Code sind beide Grenzen offen. Der Kontrollfall mit $\Delta=0{,}125$
verwendet folgende Intervallgrenzen.

| Code | Rekonstruktionswert | Zulässige Werte vor erneuter Quantisierung          |
| ---: | ------------------: | --------------------------------------------------- |
|    2 |                0,25 | [0,1875 bis 0,3125] einschließlich beider Grenzen   |
|    3 |               0,375 | Größer als 0,3125 und kleiner als 0,4375            |
|   −2 |               −0,25 | [−0,3125 bis −0,1875] einschließlich beider Grenzen |

Bei Abschneiden gegen null umfasst ein positiver innerer Code das Intervall $[q\Delta,(q+1)\Delta)$,
ein negativer das Intervall $((q-1)\Delta,q\Delta]$ und der Nullcode $(-\Delta,\Delta)$.
Bei saturierendem Export erweitert die vorgeschriebene Begrenzung die äußerste Zelle in Übersteuerungsrichtung
bis zur zulässigen Eingabegrenze des Profils. Der Bericht weist die Sättigungsrichtung separat aus.
Eine unbekannte Ditherfolge macht die ursprüngliche Zellzugehörigkeit unsicher. Ein dokumentierter additiver
Ditherwert verschiebt die zulässige Zelle je Frame vor der Rückrechnung um seinen negativen Wert.

Für eine reine Quantisierungsprobe mit unveränderter Rate legt das Manifest Auswerteband und Schutzband
auf demselben Quellraster fest. Das Ziel umfasst die vorab als betroffen ausgewiesenen Frequenzpositionen.
Auch bei voller Quellbandbreite bleibt der Originalbandvergleich gültig. Das Schutzband darf hier das Ziel
überlappen. Die disjunkten Bandmengen für eine Bandergänzung gelten ausschließlich im Ergänzungsmodus.
Eine Quantisierungsprobe ohne ausgewiesenes Erhaltungsband scheitert vor dem Rendern mit SPEC-011.

Die Schätzung startet mit dem unabhängig angepassten Verlauf aus LH-FA-144.a und beschränkt jeden Vorschlag
auf seine Zelle. An einer offenen Grenze wählt sie den ersten darstellbaren Wert des Ausgabeprofils in Richtung
Zellmitte und prüft die erneute Kodierung. Gibt es keinen gültigen Ersatz, bleibt der beobachtete Code erhalten.
Das Vergleichsprofil misst bei Quantisierung den Zielbandfehler gegen die unverändert dekodierte Eingabe
als Basis und separat die Abweichung im vereinbarten Erhaltungsband. Bei einer gleichzeitigen Bandergänzung
werden beide Prüfungen nach der letzten Projektion nochmals ausgeführt.
Für die gelieferten Fälle gilt LH-QA-72 mit 60 Vergleichen und mindestens 45 erfolgreichen Verbesserungen
bei 60 identifizierbaren Fällen. Die Prüfung der Originalbandgrenze erfolgt für jeden gültigen Pflichtfall.

##### Trennung der Bewertungsbänder

Die Gegenprobe stellt beide Render auf dasselbe Zielraster und bestimmt die Summen der Fehlerquadrate je
vorab markiertem Band getrennt. Bei Basisfehler 0,5 und Modellfehler 0,35 im Zielband beträgt die
Verbesserung 30 %. Ein zusätzlicher Fehler im gesicherten Band wird gegen dessen eigene Schutzgrenze geprüft.
Eine nachträgliche Verschiebung der Bandkante erzeugt einen neuen Vergleich.

Im Kontrollprofil mit direkter spektraler Ergänzung wählt der Plan für jeden Zielbin die vorab gebundene
niedrigere Stützfrequenz und skaliert deren Betrag mit dem Sollverhältnis aus dem Modell. Er multipliziert
die fortgesetzte Phase im gebundenen harmonischen Pfad mit der ganzzahligen Ordnung. Bei ausbleibender
Anregung entfällt diese Hypothese. Eine bekannte Quantisierungszelle prüft er nach jeder Revision durch
erneute Kodierung.

#### LH-FA-147.a — Verzerrungs-, Intermodulations- und Signalqualitätsmessung · Muss

##### Messprofil für kohärente Ein- und Zweitonfälle

Der Auftrag bindet vor der Anregung Messrate, Einschwingzeit, Kanal, Fenster, gültigen Abschnitt,
Grundfrequenzen, Bezugspegel, zulässige Frequenzprodukte und die Untergrenze der Anregung.
Der technische Kontrolllauf `quality-48-v1` verwendet 48 000 Hz und genau 48 000 gültige Frames je Kanal
nach der deklarierten Einschwingstrecke. Für die analytischen Vektoren startet die Messung direkt bei Frame null.
Die Gewichtung ist rechteckig, die Binweite beträgt 1 Hz. Die Auswertung reicht von 20 Hz bis 20 000 Hz
einschließlich. DC, der Nyquistwert und alle außerhalb liegenden Linien erhalten eigene Diagnosefelder.

Das Einzeltongitter verlangt eine Grundfrequenz von 1000 Hz. Das Pflichtprofil der Kontrollrechnung bindet die Ordnungen
zwei bis einschließlich 20. Das Zweitongitter verwendet 5000 und 7000 Hz.
Der Zweitonlauf verwendet folgende vorab festgelegten Mischprodukte mit tatsächlichen positiven Frequenzen.

| Herkunft                                   | Frequenz im Kontrollprofil |   Bin |
| ------------------------------------------ | -------------------------: | ----: |
| Differenz der Träger                       |                    2000 Hz |  2000 |
| Summe der Träger                           |                  12 000 Hz | 12000 |
| Zweimal unterer Träger minus oberer Träger |                    3000 Hz |  3000 |
| Zweimal oberer Träger minus unterer Träger |                    9000 Hz |  9000 |

Ein eigenes Profil darf weitere explizit deklarierte Ordnungen und andere Testpaare verwenden.
Der Planer bildet alle angeforderten Frequenzen vor der Messung aus den ursprünglichen Frequenzen.
Die Prüfung gegen SPEC-049 erfolgt vor Rundung, Spiegelung oder Reduktion auf ein DFT-Raster.
Sie verhindert damit eine nachträgliche Umdeutung einer Nyquistverletzung als gültigen Mischton.

**Kollisionen.** Die Planung bildet für jeden Ausgangskanal getrennte Mengen für Grundtöne, Harmonische,
ausgewählte Mischprodukte und übrige Messbins. Identische algebraische Produkte mit identischem Betrag
belegen genau einen Bin. Der Bericht hält alle verursachenden Ordnungen in dessen Herkunftsliste fest.
Bei Überlappung eines angeforderten Mischprodukts mit einem Grundton oder einer reinen Harmonischen scheitert
das betreffende Prüfprofil mit SPEC-011. Das Profil 1000 und 2000 Hz mit Differenzmessung erzeugt beispielsweise
wieder 1000 Hz und kann den gesuchten Anteil im Referenzpfad nicht isolieren.

**Rastertreue.** Die Sollposition N · f / fₛ jeder Pflichtlinie muss im kohärenten Profil eine ganze Zahl sein.
Eine angeforderte Linie bei 1000,5 Hz auf dem 1-Hz-Raster scheitert vor dem Lauf. Für fremde Messdaten meldet
der Prüfer die fehlende Synchronität als „Profil nicht anwendbar“, falls der gemeinsame Zeitbezug fehlt.
Eine getrennte nichtkohärente Messung dokumentiert ihr eigenes Verfahren, ihre Bandintegration und Kalibrierung.
Die Abnahme hält diese Fälle von den analytischen Kontrollwerten auseinander.

##### Einseitige RMS-Leistung und Pegelbezug

Der Prüfer verarbeitet exakt den gültigen Messabschnitt mit der Vorwärts-DFT aus LH-FA-90.a.
Der Koeffizient X[k] enthält die unskalierte komplexe Summe. Für die einseitige Energie je Bin gilt

| Position                          | Leistung P[k]                                       |
| --------------------------------- | --------------------------------------------------- |
| DC und bei geradem N auch Nyquist | Betrag von X[k] zum Quadrat geteilt durch N²        |
| Innere Bins mit 0 < 2k < N        | Zweifaches Betragsquadrat von X[k] geteilt durch N² |

Bei einem Sinus mit Spitzenamplitude 0,4 FS in einem inneren Bin entstehen Leistung 0,08 FS² und
RMS 0,4 / √2 FS. Der Faktor zwei ergänzt den konjugierten Anteil in der Leistung.
Die komplexen Spektralwerte bleiben für die Kontrolle erhalten. Eine zusätzliche Verdopplung der Amplitude
würde das Leistungsmaß verfälschen.

Für eine Menge U einseitiger Bins bildet das Labor den Gesamt-RMS A(U). Die vollständige Summe
aller einseitigen Leistungen stimmt gemäß Parseval mit dem quadratischen Zeitmittel des Messblocks überein.

- **A(U)** = √(Summe der Leistungen P[k] aller Bins in U)
- **Parseval-Probe** für N Samples mit Indizes 0 bis N − 1 ergibt Σ P[k] über alle einseitigen Bins = Σ x[n]² / N.

Die Gegenprüfung vergleicht den Zeitpfad vor Abzug des DC-Anteils mit dem gesamten Halbspektrum.
Das Messband B für die Verzerrungsquotienten schließt DC aus. Die Messbank protokolliert je Kanal
Fensterbeginn, längenbezogene Skalierung, tatsächliche Trägerbins und die in die Summe eingehenden Positionen.

##### THD, THD+N und IMD

Im Einzeltonfall bezeichnet F den Grundtonbin als Menge und H die Menge der gültigen Harmonischen
ab Ordnung zwei. Im Zweitonfall enthält F₂ beide Träger und I die ausgewählten eindeutigen Mischprodukte.
Die drei Kennzahlen sind lineare Verhältnisse der jeweiligen RMS-Werte.

**THD** = A(H) / A(F)

**THD+N** = A(B ohne F) / A(F)

**IMD** = A(I) / A(F₂)

Die Harmonischen verbleiben in THD+N. Der reine Rauschvergleich des Eintonprofils entfernt zusätzlich
die harmonischen Bins. Die IMD-Referenz nutzt die gemeinsame RMS-Energie beider Träger. Ein arithmetisches
Mittel der Trägeramplituden würde die Paarmessung anders skalieren.
Die Summe der Produktschwingungen wird je Stützstelle vor der Leistungsbildung als tatsächlicher Messwert erfasst.

Für ein lineares Verhältnis q > 0 berechnet das Labor den Prozentwert und den Pegel in dB gemäß LH-FA-147.

**Prozentwert** = 100 · q

**Pegel in dB** = 20 · log₁₀(q)

Die zulässige Abweichung beträgt 0,5 Prozentpunkte.

**Abnahmegrenze** für den Betrag der Differenz zwischen Ist- und Sollquotient ≤ 0,005.

Bei 5 % Soll sind 5,5 % noch zulässig. Bei 5,51 % ist die
Grenze überschritten. Der Vergleich benutzt den linearen Wert vor jeder Anzeigeformatierung.
Ein gültiger Quotient null bleibt numerisch null. Sein Logpegel erhält einen fehlenden Zahlenwert und
den Grund „Verhältnis null“. Für eine unbestimmte Messung fehlen beide Zahlen mit dem jeweiligen Grund.

| Fall mit gültiger Konfiguration                                       | Ergebnis je betroffener Größe                                           |
| --------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| Leerer gültiger Ausschnitt                                            | Keine Messframes und kein Quotient                                      |
| Digitale Stille mit gültiger Länge                                    | DC und Peak null, Clippingzahl null, Quotienten unbestimmt wegen Stille |
| Nur ein konstanter Offset                                             | DC messbar, Wechselanteil fehlt, Quotienten unbestimmt                  |
| Aktives Signal ohne hinreichenden Grundton                            | Unbestimmt wegen fehlender Anregung trotz messbarem Peak                |
| Nur einer der beiden Pflichtträger über dem Messboden                 | IMD unbestimmt mit Kennung des fehlenden Trägers                        |
| Gültiger Träger und Energie null an sämtlichen Sollprodukten          | Linearer Quotient null bei konfigurierten, gemessenen Produktpositionen |
| Bekannte Kollision einer Pflichtlinie mit einer Aliaslinie im Eingang | Betroffene Zuordnung unbestimmt mit beiden Ursprungsfrequenzen          |

Der technische Kontrolllauf verlangt je benötigtem Träger einen RMS größer als 0,00000001 FS.
Exakt null und positive Werte bis einschließlich dieser Grenze erhalten unterscheidbare Ursachen.
Bei Stereo bewertet das Labor beide Kanäle einzeln. Der Test eines stummen rechten Kanals darf weder den
linken Kanal ungültig machen noch einen gemessenen Nullquotienten auf dem rechten Kanal erzeugen.

##### DC, Samplepeak, Clippingquote und Quantisierung

Der Prüfer wertet die nativen gültigen PCM-Werte vor Filterung, DC-Abzug, Resampling und Export aus.
Bei B-Bit-Integer-PCM gelten die beiden tatsächlichen Endcodes. Bei normalisiertem Float-PCM verwendet
das digitale Testprofil den vereinbarten Betrag eins einschließlich und zählt Werte darüber ebenfalls.
Die Quote verwendet als Nenner die Zahl aller gültigen Samples des betreffenden Kanals.

Für die N gültigen Samples mit Index n von 0 bis N − 1 gelten folgende Rechenregeln.
Die Funktion I(v) liefert 1, wenn v den unteren Anschlag erreicht oder unterschreitet oder den oberen
Anschlag erreicht oder überschreitet. Für alle Werte dazwischen liefert sie 0.

| Messgröße         | Berechnung je Kanal              |
| ----------------- | -------------------------------- |
| Gleichanteil (DC) | Summe aller x[n] geteilt durch N |
| Samplepeak        | Größter Betrag aller x[n]        |
| Clippingzahl C    | Summe aller I(x[n])              |
| Clippingquote     | C / N                            |

Bei N = 0 gilt der Status „Keine Messframes“. Der Bericht enthält positive und negative Zähler,
ihre Summe und die Zahl der zusammenhängenden Läufe je Polarität.
Der interpolierte True Peak läuft als getrennte Messung gemäß LH-FA-137.a.

| Digitaler Vektor                                  | Erwartete Auswertung vor Formatkonvertierung                                                  |
| ------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| Float (−1, −0,5, 0, 0,5, 1)                       | DC null, Peak eins, zwei Grenztreffer in fünf Frames und Quote 40 %                           |
| Float (1, 1, 0, −1)                               | Zwei obere und ein unterer Treffer, zwei Läufe, DC 0,25 und Quote 75 %                        |
| PCM16 mit Codes (−32768, −32767, 0, 32766, 32767) | Je ein unterer und oberer Treffer. Positiver Spitzenwert 32767/32768 FS, absoluter Peak eins. |
| Float (0,25, 0,25, 0,25, 0,25)                    | DC 0,25 und Peak 0,25, kein Treffer und kein verwertbarer Grundton                            |

Ein Rastertreffer allein liefert die digitale Zählung. Der Nachweis einer verlorenen Signalspitze folgt
dem getrennten Ursachenvertrag aus LH-FA-144.a. Bei bekannten Integercodes nennt die Ausgabe die Bittiefe,
Schrittweite, belegten Codes und den Anteil an den verfügbaren Codes. Bei 16 Bit ergeben fünf verschiedene
Codes eine Belegung von 5/65536. Das Quantisierungsfehler-RMS setzt einen bekannten unquantisierten Bezug voraus.
Ein Floatblock ohne Metadaten über vorherige Wandlungen liefert keine gesicherte ursprüngliche Bittiefe.

**Rauschboden.** Im Eintonprofil ist die Restmenge U das Messband B ohne Grundton und Harmonische.
Das Labor berichtet den Gesamt-RMS A(U) in FS sowie die mittlere spektrale Leistungsdichte für das
Rechteckfenster mit Binbreite Δf = fₛ / N.

| Größe                              | Rechenweg                                                    |
| ---------------------------------- | ------------------------------------------------------------ |
| Restleistung                       | Summe der Leistungen P[k] aller Bins in U                    |
| Ausgewertete Bandbreite            | Anzahl der Bins in U mal Δf                                  |
| Mittlere spektrale Leistungsdichte | Restleistung geteilt durch ausgewertete Bandbreite in FS²/Hz |

Der Zweitonpfad entfernt zusätzlich beide Träger, die reinen Harmonischen im Auswerteband und alle deklarierten
Mischprodukte. Der Bericht nennt die ausgeschlossenen Linien und die verbleibende Bandbreite.
Ein leerer Messbereich führt zum Status „kein auswertbares Restband“. Die physikalische Ausgabe setzt eine
freigegebene Kalibrierung aus LH-FA-155.a voraus. Ohne sie bleiben die Pegel auf FS bezogen.

##### Unabhängige Sollwerte für Verzerrungsmessungen

**Einzelton mit separater Störlinie.** Der Sollrechner bindet die folgenden Spitzenamplituden je Kanal in FS.
Jede Linie startet bei Phase null als Kosinus gemäß der Referenzzeitbasis. Die gemeinsame Länge von einer
Sekunde hält alle aufgeführten Komponenten exakt auf dem Raster.

| Frequenz | Spitzenamplitude | Zuordnung                               |
| -------: | ---------------: | --------------------------------------- |
|  1000 Hz |              0,4 | Grundton                                |
|  2000 Hz |            0,012 | Zweite Harmonische                      |
|  3000 Hz |            0,016 | Dritte Harmonische                      |
|  3750 Hz |            0,015 | Nicht harmonische Störlinie im Restband |

| Messgröße | Rechnung                          | Linearer Sollwert |
| --------- | --------------------------------- | ----------------- |
| THD       | √(0,012² + 0,016²) / 0,4          | 0,05              |
| THD+N     | √(0,012² + 0,016² + 0,015²) / 0,4 | 0,0625            |

Die Sollwerte betragen 5 % und 6,25 % oder rund −26,0206 dB und −24,0824 dB.
Der gemeinsame RMS-Faktor kürzt sich. Der Samplepeak beträgt 0,443 FS bei Frame null.
Das Restband nach Abzug der gesamten harmonischen Reihe besitzt die Leistung 0,015² / 2 = 0,0001125 FS².
Beim Kontrolllauf ohne die Linie bei 3750 Hz bleiben beide Verzerrungsquotienten gleich 5 %.

**Zweiton mit bekannten Mischprodukten.** Für 5000 und 7000 Hz verwendet das Messlabor die
Spitzenamplituden 0,3 und 0,4 FS. Die beobachteten Mischprodukte bei 3000 und 9000 Hz besitzen
Spitzenamplituden 0,003 und 0,004 FS. Die übrigen Sollprodukte bei 2000 und 12 000 Hz sind exakt null.

**IMD** = √(0,003² + 0,004²) / √(0,3² + 0,4²) = 0,005 / 0,5 = 0,01.

Damit sind 1 % oder −40 dB zu erwarten. Eine zusätzliche, für dieses Profil nicht ausgewählte Störlinie bei
3500 Hz verändert den Restpegel des Zweitonfalls. Der IMD-Zähler bleibt hier
unverändert. Zwei verschiedene Bezeichnungen für dasselbe physische Produkt dürfen den Sollwert nicht erhöhen.

##### Grenzproben zur Produktplanung und Energieerhaltung

Die Pflichtprobe mit Trägern bei 9000 und 16 000 Hz und einem angeforderten Summenprodukt erzeugt 25 000 Hz.
Bei 48 kHz überschreitet das Produkt die Nyquistgrenze. Ein nachträgliches Spiegeln auf 23 000 Hz würde
die Profilverletzung verdecken. Der Prüfer erwartet SPEC-011 vor dem ersten Zugriff auf die Quelle.
Eine getrennte Probe verwendet 5000 und 7000 Hz bei ansonsten unverändertem Raster. Die vier aktiven
Produktpositionen sind 2000, 3000, 9000 und 12 000 Hz. Die reine zweite Harmonische bei 10 000 Hz darf den
IMD-Zähler auch bei positivem Pegel nicht erhöhen.

Die Energiegegenprobe rechnet für die oben angegebenen Anregungen die erwarteten Quadratsummen aus den
Linienamplituden bei orthogonalen Binpositionen. Die Blockaufteilungen mit 128, 1024 und 8192 Frames
einschließlich Rest müssen denselben zusammenhängenden DFT-Ausschnitt bilden.

| Probe ohne zusätzliche Störlinien außer den vorgegebenen | Grundenergie je Frame in FS² | Gesamtenergie je Frame in FS² | Samplepeak bei gemeinsamer Kosinusphase null |
| -------------------------------------------------------- | ---------------------------: | ----------------------------: | -------------------------------------------: |
| Einzelträger mit zwei Harmonischen und Restlinie         |                         0,08 |                     0,0803125 |                                     0,443 FS |
| Trägerpaar mit den zwei aktiven IM-Produkten             |                        0,125 |                     0,1250125 |                                     0,707 FS |

Die gemeinsame Kosinusphase liefert den Sollpeak bereits am ersten Frame.
Zusätzlich zum Energienachweis prüft das Labor die exakte Anzahl gültiger Frames.
Eine Verkürzung um einen Frame zerstört die Rasterbindung. Der Lauf meldet einen unvollständigen Messabschnitt,
selbst wenn die aufgefüllte Folge fachlich plausible Prozentwerte ergeben würde.

##### Fallmanifest und Abnahme für den gesamten Abschnitt

Das Messlabor trennt je Fall die sichtbaren Eingabedaten von den verschlossenen Bewertungsdaten.
Die Sollwerte stammen aus unabhängigen Rechenwegen. Eine Wiederholung mit anderer Blockteilung verändert
die Menge der gültigen Beobachtungen und die Zuordnung auf der Originalzeitachse nicht.
Die folgenden Zahlen gelten je Fallgruppe. Je Priorität gilt das Lieferprofil aus LH-FA-03.a.

| Anforderung | Prüfgruppe                                                                   | Entscheidung                                                                                      |
| ----------- | ---------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| LH-FA-142   | Mindestens 60 positive Prüfungen und 20 weitere Negativ- oder Zweifelsfälle  | SNR-Median, Brummenergie und Nichtzielpegel einzeln ausweisen                                     |
| LH-FA-143   | Mindestens 60 positive Prüfungen und 20 weitere Negativ- oder Zweifelsfälle  | Ereignis-F1 sowie bei 60 Pflichtfällen mindestens 48 Fälle mit halbierter Fehlerenergie           |
| LH-FA-144   | Je 50 Vektoren zur Detektion und die identifizierbaren Gruppen nach LH-QA-29 | Beide Maskenquoten, beide Verbesserungsquoten und Schutzbereich getrennt bestehen                 |
| LH-FA-145   | Mindestens 60 positive Prüfungen und 20 weitere Negativ- oder Zweifelsfälle  | Störabsenkung und SI-SDR-Gewinn mit separatem Median                                              |
| LH-FA-146   | Bei Lieferung 60 Fälle mit Original- und Zielbandvergleich                   | Bei 60 identifizierbaren Fällen mindestens 45 Erfolge und Einhaltung der Erhaltungsgrenze         |
| LH-FA-147   | Mindestens 40 Verzerrungs- und Intermodulationsmessungen                     | Je gültigem Quotienten höchstens 0,5 Prozentpunkte Fehler sowie exakte Peak- und Grenzwertzählung |

**Zähler und Status.** Die Planung friert je Gruppe positive Fälle, Mehrdeutigkeiten, Gültigkeitsbedingungen
und Bezugsintervalle vor dem ersten Lauf ein. Die Pflichtfälle bleiben bei fehlender Ausgabe im Nenner.
Für eine geordnete Liste gültiger dB-Werte verwendet der Prüfer bei gerader Zahl das arithmetische Mittel
beider mittlerer dB-Werte. Die Auswertung führt Grenzwerte als eigene Zustände gemäß LH-FA-140.a.
Für die Medianentscheidung besetzt ein fehlgeschlagener positiver Pflichtfall einen Rang unterhalb aller
erfolgreichen Messwerte. Ist eine mittlere Position wegen eines technischen Fehlers unbesetzt oder eine
Differenz unbestimmt, fehlt der positive Nachweis. Das Protokoll weist die Ursache und die Zähler aus.

**Wiederholung bei Blockteilung.** Die Referenz bindet pro Störklasse mindestens einen Fall unmittelbar
auf einer Blockgrenze und einen weiteren Fall über mehrere Blöcke. Der Vergleich variiert die Übergabegröße
bei identischer Originalachse. Für einen markierten Bereich [127,130) mit 128 Frames pro Block enthält der
erste Block ein betroffenes Sample und der zweite zwei. Der Bericht weist einen zusammenhängenden Befund aus.
Für 48 000 Frames endet der Messabschnitt bei 128er-Übergabe nach 375 vollen Blöcken, bei 1024er-Übergabe
nach 46 vollen Blöcken und 896 Restframes sowie bei 8192er-Übergabe nach fünf Blöcken und 7040 Restframes.
Ein ausstehendes Restfenster erhält vor Abschluss seine ursprüngliche Länge.

**Berichtsfelder.** Neben SPEC-003 enthält der Laborauftrag Fallkennung und Profilversion, Quell- und
Sollfingerabdruck, Kanal, betroffene Abschnitte, Bewertungsbereich, Maskenherkunft, bekannte Laufzeit,
Zähler und Nenner, Rohwerte, Einheiten, Schwelle und Einzelentscheidung. Die Auswertung führt
Schätzergebnis, Berechtigung zur Änderung und fachlichen Abnahmeentscheid separat.
Eine unzulässige Eingabe und eine gültige Beobachtung mit unzureichender Anregung erzeugen unterschiedliche
Ausführungszustände gemäß SPEC-049. Diagnosen im regulären Betrieb enthalten ausschließlich die freigegebenen
Metadaten gemäß SPEC-017.

##### Energie des Restbands

Für die isolierte Störlinie mit Leistung 0,0001125 FS² und eine Prüfmaske mit 4500 verbleibenden Bins bei 1
Hz je Bin beträgt die Dichte 0,0001125 / 4500 = 0,000000025 FS²/Hz. Der Gesamt-RMS beträgt √0,0001125 ≈
0,0106066 FS. Der Prüfer entfernt für diese Maskenprobe jede ausgeschlossene Position genau einmal.

### Betrieb und Messlabor

#### LH-FA-148.a — Multi-Rate-DSP-Verarbeitung · Muss

Ein Ratenübergang führt Eingabe- und Ausgaberate, Restphase, Filterhistorie und Laufzeit. Für einen externen
Block bestimmt die Differenz der umgerechneten absoluten End- und Startpositionen die interne Länge.
Steuersignale verwenden die deklarierte Halte- oder Interpolationsregel. Gleiche Raten umgehen den
Konverter. Ein Ratenwechsel ohne passenden Übergang macht den Plan ungültig.

Im 48-kHz-Pfad entspricht der Steuerzeitpunkt Frame 144 exakt dem Frame 48 im 16-kHz-Zweig. Der Umsetzer
meldet seinen Laufzeitbeitrag getrennt. Der Impulstest vergleicht die kompensierte Position nach Rückkehr
zur externen Rate. Die Aufteilung auf wechselnde Blöcke ändert diesen Bezug nicht.

##### Restphasenzähler

Für das gekürzte Verhältnis p / q aus Zielrate und Quellrate verwendet der Plan die Rundung
aus LH-FA-95.a. Der Zusatz h ist abgerundet(q / 2). Zu Beginn des Intervalls
an der absoluten Eingabegrenze a gilt folgende ganzzahlige Rechnung.

| Schritt | Referenzrechnung |
|---|---|
| Startposition im Ziel | B(a) = abgerundet((a · p + h) / q) |
| Anfangsrest | r = a · p + h − B(a) · q |
| Zwischenwert für N Frames | z = r + N · p |
| Neue Frames | K = abgerundet(z / q) |
| Folgerest | r′ = z − K · q |
| Kontrollgleichung | K = B(a + N) − B(a) |

Die Summe B(a) · q + r ist a · p + h. Nach dem Block erhöht sie sich um genau N · p.
Damit liegt der Rest immer zwischen null und q − 1. Bei Fortsetzung übernimmt der Plan den vorhandenen
Rest. Ein Snapshot enthält Zielgrenze und Rest getrennt von der gebrochenen Leseposition j · q / p.
Ein Block mit null Ausgabeframes transportiert trotzdem seine Filterhistorie weiter.

Bei p = 1 und q = 2 sind h und der Startrest jeweils eins. Für 63 Frames folgt z = 64, K = 32 und Rest null.
Für weitere 66 Frames folgt z = 66, K = 33 und erneut Rest null. Ein Ereignis am gemeinsamen Rand wird nach
dem Übergang einmal zugeordnet.

Im Halteprofil für eine Zielposition j liest der Prüfer den letzten Steuerwert bis einschließlich seiner
absoluten Originalposition. Bei 16 kHz Steuerung und 48 kHz Audio wirken die Steuerwerte 0, 1 und 2 ab den
Audioframes 0, 3 und 6. Ein blockweises Neuansetzen am zweiten Audioframe würde die Grenze fälschlich auf
Frame vier verlegen.

##### Kontrollfall 148

**Restphase nach drei kurzen Blöcken**

Der Kontrollzweig mit 48 auf 16 kHz ordnet die Grenzen 0, 1, 2 und 3 über LH-FA-95.a den internen Grenzen
0, 0, 1 und 1 zu. Damit entstehen pro Einzelframe nacheinander null, eins und null interne Frames.
Die drei Teilblöcke zusammengenommen erzeugen genau einen internen Frame.
Ein Steuerereignis mit unveränderter Quellposition im ersten Teilblock wartet am nächsten verfügbaren
internen Ausgabepunkt und behält seine ursprüngliche Kennung. Gleiche Rate liefert dreimal einen Frame.
Eine Verbindung, die auf einer Seite 16 kHz und auf der anderen 48 kHz fest voraussetzt, scheitert ohne
verfügbaren Konverter vor Aktivierung.

#### LH-FA-149.a — Latenzkompensation und Mehrkanalsynchronisation · Muss

Der Plan summiert die deklarierten Latenzen je Signalweg in gemeinsamer Zeitbasis. Am Treffpunkt gleicht
jeder kürzere Zweig seine Differenz zum längsten über ganze Frames und gebrochene Restverzögerung aus. Ein
fortlaufender Vergleich von Gerätezeit und Framezähler erkennt Drift und Sprünge. Unbekannte externe Latenz
wird separat als Schätzung oder unbestimmt ausgegeben. Der Restversatz wird nach LH-QA-73 gemessen.

##### Zeitabgleich

Für lokale Verzögerungen $d_{ij}$ in Frames auf Raten $f_{ij}$ berechnet der Plan an der Summenrate $f$

```math
T_i=\sum_j d_{ij}/f_{ij},\qquad D_i=f(\max_jT_j-T_i).
```

Erst am Treffpunkt erfolgt die Zerlegung in ganze Frames und Bruchteil. Gemeinsame Abschnitte zählen pro Pfad
einmal.

##### Zeitbasis der Geräte

Zwei Messmarken mit Abstand Δn und positiver Gerätezeitdifferenz Δt liefern die relative Abweichung in ppm
als 1000000 · (Δn / (fₛ · Δt) − 1). Bei 48001 Frames in einer Sekunde statt 48000 beträgt sie rund +20,833
ppm. Eine unstetige Gerätezeit trennt die Schätzintervalle. Die Gegenprobe für den Bruchteil verwendet
LH-FA-95.a.

Für den gebrochenen Rest der Pfadkompensation verschiebt die technische Gegenprobe eine kohärente Linie der
Frequenz f um den Winkel −2π · f · Rest / fₛ. Bei 6 kHz und 48 kHz ergeben 0,5 Frames genau −π / 8. Das
Messergebnis führt den ganzzahligen Anteil separat. Außerhalb des gültigen Bands entfällt der
Phasenvergleich.

##### Kontrollfall 149

**Zweigausrichtung in gebrochenen Frames**

Der erste Zweig meldet 3,25 Frames, der zweite 5,75 Frames Laufzeit bei derselben Rate.
Der Ausgleich für den ersten Pfad ist 2,5 Frames. Das Referenzprofil speichert zwei volle Frames im
Verzögerungsspeicher sowie 0,5 Frames in der Interpolationsstufe.
Am Treffpunkt erscheinen beide Impulse mit demselben Laufzeitbezug. Die Messung gemäß LH-QA-73 prüft
den verbleibenden Versatz im deklarierten Nutzband. Bei fehlender externer Laufzeit meldet die Planung
die unvermessene Position separat. Zwei unvereinbare Anker scheitern gemäß SPEC-046 vor dem ersten Mischwert.

#### LH-FA-150.a — Sidechain-Routing und Parameter-Smoothing · Muss

Audio- und Steuerports führen getrennte Einheiten und Zeitraster. Nach Ausrichtung aller Beiträge beginnt
die lineare Rampe beim aktuellen Wert und endet exakt am vereinbarten Zielframe. Das exponentielle Profil
verwendet den Gedächtnisfaktor $\alpha$ gemäß LH-FA-104.a je Sample. Bei $\tau=0$ greift der Sprung. Diskrete und harte
Grenzen bleiben von der Glättung ausgenommen. Unpassende Ports verhindern die Bindung.

##### Rampenunterbrechung

Für Startwert $x_a$ und Ziel $z$ am späteren Frame $b$ gilt ab $a$

```math
x_n=x_a+(z-x_a)\min(1,(n-a)/(b-a)).
```

Ein neuer Auftrag übernimmt den interpolierten Wert am Umschaltframe. Gleicher Start und Zielzeitpunkt ergibt
einen Sprung.

##### Steuerwert zwischen zwei Stützstellen

Bei linearer Interpolation liest der Adapter an der gebrochenen Position k + u den Wert (1 − u) · c[k] + u ·
c[k+1]. Bei Halteregel bleibt c[k] gültig. Für 0,2 und 0,6 mit u = ¼ entstehen 0,3 und 0,2. Benötigter
Vorlauf fließt in die Pfadbilanz vor Beginn der Rampe ein.

##### Kontrollfall 150

**Laufende Rampe mit nachfolgendem Ziel**

Der gebundene lineare Port erhält bei Frame 100 einen Sprungauftrag mit vier Frames Übergang von null auf eins.
Die Folge an den Positionen 100 bis 104 lautet 0, 0,25, 0,5, 0,75 und eins.
Ein neues Ereignis an Position 102 mit Ziel null und zwei Frames Rampe liest den aktuellen Wert 0,5.
Die Positionen 102, 103 und 104 liefern nun 0,5, 0,25 und null. Ein Sprung mit Dauer null verwendet den neuen
Wert unmittelbar auf der Ereignisposition. Die Kontrolle wiederholt die Übergabe mit Blockende exakt an 102.
Ein Audioeingang mit falscher Kanalzahl oder negativer Steuerzeit sperrt die Bindung gemäß SPEC-011.

#### LH-FA-151.a — Dynamische Patchänderung im Betrieb · Soll

Ein zweiter Plan validiert Ports, Ressourcen und Zyklen vor Aktivierung. Die Migration verwendet stabile
Modulkennungen und kompatible Zustandsversionen. An der vereinbarten Grenze wird der gesamte Graph
getauscht. Ein konfigurierter Crossfade mischt beide zeitlich ausgerichteten Ausgänge mit komplementären
Gewichten. Bei Fehler bleibt der alte Graph aktiv. Für inkompatible Zustände gilt die deklarierte Neustart-
oder Ablehnungsregel.

##### Planüberblendung

Für Startframe $a$ und Abstand $D$ bis zum vollständigen Wechsel gilt ab dem Start

```math
u=\min(1,(n-a)/D),\quad y_n=(1-u)y_{alt,n}+u y_{neu,n}.
```

Der Abstand $D$ darf die Blocklänge des laufenden Profils nicht überschreiten. Einen größeren oder negativen
Wert lehnt die Planung mit SPEC-011 ab. Bei Abstand null greift sofort der neue Ausgang. Der alte Plan
bleibt bis zur erfolgreichen Aktivierung verfügbar.

##### Umschaltfenster

Für einen Wechsel bei Frame 100 mit Abstand 4 betragen die Neuanteile ab dort 0, ¼, ½, ¾ und 1. Bei gleichen
Planausgängen liefert jeder dieser Schritte denselben Nutzwert. Ein vor Aktivierung abgewiesener Plan
beansprucht keine Ereignisse des alten Zustands. Der Prüfer zählt am Übergang die ausgegebenen absoluten
Framepositionen.

Für den Sonderfall D = 0 setzt der Plan u direkt auf eins. Für D > 0 werden beide Pläne über dieselbe
Zeitposition ausgewertet. Das Labor löst vor dem Commit einen ungültigen Portwechsel aus und vergleicht den
Folgeblock mit dem Lauf ohne diesen Antrag. Bei einem zweiten gültigen Versuch ab derselben unveränderten
Grenze zählt die Migrationsprobe jede übernommene Kennung einmal.

##### Kontrollfall 151

**Verwerfung einer vorbereiteten Graphänderung**

Die aktive Kennung A verarbeitet bis einschließlich Frame 511. Der Auftrag fordert B für Frame 512 an.
B enthält einen unmittelbaren Zyklus. Die Steuerung meldet den Ablehnungsgrund einschließlich der zyklischen
Kennungen und verarbeitet Frame 512 mit A und dessen laufender Phase.
Die zweite Gegenprobe verwendet zwei gültige, laufzeitgleiche Beiträge von 0,2 und 0,6 FS.
Eine deklarierte lineare Überblendung mit neuem Anteil 0,25 liefert 0,3 FS.
Bei inkompatibler Historie entscheidet das festgelegte Migrationsprofil vor Übernahme gemäß SPEC-037.
Die bisherige Patchrevision bleibt bei fehlender Freigabe vollständig nutzbar.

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

##### Fortsetzungsprobe

Für Zustand $S_a$, Eingabeabschnitt $X$ und zugehörige Ereignisse $E$ berechnet die Gegenprobe

```math
(Y,S_b)=F(S_a,X,E),\quad (Y',S'_b)=F(\mathrm{restore}(\mathrm{save}(S_a)),X,E).
```

Der Prüfer vergleicht Ausgabe und Endzustand getrennt. Ein Ereignis am exklusiven Ende gehört zum nächsten
Aufruf.

##### Snapshot mitten in der Rampe

Eine Rampe von 0 nach 1 über acht Schritte steht nach drei Schritten bei 0,375. Der Snapshot speichert Ziel,
Endposition, Fortschritt und Glättungszustand. Schritt vier liefert nach Wiederaufnahme 0,5. Ein genau dort
anstehendes neues Ereignis durchläuft die normale Prioritätsregel. Die Prüffolge vergleicht auch die Anzahl
verbleibender Ereignisse.

Die vollständige Gegenprobe vergleicht zusätzlich die Zustände der Ratenumsetzer aus LH-FA-148.a,
Pending-Events mit Zielposition, Seed-Zweig und Versionsbindung. Sie zerlegt das Folgeintervall einmal
direkt am nächsten Ereignis und einmal mitten im anschließenden Ausklang. Bei inkompatiblem Snapshot muss
der ursprüngliche Graph denselben Folgeblock liefern wie im unveränderten Kontrolllauf.

##### Kontrollfall 152

**Zustandsabzug nach begonnener Freigabe**

Der Export erfolgt unmittelbar vor Position 1056 des Hüllkurvenfalls aus LH-FA-65.a.
Ein zusätzlich gebundenes Ereignis „neue Release-Dauer fünf Millisekunden“ ist dort noch ausstehend.
Die Wiederaufnahme erreicht nach Ausführung genau einmal den Wert 0,6, danach auf Frame 1176 den Wert 0,3
und auf Frame 1296 den Wert null. Ein Verlust des ausstehenden Ereignisses würde erst Frame 1440 erreichen.
Bei geänderter Ressource sperrt SPEC-016 die Zustandsübernahme vor einem PCM-Zugriff des Ersatzgraphen.
Fehlende optionale Gerätedaten erscheinen als Teilstart und besitzen eigene Betroffenheitskennungen.

#### LH-FA-153.a — Deterministische Block-/Sampleverarbeitung und Rendering · Muss

Der Renderer zerlegt gültige Blöcke an Ereignis-, Raten- und Zustandsgrenzen. Die Reihenfolge von Summanden
und die Position der Zufallsfolgen folgen der logischen Zeit. Der letzte einzelne Frame passiert den Pfad
genau einmal. Reset leert die Historie. Der Vergleich nach LH-QA-74 rendert dieselbe Eingabe mit identischen
Seeds bei 128, 1024 und 8192 Frames samt Teilblock. Blockabhängige Profile haben eine eigene
Vergleichsdefinition.

##### Blockzerlegung

Für zwei aufeinanderfolgende Teilfolgen $A,B$ und vollständigen Zustand $s$ gilt als Referenzidentität

```math
F(s,A)=(u,t),\quad F(t,B)=(v,r),\quad F(s,A\Vert B)=(u\Vert v,r).
```

Die Verkettung bewahrt die absoluten Ereigniszeiten. Nur der letzte Aufruf erhält das endgültige Stromende.

##### Gegenlauf mit vielen Grenzen

Für 8193 Frames entstehen bei Blocklänge 128 genau 64 Vollblöcke und ein Restframe. Bei 1024 sind es acht und
bei 8192 ein Vollblock mit demselben Rest. Der Prüfer vergleicht alle absoluten Positionen mit dem
Einzelschrittlauf. Ein gleicher Zahlenwert bei anderer Länge bleibt ein Längenfehler. Zustandsvergleiche
erfolgen an gemeinsamen Framegrenzen.

##### Kontrollfall 153

**Letzter Frame eines deterministischen Grenzlaufs**

Die Probe mit 8193 Frames setzt die einzige Eingangsmarke auf Frame 8192.
Bei Blockgrößen 128, 1024 und 8192 ergibt sich jeweils ein einzelner letzter Frame.
Das neutrale Profil besitzt nach vollständigem Abschluss genau eine Marke in der Ausgabe.
Bei gleicher fachlicher Eingabe mit veränderter Reihenfolge der Kanalpuffer bleibt die Zuordnung über
die deklarierte Kanalkennung gleich. Ein Reset vor dem zweiten Auftrag entfernt Restwerte und offene Geräteereignisse.
Eine Länge jenseits der gebundenen Kapazität erzeugt vor dem Lesen des Puffers SPEC-012.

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

##### Zeitreserve

Für $N$ Geräteframes bei Rate $f_s$, Rechendauer $C$ und Wartezeit $W$ berechnet das Diagnoseprofil

```math
T=N/f_s,\quad U=C/T,\qquad R=T-C-W.
```

Negative Reserve markiert eine Zeitüberschreitung. Tatsächlicher Geräteverlust benötigt eine eigene
Gerätebeobachtung.

##### Diagnosezuordnung

Der Prüfer sortiert die erzwungenen Störungen und gemeldeten Ereignisse je Auftrag, Modul und Klasse. In den
gebundenen Zeitgrenzen erfolgt ein eindeutiger Paarabgleich nach SPEC-025. Für 20 Störungen, 20 Meldungen und
nur 19 Paare bleiben eine Lücke und eine zusätzliche Meldung. Das gesunde Kontrollintervall erhält einen
eigenen Fehlalarmzähler.

Das Messfenster berechnet die Gerätebelegung aus Summe gültiger belegter Pufferframes geteilt durch
Gesamtkapazität bei gemeinsamer Einheit. Für das zeitgewichtete Mittel multipliziert der Prüfer jede
Belegung mit der Dauer bis zum folgenden Messpunkt und dividiert durch die beobachtete Gesamtdauer. Für die
Speicherspitze verwendet er das Maximum gleichzeitig belegter Bytes über dieselben Zeitmarken.

Die Kontrollprobe führt die Summe der durch Gerätepositionen nachgewiesenen Lücken aus LH-FA-10.a getrennt
von der Zahl verfehlter Fristen. Bei zehn aufeinanderfolgenden Blöcken mit Rechendauer 2 ms und Budget 10 ms
sind es bei serieller Rechnung 20 ms CPU-Zeit auf 100 ms Gerätezeit. Der Mittelwert der Rechenauslastung
beträgt 20 %.

##### Kontrollfall 154

**Gerätezeit gegen Wartezeit**

Ein Testpuffer mit 480 Frames bei 48 kHz hat ein Zeitbudget von zehn Millisekunden.
Sieben Millisekunden Rechenzeit plus vier Millisekunden Wartezeit ergeben eine um eine Millisekunde verfehlte
Bereitstellung. Die kontrollierte Quelle meldet für diese Millisekunde 48 tatsächlich verlorene Frames.
Im Gegenlauf liefert ein vorgeschalteter Puffer dieselben elf Millisekunden Arbeitsdauer ohne Verlustmeldung.
Nur der erste Lauf besitzt bestätigten Datenverlust. In beiden Berichten bleiben die Zeitkosten sichtbar.
Ein Adapter ohne gemessenen Hardwarewert führt den Status unbekannt. Die Negativprobe verwirft ausschließlich
die unzulässige Telemetrierevision und prüft auf fortlaufende Ereignispositionen.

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

##### Messraster

Die Prüffrequenz steigt oder fällt linear von f₀ auf f₁ (jeweils in Hz) über die Dauer T > 0 in Sekunden.
Der Generator zählt die Frames n ab null. Die Abtastrate fₛ ist in Hz angegeben, die Startphase p₀ in Radiant.

| Größe                              | Berechnung                             |
| ---------------------------------- | -------------------------------------- |
| Zeit seit Beginn                   | t = n / fₛ                             |
| Frequenzänderung in Hz pro Sekunde | a = (f₁ − f₀) / T                      |
| Momentanfrequenz in Hz             | f(t) = f₀ + a · t                      |
| Integrierte Phase in Radiant       | p(t) = p₀ + 2π · (f₀ · t + a · t² / 2) |
| Samplewert                         | x[n] = Prüfpegel · sin(p(t))           |

Bei gleichen Grenzfrequenzen ist a gleich null und die Prüffrequenz bleibt konstant.

##### Messwert der Gegenprobe

Für bekannte kohärente Referenzlinien mit RMS 0,2 am Eingang und 0,1 am Ausgang gilt der Gain 20 · log₁₀(0,1
/ 0,2) ≈ −6,0206 dB. Der Prüfer bildet die Phase als Argument von Ausgang mal konjugiertem Eingang und prüft
die Laufzeit am separaten Impuls nach LH-FA-111.a. Er bindet für den Produktnachweis die Binmaske vor dem
Render gemäß LH-FA-147.a.

Das unabhängige Prüfraster für ein gemessenes Produkt bildet bei bekannter Kreisfrequenz w die zwei Summen
aus Messwert mal Cosinus und Messwert mal Sinus des Winkels w · n. Für eine kohärente innere Linie ist die
Spitzenamplitude zweimal die Wurzel der Summe beider Summenquadrate geteilt durch die Länge. Damit steht eine
zweite Kontrolle neben der FFT aus LH-FA-147.a bereit.

Das kleine MLS-Profil startet mit den Bits 1, 0, 0. Es liest das erste Bit, schiebt die beiden übrigen nach
links und hängt die Summe der beiden alten ersten Bits modulo zwei an. Die Zustände 100, 001, 010, 101,
011, 111 und 110 führen nach sieben Schritten wieder zu 100. Der Nullzustand ist gesperrt. Der Prüfer
bindet die Abbildung null auf negativen und eins auf positiven Prüfpegel. Am DC-Bin und bei geradem Raster
am Nyquist-Bin entfällt die Verdopplung der Linienamplitude.

Die sieben Ausgangsbits lauten 1, 0, 0, 1, 0, 1, 1. Für die normierten zyklischen Autokorrelationswerte der Periode
verwendet die Gegenprobe das bipolare Signal ohne Mittelwertabzug. Am Lag null ergeben sich sieben gleiche
Vorzeichenpaare. An jedem der sechs übrigen Lags gibt es drei gleichartige und vier entgegengesetzte Paare.
Die Normierung durch die Periodenenergie liefert eins am Ursprung und −1 / 7 an den sechs übrigen Stellen.

##### Kontrollfall 155

**Unabhängige Freigabe eines Messwerts**

Der Kontrollauftrag bindet eine ideale digitale Schleife mit Gain 0,5 und zwölf Frames Transportverzug.
Der Sollrechner erwartet rund −6,0206 dB und 0,25 ms bei 48 kHz. Die Auswertung protokolliert zunächst
Originalposition, Ankunft und Energie. Nach Laufzeitausrichtung prüft sie auf verbleibende Abweichungen gemäß
LH-FA-111.a. Der Messlauf mit zwei ausgewählten Produkten folgt dem analytischen Kontrollfall LH-FA-147.a.
Bei unveränderter Konfiguration und digitaler Stille bleibt das Urteil unbestimmt. Das Entfernen der
erforderlichen Sollreferenz von der Ressourcenliste verhindert gemäß SPEC-049 bereits den Planungsabschluss.

### Lokale Weboberfläche

#### LH-FA-156.a — Lokale Web-GUI zur Dateianalyse · Muss

Die erste Full-Auslieferung enthält die Ansicht und ihre lokalen Ressourcen. Der Nutzer startet
`dsp-analyser web`, öffnet die ausgegebene Adresse und gibt den einmaligen Startcode aus dem Terminal ein.
Mit `--ohne-startcode` entfällt die Eingabe.
Die Auswahl bietet die verfügbaren Dateimodule mit Einheiten, Wertebereichen und wirksamen Grenzen an.
Das Formular übernimmt die aufgelösten Vorgaben aus LH-FA-09.a. Explizite Formularwerte entsprechen der
Priorität expliziter CLI-Werte. Die Vorschau zeigt vor dem Start das wirksame Profil.

Für die gemeinsame Darstellung aus LH-FA-24.a verwendet die Ansicht die Originalposition aus SPEC-003.
Bei einem Ausschnitt [a,b) von W Spalten gehört Frame n zur Spalte abgerundet(W · (n − a) / (b − a)).
Der Cursor zeigt den Zeitwert n / Abtastrate in Sekunden. Das Fensterende gehört zum nächsten Ausschnitt.
Die Simulation berechnet ausschließlich die modellierte Kurve. Lücken und fachlich unbestimmte Werte behalten
ihren Status. Die drei Downloadaktionen beziehen sich auf denselben bestätigten Abschlussstand.

Die drei Ansichten, ihre Zustände und die Bedienproben folgen SPEC-068.

##### Kontrollfall 156

Bei 48 kHz, 96000 bekannten Nutzframes und 24000 bestätigten Frames zeigt der Browser 25 % Eingabefortschritt.
In einer Ansicht mit 800 Spalten über die gesamte Aufnahme liegt Frame 24000 in Spalte 200 bei 0,5 s.
Nach einem Neuladen bei 48000 bestätigten Frames meldet dieselbe Kennung 50 % und genau einen Kernstart.
Bei 96000 Frames und ausstehender Ergebnisbestätigung zeigt die Ansicht die Abschlussphase.
Erst die Freigabe aus SPEC-052 aktiviert die Downloads. Ein zweiter Versuch mit einer ungültigen Einstellung
liefert die Felddiagnose vor dem ersten Kernstart. Für den Sitzungsablauf gilt SPEC-067.

#### LH-FA-157.a — Erweiterte Werkstatt in der lokalen Web-GUI · Soll

Die Werkstatt ergänzt die drei Ansichten aus LH-FA-156.a um Hörprobe, Klangansicht, Quellenvergleich, Messansicht und
Aufgabenübersicht. Sie verwendet Sitzung, Zugang und Ausführungsplatz aus SPEC-067. Die Bedienung beschreibt
SPEC-068, die Wege je Fachaufgabe SPEC-069.

Jede Ansicht führt zu ihren Daten eine Herkunft: Messung, Simulation mit Parametersatz oder Beispiel. Eine Messung
nennt Auftragskennung und Revision oder bei einer Rechnung im Browser den SHA-256-Wert der Quelldateien und
das Messprofil. Exporte nach SPEC-027 enthalten nur Messungen des Dateiauftrags. Klangvorschau, Quellenvergleich
und Messansicht rechnen im Browser und starten keinen Auftrag. Der Quellenvergleich bindet zwei
Spuren gleicher Rate, Länge und Kanalzahl und bildet die Differenz framegenau. Bei Abweichung nennt er das
betroffene Merkmal und zeigt keine Differenz. Der Modulabruf bestimmt, welche Fachfunktionen verfügbar sind.

##### Kontrollfall 157

**Schleife am gemessenen Befund**

Ein Befund [12000,36000) bei 48 kHz ergibt eine Schleife von 0,250 bis 0,750 s. Nach 24 000 abgespielten Frames
steht die Hörprobe wieder bei 12 000. Ein Quellenvergleich mit den Werten (0,5, −0,25) und (0,25, −0,25) zeigt die
Differenz (0,25, 0). Ein geladenes Beispiel trägt die Kennzeichnung „Beispiel“ und fehlt im Export. Der Export vor
und nach diesen Schritten ist fachlich gleich.

### Lokale Projektdatei

#### LH-FA-158.a — Lokale Projektdatei · Muss

Die Projektdatei ordnet vorhandene Dateien über Verweise. Aufbau und Prüfregeln legt SPEC-110 fest. Ein Verweis bindet
den Inhalt über Größe und SHA-256-Wert. Pfad und Dateiname dienen dem Auffinden. Geprüft wird die dem Verweis
zugeordnete Datei. Das ist die vom Nutzer für diesen Eintrag angegebene Datei, sonst die Datei am eingetragenen Pfad.

| Zustand | Bedingung |
|---|---|
| `unchecked` | Pfad eingetragen, die Ansicht hatte noch keinen Zugriff auf Projektordner oder Datei |
| `unchanged` | Zugeordnete Datei stimmt in Größe und SHA-256-Wert überein |
| `changed` | Zugeordnete Datei weicht in Größe oder SHA-256-Wert ab |
| `missing` | An der angegebenen Stelle oder am eingetragenen Pfad liegt keine Datei |
| `path_missing` | Kein Pfad eingetragen und keine Datei angegeben |
| `unreadable` | Zugeordnete Stelle ist keine lesbare reguläre Datei oder ein Link aus dem Projektordner hinaus |

Der Zustand entsteht bei jeder Prüfung neu und wird nicht gespeichert. `unchecked` gibt es nur im Browser. Bei
`path_missing` zeigen CLI und Browser den Dateinamen mit dem Hinweis „Pfad fehlt“, etwa „messung.wav · Pfad fehlt“.
Alle Angaben des Eintrags bleiben in jedem Zustand lesbar.

**Lauf übernehmen.** Übernommen wird ein Lauf mit Abschluss `complete` und exportierter JSON-Datei nach SPEC-027.
Der Eintrag bindet Aufnahme, Profil, Versionen, Seeds und Ergebnisdatei. Ein Lauf ohne diesen Abschluss bleibt außerhalb
des Projekts. Der Start einer Analyse allein verändert die Projektdatei nicht.

**Lauf wiederholen.** Der Start bindet Aufnahme, Profil und Seeds des Eintrags an einen neuen Auftrag nach SPEC-001. Er
setzt den Zustand `unchanged` der Aufnahme und aller Ressourcen des Profils voraus. Weichen Programm- oder
Modulversionen ab, nennt die Planung beide Stände vor dem Start. Der neue Lauf erhält eine eigene Kennung. Der
bisherige Eintrag bleibt bestehen.

##### Kontrollfall 158

**Verweis auf eine kleine Datei**

Das Projekt enthält zwei Aufnahmen. Die Datei zu `a1` hat die drei Bytes `61 62 63`, also die Größe 3 und den
SHA-256-Wert `ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad`. Die Datei zu `a2` ist leer. Sie hat
die Größe 0 und den SHA-256-Wert `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`.

| Schritt | `a1` | `a2` |
|---|---|---|
| Projekt mit der CLI öffnen | `unchanged` | `unchanged` |
| Letztes Byte der ersten Datei durch `64` ersetzen | `changed` bei gleicher Größe | `unchanged` |
| Erste Datei löschen | `missing` | `unchanged` |
| Ursprünglichen Inhalt unter anderem Namen für `a1` angeben | `unchanged` | `unchanged` |
| Eintrag `a1` ohne Pfad, keine Datei angegeben | `path_missing` | `unchanged` |
| Eintrag `a1` ohne Pfad, Datei mit `61 62 64` für `a1` angegeben | `changed` | `unchanged` |
| Ausgangsprojekt mit beiden Pfaden im Browser öffnen, nichts ausgewählt | `unchecked` | `unchecked` |

## 2. Datenstrukturen und Schemas

### SPEC-001 — Modulprofil und Auftrag

Das Modulprofil benennt Kennung, Version, Signalanschlüsse mit Richtung, Einheiten, gültige Parameterbereiche,
Kanalbelegungen, Raten, Block- und Samplefähigkeit, Beobachtungsbedarf, Latenz und Abhängigkeiten.
Modul und Parameter tragen neben der Kennung einen deutschen Anzeigenamen. Regeln zwischen mehreren Parametern
nennt das Profil als Text, der diese Namen in unveränderter Wortform enthält.
Der Auftrag bindet diese Profile an Eingaben, effektive Konfiguration, Seeds, Budgets und Ausgabeziele.
Dateibasierte Auswertungen erhalten abgeschlossene Abschnitte. Laufende Module halten begrenzte Fenster
und Zustände. Die Ausgabe kann fortlaufend abgeholt werden.

### SPEC-002 — Audioblock

| Feld                     | Bedeutung                                                                         |
| ------------------------ | --------------------------------------------------------------------------------- |
| stream_id, section_id    | Strom und Abschnitt mit konstantem Format                                         |
| start_frame, frame_count | Erste Position und gültige Länge in Frames der angegebenen Rate                   |
| rate_hz, channels        | Positive Abtastrate und geordnete Kanalbezeichnungen                              |
| samples                  | Ein gleich langer Float32-Puffer je Kanal, gültig bis zur Rückgabe des Blocks     |
| Originalcodes            | Der Export hält Integerwerte gemäß LH-FA-27.a unabhängig von der Blocklebensdauer |
| origin, mapping          | Zeitursprung und Abbildung auf die Quellzeit einschließlich Laufzeitkorrektur     |

Wer Daten über die Blockübergabe hinaus benötigt, übernimmt sie in eigenen Speicher.
Die Puffer der Kanäle überlappen sich nicht. Die Laufzeitkorrektur darf Bruchteile eines Frames enthalten.
Eine Lücke trägt Start und Dauer in der Zeitbasis des Abschnitts. Ein Metadatenwechsel eröffnet nach
Validierung einen neuen Abschnitt oder führt zur Ablehnung.

### SPEC-003 — Ergebnisdatensatz

| Feld                                        | Semantik                                                                                              |
| ------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| schema_version, analysis_id, module_id      | Schema, Auftrag und fachlicher Erzeuger                                                               |
| event_id, revision                          | Stabile Ereigniskennung innerhalb des Moduls und aufsteigende Revision ab 0                           |
| kind                                        | Messung, Detektion, Hypothese, Schätzung, Lücke oder Abschluss                                        |
| section_id, start_frame, end_frame, rate_hz | Halboffenes Intervall auf der ursprünglichen Zeitachse                                                |
| channel                                     | Kanalindex ab null in der Reihenfolge aus SPEC-002, JSON-null bei kanalübergreifendem Ergebnis        |
| execution                                   | ausgeführt, nicht ausgeführt oder technischer Fehler                                                  |
| detection                                   | Bei ausgeführten Detektoren erkannt, nicht erkannt oder unbestimmt, sonst JSON-null                   |
| values                                      | Je Größe Name, Wert, Einheit, Gültigkeitsstatus und Grund                                             |
| confidence                                  | Endlicher Wert in [0,1], bei fehlender Angabe null im JSON-Sinn                                       |
| model                                       | Bei Hypothese und Schätzung Modell-, Annahmen- und Rangkennung nach SPEC-004, sonst JSON-null         |
| final                                       | Kennzeichnet die letzte Revision des Ereignisses                                                      |
| completion_status                           | Beim Auftragsabschluss vollständig, unvollständig, abgebrochen oder fehlerhaft, sonst JSON-null       |

Die folgende Zuordnung legt die Schreibweisen im Austauschformat fest.

| Feld              | Bedeutung und Schreibweise                                                                                                            |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| kind              | Messung `measurement`, Detektion `detection`, Hypothese `hypothesis`, Schätzung `estimate`, Lücke `gap`, Abschluss `completion`       |
| execution         | ausgeführt `executed`, nicht ausgeführt `not_executed`, technischer Fehler `technical_error`                                          |
| detection         | erkannt `detected`, nicht erkannt `not_detected`, unbestimmt `undetermined`                                                           |
| values.*.status   | gültig `valid`, mathematisch nicht definiert `undefined`, fachlich unbestimmt `undetermined`, nicht anwendbar `not_applicable`        |
| values.*.status   | hochgerechnet `extrapolated` mit Zahlenwert und Messbereich im Grund                                                                  |
| values.*.status   | unterer Grenzwert `lower_bound`, oberer Grenzwert `upper_bound`, jeweils mit JSON-null als Wert                                       |
| completion_status | vollständig `complete`, unvollständig `incomplete`, abgebrochen `cancelled`, fehlerhaft `failed`                                      |

Schema 1.0 lautet als JSON-Schema wie folgt. Zusätzlich gilt start_frame ≤ end_frame. Bei jedem Status außer `valid`
ist der Grund gesetzt. Einen Wert ungleich JSON-null tragen nur `valid` und `extrapolated`.

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "required": ["schema_version", "analysis_id", "module_id", "event_id", "revision", "kind", "section_id",
    "channel", "start_frame", "end_frame", "rate_hz", "execution", "detection", "confidence", "final",
    "model", "values", "completion_status"],
  "properties": {
    "schema_version": {"const": "1.0"},
    "analysis_id": {"type": "string", "minLength": 1},
    "module_id": {"type": "string", "minLength": 1},
    "event_id": {"type": "string", "minLength": 1},
    "revision": {"type": "integer", "minimum": 0},
    "kind": {"enum": ["measurement", "detection", "hypothesis", "estimate", "gap", "completion"]},
    "section_id": {"type": "string", "minLength": 1},
    "channel": {"type": ["integer", "null"], "minimum": 0},
    "start_frame": {"type": "integer", "minimum": 0},
    "end_frame": {"type": "integer", "minimum": 0},
    "rate_hz": {"type": "integer", "minimum": 1},
    "execution": {"enum": ["executed", "not_executed", "technical_error"]},
    "detection": {"enum": ["detected", "not_detected", "undetermined", null]},
    "confidence": {"type": ["number", "null"], "minimum": 0, "maximum": 1},
    "final": {"type": "boolean"},
    "model": {
      "type": ["object", "null"],
      "required": ["model_id", "assumption_id", "parent_revision", "rank"],
      "properties": {
        "model_id": {"type": "string", "minLength": 1},
        "assumption_id": {"type": ["string", "null"]},
        "parent_revision": {"type": ["integer", "null"], "minimum": 0},
        "rank": {"type": ["integer", "null"], "minimum": 1}
      }
    },
    "values": {
      "type": "object",
      "additionalProperties": {
        "type": "object",
        "required": ["value", "unit", "status", "reason"],
        "properties": {
          "value": {},
          "unit": {"type": ["string", "null"]},
          "status": {"enum": ["valid", "undefined", "undetermined", "not_applicable", "extrapolated",
            "lower_bound", "upper_bound"]},
          "reason": {"type": ["string", "null"]}
        }
      }
    },
    "completion_status": {"enum": ["complete", "incomplete", "cancelled", "failed", null]}
  }
}
```

Ein Detektionsereignis für den linken Kanal hat zum Beispiel diese Form.

```json
{
  "schema_version": "1.0", "analysis_id": "A", "module_id": "chorus", "event_id": "0:0", "revision": 1,
  "kind": "detection", "section_id": "0", "channel": 0, "start_frame": 0, "end_frame": 72000,
  "rate_hz": 48000, "execution": "executed", "detection": "detected", "confidence": 0.82, "final": true,
  "model": null, "completion_status": null,
  "values": {"rate": {"value": 2, "unit": "Hz", "status": "valid", "reason": null}}
}
```

Eine Aktualisierung ersetzt die frühere Revision desselben Schlüssels aus Analyse, Modul und Ereignis.
Ein fehlender Wert trägt JSON-null und einen Grund. Eine gemessene Null bleibt numerisch.
Ein Limit mit Teilergebnis wird ausdrücklich als unvollständig ausgewiesen. Nach Abschluss ist der Strom geschlossen.
Deterministische Vergleiche berücksichtigen die Zuordnung der Ereignisse unabhängig von der Analysekennung.

### SPEC-004 — Modelle, Profile und Patches

Versionierte JSON-Dokumente unterscheiden Signalmodell, Annahmenprofil, Hypothese und Patch über die Dokumentart.
Modulversionen, Einheiten, Zeitbasis, Kanalzuordnung, Parameter, Seeds und lokale Ressourcen mit Prüfsummen
bestimmen die Wiedergabe. Ein Patch trägt Graph, Stimmenregeln, Stimmung, Modulation und Oversampling.
Ein separater Ereignisstrom lässt sich demselben Patch erneut zuordnen. Hypothesen ergänzen Modellrevision,
Annahmenkennung, Elternrevision, Teilwerte, Rang, Unsicherheit und Suchabdeckung. Vor Nutzung werden Version,
Referenzen, Prüfsummen und Ressourcenlimits geprüft. Eingebetteter Code und implizite Downloads sind ausgeschlossen.

### Schnittstellen, Betrieb und Prüfverträge

Die folgenden Verträge gelten auftragsübergreifend. Sie ergänzen die Datensätze SPEC-001 bis SPEC-004 um
Bedienung, Ablage, Ablauf, Prüfung und lokale Weboberfläche.

### SPEC-022 — Bibliothek und CLI

Die Go-API und die CLI verwenden denselben Auftrag und dieselben Ergebniszustände. Die Bibliothek nimmt
Konfiguration und PCM entgegen, liefert Ereignisse und unterstützt Abschluss, Abbruch und Reset.
Die CLI übersetzt Dateiargumente oder stdin und Konfiguration in diesen Vertrag. JSON enthält die Datensätze
als Array, JSONL je Zeile einen vollständigen Datensatz. CSV verwendet eine Ereignistabelle mit dem Schlüssel
aus SPEC-003 einschließlich Revision. Eine Wertetabelle referenziert ihn und trägt Feldpfad, Typ, Wert,
Einheit und Status. Arrayindizes im Feldpfad erhalten Reihenfolgen. Alle drei Ausgaben verwenden UTF-8.

Das erste Argument wählt den Befehl. `help`, `-h` und `--help` geben an dieser Stelle die Variante und ihre
Befehle auf stdout aus und enden mit Exitcode 0. Ein weiteres Argument dahinter, ein fehlender Befehl und ein
Befehl, den die Variante nicht anbietet, enden mit SPEC-011 und Exitcode 2 nach SPEC-052.

Der Full-Befehl `dsp-analyser web` startet die lokale Bedienung nach SPEC-067. Der Full-Befehl `dsp-analyser
project` verwaltet Projektdateien nach SPEC-110.

### SPEC-023 — Adapter und Betriebsprofile

Go-Bibliothek und CLI laufen lokal ohne Netzwerk. Core verarbeitet PCM und zeitgestempelte MIDI-Ereignisse
ohne CGO oder Python gemäß LH-RB-01 und LH-RB-04. Full umfasst den Core und die verpflichtenden Formate, ALSA-Aufnahme,
SMF und Live-MIDI sowie die gelieferten Erweiterungen. Linux amd64 ist die verbindliche Zielplattform,
Linux arm64 hat Soll-Priorität. Beide Varianten haben getrennte reproduzierbare Builds in der
geprüften Umgebung nach LH-RB-02. Für Full vergleicht die Prüfung auch die nativen Bibliotheken mit ihren Pins.

Für Dateiimport und Audioexport gelten die Profile aus LH-FA-26 und LH-FA-31. RAW benötigt explizite Metadaten.
Integerexport meldet Übersteuerung und Konvertierung. Der Float32-Pfad bewahrt endliche Samples bitgenau
beim unveränderten Roundtrip. Der optionale Netzwerkadapter prüft bei externer Bindung Freigabe, TLS und
Authentisierung vor dem Austausch von Nutzdaten. WebSocket verwendet extern WSS.

Der lokale Web-Modus aus SPEC-067 ist im Full-Build an den expliziten Start und Loopback gebunden.
Die optionalen Transportprofile aus LH-FA-28.a haben eine eigene Aktivierung und Freigabe.

### SPEC-024 — Lokale Datenhaltung

Einzelaufträge benötigen keine Datenbank. Fenster, aktive Stimmen, Zustandsvektoren und offene Ereignisse
liegen im Arbeitsspeicher des Auftrags. Laufende Analysen geben abgeschlossene Ereignisse fortlaufend aus.
Für wiederholte Zugriffe auf längere Aufnahmen verwendet die Dateianalyse lokal adressierbare Abschnitte
oder eine temporäre PCM-Datei. Temporäre Dateien zählen zum Auftragsbudget und werden nach Abschluss oder
kontrolliertem Abbruch entfernt. Für die klassische Hypothesensuche gelten 120 s, 1 GiB Summen-RSS und
4 GiB temporäre Dateien nach LH-QA-27.

Explizit exportierte Modelle, Patches und Berichte bleiben als eigenständige Dateien verfügbar.
Eine Projektdatei nach SPEC-110 verweist auf solche Dateien und wird nur auf Anweisung des Nutzers geschrieben.
Bei Lieferung von LH-FA-152 erfasst ein Snapshot an einer gemeinsamen Verarbeitungsgrenze Position, Puffer,
Modulzustände, Stimmen, Phasen, Zufallszustände und Profil. Die Wiederaufnahme prüft Version und Ressourcen
vor dem Zustandswechsel. Ein optionaler lokaler Abgleich nach LH-FA-103 kann einen aus autorisierten
Referenzen erzeugten Dateiindex mit Profilkennung und Quell-IDs verwenden.

Die lokale Browsersitzung hält einen bestätigten Ergebnisstand nach SPEC-067 vor.
Ein abgebrochener Lauf behält die Kennung bis zur nächsten Annahme. Der Adapter entfernt nach Prozessabsturz
verwaiste Auftragsdateien beim nächsten Start nach Prüfung der eigenen Besitzmarke und exklusiver Sperre.

**Auftragsbereich der Browsersitzung.** Das Verzeichnis `dsp-analyser` liegt im Cache-Verzeichnis des Nutzers, also in
`$XDG_CACHE_HOME` oder ohne diese Angabe in `~/.cache`. Ein relativer Pfad in `$XDG_CACHE_HOME` ist
ungültig. Das Verzeichnis muss dem Nutzer gehören, und andere Nutzer dürfen darin nicht schreiben. Jeder Serverlauf
legt darin ein eigenes Verzeichnis mit den Rechten 0700 an. Seine Dateien haben die Rechte 0600 und eine zufällige
Kennung als Namen. Die Besitzmarke ist eine Datei mit festem Inhalt, auf der der Lauf
eine exklusive Sperre hält, bis er am Ende alle empfangenen Dateien entfernt hat. Unter ihrem Namen erscheint sie erst
mit bestehender Sperre. Lässt sich der
Bereich nicht anlegen oder sperren, startet der lokale Zugang nicht und meldet SPEC-117.

Das Aufräumen beim Start betrifft nur Verzeichnisse mit dem Namen eines Serverlaufs, die dem Nutzer gehören, kein
symbolischer Link sind, die Besitzmarke mit richtigem Inhalt enthalten und deren Sperre frei ist. Entfernt werden darin
reguläre Dateien mit der Namensform einer Kennung, danach Besitzmarke und Verzeichnis. Liegt dort noch anderes, bleiben
dieses, die Besitzmarke und das Verzeichnis stehen. Scheitert das Aufräumen, meldet der Zugang die Ursache mit SPEC-117
und startet trotzdem.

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

Das Full-Profil prüft vor der Dekodierung die bekannten Grenzen von 4 GiB pro Datei, acht Kanälen und 192
kHz. Bei einer Datei unbekannter Länge, etwa über die Standardeingabe, zählt der Adapter die verarbeiteten
Daten. Überschreitet sie im Lauf 4 GiB, endet er mit SPEC-014. Das Referenzprofil für Streams besitzt keine
feste Endzeit. Bei Grundanalyse mit Ton und Chorus begrenzt es den Summen-RSS auf 256 MiB, bei vollständiger
klassischer Analyse auf 1 GiB und bei Quellentrennung oder Modelladaptern auf 4 GiB. Modulspezifische
Grenzen gelten zusätzlich im jeweiligen Prüflauf. Der Plan weist die wirksamen Grenzen vorab aus.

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
die Spalte record_type mit den Werten `event` und `value` Ereignis- und Wertzeilen. Gemeinsame Spalten sind
schema_version, analysis_id, module_id, event_id und revision. Ereigniszeilen tragen kind, section_id,
channel, start_frame, end_frame, rate_hz, execution, detection, confidence, final, model_id, assumption_id,
parent_revision, rank und completion_status. Wertzeilen tragen path, type, value, unit, status und reason.
Das Feld type nennt `number`, `string`, `boolean` oder `null`. Nicht zutreffende Spalten bleiben leer. Ein
fehlerhaftes Ausgabeziel unterbricht den Export mit Diagnose auf stderr. Eine fehlende Abschlusszeile
kennzeichnet einen unvollständigen Strom.

### SPEC-028 — Zuordnung der Qualitätsprofile

Die folgenden Zuordnungen ergänzen die Akzeptanzfälle in Abschnitt 1. Im Bericht trägt ein Fall die
ursprüngliche Anforderungskennung und das ausgewertete Qualitätsziel. Ein Bereich umfasst beide Endpunkte.
Für jedes gelieferte Modul gelten darüber hinaus die auftragsweiten Prüfungen aus der ersten Gruppe.

| Funktionsbereich        | Qualitätsziele                                         | Auswertung                                                       |
| ----------------------- | ------------------------------------------------------ | ---------------------------------------------------------------- |
| Auftragslauf            | LH-QA-01, LH-QA-05 bis LH-QA-07, LH-QA-11 bis LH-QA-13 | Zeit, Zustand, RSS, Schutz                                       |
| LH-FA-05 bis LH-FA-07   | LH-QA-02 bis LH-QA-04                                  | Tonfenster, Detektion je Kanalmodus, gemeinsamer Parametererfolg |
| LH-FA-11 bis LH-FA-25   | LH-QA-08, LH-QA-09                                     | Effekte, Akkorde, Noten, Quellen, Chorus und Refrain             |
| LH-FA-26 bis LH-FA-31   | LH-QA-10                                               | Unabhängige Decoder, Parser und Schema-Roundtrip                 |
| LH-FA-32 bis LH-FA-38   | LH-QA-14 bis LH-QA-18                                  | Phase, Fehler, Summe, Revisionen und Limits                      |
| LH-FA-39 bis LH-FA-43   | LH-QA-19 bis LH-QA-21                                  | Rendern, Zielbearbeitung und Resynthese                          |
| LH-FA-44 bis LH-FA-55   | LH-QA-22 bis LH-QA-30                                  | Profile, Suchraum, Score, Rang, Ambiguität, Budget und Import    |
| LH-FA-56 bis LH-FA-67   | LH-QA-31 bis LH-QA-37                                  | Klangquellen, Modulation, Filter, Routing und Stabilität         |
| LH-FA-68 bis LH-FA-72   | LH-QA-38 bis LH-QA-41                                  | Stimmen, Ereigniszeit, Aliasenergie und Presets                  |
| LH-FA-73 bis LH-FA-75   | LH-QA-42 bis LH-QA-44                                  | Familienlabels, Parameter, Struktur und Renderfehler             |
| LH-FA-76 bis LH-FA-77   | LH-QA-33, LH-QA-35, LH-QA-37                           | Hybridpfade, Vektorgewichte und Kennlinien                       |
| LH-FA-78 bis LH-FA-86   | LH-QA-45 bis LH-QA-50                                  | Ordnung, Modelle, Modulation, Resonanz und Topologie             |
| LH-FA-87 bis LH-FA-89   | LH-QA-51 bis LH-QA-54                                  | Referenz- und Blindvergleich, Verlauf, Ressourcen und Import     |
| LH-FA-90 bis LH-FA-96   | LH-QA-55 bis LH-QA-57                                  | Transformation, Summenfehler, Raten und Quantisierung            |
| LH-FA-97 bis LH-FA-103  | LH-QA-58, LH-QA-59                                     | Zuordnung, Trennung, Merkmalsfehler und lokaler Vergleich        |
| LH-FA-104 bis LH-FA-110 | LH-QA-60, LH-QA-61                                     | Kennlinie, Steuerzeiten, inverse Güte und Schutz                 |
| LH-FA-111 bis LH-FA-116 | LH-QA-62, LH-QA-63                                     | Übertragung, Nachhall, Raumrichtung und Kanalzuordnung           |
| LH-FA-117 bis LH-FA-122 | LH-QA-64, LH-QA-65                                     | Framezahl, Tonhöhe, Formanten und Bandverläufe                   |
| LH-FA-123 bis LH-FA-128 | LH-QA-66, LH-QA-67                                     | Raster, Zuordnungen, Klassen und Zeitgewichtung                  |
| LH-FA-129 bis LH-FA-135 | LH-QA-68, LH-QA-69                                     | Vorwärtsmodelle, Seeds, Trigger und Stimmenbezug                 |
| LH-FA-136 bis LH-FA-141 | LH-QA-70                                               | Unabhängige Metrikberechnung und Optimierungsverlauf             |
| LH-FA-142 bis LH-FA-147 | LH-QA-71, LH-QA-72                                     | Zielmaske, Signalbewahrung, Modellkennzeichnung und Verzerrung   |
| LH-FA-148 bis LH-FA-151 | LH-QA-73                                               | Laufzeit, Ratenwechsel, Routing und Zustandsübergabe             |
| LH-FA-152 bis LH-FA-155 | LH-QA-74                                               | Wiederaufnahme, Blockgrenzen, Diagnose und Messberichte          |
| LH-FA-156 | LH-QA-75 | Lokale Bedienung, Isolation und Vergleich mit der CLI |
| LH-FA-157 | LH-QA-76 | Schleifen, Messansichten, Kennzeichnung und unveränderter Export |
| LH-FA-158 | LH-QA-77 | Erhalt der Felder, Verweiszustand, Speicherabbruch und unveränderte Quellen |

### SPEC-029 — Prüfablauf und Vergleichbarkeit

Die Referenzumgebung gemäß LH-QA-11 protokolliert CPU-Modell, Betriebssystem, wirksame Grenzen, Build und
das Prüfprotokoll der Umgebung nach LH-RB-02. Der Messlauf startet in einer eigenen Kontrollgruppe
(cgroup v2) mit 4 CPU und 8 GiB Speicher ohne Auslagerung. Der Bericht übernimmt die Grenzen aus der
Kontrollgruppe. Fehlt eine Grenze oder weicht sie ab, ist die Messung ungültig.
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
nicht mehr ableitbar, endet der Auftrag kontrolliert mit SPEC-105. Gleichzeitige Aufträge verwenden getrennte Zustände.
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

| Operation    | Eingang                             | Ausgang und Zustandswirkung                                   |
| ------------ | ----------------------------------- | ------------------------------------------------------------- |
| Planen       | Modulprofil und effektive Werte     | Geprüfte Ports, Raten, Ressourcen und Laufzeiten              |
| Starten      | Gebundener Plan, Abschnitt und Seed | Eigene leere Historie je aktivierter Instanz                  |
| Verarbeiten  | Audioblock und fällige Ereignisse   | Verbrauchte Frames, Ausgaben, Bedarf für den nächsten Schritt |
| Lücke        | Position und Dauer                  | Getrennte Historie und markiertes Intervall                   |
| Abschließen  | Ende der gültigen Eingabe           | Verbleibende Ausgaben und endgültiger Abschluss               |
| Abbrechen    | Grund und Position                  | Bester verfügbarer Teilstand mit Kennzeichnung                |
| Zurücksetzen | Effektive Konfiguration             | Unabhängiger Auftrag mit neuer Kennung                        |

Eine Übergabe darf weniger Frames verbrauchen als angeboten. Der Aufrufer behält den unverbrauchten Rest.
Bei null Fortschritt weist das Modul den fehlenden Eingang oder die blockierte Ausgabe aus. Ohne solchen Grund
endet die Verarbeitung mit SPEC-088, ebenso beim zweiten Mal in Folge für denselben Rest.
Samplefähige Module können intern auch einen einzelnen Frame verarbeiten.
Ein blockgebundenes Modul erhält über die Zeitaufbereitung sein eigenes Raster.
Der Erweiterungsnachweis aus LH-QA-06 verwendet dasselbe Profilformat wie die ausgelieferten Detektoren.

### SPEC-034 — Vergleichsprofile und Prüfgrößen

| Profil          | Bindung            | Prüfgröße                                                            |
| --------------- | ------------------ | -------------------------------------------------------------------- |
| Umgebung        | LH-QA-78, LH-RB-02 | Soll und Ist je Werkzeug nach SPEC-099 und SPEC-112, je Abweichung ein Abbruch |
| Offline-Build   | LH-RB-02, LH-RB-03 | Build in geprüfter Umgebung je Zielplattform bei deaktiviertem Netz  |
| Wiederholung    | LH-QA-05, LH-QA-30 | Gleiche Revisionen bei festem Budget, Seeds und identischer Umgebung |
| Quellen         | LH-QA-09, LH-QA-20 | Eindeutige Paarung und getrennte Sollenergie je Spur                 |
| Optimierung     | LH-QA-24, LH-QA-28 | Unabhängige Nachrechnung von J und Akzeptanz je Schritt              |
| Lineare Filter  | LH-QA-34, LH-QA-45 | Cutoff und Gain relativ zur unabhängigen digitalen Antwort           |
| Nichtlinearität | LH-QA-46, LH-QA-48 | Pegelreihen, Anregung, Zustand und Einschwingintervall               |
| Kaskaden        | LH-QA-47, LH-QA-50 | Komplexes Produkt, kohärente Summen und Nullstellen                  |
| Filtersteuerung | LH-QA-36, LH-QA-49 | Getrennte Auswertung von Triggern und zeitvariabler Antwort          |
| Paaranalyse     | LH-QA-51, LH-QA-52 | Bekannte Anregung und blinde Hypothesen separat auswerten            |
| Terminierung    | LH-QA-39, LH-QA-73 | Ereignisposition vor und nach Raten- und Latenzausgleich             |
| Faltung         | LH-QA-56, LH-QA-62 | Länge, Ausrichtung, Impulsantwort und vollständiger Nachlauf         |

Das Auswertungsprofil führt für jede Hypothese Prüfabschnitt, Kennung, Terminierungsgrund und Abdeckung.
Für dieselbe Referenz ist eine Auswertung bei abweichenden Grenzen nur mit eigenem Profil vergleichbar.
Bei einer kontrollierten Unterbrechung wird der letzte vollständige Zustand vor der Unterbrechung verwendet.
Die Prüfung des blinden Pfades erhält ausschließlich die dafür vorgesehenen Beobachtungen.

### SPEC-035 — Vertrag für Spektren und Zeitverläufe

Ein Spektralblock trägt pro Kanal die Fensterkennung, Transformationslänge, Hop, Zentrum auf der Quellzeit,
Anzahl gültiger Frames, Wertebereich und die Zuordnung der Koeffizienten zu ihren Frequenzbins. Bei reeller Eingabe
enthält das Halbspektrum für N Frames genau **⌊N / 2⌋ + 1** komplexe Werte. Dazu wird N halbiert,
abgerundet und um eins erhöht. Für 8 und 9 Frames ergeben sich jeweils 5 Werte. Zur Inversion ergänzt
der Prüfer die konjugiert gespiegelten Bins. DC und bei geradem N auch der Nyquist-Bin bleiben einzeln.
Falls das Fenster nur einen Teil des Originals sieht, trägt der Block die Randmaske.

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
0,001. Bei einem Komplexitätsgewicht von null bleibt J im selben Beispiel unverändert.
Ein numerischer Gleichstand bleibt ausgewiesen.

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

| Fall              | Eingabe oder Bedingung                  | Prüfurteil                                       |
| ----------------- | --------------------------------------- | ------------------------------------------------ |
| Ton und Effekt    | Stille, Detektor erfolgreich ausgeführt | Keine gesicherte Note, Chorus unbestimmt         |
| Lücke             | Frame 1024 fehlt bei 48 kHz             | Getrennte Ereignisse und eine markierte Lücke    |
| Budget            | Abbruch vor dem ersten gültigen Modell  | Abbruchgrund und explizit kein Kandidat          |
| Blockende         | Automation auf Frame 1024 bei Hop 1024  | Einmalig am ersten Frame des Folgeblocks         |
| Klassischer Patch | Gleicher Seed und lokale Ressourcen     | Gleiche Ereigniszeit und Vergleich nach LH-QA-41 |
| Eingangsschutz    | Externe Bindung ohne Freigabe           | Kein Listener und technischer Fehler             |
| Zeitachse         | Unbekannter Versatz vor Residualbildung | Ablehnung vor der Subtraktion                    |

### SPEC-042 — Adaptergrenzen im Prüfprofil

Die lokale Prüfung unterscheidet die Build-Eigenschaften von den Eingangsrechten des Auftrags. Core erhält
bereits vorliegende PCM-Blöcke und Ereignisse. Full öffnet vor dem ersten Gerätezugriff die angeforderte
Schnittstelle mit konkreter Gerätekennung. Ein fehlender Aufnahmeadapter kennzeichnet diese Betriebsart
als nicht verfügbar. Lokale Dateiläufe benötigen während der Ausführung keine Netzverbindung.
Die Abnahme von LH-RB-01, LH-RB-02, LH-RB-03 und LH-RB-04 umfasst den getrennten Build, den jeweiligen
Integrationstest und einen netzisolierten lokalen Durchlauf auf der Pflichtplattform. Das Prüfprotokoll nach
LH-QA-78 belegt die Umgebung dieser Läufe. Der Bericht weist
die Ergebnisse der gelieferten zusätzlichen Plattformen separat aus.

### SPEC-044 — Hexagonale Portverträge für Analyse und Rendering

Der Driving Adapter ruft einen Driving Port des Kerns auf. Der Kern ruft einen Driven Port auf,
dessen Vertrag ein Driven Adapter implementiert. Alle Ports verwenden die gemeinsamen
Zeit-, Block- und Ereignistypen aus SPEC-001 bis SPEC-004. Ein Auftrag besitzt je Lauf eine eigene Kennung.
Das Lieferprofil bestimmt, welche optionalen Fähigkeiten die Planung binden kann.

| Portrolle | Operation                | Vertrag                                                                             |
| --------- | ------------------------ | ----------------------------------------------------------------------------------- |
| Driving   | Auftrag planen           | Modulwahl, Parameter, Quellprofil und Platz der Ergebnisablage ergeben Plan, auch mit Hinweis, oder Diagnose vor Start |
| Driving   | Lauf steuern             | Start, Abschluss, Abbruch und Reset folgen SPEC-033 und SPEC-037. Ein Start kann einen beendeten Lauf ersetzen, dessen Kennung ist danach unbekannt. Bei einem laufenden meldet er SPEC-086 |
| Driving   | Profile abfragen         | Verfügbare Module, Fähigkeiten und wirksame Vorgaben aus SPEC-001 abrufen |
| Driving   | Lauf beobachten          | Kennung liefert Phase, bestätigte Eingabeposition und Abschlussgrund nach SPEC-052 |
| Driving   | Ergebnis lesen           | Auftragskennung liefert den bestätigten fachlichen Stand über den gebundenen Leseport |
| Driven    | Ergebnisstand anlegen    | Ein Ziel mit eigener Ablage legt vor dem ersten Ereignis einen leeren Stand zur Auftragskennung an. Ersetzt der Auftrag einen beendeten Lauf, entfernt es dessen Stand im selben Schritt, der Platz zählt dabei als frei. Fehlt der Platz, meldet es SPEC-014, der Lauf beginnt nicht, und der alte Stand bleibt |
| Driven    | Ergebnisstand lesen      | Lokales Ergebnisziel liefert eine unveränderliche Sicht auf bestätigte Revisionen |
| Driving   | PCM übergeben            | Der Aufrufer liefert Block und Ereignisse und erhält den bestätigten Verbrauch      |
| Driven    | Audio lesen              | Die Quelle liefert gültige Frames, Lücke, reguläres Ende oder technischen Fehler, bei gebundener Prüfsumme am Dateiende auch Größe und SHA-256-Wert der ganzen Datei |
| Driving   | Projekt verwalten        | Projektdatei anlegen, öffnen, prüfen, ändern und speichern sowie Lauf übernehmen nach SPEC-110 |
| Driven    | Projektdatei ablegen     | Gelesene Fassung oder Diagnose liefern, Größe und Prüfsumme verwiesener Dateien melden, neue Fassung vollständig ersetzen oder SPEC-111 melden |
| Driven    | Ressourcen auflösen      | Kennung, Version und Fingerabdruck ergeben geprüfte lokale Daten oder Diagnose      |
| Driven    | Ergebnis veröffentlichen | Das Ziel bestätigt die Übernahme eines Ereignisses oder meldet Rückstau oder Fehler |
| Driven    | Audio schreiben          | Das Ziel bestätigt die übernommene Framezahl und den Abschluss des Mediums          |

Der HTTP-Adapter übergibt dem Auftragsdienst die lokale Medienreferenz gemäß SPEC-067.
Status und Ergebnisabfrage ändern weder die Zahl verbrauchter Frames noch die letzte bestätigte Revision.
Die Bibliothek und die CLI können dieselben Operationen ohne aktive Browsersitzung aufrufen.

**Eingabehoheit.** Beim Start bindet der Dienst je Eingabespur genau eine Betriebsart für den ganzen Lauf.
Bei direkter Übergabe ruft der Driving Adapter den Driving Port für PCM auf. Im Lesebetrieb fordert der Dienst über
den Driven Port für Quellen Blöcke an. Gleichzeitige Einspeisung auf derselben Spur scheitert mit SPEC-011.
Ein Adapter für Gerätedaten kann intern einen Puffer verwenden. Verluste folgen SPEC-013 und LH-FA-02.a.

**Lesebetrieb.** Öffnen liefert Quellprofil, Strom, Abschnitt und erste Position. Mit dem Quellprofil plant der Dienst
den Auftrag und startet den Lauf. Danach fordert er Blöcke an, bis die Quelle das reguläre Ende oder einen Fehler
meldet. Nur die Quelle bestimmt das reguläre Ende, ein Abschluss durch den Aufrufer scheitert vorher mit SPEC-011.
Ein regulärer Stop einer Aufnahme wirkt auf die Quelle, sie liefert noch die übernommenen Frames und dann das Ende.
Nach einem Abbruch endet höchstens die laufende Leseanforderung, eine weitere folgt nicht.
Nennt das Quellprofil eine Länge, umfasst sie auch gemeldete Lücken. Endet die Quelle an einer anderen Position, gilt
das als Lesefehler. Der Dienst gibt die Quelle frei, sobald die Ausgaben feststehen oder der Start scheitert.

**Ausgabehoheit.** Der Dienst weist die Revision vor dem Versand zu. Bei Rückstau bleibt dasselbe Ereignis
mit demselben Schlüssel aus SPEC-003 offen. Ein Ziel bestätigt die vollständige Übernahme oder signalisiert
Rückstau vor der ersten Übernahme. Nach einem teilweisen Schreibfehler meldet es SPEC-015. Der Dienst
beendet die Ausgabe auf diesem Ziel, damit kein zweiter Versuch eine beschädigte Zeile verlängert.
Der Driving Adapter erhält den Fehler über den Rückgabekanal auch bei ausgefallenem Ergebnisziel.
Ein Ziel mit eigener Speichergrenze weist ein Ereignis, das nicht mehr passt, vor der Übernahme mit SPEC-014 ab.
Von diesem Auftrag nimmt es danach nur noch den Abschluss an. Nach dem Abschluss weist jedes Ziel weitere
Ereignisse dieses Auftrags mit SPEC-086 ab. Hat ein Ziel den Stand eines Auftrags entfernt, meldet es SPEC-015.

**Vertragsprobe.** Ein Speicheradapter liefert 1025 Frames als 1024 und 1, danach EOF. Der zweite Lauf
übergibt dieselben Frames direkt. Beide Aufträge verwenden dieselben Analysefenster und liefern nach
SPEC-025 äquivalente Ergebnisse. Das Testziel weist die erste Revision einmal mit Rückstau zurück.
Es bestätigt anschließend genau eine Kopie dieser Revision. Eine zweite Variante simuliert einen
Schreibfehler mitten im Abschluss und erwartet SPEC-015 sowie einen unvollständigen Ergebnisstrom.

### SPEC-045 — Entscheidungen bei mehrdeutiger Evidenz

Ein ausgeführtes Modul meldet bei konkurrierenden, fachlich untrennbaren Erklärungen `unbestimmt` gemäß
SPEC-003. Jeder Kandidat behält Kennung, Intervall, Evidenz und Gegenhypothese. Bei einer ausgelassenen
Prüfung bleibt der Ausführungsgrund sichtbar. Für gelieferte Module gelten folgende Entscheidungsfälle.

| LH-FA | Auslöser                                                                                                                                  | Entscheidung und Kontrollfall                                                                                                                                                 |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 14    | Gleichfrequente Quellen ohne trennende räumliche oder zeitliche Evidenz                                                                   | Gemeinsame Energie als ungeklärt ausweisen. Ohne Quellenmerkmale bleibt die Liste sicherer Zuordnungen leer.                                                                  |
| 17–21 | Vibrato gegen Tonwechsel, Tremolo gegen Anschläge, Delay gegen Rhythmus, Reverb gegen Quellenausklang oder Distortion gegen Eigenobertöne | Bei fehlender Trennbarkeit erhält der betroffene Detektor das Urteil unbestimmt. Das Urteil anderer Detektoren bleibt erhalten.                                               |
| 22–23 | Überlagerte Effekte oder unaufgelöste Kopien                                                                                              | Alle plausiblen Erklärungen mit eigener Kennung erhalten. Jeder nicht identifizierbare Einzelparameter trägt null und den Grund. Ein gesicherter Gruppenbefund bleibt gültig. |
| 25    | Instrumentalstück mit gleich plausiblen Wiederholungsgruppen                                                                              | Die Gruppen erhalten Alternativstatus. Fehlt tragfähige Struktur, bleibt die Refrainentscheidung unbestimmt.                                                                  |
| 40    | Ziel und Begleitspur teilen einen untrennbaren Anteil                                                                                     | Für den Anteil unbestimmt melden und im Standardlauf die Originalsamples erhalten.                                                                                            |
| 48    | Keine geprüfte Struktur erklärt die Beobachtung im vereinbarten Fehlerbereich                                                             | Bei ausgeschöpftem Modellraum Modellabweichung melden, bei unvollständiger Suche unbestimmt samt Abdeckung.                                                                   |
| 75    | Zwei verschiedene renderbare Patches sind gemäß LH-QA-26 gleichwertig                                                                     | Beide Patchkennungen als Alternativen ausgeben. Die Sortierung wählt ausschließlich die Darstellungsfolge.                                                                    |
| 97    | Kreuzung mit gleichwertigen Spurfortsetzungen                                                                                             | Gesicherte Identitäten am letzten eindeutigen Fenster beenden und beide Anschlüsse als Kandidaten führen. Stille erzeugt keine gesicherten Partials.                          |
| 128   | Ähnliche Abschnitte oder gleichzeitig aktive Instrumente                                                                                  | Überlappende Labels mit eigener Evidenz führen. Bei fehlender Trennbarkeit bleibt die Einzelzuordnung offen.                                                                  |

**Prüfpaar.** Zwei identische Kopien mit identischer Kanalposition liefern dieselbe Mischung wie eine
einzelne Kopie doppelten Pegels. Die Analyse darf daraus keine gesicherte Stimmenzahl ableiten.
Beim Export und erneuten Einlesen bleiben Alternativen, fehlende Werte und ihre Gründe erhalten.

### SPEC-046 — Zeitauflösung, Medien und Zustandsgrenzen

**LH-FA-13.** Der Export rundet absolute Positionen auf den nächsten Tick, halbe Ticks nach oben.
Jede Note behält ihre eigene Endposition auch bei überlappender gleicher Tonhöhe. Für positive Solldauer
darf das Ende frühestens einen Tick nach dem Beginn liegen. Der Export prüft nach dieser Korrektur
Beginn und Dauer separat gegen die 10-ms-Grenze. Bei Überschreitung stoppt die Freigabe mit SPEC-087.
Bei 120 BPM und 960 Ticks je Viertel liefern [0, 0,1 ms) und [0, 125 ms) auf getrennten Kanälen
die Tickintervalle [0,1) und [0,240). Die unabhängige Rücklesung muss beide Enden getrennt erkennen.

**LH-FA-28 und LH-FA-153.** Ein ungültiges Format oder eine Blocklänge außerhalb der im Plan erlaubten
Kapazität scheitert vor dem ersten Zugriff mit SPEC-012. Ein gültiger Restblock mit einem Frame ist zulässig.
Ein Verbindungsfehler bricht den Lesepfad mit technischer Diagnose am ersten offenen Frame ab.
Die letzte bestätigte Revision bleibt erhalten. Bei erreichbarem Ergebnisziel folgt ein fehlerhafter
Abschluss mit der letzten bestätigten Position. Bei ausgefallenem Ziel greift SPEC-015.
Eine bekannte, überbrückbare Lücke folgt SPEC-013. Ein Verbindungsverlust gilt nicht als reguläres EOF.

**LH-FA-33, LH-FA-34 und LH-FA-149.** Vor dem Rendern prüft die Planung je Komponente die bekannte Einheit,
0 ≤ Beginn < Ende ≤ Auftragslänge und eine eindeutige Kanalabbildung.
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

| LH-FA | Regel vor Übernahme einer Revision                                                                                                                                                                                                 |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 36    | Liefert ein vollständig ausgewerteter Durchgang keine zulässige zusätzliche Komponente mit ausreichender Verbesserung gemäß LH-FA-38.a, endet die Erweiterung mit dem bisherigen Modell und dem Grund „keine zusätzliche Evidenz“. |
| 46    | Fehlt der vereinbarte Vergleichsausschnitt oder ist der Score ungültig, bleiben Rang und Score null mit Grund. Ein ausdrücklich geplantes In-Sample-Profil behält eine eigene Vergleichsgruppe.                                    |
| 52    | Die Planung zählt freie Kennungen nach der Bindung erneut. Ein abweichender Zähler oder ein unzulässiges Komplexitätsgewicht macht den Kandidaten ungültig und schließt ihn aus der Rangbildung aus.                               |
| 53    | Eine unzulässige Störung oder undefinierte Zielfunktion liefert den Status „nicht auswertbar“ samt Parameter und Richtung. Die Probe ändert die Ausgangsrevision nicht.                                                            |
| 88    | Fehlende Anregung lässt das Ergebnis unsicher. Unzulässige Annahmen stoppen die Planung mit SPEC-011. Beim Budgetende liefert SPEC-014 die beste gültige Hypothese mit Teilstatus oder ausdrücklich keinen Kandidaten.             |
| 109   | Im Paarmodus ist die zeitlich passende Referenz Pflicht. Fehlt sie, folgt SPEC-011 vor der Schätzung. Blindanalyse setzt einen eigenen Auftrag voraus.                                                                             |

**LH-FA-141.** Für Profilbindung, Teilwerte und Revisionsannahme gilt LH-FA-141.a.
Die Planung prüft jedes Gewicht auf Endlichkeit und einen Wert ≥0. Für jedes positive
Gewicht ist eine endliche Skala größer null Pflicht. Ein Verstoß ergibt SPEC-011 mit Schlüssel und Term
vor dem ersten Rendering. Eine fehlende Skala bei Gewicht null ist zulässig. Harte Bedingungen gelten weiter.
Bei Teilwert 6, Skala 3 und Gewicht 0,5 beträgt der Beitrag 1. Bei gleicher Konfiguration mit Skala null
entsteht kein Score. Ein verworfener Versuch ersetzt niemals die beste gültige Revision.

### SPEC-048 — Referenzzustände und Grenzen des Synthesegraphen

Die folgenden Regeln präzisieren die Referenzprofile. Abweichende gelieferte Profile deklarieren ihre
Grenzen vor der Planung und erfüllen die jeweils verbindlichen Qualitätsgrenzen.

| LH-FA | Randbedingung und erwartete Zustandsänderung                                                                                                                                                                                                     |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 58    | Das Referenzprofil prüft 0,1 und 0,9 als eingeschlossene Grenzen. Der positive Bereich ist [0, Pulsweite). Reset setzt die normierte Startphase vor der Samplebildung. Bei 100 Positionen j/100 sind 10 bzw. 90 Positionen positiv.              |
| 63    | Bei Nullzustand und Nullanregung bleibt jede Verzögerungsleitung still. Bei positiver Dämpfung sinkt die Energie einer frei ausklingenden Referenzsaite je vollständigem Umlauf.                                                                 |
| 64    | Auch am oberen Resonanzrand gelten die vor Aktivierung gebundene Amplitudengrenze und LH-QA-37. Vor Freigabe eines Frames prüft der Schutzpfad Endlichkeit und den kleineren Wert aus Profilgrenze und Standardgrenze 16 im Standardprofil.      |
| 67    | Ein offener optionaler Audioeingang liefert Stille, ein additiver Steuerport null, ein multiplikativer Faktor eins. Bei Feedbackgain null wird der Rückführungsbeitrag null. Die Zyklusprüfung bleibt aktiv.                                     |
| 68    | Noten außerhalb 0–127 und unbekannte Freigabekennungen erzeugen eine Diagnose. Eine veraltete Kennung kann keine Ersatzstimme beenden. Am Abschnittsende werden alle noch zugeordneten Stimmen freigegeben.                                      |
| 78    | Ohne Vorgabe startet jede Kanalhistorie bei null. Für den Tiefpass mit Anfangswert v und Eingang null ist der erste Wert Pol mal v bei vorherigem Eingang null. Das Profil verlangt 0 < fc < fs/2 einschließlich gültiger innerer Profilgrenzen. |
| 131   | Der autonome Zweig führt die Folge aus dem gespeicherten Startwert auch bei Nullanregung fort. Bei Startwert null bleibt die Folge null. Ein externer Anregungszweig mit Nullzustand und Eingang null bleibt still.                              |
| 133   | Der Plan zählt alle gleichzeitig benötigten Unterstimmen und Module vor der Aktivierung. Überschreitet die Summe das Budget, meldet er SPEC-011 mit Bedarf und Limit und verwirft den neuen Plan.                                                |

### SPEC-049 — Messgültigkeit und Schutz bei Signalbearbeitung

| LH-FA    | Prüfung und Ergebnis                                                                                                                                                                                                                         |
| -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 91       | Bei zu kurzer Eingabe nennt der Bericht je Band die fehlende Fensterlänge. Ohne gültiges duales Fenster bleibt die Analyse verfügbar und der inverse Pfad gesperrt.                                                                          |
| 92       | Bei Betrag null sind Phase und alle angrenzenden Frequenzdifferenzen unbestimmt. Nicht endliche Eingaben ergeben SPEC-012. Nicht ganzzahlige, vertauschte oder außerhalb [1−N, M−1] konfigurierte Laggrenzen ergeben SPEC-011 vor der Suche. |
| 94       | Eine nicht perfekt rekonstruierende Bank trägt den Profilstatus eingeschränkt. Der Bericht enthält nach Laufzeitausgleich maximale absolute Sampleabweichung, Testsignal und gültigen Bereich.                                               |
| 100      | Jeder Leistungsbin muss endlich und ≥0 sein. Ein negativer oder nicht endlicher Bin liefert SPEC-012 mit Kanal, Fenster und Bin vor jeder Normierung.                                                                                        |
| 106      | Bei deaktivierter Dynamik eines Bandes durchläuft das Teilband den Latenzausgleich mit Gain eins. Der Vergleich gegen dieselbe neutrale Filterbank prüft die Summe gemäß LH-QA-60.                                                           |
| 112      | RT60 mit einem erreichten Pegel G nach LH-FA-112.a unter oder gleich −25 dB, aber über −35 dB, trägt den Status `extrapolated` und nennt den Messbereich als Grund. Bei höherem G oder einem Rechenwert unter 0,1 s bleibt RT60 unbestimmt, EDT bei G über −10 dB oder verfehlter Streuungsprüfung.                                              |
| 113      | Eine instabile inverse Hypothese beendet den Renderlauf vor Ausgabe der betroffenen Samples. Die Diagnose nennt die letzte stabile Position. Das Original bleibt erhalten.                                                                   |
| 143, 144 | Jede Reparaturmaske muss zur Kanalzahl und Framezahl passen. Intervalle erfüllen 0 ≤ Start < Ende ≤ Länge. Unvereinbare Angaben derselben Quelle und Schadensklasse zum selben Sample ergeben SPEC-012 vor Bearbeitung. Überlappende Marken verschiedener Klassen folgen der Priorität aus LH-FA-144.a. |
| 147      | Das Zweitonprofil verlangt zwei verschiedene positive Testfrequenzen unter Nyquist. Jedes ausgewertete Produkt muss im deklarierten Messband unter Nyquist liegen. Bei Verletzung folgt SPEC-011 vor Anregung.                               |
| 155      | Fehlende Pflichtreferenz, ungültige Anregungsdefinition oder unvereinbares Sollraster führen vor der Messung zum technischen Fehler SPEC-011. Ein gültiges Profil mit zu schwacher tatsächlicher Anregung liefert fachlich unbestimmt.       |
| 156 | Bei ungültiger Modulwahl greift SPEC-011. Transportfehler und Wiederverbindung folgen SPEC-067. |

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
Vor einer Lücke verfallen angefangene Fenster, das nächste beginnt am Ende der Lücke. Ein Abbruch liefert
angefangene Fenster als nicht endgültige Messungen. Vorgaben und Grenzen der Fenster stehen in SPEC-121.
Die Ausgabe ordnet zuerst nach Fensterbeginn und dann nach Kanalindex ab null. Für diesen Auftrag entstehen
genau zwei Messungen und ein Abschluss. Ein WAV mit leerem Datenbereich liefert nur den Abschluss [0,0).

| Intervall   | Gültige Frames | Quadratsumme | RMS in FS | Peak in FS |           RMS in dBFS |
| ----------- | -------------: | -----------: | --------: | ---------: | --------------------: |
| [0,1024)    |           1024 |          128 |    √(1/8) |        0,5 |    −9,030899869919436 |
| [1024,1025) |              1 |            0 |         0 |          0 | null mit Grund Stille |

Die Kontrolle berechnet die Quadratsumme aus den Integercodes dividiert durch 32768².
Der Vergleich verlangt exakte Positionen, Kanalindizes, Status und Ereigniszahlen. Für diese Probe gelten
absolute Fehlergrenzen von 10⁻⁶ FS und 10⁻⁵ dB. Strengere Grenzen des Lastenhefts behalten Vorrang.
Als Gegenprobe teilt die Bibliothek die Eingabe in 63, 961 und 1 Frames und danach in 1025 einzelne Frames.
Beide Aufteilungen liefern dieselben Zeitbereiche und Messwerte gemäß SPEC-025.

### SPEC-051 — Ereignisfelder im JSONL-Referenzauftrag

Der Driven Adapter schreibt je bestätigtem Datensatz ein UTF-8-Objekt mit abschließendem LF.
Die Schlüsselreihenfolge ist für den Vergleich unerheblich. Die nachstehenden Schreibweisen binden die
Feldwerte des Referenzauftrags für Schema 1.0 gemäß SPEC-003 und SPEC-027.

| Feld                                         | Typ und Regel                                                                            |
| -------------------------------------------- | ---------------------------------------------------------------------------------------- |
| schema_version                               | Zeichenkette „1.0“                                                                       |
| analysis_id, module_id, event_id, section_id | Nicht leere Zeichenketten. Die Analysekennung ist je Lauf neu.                           |
| revision, start_frame, end_frame             | Nichtnegative Ganzzahlen mit start_frame ≤ end_frame                                     |
| rate_hz                                      | Positive ganze Zahl der ursprünglichen Zeitbasis                                         |
| channel                                      | Bei Messungen Kanalindex ab null, beim Abschluss null                                    |
| kind                                         | Für diesen Auftrag „measurement“ oder „completion“                                       |
| execution                                    | „executed“, „not_executed“ oder „technical_error“                                        |
| detection, confidence, model                 | Bei Pegelmessung und Auftragsabschluss jeweils JSON-null                                 |
| final                                        | Boolescher Wert, bei beiden Messungen und beim Abschluss wahr                            |
| values                                       | Objekt mit eindeutigen Feldnamen. Jeder Messwert enthält value, unit, status und reason. |
| completion_status                            | Bei Messungen null, beim Abschluss „complete“, „incomplete“, „cancelled“ oder „failed“   |

**Lesebeispiel.** Die Tabelle stellt drei aufeinanderfolgende Zeilen mit der Beispielkennung „A“ dar.
Alle tragen section_id „0“, rate_hz 48000, revision 0 und execution „executed“.

| module_id | event_id | kind        | channel | start_frame | end_frame | completion_status |
| --------- | -------- | ----------- | ------: | ----------: | --------: | ----------------- |
| level     | 0:0      | measurement |       0 |           0 |      1024 | null              |
| level     | 1024:0   | measurement |       0 |        1024 |      1025 | null              |
| analysis  | end      | completion  |    null |           0 |      1025 | complete          |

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

| Zustand und Aufruf                                        | Wirkung                                                         | Rückgabe                                             |
| --------------------------------------------------------- | --------------------------------------------------------------- | ---------------------------------------------------- |
| Aktiv, Ziel meldet Rückstau nach 1024 verbrauchten Frames | Revision 0 zurückhalten und weitere Leseanforderungen pausieren | 1024 verbraucht, Ziel blockiert                      |
| Ziel blockiert, Verarbeitung fortsetzen                   | Zuerst dieselbe Revision erneut anbieten                        | Bei erneutem Rückstau null weitere Frames verbraucht |
| Aktiv, reguläres Ende                                     | Restfenster einmal bilden, danach Abschluss anbieten            | Nach Bestätigung abgeschlossen                       |
| Abschluss blockiert, erneut abschließen                   | Nur ausstehende Ausgaben zustellen                              | Keine erneute Fensterbildung                         |
| Abgeschlossen, erneut abschließen                         | Gespeicherten Abschluss zurückgeben                             | Keine weitere Ausgabe                                |
| Aktiv, Benutzerabbruch                                    | Einlesen stoppen, vorläufige Befunde als Teilstand erhalten     | Abgebrochen bei erreichbarem Ziel                    |
| Terminaler Zustand, weitere PCM-Übergabe                  | Block unverändert zurückweisen                                  | Null Verbrauch und SPEC-086                          |
| Terminaler Zustand, Reset                                 | Historie leeren und neue Analysekennung vergeben                | Bereit gemäß SPEC-033                                |

**Ende durch Grenze oder Fehler.** Weist das Ziel ein Ereignis mit SPEC-014 ab, entfallen alle noch nicht bestätigten
Ereignisse. Der Dienst bietet den Abschluss an, bei einem regulären Lauf als `incomplete`. Ein schon feststehendes
`cancelled` oder `failed` bleibt. Die Diagnose nennt SPEC-014, sofern der Lauf keine frühere hat. Fällt das Ziel aus,
endet der Lauf ohne bestätigten Abschluss. Das Intervall des Abschlusses endet an der bestätigten Eingabeposition.

Der Dienst verarbeitet Frames in Schritten, die bis zur nächsten fälligen Ausgabe oder zum Ende des Blocks reichen.
Scheitert ein Modul, endet der Lauf nach diesem Schritt. Ausgaben der übrigen Module bleiben nach SPEC-030 erhalten,
ihre angefangenen Fenster folgen wie bei einem Abbruch. Danach kommt der Abschluss `failed`, die Diagnose nennt das
gescheiterte Modul. Der Schritt zählt als verbraucht, auch wenn kein Modul ihn ganz verarbeitet hat. Scheitert ein
Modul erst am Laufende, schließen die übrigen regulär ab. Scheitern mehrere, nennt die Diagnose das erste.

Meldet die Quelle im Lesebetrieb einen technischen Fehler, folgen die angefangenen Fenster wie bei einem Abbruch und
danach der Abschluss `failed`. Dasselbe gilt für einen Block oder eine Lücke, die nicht an die letzte Position
anschließt. Die Diagnose nennt den ersten nicht gelesenen Frame und den Code der Ursache, ohne eigenen Code SPEC-012.
Erreicht die Quelle im Lauf die Längengrenze aus SPEC-026, ist der Abschluss stattdessen `incomplete` mit SPEC-014.
Scheitert dabei oder bei einem Abbruch ein Modul am Teilstand, endet der Lauf als `failed` mit dem Modulfehler.

Mit dem Laufende stehen die Ausgaben fest. Ein späterer Aufruf von Abschluss oder Abbruch stellt nur noch
Ausstehendes zu, PCM erhält SPEC-086 auch vor der Bestätigung des Abschlusses. Ein zurückgewiesener Block ändert den
Lauf nicht. Der Aufrufer kann an derselben Position mit gültigen Frames fortfahren oder den Lauf beenden.

Ein technischer Zielausfall hat Vorrang vor einem noch unbestätigten Abschluss. Die Bibliothek gibt SPEC-015
an den Aufrufer zurück. Die CLI schreibt die Diagnose auf stderr. Bei vollständig bestätigtem Erfolg gilt
Exitcode 0, auch bei fachlich unbestimmten Werten. Eine überbrückte Lücke nach SPEC-013 ändert den Exitcode nicht.

| Exitcode | Anlass                                        | Zugeordnete Codes                                |
| -------: | --------------------------------------------- | ------------------------------------------------ |
|        0 | Vollständig bestätigter Abschluss             | keiner, SPEC-013 als Hinweis                     |
|        1 | Technischer Ein-, Ausgabe- oder Ablauffehler  | SPEC-012, SPEC-015, SPEC-086, SPEC-087, SPEC-088, SPEC-105, SPEC-111, SPEC-117, SPEC-122 |
|        2 | Ungültige Argumente, Konfiguration, Ressource | SPEC-011, SPEC-016                               |
|        3 | Unvollständiger Abschluss durch ein Limit     | SPEC-014                                         |
|        4 | Bestätigter Benutzerabbruch                   | keiner, SPEC-014 als Hinweis                     |

Eine Grenze, die schon die Planung überschritten sieht, führt zu SPEC-011 und Exitcode 2. Erst eine im Lauf
erreichte Grenze führt zu SPEC-014. Die Ergebnisablage ist davon ausgenommen: Ihre absehbare Überschreitung
ergibt einen Hinweis im Plan nach SPEC-067, der Auftrag darf starten. Bei mehreren Ursachen gilt der Code des ersten
verbindlichen Endzustands.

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

| Feld im Fallmanifest           | Inhalt und Prüfung                                                    |
| ------------------------------ | --------------------------------------------------------------------- |
| case_id, group_id              | Eindeutiger Fall und ursprüngliche Quellgruppe                        |
| input_digest, reference_digest | Fingerabdrücke der tatsächlich gelesenen Eingabe und Sollbeschreibung |
| profile_id, profile_version    | Festes Auswerteprofil mit Fenstern, Grenzen und Zuordnungsregel       |
| rate_hz, channels, frame_count | Zeitbasis, geordnete Kanäle und erwartete Nutzlänge nach Dekodierung  |
| evaluation_frame               | Vorab gebundener Auswertepunkt bei einem Clipurteil                   |
| expected_intervals             | Sollstatus und Kennung je halboffenem Intervall in Originalframes     |
| eligibility, exclusion_reason  | Eignung je Messgröße mit vorab dokumentierter Begründung              |
| source_kind, seed              | Herkunft und gegebenenfalls Startwert des Referenzgenerators          |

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
an einer Intervallgrenze. Ein Sollintervall [a,b) zählt genau dann, wenn
die Fenstermitte bei oder nach a und vor b liegt.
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

Die Sollfrequenz f und die Schätzung g sind positiv und in Hz angegeben.
Die Kosten entsprechen dem Betrag der Tonhöhendifferenz in Cent.

**d(f, g) = 1200 · abs(log₂(g / f))**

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

| Sollposition | +20 Cent |                    −40 Cent |
| ------------ | -------: | --------------------------: |
| 0 Cent       |       20 |                          40 |
| 60 Cent      |       40 | 100, außerhalb der Toleranz |

Die lokale Wahl der nächsten Vorhersage für 0 Cent ließe die zweite Sollposition frei.
Die vollständige Zuordnung verbindet 0 mit −40 und 60 mit +20. Sie liefert zwei Treffer und einen
Medianfehler von 40 Cent. Der F1-Wert beträgt eins, das Ziel von 25 Cent für die Frequenz bleibt verfehlt.
Der Bericht führt beide Entscheidungen getrennt.

**Aggregation.** Bei m Paaren, r Solltönen und p gesicherten Schätzungen ergeben sich drei Zähler.

- Treffer (TP) = m
- Verpasste Solltöne (FN) = r − m
- Ungepaarte Schätzungen (FP) = p − m

Für jede Polyphoniegruppe und für das gesamte Korpus summiert der Prüfer zunächst die drei Zähler.

##### Micro-F1

Anschließend berechnet er den Micro-F1 aus den summierten Zählern.

**F₁ = (2 · TP) / (2 · TP + FP + FN)**

Eine leere Summe im Nenner ergibt „keine auswertbaren Ereignisse“.
Die Medianbildung verwendet die absoluten Fehler aller Treffer aus stabilen Referenzintervallen.
Bei gerader Trefferzahl gilt das arithmetische Mittel der beiden mittleren Fehler.

| Fenster                              | Soll | Gesichert | Paare |   TP |   FP |   FN |
| ------------------------------------ | ---: | --------: | ----: | ---: | ---: | ---: |
| Akkord                               |    3 |         3 |     2 |    2 |    1 |    1 |
| Einzelton mit unbestimmtem Urteil    |    1 |         0 |     0 |    0 |    0 |    1 |
| Tonloser Abschnitt mit falscher Note |    0 |         1 |     0 |    0 |    1 |    0 |
| Stille ohne Befund                   |    0 |         0 |     0 |    0 |    0 |    0 |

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

| Erwartung | Erkannt   | Nicht erkannt | Unbestimmt       | Technischer Fehler oder fehlender Pflichtbefund |
| --------- | --------- | ------------- | ---------------- | ----------------------------------------------- |
| Positiv   | TP        | Verpasst      | Unsicher positiv | Ausfall positiv                                 |
| Negativ   | Fehlalarm | TN            | Unsicher negativ | Ausfall negativ                                 |

Pro Effekt und Kanalmodus zählen alle Einträge der ersten Zeile für den positiven Nenner P und alle Einträge
der zweiten Zeile für den negativen Nenner $N$.

##### Sensitivität und Spezifität

```math
\text{Sensitivität} = \frac{\mathrm{TP}}{P},\qquad 100\,\mathrm{TP} \ge 85\,P
```

```math
\text{Spezifität} = \frac{\mathrm{TN}}{N},\qquad 100\,\mathrm{TN} \ge 90\,N
```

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

```math
N_{\min}=\left\lceil\frac{3f_s}{r}\right\rceil.
```

Die Beobachtung muss zusammenhängend sein. Bei 0,5 Hz und 48 kHz sind es 288 000 Frames.
Ein einzelner verlorener Frame trennt die Beobachtung in zwei Teile. Die Prüfung dokumentiert beide Längen.

**Einheiten.** Die beobachtete Verzögerung in Frames wird vor dem Vergleich mit $1000/f_s$ multipliziert.
Im sinusförmigen Referenzprofil ist die Tiefe die halbe Differenz aus oberem und unterem Verzögerungswert.
Eine in Frames gelieferte Spitze-Spitze-Differenz von 96 bei 48 kHz entspricht 1 ms Tiefe.
Für die Rate wird der Betrag der Abweichung in Hz gegen $\max(0{,}1r,0{,}05\,\mathrm{Hz})$ geprüft.
Die Nenner für relative Fehler beziehen sich auf die Sollrate.

| Sollrate | Zulässige absolute Abweichung | Untere und obere zulässige Schätzung |
| -------- | ----------------------------: | ------------------------------------ |
| 0,2 Hz   |                       0,05 Hz | 0,15 und 0,25 Hz                     |
| 0,5 Hz   |                       0,05 Hz | 0,45 und 0,55 Hz                     |
| 2 Hz     |                        0,2 Hz | 1,8 und 2,2 Hz                       |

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
und einem korrekt erkannten Kein-Akkord-Bereich von 0,5 s ergibt sich $1{,}5/2=0{,}75$, also 75 %.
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

| Messpunkt          | Auslöser                                                | Auswertung                                 |
| ------------------ | ------------------------------------------------------- | ------------------------------------------ |
| Laufbeginn         | Freigabe des vorbereiteten Referenzauftrags             | Nullpunkt für die Auftragsdauer            |
| Evidenz bereit     | Der letzte erforderliche Frame ist verfügbar            | Beginn der Rechen- und Wartezeit je Befund |
| Ereignis bestätigt | Der Driven Adapter bestätigt die Übernahme              | Ende der gemessenen Bereitstellungszeit    |
| Laufende           | Abschluss bestätigt und auftragsbezogene Arbeit beendet | Ende der Auftragsdauer                     |

Für 60 Sekunden bei 48 kHz entstehen 2 880 000 Frames je Kanal. Bei 1024 Frames je Block sind das 2812
volle Blöcke und 512 Restframes. Ein Lauf mit 59 s Dekodierung und Analyse sowie 2 s ausstehender Ausgabe
benötigt 61 s. Die drei Wiederholungen mit 59, 61 und 62 s ergeben 61 s Median und verfehlen LH-QA-01.
Die Auswertung berichtet zusätzlich die längste Zeit zwischen fälligen bestätigten Zwischenständen.
Eine frühe vorläufige Ausgabe ersetzt keine später fällige Aktualisierung.

**Speicher.** Der Messprozess liest ab Start wenigstens einmal pro Sekunde die Resident-Set-Größe des
Analyseprozesses und jedes zugehörigen Kindprozesses. Er kennzeichnet Prozesse durch Kennung und Startzeit.
Der Spitzenwert ist das Maximum der gleichzeitig erhobenen Summen. Die Summe zeitlich getrennter Maxima
ist als Vergleichswert ungeeignet. Das Messwerkzeug selbst läuft außerhalb der beobachteten Prozessgruppe.

| Zeitpunkt | Hauptprozess | Kind A | Kind B |   Summe |
| --------- | -----------: | -----: | -----: | ------: |
| 0 s       |      110 MiB | 40 MiB |  0 MiB | 150 MiB |
| 1 s       |      130 MiB | 65 MiB | 20 MiB | 215 MiB |
| 2 s       |      125 MiB | 35 MiB | 40 MiB | 200 MiB |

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
und Revision. Er prüft die ursprüngliche Reihenfolge der Revisionen vor der Sortierung. Eine erneute Zustellung
mit gleichem Schlüssel, gleicher Revision und gleichem Inhalt entfernt bereits der Empfänger nach LH-FA-08.a.
Der gespeicherte Ergebnisstrom enthält jede Revision genau einmal. Eine dort doppelt geschriebene finale Revision
ist ein Fehler, auch wenn beide Werte gleich sind.
Die Prüfung meldet den ersten abweichenden Feldpfad mit beiden Werten und der zugehörigen Revision.

**LH-QA-06.** Das unabhängige Zählmodul benötigt nur das Audioblockprofil und führt einen Zähler je Abschnitt.
Es addiert die tatsächlich verbrauchten Frames und veröffentlicht beim Abschluss den Gesamtwert.
Die Planung bindet es neben der Pegelmessung und wiederholt den Auftrag anschließend ohne das Zählmodul.

| Variante                     | Erwartete Beobachtung                                                                                                     |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| Referenzeingabe aus SPEC-050 | Der Zähler meldet 1025 Frames, die Pegelwerte stimmen mit den beiden Sollfenstern überein.                                |
| Leere gültige Datei          | Der Zähler meldet beim Abschluss null. Das Pegelmodul erzeugt keine Messung.                                              |
| Doppelte Modulkennung        | Die Planung lehnt die Registrierung vor dem ersten Quellenzugriff ab.                                                     |
| Zähler wieder entfernt       | Die Pegelrevisionen entsprechen wieder dem Einzelauftrag mit unveränderten Schlüsseln nach Normierung der Analysekennung. |

Der Zähler belegt die Erweiterbarkeit der Registrierung. Zusätzlich führt jedes gelieferte Modul die drei
eigenen Fälle aus dem Lastenheft mit den zugehörigen fachlichen Qualitätsprofilen aus.

### SPEC-060 — Vergleich von Audioprofilen und strukturierten Daten nach LH-QA-10

Der Prüfauftrag legt einen Weg je Eingabeprofil, Ausgabeprofil und Konvertierungsmodus fest. Jeder Weg benennt
die unabhängige Lesekomponente und den erwarteten Vergleich. Ein Fehler im Import beendet den betreffenden Weg
vor dem Export. Der Bericht hält die letzte erfolgreich geprüfte Grenze fest.

| Weg                                     | Unabhängiger Sollwert                                        | Vergleich nach Rücklesung                                           |
| --------------------------------------- | ------------------------------------------------------------ | ------------------------------------------------------------------- |
| PCM-Integer mit identischer Bittiefe    | Ursprüngliche Codes je Frame und Kanal                       | Originalreihenfolge, Rate, Länge und Stufenabweichung nach LH-FA-31 |
| Endliches Float32 im unveränderten Pfad | 32 Bits je Wert vor dem Dekodieren                           | Vergleich sämtlicher Bits einschließlich des Vorzeichens bei null   |
| PCM mit geänderter Bittiefe             | Unabhängig skalierter und gerundeter Idealcode               | Fehler in Zielstufen und separat gemeldete Übersteuerung            |
| Verlustbehafteter Datenstrom            | Dekodierte Referenz mit bekannter Verzögerung und Auffüllung | Leserfolg, Kanalzahl und korrigierte Dauer gemäß LH-QA-10           |
| JSON, JSONL und CSV                     | Fachliche Ereignisse vor dem Serializer                      | Schlüssel, Revisionsfolge, Typen, Einheiten, Status und Wertpfade   |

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
eine neue Revision nach finaler Veröffentlichung erzeugen jeweils eine Diagnose mit dem ersten betroffenen Schlüssel.
Die Auswertung prüft zunächst die Konsistenz des Stroms und danach die Gleichheit der fachlichen Ereignisse.
Damit bleiben doppelte Ausgaben auch dann sichtbar, wenn eine spätere Revision denselben Endwert enthält.

### SPEC-061 — Verarbeitung lokaler Spektralmaxima für LH-FA-04 und LH-FA-05

Das technische Vergleichsprofil beschreibt die Zwischengrößen des Detektors und erlaubt den isolierten
Vergleich von Spektralbildung, Partialzuordnung und zeitlicher Verfolgung. Der Qualitätsprüfer aus SPEC-054
verwendet ausschließlich die publizierten Tonereignisse. Die internen Kandidaten bleiben bei der Analyse.

**Fenster und Stützpunkte.** Der Plan hält Originalrate, Fensterlänge N, Hop H, Transformationslänge K ≥ N
und Fenstersumme fest. Die Binfrequenz ist k · fₛ / K. Für K=N gilt die Formel aus LH-FA-04.a.
Eine Vergrößerung von K verdichtet die Frequenzstützstellen. Die Beobachtungsdauer bleibt N/fₛ.
Bei 48 kHz, N=2048 und K=4096 liegen zwei benachbarte Bins 11,71875 Hz auseinander.
Die gültige volle Beobachtung umfasst weiterhin 2048/48000 Sekunden.

Das Vergleichsprofil markiert ein inneres Maximum, wenn der Wert links streng kleiner und der Wert rechts
höchstens gleich groß ist. Damit erhält ein zweifaches Plateau nur einen Startindex. Ein flaches Spektrum
ohne positive Prominenz erzeugt keine gesicherte Frequenz. Die Ränder besitzen jeweils einen Nachbarn.
Eine leere Fenstersumme ist bei der Profilprüfung unzulässig.

Für drei positive Amplituden um ein isoliertes Maximum k setzt der Schätzer a, b und c auf die natürlichen
Logarithmen der Amplituden links, in der Mitte und rechts. Bei negativer Krümmung d = a − 2b + c ergibt sich
für den Versatz δ und die verfeinerte Frequenz bei |δ| ≤ 0,5

| Größe                      | Berechnung            |
| -------------------------- | --------------------- |
| Versatz in Bins            | δ = (a − c) / (2 · d) |
| Verfeinerte Frequenz in Hz | f̂ = (k + δ) · fₛ / K  |

Bei ungültiger Krümmung, Nullamplitude eines
Nachbarn oder Randlage bleibt die ganzzahlige Binposition mit ausgewiesenem Verfeinerungsstatus erhalten.
Für (a,b,c)=(−3,−1,−2) ergeben sich d = −3 und δ=1/6. Ein Austausch der Nachbarn kehrt das Vorzeichen um.

**Harmonische Zuordnung.** Jeder Peak besitzt Kennung, Frequenz, Energie und Gültigkeitsintervall.
Das Profil deklariert die höchste geprüfte Ordnung und die zulässige Frequenzabweichung je Ordnung.
Ein Maximum der Frequenz p erzeugt für jede erlaubte Ordnung h einen Vorschlag p/h im aktiven Bereich.
Vorschläge ohne eigenen Peak am Grundton führt der Bericht nach LH-FA-05.a nur als Alternative.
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

Für gleich lange Fenster mit N ≥ 4 und maximalem positivem Lag k gilt bei Standardüberdeckung

**N − k ≥ ⌈N / 2⌉**. Das entspricht **N ≥ 2 · k**.

Bei 48 kHz ist 3360 die kleinste gültige Länge
für den genannten Suchbereich. Für 3360 Frames bleiben genau 1680 Paare, bei 3359 Frames nur 1679.
Der Plan meldet die unzureichende Länge vor Messbeginn zusammen mit der kleinsten gültigen Länge.
Ein abgeschnittener Strom kann trotz gültiger Planung zu wenig Daten liefern. Dann erhält die betroffene
Beobachtung den Status unbestimmt mit der tatsächlich verfügbaren Paarzahl.

##### Periodenfit für die Verzögerungsspur

**Geschätzte Verzögerung** = b + u · sin(2π · r · t) + v · cos(2π · r · t)

**Tiefe** D = √(u² + v²)

**Phase** φ = atan2(v, u) für D > 0

Für eine vorgegebene Rate r in Hz und Zeitpunkte t in Sekunden minimiert die lineare Anpassung die
Summe der quadrierten Abweichungen zwischen beobachteter und geschätzter Verzögerung.
Die Grundverzögerung b und die Tiefe D stehen in ms, die Phase φ in Radiant.

Für jede getestete Rate verwendet der Vergleich dieselben gültigen Beobachtungen. Ein rangdefizientes
Gleichungssystem erhält einen eigenen Grund. Beispielsweise liefern Abtastungen immer an derselben
Modulationsphase identische Zeilen. Auch viele Wiederholungen dieser Zeile bestimmen keine Tiefe.
Der Bericht trennt die Zahl gültiger Punkte von der tatsächlich beobachteten Phasenabdeckung.
Das Profil hält Ratenraster, Verfeinerung, Energiegrenze und Abstand zu konkurrierenden Modellen fest.

**Kontrollwerte.** Bei r=1 Hz und den vier Phasenpositionen 0, ¼, ½ und ¾ einer Periode seien die beobachteten
Verzögerungen 20, 23, 20 und 17 ms. Die Lösung lautet b=20, u=3 und v=0. Bei 48 kHz entsprechen die vier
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

| Position | Bedeutung                                                           |
| -------- | ------------------------------------------------------------------- |
| t₀       | Erste nutzbare Übergabe des jeweiligen zusammenhängenden Abschnitts |
| t₁       | Letzte für den konkreten Befund benötigte Evidenz am Eingang        |
| t₂       | Fachliche Revision für das Ergebnisziel bereit                      |
| t₃       | Vollständige Übernahme der Revision vom Ziel bestätigt              |

Die Beobachtungszeit beträgt t₁-t₀, die Zeit bis zur Bereitstellung im Kern t₂-t₁ und die Wartezeit am Ziel
t₃-t₂. Für die beobachtete erste Ausgabe zählt t₃-t₀. Der Bericht hält die längste Verzögerung bis zur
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

| Prüfpunkt bei Startzeit 0                                         | Grenze im Referenzlauf                                                                                               |
| ----------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| Erste Grundanalyse                                                | Bestätigung bis einschließlich 250 ms                                                                                |
| Erste Tonkandidaten                                               | Bestätigung bis einschließlich 1 s                                                                                   |
| Modulation bei 0,1 Hz und zusammenhängender ausreichender Evidenz | Drei volle Perioden bei 30 s und bewerteter Befund bis 31 s                                                          |
| Fällige weitere Aktualisierung                                    | Nach ausreichender Beobachtung mindestens eine je Sekunde und höchstens eine Sekunde Verarbeitung je fälligem Update |

Eine bestätigte Lücke stoppt die betroffene Beobachtungsfolge an ihrem linken Rand.
Bei fünf Sekunden vor einer Lücke und 25 Sekunden danach erreicht die zweite Folge erst nach weiteren
fünf Sekunden die nötigen 30 Sekunden. Die Lücke selbst bleibt als Verlust mit beiden Zeitgrenzen im Bericht.
Für die Grundanalyse gelten weiterhin die Fristen aus LH-QA-12 im neuen gültigen Abschnitt.

### SPEC-064 — Schutzprüfung vor Verarbeitung nach LH-QA-13

Der Dateiauftrag behandelt die im Header angekündigte Länge als ungeprüfte Eingabe. Er prüft erst Format,
Rate und Kanalbelegung, dann die aus Größenangaben berechneten Bereiche. Für eine Feldposition a und eine
bekannte Gesamtlänge L gilt zunächst $0\le a\le L$. Eine Länge n ist nur bei $0\le n\le L-a$ zulässig.
Diese Reihenfolge erlaubt die Prüfung auch bei einer absichtlich übergroßen Längenangabe.
Der Platzhalter für eine unbekannte Länge nach LH-FA-26.a ist keine Längenangabe, für ihn gilt n = L − a.

Der Import prüft die tatsächliche Dateigröße unabhängig von der Größe des Audiochunks. Das Full-Profil
vergleicht die Dateigröße in Bytes gegen $4\cdot1024^3$ und prüft die Obergrenzen von acht Kanälen und 192 000 Hz
zusammen mit den jeweiligen Formatgrenzen. Die allgemeine Höchstzahl an Kanälen erweitert kein engeres
Codecprofil. Eine Datei mit zulässiger Größe kann nach Dekompression ein höheres Speicherbudget verlangen.

| Gegenprobe                               | Erwartete Entscheidung und Nachweis                     |
| ---------------------------------------- | ------------------------------------------------------- |
| L=44, a=44, n=0                          | Leerer Bereich an der letzten zulässigen Grenze         |
| L=44, a=43, n=2                          | SPEC-012 vor dem Lesen des zweiten Bytes                |
| a größer als L und n=0                   | SPEC-012 bereits bei der Positionsprüfung               |
| Pflichtmodell mit abweichender Prüfsumme | SPEC-016 vor Bindung an einen aktiven Auftrag           |
| Lokaler Auftrag mit gesperrtem Netzwerk  | Vollständiger lokaler Durchlauf ohne Verbindungsversuch |
| Externer Auftrag mit falscher Anmeldung  | Ablehnung vor Übernahme des ersten Audioblocks          |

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

Hier bezeichnet der Index i den Istwert und der Index s den Sollwert.
Die Frequenzen f stehen in Hz. Die Amplituden A verwenden denselben linearen Bezug.

```math
e_f = \frac{\lvert f_i-f_s\rvert}{f_s}
```

```math
e_L = \lvert 20\log_{10}(A_i/A_s)\rvert
```

Die Sollfrequenz und beide Amplituden müssen positiv sein. Der Frequenzfehler ist dimensionslos,
der Pegelfehler hat die Einheit dB.

Die Phase wird durch Reduktion der Differenz auf [−180°,180°) und anschließende Betragsbildung verglichen.
Eine Schätzung von −179° gegenüber 179° besitzt daher 2° Fehler.
Die Auswertung vergleicht alle Kanäle einzeln mit den Grenzen aus LH-QA-14.

| Soll und Schätzung     | Prüfgröße            | Ergebnis                             |
| ---------------------- | -------------------- | ------------------------------------ |
| 1000 Hz und 1001 Hz    | 1/1000               | 0,1 % und damit auf der Grenze       |
| 1000 Hz und 1001,1 Hz  | 1,1/1000             | 0,11 % und damit oberhalb der Grenze |
| Amplituden 0,5 und 0,5 | Verhältnis eins      | 0 dB                                 |
| Phase 178° und −176°   | Kürzester Kreisbogen | 6° und damit oberhalb der Grenze     |

**Blockvergleich.** Für 8193 Frames entstehen bei Hop entsprechend der Übergabegröße 64 Blöcke à 128,
acht Blöcke à 1024 oder ein Block à 8192, jeweils gefolgt von einem einzelnen Frame.
Der Vergleich prüft zunächst die Gesamtlänge und danach den größten absoluten Fehler über alle Positionen.
Ein fehlender Restframe ist ein Längenfehler, auch wenn der restliche Vergleich exakt null liefert.
Die Diagnose enthält die Position der größten Abweichung und beide betroffenen Kanalwerte.

**Energie über Kanäle.** Das Messprofil aus LH-QA-15 addiert die Fehlerquadrate und Originalquadrate
über dieselben Frames und Kanäle. Erst danach bildet es den Quotienten. Für Originalenergien 9 und 1
und Fehlerenergien 0 und 0,09 ist E = 0,09 / 10 = 0,009. Eine Mittelung der beiden Kanalquotienten
ergäbe 0,045 und würde die Entscheidung an der Grenze 0,01 ändern.
Bei exakt stummer Referenz wechselt die Auswertung auf den absoluten RMS-Fehler über alle gültigen Samples.
Eine leere Eingabe liefert keine Vergleichsgröße. Der Nenner einer nicht leeren stillen Eingabe ist die
Anzahl gültiger Frames multipliziert mit der Zahl der Kanäle.

**Residuum.** Der unabhängige Prüfer liest die drei tatsächlich freigegebenen Float32-Werte x, h und r
und berechnet die Kontrollsumme mit größerer Genauigkeit. Er vergleicht den Betrag von x − (h + r) mit der Grenze aus
LH-QA-16. Die zulässige Abweichung wird vor der Fehlerprüfung bestimmt.

| Bedingung | Zulässige absolute Abweichung |
|---|---|
| Beide Beträge von x und h sind höchstens eins | 2 · 10⁻⁶ |
| Mindestens einer der beiden Beträge überschreitet eins | 2 · 10⁻⁶ · max(1, abs(x), abs(h), abs(r)) |

x bezeichnet das Original, h die Rekonstruktion und r das Residuum.

Für x=1 und h=-1 ergibt sich r=2. Trotz des Residualwerts 2 gilt die absolute Grenze, weil beide
Eingangswerte im Standardbereich liegen. Für x=4 und h=-4 ist r=8 und die Grenze 0,000016.
Ein Wert außerhalb des darstellbaren Ausgabeprofils stoppt die Freigabe vor Veröffentlichung.
Die Probe erfolgt vor Dateikonvertierung. Die Prüfung des exportierten Formats folgt separat SPEC-060.

### SPEC-066 — Annahmeprotokoll und Budgetbeweis für LH-FA-36 bis LH-FA-38

Ein Auftrag benennt vor dem ersten Schritt die aktive Zielfunktion, die Zahl der zulässigen Schritte
je Abschnitt und die maximal gleichzeitig gebundenen Modellkomponenten. Das klassische Profil aus
LH-QA-18 führt einen gemeinsamen Auftragszeitpunkt und getrennte Abschnittszähler.
Ein Kandidat, der schon bei der Prüfung seiner Parameter scheitert, trägt einen Ablehnungsgrund.
Eine begonnene Zielfunktionsbewertung belegt ihren reservierten Platz auch bei späterer Divergenz.

**Revisionsfolge.** Der Auswerter unterscheidet den Vorschlag, den zuletzt akzeptierten Stand und den besten
gültigen Stand. Eine Revision enthält einen unveränderlichen Verweis auf ihren Vorgänger und die verwendete
Eingabe. Die Annahme wechselt Modell, gerenderte Spur, Residuum und Fehlerbericht gemeinsam.
Eine verworfene Probe darf weder die Phase des nächsten Versuchs noch die Zufallsfolge ihres Elternstands
verändern. Diagnosezähler und bereits verbrauchtes Budget bleiben fortgeschrieben.

| Schritt | Geprüftes E | Entscheidung im Beispiel         | Aktiver Wert | Bester Wert |
| ------- | ----------: | -------------------------------- | -----------: | ----------: |
| Start   |        0,08 | gültige Anfangsschätzung         |         0,08 |        0,08 |
| 1       |        0,06 | annehmen                         |         0,06 |        0,06 |
| 2       |        0,07 | verschlechtert und verworfen     |         0,06 |        0,06 |
| 3       |        0,04 | annehmen                         |         0,04 |        0,04 |
| 4       | undefiniert | verwerfen und Diagnose speichern |         0,04 |        0,04 |

Bei positivem Ausgangsfehler prüft der unabhängige Nachrechner, ob der beste Fehler höchstens halb so groß
wie der Ausgangsfehler ist. Schritt 3 erfüllt die Bedingung exakt mit **2 · 0,04 = 0,08**.
Ein perfekter Start beendet die Fehlersuche.

Für die Monotonieprüfung aus LH-QA-17 vergleicht der Prüfer jeweils zwei aufeinanderfolgende akzeptierte Werte.
Die absolute Toleranz beträgt **0,00000001**. Ein Optimierer darf intern eine strengere Grenze verwenden.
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

Eine zweite Probe erreicht den 32. bewerteten Schritt im Abschnitt. Ein weiterer Schritt erhält dort
keinen Platz. Andere Abschnitte behalten ihre eigenen Schrittzähler und unterliegen weiter der gemeinsamen
Auftragsgrenze. Ein Reset verwirft alle auftragsbezogenen Kandidaten und gibt temporäre Ressourcen nach
SPEC-037 frei. Ein Folgelauf mit identischer Eingabe prüft die Unabhängigkeit vom vorherigen Abbruch.

### SPEC-067 — Lokale Browsersitzung und Auftragssteuerung nach LH-FA-156

**Start und Zugriff.** Das Unterkommando `web` bindet im Full-Build einen freien TCP-Port auf 127.0.0.1.
Erst nach erfolgreicher Bindung erscheint die vollständige Adresse `http://127.0.0.1:<Port>/` im Terminal.
Bei Bindefehler, fehlender Pflichtressource oder fehlendem Auftragsbereich nach SPEC-024 meldet die CLI
die Ursache mit SPEC-117 und endet mit Exitcode 1.
Der Server liefert die statische Ansicht mit lokal eingebetteten Ressourcen aus.
Der Listener bleibt bei CLI-Dateianalysen aus.
Der Start ohne lokale Pflichtressourcen scheitert vor Freigabe. Der Adapter nutzt keine externen Skripte,
Fonts oder Telemetriedienste.

Der Server erzeugt einen einmaligen zufälligen Startcode mit 128 Bit Entropie und zeigt ihn separat am
interaktiven Terminal an. Die Adresse geht auf stdout, der Startcode nur auf stderr. Ist stderr kein Terminal,
endet der Befehl vor dem Binden mit SPEC-011 und Exitcode 2.

Die Seite tauscht den Startcode per `POST /session` gegen ein zufälliges Sitzungstoken
mit mindestens 128 Bit Entropie. Der Austausch verbraucht den Code atomar. Ein zweiter Versuch scheitert.
Die Oberfläche hält das Token im sitzungsgebundenen Speicher des Tabs und sendet es als Bearer-Header.
Dadurch übersteht der Zugang das Neuladen. Bei verlorenem Token startet der Nutzer den Server neu,
sofern die Sitzung einen Startcode verlangt.
Die Anfrage enthält den Code als JSON im Feld `code`, die Antwort das Token im Feld `token`.
Fehlende oder ungültige Codes liefern 401 und lassen eine bestehende Sitzung gültig.
Host und Origin werden auch beim Codeaustausch geprüft.

`GET /session` nennt im booleschen Feld `start_code_required`, ob die Sitzung einen Startcode verlangt. Eine Seite ohne
Token fragt das zuerst ab. Andere Methoden als GET, HEAD und POST liefern 405.

**Start ohne Startcode.** Mit `dsp-analyser web --ohne-startcode` erzeugt der Server keinen Startcode. `POST /session`
liefert dann mit beliebigem oder leerem Code bis zum Ende des Servers dasselbe Token, damit mehrere Tabs nebeneinander
Zugang haben. Lehnt der Server ein Token ab, holt die Seite einmal ein neues. Die Prüfung von Host, Origin und
Token bleibt unverändert. Auf stderr steht statt des Codes ein Hinweis, dass jedes Programm und jeder Nutzer desselben
Rechners Aufträge starten und Ergebnisse lesen kann. Ein Terminal an stderr ist dann nicht nötig. Die Option hat keinen
Wert und gilt höchstens einmal. Jedes andere Argument nach `web` endet vor dem Binden mit SPEC-011 und Exitcode 2.

Der Adapter prüft auf allen Routen den Host einschließlich gebundenem Port und bei vorhandenem Origin
die exakte lokale Herkunft. Schreibende Aufrufe benötigen diesen Origin, ohne ihn gilt 403.
Als lesend gelten GET und HEAD. Für die API unter `/api` prüft er zusätzlich vor dem Lesen der Nutzdaten die Sitzung.
Fremde Ursprünge erhalten keine CORS-Freigabe.
Eine Ablehnung wartet nicht auf den Inhalt der Anfrage. Nicht lesbare Anfragen, etwa ohne Host, enden vor dieser
Prüfung mit einem HTTP-Fehler ohne Nutzinhalt.
Die Seite sperrt fremde Ressourcen und Einbettung per Content Security Policy. Antworten nutzen
`Cache-Control: no-store`. Zugangsdaten, Audiodaten und Nutzinhalte bleiben aus URL, Logs und Diagnosen heraus.

**HTTP-Vertrag.** Alle folgenden Pfade liegen unter `/api`. Eine Sitzung hält im Basisprofil genau einen
Ausführungsplatz. Nach dem Abschluss bleibt der letzte Stand bis zum nächsten gültigen Start oder Sitzungsende
abrufbar. Die Anwendung führt diesen Stand im Speicher gemäß SPEC-024. Die Sitzung benötigt keine Datenbank.

| Methode und Pfad | Eingabe und Antwort |
|---|---|
| GET /modules | Verfügbare Dateimodule, Parameter mit Einheiten, Defaults, Abhängigkeiten und Grenzen aus SPEC-001 |
| GET /jobs | Reservierter Start in `reserved_start`, letzter angenommener Lauf in `last_job`, nächste freie Startnummer in `next_start`. Leere Einträge sind JSON-null |
| POST /jobs | Multipart mit genau einer Mediendatei, einem JSON-Auftragsprofil und je Eintrag der darin genannten Liste `resource_ids` einem weiteren Teil. Nach Annahme Antwort 202 mit dem neuen Lauf in `last_job` |
| GET /jobs/{id} | Aktueller Auftragsstatus mit Phase, Fortschritt, Revision, Diagnose und Versionen |
| GET /jobs/{id}/events | Server-Sent Events (SSE) mit dem aktuellen Stand und anschließenden Änderungen |
| POST /jobs/{id}/cancel | 202 bei angenommenem Abbruch, bei bereits terminalem Lauf 200 mit bestehendem Endstand |
| GET /jobs/{id}/result | Freigegebene Datensätze aus SPEC-003 mit Zeitachse, Modulstatus und `completion_status`. Nach abgebrochenem, unvollständigem oder fehlgeschlagenem Lauf der bestätigte Teilstand |
| GET /jobs/{id}/export?format={format} | `json`, `jsonl` oder `csv` als Einzelstrom nach SPEC-022 und SPEC-027, nur nach Erfolg |

**Modulabruf.** Die Antwort auf `GET /modules` enthält in `modules` je Modul einen Eintrag, geordnet nach `id`.
Ein Eintrag trägt diese Felder, eine leere Liste bleibt eine Liste:

| Feld | Inhalt |
|---|---|
| `id`, `name`, `version` | Kennung, Anzeigename und Profilversion |
| `ports` | Signalanschlüsse mit `name`, `direction` (`input` oder `output`) und `unit` |
| `parameters` | Je Parameter `id`, `name`, `unit`, `default`, die eingeschlossenen Grenzen `minimum` und `maximum` und `integer` für ganzzahlige Werte |
| `constraints` | Regeln zwischen mehreren Parametern als Anzeigetext |
| `channels`, `sample_rate_hz` | Zulässige Kanalzahl und Abtastrate mit `minimum` und `maximum` |
| `dependencies` | Kennungen der Module, deren Ergebnisse dieses Modul braucht |

Block- und Samplefähigkeit, Beobachtungsbedarf und Latenz verwendet die Planung, sie gehören nicht zur Antwort.

Neben `modules` enthält die Antwort in `limits` die Grenzen der Sitzung:

| Feld | Inhalt |
|---|---|
| `input_file_bytes` | Größte Mediendatei nach SPEC-026 in Bytes |
| `result_store_bytes` | Grenze der Ergebnisablage aus SPEC-070 in Bytes |

**Auftragsformular.** Das Formular für `POST /jobs` hat diese Teile. Ihre Reihenfolge ist frei, jeder kommt genau
einmal vor:

| Name des Teils | Inhalt |
|---|---|
| `file` | Mediendatei, unverändert übernommen |
| `profile` | Auftragsprofil als JSON in UTF-8 |
| `resource.<id>` | Ressource mit dieser Kennung aus `resource_ids` |

Alles außer Mediendatei und Ressourcen ist zusammen auf die Größe aus SPEC-125 begrenzt, auch Trennzeilen und
Kopfzeilen der Teile. Das Auftragsprofil ist ein Objekt mit drei Pflichtfeldern:

| Feld | Inhalt |
|---|---|
| `config` | Objekt mit der Liste `modules`. Je gewähltem Modul ein Objekt mit `id` und `parameters`. `parameters` ordnet der Kennung eines Parameters seine Zahl zu, für nicht genannte gilt die Vorgabe des Moduls |
| `resource_ids` | Liste der Ressourcenkennungen, leer ohne Ressourcen |
| `raw_format` | Angaben zu PCM RAW in der Form aus SPEC-110, sonst JSON-null |

Ein unbekanntes, fehlendes oder mehrfaches Feld führt zur Ablehnung mit SPEC-011, ebenso JSON-null an anderer Stelle.

**Auftragsstand.** `GET /jobs` und jede angenommene oder wiederholte Anfrage `POST /jobs` liefern dasselbe Objekt mit
`reserved_start`, `last_job` und `next_start`. Startnummern sind ganze Zahlen. `last_job` ist ein Objekt:

| Feld | Inhalt |
|---|---|
| `id` | Auftragskennung |
| `start` | Startnummer, unter der dieser Lauf angenommen wurde |
| `status_url` | Pfad der Statusadresse ab `/api` |

**Auftragsstatus.** `GET /jobs/{id}` liefert ab der Annahme ein Objekt mit diesen Feldern:

| Feld | Inhalt |
|---|---|
| `id` | Auftragskennung |
| `sequence` | Statusnummer ab eins. Sie steigt, wenn sich der Status seit der letzten Antwort geändert hat |
| `phase` | Analyse `analysis`, Abschlussphase `completing`, laufender Abbruch `cancelling`, beendet `finished` |
| `completion_status` | Abschluss in der Schreibweise von SPEC-003, vor dem Ende JSON-null |
| `diagnosis` | Objekt mit `code`, `module` und `message`, ohne Diagnose JSON-null. `code` und `module` sind ohne passende Angabe JSON-null |
| `rate_hz` | Abtastrate der Aufnahme |
| `frames` | Übernommene Frames ab Beginn der Aufnahme, markierte Lücken eingeschlossen |
| `expected_frames` | Länge der Aufnahme in Frames, bei unbekannter Länge JSON-null |
| `revision` | Zahl der bestätigten Revisionen im Ergebnisstand |
| `result_fit_frames` | Bei langen Aufnahmen die Länge in Frames aus dem Hinweis des Plans, sonst JSON-null |
| `build_version` | Programmversion, die das Bauwerkzeug mit dem Quellstand einträgt. Ohne diese Angabe `(devel)` |
| `module_versions`, `seeds` | Modulversionen und wirksame Seeds in der Form aus SPEC-110 |

`finished` erscheint erst, wenn die Mediendatei freigegeben und der Ausführungsplatz frei ist. Ein Start danach trifft
auf keinen belegten Platz.

**Ergebnisabruf.** `GET /jobs/{id}/result` liefert die bestätigten Datensätze als Array in der Form von SPEC-022, in der
Reihenfolge ihrer Bestätigung. Der letzte trägt `completion_status`. Fehlt er, ist das Ergebnis unvollständig. Während
ein neuer Start den letzten Lauf ersetzt, kann dessen Kennung noch in `last_job` stehen und schon 404 liefern. Die
Ansicht liest den Auftragsstand dann erneut. Mit der Annahme des neuen Laufs bricht der Server laufende Abrufe des
ersetzten Ergebnisses ab. Die Antworten 404 und 409 auf Status und Ergebnis tragen das Objekt der
Ablehnung eines Starts, der Grund steht in `message`.

**Ablehnung eines Starts.** Antworten auf `POST /jobs` ab Status 400, die nach der Prüfung von Herkunft und Sitzung
entstehen, tragen ein JSON-Objekt mit diesen Feldern. Ohne passende Angabe steht dort JSON-null:

| Feld | Inhalt |
|---|---|
| `code` | Kennung und Code aus Abschnitt 4, etwa `SPEC-011 INVALID_CONFIG`. JSON-null bei Fehlern der Übertragung oder Startnummer |
| `part` | Name des betroffenen Formularteils |
| `module` | Kennung des betroffenen Moduls |
| `field` | Betroffener Parameter oder betroffene Angabe, bei Fehlern im Aufbau des Profils der JSON Pointer nach RFC 6901 |
| `message` | Ursache als Anzeigetext, immer vorhanden |

Nach der Antwort liest der Server den Rest der Übertragung bis zur Dateigrenze und verwirft ihn. Ein Browser, der noch
sendet, erhält die Antwort dadurch auch bei einer großen Datei.

**Wiederholung eines Starts.** Der Browser liest über `GET /api/jobs` den reservierten Start,
den letzten angenommenen Lauf und die nächste freie Startnummer. Bei leerem Platz sind beide Einträge leer.
Das Formular sendet die freie Nummer als `Idempotency-Key` und merkt sie sich vor dem Versand.
Der Server beginnt bei eins. Er reserviert
die Nummer atomar vor dem Lesen der Datei und erhöht den Zähler um eins. Bei fehlendem Schlüssel gilt 400,
ebenso bei mehreren Schlüsseln und wenn der Schlüssel keine ganze Zahl ab eins ist.

- Eine Wiederholung der reservierten oder zuletzt angenommenen Nummer liefert 200 mit dem vorhandenen
  Stand. Die zuerst gebundene Auswahl bleibt maßgeblich. Eine neue Auswahl benötigt die nächste freie Nummer.
- Eine veraltete, übersprungene oder bei belegtem Platz neu angeforderte Nummer liefert 409.
  Die Ansicht übernimmt nach einer unterbrochenen Antwort die Kennung anhand der gespeicherten Nummer.
- Bei unvollständiger Übertragung oder Ablehnung entfernt der Adapter Teilinhalt und Reservierung.
  Die Nummer ist verbraucht. Das letzte bestätigte Ergebnis bleibt erhalten. Der Nutzer kann die Datei
  nach dem Neuladen erneut auswählen und den nächsten freien Platz nutzen.

**Speicher und Medien.** Für eine Datei reserviert der Adapter höchstens das deklarierte Dateilimit aus
SPEC-026. Uploads werden stückweise in ein privates Verzeichnis geschrieben. Das Basisprofil begrenzt
die laufende und die noch verfügbare Ergebnisablage gemeinsam auf 64 MiB je Sitzung. Die Planung rechnet mit dem
Platz ab der Annahme, der dabei ersetzte Stand zählt als frei. Modulgrenzen und die RSS-Grenzen des Auftrags gelten
zusätzlich. Die Ansicht zeigt die wirksamen Grenzen vor dem Versand.
Der Modulabruf liefert diese Grenzen zusammen mit der Profilversion. Bei vorzeitigem Ende bleibt der
zuletzt bestätigte Teilstand gemäß SPEC-052 bis zum nächsten angenommenen Auftrag zugänglich.

**Zählweise der Ergebnisablage.** Jede bestätigte Revision zählt mit 256 Byte und zusätzlich 112 Byte je Eintrag in
`values`. Ein Text im Datensatz ist darin bis 64 Byte in UTF-8 enthalten, jedes weitere Byte zählt einzeln. Die
Zählung hängt nur vom Inhalt ab und ist auf jedem Rechner gleich. Der belegte Arbeitsspeicher kann davon abweichen.
Von Beginn eines Auftrags an sind 4096 Byte für seinen Abschluss reserviert. Ein Abschluss bis zu dieser Größe passt
damit immer, danach zählt er mit seiner eigenen Größe. Eine Pegelmessung mit drei Werten zählt 592 Byte. Bei 48 kHz,
zwei Kanälen und den Vorgaben aus SPEC-121 fasst eine leere Ablage 113 352 Messungen, das sind gut 20 Minuten.

**Lange Aufnahmen.** Passen die erwarteten Ergebnisse einer Aufnahme bekannter Länge nicht in die Ablage, lehnt die
Planung den Auftrag nicht ab. Der Plan trägt einen Hinweis mit der größten Länge ab Beginn der Aufnahme, deren
erwartete Ergebnisse vollständig hineinpassen. Der Auftragsstatus nennt den Hinweis ab der Annahme. Die erwartete
Zahl setzt einen Lauf ohne Lücken voraus. Hängt sie vom Signal ab, rechnet die Planung mit der Obergrenze des Moduls.
Im Lauf gilt die Grenze wie bei unbekannter Länge: Der Auftrag endet mit SPEC-014 und dem bestätigten Teilstand.

Für konfigurierte Grenzwerte gelten die kleineren wirksamen Grenzen je Ressource. Der Modulabruf enthält
die geltenden Limits. Ein blockierter oder geschlossener Ereignisstrom belegt keinen Ausführungsplatz.

Der Adapter zählt Nutzbytes beim Empfang und prüft das deklarierte und dekodierte Profil gemäß SPEC-026 und SPEC-039.
Er legt den Upload unter eigener Kennung mit privatem Zugriff im lokalen Auftragsbereich ab. Ressourcen durchlaufen
dieselben Größen- und Inhaltsprüfungen wie bei der CLI und zählen zum Speicherbedarf des Auftrags. Dateien, auf die
eine Ressource verweist, ordnet die Planung über ihre Prüfsumme zu. Fehlt eine in `resource_ids` genannte Ressource
oder ist eine nicht genannte beigefügt, lehnt die Planung mit 422 ab. Ein Dateiname ist nur Anzeigetext. Die
Oberfläche akzeptiert weder Serverpfade noch URLs als Medienquelle. Konfiguration und Abhängigkeiten durchlaufen
dieselbe Planung wie bei der CLI. Die Übergabe an den Kern erfolgt erst nach Eingang der vollständigen Datei und
gültiger Planung. Bei unterstütztem RAW verlangt das Formular die Metadaten nach LH-FA-26.a und LH-FA-27.a. Das
Auftragsprofil trägt sie im Feld `raw_format` in der Form aus SPEC-110, bei anderen Formaten JSON-null. Diagramme und
Meldungen behandeln Nutztexte als Text.

**Frist der Übertragung.** Die Annahme des Formulars endet, wenn für die Dauer aus SPEC-124 keine Bytes davon
eintreffen. Jedes Eintreffen beginnt die Frist neu, eine Gesamtdauer ist nicht begrenzt. Endet die Annahme ohne
vollständige Datei, auch durch Trennung der Verbindung oder einen Schreibfehler, entfernt der Adapter den Teilinhalt
sofort.

**Zustände und Fortschritt.** Die Oberfläche unterscheidet Übertragung, Planung, Analyse, Abschlussphase,
laufenden Abbruch und die Endzustände erfolgreich, abgebrochen oder fehlgeschlagen. Die Ansicht zeigt beim Upload
die vom Browser versandten Bytes relativ zur Uploadgröße. Die Annahme bestätigt erst der Server.
Während der Analyse zählt n die übernommenen Eingabeframes nach SPEC-052 genau einmal über alle Kanäle, markierte
Lücken eingeschlossen. Das ist der Wert `frames` im Auftragsstatus. Für bekannte positive Länge N gilt 100 · n / N in
Prozent.
Bei unbekannter Länge zeigt die Ansicht die verarbeitete Zeit und die Phase. Bei leerem gültigem Eingang
gilt der Abschluss aus SPEC-050. Ein unbestimmtes fachliches Urteil bleibt ein auswertbarer Modulstatus.

Der Browser liest SSE per Fetch mit Sitzungsheader. Die Ansicht zeigt bei Verbindungsverlust den
letzten Stand mit Hinweis und bietet die Wiederverbindung an. Bei verlorenem Token (401) verweist die Seite
auf den lokalen Neustart, sofern sie ohne Startcode kein neues erhält.
Der Abbruchknopf sendet eine Abbruchanforderung für die ausgewählte Auftragskennung.

Das Feld `id` steigt je veröffentlichtem Statuswechsel innerhalb des Auftrags.
Das Feld `data` enthält den vollständigen Status als JSON. Der Adapter sendet bei
Verbindungsaufbau den aktuellen Stand, bei Phasenwechsel sofort und bei laufendem Fortschritt spätestens
nach einer Sekunde den neuesten Stand. Ein langsamer Betrachter benötigt nur den letzten Stand.
Statusnummer und fachliche Revision sind getrennt. Bei Wiederverbindung fragt die Ansicht
den Auftrag erneut ab und übernimmt pro Kennung nur neuere Stände. Das Ende der HTTP-Verbindung löst
keinen fachlichen Abbruch aus. Beim Endzustand schließt der Adapter die Ereignisfolge.

**Abbruch und Aufräumen.** Ein Abbruch folgt SPEC-052. Der erste verbindliche Endzustand gewinnt auch bei
gleichzeitigem Abschluss. Nach erfolgreicher Übergabe an das lokale Ergebnisziel aus SPEC-022 stehen die
abgeschlossenen Daten für Ansicht und Export bereit. Bei fehlgeschlagenem oder abgebrochenem Lauf bleibt die
Diagnose mit dem belegten Teilstatus sichtbar. Der vollständige Download setzt Erfolg voraus. Das Sitzungsbudget
begrenzt auch die Ergebnisablage. Eine Überschreitung beendet den Auftrag kontrolliert mit SPEC-014. Die Ansicht
führt einen solchen Lauf als fehlgeschlagen mit dem Grund „Limit erreicht“.
Die Eingabedatei wird nach der letzten Nutzung freigegeben. Ein neuer angenommener Lauf ersetzt den alten
Ergebnisstand und entfernt dessen Bindung. Ein kontrolliertes Serverende per Strg+C sperrt neue Starts,
bricht aktive Arbeit ab, schließt Ereignisströme und entfernt temporäre Dateien und Sitzungszugang. Es endet mit
Exitcode 0. SIGTERM und das Schließen des Terminals wirken ebenso. Lassen sich die temporären Dateien nicht entfernen,
meldet der Zugang SPEC-117 und endet mit Exitcode 1.
Bereits heruntergeladene Dateien gehören dem Nutzer.

**Fehlerzuordnung und Kontrolle gemäß LH-QA-75**

| Auslöser | HTTP-Reaktion | Prüferwartung |
|---|---|---|
| Sitzung fehlt oder ist abgelaufen | 401 | Gesperrter Zugriff vor Nutzdatenannahme |
| Fremder Host oder Ursprung, fehlender Ursprung bei schreibendem Aufruf | 403 | Null gestartete Aufträge |
| Fehlendes Feld, defekte Konfiguration oder Medienfehler vor Annahme | 400 bzw. 422 mit fachlicher Diagnose | Fehlerort im Formular, erneuter Versuch möglich |
| Mediendatei überschreitet SPEC-026 oder das übrige Formular SPEC-125 | 413 | Teilinhalt entfernt, kein Start |
| Upload stockt länger als SPEC-124 | 408 | Teilinhalt entfernt, kein Start |
| Upload lässt sich nicht speichern, etwa bei vollem Datenträger | 507 | Teilinhalt entfernt, kein Start |
| Falsche oder belegte Startnummer | 409 | Kein zusätzlicher Kernstart |
| Modul oder Ergebnisablage scheitert beim Start | 500 mit fachlicher Diagnose | Upload entfernt, letzter Stand bleibt erhalten |
| Serverende hat begonnen | 503 | Kein Start |
| Unbekannter oder ersetzter Auftrag | 404 | Keine fremden Ergebniswerte |
| Lauf noch nicht beendet | 409 bei Ergebnis und Export mit Grund „läuft“ | Weiterhin Statusabfrage möglich |
| Lauf abgebrochen, unvollständig oder fehlgeschlagen | 200 beim Ergebnis mit Teilstand, 409 beim Export mit Abschlussgrund | Teilstand als unvollständig gekennzeichnet, leere Liste ohne bestätigte Daten |
| Ergebnisablage überschreitet SPEC-070 | Auftragsstatus mit SPEC-014 und `completion_status` `incomplete` | Zuletzt bestätigter Teilstand bleibt abrufbar |
| Decoderfehler nach Annahme | Fehler im Auftragsstatus nach SPEC-012 | Diagnose auch nach Wiederverbindung |

**Gegenprobe.** Der Auftrag aus SPEC-050 dient als erste unabhängige Messung. Nach dem Neuladen
prüft das Labor die Fenster [0,1024) und [1024,1025) mit den dortigen Sollpegeln einschließlich des
Stillestatus. Eine doppelte Übertragung des Startschlüssels darf nur eine Auftragskennung liefern.
Die Wiederholung nach Neustart mit altem Token am neuen Port muss 401 liefern. Eine Anfrage mit fremdem
Origin und gültigem Token erhält 403, bevor der Adapter einen Auftrag plant.

Der Abnahmelauf liest die drei Downloads je Fall mit unabhängigen Lesern nach SPEC-060 ein und bildet
den Vergleichsschlüssel gemäß SPEC-003. Er ordnet laufabhängige Auftragskennungen gemäß SPEC-059 zu.
Bei gleichen effektiven Eingaben stimmen Kanal, Zeitbezug, fachliche Schlüssel, Revisionen, Status,
Einheiten und Reihenfolge nach dem jeweiligen Exportvertrag überein. Zahlen folgen der Toleranz der
jeweiligen Messgröße. Der Prüfer exportiert vor und nach einer Änderung der Simulation im selben Lauf.
Beide Exporte müssen fachlich übereinstimmen. Der Offline-Lauf sperrt externe Verbindungen und lässt nur
Loopback zum Web-Prozess zu.

### SPEC-068 — Bedienung und Ansichten der lokalen Web-GUI

Die drei Ansichten aus LH-FA-156.a beziehen sich auf dieselbe Sitzung und denselben Ausführungsplatz
nach SPEC-067. Sie bilden die Schritte **Einrichten**, **Analyse** und **Ergebnisse** ab. Die Kopfzeile
zeigt den lokalen Betrieb und den Sitzungsstatus. Die Schrittnavigation markiert die aktuelle Ansicht
mit Text und Unterstreichung. Nur erreichbare Ziele sind bedienbar. Ein Wechsel der Ansicht erzeugt keinen
Auftrag. Bei 1280 × 864 CSS-Pixeln stehen die Schritte in der oberen Navigationsleiste und die verfügbaren
Aktionen direkt bei der jeweiligen Aufgabe. Alle Zahlen der folgenden Beispielansichten sind lokale Prüfwerte.

**Sitzung öffnen.** Vor dem ersten Schritt zeigt die Seite ein beschriftetes Feld „Startcode“, die Herkunft
des Codes und die Aktion „Sitzung öffnen“. Das Formular erlaubt Einfügen und Absenden mit Enter. Der Code
verschwindet nach dem Austausch. Bei falschem Code erhält das Feld den Fokus und eine Korrekturmeldung.
Verlangt die Sitzung keinen Startcode, öffnet die Seite sie ohne dieses Formular.
Bei vorhandenem Zugang lädt die Seite nach SPEC-067 den Auftragsstand. Die leere Sitzung führt zur Einrichtung,
ein laufender Auftrag zur Analyse und ein erfolgreicher Abschluss zu den Ergebnissen. Ein Abbruch oder
Fehler öffnet den zugehörigen Endstand in der Laufansicht.

#### Einrichten

| Datei und Module | Wirksames Profil |
|---|---|
| Dateiauswahl und Medienangaben | Dauer, Rate und Framezahl |
| Modulsuche, Auswahl und Parameter | Angeforderte Ergebnisse, Abhängigkeiten und Startfreigabe |

Die Dateiauswahl steht an erster Stelle. Im leeren Zustand bietet „Datei auswählen“ den lokalen Dateidialog
an. „Datei wechseln“ ersetzt die Vorschau erst nach bestätigter Wahl. Wo die Dateiinformationen lokal
auslesbar sind, erscheinen Name, Format, Kanalzahl, Rate und Dauer. Bis dahin steht dort „Noch ungeprüft“.
Die serverseitige Prüfung gemäß SPEC-039 entscheidet über die tatsächliche Zulassung.

Die Suche filtert die Modulliste nach Anzeigename oder Kennung. Ein Kontrollkästchen wählt das Modul aus.
Die Modulbezeichnung öffnet seine Einstellungen unabhängig von der Auswahl. Die Suche erhält alle gesetzten
Häkchen und Werte. Verborgene Pflichtabhängigkeiten nennt die Vorschau getrennt von angeforderten Ergebnissen.
Der Modulabruf nach SPEC-067 liefert die möglichen Eingaben. Die gezeigten Fensterwerte sind lokale Beispiele.
„Vorgaben wiederherstellen“ setzt nur die Eingaben des geöffneten Moduls auf die wirksamen Vorgaben zurück.

Die Vorschau führt die tatsächlichen Werte der gewählten Module mit Einheit je Modul auf. Änderungen
aktualisieren die Vorschau vor dem Start. „Analyse starten“ setzt eine Datei, mindestens ein ausgewähltes
Modul und gültige Pflichtfelder voraus. Bei einem Konflikt nennt ein sichtbarer Hinweis das betroffene
Feld und den zulässigen Bereich. Der erste fehlerhafte Eintrag ist aus der Fehlerübersicht erreichbar.
Bei Start sperrt die Ansicht weitere Starts bis zur Klärung der Antwort nach SPEC-067.

#### Analyse

| Verarbeitung | Auftragsdetails |
|---|---|
| Datei, Phase und Fortschritt | Kennung und gebundene Modulwerte |
| Abgeschlossene und ausstehende Schritte | Verbindungsstatus, Diagnose und Abbruch |

Die Laufansicht trennt Upload, Planung, Eingabefortschritt und Bestätigung des Abschlusses. Die Beschriftung
des Fortschrittsbalkens nennt die Bezugsgröße der aktuellen Phase. Für die Phasen ohne bekannte Gesamtlänge
zeigt ein Text die letzte bestätigte Position. Ein Verbindungsverlust markiert den Stand als veraltet.
„Erneut verbinden“ übernimmt die vorhandene Kennung gemäß SPEC-067. Eine zwischenzeitlich eingetroffene
Endmeldung ersetzt die Fortschrittsanzeige.

„Analyse abbrechen“ öffnet eine Rückfrage mit Dateiname und Kennung. Die sichere Vorauswahl lautet
„Weiterlaufen lassen“. Nach Bestätigung bleibt „Abbruch angefordert“ bis zur verbindlichen Rückmeldung
sichtbar. Ein regulärer Abschluss während der Rückfrage führt zur Ergebnisansicht. Bei einem abgebrochenen
oder fehlgeschlagenen Lauf zeigt die Ansicht die erreichte Position, den Abschlussgrund und gegebenenfalls
die letzte bestätigte Teilrevision mit Kennzeichnung „Unvollständig“. „Einstellungen prüfen“ öffnet die
vorherige Modulauswahl. Nach Freigabe der Quelldatei ist vor dem nächsten Start eine neue Dateiwahl nötig.

#### Ergebnisse

| Zeitverlauf | Details zum gewählten Befund |
|---|---|
| Zeitachse, Zoom und Spurauswahl | Modul, Zeitbereich und Status |
| Pegel, Spektrum, Töne und Effekte | Werte am Cursor mit Einheit |
| Verzögerungskurven und Differenz | Schätzung, Regler und Übernahme der Messwerte |

Oben rechts liegen „Neue Analyse“ und „Exportieren“. Der Export bezieht sich auf die im Kopf genannte Datei.
Die Ergebnisansicht zeigt die zur aktuellen Datei gehörende Auftragskennung beim Öffnen des Exportmenüs.

**Spuren und Zeitbezug.** Die Ansicht öffnet die gesamte Originaldauer. „Spuren“ enthält die angeforderten
Ergebnisspuren mit Modulkürzel, Kanal und Sichtbarkeit. Bei Stereo lässt sich je Spur die Kanalansicht
wählen. Die Spurauswahl verändert ausschließlich die Anzeige. Jeder belegte Zeitpunkt bleibt über den
Frameindex adressierbar. Der Cursor verweist in jeder sichtbaren Spur auf dieselbe Originalposition nach
SPEC-003. Bei überlappenden Befunden zeigt die Werteliste alle gültigen Kennungen an dieser Position.

| Spur | Darstellung | Wert am Cursor |
|---|---|---|
| Pegel | Minima und Maxima je Zeitspalte nach LH-FA-24.a | RMS und Peak mit Einheit und Kanal |
| Spektrum | Zeit horizontal, Frequenz in Hz vertikal, Pegelskala mit Legende | Binmitte und Pegel der gewählten Zelle |
| Töne | Zeitintervalle nach Spurkennung mit Frequenzbeschriftung | Frequenz, Beginn, Ende und Gültigkeit |
| Effekte | Zeitbänder mit Urteil je Detektor | Effektfamilie, Status und vorhandene Konfidenz |
| Chorus | Gemessene Verzögerung mit durchgezogener Linie und Kreis, Simulation gestrichelt mit Quadrat | Beide Werte in ms sowie Simulation minus Messung |

„Keine Treffer“ bezeichnet eine gültige leere Liste. „Unbestimmt“ trägt den gemeldeten Grund.
Eine fehlende Beobachtung unterbricht die Messkurve. Der Cursor zeigt in einer Lücke „Keine Messung“.
Ein leeres Ergebnis mit erfolgreichem Abschluss zeigt seinen Abschlussstatus und erlaubt den Export.
Bei null Nutzframes bleiben Zoom und Cursor inaktiv. Eine Messung von null bleibt als Zahl sichtbar.

**Zeitachse.** Für eine Auswahl per Maus oder Berührung verwendet die Ansicht die Umkehrabbildung aus
LH-FA-24.a. Ein Klick setzt den Cursor an den ersten gültigen Frame der Zeitspalte. Leere Rasterspalten
erhalten keine künstlichen Daten. Die direkte Eingabe akzeptiert ganze Frames von 0 bis N − 1.
„+“ halbiert die aktuelle Fensterlänge mit Aufrundung bis mindestens ein Frame. „−“ verdoppelt sie
bis zur vollen Aufnahmelänge. „Gesamt“ zeigt wieder alle Frames. Alle Spuren übernehmen jede Änderung.

Für N > 0 Gesamtframes, Cursor c und neue Länge L in Frames gilt im Zoomprofil folgende Rechnung.

- Start = max(0, min(N − L, c − abgerundet(L / 2)))
- Ende = Start + L, exklusiv
- Ein Verschieben bewegt das Fenster um die halbe aktuelle Länge, aufgerundet und an beiden Rändern begrenzt.
  Liegt der Cursor danach außerhalb, wechselt er auf den nächstgelegenen enthaltenen Frame.
- Für N = 96000 und c = 24000 liefert der erste Zoom [0,48000), der zweite [12000,36000).
  Der Zeitpunkt bleibt 0,500 s. Am letzten Frame c = 95999 liefert der erste Zoom [48000,96000).

Bei vergrößertem Ausschnitt erscheinen „Zurück“ und „Vor“ an der Zeitachse. Beim ersten Zoom auf
Frame 24000 bleibt im Kontrollfall die Position erhalten. Ist ein Cursor in einer Lücke, gilt dies auch
nach dem Zoom. Die Differenzanzeige folgt allein der fachlichen Gültigkeit an dieser Position.

**Chorus-Vergleich.** Die Ansicht trennt die beobachtete Verzögerung von der Schätzung nach LH-FA-07.a und
der Simulation nach LH-FA-24.a. Neben der Messspur stehen Schätzintervall und verfügbare Konfidenzen.
„Messwerte übernehmen“ kopiert Rate, Tiefe, Grundverzögerung und Phase φ des gewählten gültigen Befunds samt
Beginn seines Referenzintervalls nach SPEC-062 in die Simulation. Fehlt die Phase, verwendet die Simulation
null, kennzeichnet sie als Annahme und sperrt die Differenzanzeige. Bei fehlender Schätzung bleibt die
manuelle Simulation verfügbar. Die Übernahme und die Differenzanzeige verlangen jeweils eine gültige Quelle.
Die Oberfläche zeigt den Grund für eine Sperre.

Jeder Regler hat ein synchrones Zahlenfeld mit Einheit und Grenzen aus dem aktiven Profil. Bei einem
ungültigen Wert bleiben die letzte gültige Kurve und die Eingabe zur Korrektur erhalten. Die Zeit t zählt
seit Beginn des gebundenen Referenzintervalls. Die Phase φ steht in Radiant und gilt bei t = 0. Für die
Beispielprobe gilt Phase null bei Frame null.

**Simulierte Verzögerung in ms** = Grundverzögerung + Tiefe · sin(2π · Rate in Hz · t in Sekunden + φ)

Die technische Probe verwendet 0,1 bis 5 Hz, 1 bis 5 ms Tiefe und 10 bis 30 ms Grundverzögerung.
Die Zeitauflösung des Werts am Cursor bleibt bei jedem Zoom erhalten.

Die erste Darstellung bindet für die Simulation eine gültige Schätzung oder, falls diese fehlt, die
Profilvorgaben. Der aktive Vergleich bleibt beim Verschieben des Cursors an dasselbe Referenzintervall
gebunden. Ein Wechsel des Befunds fordert die ausdrückliche Übernahme der neuen Parameter.
Für die Gegenprobe stammen Rate 2 Hz, Tiefe 3 ms, Grundverzögerung 20 ms und Anfangsphase null aus
derselben Testschätzung. Der Prüfer stellt anschließend Rate und Tiefe der Simulation auf 1,5 Hz und 4 ms.

Bei t = 0,5 s ergeben die Werte 20 ms, 4 ms und 1,5 Hz die Verzögerung 20 + 4 · sin(1,5π) = 16 ms.
Die unabhängige Messspur liefert hier 20 ms. Die Differenz beträgt −4 ms. Ab 1,5 s fehlt im Beispiel die
gemessene Spur. Dort bleibt die Simulation sichtbar und die Differenz offen. Die Simulation verändert weder die
Auftragsparameter noch die gespeicherten Ergebnisse.

**Export und Folgeauftrag.** „Exportieren“ öffnet die Wahl JSON, JSONL und CSV nach SPEC-027.
Jede Auswahl nennt die Kennung und den Umfang. Der reguläre Download umfasst den vollständigen Auftrag
einschließlich der ausgeblendeten Spuren. Ein optionaler Ausschnittsexport bindet die Intervalle
gemäß LH-FA-24.a und kennzeichnet seinen Umfang. Fehlgeschlagene Downloads lassen den Ergebnisstand erhalten.
„Neue Analyse“ öffnet das Formular mit den bisherigen Einstellungen und leerer Dateiauswahl. Die Ansicht
weist vor dem nächsten Start auf die Ablösung des bisherigen Ergebnisses hin. Bis zur Annahme des Folgeauftrags
kann der Nutzer zur bisherigen Auswertung zurückkehren.

#### Bedienung mit Tastatur und schmalem Fenster

Das Formular verwendet beschriftete Standardfelder mit Einheiten und Fehlerzuordnung. Tab durchläuft die
sichtbaren Aktionen in Leserichtung. Enter bestätigt die fokussierte Aktion, Leertaste schaltet Kontrollfelder.
Escape schließt eine offene Auswahl oder Rückfrage und setzt den Fokus zurück auf den Auslöser.
Der Fokus bleibt sichtbar. Ein Phasenwechsel aktualisiert die Statusmeldung für assistive Technik.
Fortlaufende Zahlenänderungen unterbrechen die Eingabe nicht.

| Fokus auf der Zeitachse | Aktion |
|---|---|
| Pfeil links / rechts | Ein Originalframe zurück oder vor, bis zur Aufnahmegrenze |
| Pos1 / Ende | Erster oder letzter enthaltener Frame |
| Bild auf / Bild ab | Ausschnitt zurück oder vor |
| Plus / Minus | Zeitachse um den Cursor vergrößern oder verkleinern |
| 0 | Gesamte Aufnahme anzeigen |

Beim Verlassen des Ausschnitts per Pfeiltaste folgt das Fenster dem Cursor bei gleicher Länge.
Die Tasten gelten nur bei fokussierter Zeitachse. Ein Tabellenmodus bietet dieselben Werte mit Zeit,
Spur, Einheit und Status zur Tastaturnavigation. Messung und Simulation unterscheiden sich in Farbe,
Linienart, Markierung und Bezeichnung. Das Layout verwendet dunkle Schrift auf hellen Flächen, Petrol
für bestätigte Werte, Violett für die Simulation und Rot mit Fehlertext für Ablehnungen.

Ab 1100 CSS-Pixeln stehen Inhalt und Detailbereich nebeneinander. Darunter folgt der Detailbereich
unter der Hauptansicht. Ab 320 CSS-Pixeln bis unter 720 stehen Eingaben und Aktionen einspaltig.
Die Zeitachse nutzt die verfügbare Breite und behält die Originalposition bei einer Größenänderung.
Zusätzliche Tabellenbreite erhält einen eigenen horizontalen Scrollbereich.

#### Bedienproben zu LH-QA-75

Der Prüfer wiederholt Kontrollfall 156 mit einer Breite von 1280 und 360 CSS-Pixeln sowie mit reiner
Tastaturbedienung. Die Abnahme verwendet je einen lokalen Chromium- und Firefox-Lauf unter Linux amd64.
Die Fallliste fixiert vor dem Lauf die genauen Browserversionen. Das Protokoll enthält je einen Screenshot
der drei Ansichten und den zugehörigen Auftragsstand. Bei jeder Variante müssen folgende Fälle stimmen.

| Probe | Beobachtbares Ergebnis |
|---|---|
| Startcode erneut senden | Zugang verweigert, bisherige Sitzung bleibt gültig |
| Start mit `--ohne-startcode`, zwei Tabs | Beide zeigen „Einrichten“ ohne Eingabe, keiner sperrt den anderen aus |
| Modul suchen und Auswahl ändern | Ausgeblendete Auswahl bleibt erhalten, Vorschau zeigt alle aktiven Werte |
| Ungültige Eingabe korrigieren | Feld mit Grund erreichbar, bisherige gültige Eingaben bleiben erhalten |
| Neuladen und Doppelklick | Genau ein Kernstart, bestehende Auftragskennung und jüngster bestätigter Stand |
| Abbruch bestätigen und Verbindung erneuern | Derselbe Endstatus wie am Port, vollständiger Export nur bei Erfolg |
| Cursor zoomen und eine Spur ausblenden | Zeitmarke und Ergebnisrevision bleiben erhalten |
| Simulation ändern und Messwerte übernehmen | Erst −4 ms Differenz im Beispiel, nach Übernahme bei gleicher Phase null |
| Cursor auf 1,750 s im Beispiel | Simulation sichtbar, Messwert und Differenz fehlen mit fachlichem Grund |
| Folgeauftrag vor Annahme abweisen | Vorheriges Ergebnis bleibt über seine Kennung zugänglich |

#### Hörprobe und Befundnavigation nach LH-FA-157

Die Hörprobe verfeinert LH-FA-157.a für eine abgeschlossene Dateianalyse. Ihre Abnahme folgt LH-QA-76. Die Abnahme
nach LH-QA-75 ist davon unabhängig. Die Sitzung hält nach SPEC-067 genau einen Ergebnisstand. Der Vergleich zweier
Aufträge gehört daher nicht zum Umfang.

**Quelle im Browser.** Für die Hörprobe hält der Tab die beim Start gewählte Datei als lokale
Dateireferenz bis zur Ablösung des Ergebnisses oder zum Sitzungsende. Der Server gibt die Eingabe nach
SPEC-067 frei. Die Wiedergabe bezieht sich auf das Original. Ein Abspielkopf zeigt die aktuelle Position
gleichzeitig in den sichtbaren Spuren. Ein Wechsel der Simulationsparameter aktualisiert nur Modellkurve
und Vergleichswerte. Ein erneuter Analysestart und das Rendern eines bearbeiteten Tonträgers entfallen.

Nach einem Neuladen bleibt die Ergebnisansicht nutzbar. Fehlt die lokale Referenz, zeigt sie „Datei zum
Anhören erneut auswählen“. Die Seite vergleicht den lokal berechneten SHA-256-Wert der vollständigen
Datei mit dem beim ersten Versand im Tab gebundenen Fingerabdruck der betreffenden Auftragskennung.
Derselbe Dateiname oder dieselbe Länge allein reicht für die Bindung nicht aus. Bei fehlendem Vergleich,
abweichendem Inhalt oder unpassender Zeitachse bleiben Hörfunktionen gesperrt. Die Analyseansicht erklärt
den Grund. Die Seite gibt bei einer neuen Annahme alte Audiopuffer und Objektreferenzen frei.
Die Gegenprobe bindet Mono-PCM mit 48 kHz aus Kontrollfall 156. Für andere Formate
muss der lokale Decoder die Originalachse einschließlich des Beschnitts aus LH-FA-26.a sicher zuordnen.

**Bedienfolge.** „Abspielen“ beginnt am Cursor. „Pause“ hält ihn an der aus der Audio-Uhr ermittelten Position.
Am regulären Ende wechselt die Hörprobe auf Frame null. Ein Sprung hält zunächst die Wiedergabe an.
Ein Klick setzt nur den Cursor. Beim Ziehen verwendet die Auswahl alle berührten Spalten gemäß
LH-FA-24.a. Sie beginnt beim ersten zugeordneten Frame der linken und endet hinter dem letzten Frame der
rechten Spalte. Die Auswahl ist in beiden Zugrichtungen gleich. Der Cursor wechselt an ihren Anfang.
Die Zahleneingabe benennt den eingeschlossenen Anfang a und das ausgeschlossene Ende b.
Für N Frames muss 0 ≤ a < b ≤ N gelten. Eine fehlerhafte Eingabe erhält die letzte gültige Auswahl.
„Auswahl löschen“ deaktiviert die Schleife. Eine Markierung allein verändert die lineare Abspieldauer
ab dem Cursor nicht. Bei deaktivierter Schleife läuft der Kopf bis zum Aufnahmeende.

Die Schleife nutzt die Quellgrenzen a / Abtastrate und b / Abtastrate in Sekunden. Liegt der Cursor
außerhalb, startet sie bei a. Bei einem Start an der gültigen Position c und k verstrichenen Quellframes
lautet die zugehörige Position **a + ((c − a + k) modulo (b − a))**. Die Audio-Uhr führt den Cursor.
Die Bildwiederholrate beeinflusst nur die Anzeige. Eine Änderung der Grenzen oder des Schleifenmodus pausiert
den laufenden Ton. Zoom und Spurwechsel erhalten die Markierung. Eine Messlücke betrifft nur die angezeigte
Beobachtung. Die Hörprobe läuft dort mit den vorhandenen Originalframes fort.

**Befundnavigation.** „Alle Befunde“, „Treffer“, „Messlücken“ und „Unbestimmt“ filtern die Befundliste.
Das Labor sortiert zuerst nach Beginn und dann nach Modul- und Ereigniskennung. Vor und zurück durchlaufen
die sichtbaren Befunde zyklisch. Bei leerer Trefferliste entfallen die beiden Sprungaktionen. Die Auswahl
eines Befunds pausiert, setzt den Cursor an dessen Beginn, markiert sein Intervall und schaltet die Schleife
zunächst aus. Die Detailansicht nennt Kennung, Zeitraum, Messwerte, verfügbare Konfidenz und den Grund
für fehlende Evidenz. Das Filtern der Liste allein erhält Cursor und Markierung.

**Prüfwerte der Hörprobe.** Die Probe verwendet 96 000 Frames und die Grenzwerte der Zeitachse aus
Kontrollfall 156. Alle Positionen sind nullbasiert.

| Eingriff | Erwarteter Zustand |
|---|---|
| Bereich [12000,36000) | Von 0,250 bis exklusiv 0,750 s, Länge 24000 Frames |
| Schleife ab Frame 24000 | Nach 11999 Frames steht der Kopf bei 35999, nach 12000 bei 12000 |
| Ein Frame [95999,96000) | Jede Wiederholung bleibt am letzten gültigen Frame |
| Befund bei Frame 72000 aufrufen | Messlücke, manuelle Simulation verfügbar, Differenz fehlt |
| Weiter zu Frame 81600 | Unbestimmt wegen zu kurzer Beobachtung, 0,300 s verbleibend |
| Zurück zum Treffer | Erkanntes Intervall [0,72000), Start bei null und ein unveränderter Auftrag |
| Neuladen mit anschließend abweichender Datei | Analyse bleibt sichtbar, Wiedergabe bleibt gesperrt |

#### Klang-, Vergleichs- und Messansichten nach LH-FA-157

Die folgenden Ansichten gehören zur erweiterten Werkstatt nach LH-FA-157.a.
Die Navigation benennt Aufgaben und öffnet direkt deren Bedienelemente. Der Synthesizer und die
Stimmenverwaltung sind wechselseitig erreichbar. Die Rückkehr erhält die eingestellten Klangparameter.
Anforderungskennungen, technische Build-Vorgaben und Abnahmebeschreibungen gehören in die Dokumentation.
Die Oberfläche zeigt die für die jeweilige Aktion wirksamen Grenzen und Gründe für Ablehnungen.

**Klangvorschau.** „Vorschau anhören“ berechnet aus dem bestätigten Parametersatz höchstens zehn Sekunden Mono bei
48 kHz als Float32 im Browser. Erst der fertige Puffer wird abgespielt. Eine Parameteränderung pausiert die
Wiedergabe und kennzeichnet den Puffer als veraltet. Ein unzulässiger Wert sperrt die Berechnung mit Feld und Grenze,
der letzte gültige Puffer bleibt hörbar. Die Vorschau trägt die Herkunft Simulation.

**Herkunft der Vergleichsspuren.** Der Quellenvergleich hat zwei Plätze. Platz A enthält das Original der Hörprobe
oder eine Klangvorschau. Platz B enthält eine zweite lokale Datei oder eine Klangvorschau. Getrennte und bearbeitete
Fassungen entstehen in CLI oder Bibliothek und gelangen als Datei auf Platz B. Beide Dateien bleiben im Browser.
Der Ergebnisstand der Sitzung bleibt unverändert, denn SPEC-067 bindet weiterhin eine Mediendatei je Auftrag.

1. „Spur A“ und „Spur B“ wählen. Die Ansicht zeigt Name, Rate, Länge, Kanalzahl und SHA-256-Wert.
2. „Vergleichen“ prüft Rate, Länge und Kanalzahl. Bei Abweichung nennt die Ansicht das Merkmal und berechnet nichts.
3. Die Differenz ist A minus B je Kanal und Frame. „A“, „B“ und „Differenz“ schalten an derselben Position um.
4. „Fehlermaße“ berechnet nach LH-FA-140.a mit A als Referenz. Bei stummer Referenz gilt der dortige Status.

**Raumantwort.** „Impulsantwort laden“ bindet bis zu acht lokale Dateien eines Raums mit gleicher
Abtastrate, jede bis zur Länge aus SPEC-080. Jede Datei gilt als eine Messposition, die Ansicht zeigt ihre
Zahl und die Mittelung nach LH-FA-112.a. Bei verfehlter Streuungsprüfung nennt sie die Zahl der nötigen
Messpositionen. Bei B · T unter 50 meldet sie, dass weitere Messpositionen nicht genügen. Die Ansicht
berechnet Energieabfall, RT60, EDT und DRR nach LH-FA-112.a. Die Statuswerte folgen der dortigen Tabelle.
Eine ungültige Impulsantwort oder eine abweichende Abtastrate sperrt nur diese Ansicht mit Grund.

**Klangbild und Wahrnehmungsmaße.** Der Vergleich nach LH-FA-136.a verwendet dieselben Plätze A und B. Er zeigt
Messprofil und Einheit je Wert. Für LH-QA-76 berechnet der Prüfer Differenz, Fehlermaße und Raumwerte aus denselben
Dateien mit einer unabhängigen Rechnung.

| Eingriff | Erwarteter Zustand |
|---|---|
| A (0,5, −0,25), B (0,25, −0,25) | Differenz (0,25, 0) |
| B mit 44,1 kHz bei A mit 48 kHz | Meldung „Abtastrate verschieden“, keine Differenz |
| Vorschau starten, danach Export | Export fachlich gleich zum Export davor |
| A stumm | Fehlermaße mit Status nach LH-FA-140.a |

**Synthese und Vergleich.** Die Probe für LH-FA-58, LH-FA-60 und LH-FA-65 zeigt 32 harmonische Pegel
oder einen Oszillator mit optionalem Tiefpass. Die lineare ADSR steuert den Ausgang. Für LH-FA-45,
LH-FA-46 und LH-FA-75 vergleicht die Ansicht die erzeugte Quelle vor den Effekten bei bekannter
Grundfrequenz und bekannter Hüllkurve. Das Budget zählt jede geprüfte Variante. Die Suche prüft zuerst
Sinus, danach additive Synthese und dann die gewählten subtraktiven Varianten nach steigender Grenzfrequenz.
Bei stummer Referenz im ersten Abschnitt entfällt der Rang. Die Kontrolle nutzt die zweite Sekunde.

**Messansicht.** Die Bedienprobe für LH-FA-90 zeigt das einseitige Amplitudenspektrum bei 48 kHz.
Für die Filterprobe gemäß LH-FA-79 speist der Prüfer einen Einheitsimpuls in den isolierten Filter.
Die FFT der abgeschnittenen Antwort zeigt den Betrag ohne Verdopplung der inneren Bins.
LH-FA-93 und LH-FA-111 führen eigene Prüfbedingungen für Faltung und Systemidentifikation.

**Stimmen.** Die Probe für LH-FA-68 zeigt die Zuordnung von Tastenereignis und Voice-ID auf Kanal eins.
Die Ereignisliste meldet Ersetzung und Ablehnung. Das manuelle Release-Ende macht die Priorität bei
voller Belegung prüfbar. Die zeitliche Abnahme des Referenzpatches folgt LH-QA-38.

### SPEC-069 — Bedienwege und Ergebnisse je Fachaufgabe

**Geltung.** LH-FA-156.a bestimmt den Lieferumfang der lokalen Dateianalyse, LH-FA-157.a den der Werkstatt mit
Aufgabenübersicht. Die folgenden Bedienwege beschreiben je Fachaufgabe die ausgewiesene Betriebsart. Die Priorität und
die vorgeschriebenen Zugänge der Fachfunktionen stehen im Lastenheft. Live-Aufnahme und freie Bearbeitung des
Patch-Graphen stehen im Browser nicht zur Verfügung. Ihre Wege gelten für CLI, Bibliothek und Geräteadapter. Ein
Gerät, eine zweite Datei oder ein Ereignisstrom erfordern eine dafür freigegebene Bindung. Die Dateisitzung akzeptiert
genau eine Mediendatei je Auftrag und dazu die Ressourcen des Profils. Fehlt der Zugang, nennt die Ansicht die
benötigte Betriebsart und einen verfügbaren Zugang gemäß Modulprofil. Sie sendet keinen Teilauftrag.

**Aufgabe wählen.** Die Werkstatt öffnet den gewählten Arbeitsbereich. Die Suche berücksichtigt Tätigkeit,
Verfahrensnamen, Parameter und Einheiten. Bereich und Suchtext wirken gemeinsam. Bei leerem Trefferfeld
entfallen die Detailaktionen. „Alle anzeigen“ entfernt beide Filter. Die Wahl der nächsten Aufgabe behält
den Filter und wechselt nach dem letzten Treffer zum ersten. Rückkehr und Vorwärtsnavigation behalten
die zuletzt gewählte Variante je Aufgabe während der laufenden Ansichtssitzung. Sichtbare Namen kommen aus
der jeweiligen Fachaufgabe. Die Kennungen in den Tabellen dienen der Zuordnung beim Prüfen.

**Beispiel ausprobieren.** „Bedienprobe“ zeigt vor der Auswahl die Herkunft der Daten. Jede Variante bindet
Einstellungen und eine vorbereitete Antwort. Auch eine Ablehnung lässt sich so untersuchen. Der Wechsel
ersetzt ausschließlich diese Antwort. Ein Sprung zum lokalen Werkzeug öffnet dessen tatsächliche Eingaben.
Ausgewählte Beispielwerte werden nur nach expliziter Übernahme und erfolgreicher Profilprüfung wirksam.
Bei fehlendem Auftrag führt der Weg zum Export zuerst zur Einrichtung. Der Wechsel startet keine Ausführung.

**Varianten vergleichen.** „Variante merken“ bindet Aufgabe, Auswahlfeld, Wert und Beispielantwort einmalig.
Die Merkliste erlaubt mehrere unterschiedliche Varianten derselben Aufgabe. „Öffnen“ stellt Bereich und
Auswahl wieder her und löscht den Suchtext. „Entfernen“ löst nur diesen Eintrag. „Liste leeren“ erhält
die aktuelle Auswahl. Eine leere Liste sperrt den Download. Die JSON-Datei enthält die Kennzeichnung
`example=true` und die Liste `comparisons` mit `area`, `task`, `parameter`, `option` und `outcome`.
Bei einem Schreibfehler bleibt die Liste erhalten. Schließen der Seite beendet die lokale Probe.
Ein Vergleich erscheint weder als Messung noch als importierbarer Patch oder fachlicher Auftragsbericht.

#### Vom Entwurf zur Ausführung

1. **Vorbereiten.** Für eine freigegebene Aufgabe wählt der Nutzer Quelle oder bestätigte Revision,
   Kanalrollen, Intervall und Profil. Eine neue Quelle verwirft ungültige Zuordnungen nach Hinweis.
   Jede nachfolgende Zeile ergänzt diese Grunddaten. Der zugehörige Fachabschnitt mit dem Suffix `.a` liefert
   die Einheiten, Wertebereiche, Pflichtfelder, Rechenregeln und unabhängigen Kontrollfälle.
2. **Prüfen.** Die Ansicht zeigt die aufgelösten Werte und die betroffenen Module. Fehler nennen Feld,
   Ursache und erlaubte Korrektur. Fokus und Eingaben bleiben beim ersten Fehler. Eine Änderung nach der
   Prüfung entzieht die Startfreigabe bis zur erneuten Prüfung. Der bisherige Ergebnisstand behält seine Kennung.
3. **Ausführen.** „Starten“ bindet den geprüften Entwurf. Nach Annahme zeigt die Ansicht Kennung, aktuellen
   Abschnitt und Fortschritt mit Einheit. Bei offenem Ende zeigt sie die verarbeitete Zeit. Ein Doppelklick
   erzeugt keinen zweiten Lauf. Für die Dateisitzung regelt SPEC-067 Reservierung, Wiederholung und Neuladen.
4. **Beenden.** „Abbrechen“ bietet Fortsetzen oder Bestätigen. Nach Bestätigung wartet die Ansicht auf den
   tatsächlichen Endstatus. Ein vorher eingetroffener Abschluss bleibt maßgeblich. Ein fachlicher Budgetstopp
   hat einen eigenen Grund. Ein abgelehnter Parameterwechsel lässt den gültigen Lauf bestehen.
5. **Auswerten.** Der Nutzer wählt eine Spur oder Revision und prüft das genannte Zielbild. Einheiten,
   Zeitbasis, Kanal und Gültigkeit bleiben beim Zoomen und Umschalten erhalten. Anzeigen unterscheiden
   gültige Null, fehlende Beobachtung, unbestimmte Schätzung und technische Störung. Ein Befund ohne
   ausreichende Evidenz darf als solcher veröffentlicht werden. Jede Korrektur öffnet einen neuen Entwurf.
6. **Weitergeben.** Ein Folgeauftrag bindet die gewählte Quelle oder einen zuvor gesicherten Stand erneut.
   Vor Ablösung des letzten Web-Ergebnisses kann der Nutzer es herunterladen. Ein Export meldet Umfang,
   Profil und Erfolg oder Fehler. Eine Wiederholung nutzt dieselbe bestätigte Revision.

#### Ablaufarten und Zustand

Die Spalte „Weg“ bindet die Aufgabe an die folgende Bedienfolge und den zugehörigen Zustand.
Für die Wege E und P endet die Prüfung am freigegebenen Entwurf. Die Schritte für den Rechenlauf
gelten ab der anschließenden Ausführung. L ordnet sich bei einer Änderung dem bereits aktiven Lauf zu.
V und I lesen einen vorhandenen Stand. W umfasst die Sitzung und darin die Auswahl der Dateimodule.

| Weg | Bedienfolge und maßgeblicher Zustand |
|---|---|
| E | Eingang wählen → prüfen → gültige Quelle in den Entwurf übernehmen. Abwahl verwirft die Auswahl. |
| P | Profil bearbeiten → auflösen → wirksame Konfiguration bestätigen. Zurücksetzen stellt die gültigen Vorgaben her. |
| A | Analyse starten → Fortschritt beobachten → Befund an der Quellposition öffnen. |
| T | Transformation planen → berechnen → Achsen, Rand und Skala prüfen → Ergebnis zur Weiterverarbeitung wählen. |
| R | Signalweg vorbereiten → Vorschau prüfen → Renderauftrag bestätigen → Eingang und Ausgang vergleichen. |
| C | Referenz und Prüfsignal binden → Ausrichtung prüfen → Abweichung und Messgültigkeit lesen. |
| S | Suchraum binden → Suche starten → Verlauf prüfen → bestätigten Kandidaten auswählen oder verwerfen. |
| L | Lauf oder Verbindung öffnen → Ereignisse mit Bestätigung beobachten → geordnet stoppen oder abbrechen. |
| B | Stand und Ziel prüfen → Übertragung bestätigen → Abschluss kontrollieren. Beim Import erst nach Prüfung ersetzen. |
| V | Vorhandenen Befund öffnen → Ansicht verändern → zum Messstand zurückkehren. |
| I | Diagnose eines vorhandenen Laufs öffnen → Nachweis oder betroffene Stelle lesen → zum Auftrag zurückkehren. |
| M | Prüfprofil binden → Messung ausführen → unabhängiges Urteil und Messprotokoll prüfen. |
| W | Sitzung nach SPEC-067 eröffnen → Dateiauftrag nach SPEC-068 bedienen → Sitzung beenden. |

**Leseregel.** Jede Zeile ist eine Bedienprobe. Die Spalte „Aktion“ nennt die aufgabenspezifische Eingabe.
„Ergebnis“ bezeichnet die sichtbare Antwort. Für die Gegenprobe wird nur die genannte Bedingung
geändert. Eine Ablehnung vor Start erhält den Entwurf. Ein unbestimmter Messwert betrifft den ausgewiesenen
Bereich. Das Fachprofil entscheidet über die Fortsetzung der übrigen Berechnung. Für Diagnosen liefert der
Auftrag den Prüfgegenstand, bei den vier internen Nachweisen entfällt ein eigener Startknopf.

#### Aufnahme und Befunde

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-01 | Datei prüfen | E | Datei wählen und Kopf prüfen | Dauer, Kanäle und Startfreigabe | Defekten Header melden und Ersatz wählen |
| LH-FA-02 | Stream verfolgen | L | Quelle und Fenster binden, Empfang starten | Fortlaufende Frames und Lücken | Bei Unterbrechung Lücke auf der Zeitachse markieren |
| LH-FA-03 | Module kombinieren | P | Module aktivieren und registrierte Erweiterung prüfen | Wirksame Auswahl mit Herkunft | Unverträgliche Kombination vor Start markieren |
| LH-FA-04 | Pegel und Spektrum | A | Kanal, Fenster und Hop wählen | RMS, Peak und Spektrum mit Einheit und Frame | Stille kennzeichnen, leeren Ausschnitt ablehnen |
| LH-FA-05 | Gleichzeitige Töne | A | Polyphonieprofil für Intervall setzen | Gleichzeitige Tonspuren mit Sicherheit | Unaufgelöste Paare markieren |
| LH-FA-06 | Chorus suchen | A | Chorus je Fenster prüfen | Effektstatus mit Belegintervall | Bei Messlücke Urteil offenlassen |
| LH-FA-07 | Chorus schätzen | A | Gültige Chorus-Spur auswählen | Rate, Tiefe und Grundverzögerung | Nicht bestimmbare Parameter einzeln ausweisen |
| LH-FA-08 | Befunde ausgeben | B | Abschluss und Ziel wählen | Status und Ergebnis je Modul in API oder CLI | Fehlgeschlagene Ausgabe am selben Stand wiederholen |
| LH-FA-09 | Analyseprofil | P | YAML laden, CLI-Werte setzen oder neuen Lauf vorbereiten | Effektive Werte mit Herkunft und frischem Zustand | Ungültigen Wert am Feld korrigieren |
| LH-FA-10 | Aufnahme starten | L | Gerät, Kanäle und Rate wählen, aufnehmen und stoppen | Erfasste Frames und Ausfälle | Bei verweigertem Zugriff Gerät neu wählen |
| LH-FA-11 | Tonspur verfolgen | A | Tonspur und Zeitbereich markieren | Tonhöhe, relativer Pegel und Grenzen | Unstimmhafte Lücke offenlassen |
| LH-FA-12 | Akkorde prüfen | A | Erkennungsbereich festlegen und Akkord anklicken | Intervall, Tonklassen und Alternativen | Uneindeutigen Wechsel markieren |
| LH-FA-13 | Noten übertragen | B | Tonereignisse und Zielraster wählen | Lesbare Ereignisse und SMF mit Dauer und Anschlag | Unspielbare Zuordnung vor Export melden |
| LH-FA-14 | Stimmen trennen | A | Stimm- und Instrumentenspuren auswählen | Überlappende Quellen mit Spurkennung | Unsichere Trennung markieren |

#### Effekte und Zeitachse

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-15 | Flanger | A | Flanger-Suche auf Laufzeitbereich begrenzen | Veränderliche Kammstruktur und Rückkopplung | Bei Mehrdeutigkeit Chorus als Alternative zeigen |
| LH-FA-16 | Phaser | A | Phasermodell und Frequenzband wählen | Kerben und zeitlicher Verlauf | Unzureichend belegte Stufenzahl offenlassen |
| LH-FA-17 | Vibrato | A | Trägerton und Beobachtungsfenster wählen | Modulationsrate und Tonhöhenhub | Bei fehlendem Träger Schätzung sperren |
| LH-FA-18 | Tremolo | A | Pegelspur und Modulationsband wählen | Rate und Modulationstiefe | Stille aus der Tiefenschätzung ausschließen |
| LH-FA-19 | Echozeiten | A | Echo-Suchintervall wählen | Wiederholungen mit Abstand und Stärke | Außerhalb des Fensters liegende Echos offenlassen |
| LH-FA-20 | Hall erkennen | A | Abklingabschnitt markieren | Hallbefund und Abklingdauer | Abgeschnittenen Nachlauf kennzeichnen |
| LH-FA-21 | Verzerrung erkennen | A | Anregung und Auswerteband festlegen | Verzerrungshinweise mit Spektralbezug | Übersteuerung der Quelle als Störung melden |
| LH-FA-22 | Effektkombination | A | Effektfamilien gemeinsam prüfen | Einzelurteile und kombinierter Status | Widersprüchliche Befunde nebeneinander erhalten |
| LH-FA-23 | Stereobreite | A | Kanalpaar und erweitertes Chorus-Profil wählen | Breite und kanalbezogene Modulation | Bei Mono räumliche Aussage sperren |
| LH-FA-24 | Zeitachsen koppeln | V | Cursor setzen, Messung und Simulation überlagern | Synchrone Spuren und Verzögerungskurve | Bei Lücke nur das Modell fortzeichnen |
| LH-FA-25 | Refrain finden | A | Mindestlänge und Wiederholungen wählen | Anspringbare Refrainsegmente | Bei fehlender Wiederholung leere Trefferliste zeigen |

#### Medien und Berichte

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-26 | Datei dekodieren | E | Format erkennen oder Rohdatenprofil setzen | Geprüfte Rate, Wortbreite und Kanalzahl | Bei RAW fehlende Angaben nachfordern |
| LH-FA-27 | Kanalbezug prüfen | I | Importdiagnose aufklappen | Kanalrollen, Framebezug und Zeitursprung | Bei unbekannter Belegung keine Rollen erfinden |
| LH-FA-28 | Stream verbinden | L | Quelle, Senke und Blockprofil verbinden | Bestätigte Abschnitte und Restblock | Rückstau anzeigen, ausstehende Ausgabe erhalten |
| LH-FA-29 | Bericht erstellen | B | Format und Umfang bestätigen | Bericht mit Profil, Einheiten und Endstatus | Unzulässiges Format vor Ausgabe sperren |
| LH-FA-30 | Referenz ausrichten | E | MIDI und Zeitkarte laden oder Prüfsignal konfigurieren | Ereignispositionen oder Signal mit bekannten Sollwerten | Bei fehlender Zeitbasis Zuordnung stoppen |
| LH-FA-31 | Audio ausgeben | B | Signal, Format, Rate und Kanäle wählen | Audiodatei mit tatsächlichem Ausgabeprofil | Unzulässige Kodierung vor Schreiben melden |

#### Rekonstruktion

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-32 | Quelle aufbauen | R | Quellen und Effektbausteine verbinden | Gerendertes Signal und aktiver Graph | Fehlenden Ausgang am Graphen markieren |
| LH-FA-33 | Parameter anpassen | S | Referenz, Komponenten und Startwerte binden | Parameter und Rekonstruktion im A/B-Vergleich | Unbestimmte Parameter offenhalten |
| LH-FA-34 | Phase ausrichten | R | Anfangsphase und absolute Zeit festlegen | Phasenverlauf über Blockgrenzen | Widersprüchlichen Zeitursprung melden |
| LH-FA-35 | Rest abhören | C | Referenz und Modell ausrichten, Differenz wählen | Original, Modell und Rest auf derselben Achse | Fehlende Überdeckung melden |
| LH-FA-36 | Rest erneut analysieren | S | Rest und Iterationsgrenze festlegen | Neue Komponenten und Rest je Schritt | Bei fehlender Verbesserung letzten gültigen Stand zeigen |
| LH-FA-37 | Parameter nachführen | S | Freie Parameter und Schrittregel wählen | Geprüfte und angenommene Werte | Unzulässigen Schritt mit Grund verwerfen |
| LH-FA-38 | Suche beenden | S | Toleranzen und Suchgrenzen setzen | Abbruchgrund und beste bestätigte Revision | Ungültige Bewertung getrennt von Konvergenz führen |
| LH-FA-39 | Effekt rekonstruieren | S | Effektmodell und Zielaufnahme wählen | Rekonstruierte Kette und Abweichung | Bei gleichwertigen Modellen Alternativen belassen |
| LH-FA-40 | Komponente isolieren | R | Komponente markieren und stummschalten | Isolat und verbleibende Mischung | Bei geteilter Energie Zuordnung prüfen lassen |
| LH-FA-41 | Effekt reduzieren | R | Erkannten Effekt und Zielstärke wählen | Vergleich von Original und Bearbeitung | Irreversiblen Anteil kennzeichnen |
| LH-FA-42 | Modell speichern | B | Bestätigtes Modell und Umfang wählen | Versioniertes Modell mit Zeitbasis | Unvollständige Bindung vor Export melden |
| LH-FA-43 | Modell laden | R | Modell mit Ressourcen laden und rendern | Wiedergabe und Abweichung zur Referenz | Inkompatible Modellversion abweisen |

#### Modellsuche

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-44 | Annahmen festlegen | P | Quelltyp, Kettenregeln und Grenzen festlegen | Versioniertes Annahmenprofil | Leeren Wertebereich am Parameter markieren |
| LH-FA-45 | Kandidaten bilden | S | Beobachtung, Befunde und Suchbudget wählen | Kandidaten mit Herkunft und Kette | Leeren Suchraum begründen |
| LH-FA-46 | Modelle vergleichen | S | Vergleichsprofil und Kontrollintervall fixieren | Rang, Fehlerterme und Gleichstände | Abweichende Profile getrennt führen |
| LH-FA-47 | Inverse Lösung stabilisieren | S | Inversmodell und Regularisierung wählen | Restfehler und Verstärkungsgrenzen | Schlecht konditionierte Bänder markieren |
| LH-FA-48 | Reihenfolge prüfen | S | Stufen erlauben und Reihenfolgen prüfen | Gerichtete Ketten und Rangabstand | Ununterscheidbare Folgen gemeinsam ausweisen |
| LH-FA-49 | Quelle und Kette abstimmen | S | Quelle und Effektparameter freigeben | Gemeinsamer Verlauf und Kontrollfehler | Bei Verschlechterung letzte Annahme behalten |
| LH-FA-50 | Lücke ergänzen | S | Lücke und Kontext markieren | Ergänzung mit Herkunft und Unsicherheit | Bei fehlendem Kontext Lücke erhalten |
| LH-FA-51 | Suche verfeinern | S | Kandidaten und Restbudget festlegen | Verfeinerte Nachfolger mit Elternbezug | Budgetende als Teilabdeckung anzeigen |
| LH-FA-52 | Komplexität prüfen | C | Kandidaten nebeneinander auswählen | Stufen, freie Parameter, Quellen und Strafe getrennt vom Fehler | Fehlende Modellstruktur melden |
| LH-FA-53 | Empfindlichkeit | C | Parameter und Störintervall wählen | Fehleränderung und Vertrauensbereich | Nicht identifizierbare Richtung markieren |
| LH-FA-54 | Annahmen übertragen | B | Annahmen speichern, erneut laden und prüfen | Versions- und Profilvergleich | Unbekannte Version vor Übernahme abweisen |
| LH-FA-55 | Suchraum begrenzen | P | Quellenzahl, Festwerte und Verbote setzen | Verbleibende Freiheitsgrade | Widerspruch an beiden Regeln markieren |

#### Klangerzeugung

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-56 | Analoges Modell | R | Oszillator, Rauschen, Filter und Verstärker koppeln | Signalweg und Ausgangspegel | Unzulässigen Arbeitspunkt anzeigen |
| LH-FA-57 | Digitale Quelle | R | Digitale Klangquellen auswählen und summieren | Zweigsignale und Gesamtklang | Fehlende Quelle je Zweig melden |
| LH-FA-58 | Oszillator einstellen | R | Welle, Phase, Frequenz und Pulsbreite setzen | Schwingungsverlauf und wirksame Stimmung | Ungültige Pulsbreite zurückweisen |
| LH-FA-59 | Modulation | R | Träger, Modulator und AM, FM, PM oder Ring wählen | Seitenbänder und Modulationssignal | Nicht darstellbare Bänder kennzeichnen |
| LH-FA-60 | Teiltöne formen | R | Teiltonfrequenzen, Phasen und Pegel oder Filter setzen | Teiltonsummen oder gefilterte Quelle | Ausgeblendete Teiltöne oberhalb der Bandgrenze nennen |
| LH-FA-61 | Wavetable | R | Tabelle, Position und Interpolation wählen | Interpolierter Zyklus und Spektrum | Leere Tabelle ablehnen |
| LH-FA-62 | Sample und Körner | R | Sample, Schleife, Körnerdauer und Dichte wählen | Kornpositionen und Vorschau | Schleife außerhalb des Samples abweisen |
| LH-FA-63 | Resonanzkörper | R | Anregung, Material und Resonanzmodell wählen | Moden und Ausschwingverlauf | Instabiles Modell vor Ausgabe stoppen |
| LH-FA-64 | Resonator | R | Modus, Frequenz und Güte einstellen | Resonanzen und Übertragungsverlauf | Unzulässige Güte markieren |
| LH-FA-65 | Modulation erzeugen | R | ADSR, freie Segmente oder LFO mit Zeitbasis setzen | Hüllkurve und wirksame Modulation | Widersprüchliche Segmentzeiten markieren |
| LH-FA-66 | Modulationsmatrix | P | Quelle, Ziel und Modulationstiefe verbinden | Matrix mit Polarität und Zielbereich | Unzulässiges Ziel sperren |
| LH-FA-67 | Signalfluss | P | Anschlüsse verbinden und Plan prüfen | Ausführbare Pfade und Rückführungen | Unverzögerten Zyklus am Pfad melden |
| LH-FA-68 | Stimmen zuteilen | R | Modus, Kapazität und Überlastregel wählen, Noten senden | Voice-ID, Sustain, Release und Ersetzungen | Fremdes Note-off melden, aktive Stimmen schützen |
| LH-FA-69 | Automation | L | MIDI-Kanal, Ereigniszeit und Parameter binden | Angewandte Ereignisse mit Sampleposition | Ungültige Zuordnung zurückweisen |
| LH-FA-70 | Bauteiltoleranzen | R | Drift, Toleranzen und Startwert setzen | Wiederholbarer Verlauf je Stimme | Nicht reproduzierbare Konfiguration kennzeichnen |
| LH-FA-71 | Aliasing prüfen | R | Oversampling und Schutzprofil wählen | Interne Rate und Aliasvergleich | Zu teures Profil vor Start ablehnen |
| LH-FA-72 | Patch übertragen | B | Patch speichern oder in Entwurf laden | Module, Verbindungen und Versionsprüfung | Bei Importfehler bisherigen Patch erhalten |
| LH-FA-73 | Syntheseart erkennen | S | Aufnahme und zugelassene Synthesefamilien wählen | Plausible Verfahren mit Evidenz | Unbekannte Quelle offenlassen |
| LH-FA-74 | Patch schätzen | S | Parameterbereiche und Zielsignal festlegen | Geschätzte Werte und Nachrendering | Unbestimmte Werte mit Intervall zeigen |
| LH-FA-75 | Patchvarianten | S | Patchfamilien und Suchbudget setzen | Gerenderte Varianten, Residuum und Abdeckung | Bei Budgetende offene Alternativen nennen |
| LH-FA-76 | Quellen mischen | R | Synthesezweige und Mischgewichte setzen | Einzelbeiträge und Summe | Ungültige Zweigreferenz markieren |
| LH-FA-77 | Klang formen | R | Spektralmaske, Vektorposition oder Waveshaping setzen | Geformtes Spektrum und Pegel | Fehlende Eckquelle benennen |

#### Filterentwurf

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-78 | RC-Glied | R | Widerstand, Kapazität und Hoch- oder Tiefpass wählen | Grenzpunkt und Phasengang | Nicht positive Bauteilwerte ablehnen |
| LH-FA-79 | Flankensteilheit | R | Ordnung zwei bis vier, Profil und Grenzfrequenz wählen | Flanke und gemessene Bandgrenzen | Unerfüllbare Ordnung melden |
| LH-FA-80 | Transistor-Ladder | R | Transistorstufen, Ansteuerung und Resonanz setzen | Sättigungsverlauf und Frequenzgang | Unsicheren Betriebsbereich sperren |
| LH-FA-81 | Dioden-Ladder | R | Diodenkennlinie und Pegel wählen | Arbeitspunkt und Obertonbild | Fehlende numerische Konvergenz melden |
| LH-FA-82 | OTA-Filter | R | Steuerstrom und OTA-Profil setzen | Wirksame Grenzfrequenz und Ausgang | Strom außerhalb des Profils markieren |
| LH-FA-83 | Kaskade | R | Stufen und Filtermodi zusammenstellen | Einzelantworten und Kaskade | Nicht unterstützten Modus je Stufe melden |
| LH-FA-84 | Selbstoszillation | R | Selbstoszillation ausdrücklich aktivieren und begrenzen | Schwingungspegel und Schutzstatus | Bei Grenzverletzung Ausgabe sicher stoppen |
| LH-FA-85 | Keytracking | R | Bezugston, Tracking und Hüllkurve setzen | Grenzfrequenz über die Zeit | Überschreitung der Bandgrenze anzeigen |
| LH-FA-86 | Filterzweige | R | Zweige seriell oder parallel verbinden | Zweigpegel und Summenantwort | Fehlende Laufzeitanpassung melden |
| LH-FA-87 | Filter messen | S | Anregung und Filterantwort ausrichten | Filterwerte und Anpassungsfehler | Unangeregte Bänder ausnehmen |
| LH-FA-88 | Blindschätzung | S | Beobachtung und mögliche Topologien wählen | Plausible Filter und Unsicherheit | Bei Stille keine Rangfolge behaupten |
| LH-FA-89 | Filterfahrt | S | Fenster und zulässige Parameteränderung setzen | Zeitspur der Filterwerte | Messlücken von konstanten Werten unterscheiden |

#### Spektren und Merkmale

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-90 | Transformation | T | Richtung, Länge, Fenster und Hop wählen | Komplexe Bins oder Rücksignal mit Zeitbezug | Ungültige Überlappung am Hop melden |
| LH-FA-91 | Skalen vergleichen | T | CQT- oder Wavelet-Raster bestimmen | Koeffizienten je Skala und gültiger Zeitbereich | Nicht gestützte Randbereiche markieren |
| LH-FA-92 | Signalbezug | T | Hilbert, Korrelation oder Cepstrum und Bezug wählen | Analytisches Signal, Lag oder Quefrenz | Bei Nullnorm normierten Wert offenlassen |
| LH-FA-93 | Impulsantwort falten | T | Eingang, IR und Kanalpaare binden, Tail ausgeben | Gefaltete Kanäle samt letztem Frame | Fehlende Kanalroute vor Start melden |
| LH-FA-94 | Filter entwerfen | T | Sollbänder, Ordnung und Entwurfsart wählen | Koeffizienten, Antwort und Verzögerung | Instabile Pole vor Anwendung melden |
| LH-FA-95 | Zeitbasis ändern | T | Zielrate und Teilverzögerung setzen | Neue Länge und Bezug zur Eingangsachse | Unzulässige Zielrate zurückweisen |
| LH-FA-96 | Wortbreite reduzieren | T | Wortbreite, Dither, Seed und DC-Modus setzen | Quantisierter Ausgang und Offsetvergleich | Unvereinbare Quantisierungsregeln sperren |
| LH-FA-97 | Teiltöne verfolgen | A | Grundtonspur und Teiltonfenster wählen | Teiltonbahnen und Inharmonizität | Kreuzende Spuren als unsicher markieren |
| LH-FA-98 | Formanten messen | A | Sprachintervall und LPC-Ordnung wählen | Spektralhülle und Formantfrequenzen | Instabile Schätzung pro Fenster ausweisen |
| LH-FA-99 | Mel und MFCC | A | Mel-Bänder, Frequenzgrenzen und Koeffizientenzahl setzen | Mel-Karte und MFCC je Frame | Leeres Dreiecksband melden |
| LH-FA-100 | Klangfarbe messen | A | Frequenzbereich und Merkmale wählen | Schwerpunkt, Flachheit und Roll-off | Bei Nullenergie Schwerpunkt offenlassen |
| LH-FA-101 | Anschläge finden | A | Einsatzschwelle und Trennprofil wählen | Anschläge sowie harmonische und perkussive Spur | Unklare Ereignisse mit Unsicherheit führen |
| LH-FA-102 | Rauschprofil | A | Rauschintervall und Modulationsband markieren | Rauschprofil und Modulationsspitzen | Zu kurze Referenz nachfordern |
| LH-FA-103 | Aufnahmen abgleichen | A | Abfrage und Vergleichsbestand binden | Ähnlichkeit und lokalisierte Treffer | Treffer unter Schwelle auslassen |

#### Dynamik

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-104 | Kompression | R | Detektor, Knie, Schwelle, Verhältnis und Zeitkonstanten setzen | Pegelkennlinie und zeitliche Reduktion | Unzulässiges Verhältnis am Feld anzeigen |
| LH-FA-105 | Pegel regeln | R | Regeltyp, Schwellen und Zielpegel setzen | Verstärkungsverlauf und Schaltzustände | Vertauschte Hysteresegrenzen ablehnen |
| LH-FA-106 | Bänder bearbeiten | R | Trennfrequenzen und Zischlautband wählen | Reduktion je Band und Summensignal | Überkreuzte Bandgrenzen markieren |
| LH-FA-107 | Transienten formen | R | Attack- und Sustain-Anteil dosieren | Hüllkurve vor und nach dem Eingriff | Bei fehlender Transiente Bypass ausweisen |
| LH-FA-108 | Steuersignal | R | Steuerquelle, Detektor und Vorlauf einstellen | Steuerspur und zusätzliche Verzögerung | Fehlenden Steuerkanal melden |
| LH-FA-109 | Kennlinie schätzen | S | Trocken- und Nassspur binden | Geschätzte Schwelle, Verhältnis und Zeitkonstanten | Bei fehlender Pegelvariation Schätzung begrenzen |
| LH-FA-110 | Dynamik zurückgewinnen | R | Dynamikmodell und maximale Anhebung setzen | Rekonstruktion und begrenzte Bereiche | Verlorene Spitzen als unsicher führen |

#### Raum und Kanäle

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-111 | Raumantwort messen | A | Anregung und Antwort mit gemeinsamer Zeitbasis wählen | IR mit Laufzeit und komplexer Übertragung | Nicht angeregte Bänder ausblenden |
| LH-FA-112 | Nachhall untersuchen | T | Raumantwort und Auswerteband wählen | Faltung, Nachlauf und Nachhallmaße | Bei kurzem Abklingen ungültige Schätzung begründen |
| LH-FA-113 | Raum korrigieren | R | Aufnahme, Raumantwort und Korrekturziel binden | Korrigierte Fassung und wirksame Begrenzung | Instabile Inversion verhindern |
| LH-FA-114 | Stereobild prüfen | T | Kanalpaar, Panorama und M/S-Richtung festlegen | Korrelation und getrennte Kanalpegel | Bei Mono Paaranalyse sperren |
| LH-FA-115 | Räumlich rendern | R | Richtung, Hörerprofil und Raumformat wählen | Ohrsignale oder räumliche Kanäle | Unpassende Kanalordnung melden |
| LH-FA-116 | Richtung schätzen | A | Mikrofonpositionen und Zielrichtung eintragen | Ortung und ausgerichteter Strahl | Mehrdeutige Geometrie anzeigen |

#### Zeit und Tonhöhe

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-117 | Dauer ändern | R | Zeitfaktor und Anker setzen | Neue Länge und Tonhöhenvergleich | Unvereinbare Zeitanker melden |
| LH-FA-118 | Tonhöhe versetzen | R | Intervall und Längenerhalt wählen | Tonhöhenverhältnis und Ausgabedauer | Unzulässige Zielhöhe markieren |
| LH-FA-119 | Formanten behandeln | R | Hüllkurve erhalten oder verschieben | Formantpositionen vor und nach Eingriff | Unstimmhafte Fenster getrennt behandeln |
| LH-FA-120 | Stimmung korrigieren | R | Zielskala und Zusatzstimmen wählen | Korrektur je Ereignis und Harmoniestimmen | Unsichere Tonhöhe ausnehmen |
| LH-FA-121 | Vocoder | R | Träger, Modulator und Bänder verbinden | Übertragene Hüllkurven und Ausgang | Fehlenden Träger melden |
| LH-FA-122 | Spektren überblenden | R | Zwei Quellen ausrichten und Mischkurve zeichnen | Spektraler Übergang mit Endpunkten | Leere Überdeckung melden |

#### Rhythmus und Struktur

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-123 | Tempo messen | A | Tempobereich und Puls wählen | Beatpositionen und BPM-Alternativen | Halb- und Doppeltempo bei Gleichstand zeigen |
| LH-FA-124 | Taktkarte | A | Beatspur und zulässige Takte wählen | Taktanfänge und Tempokarte | Fehlende Beats als Lücke erhalten |
| LH-FA-125 | Groove messen | A | Referenzraster und Unterteilung wählen | Swing-Verhältnis und lokale Zeitfehler | Bei zu wenigen Paaren Wert offenlassen |
| LH-FA-126 | Tonvorrat | A | Intervall und zulässige Modi wählen | Tonart und alternative Skalen | Bei geringer Evidenz keine Festlegung treffen |
| LH-FA-127 | Harmonie prüfen | A | Akkordspur und Tonartkontext wählen | Harmonische Funktion je Abschnitt | Fehlenden Kontext kennzeichnen |
| LH-FA-128 | Abschnitte gliedern | A | Struktur-, Percussion- oder Instrumentenspur wählen | Abschnitte und zugehörige Ereignisse | Nicht zuordenbare Quelle offenlassen |

#### Weitere Klangquellen

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-129 | Sprachmodell | R | Anregung, Formanten und LPC-Modell festlegen | Quell- und Filteranteil | Instabile Koeffizienten ablehnen |
| LH-FA-130 | Impulsform | R | Pulsdichte oder Phasenkennlinie einstellen | Pulsfolge oder verzerrter Phasenlauf | Ungültige Kennliniengrenze markieren |
| LH-FA-131 | Textur erzeugen | R | Prozess, Startzustand und Rauschfarbe wählen | Reproduzierbare Textur mit Startwert | Divergierenden Zustand stoppen |
| LH-FA-132 | Samplezonen | R | Samples auf Tasten- und Anschlagzonen verteilen | Getroffene Zone je Ereignis | Unbelegte Zone vor Wiedergabe melden |
| LH-FA-133 | Stimmen bündeln | R | Stimmenzahl, Spreizung und Gleitzeit setzen | Stimmverläufe und Übergang | Kapazitätsgrenze vor Aktivierung anzeigen |
| LH-FA-134 | Stimmung und Ausdruck | L | Stimmungstabelle und Ausdruckskanäle zuordnen | Tonabweichung und Ausdruck je Stimme | Kanalüberschneidung melden |
| LH-FA-135 | Arpeggiator | R | Gehaltene Tasten, Richtung und Raster wählen | Zeitgeordnete Ereignisse und Freigaben | Bei leerer Eingabe verbleibende Noten beenden |

#### Qualität und Reparatur

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-136 | Rekonstruktion bewerten | C | Ziel und Rekonstruktion mit Skalenprofil wählen | Spektralabstände je Auflösung und Gesamtfehler | Bei abweichender Normierung Vergleich sperren |
| LH-FA-137 | Lautheit messen | A | Messprofil und Programmbereich wählen | LUFS je Zeitmaß und True Peak in dBTP | Bei fehlenden gültigen Blöcken Grund nennen |
| LH-FA-138 | Maskierung | T | Hörskala und Maskierer wählen | Schwellen und Abstand je Hörband | Leere Bänder kennzeichnen |
| LH-FA-139 | Fehler lokalisieren | C | Referenz und Prüfsignal zeitlich ausrichten | Transientenfehler und räumliche Abweichung | Bei Mono räumliche Terme ausnehmen |
| LH-FA-140 | Referenzqualität | C | Referenz, Schätzung und Kanalregel festlegen | SNR, SDR und SI-SDR mit Sonderstatus | Nullreferenz von perfekter Rekonstruktion trennen |
| LH-FA-141 | Optimierungsziel | S | Gewichte, Referenzskalen und harte Grenzen festlegen | Zielbeiträge und akzeptierte Revisionen | Nichtpositive Skala ablehnen |
| LH-FA-142 | Rauschen entfernen | R | Rauschprobe oder Brummreihe wählen | Bereinigtes Signal und entfernter Anteil | Verunreinigte Probe zur Korrektur markieren |
| LH-FA-143 | Klicks reparieren | R | Klickmaske prüfen und Eingriffe bestätigen | Reparierte Frames und Differenz | Unsichere Treffer überspringen |
| LH-FA-144 | Defekte reparieren | R | Übersteuerung oder Aussetzer markieren und Vorschau prüfen | Ersetzte Intervalle und Vertrauensstatus | Unzureichenden Kontext melden |
| LH-FA-145 | Luftstöße reduzieren | R | Wind- oder Plosivbereich markieren | Lokale Dämpfung und Reststörung | Unbeteiligte Bereiche unverändert lassen |
| LH-FA-146 | Band ergänzen | S | Zielband und Rekonstruktionsprofil wählen | Gemessene und geschätzte Anteile getrennt | Bei fehlender Evidenz Ergänzung auslassen |
| LH-FA-147 | Verzerrung messen | A | Prüftöne, Messband und Stützstellen wählen | THD, THD+N und IMD mit Bezugspegel | Kollidierende Linien als unbestimmt führen |

#### Betrieb und Messlabor

| Bezug | Aufgabe | Weg | Aktion | Ergebnis | Gegenprobe oder Reaktion |
|---|---|---|---|---|---|
| LH-FA-148 | Ratenübergang prüfen | I | Zweig in der Ratenansicht öffnen | Ein- und Ausgangsrate mit Frameabbildung | Unzulässiges Verhältnis am Übergang melden |
| LH-FA-149 | Kanäle synchronisieren | I | Kanalgruppe und Latenzansicht öffnen | Ausgleich je Kanal und Restversatz | Fehlende Zeitreferenz ausweisen |
| LH-FA-150 | Steuerweg glätten | P | Sidechain und Glättungsdauer zuordnen | Steuerpfad und wirksame Rampe | Unzulässige Schleife vor Freigabe melden |
| LH-FA-151 | Patch wechseln | L | Patchänderung planen und zum Zielzeitpunkt anwenden | Aktive Version und Übergangsstatus | Bei Ablehnung alten Patch weiterführen |
| LH-FA-152 | Zustand fortsetzen | L | Sicherung anfordern, kompatiblen Stand wählen und fortsetzen | Versionsbezug und nächster Frame | Bei Profilkonflikt aktuellen Zustand behalten |
| LH-FA-153 | Rendering vergleichen | I | Nachweis desselben Profils mit zwei Blockteilungen öffnen | Blockteilung, EOF und erste Abweichung | Fehlenden Nachweis als ungeprüft führen |
| LH-FA-154 | Auslastung überwachen | L | Zeitfenster und Ressourcenansicht wählen | Fristverletzungen, Last und Pufferstände | Verlorene Diagnosen als Lücken markieren |
| LH-FA-155 | Messsignal vorbereiten | M | Referenz, Signalprofil und Prüfling auswählen | Anregung, Soll-Ist-Abweichung und Messurteil | Fehlende Sollreferenz vor Messbeginn melden |
| LH-FA-156 | Sitzung öffnen | W | Sitzung öffnen, Datei konfigurieren, starten und exportieren | Fortschritt, Zeitspuren und Download | Verbrauchten Startcode ablehnen und Neustart erklären |

#### Entscheidungen beim Wechsel der Aufgabe

| Ausgangspunkt und Aktion | Entscheidung der Ansicht | Rückkehr und Gegenprobe |
|---|---|---|
| Hilfetext oder Beispiel → Eingabewerkzeug | Profil und zugelassene Quelle ermitteln, Beispielherkunft auflösen und eigene Eingaben verlangen | Ohne Berechtigung bleibt die Auswahl erhalten. Ein Beispiel kann keinen Messstatus setzen. |
| Eingabe → andere Aufgabe | Kompatible Werte mit Einheit übernehmen, geänderte Felder hervorheben und Abhängigkeiten prüfen | Bei einem Konflikt beide Werte im Entwurf zeigen. „Zurück“ öffnet den ursprünglichen Entwurf. |
| Lauf → andere Ansicht | Den laufenden Auftrag weiter anzeigen und einen konkurrierenden Start gemäß SPEC-067 sperren | Wechsel der Anzeige und Abbruch bleiben getrennte Aktionen. |
| Ergebnis → Messung | Quelle, Revision und Cursor übernehmen. Bei einer abgeleiteten Achse die Zuordnung zur Quelle anzeigen. | Ein Cursor ohne gültige Zuordnung sperrt den Ausschnitt und bietet die Gesamtansicht an. |
| Ergebnis → Bearbeitung | Original als unveränderliche Referenz binden und eine neue Bearbeitungsfassung anlegen | „Verwerfen“ löscht nur den Entwurf. Eine Vorschau überschreibt keine Eingangsdatei. |
| Vergleich → Folgeauftrag | Profil, Parameter und Herkunft der ausgewählten Variante als Eingaben prüfen | Ist ein Vorläufer abgelöst, fordert die Ansicht seine erneute Bereitstellung an. |
| Betrieb → Zustandswechsel | Zielzeit und geplante Änderung anzeigen. Bestätigung mit wirksamer Position abwarten. | Nach Ablehnung zeigt die Ansicht die noch aktive Version und lässt die Korrektur zu. |
| Diagnose → Befund | Ausgewiesene Stelle auf der Originalachse öffnen und betroffene Kanäle hervorheben | Fehlt der Zeitbezug, bleibt die Einzeldiagnose mit ihrem Laufbezug lesbar. |
| Ergebnis → Übertragung | Gewählte Revision und Ziel gemeinsam bestätigen. Bei lokaler Ausgabe die Übergabe an den Browser melden. | Bei unterbrochener Übertragung dieselbe Revision erneut anbieten, solange sie verfügbar ist. |

**Abnahme je Weg.** Der Prüfer öffnet das zugehörige Referenzprofil des Fachabschnitts, stellt den
Ausgangszustand her und protokolliert Aktion, wirksame Werte, sichtbaren Endstand und Gültigkeit. Er vergleicht
die Fachwerte mit dem unabhängigen Soll gemäß dem zugeordneten Qualitätsprofil. Bei der Gegenprobe kontrolliert
er zusätzlich, welche Eingabe erhalten bleibt und ob eine Revision entstehen darf. Eine Bedienprobe mit
vorbereiteten Anzeigen belegt die Navigation. Den Nachweis der Berechnung liefert der ausgeführte Fachauftrag.
Für rein lesende Ansichten vergleicht der Prüfer vor und nach der Aktion dieselbe bestätigte Revision.

#### Zusammenhängende Bedienproben

**Von der Klangquelle zum Patch.** „Synthesizer“ öffnet die zuletzt aktive Quelle. Beim Wechsel von
additiv zu subtraktiv bleiben die Teiltonwerte im Entwurf. Die Vorschau verwendet die wirksame Quelle.
Eine ungültige Filtergrenze verhindert den Start des subtraktiven Zweigs. Nach der Korrektur öffnet
„Stimmen verwalten“ die Belegung. Der Nutzer lädt 16 überlappende Ereignisse und löst ein weiteres aus.
Die Ereignisliste benennt das neue Ereignis und gegebenenfalls die ersetzte Voice-ID. Die Freigabe über
die alte Ereigniskennung lässt die neue Stimme laufen. Zwei gleiche Noten mit regulärem Note-off geben
zuerst die ältere gedrückte Stimme frei. Bei Sustain bleibt die Zuordnung bis zum Pedalende bestehen.
„Alle Klänge aus“ beendet die betroffenen Stimmen. Die Rückkehr erhält Hüllkurve und Quelle.
Die Ereignissimulation kennzeichnet ihre manuelle Release-Grenze. Das hörbare Zielprofil bindet für
LH-FA-68 dieselben Ereignisse an den Renderer und prüft den Referenzpatch gemäß LH-QA-38.

**Vom Modell zum Prüfintervall.** Der Nutzer bindet eine unveränderte Zielquelle, trennt Anpassung
und Kontrolle und fixiert das Budget. „Vergleichen“ zeigt je Kandidat Struktur, geprüfte Werte,
Fehler und Abdeckung. Die Auswahl eines Kandidaten öffnet seine Rekonstruktion und den Rest gemäß
LH-FA-35.a. Ein Wechsel der Modellannahmen führt zurück in den Entwurf. Die vorige Rangfolge behält
ihr Profil. Eine gesperrte Familie bleibt auch bei Verfeinerung ausgeschlossen. Wird das Budget vor
Vollabdeckung verbraucht, zeigt die Ansicht die Zahl geprüfter und offener Varianten. Bei gleicher
Bewertung bleiben die Alternativen erreichbar. Nur bestätigte Modelle gelangen in den regulären Export.

**Von der Datei zur Raumantwort.** Der Cursor eines abgeschlossenen Auftrags bestimmt den Anfang des
FFT-Fensters. Der Nutzer prüft Eingang und Ausgang mit identischem Raster. „Filter-IR“ verwendet den
geprüften Einzelentwurf mit Nullzustand. Seine Herkunft bleibt beim Wechsel vom Auftrag zum Filter sichtbar.
Für die gemessene IR wählt der Nutzer im geeigneten Paarprofil Anregung und Antwort, prüft die Zeitbasis
und übernimmt die bestätigte IR samt Laufzeit in die Faltung. Bei fehlender Anregung bleibt die Messung
gesperrt. Das Ergebnis der Faltung umfasst den ausgewiesenen Nachlauf. Eine Rückkehr zur Filteransicht
erhält getrennte Kennungen für berechnete Filterantwort und gemessene Raumantwort.

**Auftragsmessung im Entwurf.** Die lokale Messansicht verwendet Mono-Eingang und Ausgang desselben
abgeschlossenen Auftrags vor der Dateikodierung. Sie zeigt RMS beider Signale und ihrer Differenz,
Sample-Peak, Mittelwert, Anzahl der Samples ab Vollaussteuerung und den ersten größten absoluten Fehler.
Die Quotienten verwenden den Eingang als Referenz. Die Anzeige nennt bei SI-SDR die Auswertung ohne Mittelwertabzug.
Am Ergebniscursor stehen 256, 1024 oder 4096 Frames zur Wahl. Die Ansicht zeigt die Differenzkurve und
die Log-Spektraldistanz des Rechteckfensters. Sie ergänzt fehlende Endframes mit Nullen, nennt deren Anzahl,
normiert die FFT auf Fensterlänge und verdoppelt nur innere Amplituden des einseitigen Spektrums.
Der Pegelboden beträgt −120 dBFS. Der RMS-Wert der Pegeldifferenzen umfasst DC und Nyquist.
Der Wechsel der Fenstergröße erhält die Gesamtwerte. Ein Einheitsimpuls gegen den halbierten Impuls liefert
bei gleichem Start rund 6,0206 dB Abstand. Die vollständigen Messprofile regeln LH-FA-136.a und LH-FA-140.a.

**Wiederanlauf und Fehlerprüfung.** Eine zweite Eingabe mit ungültigem Profil darf einen laufenden Auftrag
oder sein bestätigtes Ergebnis nicht ersetzen. Der Prüfer trennt während des Laufs die Statusverbindung,
lädt den Tab neu und vergleicht Kennung und Revision. Nach einem bestätigten Abbruch unterbleibt der
reguläre Ergebnisexport. Nach einem erfolgreichen Lauf vergleicht er JSON, JSONL und CSV mit der CLI.
Eine geänderte Simulation, ein gespeicherter Beispielfall und das Schließen der Merkliste verändern keine
dieser Ausgaben. Für Aufgaben außerhalb der Dateisitzung prüft er den ausgewiesenen Adapter und dessen
eigenen Abschlussvertrag.

### SPEC-110 — Projektdatei

Die Projektdatei ist ein JSON-Dokument in UTF-8 mit der Dokumentart `project` und der Dateiendung `.dspproject.json`.
Sie ergänzt die Dokumentarten aus SPEC-004.

| Feld | Typ und Regel |
|---|---|
| schema_version, document_type | Zeichenketten „1.0“ und „project“ |
| project_id | UUID, beim Anlegen vergeben und danach unverändert |
| revision | Ganzzahl von 1 bis 2⁵³ − 1, steigt je Speichervorgang um eins |
| name, notes | Nicht leerer Projektname, Notiz als Zeichenkette oder JSON-null |
| recordings | Liste mit `id`, `name`, `bytes`, `sha256`, `path`, `raw_format` und `notes` |
| profiles | Liste mit `id`, `name`, `config` und `resource_ids` |
| runs | Liste mit `id`, `recording_id`, `profile_id`, `analysis_id`, `build_version`, `module_versions`, `seeds`, `result` |
| resources | Liste mit `id`, `kind`, `name`, `bytes`, `sha256` und `path` |

| Feld in den Listen | Typ und Regel |
|---|---|
| id, recording_id, profile_id | Zeichenketten aus 1 bis 64 Zeichen a–z, A–Z, 0–9, `-` und `_`. Eine `id` kommt im Projekt genau einmal vor |
| name | Nicht leere Zeichenkette, bei Dateien der Dateiname ohne Ordner |
| bytes | Ganzzahl von 0 bis 2⁵³ − 1 |
| sha256 | 64 Zeichen aus 0–9 und a–f |
| path, notes | Zeichenkette oder JSON-null |
| raw_format | Objekt mit den vier folgenden Feldern legt RAW fest, JSON-null die Erkennung des Containers |
| config | Objekt mit der vollständigen wirksamen Konfiguration nach SPEC-001 ohne `raw_format` |
| resource_ids | Liste aller Ressourcenkennungen, die `config` oder eine dieser Ressourcen verwendet, ohne Wiederholung |
| kind | `signal_model`, `assumption_profile`, `patch` oder `audio` für Referenz- und Sampledateien |
| analysis_id, build_version | Nicht leere Zeichenketten |
| module_versions | Objekt mit Modulkennung als Schlüssel und Version als Zeichenkette |
| seeds | Objekt mit Seedkennung als Schlüssel und Dezimalzahl als Zeichenkette, leer ohne Zufallsanteil |
| result | Objekt mit `name`, `bytes`, `sha256` und `path` der Ergebnisdatei |

| Feld in raw_format | Typ und Regel |
|---|---|
| sample_type | `pcm_s16`, `pcm_s24` oder `pcm_s32` für vorzeichenbehaftetes PCM, `float32` für IEEE Float32 |
| byte_order | Zeichenkette „little“ |
| rate_hz | Ganzzahl von 8000 bis 192000 |
| channel_count | Ganzzahl von 1 bis 8, die Kanäle liegen verschachtelt in der Datei |

Alle Felder sind Pflicht, auch wenn ihr Wert JSON-null ist. Listen dürfen leer sein. Seeds stehen als Zeichenkette,
damit Werte über 2⁵³ in jeder Umgebung erhalten bleiben. Unbekannte Felder und Verweise auf fehlende Kennungen führen
zur Ablehnung mit SPEC-012. Dasselbe gilt für einen Schlüssel, der in demselben Objekt mehrfach vorkommt, auch
innerhalb von `config`. Verglichen werden die Schlüssel nach Auflösung der JSON-Escapes. In `config` gelten die
Schlüssel des Auftrags. Die Reihenfolge der Listen bleibt beim Speichern erhalten. Das Beispiel verweist auf die erste
Datei aus Kontrollfall 158.

**Zahlen.** Jede Zahl gilt als binary64-Wert. Zulässig sind endliche Werte mit einem Betrag bis 2⁵³ − 1, auch
innerhalb von `config`. Andere Werte führen mit Feldpfad zur Ablehnung mit SPEC-012. Größere Werte stehen als
Dezimalzahl in einer Zeichenkette. Ganzzahl ist ein Wert ohne Nachkommaanteil, `48000.0` und `4.8e4` bezeichnen
dieselbe Ganzzahl wie `48000`. −0 gilt als 0. Beim Speichern bleibt der binary64-Wert erhalten, die Schreibweise darf
sich ändern. Dieselben Grenzen gelten beim Eintragen eines Profils.

**Angaben zu RAW.** Die Formatangaben gehören zur Aufnahme und stehen nur in `raw_format`. Enthält `config` das Feld
`raw_format`, führt das beim Öffnen und beim Eintragen zur Ablehnung mit SPEC-012. Der Plan übergibt das Objekt des
Eintrags unverändert an den Auftrag. Das Öffnen beurteilt den Inhalt verwiesener Dateien nicht. Eintragen und Start
lehnen eine Aufnahme mit SPEC-012 ab, wenn sie bei gesetztem `raw_format` mit der Kennung von RIFF/WAVE oder FLAC
beginnt oder bei JSON-null kein unterstützter Container erkennbar ist. Bei einem Kanal liegt Mono vor, bei zwei
Kanälen ist der erste links und der zweite rechts. Ab drei Kanälen gilt die Zuordnung als unbekannt.

Zwei Einträge bezeichnen dieselbe Aufnahme, wenn `bytes`, `sha256` und `raw_format` übereinstimmen. Dieselbe Datei mit
anderen RAW-Angaben ist eine andere Aufnahme.

**Dateien in Profilen.** `config` nennt jede benötigte Datei über die `id` ihrer Ressource, nie über einen Pfad. Beim
Eintragen einer YAML-Konfiguration legt das System für jede darin genannte lokale Datei eine Ressource an oder
verwendet den Eintrag mit gleichem Inhalt. Danach ersetzt es die Angabe durch die `id`. Verweist eine Ressource selbst
auf Dateien, trägt das System auch diese ein und nimmt sie in `resource_ids` auf. Ihr Inhalt bleibt dabei unverändert,
die Zuordnung erfolgt über die darin genannte Prüfsumme. Der Start setzt die geprüften Dateien wieder ein.

```json
{
  "schema_version": "1.0", "document_type": "project",
  "project_id": "5f0c1a52-6d1e-4c57-9a53-0f6f1f0f2b11", "revision": 3,
  "name": "Chorusvergleich", "notes": null,
  "recordings": [
    {"id": "a1", "name": "messung.wav", "bytes": 3, "path": "audio/messung.wav",
     "raw_format": null, "notes": null,
     "sha256": "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"}
  ],
  "profiles": [], "runs": [], "resources": []
}
```

**Pfade.** Ein Pfad ist relativ zum Ordner der Projektdatei und verwendet `/` als Trenner. Absolute Pfade, URLs und
`..` führen beim Öffnen zur Ablehnung mit SPEC-012. Beim Eintragen löst das System symbolische Links auf. Liegt das
Ziel außerhalb des Projektordners, trägt `path` JSON-null und `name` den Dateinamen ohne Ordner. Zeigt ein
eingetragener Pfad später über einen Link nach außen, ist der Verweis `unreadable`. Das Ziel wird nicht gelesen, das
Projekt bleibt geöffnet. Der Browser erfährt nicht, ob ein Pfad über einen Link führt. Er bewertet nur die Datei, die
er bei der Ordnerauswahl erhält, sonst meldet er `missing`. Öffnen und Prüfen lesen nur eingetragene und ausdrücklich
angegebene Dateien.

**Bindung beim Start.** Vor dem Start prüft das System die benötigten Verweise erneut. Während der Analyse bildet es
Größe und SHA-256-Wert der ganzen Datei über denselben geöffneten Dateizugriff, aus dem der Decoder liest. Bereiche,
die der Decoder auslässt, liest es dafür bis zum Dateiende mit. Weichen sie am Ende vom Eintrag ab, endet der Lauf mit
SPEC-016 und lässt sich nicht übernehmen. Ressourcen liest es vor dem Start vollständig und prüft den gelesenen
Inhalt.

**Prüfreihenfolge beim Öffnen.** Ressourcenbedarf nach SPEC-039, JSON-Syntax, mehrfache Schlüssel, Dokumentart,
Version, Felder, Kennungen, Pfade. Ungültiges UTF-8, eine Bytereihenfolgemarke am Anfang und einzelne Surrogate in
Zeichenketten zählen als Fehler der JSON-Syntax. Die erste Verletzung beendet das Öffnen mit Feldpfad und Grund. Eine
unbekannte Version endet mit SPEC-016, ein überschrittenes Auftragslimit mit SPEC-011. Danach entstehen die Zustände
der Verweise. Abweichungen dort lassen das Projekt geöffnet. Texte und Namen gelten in jeder Ansicht als Text, nie als
Markup oder Befehl.

**Speichern über die CLI.** Der Schreiber legt die neue Fassung vollständig als temporäre Datei im selben Ordner ab,
schreibt sie auf den Datenträger und ersetzt die Projektdatei durch Umbenennen. Vor dem Ersetzen vergleicht er unter
einer exklusiven Sperre den SHA-256-Wert der vorhandenen Datei mit dem beim Öffnen gelesenen Stand. Die Sperre gilt
für alle Schreiber dieser Projektdatei und bleibt bis nach dem Umbenennen bestehen. Ein zweiter Schreiber wartet
darauf und vergleicht erst danach. Bei Abweichung bricht er mit SPEC-111 ab. Ein Schreibfehler endet mit SPEC-015. In
beiden Fällen bleibt die vorhandene Datei erhalten.

| Befehl nach `dsp-analyser project` | Wirkung |
|---|---|
| `init <projekt> --name <name>` | Leeres Projekt anlegen |
| `add <projekt> <datei> [--kind <art>] [--name <name>] [<raw-angaben>]` | Aufnahme, Profil oder Ressource eintragen und die neue `id` ausgeben |
| `set <projekt> [<id>] [--name <name>] [--notes <text>] [--path <datei>]` | Name, Notiz oder Pfad ändern, ohne `id` Name und Notiz des Projekts |
| `remove <projekt> <id>` | Eintrag entfernen, die verwiesene Datei bleibt erhalten |
| `show <projekt>` | Einträge als JSON ausgeben |
| `check <projekt> [--source <id>=<datei>]…` | Zustand jedes Verweises als JSON ausgeben |
| `run <projekt> --run <id>` | Übernommenen Lauf mit Aufnahme, Profil und Seeds des Eintrags wiederholen |
| `run <projekt> --recording <id> --profile <id>` | Neuen Lauf starten |

**Regeln der Befehle.** `--kind` nennt `recording`, `profile` oder eine Ressourcenart. Ohne Angabe gilt YAML als
Profil, ein JSON-Dokument nach SPEC-004 als Ressource seiner Dokumentart und jede andere Datei als Aufnahme. Eine
Hypothese ist keine Projektressource und wird mit SPEC-012 abgelehnt. Die RAW-Angaben sind `--sample-type <typ>`,
`--byte-order little`, `--rate-hz <rate>` und `--channel-count <zahl>` mit den Werten aus `raw_format`. `add` verlangt
alle vier für eine Aufnahme ohne erkennbaren Container. Fehlt eine davon oder ist ihr Wert unzulässig, endet der
Befehl mit SPEC-011. `set --path` nimmt nur eine Datei im Projektordner an, deren Inhalt zum Eintrag passt. Bei einem
Lauf meinen `--source` und `--path` die Ergebnisdatei. Notizen tragen Projekt und Aufnahmen, umbenennen lassen sich
Projekt und Profile. `remove` lehnt einen Eintrag ab, auf den ein anderer verweist.

`check` gibt eine JSON-Liste mit einem Objekt je Verweis aus. Es trägt `id`, `name`, `path`, `state` und `message`.
`state` nennt den Zustand nach LH-FA-158.a, `message` den Text für den Nutzer, etwa „messung.wav · Pfad fehlt“. Die
Reihenfolge ist `recordings`, `resources`, `runs`.

`run` nimmt `--source` wie `check` entgegen, je Eintrag höchstens einmal. `--output <datei>` schreibt den JSON-Export,
ohne Angabe geht er auf stdout. `--adopt` verlangt `--output` und übernimmt den erfolgreichen Lauf. Eine vorhandene
Ausgabedatei wird nicht überschrieben. Die CLI prüft das vor dem Start und legt die Datei auch beim Schreiben nur neu
an. Die Übernahme folgt erst, wenn der Export vollständig geschrieben ist. Vor der Übernahme liest die CLI das Projekt
erneut. Sind Aufnahme und Profil des Laufs unverändert, ergänzt sie ihn in der aktuellen Fassung. Andernfalls endet
sie mit SPEC-111, die Ergebnisdatei bleibt erhalten.

| Anlass | Code | Exitcode |
|---|---|---:|
| Prüfung vollständig ausgeführt, auch mit Abweichungen | keiner | 0 |
| Ziel von `init` oder `--output` besteht bereits | SPEC-015 | 1 |
| Projektdatei fehlt, ist nicht lesbar oder verletzt Aufbau, Kennungen oder Pfadregeln | SPEC-012 | 1 |
| Datei für `add` oder `set --path` fehlt, ist nicht lesbar, nicht eintragbar oder passt nicht zum Eintrag | SPEC-012 | 1 |
| Projektdatei seit dem Lesen geändert | SPEC-111 | 1 |
| Aufnahme widerspricht ihrem `raw_format` beim Eintragen oder Start | SPEC-012 | 1 |
| Unbekannte `id`, fehlende oder unzulässige Angabe oder `remove` bei bestehendem Verweis | SPEC-011 | 2 |
| Start mit `missing`, `path_missing` oder `unreadable` | SPEC-011 | 2 |
| Start mit `changed`, Abweichung während des Laufs oder unbekannte Projektversion | SPEC-016 | 2 |

Ein gesperrter Start nennt jeden betroffenen Eintrag mit seinem Zustand. Alle übrigen Ausgänge folgen SPEC-052.

**Bedienung im Browser.** „Projekt öffnen“ liest die gewählte Datei im Tab. Verweise mit Pfad sind zunächst
`unchecked` und zeigen „Noch nicht geprüft“. „Projektordner auswählen“ übergibt der Seite die Dateien des Ordners mit
ihren relativen Pfaden. Die Seite liest daraus nur eingetragene Dateien. „Datei auswählen“ am Eintrag ordnet diesem
genau eine Datei zu. Mehrere gemeinsam gewählte Dateien ordnet die Seite über Größe und SHA-256-Wert zu, nicht
zuordenbare nennt sie mit Namen. Den SHA-256-Wert berechnet sie blockweise, sodass die Dateigrenze aus SPEC-026 ohne
Laden der ganzen Datei in den Speicher erreichbar ist. Die Regeln für Aufbau, Kennungen, Pfade und Zustände sind
dieselben wie in der CLI, ausgenommen Links, nicht reguläre Dateien und der Zustand `unchecked`.

„Neues Projekt“ legt ein leeres Projekt mit Namen an. „Aufnahme hinzufügen“ trägt gewählte Dateien ein, bei RAW mit
den Formatangaben. „Profil hinzufügen“ übernimmt die geprüften Werte aus „Einrichten“ samt ihren Ressourcen.
„Umbenennen“, „Notiz“ und „Entfernen“ wirken auf dieselben Einträge und mit denselben Sperren wie `set` und `remove`.
Jede Änderung gilt bis zum Speichern nur im Tab.

„Projekt speichern“ lädt die neue Fassung herunter, die geöffnete Datei bleibt unverändert. Die Seite weist darauf hin,
dass die Datei in den Projektordner gehört, weil die Pfade von dort aus gelten. Eingetragene Pfade bleiben erhalten.
Eine aus dem Projektordner gewählte neue Aufnahme erhält ihren relativen Pfad. Eine einzeln gewählte Datei und der
heruntergeladene JSON-Export erhalten `path` JSON-null. `project set --path` trägt den Pfad später nach.

„Ins Projekt übernehmen“ steht nach erfolgreichem Lauf bereit. Die Seite lädt den JSON-Export derselben Revision
herunter, bildet daraus Größe und SHA-256-Wert und übernimmt Programmversion, Modulversionen und Seeds aus dem
Auftragsstatus nach SPEC-067. Eine vorhandene Aufnahme erkennt sie an `bytes`, `sha256` und `raw_format`. Fehlt die
Aufnahme oder das Profil des Laufs im Projekt, trägt sie den fehlenden Eintrag mit ein. „Lauf wiederholen“ füllt das
Formular in „Einrichten“ mit Aufnahme, Profil und Seeds des Eintrags. Ein Projektprofil füllt es ohne Seeds. Beides
durchläuft die reguläre Planung. Die Ressourcen des Profils sendet die Seite mit dem Auftrag. Steht ein für diesen
Start benötigter Verweis nicht auf `unchanged`, bleibt der Start gesperrt. Vor dem Versand prüft die Seite die
benötigten Verweise erneut. Die Dateien werden so gesendet, wie sie geprüft wurden. Ändert sich eine dazwischen,
bricht die Seite den Versand ab.

Das Projekt bleibt im Tab. Der Dienst erhält davon nur Aufnahme, Auftragsprofil und dessen Ressourcen nach SPEC-067
und führt weiterhin höchstens einen Auftrag und dessen Ergebnis. Projektstand, Kennzeichen für ungespeicherte
Änderungen und die Zuordnung des Auftrags zu Aufnahme und Profil liegen im sitzungsgebundenen Speicher des Tabs. Nach
dem Neuladen sind sie wieder vorhanden, und der Lauf bleibt übernehmbar. Der Dateizugriff endet mit dem Neuladen, die
Verweise sind dann erneut `unchecked` oder `path_missing`. Reicht dieser Speicher nicht aus, weist die Seite vor dem
Neuladen darauf hin. Vor dem Schließen mit ungespeicherten Änderungen warnt sie.

**Gegenprobe nach LH-QA-77.** Der Prüfer speichert ein Projekt über die CLI, öffnet und speichert es im Browser und
liest es erneut über die CLI. Außer `revision` stimmen alle Felder überein, auch der Seed `9007199254740993`. Steht
derselbe Wert als Zahl in `config`, lehnen beide das Öffnen ab. `48000.0` als `rate_hz` nehmen beide an. Zwei
CLI-Prozesse lesen dieselbe Fassung und speichern nacheinander. Der zweite endet mit SPEC-111, die Datei trägt die
Änderung des ersten. Speichern beide gleichzeitig, gelingt genau ein Vorgang. Ein Abbruch vor dem Umbenennen
hinterlässt die alte Fassung. Projektdateien mit einem Pfad über `..`, einem absoluten Pfad, doppelter Kennung,
mehrfachem Schlüssel, unvollständigem `raw_format` oder `raw_format` in `config` werden vor dem ersten Zugriff auf
eine verwiesene Datei abgelehnt. Ein Lauf mit Zufallsanteil liefert bei `project run --run` in gleicher Umgebung
dieselben fachlichen Werte wie die eingetragene Ergebnisdatei. CLI und Browser liefern nach der Auswahl des
Projektordners für dieselben Prüffälle dieselben Zustände. Fälle mit Links, Ordnern und anderen nicht regulären
Dateien am eingetragenen Pfad prüft nur die CLI. Eine WAV-Datei mit einem Block nach den Audiodaten bleibt über den
ganzen Lauf unverändert.

## 3. Defaults und Konstanten

| ID       | Name             | Wert                                                           | Begründung                                            |
| -------- | ---------------- | -------------------------------------------------------------- | ----------------------------------------------------- |
| SPEC-005 | PCM-Standard     | 48 kHz, 1024 Frames                                            | LH-FA-27, explizite Quellmetadaten bleiben maßgeblich |
| SPEC-006 | Stimmung         | A4 = 440 Hz                                                    | LH-FA-05 und LH-FA-69                                 |
| SPEC-007 | Optimierung      | 32 Schritte, 3 Fehlschläge in Folge, 0,1 % Mindestverbesserung | LH-FA-38                                              |
| SPEC-008 | Gewichte R, C, P | 0,01 / 0,001 / 0,01                                            | LH-FA-47                                              |
| SPEC-009 | Hypothesensuche  | 64 Strukturen, 256 Auswertungen, 3 Effektstufen                | LH-QA-27 je Auftrag                                   |
| SPEC-010 | Netzwerk         | deaktiviert                                                    | LH-RB-03 und LH-QA-13                                 |
| SPEC-070 | Ergebnisablage der Websitzung | 64 MiB für laufenden und letzten Stand zusammen, gezählt nach SPEC-067 | LH-FA-156, Ressourcenschutz nach LH-QA-13             |
| SPEC-071 | Statusintervall im Browser | höchstens 1 s bei laufendem Fortschritt              | LH-FA-156, Takt der Zwischenergebnisse aus LH-QA-01   |
| SPEC-072 | Exitcodes        | 0 bis 4 nach der Tabelle in SPEC-052                           | LH-FA-08                                              |
| SPEC-073 | Mindestüberdeckung | größerer Wert aus 2 und halber kürzerer Länge, aufgerundet   | LH-FA-92                                              |
| SPEC-074 | Newton-Verfahren der Kleinprobe | 32 Schritte, Restbetrag 10⁻¹², 8 Halbierungen   | LH-FA-80 bis LH-FA-82                                 |
| SPEC-075 | Amplitudengrenze im Filter | 16 in normierten Einheiten                           | LH-FA-64 und LH-QA-37                                 |
| SPEC-076 | Reparaturkontext | bis 100 ms, mindestens 20 ms Zeitspanne je Seite, 80 % Anpassung | LH-FA-144                                           |
| SPEC-077 | Dropoutsuche     | Pegel bis 10⁻⁶ FS, Dauer 1 bis 20 ms                           | LH-FA-144                                             |
| SPEC-078 | Startcode und Sitzungstoken | je mindestens 128 Bit Entropie                      | LH-FA-156 und LH-QA-13                                |
| SPEC-079 | Kennlinientabelle | 4097 Punkte über −1 bis +1                                    | LH-FA-77, E höchstens 0,001 nach LH-QA-35             |
| SPEC-080 | Impulsantwort    | höchstens 10 s je Kanal                                        | LH-FA-93, Testlänge aus LH-QA-56                      |
| SPEC-081 | Zeitfaktor       | 0,5 bis 2 einschließlich                                       | LH-FA-117                                             |
| SPEC-082 | Resamplingkern   | Cutoff 0,9 der kleineren Nyquistfrequenz, Kaiser β = 7, halbe Länge 24 | LH-FA-95                                      |
| SPEC-083 | Einsatzpaarung   | höchstens 50 ms Abstand                                        | LH-FA-139                                             |
| SPEC-084 | Energietoleranz der Grenzwerte | 10⁻¹² relativ                                    | LH-FA-140, Rundung in doppelter Genauigkeit           |
| SPEC-085 | Harmonischer Teilton | höchstens 25 Cent Abweichung, Ordnung bis 32               | LH-FA-97, Klassentrennung                             |
| SPEC-106 | Grundtonauswahl  | Fangbereich 30 Cent und f / 4, Obertonfaktor 3, Nachbarfaktor 3, Fehlanteil bis Ordnung 12, Kosten 0,01, Score höchstens 0,12 oder 0,09 bei bis zu sechs Tönen, Nachbarfenster im Abstand von 50 ms innerhalb von 35 Cent | LH-FA-05 und LH-QA-02                              |
| SPEC-107 | Filterauswahl    | Restfehler höchstens 3 · 10⁻³, Zulassung bis zum Doppelten des kleinsten Fehlers, mindestens 10⁻⁸, sechs verfeinerte Einträge, höchstens 248 Auswertungen vor der Gegenprobe | LH-FA-87 und LH-QA-51 |
| SPEC-108 | Pulspfad         | λ = 5, Teilungen 2, 3 und 5, Teilungsabzug ½, Startschwelle 0,25, Fangbereich 20 ms, örtlicher Bezug ± 1,5 s mit 5 % Untergrenze, höchstens 25 % Maxima außerhalb des Rasters, Mehrdeutigkeit bis 20 %, Pause ab drei Beats oder vier von fünf ohne Einsatz | LH-FA-123 und LH-QA-66              |
| SPEC-109 | Nachhallstatus | Leistungssprung 20 dB oder 10 dB vor ebenem Rest, Rauschboden ab 66 %, Lücke bis zehn Abschnitte, Abstand 10 dB, RT60 ab 0,1 s, EDT ab B · T = 50 und M · B · T = 400 | LH-FA-112 und LH-QA-62 |
| SPEC-121 | Pegelfenster | Fenster und Hop je 1024 Frames, jeweils 1 bis 192 000 Frames, Fenster höchstens das 64-Fache des Hops | LH-FA-04, Blocklänge aus SPEC-005, längstes Fenster 1 s bei 192 kHz, begrenzter Aufwand je Frame |
| SPEC-124 | Frist der Übertragung | 30 s ohne eintreffende Bytes des Formulars | LH-FA-156, Ressourcenschutz nach LH-QA-13 |
| SPEC-125 | Auftragsformular ohne Dateien | höchstens 64 KiB | LH-FA-156, Ressourcenschutz nach LH-QA-13 |

## 4. Fehler-Codes und Logging-Felder

| ID       | Code               | Bedingung                                              | Aktion                                        |
| -------- | ------------------ | ------------------------------------------------------ | --------------------------------------------- |
| SPEC-011 | INVALID_CONFIG     | Unbekannter Schlüssel, ungültiger Graph oder Parameter, fehlende Pflichtreferenz, vor dem Start erkannte Grenzüberschreitung außer bei der Ergebnisablage nach SPEC-067 | Start ablehnen |
| SPEC-012 | INVALID_INPUT      | Ungültiges Format, unlesbare oder beschädigte Quelle, leere Referenz, unzulässige Maske oder nicht endliches PCM | Eingabe zurückweisen, nach einem Lesefehler im Lauf den Auftrag beenden |
| SPEC-013 | STREAM_GAP         | Fehlende Frames mit bekanntem Zeitbezug                | Lücke melden und Verlauf trennen              |
| SPEC-014 | LIMIT_REACHED      | Im Lauf erreichte Zeit-, Speicher-, Längen-, Such- oder Stimmengrenze | Grund und besten gültigen Stand melden        |
| SPEC-015 | OUTPUT_FAILED      | Ausgabeziel ausgefallen                                | Erfolgsmeldung unterdrücken und Fehler melden |
| SPEC-016 | INCOMPATIBLE_MODEL | Unbekannte Version oder falsche Prüfsumme              | Import vor Aktivierung ablehnen               |
| SPEC-086 | INVALID_STATE      | Aufruf im unzulässigen Laufzustand, etwa PCM nach Laufende | Aufruf ohne Verbrauch zurückweisen        |
| SPEC-087 | EXPORT_PRECISION   | Exportraster verletzt die geforderte Zeitgenauigkeit   | Export vor Freigabe stoppen und Ereignis nennen |
| SPEC-088 | NO_PROGRESS        | Modul verbraucht nichts und nennt keinen Bedarf oder verbraucht denselben Rest zweimal nicht | Verarbeitung mit Modulkennung beenden |
| SPEC-122 | MODULE_FAILED      | Modul scheitert beim Start oder im Lauf, und die Ursache hat keinen eigenen Code aus dieser Tabelle | Start ablehnen oder Lauf mit Modulkennung beenden |
| SPEC-105 | TIMEBASE_LOST      | Verlust mit unbekannter Dauer, Position nicht ableitbar | Auftrag beenden und letzte gesicherte Position nennen |
| SPEC-111 | PROJECT_CONFLICT | Projektdatei seit dem Öffnen durch einen anderen Vorgang geändert | Speichern abbrechen und vorhandene Datei erhalten |
| SPEC-117 | LISTEN_FAILED | Lokaler Zugang startet ohne lokale Pflichtressourcen oder Auftragsbereich nicht, lässt sich nicht binden, ist im Betrieb gestört, bricht ab oder kann temporäre Dateien nicht entfernen | Ursache nennen, bei Bindefehler und Abbruch die Sitzung beenden |

### SPEC-017 — Diagnose

Diagnosen enthalten Fehlercode, Analysekennung soweit vergeben, betroffene Modulkennung und gegebenenfalls
Frameposition und Parametername. Die CLI schreibt Diagnosen auf stderr. Standardlogs enthalten weder Audio
noch Zugangsdaten. Technische Fehler führen zu einem Exitcode ungleich null. Fachliche Unsicherheit bleibt
ein gültiges Ergebnis.

## 5. Metriken und Tracing-Felder

Zeiten stehen in Sekunden, Speicher in Bytes und Positionen in Frames der Abschnittsrate. Jeder Span trägt
zusätzlich `analysis_id`. Nutzdaten, Dateinamen und Zugangsdaten kommen in keinem Attribut vor.

| ID | Span | Pflicht-Attribute | Quelle |
|---|---|---|---|
| SPEC-018 | `dsp.stream.section` | `section_id`, `rate_hz`, `observed_s`, `compute_s`, `first_output_s`, `gap_count`, `gap_frames` | LH-QA-12 |
| SPEC-019 | `dsp.job.resources` | `rss_sum_bytes`, `cpu_s`, `buffer_fill_frames`, `temp_bytes`, `stop_reason` | LH-QA-07, LH-QA-18, LH-QA-27 |
| SPEC-020 | `dsp.search.step` | `profile_id`, `candidate_id`, `revision`, `step`, `error_e`, `cost_j`, `decision` | LH-FA-46 |
| SPEC-021 | `dsp.device.event` | `module_id`, `timestamp_s`, `frame`, `overrun_frames`, `underrun_frames`, `event_class` | LH-FA-154 |

Bei reiner Fehleroptimierung ist `cost_j` leer. `decision` nennt `accepted`, `rejected` oder `invalid`.

## 6. Externe Verträge

Die Tabelle nennt Formate, Normen und Systemschnittstellen außerhalb dieses Produkts. Die Einbindung steht am
genannten Ort. Konkrete Bibliotheksversionen hält der reproduzierbare Build nach LH-RB-02 fest.

| ID | System | Version | Vertrag-Datei |
|---|---|---|---|
| SPEC-089 | RIFF/WAVE | PCM-Formatcode 1, IEEE Float 3 und Extensible | LH-FA-26.a, LH-FA-31.a, Bytefolge in SPEC-050 |
| SPEC-090 | FLAC | RFC 9639 | LH-FA-26.a, LH-FA-31.a |
| SPEC-091 | MP3 | MPEG-1/2 Layer III nach ISO/IEC 11172-3 und 13818-3 | LH-FA-26.a, Verzögerung und Auffüllung in SPEC-060 |
| SPEC-092 | MIDI und Standard MIDI File | MIDI 1.0, SMF Typ 1 | LH-FA-13.a, LH-FA-69.a, SPEC-046 |
| SPEC-093 | ALSA | PCM- und Sequencer-Schnittstelle von alsa-lib 1.2 | LH-FA-10.a, SPEC-023 |
| SPEC-094 | Lautheitsnormen | ITU-R BS.1770-5 und EBU R128 (2023) | LH-FA-137.a |
| SPEC-095 | HTTP und Server-Sent Events | HTTP/1.1 nach RFC 9112, SSE nach WHATWG HTML | SPEC-067 |
| SPEC-096 | WebSocket und TLS, optional | RFC 6455, TLS ab 1.2 | LH-FA-28.a, SPEC-023 |
| SPEC-097 | Text- und Datenformate | JSON nach RFC 8259, CSV nach RFC 4180, YAML 1.2, UTF-8 | LH-FA-09.a, SPEC-027 |
| SPEC-098 | Weitere Audioformate, Soll | AIFF, Vorbis I in Ogg, Opus nach RFC 7845, AAC-LC in ADTS oder M4A | LH-FA-26.a |
| SPEC-100 | MusicXML, Soll | 4.0 | LH-FA-13.a |

## 7. Festlegungen der Harness-Werkzeuge

| ID | Werkzeug | Festlegung |
|---|---|---|
| SPEC-043 | `make docs-check` | Wertet Dokumentwurzeln und Ausschlüsse vor den Prüfformen aus. Lokale Links löst es relativ zur Quelldatei auf. In den Spec-Dateien meldet es Links auf nachrangige Dokumente sowie Entscheidungs-, Slice-, Wellen- und Adaptionskennungen im Fließtext. Strukturkennungen der Architektur im Text dieser Datei prüft der Reviewer. Zeilen dürfen 120 Zeichen lang sein, Tabellenzeilen sind ausgenommen. |
| SPEC-099 | `make environment-check` | Prüft vor den weiteren Gates die sechs Inventarfelder Werkzeug, Prüfform, Pflichtgrad, Soll, Kontext und Grund. `Anwesenheit` prüft die Verfügbarkeit, `Mindestversion` die Untergrenze, `exakt` die Gleichheit und `Faehigkeit` die benannte Probe. Das Soll stammt aus dem Manifest oder einer abgeleiteten Pin-Stelle. Eine verletzte Pflichtprüfung endet mit Exitcode 1, eine optionale Abweichung erzeugt eine Warnung. Ein leeres, unlesbares oder fehlerhaftes Inventar endet mit Exitcode 2. |
| SPEC-101 | `make baseline-verify` | Prüft ohne Netz genau ein Verzeichnis unter `.harness/baseline/`. Geänderte, gelöschte und zusätzlich eingelegte Dateien gegenüber `SHA256SUMS` sind Fehler. Symlinks zählen als Dateien. Prüfumfang ist die Übereinstimmung mit der `SHA256SUMS` desselben Verzeichnisses. |
| SPEC-102 | `.githooks/commit-msg` | Verlangt mindestens eine Entscheidungs-, Lastenheft-, Adaptions- oder Slice-Kennung außerhalb von Kommentarzeilen. Betreffzeilen mit „Merge “ oder „Revert “ sind ausgenommen. Eine fehlende Kennung endet mit Exitcode 1, eine unlesbare Datei mit Exitcode 2. Geprüft wird die Anwesenheit, nicht die Gültigkeit der Kennung. Der Hook wirkt nach `make hooks-install`. |
| SPEC-103 | `pretooluse-command-guard` | Sperrt die Befehle der eingebauten Sperrliste und der Wortlisten unter `tools/harness/blocked`, darunter `go` und `gofmt`, an der Befehlsposition jedes Kommandosegments, auch hinter Zuweisungen und Präfixen wie `sudo` ohne eigene Optionen sowie in Shell-Strings bis Tiefe drei. Nicht lesbare Eingaben werden gesperrt. Zweck ist der Schutz vor versehentlichen Aufrufen. Präfixe mit Optionen wie `sudo -u x`, Schlüsselwörter wie `then`, andere Interpreter und die Isolierung von Prozessen liegen außerhalb des Prüfumfangs. |
| SPEC-104 | `stop-require-gates` | Sperrt das Turn-Ende, wenn sich der Commit seit dem letzten grünen `make gates` geändert hat und der Inhaltshash vom Nachweis abweicht. Im strengen Modus genügt der abweichende Inhalt. Ein sauberer Klon ohne Nachweis ist frei. Ein unerwarteter Fehler sperrt. Der zweite Stop derselben Folge ist frei. |
| SPEC-112 | `make pin-check` | Liest je Zeile der Pin-Liste den Pin mit einem Ausdruck, der genau eine Zeile der genannten Datei trifft. Vergleicht ihn als ganze Zeichenkette mit einem Wert-Soll im Umgebungsinventar und mit der Version, die das installierte Werkzeug meldet. Go wird dafür mit `GOTOOLCHAIN=local` abgefragt. Jede Abweichung, eine unlesbare Version, ein nicht lesbarer Pin, ein abgeleitetes Soll ohne Pin-Zeile und eine Pin-Zeile ohne Inventareintrag enden mit Exitcode 1. Ein fehlendes Werkzeug ist nur beim Pflichtgrad `optional` kein Befund. Unlesbare, leere oder fehlerhafte Eingaben und ein doppeltes Werkzeug enden mit Exitcode 2. Jeder Lauf mit gültigen Eingaben gibt je Werkzeug des Inventars Soll und Ist aus. Ein fehlendes Werkzeug und eine unlesbare Version sind darin unterschieden. |
| SPEC-113 | `make build` und `make test` | Übersetzen alle Go-Pakete des Moduls und führen alle Go-Tests aus, beide mit `GOTOOLCHAIN=local` und erst nach erfolgreichem `make environment-check` und `make pin-check`. Ein Test vergleicht die Go-Version, mit der er gebaut ist, mit der `go`-Direktive in `go.mod`. Ein weiterer Test lässt für jede Go-Datei außerhalb der Ablagen der Werkzeuge nur Importe in den Formen zu, die `make arch-check` erkennt. Importe innerhalb des Projekts zeigen auf Pakete unter `src/`, dort sind symbolische Links ein Fehler. Eine Typprüfung meldet im Kern Rechnungen in Float32 außerhalb der Umwandlung, Float32 in Diensten und in Feldern und Paketvariablen des übrigen Kerns außer im Audioblock, in Feldern und Paketvariablen gespeicherte Blöcke außerhalb von Auftragssteuerung, Zeitaufbereitung, dem Paket des Audioblocks und Feldern von Porttypen, Prozessstarts, Assembler und native Dateien, ungeprüfte Go-Dateien und Abfragen der Kernzahl. Zufallspakete der Standardbibliothek außer `crypto/rand` sind in jeder Go-Datei ein Befund. Ein Übersetzungsfehler, ein fehlgeschlagener Test und eine in `go.mod` verlangte neuere Go-Version enden mit einem Fehler. Eine andere Go-Version wird nicht nachgeladen. |
| SPEC-114 | `make arch-check` | Hält jeden Import innerhalb des Projekts gegen die zulässigen Abhängigkeiten aus Architektur §2, auch in Testdateien. Ausgenommen sind die Ablagen der Werkzeuge. Ein nicht zugelassener Import und eine Go-Datei ohne Schicht sind Befunde. Der Lauf startet erst nach erfolgreichem `make environment-check` und `make pin-check` und braucht kein Netz. `make acheck-fetch` holt das Prüfprogramm ohne Docker und legt es nur ab, wenn Index, Manifest und Schicht zum festgelegten Digest passen. |
| SPEC-115 | `make lint` | Prüft alle Go-Pakete des Moduls einschließlich Testdateien gegen das zentrale Lint-Profil. Der Linter startet erst nach erfolgreichem `make environment-check` und `make pin-check`, wenn die Prüfsumme seines Quellmoduls der festgelegten entspricht, das Profil zum Schema passt und kein Kommentar in einer Go-Datei außerhalb der Ablagen der Werkzeuge Befunde unterdrückt oder die Datei als erzeugt kennzeichnet. Jede Abweichung und jeder Befund enden mit einem Fehler. Ausnahmen stehen nur im Profil und tragen einen Grund. Der Lauf braucht kein Netz. |
| SPEC-116 | `make core-check` | Baut das Startprogramm von Core ohne CGO für Linux amd64 und arm64 und führt die Tests aller Pakete des Projekts, die es erreicht, ohne CGO auf der Plattform des Hosts aus. Jedes gebaute Programm muss die Go-Version aus `go.mod` und die Grundstufe seiner Architektur selbst nennen. Der Lauf startet erst nach erfolgreichem `make environment-check` und `make pin-check`. Ein Übersetzungsfehler und ein fehlgeschlagener Test enden mit einem Fehler. Den Umfang von Core prüft `make test` für beide Architekturen mit und ohne CGO: Adapter und fremde Module außerhalb der Erlaubnisliste, native Dateien außerhalb der Standardbibliothek, Prozessstarts und Plugins sind Befunde. Prozessstarts über rohe Systemaufrufe und Assembler erkennt diese Prüfung nicht. |
| SPEC-118 | `make full-check` | Baut das Startprogramm von Full für Linux amd64 und arm64 und führt die Tests aller Pakete des Projekts, die es erreicht, auf der Plattform des Hosts aus. Für die gebauten Programme gilt dieselbe Prüfung der Bauangaben wie in SPEC-116. In einem git-Repo mit mindestens einem Commit nennt jedes Programm außerdem den Commit, aus dem es gebaut ist, sonst endet der Lauf mit einem Fehler. Ohne Repo oder Commit entfällt diese Prüfung. Der Lauf startet erst nach erfolgreichem `make environment-check` und `make pin-check`. Ein Übersetzungsfehler und ein fehlgeschlagener Test enden mit einem Fehler. |
| SPEC-119 | `make web-check` und `make web-bundle-check` | Prüfen die Quellen der Web-Oberfläche auf ausgeschlossene Namen, Typfehler und Warnungen und führen ihre Komponententests aus. Der zweite Aufruf baut die Oberfläche neu und meldet jede Abweichung vom eingecheckten Bündel. Beide starten erst nach erfolgreichem `make environment-check` und `make pin-check`, laden nichts aus dem Netz und enden mit einem Fehler, wenn installierte Pakete und Lockfile nicht zusammenpassen. |
| SPEC-120 | `make browser-check` | Startet das gebaute Full-Programm an einem Pseudoterminal und bedient seine Seite in Chromium und Firefox bei 1280 und 360 CSS-Pixeln über die Tastatur. Programm und Browser laufen in einem Netzraum, der nur Loopback enthält. Jeder Fall muss in jeder Kombination aus Browser und Breite genau einmal laufen und bestehen. Ein übersprungener Fall, eine unerwartete Meldung der Seite, eine andere Browserversion und ein erreichbares externes Netz sind Fehler. Der Lauf startet erst nach erfolgreichem `make environment-check`, `make pin-check` und `make full-check` und lädt nichts nach. `make browser-fetch` holt beide Browser und entpackt nur Archive mit der festgelegten Prüfsumme. |
| SPEC-123 | `make race-check` | Führt die Tests der Pakete mit gleichzeitigen Zugriffen unter dem Race Detector von Go aus, auf der Plattform des Hosts und mit CGO. Der Lauf startet erst nach erfolgreichem `make environment-check` und `make pin-check`. Ein Datenrennen und ein fehlgeschlagener Test enden mit einem Fehler. Jedes Paket, dessen Code `sync` oder `sync/atomic` importiert, ist als geprüft eingetragen. Jede Abweichung, ein Paket ohne Tests und eine Datei mit solchem Import, die der Lauf wegen einer Baubedingung nicht erfasst, sind Befunde. Rennen, die kein Test auslöst, erkennt diese Prüfung nicht. |

## 8. Historie

| Datum      | Änderung                                                                                        |
| ---------- | ----------------------------------------------------------------------------------------------- |
| 2026-12-26 | Verfeinerungen für alle 155 Funktionen, gemeinsame Datenverträge und Zuordnung der Prüfprofile. |
| 2026-12-27 | LH-FA-156.a, SPEC-067 und SPEC-068 für lokale Bedienung, Ansichten und CLI-Vergleich. |
| 2026-12-27 | SPEC-069 ordnet den Fachaufgaben Bedienwege und Gegenproben zu. |
| 2026-12-27 | LH-FA-157.a, Schema in SPEC-003, Konstanten SPEC-070 bis SPEC-085, Codes SPEC-086 bis SPEC-088, externe Verträge, Werkzeuge und präzisierte Rechenregeln. |
| 2026-12-28 | Auswahlregeln für Grundtöne, Filterordnung und Tempo, Status `extrapolated`, Statusregel für RT60 und EDT, Fehlerzuordnung bei Planungsgrenzen, SPEC-105 bis SPEC-109 und Abläufe zu LH-FA-157. |
| 2026-12-29 | LH-FA-158.a, SPEC-110 und SPEC-111 für die lokale Projektdatei, `raw_format` im Auftrag nach SPEC-067 und Prüfsumme am Port „Audio lesen“ in SPEC-044. |
| 2026-12-30 | Builds in geprüfter Umgebung nach LH-RB-02 in SPEC-023 und SPEC-034, Grenzen des Messlaufs nach LH-QA-11 in SPEC-029, Prüfung der Sollwerte in SPEC-112. |
| 2026-12-31 | Übersetzen und Testen des Go-Moduls in SPEC-113, Prüfung der Importe in SPEC-114, Lint-Profil in SPEC-115. Befehlswahl der CLI in SPEC-022, Bau und Umfang von Core in SPEC-116. Zugang und Exitcodes des Web-Starts in SPEC-067 und SPEC-117, Bau von Full in SPEC-118, Prüfung der Web-Oberfläche in SPEC-119 und im Browser in SPEC-120. |
| 2026-12-31 | Prüfprofil der Umgebung nach LH-QA-78 in SPEC-034 und SPEC-042. Zahlenformat im Kern in SPEC-113, Bauangaben der Programme in SPEC-116 und SPEC-118, Laufzeit in Bruchteilen und getrennte Puffer in SPEC-002. |
| 2026-12-31 | Vorgaben und Grenzen der Pegelfenster in SPEC-121, Fenster an Lücke und Abbruch in SPEC-050. |
| 2026-12-31 | Anzeigenamen im Modulprofil in SPEC-001, Felder des Modulabrufs in SPEC-067. |
| 2027-01-01 | Zählweise der Ergebnisablage und Feld `limits` im Modulabruf in SPEC-067, Ablehnung bei voller Ablage und nach dem Abschluss in SPEC-044. |
| 2027-01-01 | Start langer Aufnahmen mit Hinweis statt Ablehnung in SPEC-067, SPEC-052 und SPEC-011, Feld `result_fit_frames` im Auftragsstatus in SPEC-067, Platz der Ergebnisablage bei der Planung in SPEC-044. |
| 2027-01-01 | Ende eines Laufs durch Grenze, Modulfehler oder Zielausfall in SPEC-052, wiederholter Stillstand in SPEC-033, Port „Ergebnisstand anlegen“ in SPEC-044, Code SPEC-122 für ein gescheitertes Modul. |
| 2027-01-01 | SPEC-123 für die Prüfung auf Datenrennen. |
| 2027-01-01 | Ablauf und Ende des Lesebetriebs in SPEC-044, Lesefehler und Längengrenze im Lauf in SPEC-052 und SPEC-012, Umfang von SPEC-123. |
| 2027-01-01 | Regeln zum WAV-Container in LH-FA-26.a. |
| 2027-01-01 | Ort, Besitzmarke und Aufräumen des Auftragsbereichs in SPEC-024 und SPEC-117, Frist der Übertragung in SPEC-067 und SPEC-124, Feld `input_file_bytes` im Modulabruf. |
| 2027-01-01 | Auftragsformular, Auftragsstand und Ablehnung eines Starts in SPEC-067, Formulargrenze in SPEC-125, Ersetzen eines beendeten Laufs in SPEC-044. |
| 2027-01-01 | Felder des Auftragsstatus, Form des Ergebnisabrufs und Zeitpunkt des gemeldeten Endes in SPEC-067. |
| 2027-01-01 | Abbruch laufender Abrufe beim Ersetzen und Zählweise des Fortschritts in SPEC-067, Commit im Full-Programm in SPEC-118. |
| 2027-01-02 | Start ohne Startcode und Auskunft über den Zugang in SPEC-067, Öffnen ohne Formular in SPEC-068. |
