# Lastenheft — Modularer DSP-Analyser

**Version:** 0.6.0<br>
**Status:** Draft  
**Autor:** Dietmar Burkard (Auftraggeber, Entwurf mit ChatGPT)  
**Datum:** 2026-12-31

---

## 1. Zweck und Geltungsbereich

Das System analysiert digitale Audiosignale hinsichtlich gleichzeitig erklingender musikalischer Töne, akustischer
Eigenschaften und angewandter Audioeffekte. Es richtet sich an Entwickler von Audioanwendungen und Anwender, die
Audiosignale automatisiert untersuchen möchten.

Das System stellt eine wiederverwendbare Bibliothek und eine Kommandozeilenschnittstelle bereit. Es verarbeitet Dateien
und fortlaufend bereitgestellte Audiodaten. Der Gesamtumfang umfasst Grundanalysen, polyphone Tonerkennung, Akkorde,
Transkription, Quellentrennung und die Erkennung der unten spezifizierten Audioeffekte sowie modulare Synthese,
parametrische Rekonstruktion, iterative Residualanalyse und selektive Veränderung von Signalen und Effekten sowie
hypothesenbasierte inverse Rekonstruktion mit konfigurierbaren Signalannahmen und konkurrierenden Effektketten. Dazu
gehören virtuell-analoge, digitale und hybride modulare Synthesizer, MIDI-gesteuerte Klangerzeugung sowie die Analyse
und inverse Rekonstruktion von Synthesizer-Patches. Ergänzt werden parametrische lineare und nichtlineare Filtermodelle,
zeitvariable und verschaltete Filter sowie Referenz- und Blindanalyse zur Rekonstruktion plausibler Filterparameter und
-topologien. Analog bezeichnet die digitale Nachbildung analoger Signalverarbeitung, nicht die Lieferung physischer
Schaltungen. Zum Gesamtsystem gehören darüber hinaus wiederverwendbare DSP-Transformationen, vertiefte Klang- und
Dynamikanalyse, Raumakustik und räumliche Signalverarbeitung, Zeit-/Tonhöhenbearbeitung, rhythmische und musikalische
Analyse, zusätzliche Syntheseverfahren, wahrnehmungsorientierte Bewertung, Audiorestaurierung und übergreifende
DSP-Infrastruktur. Das unveränderte Eingangssignal bleibt Referenz; Bearbeitung erzeugt separate Ergebnisse. Die
Muss-Anforderungen gelten für die Gesamtabnahme. Weitere Analyse- und Synthesemodule sollen unabhängig ergänzt werden
können. Muss-Funktionen dürfen keine ausgelassene Soll-/Kann-Funktion voraussetzen; benötigte rechnerische
Teilfähigkeiten werden als interner Mindestumfang der Muss-Funktion bereitgestellt, ohne dadurch die optionale
eigenständige Produktfunktion zu erzwingen (z. B. Mel-Bandberechnung für LH-FA-136 ohne öffentliche MFCC-Analyse nach
LH-FA-99). Ergebnisse müssen zeitlich zuordenbar sein und Unsicherheit ausdrücklich ausweisen.

## 2. Stakeholder

| Stakeholder           | Rolle        | Erwartung                                            |
| --------------------- | ------------ | ---------------------------------------------------- |
| Didi                  | Auftraggeber | Erweiterbarer Audio-Analyser unter Linux             |
| Anwendungsentwickler  | Integrator   | Dokumentierte, wiederverwendbare Schnittstellen      |
| Audioanwender         | Nutzer       | Verständliche und nachvollziehbare Analyseergebnisse |
| Entwickler und Tester | Wartung      | Reproduzierbare Tests und isoliert prüfbare Module   |

## 3. Funktionale Anforderungen

### LH-FA-01 — Audiodateien analysieren

**Beschreibung:** Das System muss Audiodateien gemäß LH-FA-26 verarbeiten können. Für WAV sind mindestens PCM mit 16
und 24 Bit bei 44,1 und 48 kHz verpflichtend. Weitere Abtastraten und Kanalzahlen siehe LH-FA-27.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine unterstützte WAV-Datei, when die Analyse gestartet wird, then werden alle Audiodaten mit
  korrekter Zeitzuordnung verarbeitet.
- **Boundary:** Given eine gültige Datei mit null Samples, when sie analysiert wird, then wird ein leeres Ergebnis
  ausgegeben.
- **Negative:** Given eine beschädigte oder nicht unterstützte Datei, when sie geöffnet wird, then wird ein
  verständlicher Fehler ausgegeben.

**Out-of-Scope:** Nicht dokumentierte Dateiformate.

### LH-FA-02 — Fortlaufende Audiodaten analysieren

**Beschreibung:** Die Bibliothek muss fortlaufend bereitgestellte PCM-Daten mit bekannter Abtastrate und Kanalzahl
verarbeiten und Zwischenergebnisse liefern können.

Fortlaufende Module liefern vorläufige Ergebnisse und bei regulärem Ende einen Abschluss einschließlich letzter
Teilblöcke; dateibasierte Module dürfen eine abgeschlossene Aufnahme voraussetzen. Bei Lücken dürfen keine Ereignisse
über die Lücke hinweg als durchgehend behauptet werden. Abbruch und reguläres Ende sind unterscheidbar. Bei Überlastung
ist Rückstau oder expliziter Abbruch/Lückenmeldung erforderlich; stiller Datenverlust ist unzulässig.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein kontinuierlicher PCM-Strom, when Datenblöcke übergeben werden, then entstehen zeitlich
  geordnete Analyseergebnisse ohne erneutes Einlesen des gesamten Signals.
- **Boundary:** Given ein Block mit weniger Daten als für eine Analyse erforderlich, when er übergeben wird, then werden
  fehlende Daten abgewartet oder ein Ergebnis als unzureichend gekennzeichnet.
- **Negative:** Given widersprüchliche Kanal- oder Formatangaben, when ein Block übergeben wird, then wird er mit Fehler
  zurückgewiesen.

**Out-of-Scope:** Herstellerspezifische Hardwaresteuerung; Mikrofonaufnahme siehe LH-FA-10.

### LH-FA-03 — Analysemodule auswählen und erweitern

**Beschreibung:** Analysemodule müssen einzeln und kombiniert nutzbar sein. Neue Module müssen über eine dokumentierte
Schnittstelle integrierbar sein, ohne bestehende Detektoren zu ändern.

Alle bisherigen LH-FA-01–89 sind Muss, soweit einzelne Teilleistungen ausdrücklich Soll oder Kann sind. LH-FA-90–158
besitzen jeweils eine ausdrücklich angegebene Priorität. Muss bedeutet verpflichtend; Soll bedeutet erwarteter
Lieferumfang mit dokumentierter Zustimmung des Auftraggebers bei Abweichung; Kann ist freiwillig. Eine als Soll/Kann
bewertete zusätzliche Funktion senkt nie ein bestehendes Muss ab. Wird ein Soll-/Kann-Modul geliefert, gelten seine
Akzeptanzkriterien und zugehörigen Qualitätsziele verbindlich. Innerhalb eines Soll-/Kann-Moduls bezeichnet
„Pflichtprofil“ den Mindestumfang bei Lieferung, nicht die Pflicht zur Lieferung des gesamten Moduls. Ein Modul muss
seine unterstützten Betriebsarten, Kanalzahlen und Eingabebereiche vor Analysestart ausweisen. Dies gilt ebenso für
Synthesemodule; explizit deklarierte Abhängigkeiten eines aktivierten Moduls dürfen intern ausgeführt werden, ohne
zusätzliche Ergebnisarten ungefragt auszugeben.

**Akzeptanzkriterien:**

- **Happy Path:** Given zwei verfügbare Module, when beide aktiviert werden, then liefern beide unabhängig zuordenbare
  Ergebnisse.
- **Boundary:** Given genau ein aktiviertes Modul, when Audio verarbeitet wird, then liefert ausschließlich dieses Modul
  fachliche Ergebnisse; deklarierte interne Abhängigkeiten sind zulässig.
- **Negative:** Given ein unbekanntes oder inkompatibles Modul, when es konfiguriert wird, then wird ein Fehler
  gemeldet.

**Out-of-Scope:** Dynamisches Laden beliebiger nativer Plugins zur Laufzeit.

### LH-FA-04 — Akustische Grundmerkmale bestimmen

**Beschreibung:** Das System muss RMS-Pegel, Spitzenpegel und ein Frequenzspektrum mit dokumentierter Einheit und
Zeitzuordnung liefern.

Für stationäre Sinusreferenzen bei 48 kHz, 100–10000 Hz und −40 bis −3 dBFS: RMS- und Spitzenpegelabweichung höchstens
0,2 dB gegenüber den tatsächlichen Samples; dominante Frequenzabweichung höchstens 1 % oder 5 Hz (größerer Wert). Stille
hat linearen Pegel 0; logarithmischer Pegel wird als nicht endlich darstellbar gekennzeichnet, nicht als JSON-NaN oder
Infinity.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein Sinussignal bekannter Frequenz und Amplitude, when es analysiert wird, then stimmen Pegel
  und dominanter Frequenzbereich innerhalb der festgelegten Toleranzen mit der Referenz überein.
- **Boundary:** Given digitale Stille, when sie analysiert wird, then wird null linearer Pegel ohne ungültige numerische
  Werte ausgegeben.
- **Negative:** Given nicht endliche Samplewerte, when sie übergeben werden, then werden sie mit Fehler zurückgewiesen.

**Out-of-Scope:** Physikalische Schalldruckmessung ohne Kalibrierung; normbezogene Lautheitsmessung und psychoakustische
Bewertung sind gesondert in LH-FA-137/138 spezifiziert.

### LH-FA-05 — Mehrstimmige Töne erkennen

**Beschreibung:** Das System muss mehrere gleichzeitig erklingende Grundtöne erkennen und Frequenz, musikalische Note,
Zeitbereich und Konfidenz je erkanntem Ton liefern. Die initiale Zielgröße beträgt bis zu vier unterschiedliche Töne
zwischen 82,4 und 2093 Hz bei A4 = 440 Hz.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein definiertes dreistimmiges Referenzsignal, when es analysiert wird, then werden die drei
  Grundtöne gemäß LH-QA-02 erkannt.
- **Boundary:** Given vier gleichzeitige Töne im Zielbereich, when sie analysiert werden, then liefert das System eine
  begrenzte Menge bewerteter Tonkandidaten; nicht auflösbare Kandidaten werden als unsicher gekennzeichnet.
- **Negative:** Given Stille oder ein Signal ohne belastbare Toninformation, when es analysiert wird, then werden keine
  gesicherten Noten ausgegeben.

**Out-of-Scope:** Garantierte Trennung gleichfrequenter Stimmen; Instrumentenzuordnung und Transkription siehe weitere
Anforderungen.

### LH-FA-06 — Chorus-Effekt erkennen

**Beschreibung:** Das System muss Hinweise auf einen Chorus-Effekt in Mono- und Stereo-Audio erkennen und zwischen
erkannt, nicht erkannt und unbestimmt unterscheiden. Der initiale Zielbereich umfasst periodisch modulierte
Verzögerungen mit 10–30 ms Grundverzögerung, 0,1–5 Hz Modulationsrate und 1–5 ms Modulationstiefe.

Die Klassifikation beschreibt Evidenz im beobachteten Signal, nicht den sicheren Nachweis einer historischen
Effektkette. Bei zu geringer Signalenergie oder Beobachtungsdauer ist unbestimmt auszugeben. Für die Abnahme gelten
mindestens drei vollständige Modulationsperioden.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein definiertes Referenzsignal mit Chorus im Zielbereich, when ausreichend Audio analysiert
  wird, then wird Chorus gemäß LH-QA-03 erkannt.
- **Boundary:** Given ein Signal mit weniger als drei Perioden der langsamsten zu prüfenden Modulation, when die Evidenz
  nicht ausreicht, then wird unbestimmt ausgegeben.
- **Negative:** Given ein trockenes Referenzsignal oder ein definiertes Signal mit ausschließlich Vibrato, Tremolo oder
  statischem Delay, when es analysiert wird, then wird Chorus nicht fälschlich als gesichert ausgegeben, gemäß
  LH-QA-03.

**Out-of-Scope:** Garantierte Identifikation jedes Chorus-Presets, Herstellers oder Effektgeräts; sichere Unterscheidung
von jeder natürlichen Schwebung.

### LH-FA-07 — Chorus-Parameter schätzen

**Beschreibung:** Bei hinreichender Evidenz muss das System Modulationsrate, Grundverzögerung und Modulationstiefe als
Schätzwerte mit Einheit und Konfidenz ausgeben können.

Grundverzögerung ist der zeitliche Mittelwert der Verzögerung einer Stimme, Tiefe deren maximale Abweichung davon; Rate
ist die Wiederholfrequenz. Nicht identifizierbare Einzelparameter bleiben unabhängig voneinander unbestimmt. Ein
trockenes Referenzsignal darf optional zur Analyse bereitgestellt werden (Soll); die verpflichtende Abnahme erfolgt ohne
dieses Referenzsignal.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein definiertes Signal mit einer Chorus-Stimme und bekannten Parametern, when es analysiert
  wird, then liegen die Schätzwerte innerhalb der Toleranzen aus LH-QA-04.
- **Boundary:** Given mehrere unterschiedlich modulierte Chorus-Stimmen, when keine eindeutige Parameterschätzung
  möglich ist, then werden betroffene Werte als unbestimmt gekennzeichnet.
- **Negative:** Given ein Signal ohne nachweisbare Modulation, when Parameter abgefragt werden, then werden keine
  erfundenen Messwerte ausgegeben.

**Out-of-Scope:** Rekonstruktion vollständiger Effekt-Presets; Wet/Dry-Schätzung siehe LH-FA-23.

### LH-FA-08 — Ergebnisse bereitstellen

**Beschreibung:** Ergebnisse müssen über die Go-Bibliothek und die CLI maschinenlesbar verfügbar sein. Die CLI muss
JSON, JSONL und CSV gemäß LH-FA-29 ausgeben können. Ergebnisse enthalten Modulkennung, Zeitbereich, Messwerte,
Einheiten, Status und gegebenenfalls Konfidenz.

Ergebniszustände für Detektoren sind erkannt, nicht erkannt, unbestimmt; nicht ausgeführt und technischer Fehler sind
separate Ausführungszustände. Konfidenz ist ein endlicher Wert in [0,1], keine garantierte Wahrscheinlichkeit. Fehlende
Messwerte werden explizit als fehlend gekennzeichnet. Hypothesen und modellbasierte Schätzungen müssen eigene
Ergebnisarten mit Annahmen-, Modell- und Rangkennungen gemäß LH-FA-46/53/54 besitzen. Zeitintervalle sind halboffen
[Start, Ende) auf der ursprünglichen Audiozeitachse; Ergebnisse besitzen Analyse- und Modulkennung sowie eine stabile
Ereigniskennung für vorläufige Aktualisierungen. Ein Abschluss kennzeichnet vollständige Ergebnisse; Fehlerdiagnosen
dürfen maschinenlesbare Standardausgabe nicht verunreinigen.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine gültige Analyse, when Ergebnisse exportiert werden, then entsprechen sie dem dokumentierten
  Ergebnisvertrag.
- **Boundary:** Given ein unbestimmtes Ergebnis, when es exportiert wird, then bleibt der Status erhalten und fehlende
  Werte werden nicht durch nullwertige Messungen ersetzt.
- **Negative:** Given ein nicht unterstütztes Ausgabeformat, when es angefordert wird, then meldet die CLI einen Fehler
  und liefert einen von null verschiedenen Exitcode.

**Out-of-Scope:** Datenbank und allgemeiner Webservice. Für die lokalen Bedienwege gelten
LH-FA-24 und LH-FA-156 sowie für die Streaming-Adapter LH-FA-28.

### LH-FA-09 — Analyse konfigurieren und zurücksetzen

**Beschreibung:** Nutzer müssen Module und deren dokumentierte Analyseparameter per YAML-Datei und CLI konfigurieren
sowie eine neue unabhängige Analyse beginnen können. CLI-Werte überschreiben YAML-Werte, diese überschreiben
dokumentierte Standardwerte. Unbekannte Schlüssel werden abgelehnt.

Reset verwirft alle offenen Ereignisse und internen Zustände, behält die Konfiguration und startet eine neue
Analysekennung. Konfigurationsfehler dürfen keine teilweise gestartete Analyse hinterlassen.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine gültige Konfiguration, when eine Analyse gestartet wird, then gelten die ausgewählten
  Parameter.
- **Boundary:** Given ein Reset nach einer laufenden Analyse, when neues Audio verarbeitet wird, then beeinflussen
  frühere Audiodaten das Ergebnis nicht.
- **Negative:** Given ein Parameter außerhalb seines zulässigen Bereichs, when die Konfiguration geladen wird, then wird
  sie mit einer konkreten Fehlermeldung abgelehnt.

**Out-of-Scope:** Automatische Optimierung sämtlicher Parameter während der Analyse.

### LH-FA-10 — Live-Audioaufnahme

**Beschreibung:** Mono- und Stereo-Audio von Mikrofonen und USB-Audiointerfaces live erfassen. ALSA ist Muss; PipeWire,
PulseAudio und JACK sind Soll. Die Geräteauswahl muss explizit möglich sein. Weitere Streaming-Eingänge siehe LH-FA-28.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein verfügbarer Mikrofoneingang, when die Aufnahme gestartet wird, then zeitlich geordnete
  PCM-Daten analysiert werden.
- **Boundary:** Given ein vorübergehender Datenverlust, when die Aufnahme weiterläuft, then die Lücke gekennzeichnet
  wird.
- **Negative:** Given ein nicht verfügbares Gerät, when es geöffnet wird, then ein verständlicher Fehler ausgegeben
  wird.

**Out-of-Scope:** Herstellerspezifische Hardwaresteuerung.

---

### LH-FA-11 — Tonverlauf und Lautstärke

**Beschreibung:** Frequenz, relative Lautstärke, Beginn, Ende und Tonhöhenverlauf je erkanntem Ton ausgeben.

Pegel je Ton ist ein geschätzter relativer Signalpegel in dBFS, keine Schalldruckmessung. Beginn und Ende beziehen sich
auf die Originalzeitachse; offene Ereignisse werden als vorläufig markiert.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein Referenzsignal mit drei zeitlich versetzten Noten, when es analysiert wird, then die drei
  Ereignisse mit Zeit und Pegel ausgegeben werden.
- **Boundary:** Given zwei überlappende Noten, when sie analysiert werden, then beide getrennt verfolgt oder als
  unbestimmt markiert werden.
- **Negative:** Given Stille, when sie analysiert wird, then keine Tonereignisse erfunden werden.

**Out-of-Scope:** Exakte physikalische Lautstärke ohne Kalibrierung.

---

### LH-FA-12 — Akkorderkennung

**Beschreibung:** Gleichzeitig erkannte Töne musikalischen Akkorden zuordnen.

Verpflichtendes Vokabular: Dur- und Moll-Dreiklänge aller zwölf Grundtöne einschließlich Umkehrungen; weitere
Akkordtypen sind Soll. Kein Akkord und unbestimmt sind unterschiedliche Zustände.

**Akzeptanzkriterien:**

- **Happy Path:** Given C4, E4 und G4, when sie gemeinsam erklingen, then C-Dur als Kandidat ausgegeben wird.
- **Boundary:** Given ein unvollständiger Akkord, when er analysiert wird, then mehrdeutige Kandidaten gekennzeichnet
  werden.
- **Negative:** Given Stille, when sie analysiert wird, then kein Akkord ausgegeben wird.

**Out-of-Scope:** Garantierte harmonische Funktionsanalyse.

---

### LH-FA-13 — MIDI und Notentranskription

**Beschreibung:** Erkannte Noten mit Beginn, Dauer und geschätzter Anschlagstärke als Standard MIDI File (SMF, Muss) und
lesbare Notenereignisse exportieren. MusicXML ist Soll. MIDI-Referenzeingabe siehe LH-FA-30.

SMF Typ 0 oder 1 muss durch einen unabhängigen Parser lesbar sein; MIDI-Notennummer, Onset und Dauer werden erhalten,
Zeitquantisierung höchstens 10 ms. Geschätzte Velocity liegt bei 1–127; sie ist keine gemessene Anschlagkraft.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine definierte mehrstimmige Melodie, when sie exportiert wird, then eine lesbare MIDI-Datei mit
  den erkannten Ereignissen entsteht.
- **Boundary:** Given eine überlappende Note, when sie exportiert wird, then ihre Dauer erhalten bleibt.
- **Negative:** Given ein ungültiger Zielpfad, when exportiert wird, then ein Fehler gemeldet wird.

**Out-of-Scope:** Verlagsreifer Notensatz.

---

### LH-FA-14 — Mehrstimmiger Gesang und Instrumente

**Beschreibung:** Gleichzeitige Tonverläufe bei Gesang, Gitarre und Klavier erkennen; unterscheidbare Quellen zuordnen
und bei aktivierter Quellentrennung getrennte Audiosignale liefern (Formate gemäß LH-FA-31).

Verpflichtende Referenzklassen sind Gesang, Gitarre und Klavier. Quellentrennung liefert je unterscheidbarer Quelle eine
zeitlich ausgerichtete Audiospur in ursprünglicher Abtastrate und Kanalzahl; Quellen dürfen anonym nummeriert sein.
Nicht identifizierbare Quellen werden ausdrücklich gekennzeichnet. Mehrere Stimmen derselben Klasse werden im
Referenzkorpus getrennt bewertet, soweit isolierte Sollspuren vorliegen.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine beschriftete Mischung unterscheidbarer Stimmen, when sie analysiert wird, then
  Quellenkandidaten und Tonverläufe ausgegeben werden.
- **Boundary:** Given gleichfrequente Stimmen, when sie nicht trennbar sind, then die Unsicherheit ausgewiesen wird.
- **Negative:** Given ein Signal ohne erkennbare Quellen, when es analysiert wird, then keine sichere Quellenzuordnung
  behauptet wird.

**Out-of-Scope:** Identifikation konkreter Personen.

---

### LH-FA-15 — Flanger erkennen

**Beschreibung:** Flanger anhand charakteristischer Merkmale (kurze modulierte Verzögerung und Kammfilter) erkennen und
Status, Zeitbereich und Konfidenz ausgeben.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein beschriftetes Flanger-Referenzsignal, when es analysiert wird, then Flanger gemäß LH-QA-08
  erkannt wird.
- **Boundary:** Given ein Signal mit konkurrierenden Effekten, when die Evidenz mehrdeutig ist, then unbestimmt
  ausgegeben wird.
- **Negative:** Given ein trockenes Negativreferenzsignal, when es analysiert wird, then der Effekt gemäß LH-QA-08
  nicht fälschlich erkannt wird.

**Out-of-Scope:** Garantierte Identifikation konkreter Effektgeräte.

---

### LH-FA-16 — Phaser erkennen

**Beschreibung:** Phaser anhand charakteristischer Merkmale (wandernde spektrale Auslöschungen) erkennen und Status,
Zeitbereich und Konfidenz ausgeben.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein beschriftetes Phaser-Referenzsignal, when es analysiert wird, then Phaser gemäß LH-QA-08
  erkannt wird.
- **Boundary:** Given ein Signal mit konkurrierenden Effekten, when die Evidenz mehrdeutig ist, then unbestimmt
  ausgegeben wird.
- **Negative:** Given ein trockenes Negativreferenzsignal, when es analysiert wird, then der Effekt gemäß LH-QA-08
  nicht fälschlich erkannt wird.

**Out-of-Scope:** Garantierte Identifikation konkreter Effektgeräte.

---

### LH-FA-17 — Vibrato erkennen

**Beschreibung:** Vibrato anhand charakteristischer Merkmale (periodische Tonhöhenänderung) erkennen und Status,
Zeitbereich und Konfidenz ausgeben.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein beschriftetes Vibrato-Referenzsignal, when es analysiert wird, then Vibrato gemäß LH-QA-08
  erkannt wird.
- **Boundary:** Given ein Signal mit konkurrierenden Effekten, when die Evidenz mehrdeutig ist, then unbestimmt
  ausgegeben wird.
- **Negative:** Given ein trockenes Negativreferenzsignal, when es analysiert wird, then der Effekt gemäß LH-QA-08
  nicht fälschlich erkannt wird.

**Out-of-Scope:** Garantierte Identifikation konkreter Effektgeräte.

---

### LH-FA-18 — Tremolo erkennen

**Beschreibung:** Tremolo anhand charakteristischer Merkmale (periodische Amplitudenänderung) erkennen und Status,
Zeitbereich und Konfidenz ausgeben.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein beschriftetes Tremolo-Referenzsignal, when es analysiert wird, then Tremolo gemäß LH-QA-08
  erkannt wird.
- **Boundary:** Given ein Signal mit konkurrierenden Effekten, when die Evidenz mehrdeutig ist, then unbestimmt
  ausgegeben wird.
- **Negative:** Given ein trockenes Negativreferenzsignal, when es analysiert wird, then der Effekt gemäß LH-QA-08
  nicht fälschlich erkannt wird.

**Out-of-Scope:** Garantierte Identifikation konkreter Effektgeräte.

---

### LH-FA-19 — Delay erkennen

**Beschreibung:** Delay anhand charakteristischer Merkmale (wiederkehrende verzögerte Signalkopien) erkennen und Status,
Zeitbereich und Konfidenz ausgeben.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein beschriftetes Delay-Referenzsignal, when es analysiert wird, then Delay gemäß LH-QA-08
  erkannt wird.
- **Boundary:** Given ein Signal mit konkurrierenden Effekten, when die Evidenz mehrdeutig ist, then unbestimmt
  ausgegeben wird.
- **Negative:** Given ein trockenes Negativreferenzsignal, when es analysiert wird, then der Effekt gemäß LH-QA-08
  nicht fälschlich erkannt wird.

**Out-of-Scope:** Garantierte Identifikation konkreter Effektgeräte.

---

### LH-FA-20 — Reverb erkennen

**Beschreibung:** Reverb anhand charakteristischer Merkmale (Nachhall und Abklingverhalten) erkennen und Status,
Zeitbereich und Konfidenz ausgeben.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein beschriftetes Reverb-Referenzsignal, when es analysiert wird, then Reverb gemäß LH-QA-08
  erkannt wird.
- **Boundary:** Given ein Signal mit konkurrierenden Effekten, when die Evidenz mehrdeutig ist, then unbestimmt
  ausgegeben wird.
- **Negative:** Given ein trockenes Negativreferenzsignal, when es analysiert wird, then der Effekt gemäß LH-QA-08
  nicht fälschlich erkannt wird.

**Out-of-Scope:** Garantierte Identifikation konkreter Effektgeräte.

---

### LH-FA-21 — Distortion erkennen

**Beschreibung:** Distortion anhand charakteristischer Merkmale (nichtlineare Verzerrung und zusätzliche harmonische
Komponenten) erkennen und Status, Zeitbereich und Konfidenz ausgeben.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein beschriftetes Distortion-Referenzsignal, when es analysiert wird, then Distortion gemäß
  LH-QA-08 erkannt wird.
- **Boundary:** Given ein Signal mit konkurrierenden Effekten, when die Evidenz mehrdeutig ist, then unbestimmt
  ausgegeben wird.
- **Negative:** Given ein trockenes Negativreferenzsignal, when es analysiert wird, then der Effekt gemäß LH-QA-08
  nicht fälschlich erkannt wird.

**Out-of-Scope:** Garantierte Identifikation konkreter Effektgeräte.

---

### LH-FA-22 — Kombinierte Effekterkennung

**Beschreibung:** Mehrere gleichzeitig vorhandene Effekte unabhängig bewerten; Dry nur ausweisen, wenn alle aktivierten,
für das Signal anwendbaren Effektdetektoren ausdrücklich nicht erkannt melden; bei mindestens einem unbestimmten oder
nicht ausgeführten Pflichtdetektor ist der globale Dry-Status unbestimmt. Dry bezieht sich ausschließlich auf das
unterstützte Effektvokabular.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine Referenz mit Chorus und Delay, when sie analysiert wird, then beide Effekte getrennt
  bewertet werden.
- **Boundary:** Given mehrdeutige Effekte, when sie analysiert werden, then alternative Kandidaten erhalten bleiben.
- **Negative:** Given Stille, when sie analysiert wird, then kein Effekt als gesichert behauptet wird.

**Out-of-Scope:** Garantierte eindeutige Rekonstruktion beliebiger Effektketten; bedingte Rekonstruktion und alternative
Reihenfolgen siehe LH-FA-48.

---

### LH-FA-23 — Erweiterte Chorus-Parameter und Stereobreite

**Beschreibung:** Wet/Dry-Anteil, Anzahl unterscheidbarer Chorus-Stimmen, Stereobreite und zeitliche Modulation
zusätzlich schätzen; Zielbereich Wet/Dry 10–50 %, ein bis vier Stimmen oder mehr als vier als Sammelkategorie.

Wet/Dry ist für Referenzsignale der normierte Wet-Mischkoeffizient bei linearer Mischung (1−w)·dry + w·wet, nicht der
Energieanteil. Stereobreite wird als Verhältnis der RMS-Energieamplituden Side zu Mid angegeben; bei Mid=0 ist der Wert
unbestimmt, bei Mono nicht anwendbar. Stimmenzahl bezeichnet unterscheidbare modulierte Kopien ohne Originalsignal.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein eindeutig identifizierbares Stereo-Referenzsignal, when es analysiert wird, then Schätzwerte
  mit Einheiten und Unsicherheit ausgegeben werden.
- **Boundary:** Given mehrere nicht auflösbare Stimmen, when sie analysiert werden, then nicht identifizierbare
  Parameter unbestimmt bleiben.
- **Negative:** Given ein trockenes Signal, when es analysiert wird, then keine Chorus-Parameter erfunden werden.

**Out-of-Scope:** Exakte Parameterschätzung bei nicht identifizierbaren Mischungen.

---

### LH-FA-24 — Visualisierung

**Beschreibung:** Spektrum, erkannte Noten, Pegel, Effektstatus und zeitliche Modulation grafisch darstellen;
Chorus-Parameter in einer visuellen Simulation veränderbar machen. SVG, PNG und interaktive HTML-Berichte sind
Soll-Ausgabeformate gemäß LH-FA-29.

Verpflichtend ist eine grafische Darstellung einschließlich veränderbarer Chorus-Simulation in mindestens einem der
genannten Ausgabeformate; die Wahl des konkreten Formats ist frei. Alle drei einzeln genannten Formate bleiben Soll. Die
Simulation muss Rate, Tiefe und Grundverzögerung verändern und die resultierende Verzögerungskurve anzeigen.

Im Full-Build gehört die interaktive Ansicht nach LH-FA-156 zum ersten Lieferumfang.
Die Wahl des separaten Berichtsformats bleibt gemäß LH-FA-29 frei.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein Analyseergebnis mit Zeitverlauf, when es angezeigt wird, then Noten und Effekte zeitlich
  zugeordnet sichtbar sind.
- **Boundary:** Given ein unbestimmter Wert, when er angezeigt wird, then er als unbestimmt erkennbar bleibt.
- **Negative:** Given ungültige Simulationsparameter, when sie eingegeben werden, then sie zurückgewiesen werden.

**Out-of-Scope:** Vollständige DAW; produktive Effektbearbeitung siehe LH-FA-39–41.

---

### LH-FA-25 — Refrain-Erkennung

**Beschreibung:** Wiederkehrende musikalische Abschnitte als mögliche Refrains mit Zeitgrenzen und Konfidenz erkennen.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein beschriftetes Lied mit wiederkehrendem Refrain, when es analysiert wird, then
  Refrain-Kandidaten ausgegeben werden.
- **Boundary:** Given ein instrumentales Stück ohne klare Struktur, when es analysiert wird, then Unsicherheit
  ausgewiesen wird.
- **Negative:** Given eine leere Datei, when sie analysiert wird, then keine Abschnitte erfunden werden.

**Out-of-Scope:** Garantierte semantische Songstrukturerkennung.

---

### LH-FA-26 — Audio-Dateiformate

**Beschreibung:** Die folgenden Eingabeformate werden nach Priorität unterstützt. Muss ist verpflichtend; Soll ist
angestrebter Lieferumfang, dessen Abweichung vor Abnahme zu vereinbaren ist; Kann ist optional.

| Format     | Priorität | Mindestumfang                                                                                        |
| ---------- | --------- | ---------------------------------------------------------------------------------------------------- |
| WAV        | Muss      | PCM signed 16/24/32 Bit und IEEE Float32, Mono/Stereo                                                |
| FLAC       | Muss      | PCM 16/24 Bit, Mono/Stereo                                                                           |
| MP3        | Muss      | MPEG-1/2 Layer III, CBR/VBR, Mono/Stereo                                                             |
| PCM RAW    | Muss      | Signed PCM 16/24/32 Bit oder Float32, Little Endian, interleaved, explizite Abtastrate und Kanalzahl |
| AIFF       | Soll      | Unkomprimiertes PCM                                                                                  |
| Ogg Vorbis | Soll      | Vorbis im Ogg-Container                                                                              |
| Opus       | Soll      | Opus im Ogg-Container                                                                                |
| AAC / M4A  | Soll      | AAC-LC in ADTS bzw. M4A-Container                                                                    |

Die unterstützten Abtastraten je Codec sind die Schnittmenge aus dessen gültigem Profil und 8–192 kHz; WAV/RAW müssen
mindestens 8, 16, 44,1, 48, 96 und 192 kHz unterstützen. Für FLAC und MP3 gelten deren zulässige Profilraten. Unbekannte
oder nicht unterstützte Profile werden ausdrücklich abgelehnt. Leere gültige Dateien sind von beschädigten Dateien zu
unterscheiden.

**Akzeptanzkriterien:**

- **Happy Path:** Given gültige Referenzdateien aller verpflichtenden Formate, when sie analysiert werden, then werden
  die dekodierten Samples vollständig und zeitlich korrekt verarbeitet.
- **Boundary:** Given eine gültige leere PCM-Datei mit vollständigen Metadaten, when sie gelesen wird, then entsteht ein
  leeres Ergebnis.
- **Negative:** Given beschädigte Daten oder fehlende RAW-Metadaten, when sie geöffnet werden, then wird ein
  verständlicher Fehler ausgegeben.

**Out-of-Scope:** DRM-geschützte Inhalte und Codec-Profile außerhalb des angegebenen Mindestumfangs.

### LH-FA-27 — Einheitlicher Audio-Datenvertrag

**Beschreibung:** Analysemodule erhalten formatunabhängiges Float32-PCM mit nominalem Wertebereich −1 bis +1,
Abtastrate, Kanalzahl, Kanalzuordnung, Sampleposition und Zeitreferenz. Unterstützt werden 8–192 kHz (Standard 48 kHz),
Mono und Stereo (Muss), Mehrkanal bis acht Kanäle (Soll), konfigurierbare Blockgrößen von 128 bis 8192 Samples je Kanal
(Standard 1024) und kontinuierliche Verarbeitung. Eingabe- und Analyseabtastrate dürfen sich unterscheiden; Umrechnung
und Zeitbezug müssen nachvollziehbar sein. Stereo- und Phaseninformation bleibt erhalten, sofern kein ausdrücklich
gewählter Downmix erfolgt. Die fachlichen Genauigkeitsziele gelten für die jeweils vereinbarten Referenzbedingungen,
nicht automatisch für jede Abtastrate.

Blockgröße zählt Sampleframes je Kanal; ein Frame enthält genau einen Samplewert pro Kanal. Endliche Floatwerte
außerhalb des nominalen Bereichs dürfen nicht still abgeschnitten werden; Verarbeitung oder explizite Ablehnung ist zu
dokumentieren. Resampling darf keine ungemeldete Zeitverschiebung verursachen; die Zeitreferenz bleibt auf die
Originalaufnahme bezogen.

**Akzeptanzkriterien:**

- **Happy Path:** Given dasselbe verlustfreie Signal in WAV und FLAC, when es mit identischer Konfiguration analysiert
  wird, then erhalten Module äquivalente PCM-Daten und Zeitreferenzen.
- **Boundary:** Given 8 oder 192 kHz beziehungsweise einen letzten unvollständigen Block, when Daten verarbeitet werden,
  then bleiben Kanalzuordnung und Zeitbezug korrekt; nicht unterstützte Modulbereiche werden ausgewiesen.
- **Negative:** Given ungültige Kanalzahl, nicht endliche Samples oder widersprüchliche Metadaten, when Daten übergeben
  werden, then werden sie kontrolliert zurückgewiesen.

**Out-of-Scope:** Garantierte Genauigkeit außerhalb des physikalisch verfügbaren Frequenzbereichs; konkrete
Resampling-Algorithmen bleiben Umsetzungskandidaten, messbare Konvertierungsanforderungen siehe LH-FA-95/148.

### LH-FA-28 — Streaming-Ein- und -Ausgabe

**Beschreibung:** PCM über stdin ist Muss. Netzwerk-Audiostreams als Eingang und Ergebnis- bzw. Audioausgabe über
Netzwerk sind Soll. Audioaufnahme siehe LH-FA-10; Live-Audioausgabe siehe LH-FA-31. HTTP(S) für Dateiübertragung und
JSONL-Ergebnisse sowie WebSocket für fortlaufende PCM-Daten und Ergebnisse sind Soll. Netzwerkzugriff ist standardmäßig
deaktiviert; externe Bindung erfordert explizite Freigabe und TLS sowie Authentisierung. Lokale Loopback-Verbindungen
dürfen ohne TLS betrieben werden. Stream-Metadaten müssen vor den Audiodaten vorliegen; Lücken werden mit Sampleposition
und Dauer ausgewiesen.

Bei Netzwerkbetrieb sind verschlüsselte externe WebSocket-Verbindungen (WSS) verpflichtend, sofern der Soll-Adapter
geliefert wird. Metadatenwechsel innerhalb eines Streams erfordern einen neuen Abschnitt mit eigener Zeitreferenz oder
eine explizite Ablehnung. Bei stdin werden Metadaten vorab per Konfiguration bereitgestellt; EOF schließt die Analyse
regulär ab.

Die lokale Bedienung nach LH-FA-156 verwendet einen eigenen Zugang auf dem Rechner.
Die Freigabe der Streaming-Adapter und die Priorität der Netzwerkübertragung gelten getrennt davon.

**Akzeptanzkriterien:**

- **Happy Path:** Given einen gültigen PCM-Strom mit bekannten Metadaten, when er über stdin eingeht, then entstehen
  fortlaufende zeitlich geordnete Ergebnisse.
- **Boundary:** Given eine Unterbrechung oder ein reguläres Streamende, when es erkannt wird, then werden Lücken bzw.
  Abschluss kenntlich gemacht und vollständige Ergebnisse ausgegeben.
- **Negative:** Given einen ungültigen Stream oder Verbindungsfehler, when er auftritt, then wird ein Fehler gemeldet,
  ohne gültige frühere Ergebnisse zu verfälschen.

**Out-of-Scope:** Verpflichtender Cloud-Dienst und Netzwerkprotokolle außerhalb HTTP(S) und WebSocket.

### LH-FA-29 — Analyse- und Berichtsformate

**Beschreibung:** JSON, JSON Lines (JSONL) und CSV sind Muss; SVG, PNG und interaktive HTML-Berichte sind Soll; Protocol
Buffers ist Kann. MIDI und MusicXML siehe LH-FA-13. Go-API und CLI bleiben Muss. Strukturierte Ergebnisse enthalten
eine dokumentierte Schemaversion, Modulkennung, Zeitbezug, Einheiten, Status und gegebenenfalls Konfidenz. CSV muss
verschachtelte Ergebnisse über dokumentierte Tabellen oder Zeilenbeziehungen verlustfrei hinsichtlich der exportierten
fachlichen Felder abbilden. JSONL liefert einzelne vollständige JSON-Datensätze fortlaufend.

JSON und JSONL müssen gültiges UTF-8 und endliche JSON-Zahlen verwenden; fehlende Werte und Status bleiben
unterscheidbar. CSV verwendet UTF-8, dokumentierte Spalten und eindeutige Schlüssel für zusammengehörige Datensätze.
Schemaänderungen müssen versioniert und inkompatible Versionen explizit abgelehnt werden.

**Akzeptanzkriterien:**

- **Happy Path:** Given Ergebnisse mehrerer Module, when sie als JSON, JSONL oder CSV exportiert werden, then sind die
  dokumentierten fachlichen Felder maschinell lesbar und zeitlich zuordenbar.
- **Boundary:** Given fehlende oder unbestimmte Werte, when sie exportiert oder visualisiert werden, then bleiben sie
  von gemessenen Nullwerten unterscheidbar.
- **Negative:** Given ein unbekanntes Format oder nicht beschreibbares Ziel, when exportiert wird, then wird ein Fehler
  gemeldet.

**Out-of-Scope:** Datenbankpflicht und proprietäre Berichtsformate.

### LH-FA-30 — MIDI-Referenzeingabe und Testsignale

**Beschreibung:** MIDI-Dateien als musikalische Referenz und Quelle synthetischer Testsignale sind Soll. MIDI-Ereignisse
werden nicht als PCM interpretiert; eine gegebenenfalls benötigte Klangerzeugung ist gesondert konfigurierbar.
Synthetische Audio-Referenzsignale mit bekannten Tönen und Effektparametern sind Muss für reproduzierbare Tests.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine definierte MIDI-Referenz oder synthetische Testkonfiguration, when sie im unterstützten
  Modus verarbeitet wird, then stehen zeitlich zuordenbare Soll-Ereignisse bzw. Audiosignale bereit.
- **Boundary:** Given eine Referenz ohne Noten, when sie verarbeitet wird, then entstehen keine erfundenen
  Notenereignisse.
- **Negative:** Given beschädigte MIDI-Daten oder ungültige Testparameter, when sie geladen werden, then wird ein Fehler
  gemeldet.

**Out-of-Scope:** Vollständige General-MIDI-Klangbank und DAW-Funktionalität; MIDI-gesteuerte Synthese siehe LH-FA-69.

### LH-FA-31 — Audio-Ausgabeformate

**Beschreibung:** Getrennte Quellen, Testsignale und sonstige erzeugte Audiosignale müssen als WAV, FLAC und PCM RAW
exportierbar sein (Muss). MP3, Opus und lokale Live-Audioausgabe sind Soll. RAW-Ausgaben benötigen dokumentierte
Metadaten. Zeitbezug und Kanalzuordnung bleiben erhalten; verlustbehaftete Ausgabe ist als solche kenntlich zu machen.

WAV-Ausgabe unterstützt PCM 16/24/32 Bit und Float32; FLAC 16/24 Bit; RAW dieselben Profile wie FA-26. Bei
Integer-Ausgabe beträgt die zulässige Quantisierungsabweichung höchstens ein LSB für nicht übersteuerte Werte ohne
Dither; Float32-Roundtrip ist bitgenau für endliche Samples. Übersteuerung oder notwendige Konvertierung ist zu melden;
keine stille Normalisierung. Verlustbehaftete Ausgabe wird nicht anhand Samplegleichheit bewertet.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein erzeugtes Audiosignal, when es in einem Muss-Format exportiert und erneut gelesen wird, then
  stimmen Dauer, Kanalzuordnung und Samples innerhalb der dokumentierten Quantisierungstoleranz überein.
- **Boundary:** Given ein leeres Signal oder eine letzte Teilblock-Ausgabe, when exportiert wird, then entsteht eine
  gültige Ausgabe ohne zusätzliche Samples.
- **Negative:** Given ein nicht verfügbares Ausgabegerät oder ungültiges Ziel, when die Ausgabe startet, then wird ein
  verständlicher Fehler gemeldet.

**Out-of-Scope:** Verlustfreie Rekonstruktion aus verlustbehafteten Formaten; Synthese-, Residual- und bearbeitete
Audiosignale werden gemäß diesem Formatvertrag exportiert.

---

### LH-FA-32 — Modulare Audiosynthese

**Beschreibung:** Das System muss auswählbare, kombinierbare und unabhängig erweiterbare Synthesemodule bereitstellen.
Pflichtumfang: Sinusoszillatoren, additive harmonische Synthese, zeitvariable Pegel-/Tonhöhenverläufe, Transienten und
reproduzierbares Rauschen; Effektsynthese nach LH-FA-39. Parameter besitzen Einheit, zulässigen Bereich und
dokumentierte Standardwerte. Synthese ist als eigenständige Funktion sowie innerhalb einer Analyse nutzbar.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein gültiges Modell mit zwei Sinuskomponenten, when es synthetisiert wird, then entstehen beide
  Komponenten mit Sollfrequenz und -pegel gemäß LH-QA-14.
- **Boundary:** Given null Sampleframes oder Nullamplitude, when synthetisiert wird, then entsteht ein leeres bzw.
  stummes Signal der geforderten Dauer.
- **Negative:** Given ein unbekanntes Modell oder nicht endliche Parameter, when Synthese angefordert wird, then erfolgt
  ein Fehler vor Ausgabe ungültiger Samples.

**Out-of-Scope:** Vollständige General-MIDI-Klangbank und beliebige Drittanbieter-Plugins; erweiterte modulare Synthese
siehe LH-FA-56–77.

---

### LH-FA-33 — Parametrische Signalrekonstruktion

**Beschreibung:** Das System muss analysierte Tonkomponenten, harmonische Anteile, Hüllkurven, Transienten und
Rauschanteile in Signalmodelle überführen und aus ihnen Audiosignale rekonstruieren. Jede Komponente erhält eine
Modellkennung, Zuordnung zur Quelle bzw. zum Zeitintervall, Parameter und Unsicherheitsstatus. Rauschen ohne bekannte
Realisierung darf nur statistisch rekonstruiert werden; nicht erklärbare Anteile bleiben im Residuum.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine analytisch definierte harmonische Mischung, when Analyse und Rekonstruktion ausgeführt
  werden, then entstehen Modell und Rekonstruktion gemäß LH-QA-15.
- **Boundary:** Given nicht modellierbare Signalbestandteile, when rekonstruiert wird, then bleiben diese im Residuum
  und werden nicht als sichere Komponenten behauptet.
- **Negative:** Given inkonsistente Zeitintervalle oder unbekannte Einheiten, when ein Modell übernommen wird, then wird
  es kontrolliert abgelehnt.

**Out-of-Scope:** Bitgenaue Rekonstruktion beliebiger Musik aus wenigen Parametern.

---

### LH-FA-34 — Phasenkohärente Signalrekonstruktion

**Beschreibung:** Das System muss Amplitude, Phase, zeitliche Frequenzentwicklung und kanalbezogene Laufzeit bei
rekonstruierbaren deterministischen Komponenten berücksichtigen. Die Rekonstruktion verwendet dieselbe Zeitachse,
Abtastrate, Frameanzahl und Kanalzuordnung wie die Subtraktionsreferenz; Blockgrenzen dürfen keine künstlichen
Phasensprünge erzeugen. Unbekannte Phase ist als unsicher zu kennzeichnen.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine definierte Stereo-Sinusmischung mit kanalabhängiger Phase, when rekonstruiert wird, then
  werden die Phasengrenzen gemäß LH-QA-14 eingehalten.
- **Boundary:** Given einen Blockwechsel mitten in einem stabilen Ton, when die Synthese fortgesetzt wird, then bleibt
  der Phasenverlauf kontinuierlich.
- **Negative:** Given einen nicht ausgleichbaren Zeit- oder Kanalversatz, when subtrahiert werden soll, then wird die
  Operation abgelehnt.

**Out-of-Scope:** Phasengenaue Vorhersage nicht deterministischer Geräusche.

---

### LH-FA-35 — Signal- und Residualbildung

**Beschreibung:** Das System muss das unveränderte Referenzsignal x und die gesamte akzeptierte Rekonstruktion h auf
gemeinsamer Zeitachse verwenden; das Residuum ist r = x − h. Alle Kanäle sind separat zu erhalten. Original,
Rekonstruktion und Residuum sind als PCM zugänglich und gemäß LH-FA-31 exportierbar. Der interne Summenfehler muss
LH-QA-16 erfüllen; keine ungemeldete Normalisierung, Begrenzung oder Mehrfachsubtraktion bereits berücksichtigter
Komponenten.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein Original und eine ausgerichtete Rekonstruktion, when ein Residuum gebildet wird, then
  ergeben Rekonstruktion und Residuum zusammen das Original innerhalb LH-QA-16.
- **Boundary:** Given eine exakte Rekonstruktion oder digitale Stille, when subtrahiert wird, then ist das Residuum null
  innerhalb LH-QA-16.
- **Negative:** Given abweichende Frameanzahl, Abtastrate oder nicht endliche Samples, when eine Subtraktion ohne
  explizite Ausrichtung angefordert wird, then wird sie abgelehnt.

**Out-of-Scope:** Akustische Rückführung an Mikrofone oder Lautsprecher.

---

### LH-FA-36 — Iterative Residualanalyse

**Beschreibung:** Das System muss ausgewählte Analyse- und Synthesemodule iterativ koppeln: aus Residuum oder Original
Kandidaten ableiten, das Gesamtmodell aktualisieren, gegen das unveränderte Original rekonstruieren und ein neues
Residuum bewerten. Akzeptierte Modellbestandteile dürfen erneut optimiert werden. Jede Iteration dokumentiert
Modellrevision, Fehlerkennzahl, neue bzw. geänderte Kandidaten und Entscheidung. Schwächere Komponenten müssen in
definierten Referenzfällen nach dominanten Komponenten erkennbar werden. Abschaltbar; normale Analyse bleibt verfügbar.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine Mischung mit dominanter und schwächerer harmonischer Komponente, when iterative Analyse
  aktiviert wird, then werden beide gemäß LH-QA-17 erkannt und eine verbesserte Rekonstruktion ausgegeben.
- **Boundary:** Given keine zusätzliche belastbare Komponente, when erneut analysiert wird, then wird die Iteration ohne
  erzwungenen neuen Treffer beendet.
- **Negative:** Given ein Kandidat mit verschlechterter Zielfunktion, when er bewertet wird, then wird er nicht als
  akzeptierte Modellrevision übernommen.

**Out-of-Scope:** Garantierte globale Optimallösung beliebiger Mischungen.

---

### LH-FA-37 — Adaptive Parameteroptimierung

**Beschreibung:** Das System muss Parameter akzeptierter und neuer Modelle anhand einer dokumentierten Zielfunktion
adaptiv schätzen und verfeinern, einschließlich Frequenz, Phase, Amplitude und Chorus-Parameter, soweit identifizierbar.
Die Standard-Zielfunktion ist normierter quadratischer Rekonstruktionsfehler gemäß LH-QA-15; zusätzliche
Nebenbedingungen oder alternative Zielfunktionen müssen explizit konfiguriert und protokolliert werden. Parametergrenzen
und Mehrdeutigkeit sind zu berücksichtigen.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine Referenz mit absichtlich abweichenden Startparametern, when die Optimierung läuft, then
  sinkt der Fehler gemäß LH-QA-17 und Parameter bleiben im gültigen Bereich.
- **Boundary:** Given mehrere gleichwertige Lösungen, when optimiert wird, then wird die Mehrdeutigkeit ausgewiesen
  statt eine eindeutige Herkunft zu behaupten.
- **Negative:** Given unzulässige Grenzen oder nicht endliche Zielfunktion, when optimiert wird, then wird der Schritt
  abgelehnt und das letzte gültige Modell erhalten.

**Out-of-Scope:** Vorgabe eines konkreten Optimierungsalgorithmus.

---

### LH-FA-38 — Konvergenz- und Abbruchkontrolle

**Beschreibung:** Jede iterative Analyse benötigt endliche Iterations-, Zeit-, Speicher- und Modellgrößenlimits, eine
Mindestverbesserung sowie einen Benutzerabbruch. Standard: höchstens 32 bewertete Schritte je Analyseabschnitt, drei
aufeinanderfolgende erfolglose Schritte beenden den Lauf, relative Verbesserung unter 0,1 % des bisherigen Fehlers gilt
als erfolglos; Nullfehler beendet die Optimierung bei der reinen Fehlerzielfunktion; bei regulärer Modellselektion und
regularisierter Zielfunktion sind zusätzlich Komplexität, Nebenbedingungen und alternative Hypothesen zu
berücksichtigen. Die Hypothesensuche hat ein gemeinsames Gesamtbudget gemäß LH-QA-27. LH-QA-18 definiert
Ressourcenlimits. Der beste gültige Zustand bleibt verfügbar, Abbruchgrund und unvollständiger Status sind auszugeben;
kein unkontrolliertes Feedback.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine konvergierende Referenz, when die Verbesserung ausbleibt, then beendet das System die
  Iteration mit geeignetem Abbruchgrund.
- **Boundary:** Given Iterationslimit oder Benutzerabbruch, when dieses Ereignis eintritt, then wird der beste gültige
  Zustand als vorläufiges bzw. abgebrochenes Ergebnis bereitgestellt.
- **Negative:** Given numerische Divergenz, when ein ungültiger Schritt entsteht, then wird er verworfen und bei
  wiederholtem Fehlschlag kontrolliert beendet.

**Out-of-Scope:** Unbegrenzte Echtzeit-Rückkopplung.

---

### LH-FA-39 — Rekonstruktion von Audioeffekten

**Beschreibung:** Das System muss Chorus, Flanger, Phaser, Vibrato, Tremolo, Delay, Reverb und Distortion auf ein
trockenes Signal mit angegebenen Parametern anwenden und das resultierende Signal rekonstruieren können. Sind geschätzte
Parameter und eine trockene Schätzung vorhanden, muss die Rekonstruktion als Hypothese bewertbar sein. Bei
nichtadditiven Effekten ist die Differenz zwischen verarbeitetem und trockenem Modell auszuweisen, nicht als unabhängige
physische Quelle zu behaupten. Unbekannte Effektketten können mehrdeutig bleiben; Hypothesen und ihre Rangfolge siehe
LH-FA-44–55. Zusätzlich müssen für diese Hypothesen parametrische Kompressor- und Equalizer-Vorwärtsmodelle
bereitstehen (LH-FA-44). Separate frei konfigurierbare Detektoren und allgemeine De-FX-Garantien für Kompressor/EQ sind
damit nicht gefordert.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein trockenes Testsignal und ein unterstütztes Effektprofil, when synthetisiert wird, then
  entsteht das Referenzergebnis gemäß LH-QA-19.
- **Boundary:** Given neutraler Effektparameter oder 0 % Wet, when das Profil diese Einstellung unterstützt, then bleibt
  das Signal innerhalb LH-QA-16 unverändert.
- **Negative:** Given nicht unterstützte Parameter oder fehlendes benötigtes trockenes Modell, when Rekonstruktion
  angefordert wird, then erfolgt Fehler bzw. unbestimmt statt erfundener Rekonstruktion.

**Out-of-Scope:** Exakte Emulation beliebiger proprietärer Geräte.

---

### LH-FA-40 — Selektive Entfernung von Signalkomponenten

**Beschreibung:** Das System muss einzelne modellierte Noten, Instrumente, Stimmen, Transienten und Stör-/Rauschanteile
nach Auswahl isolieren oder abschwächen können, soweit die Analyse sie unterscheidbar modelliert. Ein Zielanteil kann
mit einem konfigurierbaren Faktor zwischen 0 und 1 verbleiben. Das unveränderte Original, die geschätzte entfernte
Komponente und das bearbeitete Signal bleiben separat verfügbar. Nichtzielanteile sollen gemäß LH-QA-20 erhalten
bleiben.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine beschriftete trennbare Mischung, when eine Komponente zur Entfernung gewählt wird, then
  wird sie gemäß LH-QA-20 abgeschwächt und der Nichtzielanteil bewahrt.
- **Boundary:** Given ein nicht eindeutig zuordenbarer Anteil, when Entfernung angefordert wird, then wird unbestimmt
  gemeldet und standardmäßig keine ungesicherte Bearbeitung angewandt.
- **Negative:** Given eine ungültige Komponentenkennung oder Faktor außerhalb des Bereichs, when bearbeitet wird, then
  bleibt das Original unverändert und ein Fehler wird gemeldet.

**Out-of-Scope:** Garantierte verlustfreie Trennung überlappender Quellen.

---

### LH-FA-41 — Entfernung und Veränderung von Audioeffekten

**Beschreibung:** Das System muss unterstützte Effekte selektiv abschwächen und mit geänderten Parametern erneut
anwenden können. Pflichtfälle sind die vorab definierten identifizierbaren synthetischen Referenzen aller Effekte gemäß
LH-QA-19/20. Ein trockenes Referenzsignal ist Soll als optionaler Eingang; die Bearbeitung muss auch ohne Referenz als
Schätzung möglich sein. Nichtinvertierbare oder nicht identifizierbare Anteile sind ausdrücklich zu kennzeichnen. Bei
Effektänderung wird die Schätzung des trockenen bzw. verbleibenden Signals erneut verarbeitet; blindes Subtrahieren
nichtadditiver Effekte gilt nicht als sichere Inversion.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein identifizierbares Chorus-Referenzsignal, when der Effekt abgeschwächt oder neu
  parametrisiert wird, then entsprechen Ergebnis und Status LH-QA-20.
- **Boundary:** Given harte irreversible Übersteuerung oder mehrere unauflösbare Effekte, when Entfernung angefordert
  wird, then wird die Einschränkung ausgewiesen und standardmäßig keine ungesicherte Bearbeitung angewandt.
- **Negative:** Given ungültige Zielparameter oder einen nicht unterstützten Effekt, when bearbeitet wird, then wird der
  Auftrag kontrolliert abgelehnt.

**Out-of-Scope:** Garantierte Wiederherstellung verlorener Information, insbesondere bei Clipping oder Kompression.

---

### LH-FA-42 — Export parametrischer Signalmodelle

**Beschreibung:** Das System muss ein versioniertes maschinenlesbares JSON-Signalmodell unabhängig von Audioexporten
bereitstellen. Es enthält Modelltypen und -versionen, Zeiteinheiten, Kanalzuordnung, Abtastrate, Framezahl, Parameter,
Unsicherheit, Reihenfolge und Abhängigkeiten, verwendete Referenzen, Seeds und erforderliche Ressourcen.
Import-/Export-Schema ist dokumentiert; keine versteckte Pflicht zur Originalaudiodatei bei den klassischen Modellen.
Nicht modellierte Residuen sind als separate optionale Audiodatei mit Bezug exportierbar.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein gültiges klassisches Modell, when es exportiert und unabhängig eingelesen wird, then bleiben
  alle fachlichen Modellfelder gemäß LH-QA-21 erhalten.
- **Boundary:** Given ein Modell mit unbestimmten Anteilen, when exportiert wird, then sind fehlende Parameter und
  optionale Residuen eindeutig gekennzeichnet.
- **Negative:** Given nicht serialisierbare Parameter oder fehlende Pflichtressourcen, when exportiert wird, then
  erfolgt ein Fehler statt eines scheinbar vollständigen Modells.

**Out-of-Scope:** Proprietäres universelles Kompressionsformat.

---

### LH-FA-43 — Resynthese gespeicherter Signalmodelle

**Beschreibung:** Das System muss gespeicherte Modelle nach Versions-, Ressourcen- und Parameterprüfung
resynthetisieren, ohne die ursprüngliche Analyse erneut auszuführen. Pflicht ist die autonome Rekonstruktion klassischer
Modelle; bei externen Modellen sind Ressourcen explizit anzugeben und lokal bereitzustellen. Optional gespeicherte
Residuen können ausdrücklich zugemischt werden, sofern Zeit- und Kanalvertrag übereinstimmen. Reproduzierbarkeit gemäß
LH-QA-21.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein exportiertes klassisches Modell ohne Originalaufnahme, when es importiert und
  resynthetisiert wird, then entsteht die ursprüngliche Modellrekonstruktion innerhalb LH-QA-21.
- **Boundary:** Given ein Modell mit optionalem fehlendem Residuum, when nur das Modell resynthetisiert wird, then
  entsteht die Modellrekonstruktion mit Hinweis auf den fehlenden Anteil.
- **Negative:** Given unbekannte inkompatible Version, ungültige Referenz oder überschrittenes Ressourcenlimit, when
  importiert wird, then wird der Auftrag abgelehnt, ohne Code aus dem Modell auszuführen.

**Out-of-Scope:** Automatisches Herunterladen unbekannter Ressourcen oder Ausführen eingebetteten Codes.

---

### LH-FA-44 — Konfigurierbare Signal- und Modellannahmen

**Beschreibung:** Das System muss Annahmen über Quelle, Effektfamilie, Parameterbereiche und Kettenstruktur als
eigenständige versionierte Profile unterstützen. Pflicht: harmonische und offharmonische Komponenten, kontinuierliche
Tonhöhe/Phase, Hüllkurven, Obertonspektrum, begrenzte Quellzahl, zeitliche/spektrale Sparsität, Transienten und
Rauschen. Effektannahmen umfassen Chorus, Flanger, Phaser, Vibrato, Tremolo, Delay, Reverb und Distortion gemäß
LH-FA-39 sowie Kompressor und Equalizer mit Vorwärtsmodellen. Kompressorparameter: Threshold, Ratio, Attack, Release;
EQ: begrenzte parametrische Filter mit Frequenz, Gain und Güte. Distortion umfasst mindestens Soft-/Hard-Clipping und
eine glatte Sättigungskennlinie. Harte Grenzen sind von weichen Präferenzen zu trennen; Profilherkunft (Standard,
Nutzer, abgeleitet), Einheiten und Unsicherheit sind auszuweisen. Referenzprofile siehe LH-QA-22.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein Profil mit harmonischer Quelle und zulässigem Chorus-LFO, when es geladen wird, then werden
  die Annahmen vollständig übernommen und im Analyseauftrag ausgewiesen.
- **Boundary:** Given ein Profil mit festem Parameter oder ohne weiche Präferenz, when es geladen wird, then bleiben
  feste Werte unverändert bzw. wird kein entsprechender Strafterm erhoben.
- **Negative:** Given widersprüchliche harte Grenzen oder ungültige Einheiten, when validiert wird, then wird das Profil
  mit konkreter Fehlermeldung abgelehnt.

**Out-of-Scope:** Beliebige Geräteemulation und zwingende separate Kompressor-/EQ-Detektoren.

---

### LH-FA-45 — Automatische Hypothesengenerierung

**Beschreibung:** Das System muss aus Originalsignal, Analysebefunden, Residuum und zulässigen Annahmen mehrere konkrete
Kandidaten für Quelle, Parameter, Effekte und deren Reihenfolge erzeugen können. Die leere Effektkette (Dry) und
einfachere Alternativen sind bei offenen Profilen einzubeziehen; Wiederholungen eines Effekttyps müssen innerhalb des
Kettenlimits zulässig sein. Kandidaten werden eindeutig identifiziert, gleichwertige Duplikate zusammengefasst und
verworfene Kandidaten mit Grund ausgewiesen. Suchraum und Abdeckungsgrenzen sind anzugeben; generierte Hypothesen sind
keine Detektionen.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine Referenz mit zwei erlaubten Effektarten ohne bekannte Reihenfolge, when Hypothesen erzeugt
  werden, then entstehen beide Reihenfolgen und einfachere zulässige Alternativen innerhalb des Budgets gemäß LH-QA-23.
- **Boundary:** Given vollständig festgelegte Annahmen, when erzeugt wird, then kann ein einziger zulässiger Kandidat
  genügen; die Einschränkung wird ausgewiesen.
- **Negative:** Given keinen zulässigen Kandidaten, when erzeugt wird, then wird ein unlösbarer Suchraum gemeldet, ohne
  Annahmen still zu lockern.

**Out-of-Scope:** Vollständiges Durchsuchen beliebig langer Ketten oder unendlich vieler Parameterwerte.

---

### LH-FA-46 — Bewertung konkurrierender Signalmodelle

**Beschreibung:** Das System muss Kandidaten unter vergleichbaren Bedingungen anhand von Vorwärtsrekonstruktion,
Residuum, Annahmenverletzung, Komplexität und Validierungsgüte bewerten. Pro Kandidat sind Teilwerte, Gesamtwert, Rang,
verwendetes Profil, Auswertungsintervalle, Modellrevision und Abbruchstatus verfügbar. Eine Rangfolge erfordert
denselben Zielausschnitt, dieselben Gewichte und dieselbe Normierung; nicht vergleichbare Kandidaten werden gesondert
ausgewiesen. Ein niedriger Fehler beweist keine tatsächliche Quelle oder Effektkette.

**Akzeptanzkriterien:**

- **Happy Path:** Given zwei auswertbare Kandidaten mit demselben Bewertungsprofil, when bewertet wird, then ist die
  Rangfolge anhand der Teilwerte reproduzierbar gemäß LH-QA-24.
- **Boundary:** Given gleichwertige Kandidaten innerhalb der Toleranz aus LH-QA-26, when bewertet wird, then werden sie
  als gleichwertig bzw. mehrdeutig ausgewiesen.
- **Negative:** Given fehlende Vergleichsdaten oder einen ungültigen Score, when bewertet wird, then erhält der Kandidat
  keinen scheinbar gültigen Rang.

**Out-of-Scope:** Beweis historischer Ursachen allein anhand der Rangfolge.

---

### LH-FA-47 — Regularisierte inverse Signalrekonstruktion

**Beschreibung:** Das System muss aus einem beobachteten Signal x eine geschätzte Quelle s und Effektparameter mittels
Vorwärtsmodell F schätzen. Im Hypothesenmodus wird eine dokumentierte Zielfunktion J = E + λR·R + λC·C + λP·P verwendet:
E ist der normierte Rekonstruktionsfehler nach LH-QA-15, R die Quellenplausibilitätsstrafe, C die Komplexitätsstrafe
nach LH-FA-52 und P die Strafe für Abweichungen von weichen Parameterannahmen. Strafterme sind endlich, nichtnegativ
und dimensionslos; λ sind explizite nichtnegative Gewichte; Standardwerte für den Hypothesenmodus: λR=0,01, λC=0,001,
λP=0,01. Nullgewichte deaktivieren die zugehörigen weichen Strafen, nicht harte Vorgaben. J und jeder Term müssen
dieselbe Vergleichsdefinition für alle Kandidaten verwenden. Die Profile legen Berechnung und Normierung der einzelnen
Strafen offen; wenn keine weiche Präferenz definiert ist, trägt sie null bei. Harte Bedingungen dürfen nicht gegen
niedrigere Fehler eingetauscht werden. Die reine Fehleroptimierung nach LH-FA-37 bleibt als eigener Modus verfügbar.
Bei Synthesizer-Hypothesen werden auch die Klangerzeugungsstruktur, Modulationswege und Patchparameter als
Modellbestandteile bewertet (LH-FA-73–75); die Quellen-/Effektgrenzen dürfen nicht still geändert werden. Bei Stille
wird die Fehlerbehandlung aus LH-QA-15 verwendet. Weitere Zielfunktionen einschließlich probabilistischer Modelle sind
Soll; sie sind separat zu kennzeichnen.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine überparametrisierte Referenz mit einer einfacheren plausiblen Alternative, when
  regularisiert optimiert wird, then bleibt J nachvollziehbar und bei identischem E/R/P, geringerem C und positivem λC
  wird der numerische Score der einfacheren Alternative besser gemäß LH-QA-24; Gleichwertigkeit gemäß LH-QA-26 bleibt
  möglich.
- **Boundary:** Given Gewichte null, when optimiert wird, then entspricht J dem Rekonstruktionsfehler und harte Grenzen
  bleiben wirksam.
- **Negative:** Given negative Gewichte, nicht endliche Strafwerte oder verbotene Parameter, when bewertet wird, then
  wird der Schritt abgelehnt.

**Out-of-Scope:** Vorgabe eines bestimmten Optimierungsverfahrens oder garantierte globale Lösung.

---

### LH-FA-48 — Erkennung der Effektkettenreihenfolge

**Beschreibung:** Das System muss geordnete Effektketten als Kandidaten ausgeben und für verifizierbar unterscheidbare
Referenzen eine Reihenfolge schätzen. Pflichtbereich: null bis drei Effektstufen der zehn Modellfamilien aus LH-FA-44,
einschließlich wiederholter Typen; längere Ketten sind Soll bis zum konfigurierten Limit. Die Reihenfolge ist vom
trockenen Modell zum beobachteten Signal definiert. Bei kommutierenden, nahezu gleichwirkenden oder nicht untersuchten
Alternativen ist die Mehrdeutigkeit bzw. begrenzte Suchabdeckung auszuweisen; Reihenfolge darf nicht als gesichert
behauptet werden, wenn nicht unterscheidbar.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine unabhängige Referenz mit unterscheidbarer Zweierkette, when analysiert wird, then erscheint
  die richtige geordnete Kette in der bewerteten Kandidatenmenge gemäß LH-QA-25.
- **Boundary:** Given zwei vertauschbare lineare Effekte oder deaktivierte Effektstufen, when verglichen wird, then
  bleiben äquivalente Reihenfolgen unbestimmt statt künstlich eindeutig zu sein.
- **Negative:** Given eine Effektkette außerhalb des unterstützten Modellspektrums, when die Evidenz nicht ausreicht,
  then wird Modellabweichung oder unbestimmt gemeldet.

**Out-of-Scope:** Garantierte eindeutige Reihenfolge unbekannter oder äquivalenter Effektketten.

---

### LH-FA-49 — Gemeinsame Optimierung von Quelle und Effektkette

**Beschreibung:** Das System muss Quellparameter, Effektparameter und diskrete Struktur gemeinsam oder abwechselnd
verfeinern und dabei den Zusammenhang gegen dasselbe unveränderte Eingangssignal bewerten. Abhängige Parameter und
Mehrdeutigkeiten (z. B. Quellgain gegenüber Effektgain) sind auszuweisen. Akzeptierte Revisionen verbessern die aktive
Zielfunktion gemäß LH-QA-28; früher verworfene Schritte dürfen die Referenz nicht verändern.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine Mischung mit ungenauen Quell- und Effektstartwerten, when gemeinsam optimiert wird, then
  werden beide Parametergruppen aktualisiert und die Rekonstruktion gemäß LH-QA-28 verbessert.
- **Boundary:** Given eine Gain-Mehrdeutigkeit, when optimiert wird, then bleibt der nicht identifizierbare
  Einzelparameter unbestimmt oder wird explizit durch eine Annahme fixiert.
- **Negative:** Given eine Revision, die eine harte Bedingung verletzt, when bewertet wird, then bleibt der letzte
  gültige Zustand erhalten.

**Out-of-Scope:** Garantierte vollständige Trennung von Quelle und Effekt bei beliebiger Aufnahme.

---

### LH-FA-50 — Modellbasierte Rekonstruktion verlorener Signalanteile

**Beschreibung:** Das System muss bei Informationsverlust (z. B. Clipping, Bandbegrenzung, fehlende Samples oder
nichtinvertierbare Effekte) unter expliziten Annahmen plausible Schätzungen erzeugen können. Mindestumfang: harmonische
Clipping-Rekonstruktion und kurze bekannte Samplelücken; Nachhall, Verzerrung, Bandbegrenzung und Effektketten sind
zusätzlich als modellbasierte Rekonstruktionsfälle zu unterstützen, soweit ein geeignetes Modell vorliegt. Tatsächlich
beobachtete und geschätzte Bereiche bzw. Merkmale müssen getrennt dokumentiert werden (bei globaler Signaländerung gilt
die gesamte betroffene Ausgabe als modellbasiert). Original und Residuum bleiben zugänglich, keine erfundenen Anteile
als wiedergewonnene Fakten. Eine Schätzung bei unbestimmter Herkunft ist nur als ausdrücklich gewählte hypothetische
Ausgabe zulässig und ersetzt nicht das Schutzverhalten aus LH-FA-40/41.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine teilweise hart begrenzte harmonische Referenz, when Rekonstruktion mit zulässigem Modell
  aktiviert wird, then entsteht eine gekennzeichnete Schätzung gemäß LH-QA-29.
- **Boundary:** Given vollständig fehlende Evidenz oder mehrere plausible Fortsetzungen, when rekonstruiert wird, then
  bleibt die Eindeutigkeit unbestimmt; nur ausdrücklich angeforderte Alternativen werden ausgegeben.
- **Negative:** Given unzulässige Annahmen oder ungültige Lückenangaben, when rekonstruiert wird, then bleibt die Quelle
  unverändert und der Auftrag wird abgelehnt.

**Out-of-Scope:** Garantierte Wiedergewinnung verlorener Information oder Verwechslung von plausibler Schätzung mit
Original.

---

### LH-FA-51 — Adaptive Auswahl und Verfeinerung von Hypothesen

**Beschreibung:** Das System muss anhand neuer Analysebefunde oder Residuen Hypothesen ergänzen, Parameter verfeinern,
unplausible Kandidaten verwerfen und bessere Alternativen auswählen können. Entscheidungsgründe, Ursprung,
Elternrevision und verwendetes Profil sind zu protokollieren. Die beste gültige Hypothese und die nächsten bis zu vier
gültigen Alternativen werden auf Anfrage ausgegeben, sofern vorhanden; weitere ausgewertete Kandidaten sind im
Bewertungsprotokoll zugänglich. Änderungen sind innerhalb der gemeinsamen Ressourcenlimits gemäß LH-QA-27
durchzuführen.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine zunächst unvollständige Hypothese und einen weiteren belastbaren Effektbefund, when
  verfeinert wird, then entsteht ein nachvollziehbar bewerteter neuer Kandidat.
- **Boundary:** Given keine ausreichende Verbesserung oder ausgeschöpftes Budget, when verfeinert wird, then endet die
  Suche mit aktuellem besten gültigen Kandidaten und Abbruchstatus.
- **Negative:** Given ein Anpassungsvorschlag außerhalb harter Nutzervorgaben, when geprüft wird, then wird er verworfen
  und nicht stillschweigend umgesetzt.

**Out-of-Scope:** Autonome Änderung von Nutzergrenzen oder unbeschränkte Suchprozesse.

---

### LH-FA-52 — Bewertung der Modellkomplexität

**Beschreibung:** Das System muss Komplexität separat zum Rekonstruktionsfehler ausweisen. Als Mindestumfang werden
Anzahl aktiver Effektstufen, freier kontinuierlicher Parameter und aktiver Quellkomponenten erfasst. Eine dokumentierte
dimensionslose, nichtnegative Strafe C muss bei zusätzlich freien, sonst gleichwertigen Modellbestandteilen strikt
steigen. Standardwert C = Anzahl aktiver Effektstufen + 0,1 · Anzahl freier kontinuierlicher Parameter + 0,1 · Anzahl
aktiver Quellkomponenten; alternative Formeln sind explizit konfigurierbar. Fixierte Parameter sind als solche zu
kennzeichnen; neutrale Effektstufen dürfen nicht zur Erklärung künstlich benötigt werden. Gewichtung und Normalisierung
müssen unter vergleichbaren Kandidaten identisch sein; AIC/BIC oder probabilistische Modellwahl sind Soll für geeignete
statistische Modelle.

**Akzeptanzkriterien:**

- **Happy Path:** Given zwei Kandidaten mit derselben Vorhersage und unterschiedlicher Komplexität, when λC positiv und
  die anderen Teilwerte identisch sind, then erhält der einfachere Kandidat den besseren Score gemäß LH-QA-24.
- **Boundary:** Given identische Komplexitätswerte, when bewertet wird, then entscheidet die übrige Zielfunktion oder es
  wird Gleichwertigkeit gemeldet.
- **Negative:** Given inkonsistente Parameterzählung oder ungültige Komplexitätsgewichte, when bewertet wird, then wird
  der Kandidat als ungültig gekennzeichnet.

**Out-of-Scope:** Eine universelle Definition optimaler Modellkomplexität für alle Quellen.

---

### LH-FA-53 — Unsicherheits- und Sensitivitätsanalyse

**Beschreibung:** Das System muss für geschätzte Parameter und Kettenrangfolgen Mehrdeutigkeit, lokale Empfindlichkeit
gegenüber Parameter-/Profiländerung, relevante Alternativlösungen und Grenzen der Suchabdeckung ausweisen. Pflicht ist
eine reproduzierbare lokale Störungsanalyse mit dokumentierten Störgrößen und Scoreänderungen in mindestens zwei
zulässigen Richtungen, soweit der Parameterbereich dies erlaubt; feste Parameter werden als nicht variierbar markiert.
Nicht identifizierbare Parameter dürfen als Bereich oder unbestimmt ausgegeben werden. Konfidenz ist ohne separat
nachgewiesene Kalibrierung keine Wahrscheinlichkeit; statistische Intervalle sind Soll und müssen bei Lieferung Methode
und nominelle Abdeckung angeben.

**Akzeptanzkriterien:**

- **Happy Path:** Given einen empfindlichen identifizierbaren Parameter, when variiert wird, then werden die Störwerte
  und resultierenden Scoreänderungen gemäß LH-QA-26 ausgegeben.
- **Boundary:** Given annähernd gleichwertige Alternativen oder einen festen Parameter, when Unsicherheit bestimmt wird,
  then wird Mehrdeutigkeit bzw. fehlende Variierbarkeit markiert.
- **Negative:** Given eine unzulässige Störgröße oder ungültige Zielfunktion, when geprüft wird, then wird die Messung
  als nicht auswertbar gekennzeichnet.

**Out-of-Scope:** Garantierte statistische Kalibrierung heuristischer Konfidenzwerte.

---

### LH-FA-54 — Export und Wiederverwendung von Modellannahmen

**Beschreibung:** Das System muss Annahmenprofile und ausgewählte Hypothesen als versioniertes JSON exportieren und
importieren; YAML bleibt als Eingabekonfiguration gemäß LH-FA-09 zulässig. Modelle nach LH-FA-42 werden um Referenz
auf das vollständige Profil, Modellfamilien, Kettenreihenfolge, Gewichte, Grenzen, feste Parameter, Herkunft, Seeds,
Bewertungsprotokoll und Unsicherheitsstatus ergänzt. Relevante Profile sind vollständig einzubetten oder lokal eindeutig
mit Prüfsumme referenzierbar; keine versteckte Originalaufnahme- oder Netzabhängigkeit bei klassischen Modellen. Ein
Profil kann auf neue Eingaben angewandt werden, ohne deren Ergebnis vorwegzunehmen.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein gültiges exportiertes Profil und dieselbe Eingabe mit identischem Seed, when erneut
  analysiert wird, then sind Profil und fachliche Ergebnisse gemäß LH-QA-30 reproduzierbar.
- **Boundary:** Given importiertes Profil für eine andere Aufnahme, when analysiert wird, then werden Werte als Annahmen
  und nicht als bereits gemessene Fakten behandelt.
- **Negative:** Given inkompatible Version, fehlende Pflichtressource oder ungültige Prüfsumme, when importiert wird,
  then erfolgt ein kontrollierter Fehler ohne Codeausführung oder impliziten Download.

**Out-of-Scope:** Automatisches Vertrauen in fremde Modelle und externe Ressourcen.

---

### LH-FA-55 — Manuelle Vorgabe und Einschränkung von Hypothesen

**Beschreibung:** Nutzer müssen über Go-API, CLI und YAML Effektfamilien, Kettenreihenfolgen, Parametergrenzen, feste
Werte, Quellzahl, Modellgewichte und Suchbudgets vorgeben oder ausschließen können. Erzwungene Annahmen werden in der
Ausgabe von beobachteter Evidenz unterschieden. Harte Vorgaben gelten für sämtliche Suchschritte; weiche Vorgaben dürfen
begründet abweichen. Bei unvereinbaren harten Vorgaben ist ein Fehler statt stiller Lockerung auszugeben. Priorität nach
LH-FA-09; ein manuell erzwungenes Modell darf nicht als automatisch erkannt ausgegeben werden.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine feste Effektkette und fixierte Delay-Zeit, when analysiert wird, then bleiben Kette und
  Zeit konstant und freie Parameter werden bewertet.
- **Boundary:** Given eine vollständig feste Hypothese, when analysiert wird, then wird nur ihre Güte bewertet, nicht
  eine unabhängige Erkennung behauptet.
- **Negative:** Given widersprüchliche Ein-/Ausschlüsse, when konfiguriert wird, then wird der Auftrag vor der Suche
  abgelehnt.

**Out-of-Scope:** Zwang, Annahmen bei schlechter Modellgüte automatisch zu ändern.

---

### LH-FA-56 — Virtuell-analoge Synthese

**Beschreibung:** Das System muss analoge Synthesizer-Funktionsblöcke digital nachbilden: VCO/DCO-artige Oszillatoren,
VCF-artige Filter, VCA-artige Verstärkung, Rauschquellen, Hüllkurven und Modulation; subtraktive Synthese, PWM,
Oszillatorsynchronisation, Ringmodulation sowie kontrolliertes internes Feedback müssen kombinierbar sein. Analoge
Nichtidealitäten gemäß LH-FA-70 sind ausdrücklich aktivierbar/deaktivierbar.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein virtuell-analoges Oszillator-Filter-Verstärker-Patch, when es mit einem Notenereignis
  gerendert wird, then entstehen der erwartete Ton und zeitliche Pegelverlauf gemäß LH-QA-31/34.
- **Boundary:** Given deaktivierte Nichtidealitäten, when dieselbe Konfiguration erneut gerendert wird, then bleibt der
  idealisierte Klang reproduzierbar.
- **Negative:** Given ein unzulässiger Feedbackpfad, when ein Patch geladen wird, then wird er gemäß LH-FA-67
  kontrolliert abgelehnt.

**Out-of-Scope:** Physische analoge Hardware oder exakte Nachbildung eines bestimmten Herstellers.

---

### LH-FA-57 — Digitale Synthese

**Beschreibung:** Das System muss digitale Klangerzeugungsmodule eigenständig und kombiniert nutzen können: additive und
subtraktive Synthese, AM/FM/PM, Wavetable, Sampling, Granular-, Physical-Modeling-, Waveguide-, Modal-, Spektral-,
Vektor- und Waveshaping-Synthese. Der Umfang ergibt sich aus LH-FA-58–65 und LH-FA-77. Jedes Modul dokumentiert
Parameter, Signalraten, Betriebsarten und Ressourcenbedarf.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein Patch mit digitalem FM-Oszillator und Wavetable-Modul, when es gerendert wird, then liefern
  beide Quellen gültige Audiodaten.
- **Boundary:** Given nur ein Digitalmodul, when es aktiviert wird, then ist keine analoge Emulation Voraussetzung.
- **Negative:** Given einen unbekannten Modul- oder Algorithmustyp, when das Patch validiert wird, then folgt ein
  konkreter Fehler.

**Out-of-Scope:** Universalemulation sämtlicher kommerzieller digitaler Synthesizer.

---

### LH-FA-58 — Modulare Oszillatoren

**Beschreibung:** Oszillatoren müssen mindestens Sinus, Dreieck, Sägezahn, Rechteck/Puls, stufenlos einstellbare
Pulsweite und Rauschen erzeugen; Frequenz, Phase, Pegel, Stimmungsverhältnis, Detuning, Phase-Reset und Sync sind
dokumentiert steuerbar. Rauschen umfasst weiß, rosa und braun, mit Seed und definierter Bandbegrenzung. Ein Steuersignal
darf kein Audiosample außerhalb der vereinbarten zeitlichen Zuordnung erzeugen. VCO/DCO-artiges Verhalten ist als
Modelloption verfügbar. Frequenzen sind auf den zulässigen Bereich der Abtastrate begrenzt; Anti-Aliasing nach
LH-FA-71.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein Sinusoszillator mit 440 Hz und definierter Phase, when gerendert wird, then entspricht das
  Signal LH-QA-31.
- **Boundary:** Given eine Pulsweite am dokumentierten Grenzwert oder einen Phase-Reset, when gerendert wird, then ist
  das Verhalten definiert und reproduzierbar.
- **Negative:** Given ungültige Pulsweite, Frequenz oder nicht endliche Phase, when konfiguriert wird, then wird die
  Einstellung abgelehnt.

**Out-of-Scope:** Ungedokumentiertes Zufallsverhalten oder nicht bandbegrenzte Ausgabe als Qualitätsanspruch.

---

### LH-FA-59 — AM, FM, PM und Ringmodulation

**Beschreibung:** Das System muss Amplituden-, Frequenz-, Phasen- und Ringmodulation mit mindestens einem Träger und
einem Modulator sowie kaskadierbaren Operatoren unterstützen. AM-Tiefe, FM-Frequenzhub in Hz (Modulationsindex bei
periodischer Modulation = Hub/Modulationsfrequenz), PM-Index in Radiant, Frequenzverhältnisse und Phase sind getrennt
dokumentiert. Ringmodulation entspricht der Multiplikation bipolarer Signale; Audio-Rate- und niederfrequente Steuerung
sind möglich. FM und PM werden nicht pauschal als identisch angenommen.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine analytische Zweioszillator-Referenz, when AM/FM/PM/Ring gerendert wird, then stimmen
  Zeitverlauf und charakteristische Seitenbänder gemäß LH-QA-32.
- **Boundary:** Given Modulationsindex null oder eine konstante Modulationsquelle, when gerendert wird, then entspricht
  das Signal dem definierten unmodulierten bzw. konstant modulierten Fall.
- **Negative:** Given ungültige Modulationsparameter oder unzulässiges Operatorrouting, when validiert wird, then folgt
  eine kontrollierte Ablehnung.

**Out-of-Scope:** Exakte proprietäre Operatorarchitektur bestimmter Hardware.

---

### LH-FA-60 — Additive und subtraktive Synthese

**Beschreibung:** Das System muss mindestens 32 unabhängig parametrierbare harmonische oder inharmonische
Sinuskomponenten je Stimme mit Pegel, Frequenz und Phase summieren können. Subtraktive Synthese muss Oszillatoren und
Rauschen durch Filter und Verstärker mit zeitänderlichen Parametern formen können. Spektrale Komponenten oberhalb der
darstellbaren Bandbreite sind gemäß LH-FA-71 zu behandeln.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine bekannte Summe aus vier Sinusschwingungen und ein separates Filterpatch, when gerendert
  wird, then stimmen additive Rekonstruktion und Filterwirkung mit LH-QA-31/34 überein.
- **Boundary:** Given null aktive Teiltonkomponenten oder neutraler Filter, when gerendert wird, then entsteht Stille
  bzw. der dokumentierte unveränderte Signalweg.
- **Negative:** Given zu viele Komponenten für das gewählte Ressourcenlimit, when das Patch aktiviert wird, then erfolgt
  ein Fehler oder eine ausdrücklich gemeldete Begrenzung ohne stille Änderung.

**Out-of-Scope:** Garantierte Rekonstruktion jedes Klanges mit endlich vielen harmonischen Komponenten.

---

### LH-FA-61 — Wavetable-Synthese

**Beschreibung:** Das System muss benutzerbereitgestellte oder synthetische periodische Wellentabellen laden, zwischen
Tabellenpositionen und Samples interpolieren und die Position zeitvariabel modulieren. Mindestprofil: 1–64 Tabellen mit
gleicher Länge von je 256–4096 Samples, Mono; Mehrkanal-Tabellen sind Soll. Tabellenprofil, Interpolation,
Frequenzbereich und Bandbegrenzung sind dokumentiert.

**Akzeptanzkriterien:**

- **Happy Path:** Given zwei bekannte kompatible Tabellen, when die Tabellenposition zwischen ihnen verändert wird, then
  entsteht der definierte interpolierte Verlauf gemäß LH-QA-33.
- **Boundary:** Given eine einzelne Tabelle oder die letzte Tabellenposition, when gerendert wird, then erfolgt ein
  definierter Zugriff ohne Überschreiten der Grenzen.
- **Negative:** Given leere, inkonsistente oder nicht endliche Tabellendaten, when geladen wird, then folgt ein klarer
  Fehler.

**Out-of-Scope:** Import beliebiger proprietärer Preset-/Tabellenformate.

---

### LH-FA-62 — Sample-basierte und granulare Synthese

**Beschreibung:** Das System muss autorisierte lokale Audiosamples gemäß LH-FA-26 laden, transponieren, Start/Ende und
Loopbereich einstellen sowie Hüllkurven anwenden. Granularsynthese muss Sampleposition, Korngröße, Dichte, Überlappung,
Fenster, Pitch und reproduzierbare Zufallsvariation steuern. Pflichtbereich Korngröße 5–200 ms und 1–50 Körner/s je
Stimme im Rahmen der Ressourcenlimits; gepufferte Samples dürfen den Gesamtauftragsspeicher nicht überschreiten.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine synthetische Sampledatei und feste Grain-Parameter, when gerendert wird, then entsprechen
  Dauer und deterministische Grainereignisse LH-QA-33.
- **Boundary:** Given Loop am letzten Frame oder Grain nahe Sampleende, when gerendert wird, then wird das dokumentierte
  Begrenzungs-/Loopverhalten angewandt.
- **Negative:** Given unzulässigen Loopbereich oder fehlende Sampledatei, when das Patch geladen wird, then wird es ohne
  impliziten Download abgelehnt.

**Out-of-Scope:** Mitlieferung geschützter Samplebibliotheken oder vollständige Sampler-DAW.

---

### LH-FA-63 — Physical Modeling, Waveguide- und Modalsynthese

**Beschreibung:** Das System muss mindestens ein parametrisches Modell einer angeregten Saite, einer Luftsäule und eines
gedämpften Modalresonators anbieten. Anregung, Grundfrequenz bzw. Eigenfrequenzen, Dämpfung, Abklingzeit und Kopplung
sind dokumentiert konfigurierbar; Mindestens ein digitales Waveguide-Modell muss für Saite und Luftsäule verfügbar sein;
andere physikalische Modellierungen sind zusätzlich zulässig. Keine Gleichsetzung einer Modellfamilie mit einer
eindeutigen Instrumentenidentität.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein definiertes Saitenmodell und ein unabhängiges Modalreferenzsignal, when synthetisiert wird,
  then treffen Resonanzfrequenz und Abklinggrenzen LH-QA-35.
- **Boundary:** Given starke gültige Dämpfung oder Nullanregung, when gerendert wird, then bleibt das Signal endlich und
  klingt entsprechend ab bzw. ist stumm.
- **Negative:** Given unphysikalische Laufzeit, Resonanz- oder Kopplungsparameter, when validiert wird, then wird der
  Auftrag abgelehnt.

**Out-of-Scope:** Universelle physikalische Simulation jedes Instruments oder akustischen Raums.

---

### LH-FA-64 — Modulare Filter und Resonatoren

**Beschreibung:** Das System muss Tiefpass, Hochpass, Bandpass, Bandsperre/Notch, Allpass, Ladder-artigen und
State-Variable-Filter sowie Resonatorbank anbieten. Grenz-/Mittenfrequenz, Güte/Resonanz, Pegel und Modulation sind
steuerbar. Ladder-Verhalten und nichtlineare oder selbstoszillierende Betriebsarten sind ausdrücklich gekennzeichnet;
lineare Referenzprofile werden getrennt von Sättigungsmodellen geprüft. Die detaillierten Filterfamilien, Ordnungen,
Parameterverläufe und Topologien nach LH-FA-78–86 ergänzen diesen Mindestumfang; inverse Filteranalyse siehe
LH-FA-87–89.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein lineares Filterprofil und definierte Mehrtonreferenz, when gefiltert wird, then entspricht
  der Frequenzgang LH-QA-34.
- **Boundary:** Given maximal zulässige Resonanz oder kontrollierte Selbstoszillation, when gerendert wird, then bleiben
  Werte endlich und begrenzt gemäß LH-QA-37.
- **Negative:** Given Frequenz außerhalb zulässiger Bandbreite, negative Güte oder unzulässige Rückkopplung, when
  validiert wird, then wird die Einstellung kontrolliert abgelehnt.

**Out-of-Scope:** Authentizitätsgarantie für konkrete historische Filterschaltungen.

---

### LH-FA-65 — Hüllkurven und Modulationsgeneratoren

**Beschreibung:** Das System muss ADSR, frei definierbare mehrstufige Hüllkurven, LFO mit Sinus/Dreieck/Säge/Puls,
Step-Sequencer sowie Sample-and-Hold und Seed-gesteuerte Zufallsmodulation bereitstellen. Trigger, Retrigger, Gate,
Note-off, Phase, Tempo-/Zeitbezug, Loop und Freigabe sind dokumentiert. Pflicht: Hüllkurvenzeiten 0–10 s (Sustain-Pegel
0–1) und LFO-Frequenz 0,01–20 Hz; Audiomodulation siehe LH-FA-59.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein Note-on/Note-off-Paar und bekannte ADSR-Zeiten, when gerendert wird, then liegen Pegel und
  Zeitpunkte innerhalb LH-QA-36.
- **Boundary:** Given Attack null oder erneuter Trigger während Release, when ausgelöst wird, then gilt die
  dokumentierte definierte Triggersemantik ohne NaN/Inf.
- **Negative:** Given negative Zeit, nicht endliche Werte oder nicht monoton geordnete Sequenzpositionen, when geladen
  wird, then folgt ein Fehler.

**Out-of-Scope:** Vollständiger mehrspuriger Musiksequencer.

---

### LH-FA-66 — Modulationsmatrix

**Beschreibung:** Das System muss mindestens 32 Modulationsverbindungen je Patch mit mehreren Quellen und Zielen,
Amount, Polarität, Skalierung, Offset und dokumentierter Kombination mehrerer Beiträge unterstützen. Audio- und
Steuerraten sowie Parameterbereiche sind explizit; insbesondere müssen die Steuersignale einen definierten
Abtastzeitbezug und eine definierte Aktualisierungsrate besitzen; notwendige Umrechnung oder Begrenzung ist
dokumentiert. Mindestens Pitch, Pulse Width, Filter-Cutoff/Resonanz, Pegel, Wavetable-Position und Effektparameter
müssen modulierbar sein, soweit das betreffende Modul vorhanden ist.

**Akzeptanzkriterien:**

- **Happy Path:** Given zwei Beiträge auf denselben Parameter, when diese gleichzeitig aktiv werden, then ergibt sich
  die dokumentierte Kombination gemäß LH-QA-36.
- **Boundary:** Given Modulationsstärke null, when gerendert wird, then bleibt der Basisparameter unverändert.
- **Negative:** Given nicht existierende Ziel-ID, inkompatible Einheit oder ungültiger Wert, when die Matrix validiert
  wird, then folgt ein konkreter Fehler.

**Out-of-Scope:** Undokumentierte Umrechnung dimensionsfremder Steuersignale.

---

### LH-FA-67 — Frei konfigurierbares Signalrouting

**Beschreibung:** Das System muss modular verknüpfbare Audio- und Steuerports, Split/Mix, Mixer, Gain, serielle und
parallele Wege sowie interne Feedbackpfade unterstützen. Porttypen, Kanalzahl und Rate müssen kompatibel sein oder
explizit konvertiert werden. Unverzögerte Zyklen im frei konfigurierbaren Modulgraphen sind abzulehnen; ausdrücklich
deklarierte Feedbackpfade benötigen eine kausale Verzögerung von mindestens einem Verarbeitungssample, dokumentierte
Grenzen und Stabilitätskontrolle. Modulinterne implizite Filtermodelle sind zulässig, wenn sie diese Stabilität nach
außen gewährleisten. Signalrouting erhält klare Ausführungs- und Zeitreferenz, keine ungewollte physische Rückführung.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein Patch mit zwei parallelen Signalwegen und einem gültigen verzögerten Feedbackpfad, when
  gerendert wird, then sind Mixergebnis und Latenz nachvollziehbar und die Ausgabe bleibt begrenzt.
- **Boundary:** Given ein unverbundener optionaler Port oder ein Feedbackgain null, when verarbeitet wird, then gilt der
  dokumentierte neutrale Zustand.
- **Negative:** Given ein algebraischer Graphzyklus oder inkompatible Porttypen ohne Konverter, when validiert wird,
  then wird das Patch vor Verarbeitung abgelehnt.

**Out-of-Scope:** Physisches Audiofeedback, beliebige ausführbare Module oder unbegrenzte Rückkopplung.

---

### LH-FA-68 — Polyphone Stimmenverwaltung

**Beschreibung:** Das System muss mindestens 16 gleichzeitig aktive Stimmen im Referenzpatch gemäß LH-QA-38
unterstützen; Mono-/Legato- und Poly-Modus, Voice-ID, Note-on/off, Retrigger, Sustain und release-fähige Stimmen mit
deterministischer Zuordnung sind erforderlich. Bei Kapazitätsgrenze ist eine dokumentierte Voice-Stealing- oder
Ablehnungsstrategie mit Ereignismeldung erforderlich. Mehrere gleiche Noten müssen über Ereigniszuordnung korrekt enden.
Analyse-Polyphonie nach LH-FA-05 bleibt unabhängig bei ihrem bisherigen Abnahmeumfang; bei gleichzeitiger Synthese und
Erkennung gelten die jeweils deklarierten Betriebsprofile, keine ungeprüfte summierte Echtzeitgarantie.

**Akzeptanzkriterien:**

- **Happy Path:** Given 16 überlappende Noten im Referenzpatch, when verarbeitet wird, then sind alle Stimmen korrekt
  zugeordnet und keine geht still verloren.
- **Boundary:** Given eine 17. Note bei belegter Kapazität, when sie ausgelöst wird, then greift die konfigurierte
  Überlaststrategie deterministisch.
- **Negative:** Given ungültige Notennummer oder unzuordenbares Note-off, when verarbeitet wird, then wird es
  kontrolliert gemeldet; keine hängenbleibende Stimme.

**Out-of-Scope:** Unbegrenzte Polyphonie und garantierte 16 Stimmen für jedes beliebig komplexe Patch.

---

### LH-FA-69 — MIDI-Steuerung und Parameterautomation

**Beschreibung:** Das System muss zeitgestempelte MIDI-1.0-Ereignisse verarbeiten: Note-on/off, Velocity, Pitch Bend, CC
einschließlich Modulation/Sustain, Channel Pressure, All Notes Off und All Sound Off. MIDI-Kanal 1–16, A4=440 Hz als
Standard und konfigurierbare Stimmung; SMF-Eingabe und lokale Live-MIDI-Eingabe unter Linux (ALSA, Full) sind Pflicht
für Synthese; MIDI-Referenzimport für reine Analyse behält seine bisherige Soll-Priorität. MIDI-Ereignisse und
Parameterautomation verwenden nach Aufnahme bzw. Dateiimport denselben dokumentierten Samplezeitbezug;
Parameterautomation ist auf Samplezeit bezogen mit dokumentierten Sprung-/Interpolationsregeln. MIDI-Ausgabe siehe
LH-FA-13; weitere Live-Ausgabe und MIDI 2.0 sind Soll.

**Akzeptanzkriterien:**

- **Happy Path:** Given zeitgestempelte MIDI-Noten, CC und Pitch Bend, when ein Patch gerendert wird, then entsprechen
  Trigger und Steuerverlauf LH-QA-39.
- **Boundary:** Given gleichzeitige Events oder Note-on mit Velocity null, when verarbeitet wird, then gilt
  dokumentierte Reihenfolge bzw. MIDI-Note-off-Semantik.
- **Negative:** Given ungültiges MIDI-Ereignis, verlorenes Gerät oder ungültigen Zielparameter, when verarbeitet wird,
  then wird der Fehler gemeldet und es bleiben keine unbeabsichtigt gehaltenen Stimmen.

**Out-of-Scope:** Vollständige General-MIDI-Instrumentenbank und proprietäre MIDI-Erweiterungen.

---

### LH-FA-70 — Modellierung analoger Nichtidealitäten

**Beschreibung:** Das System muss konfigurierbare Oszillatordrift, Detuning, Bauteiltoleranzen, analoge Rauschanteile,
Sättigung, nichtlineare Filter und kontrollierte Feedback-/Selbstoszillationseffekte nachbilden. Nichtidealitäten sind
getrennt aktivierbar, mit Bereich und Seed dokumentiert; statistische Modelle werden anhand definierter Verteilungen und
Spektren bewertet, nicht als exakte Hardwarekopie.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein idealer Oszillator und ein Profil mit Drift und Sättigung, when beide gerendert werden, then
  unterscheiden sie sich entsprechend den Profilparametern und LH-QA-35/37.
- **Boundary:** Given alle Nichtidealitäten deaktiviert, when erneut gerendert wird, then entspricht das Ergebnis dem
  klassischen idealisierten Modell.
- **Negative:** Given unzulässige Toleranz, instabile Rückkopplung oder nicht endliche Kennlinienparameter, when
  konfiguriert wird, then wird das Patch kontrolliert abgelehnt.

**Out-of-Scope:** Exakte Emulation fabrikatspezifischer Analogschaltungen ohne Referenzdaten.

---

### LH-FA-71 — Oversampling und Anti-Aliasing

**Beschreibung:** Das System muss Aliasing bei bandbegrenzten Oszillatoren, schnellen Modulationen und nichtlinearen
Modulen kontrollieren; Oversampling 1×/2×/4×/8× ist konfigurierbar, mit dokumentierter Filterung, Latenz und
Ressourcenwirkung. Andere Bandbegrenzungsverfahren sind zulässig. Keine ungemeldete Zeitverschiebung bei Rückführung in
die Residualanalyse; interne und externe Abtastrate müssen eindeutig sein.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein stark obertonhaltiges Referenzpatch, when es im dokumentierten Qualitätsmodus gerendert
  wird, then wird die Grenze gemäß LH-QA-40 eingehalten.
- **Boundary:** Given Frequenzen nahe Nyquist oder Wechsel des Oversamplingfaktors zwischen Aufträgen, when gerendert
  wird, then werden die Bandbreiten- und Latenzgrenzen gewahrt und korrekt gemeldet.
- **Negative:** Given einen nicht unterstützten Faktor oder ungültige interne Rate, when konfiguriert wird, then folgt
  ein Fehler vor Verarbeitung.

**Out-of-Scope:** Garantierte aliasfreie nichtlineare Synthese bei beliebigen Parametern oder unbegrenzter interner
Rate.

---

### LH-FA-72 — Synthesizer-Presets und Patch-Import/-Export

**Beschreibung:** Das System muss Patches und Presets als versioniertes JSON speichern, laden und reproduzierbar
rendern. Enthalten sind Modulversionen, IDs, Ports/Graph, Modulationsmatrix, Stimmenregeln, Stimmung, Zeitbezug,
Ressourcenreferenzen mit Prüfsumme, Seed, Standardwerte, aktive Nichtidealitäten und Oversampling. Patch beschreibt
einen Klang; Noten-/Automationssequenz ist separat oder explizit eingebettet. Parameter-/Modellprofile nach LH-FA-42/54
bleiben kompatibel verknüpfbar.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein zusammengesetztes Patch, when exportiert, importiert und mit demselben Ereignisstrom
  gerendert wird, then entspricht das Ergebnis LH-QA-41.
- **Boundary:** Given ein fehlendes rein optionales Modul oder eine neuere kompatible Version, when geladen wird, then
  wird der dokumentierte Migrations-/Optionalitätsstatus ausgewiesen.
- **Negative:** Given defekte Referenz, inkompatible Version, unerlaubte Ressource oder ausführbarer Inhalt, when
  geladen wird, then wird das Patch ohne Netzabruf/Codeausführung abgelehnt.

**Out-of-Scope:** Vollständige importkompatible Presetbank jedes Herstellers.

---

### LH-FA-73 — Automatische Erkennung von Syntheseverfahren

**Beschreibung:** Das System muss Klangsignale auf Kandidaten für die unterstützten Synthesefamilien untersuchen und sie
mit Konfidenz, Evidenz, Zeitbezug und alternativen Familien ausgeben. Mehrfachlabels bei Hybridverfahren sind möglich;
überlappende Formen wie Sinus/additive Ein-Komponente oder FM/PM mit äquivalenter Parametrisierung dürfen nicht
künstlich eindeutig klassifiziert werden. Unbekannte Familien und natürliche Klangquellen sind Negativ- bzw.
Unbestimmt-Fälle.

**Akzeptanzkriterien:**

- **Happy Path:** Given unabhängige identifizierbare Synthesereferenzen, when klassifiziert wird, then erfüllt die
  Familienerkennung LH-QA-42.
- **Boundary:** Given ein Signal, das mit unterschiedlichen Syntheseverfahren identisch erzeugbar ist, when analysiert
  wird, then bleiben die Alternativen ausgewiesen.
- **Negative:** Given Stille oder eine nicht unterstützte Klangquelle, when analysiert wird, then wird keine konkrete
  Familie ohne belastbare Evidenz behauptet.

**Out-of-Scope:** Eindeutiger Nachweis eines historisch verwendeten Synthesizers allein aus Audio.

---

### LH-FA-74 — Automatische Synthesizer-Parameterrekonstruktion

**Beschreibung:** Das System muss aus identifizierbaren Referenzen Parameter geeigneter Synthesemodelle schätzen:
Oszillatorfrequenz, Phase soweit messbar, Pegel, Wellenform, Pulsweite, Träger-/Modulatorparameter, Hüllkurven,
Filterfrequenz/Güte, Modulationsrate und -tiefe. Bei anderen Modellfamilien müssen zumindest dokumentierte
modellbezogene relevante Parameter schätzbar oder explizit als nicht identifizierbar ausgewiesen sein. Schätzung und
feste Annahme sind getrennt auszugeben.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine definierte AM/FM-, PWM- oder Filter-/ADSR-Referenz, when geschätzt wird, then werden die
  identifizierbaren Parameter gemäß LH-QA-43 rekonstruiert.
- **Boundary:** Given mehrere Parameterkombinationen mit gleicher Wirkung, when geschätzt wird, then bleiben
  Einzelparameter als unbestimmt oder angenommen gekennzeichnet.
- **Negative:** Given fehlende ausreichende Beobachtung oder inkompatibles Modell, when geschätzt wird, then werden
  keine präzisen Werte erfunden.

**Out-of-Scope:** Vollständige sichere Rückgewinnung jedes Parameters eines beliebigen unbekannten Patches.

---

### LH-FA-75 — Hypothesenbasierte Rekonstruktion von Synthesizer-Patches

**Beschreibung:** Das System muss aus Audio über LH-FA-44–55 konkurrierende strukturierte Synthesizer-Patchhypothesen
erzeugen, rendern, optimieren und bewerten. Dazu zählen Oszillatoren/Operatoren, Modulationswege, Filter, Hüllkurven,
Effekte und Quellenereignisse. Standard-Suchraum: bis vier klangerzeugende/filtrierende Module (Steuergeneratoren und
Mixer separat bis vier), höchstens acht Stimmen bei der inversen Referenzanalyse, bis zu drei nachgelagerte
Effektstufen; größere Patches sind explizit konfigurierbar. Patch, Ereignisschätzung, Score, Residuum, Unsicherheit und
Abdeckungsstatus sind verfügbar. Filterhypothesen aus LH-FA-87–89 dürfen in die Patchsuche eingehen; die
Ressourcengrenzen gelten pro Auftrag gemeinsam für alle darin verschachtelten Suchschritte. Die reine Klangähnlichkeit
darf nicht als Nachweis der ursprünglichen Struktur gelten.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine identifizierbare Referenz mit unbekanntem klassischem Patch, when invers synthetisiert
  wird, then entsteht mindestens eine renderbare Hypothese gemäß LH-QA-44.
- **Boundary:** Given zwei klanglich gleichwertige Patchstrukturen, when bewertet wird, then bleiben beide als
  Alternativen bzw. unbestimmt markiert.
- **Negative:** Given ausgeschöpftes Suchbudget oder fehlende Ressource, when rekonstruiert wird, then bleiben letzter
  gültiger Zustand, Abbruchgrund und unvollständiger Status erhalten.

**Out-of-Scope:** Garantierte Wiedergewinnung einer proprietären Original-Patchdatei oder unbegrenzte Topologiesuche.

---

### LH-FA-76 — Hybride Kombination verschiedener Syntheseverfahren

**Beschreibung:** Das System muss virtuell-analoge, digitale und physikalische Klangerzeugung, Modulatoren und Effekte
in einem Patch frei kombinieren können. Module dürfen je Stimme oder global angeordnet sein; gemeinsame Zeitachse,
definierte Ratenkonvertierung, Ausrichtung, Stimmenisolation und Ressourcengrenzen gelten für die gesamte Konfiguration.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein Patch aus Wavetable, FM-Operator und Ladder-artigem Filter mit gemeinsamem LFO, when es
  polyphon gerendert wird, then entstehen gültige ausgerichtete Signale mit unabhängig steuerbaren Modulen.
- **Boundary:** Given nur einen aktiven Zweig bei sonst gültigem Hybridpatch, when gerendert wird, then entsteht dessen
  definierte Ausgabe ohne zusätzlichen Klang.
- **Negative:** Given unvereinbare Raten oder unzulässige Ressourcenkombination, when validiert wird, then wird das
  Patch abgewiesen.

**Out-of-Scope:** Automatische Interoperabilität mit beliebigen externen Synthesizer-Plugins.

---

### LH-FA-77 — Spektral-, Vektor- und Waveshaping-Synthese

**Beschreibung:** Das System muss spektrale Klangerzeugung aus expliziten Frequenz-/Amplituden-/Phasenkomponenten oder
zeitabhängigen Spektralframes, Vektorsynthese mit mindestens vier überblendbaren Quellen und Waveshaping mit mindestens
linearer, harter/weicher Clipping- und glatter Sättigungskennlinie anbieten. Gewichte, Normalisierung und zeitlicher
Verlauf sind definiert; Phasenunsicherheit bei Spektralframes wird explizit ausgewiesen.

**Akzeptanzkriterien:**

- **Happy Path:** Given bekannte Spektralkomponenten, vier Quellen mit normierten Gewichten und analytische Kennlinie,
  when gerendert wird, then erfüllen alle drei Module LH-QA-33/35.
- **Boundary:** Given ein Vektor-Eckpunkt oder eine lineare Waveshaping-Kennlinie, when gerendert wird, then entsteht
  die gewählte Quelle bzw. die definierte unveränderte Ausgabe.
- **Negative:** Given nicht endliche Spektralwerte, ungültige Gewichte oder unbekannte Kennlinie, when geladen wird,
  then erfolgt ein kontrollierter Fehler.

**Out-of-Scope:** Garantiert phasengenaue Synthese aus einem reinen Betragsspektrum ohne zusätzliche Information.

---

### LH-FA-78 — RC-Filtermodelle erster Ordnung

**Beschreibung:** Das System muss digitale Modelle passiver RC-Tief- und Hochpässe erster Ordnung als eigenständige
Filter anbieten. Das lineare Referenzprofil definiert die Grenzfrequenz am −3-dB-Punkt relativ zum Durchlasspegel, einen
Pol bzw. die zugehörige Hochpass-Nullstelle, die Zeitkonstante τ = 1/(2πfc) im analogen Prototyp und den nominalen
asymptotischen Betragsslope von 6 dB/Oktave. Die digitale Abbildung und ihr gültiger Frequenzbereich sind dokumentiert;
die analoge Asymptote ist keine Zusage konstanter Flankensteilheit über das gesamte digitale Band. Cutoff, Verstärkung,
Anfangszustand und Kanalzuordnung sind konfigurierbar.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein RC-Tiefpass- oder Hochpassprofil mit bekanntem Cutoff, when ein Impuls und Mehrtonsignal
  verarbeitet werden, then entsprechen Frequenz- und Zeitverhalten LH-QA-45.
- **Boundary:** Given ein initial geladener Filterzustand oder Cutoff am zulässigen Rand, when verarbeitet wird, then
  bleibt der Verlauf definiert und reproduzierbar.
- **Negative:** Given ein nicht positiver Cutoff oder eine für die Ausgaberate unzulässige Frequenz, when konfiguriert
  wird, then wird der Auftrag mit konkretem Fehler abgelehnt.

**Out-of-Scope:** Simulation konkreter physischer Widerstände, Kondensatoren und Schaltungen als zwingender
Lieferumfang.

---

### LH-FA-79 — Filter zweiter bis vierter Ordnung und Flankensteilheit

**Beschreibung:** Das System muss Tief- und Hochpassmodelle der Ordnungen zwei, drei und vier mit nominalen
asymptotischen Flanken von 12, 18 bzw. 24 dB/Oktave anbieten. Mindestens ein monotones, eindeutig spezifiziertes
lineares Prototypprofil je Ordnung und Richtung sowie steuerbare Resonanzprofile für geeignete Modelle sind Pflicht.
Ordnungszahl, tatsächliche Pole/Nullstellen des gewählten Profils, Cutoff-Definition, Resonanz und Durchlassgain sind
unterscheidbar. Bei Resonanz oder Kaskaden ist die Gesamtgrenzfrequenz nicht ungeprüft gleich der Cutoff-Frequenz einer
Einzelstufe zu setzen.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein festes Tiefpassprofil vierter Ordnung, when sein Frequenzgang gemessen wird, then gelten die
  Profil- und Flankentoleranzen aus LH-QA-45.
- **Boundary:** Given eine Kaskade mehrerer erster Ordnung oder identische Pole, when sie konfiguriert wird, then wird
  die resultierende Gesamtantwort korrekt ausgewiesen.
- **Negative:** Given eine nicht unterstützte Ordnung oder instabile lineare Konfiguration, when validiert wird, then
  erfolgt ein kontrollierter Fehler.

**Out-of-Scope:** Versprechen einer konstanten Flanke bis Nyquist oder einer beliebigen Analogfilterordnung.

---

### LH-FA-80 — Transistor-Ladder-Filter (Moog-artig)

**Beschreibung:** Das System muss ein generisches vierstufiges virtuell-analoges Transistor-Ladder-Tiefpassmodell mit
steuerbarer Grenzfrequenz, Resonanzrückkopplung, Drive und sättigender Kennlinie bereitstellen. Es unterstützt ein
definiertes Kleinsignal-Referenzprofil und einen nichtlinearen Betriebsbereich. Die Bezeichnung Moog-artig beschreibt
ein Modellprinzip, keine authentische Geräteemulation. Pegelabhängige Antwort, Dynamik, ggf. Oversampling und Latenz
werden ausgewiesen.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein dokumentiertes Ladder-Profil mit mehreren Eingangspegeln, when gerendert wird, then
  entsprechen Kleinsignalgang und nichtlineares Verhalten LH-QA-34/46.
- **Boundary:** Given erhöhte zulässige Resonanz bis zur explizit vorgesehenen Selbstoszillation, when verarbeitet wird,
  then gelten die Schutzgrenzen LH-FA-84.
- **Negative:** Given ungültige Drive- oder Resonanzparameter, when validiert wird, then folgt eine kontrollierte
  Ablehnung.

**Out-of-Scope:** Garantierte originalgetreue Nachbildung eines bestimmten Synthesizers oder Schaltungsrevision.

---

### LH-FA-81 — Dioden-Ladder-Filter

**Beschreibung:** Das System muss ein eigenständiges virtuell-analoges Dioden-Ladder-Filtermodell mit gekoppelten
Filterstufen, Cutoff, Resonanz, Drive und dokumentierter diodenartiger Nichtlinearität bereitstellen. Ein generisches
Transistor-Ladder-Preset mit neuem Label allein genügt nicht; die gewählte Modellreferenz und die charakteristische
Antwort unter definierten Anregungen müssen prüfbar sein.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein unabhängiges Dioden-Ladder-Referenzprofil, when eine definierte Pegelreihe verarbeitet wird,
  then entspricht die Antwort LH-QA-46.
- **Boundary:** Given eine niedrige Eingangsamplitude, when verarbeitet wird, then nähert sich das Verhalten dem
  vorgesehenen Kleinsignalprofil.
- **Negative:** Given eine außerhalb des Profilbereichs liegende Verstärkung oder instabile Rückkopplung, when der
  Auftrag beginnt, then wird er kontrolliert abgewiesen.

**Out-of-Scope:** Genauigkeit gegenüber einer undokumentierten historischen Dioden-Schaltung.

---

### LH-FA-82 — OTA-Filtermodelle

**Beschreibung:** Das System muss ein generisches OTA-artiges spannungsgesteuertes Filtermodell mit mindestens zwei
Polstufen, Cutoff-Modulation, Resonanz und dokumentiertem pegelabhängigem Verhalten bereitstellen; mindestens ein
Tiefpassprofil sowie eine zusätzliche kaskadierte 24-dB/Oktave-Konfiguration sind Pflicht. Der lineare Kleinsignalmodus
und der nichtlineare Modus haben eigene Referenzprofile.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein OTA-Referenzprofil und definierte Steuerwerte, when verarbeitet wird, then entsprechen
  Frequenzantwort und dynamisches Verhalten den LH-QA-46 und LH-QA-49.
- **Boundary:** Given deaktivierte Nichtlinearität im linearen Profil, when verarbeitet wird, then gelten die linearen
  Messgrenzen.
- **Negative:** Given unzulässige Transkonduktanz-/Cutoff-Steuerwerte oder negative Güte, when validiert wird, then wird
  die Konfiguration abgelehnt.

**Out-of-Scope:** Transistor- oder Chip-Level-Simulation konkreter OTA-Bauteile.

---

### LH-FA-83 — Kaskadierte und multimodale Filter

**Beschreibung:** Das System muss bestehende lineare bzw. nichtlineare Filter als Kaskaden verbinden und mindestens LP,
HP, BP, Notch und Allpass als separat wählbare Modi bereitstellen; ein Multimode-Filter muss gleichzeitig mindestens
LP-, HP- und BP-Ausgänge aus einem dokumentierten gemeinsamen oder äquivalenten Zustandsmodell liefern. Gewählte Modi,
Ausgangsskalierung, Resonanzdefinition und Übergangsverhalten sind eindeutig; ein stufenloses Morphing zwischen
kompatiblen Modi ist Soll.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein Multimode-Patch mit getrennten LP/HP/BP-Ausgängen, when angeregt wird, then entsprechen die
  Ausgänge ihren Referenzprofilen gemäß LH-QA-47.
- **Boundary:** Given Umschaltung eines Modus während aktiver Verarbeitung, when der Moduswechsel erfolgt, then gilt die
  dokumentierte Zustands-/Übergangsregel und es entsteht kein ungültiger Samplewert.
- **Negative:** Given ein nicht verfügbarer Modus oder inkompatible Ausgangskombination, when validiert wird, then folgt
  ein konkreter Fehler.

**Out-of-Scope:** Beliebige Summierbarkeit widersprüchlicher Phasen-/Gainprofile oder universal verlustfreie
Modusübergänge.

---

### LH-FA-84 — Resonanz und kontrollierte Filter-Selbstoszillation

**Beschreibung:** Das System muss Resonanz im linear stabilen Bereich und eine ausdrücklich aktivierbare
Selbstoszillationsbetriebsart mindestens für das Transistor-Ladder- und ein weiteres Ladder-/OTA-/State-Variable-Modell
unterstützen. Die Selbstoszillation muss aus einer definierten internen oder externen Startanregung entstehen und mit
dokumentiertem Frequenz-/Pegelverhalten sowie begrenztem Zustand bestehen. Selbstoszillation ist keine unbeschränkte
externe Rückkopplung; Schutzgrenzen LH-QA-37 gelten. Im normalen linearen Nullzustand ohne Eingang darf kein
unbeabsichtigtes Dauersignal entstehen.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein gültiges Selbstoszillationsprofil und definierte Startanregung, when gerendert wird, then
  bleibt die Oszillation innerhalb LH-QA-48.
- **Boundary:** Given deaktivierte Selbstoszillation und stummer Eingang aus Nullzustand, when gerendert wird, then ist
  der Ausgang innerhalb der Stille-Toleranz stumm.
- **Negative:** Given instabile Parameter, übergroße Zustände oder nicht endliche Werte, when erkannt wird, then wird
  der Auftrag kontrolliert beendet oder eine explizit konfigurierte Schutzbegrenzung gemeldet.

**Out-of-Scope:** Akustische Rückführung an Lautsprecher oder allgemeine Stabilitätsgarantie bei beliebigem Feedback.

---

### LH-FA-85 — Filter-Keytracking und Filterhüllkurven

**Beschreibung:** Das System muss Cutoff an Notenhöhe, Velocity, ADSR, frei definierbare mehrstufige Filterhüllkurven,
LFO und weitere Matrixquellen koppeln können. Keytracking wird als Faktor k in Oktaven Filterfrequenz je Oktave
Notenhöhe angegeben, Standardreferenz MIDI-Note 69: f_key = f_ref·2^(k·(n−69)/12); k=0 bedeutet kein Tracking, k=1 eine
Oktave pro Oktave, Pflichtbereich −1 bis +2. Modulationsbeiträge werden in dokumentierter
Einheit/Verknüpfungsreihenfolge (mindestens logarithmisch/semitonbezogen für Cutoff) angewandt und mit
Verzögerung/Begrenzung ausgewiesen. Je Stimme separate Hüllkurve und Zustand, sofern das Filter als stimmbezogen
konfiguriert ist.

**Akzeptanzkriterien:**

- **Happy Path:** Given zwei ansonsten identische Noten im Abstand einer Oktave (12 Halbtöne) und k=1 ohne weitere
  Modulation, when erzeugt wird, then verdoppelt sich die nominale Cutoff-Frequenz gemäß LH-QA-49.
- **Boundary:** Given k=0, Amount null, Attack null oder Cutoff an der Bandgrenze, when moduliert wird, then folgt die
  dokumentierte Zeit-/Grenzsemantik ohne ungemeldeten Parameterwechsel.
- **Negative:** Given ungültiger Keytrackingfaktor oder nicht kompatibler Modulationsport, when konfiguriert wird, then
  wird der Auftrag abgelehnt.

**Out-of-Scope:** Ungemeldete Grenzfrequenzänderung und garantierte Rekonstruktion verborgener MIDI-Noten allein anhand
von Cutoff.

---

### LH-FA-86 — Serielle und parallele Filtertopologien

**Beschreibung:** Das System muss mindestens vier Filterstufen in serieller, paralleler oder gemischter Verschaltung mit
Bypass, Verzweigung, Ausgangsmischung, positiven/negativen Mixgewichten und dokumentierter Laufzeit unterstützen. Ein
kohärenter paralleler Mix ist kein Produkt der Betragsgänge; Phasenlage und Ankunftszeit sind zu berücksichtigen.
Zustand, Modulationswege, Reihenfolge und portbezogene Zuordnung bleiben im Patch exportierbar. Der Standardsuchraum für
inverse Analyse ist gesondert begrenzt (LH-FA-88).

**Akzeptanzkriterien:**

- **Happy Path:** Given zwei Filter in Serie und dieselben Filter parallel, when identisch angeregt wird, then
  entsprechen beide Verknüpfungen ihrer unabhängigen komplexen Referenzantwort gemäß LH-QA-50.
- **Boundary:** Given zwei gegenphasige parallele Beiträge oder Bypass, when gemischt wird, then bleibt die
  resultierende Auslöschung bzw. Durchleitung erhalten.
- **Negative:** Given einen algebraischen Graphzyklus oder inkompatible Kanal-/Zeitverträge, when validiert wird, then
  folgt eine kontrollierte Ablehnung.

**Out-of-Scope:** Unbegrenzte Filtergraphgröße oder automatische Rekonstruktion einer physisch identischen Schaltung.

---

### LH-FA-87 — Inverse Filterparameteranalyse mit Referenzsignal

**Beschreibung:** Das System muss eine ausdrückliche Betriebsart mit zeitlich zugeordnetem, bekanntem
Anregungs-/Eingangssignal und beobachtetem Ausgang anbieten. Für lineare zeitinvariante Filter müssen komplexe
Übertragungsantwort, Impulsantwort bzw. geeigneter Ersatz, wirksamer Frequenzbereich, Filtertyp, Ordnung/Flanke, Cutoff
bzw. Mittenfrequenz, Resonanz/Güte, Gain und Laufzeit schätzbar sein. Zeitvariante und nichtlineare Filter werden durch
parametrisierte Vorwärtsmodelle mit dokumentiertem Anregungspegel und Zustand analysiert, nicht durch eine universelle
lineare Übertragungsfunktion. Nicht angeregte Frequenzbereiche, unklare Laufzeit und nicht identifizierbare Parameter
sind sichtbar. Eine Impulsantwort im zeitvarianten bzw. nichtlinearen Fall ist nur als zeit-/zustands-/pegelbezogene
Antwort einer definierten Anregung zu kennzeichnen, nicht als globale Systemfunktion. Das bekannte Anregungssignal ist
nur in diesem Betriebsmodus verpflichtend; Blindmodus siehe LH-FA-88.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein synchronisiertes, ausreichend breitbandiges Referenzpaar mit festem linearem Filter, when
  geschätzt wird, then werden die Parameter und Übertragungswerte gemäß LH-QA-51 ermittelt.
- **Boundary:** Given schmalbandige oder abschnittsweise stumme Anregung, when geschätzt wird, then bleiben nicht
  beobachtbare Frequenzbänder und Parameter unbestimmt.
- **Negative:** Given inkompatible Zeitachsen oder fehlende Referenz im expliziten Referenzmodus, when gestartet wird,
  then folgt ein verständlicher Fehler statt einer unmarkierten Blindanalyse.

**Out-of-Scope:** Garantierte Ermittlung aller Schaltungsparameter aus einer beliebigen Anregung.

---

### LH-FA-88 — Blinde inverse Filter- und Topologieanalyse

**Beschreibung:** Das System muss ohne bekannte trockene Referenz alternative Filterfamilien, Modi, Ordnungen,
Parameterverläufe und serielle/parallele Topologien als Hypothesen über unbekannte Quellen untersuchen. Modellierung
erfolgt nach LH-FA-44–55 und LH-FA-73–75; Standardsuchraum bis drei Filterstufen, darunter gemischte
Serien-/Parallelzweige, gemeinsam mit einem begrenzten Quellmodell und innerhalb der übergeordneten
Patch-/Effektgrenzen. Mindestens ein RC-/Ordnungsprofil, Ladder-Varianten, OTA und Multimode-Profile stehen als
Kandidaten bereit. Identisch wirkende lineare Zeitinvarianz-Kaskaden (z. B. vertauschte serielle LTI-Stufen) und
austauschbare Quell-/Filterklangfarben sind Äquivalenzfälle, nicht eindeutig klassifizierbar. Eindeutigkeit, Score,
Abdeckung und Modellannahmen sind getrennt auszuweisen.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine identifizierbare, unabhängig erzeugte Filter-/Quellreferenz ohne mitgeliefertes Original,
  when blind analysiert wird, then wird eine passende Filterhypothese gemäß LH-QA-52 gefunden und bewertet.
- **Boundary:** Given zwei kommutierende Filterstufen oder ein unbekanntes spektral äquivalentes Quellmodell, when
  analysiert wird, then wird die Reihenfolge bzw. Quell-/Filteraufteilung als mehrdeutig ausgewiesen.
- **Negative:** Given unzureichende Anregung, unzulässige Annahmen oder erschöpftes Suchbudget, when analysiert wird,
  then werden die Unsicherheit, Fehler bzw. der beste gültige Teilergebniszustand ausgewiesen.

**Out-of-Scope:** Garantierte Identifikation historischer Hardware oder Schaltungstopologie allein aus der
Audioaufnahme.

---

### LH-FA-89 — Adaptive Filterrekonstruktion und Parameterverläufe

**Beschreibung:** Das System muss die erkannten statischen und zeitvariablen Filterhypothesen einschließlich Cutoff-,
Resonanz-, Drive-, Keytracking- und Hüllkurvenverläufen rendern und iterativ verfeinern können. Es gibt Kennlinien,
Zeitverläufe, Frequenz-/Phasenantwort soweit definiert, Patchfragment, Score, Unsicherheit und Residuum gemäß
LH-FA-35/42/54/72 aus. Die Güte wird gegen das unveränderte Original bzw. das bekannte Referenzpaar bewertet;
alternative Modelle bleiben sichtbar. Optional (Soll) kann der Filteranteil selektiv kompensiert oder mit verändertem
Profil resynthetisiert werden; spektrale Nullstellen, fehlende Bandbreite, Sättigung und nicht identifizierbare Quellen
werden nicht als exakt invertierbar behandelt. Keine stille Rekonstruktion verlorener Frequenzen.

**Akzeptanzkriterien:**

- **Happy Path:** Given eine zeitvariable Filterreferenz und abweichende Startparameter, when optimiert wird, then sinkt
  der Fehler und der identifizierbare zeitliche Parameterverlauf erfüllt LH-QA-53.
- **Boundary:** Given eine Nullstelle, stark gedämpfte Frequenz oder äquivalente Parameterverläufe, when rekonstruiert
  wird, then bleiben diese Anteile unsicher; eine optionale Kompensation ist stabil begrenzt.
- **Negative:** Given divergenter Optimierungsschritt oder instabile Inversionshypothese, when bewertet wird, then
  bleibt das beste gültige Modell erhalten; es wird kein unbeschränkt verstärktes Signal ausgegeben.

**Out-of-Scope:** Exakte Wiedergewinnung weggefilterter Information, uneingeschränkte inverse Filterung oder Umgehung
der Schutzregeln aus LH-FA-40/41.

---

**Erweiterungsumfang LH-FA-90–155:** Zehn Funktionsgruppen; die Zuordnung ist eine Lesehilfe, keine Implementierungs-
oder Lieferreihenfolge.

- LH-FA-90–96: DSP-Transformationen und Grundoperationen
- LH-FA-97–103: Erweiterte Signalanalyse und Klangmerkmale
- LH-FA-104–110: Dynamikprozessoren und inverse Dynamikanalyse
- LH-FA-111–116: Raumakustik und räumliche Signalverarbeitung
- LH-FA-117–122: Zeit-, Tonhöhen- und Formanttransformation
- LH-FA-123–128: Rhythmische und musikalische Analyse
- LH-FA-129–135: Erweiterte Syntheseverfahren
- LH-FA-136–141: Psychoakustik und Wahrnehmungsbewertung
- LH-FA-142–147: Audiorestaurierung
- LH-FA-148–155: Gemeinsame DSP-Infrastruktur und virtuelles Messlabor

---

### LH-FA-90 — Fourier- und Zeit-Frequenz-Transformation

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: FFT/IFFT und STFT/ISTFT mit komplexen Werten, dokumentierten
Fenster-, Hop-, Skalierungs-, Rand- und Phasenregeln; eigenständiger und blockweiser Betrieb. Die fachliche Prüfung
erfolgt gemäß LH-QA-55.

**Akzeptanzkriterien:**

- **Happy Path:** Given Eine bekannte Mehrtonfolge wird transformiert und invers rekonstruiert, when die Funktion im
  definierten Referenzprofil ausgeführt wird, then gilt: maximaler Samplefehler ≤1e−5 im nominalen Float32-Bereich bei
  gültigem Roundtrip.
- **Boundary:** Given Letzter Teilblock oder Stille, when der Randfall verarbeitet wird, then gilt: Zeitlänge bleibt
  exakt erhalten.
- **Negative:** Given Ungültige FFT-/Fenster-/Hop-Konfiguration, when die Eingabe oder Konfiguration geprüft wird, then
  gilt: explizite Ablehnung.

**Out-of-Scope:** Vorgabe einer FFT-Bibliothek.

---

### LH-FA-91 — Musikalische und mehrskalige Transformationen

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: CQT mit musikalischen
Frequenzbändern und inverse CQT für ein explizit invertierbares Profil; Wavelet-Analyse und inverse Transformation für
mindestens ein dokumentiertes mehrskaliges Profil. Die fachliche Prüfung erfolgt gemäß LH-QA-55.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Normierte Rekonstruktionsenergie E ≤0,01 nach LH-QA-15 im invertierbaren CQT-Profil;
  Wavelet-Roundtrip maximaler Samplefehler ≤1e−5.
- **Boundary:** Given Zu kurze Aufnahme oder nicht invertierbares Profil, when der Randfall verarbeitet wird, then gilt:
  Grenzen bzw. fehlende Invertierbarkeit ausweisen.
- **Negative:** Given Ungültige Band-/Skalenparameter, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Inverse beliebiger verlustbehafteter Merkmalsdarstellungen.

---

### LH-FA-92 — Hilbert-, Korrelations- und Cepstrumanalyse

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Analytisches Signal, Hüllkurve, momentane Phase/Frequenz mit
Gültigkeitsmaske; Auto-/Kreuzkorrelation und Cepstrum mit dokumentierter Normierung, Quefrenz- und Lagachse. Die
fachliche Prüfung erfolgt gemäß LH-QA-56.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei Sinus und künstlich verzögertem Breitbandsignal Hüllkurven-RMS-Fehler ≤0,01, Lagfehler
  ≤1 Sample; Cepstrum-Peak periodischer Referenz ≤5 % relativ.
- **Boundary:** Given Stille oder Nullamplitude, when der Randfall verarbeitet wird, then gilt: Phase/Frequenz
  unbestimmt; keine Division durch null.
- **Negative:** Given Ungültige Laggrenze oder nicht endliche Eingabe, when die Eingabe oder Konfiguration geprüft wird,
  then gilt: Fehler.

**Out-of-Scope:** Eindeutige Grundfrequenz bei beliebigen Quellen.

---

### LH-FA-93 — Faltung und lange Impulsantworten

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Lineare Faltung zweier Signale einschließlich Kreuzfaltung,
wahlweise effizient block-/partitioniert für lange Impulsantworten; Kanalzuordnung, Tail, Latenz und Abschluss explizit.
Die fachliche Prüfung erfolgt gemäß LH-QA-56.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Faltung zweier bekannter Sequenzen stimmt zur direkten Sollfaltung innerhalb max. absolut
  1e−5 bei nominaler Ausgabe; volle Länge N+M−1.
- **Boundary:** Given die beschriebene Referenz oder Randbedingung, when der Randfall verarbeitet wird, then gilt: Ein
  Impuls der Länge eins wirkt entsprechend seinem Gain; leere Eingabe liefert leer.
- **Negative:** Given Inkompatible Kanalzuordnung oder überschrittenes IR-Limit, when die Eingabe oder Konfiguration
  geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Garantierte Echtzeit beliebig langer Faltung.

---

### LH-FA-94 — Allgemeines FIR-/IIR-Filterdesign und Filterbänke

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Aus parametrischen Frequenzgangvorgaben entwerfbare
FIR-/IIR-Profile, Koeffizientenimport/-export, dokumentierte Verzögerung und Stabilität; Analyse-/Synthesefilterbank mit
rekonstruierbarem Profil und mindestens 2–8 Bändern. Die fachliche Prüfung erfolgt gemäß LH-QA-56.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Ein dokumentierter Filterentwurf erfüllt Passbandripple ≤0,5 dB und Sperrdämpfung ≥60 dB
  im vorgegebenen Testprofil; Filterbank-Roundtrip E≤0,001.
- **Boundary:** Given Nicht perfekt rekonstruierbare Bank, when der Randfall verarbeitet wird, then gilt: Profil
  kennzeichnet Einschränkung und Fehler.
- **Negative:** Given Instabile IIR-Koeffizienten oder unzulässige Bandgrenzen, when die Eingabe oder Konfiguration
  geprüft wird, then gilt: Ablehnung.

**Out-of-Scope:** FIR/IIR-Entwurf beliebiger widersprüchlicher Spezifikationen.

---

### LH-FA-95 — Resampling und Fractional Delay

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Hochwertige Abtastratenkonvertierung im bestehenden
8–192-kHz-Vertrag, rationale/nichtrationale Verhältnisse, Subsample-Delay einschließlich dokumentierter Bandgrenze und
Laufzeit; Streamingzustand erhalten. Die fachliche Prüfung erfolgt gemäß LH-QA-57.

**Akzeptanzkriterien:**

- **Happy Path:** Given 48↔44,1 kHz und 48↔16 kHz, when die Funktion im definierten Referenzprofil ausgeführt wird, then
  gilt: Passbandabweichung ≤0,2 dB bis 0,8 der kleineren Nyquistfrequenz, Aliasdämpfung ≥60 dB; Fractional Delay Fehler
  ≤0,1 Sample im Testband.
- **Boundary:** Given Identische Rate, when der Randfall verarbeitet wird, then gilt: kein ungemeldeter Zeitversatz;
  Abschluss erhält erwartete Dauer innerhalb eines Sampleframes.
- **Negative:** Given Ungültige Rate oder negative kausal nicht realisierbare Verzögerung ohne Puffer, when die Eingabe
  oder Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Rekonstruktion von durch Downsampling verlorener Bandbreite.

---

### LH-FA-96 — Quantisierung, Dither, Noise Shaping und DC-Korrektur

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Explizit aktivierbare
Dither-/Noise-Shaping-Profile, Seed und Quantisierungsregeln; DC-Offset-Messung und -Korrektur. Vorhandener bitgenauer
Floatpfad und Quantisierungsvertrag bleiben erhalten. Die fachliche Prüfung erfolgt gemäß LH-QA-57.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei definiertem niederpegeligem Sinus-Integerexport, when die Funktion im definierten
  Referenzprofil ausgeführt wird, then gilt: Ditherfehler RMS ≤1,5 LSB, Noise-Shaping-Profil senkt In-Band-Fehlerenergie
  ≥3 dB gegen gleichpegeliges unshaped Dither; DC-Test verbleibender Mittelwert ≤1e−4.
- **Boundary:** Given Dither aus, when der Randfall verarbeitet wird, then gilt: bestehender
  LH-QA-10/LH-FA-31-Roundtrip bleibt unverändert.
- **Negative:** Given Unbekanntes Profil oder nicht endliche Parameter, when die Eingabe oder Konfiguration geprüft
  wird, then gilt: Fehler.

**Out-of-Scope:** Unhörbarkeitsgarantie für jeden Inhalt.

---

### LH-FA-97 — Oberton-, Inharmonizitätsanalyse und Partial Tracking

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Zeitliche Partialereignisse mit Frequenz, Phase soweit
identifizierbar, Pegel, Abweichung von Harmonischen, Start-/Ende und stabile ID; harmonische und inharmonische Teiltöne
getrennt. Die fachliche Prüfung erfolgt gemäß LH-QA-58.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei unabhängigen bis acht unterscheidbaren Teiltönen, when die Funktion im definierten
  Referenzprofil ausgeführt wird, then gilt: Partial-F1 ≥0,85, Frequenzfehler median ≤1 %; inharmonische Abweichung ≤5
  Cent median bezogen auf den Sollwert.
- **Boundary:** Given Kreuzende oder nicht separierbare Partials, when der Randfall verarbeitet wird, then gilt:
  Alternativen/Unbestimmt statt willkürlicher durchgehender Zuordnung.
- **Negative:** Given Stille, when die Eingabe oder Konfiguration geprüft wird, then gilt: keine gesicherten Partials.

**Out-of-Scope:** Garantierte Trennung identischer Frequenzen/Phasen.

---

### LH-FA-98 — Formant-, LPC- und spektrale Hüllkurvenanalyse

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Formant-/Resonanzfrequenzen mit Bandbreiten,
LPC-Koeffizienten und stabilitätsgeprüftem Quelle-Filter-Modell, spektrale Hüllkurve unabhängig soweit möglich von
Grundton; Zeitbezug und Konfidenz. Die fachliche Prüfung erfolgt gemäß LH-QA-58.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei künstlichen Quelle-Filter-Signalen, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: erste drei identifizierbare Formanten ≤5 % Frequenzfehler, Hüllkurven-RMS-Distanz ≤3 dB
  über beobachtbares Band.
- **Boundary:** Given Fehlende Anregung eines Formanten, when der Randfall verarbeitet wird, then gilt: unbestimmt.
- **Negative:** Given Ungültige LPC-Ordnung oder instabiles rückzusynthetisierendes Modell, when die Eingabe oder
  Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Sicherer Formantnachweis in jeder beliebigen Mischung.

---

### LH-FA-99 — Mel-Spektrogramm und MFCC

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Konfigurierbare dokumentierte
Mel-Bänder, DCT-/MFCC-Profil mit Einheiten, Fenster und Normierung, optional Delta-Merkmale; keine Identitätsbehauptung
aus Merkmalen. Die fachliche Prüfung erfolgt gemäß LH-QA-59.

**Akzeptanzkriterien:**

- **Happy Path:** Given Gegen unabhängige Implementierung desselben festen Profils, when die Funktion im definierten
  Referenzprofil ausgeführt wird, then gilt: normierter RMS-Merkmalsfehler ≤1e−4.
- **Boundary:** Given Stille, when der Randfall verarbeitet wird, then gilt: definiertes Log-Floor, keine NaN/Inf.
- **Negative:** Given Ungültige Bandzahl oder Profilwerte, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Exakte Audiorekonstruktion aus MFCC allein.

---

### LH-FA-100 — Spektrale Klangmerkmale

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Spectral Centroid, Flux und Flatness sowie dokumentierte
Bandenergie- und Klangcharakterisierung; zeitbezogene Werte und Gültigkeitsstatus. Die fachliche Prüfung erfolgt gemäß
LH-QA-59.

**Akzeptanzkriterien:**

- **Happy Path:** Given Für analytisch definierte diskrete Spektren, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Centroid ≤1 % und Flatness/Flux ≤0,01 normierter Fehler.
- **Boundary:** Given Leeres oder stummes Spektrum, when der Randfall verarbeitet wird, then gilt: nicht definierte
  Merkmale markieren.
- **Negative:** Given Nicht endliche oder negative Leistungsspektren, when die Eingabe oder Konfiguration geprüft wird,
  then gilt: Fehler.

**Out-of-Scope:** Psychoakustisch sichere subjektive Klangetiketten.

---

### LH-FA-101 — Transienten-, Onset- und harmonisch-perkussive Analyse

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Onsets, Transientenform/Attack, harmonisch-perkussive
Trennung inklusive Restanteil, nichtnegative bzw. dokumentierte Masken und kohärenter Zeitbezug. Die fachliche Prüfung
erfolgt gemäß LH-QA-58.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Onset-F1 ≥0,85 bei 30 ms Toleranz; auf separierbaren harmonisch-perkussiven Mischungen
  mediane SI-SDR-Verbesserung ≥3 dB je Klasse, Summenkonsistenz wie LH-QA-16.
- **Boundary:** Given Susteinton ohne neuen Onset, when der Randfall verarbeitet wird, then gilt: keine dauerhaft
  wiederholten Ereignisse.
- **Negative:** Given Ungültiger Zeitbereich, when die Eingabe oder Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Garantierte vollständige Trennung überlappender Quellen.

---

### LH-FA-102 — Rauschprofil- und Modulationsspektrumanalyse

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Stationäre/zeitvariable
Geräuschprofile mit Bandenergie, spektraler Verteilung und Unsicherheit; Modulationsspektren von Amplitude, Phase bzw.
Tonhöhe mit Beobachtungszeit. Die fachliche Prüfung erfolgt gemäß LH-QA-59.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei definierter Rausch-/AM-Referenz, when die Funktion im definierten Referenzprofil ausgeführt
  wird, then gilt: Bandpegelabweichung ≤3 dB in mindestens 80 % gültiger Bänder, absolute Abweichung der
  Modulationsrate vom Sollwert ≤max(0,05 Hz; 10 % Soll).
- **Boundary:** Given Zu kurze Beobachtung oder fehlender Signalträger, when der Randfall verarbeitet wird, then gilt:
  unbestimmt.
- **Negative:** Given Ungültige Bandwahl, when die Eingabe oder Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Exakte Wellenform ungesäter Geräusche.

---

### LH-FA-103 — Klangähnlichkeit und Audio-Fingerprinting

**Priorität:** Kann

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Dokumentierte vergleichbare
Klangdeskriptoren und lokaler Fingerprint-/Abgleich für autorisierte Aufnahmen/Patches; keine externe Pflichtdatenbank
oder Identifikation von Personen. Die fachliche Prüfung erfolgt gemäß LH-QA-59.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei festem lokalen Korpus, when die Funktion im definierten Referenzprofil ausgeführt wird, then
  gilt: Top-1 ≥85 % für vorab definierte Transkodierungs-/Pegelvarianten, False-Match-Rate ≤5 % bei Nichttreffern.
- **Boundary:** Given Mehrere gleichwertige Treffer, when der Randfall verarbeitet wird, then gilt: Alternativen
  ausgeben.
- **Negative:** Given Inkompatibles Merkmalsprofil, when die Eingabe oder Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Globale Musikerkennungsdatenbank oder Abruf geschützter Aufnahmen.

---

### LH-FA-104 — Parametrischer Kompressor

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Peak-/RMS-Detektor, Threshold, Ratio, Attack, Hold, Release,
Soft-/Hard-Knee, Makeup Gain und getrennte Gain-Reduction-Kurve; bestehendes Vorwärtsmodell LH-FA-44 erweitern. Die
fachliche Prüfung erfolgt gemäß LH-QA-60.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei stationärer Kennlinienreferenz Gain-Abweichung ≤0,5 dB und Zeitkonstantenfehler ≤max(2
  ms; 10 % Soll).
- **Boundary:** Given Ratio 1:1 und neutraler Gain, when der Randfall verarbeitet wird, then gilt: neutraler Signalweg.
- **Negative:** Given Ungültige Zeitkonstanten, Ratio oder Knee, when die Eingabe oder Konfiguration geprüft wird, then
  gilt: Ablehnung.

**Out-of-Scope:** Exakte Emulation konkreter Geräte.

---

### LH-FA-105 — Limiter, Expander, Noise Gate und AGC

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Separate Prozessorprofile mit
Ziel-/Schwellpegel, Ratio bzw. Gateverhalten, Hysterese, Attack/Hold/Release, Gainlimits und Status. Die fachliche
Prüfung erfolgt gemäß LH-QA-60.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei definierten Kennlinien Gainfehler ≤1 dB, Limiter überschreitet Soll-Samplepeak
  höchstens 0,1 dB, AGC stabiler Ziel-RMS ≤1 dB Abweichung.
- **Boundary:** Given Stille/Gate-Off, when der Randfall verarbeitet wird, then gilt: keine unendliche automatische
  Verstärkung.
- **Negative:** Given Inkonsistente Schwelle/Hysterese oder unbeschränkter Gain, when die Eingabe oder Konfiguration
  geprüft wird, then gilt: Fehler.

**Out-of-Scope:** True-Peak-Garantie jenseits ausdrücklich geprüfter Profile.

---

### LH-FA-106 — Multiband-Dynamik und De-Esser

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Crossover-basierte
2–4-Band-Dynamik mit phasen-/latenzkohärenter Rekombination; De-Esser mit Zielband, Trigger und Gainreduktion. Die
fachliche Prüfung erfolgt gemäß LH-QA-60.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei neutraler Dynamik Summenfehler E≤0,001; definierte Zielbandreduktion ≤1 dB Fehler,
  Nichtzielbandpegelabweichung ≤1 dB.
- **Boundary:** Given Deaktiviertes Band, when der Randfall verarbeitet wird, then gilt: dokumentierter neutraler
  Bypass.
- **Negative:** Given Überlappende unzulässige Crossover-Grenzen, when die Eingabe oder Konfiguration geprüft wird, then
  gilt: Fehler.

**Out-of-Scope:** Garantierte Zischlauterkennung jeder Stimme.

---

### LH-FA-107 — Transient Shaper

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Attack-/Sustain-Modellierung durch
getrennte zeitliche Gainsteuerung; Transientenerkennung und Bearbeitung nachvollziehbar. Die fachliche Prüfung erfolgt
gemäß LH-QA-60.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei definierter Attack-/Sustain-Referenz Zielsegment-RMS ≤1 dB Sollabweichung; neutrale
  Einstellung innerhalb LH-QA-16.
- **Boundary:** Given Kein Transient, when der Randfall verarbeitet wird, then gilt: keine erzwungene
  Attack-Verstärkung.
- **Negative:** Given Ungültige Gain-/Zeitwerte, when die Eingabe oder Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Wiederherstellung verlorener Originaltransienten ohne Modellannahmen.

---

### LH-FA-108 — Sidechain und Lookahead

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Dynamikprozessoren erhalten explizite externe/interne
Detektorsignale, samplegenaue Zeitreferenz, konfigurierbares Lookahead mit dokumentierter Latenz und Kompensation;
allgemeines Routing LH-FA-150. Die fachliche Prüfung erfolgt gemäß LH-QA-60.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei bekanntem Sidechain-Puls, when die Funktion im definierten Referenzprofil ausgeführt wird,
  then gilt: Gain-Reaktion innerhalb 1 Sample des dokumentierten internen Triggerzeitpunkts bei Offline-Zeitplan;
  Lookahead-Latenz ≤1 Sample Abweichung.
- **Boundary:** Given Fehlender optionaler Sidechain, when der Randfall verarbeitet wird, then gilt: definierter
  interner Pfad oder explizit fehlend.
- **Negative:** Given Falsche Zeit-/Kanalzuordnung, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Ablehnung.

**Out-of-Scope:** Akustische Rückkopplung oder Lookahead ohne Verzögerung.

---

### LH-FA-109 — Inverse Dynamikparameteranalyse

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Bekannte Eingang/Ausgang-Paare und separater Blindmodus,
schätzt Kennlinie, Threshold/Ratio/Knee, Attack/Hold/Release, Makeup, Detektortyp, Gain-Reduction-Verlauf; Sidechain nur
soweit belegbar. Die fachliche Prüfung erfolgt gemäß LH-QA-61.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei identifizierbaren Paaren ≥80 % aller Zielparameter innerhalb Threshold/Gain ±2 dB,
  Ratio ±20 % (bei nichttrivialer, identifizierbarer Kennlinie), Zeiten ±max(5 ms;20 % Soll); Blindfälle ≥65 % mit
  diesen Grenzen.
- **Boundary:** Given Keine Signalüberschreitung der Schwelle oder unbekannter Sidechain, when der Randfall verarbeitet
  wird, then gilt: Parameter unbestimmt.
- **Negative:** Given Fehlende Referenz im Paarmodus, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Eindeutige Schätzung unbekannter Sidechain-Ursprünge.

---

### LH-FA-110 — Inverse Dynamikbearbeitung

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Begrenzte modellbasierte
Abschwächung/Entfernung rekonstruierter Dynamik, Gainverläufe und erneute Parametrisierung; Original bleibt unverändert,
Nichtinvertierbarkeit/Clipping kennzeichnen. Die fachliche Prüfung erfolgt gemäß LH-QA-61.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei separaten invertierbaren Blindreferenzen ≥75 % mit mindestens 30 % E-Reduktion gegen
  trockene Sollspur, Gainlimits eingehalten.
- **Boundary:** Given Harte Begrenzung oder stumme Gatesegmente, when der Randfall verarbeitet wird, then gilt: keine
  sichere Originalrekonstruktion behaupten.
- **Negative:** Given Divergierende Inversion, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Schutzabbruch.

**Out-of-Scope:** Garantierte Rekonstruktion zerstörter Spitzen.

---

### LH-FA-111 — Systemidentifikation und Raumimpulsantworten

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Aus bekanntem Anregungs-/Ausgangspaar Impulsantwort und
komplexe Übertragungsfunktion schätzen; Sweep, Impuls, Chirp, MLS und Rauschanregung; Übertragung von Raum,
Lautsprecher, Mikrofon und Gehäuse als Gesamt-/Teilmodell soweit identifizierbar. Die fachliche Prüfung erfolgt gemäß
LH-QA-62.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei linearer breitbandiger Referenz, when die Funktion im definierten Referenzprofil ausgeführt
  wird, then gilt: IR-E ≤0,01 und absolute Laufzeitabweichung ≤1 Sample bei ganzzahliger Soll-Laufzeit;
  Frequenzgang ±1 dB im angeregten Band.
- **Boundary:** Given Unangeregte Bänder oder nicht trennbare Geräte, when der Randfall verarbeitet wird, then gilt:
  Modellgrenze ausweisen.
- **Negative:** Given Fehlende Referenz im Paarmodus oder unpassende Zeitachsen, when die Eingabe oder Konfiguration
  geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Aufteilung einer unbekannten Gesamtkette in physische Einzelgeräte ohne Evidenz.

---

### LH-FA-112 — Raumakustische Faltung und Nachhallmerkmale

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Convolution Reverb, getrennte frühe Reflexionen/später Tail,
RT60/EDT und DRR mit dokumentiertem Messverfahren und frequenzbandbezogenen Gültigkeitsgrenzen; Raumresonanzen aus
bekannten oder ausreichend angeregten Daten. Die fachliche Prüfung erfolgt gemäß LH-QA-62.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei bekannter IR, when die Funktion im definierten Referenzprofil ausgeführt wird, then gilt:
  Faltung wie LH-FA-93, absolute Abweichung für RT60 und EDT jeweils ≤max(0,1 s; 15 % des jeweiligen Sollwerts),
  DRR ±2 dB, identifizierbare Resonanzfrequenz ±5 %.
- **Boundary:** Given Zu kurzer oder nicht ausreichend abklingender Tail, when der Randfall verarbeitet wird, then gilt:
  RT60/EDT unbestimmt bzw. als Extrapolation kennzeichnen.
- **Negative:** Given Ungültige IR oder nicht definierter Referenzzeitpunkt, when die Eingabe oder Konfiguration geprüft
  wird, then gilt: Fehler.

**Out-of-Scope:** Einheitliche Raumgeometrie aus einer einzigen IR ableiten.

---

### LH-FA-113 — Dereverberation, akustische Entfaltung und Raumkorrektur

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Regulierte Inversion bekannter IR
und separate blinde Nachhallschätzung; Korrekturziel, Gain-/Bandlimits und Nichtinvertierbarkeit ausweisen;
ursprüngliche Spur bewahren. Die fachliche Prüfung erfolgt gemäß LH-QA-62.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Auf definierten identifizierbaren Referenzen in ≥75 % der Fälle eine relative E-Reduktion
  um ≥30 % gegenüber dem unbearbeiteten Signal, jeweils gegen die trockene Referenz gemessen; Korrekturgain
  standardmäßig ≤+12 dB.
- **Boundary:** Given Nullstelle oder unzureichende Anregung, when der Randfall verarbeitet wird, then gilt: nicht
  rekonstruierbaren Anteil markieren.
- **Negative:** Given Instabile inverse Hypothese, when die Eingabe oder Konfiguration geprüft wird, then gilt: Abbruch.

**Out-of-Scope:** Perfekte Entfernung beliebigen Nachhalls oder physische Raumoptimierung.

---

### LH-FA-114 — Stereoanalyse, Panning und Mid/Side

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Mid/Side in dokumentierter Normierung reversibel,
Stereokorrelation, Balance, Pegel-/Laufzeitdifferenz, Pan-Matrix und Mono-Kompatibilitätsbericht. Die fachliche Prüfung
erfolgt gemäß LH-QA-63.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: M/S-Roundtrip max. Samplefehler ≤2e−6; definierte Testkorrelation ±0,02 und
  Kanalzeitversatz ±1 Sample.
- **Boundary:** Given Mono oder ein stummer Kanal, when der Randfall verarbeitet wird, then gilt: undefinierte
  Korrelationswerte markieren.
- **Negative:** Given Ungültige Kanalzuordnung, when die Eingabe oder Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Geografische Quellenposition ohne Geometrie.

---

### LH-FA-115 — Binaurale Synthese, HRTF/HRIR und Ambisonics

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Lokale HRIR/HRTF-Ressourcen
anwenden, Position/Orientierung und Normierung dokumentieren; Ambisonics erster Ordnung ein-/ausgeben und nach
Stereo/binaural dekodieren, höherer Ordnung Kann; kanalbezogene Laufzeit erhalten. Die fachliche Prüfung erfolgt gemäß
LH-QA-63.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei bekanntem HRIR, when die Funktion im definierten Referenzprofil ausgeführt wird, then gilt:
  E≤0,001 gegen unabhängige Faltung; Ambisonics-Koeffizienten definierter erster Ordnung ≤1e−5 normierte Abweichung.
- **Boundary:** Given Fehlender Winkelmesspunkt, when der Randfall verarbeitet wird, then gilt: dokumentierte
  Interpolation/fehlende Abdeckung.
- **Negative:** Given Fehlende Ressource oder inkompatible Kanal-Konvention, when die Eingabe oder Konfiguration geprüft
  wird, then gilt: Fehler.

**Out-of-Scope:** Personalisierte HRTF ohne entsprechende Messdaten.

---

### LH-FA-116 — Mehrkanalige Ortung und Beamforming

**Priorität:** Kann

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Mit vorgegebener
Mikrofongeometrie, Synchronität und Schallgeschwindigkeitsannahme Richtungs-/Zeitdifferenzschätzung und gerichtete
Summierung; Unsicherheit und Ambiguität melden. Die fachliche Prüfung erfolgt gemäß LH-QA-63.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei vorab unterscheidbarer synthetischer 4-Kanal-Ebene, when die Funktion im definierten
  Referenzprofil ausgeführt wird, then gilt: Medianrichtungsfehler ≤10 Grad, Ziel-Stör-Verhältnisverbesserung ≥3 dB
  median.
- **Boundary:** Given Unauflösbare Richtungen, when der Randfall verarbeitet wird, then gilt: Alternativen statt sichere
  Angabe.
- **Negative:** Given Fehlende Geometrie/Zeitsynchronität, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  kontrollierter Fehler.

**Out-of-Scope:** Ortung identifizierbarer Personen oder garantiertes räumliches Tracking ohne Sensorik.

---

### LH-FA-117 — Time Stretching

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Daueränderung bei erhaltener Tonhöhe mit dokumentiertem
Phase-Vocoder- oder gleichwertigem Profil; zeitbereichsbasierte WSOLA-artige Alternative Soll; Zeitabbildung für Events
und Transienten. Die fachliche Prüfung erfolgt gemäß LH-QA-64.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei Faktoren 0,5–2, when die Funktion im definierten Referenzprofil ausgeführt wird, then gilt:
  Dauerfehler ≤1 Sampleframe, stabiler Tonhöhenfehler ≤25 Cent median; Transientenzeit ≤30 ms gegenüber Sollabbildung.
- **Boundary:** Given Faktor 1, when der Randfall verarbeitet wird, then gilt: neutraler dokumentierter Pfad.
- **Negative:** Given Ungültiger Faktor oder fehlende Eingabe, when die Eingabe oder Konfiguration geprüft wird, then
  gilt: Fehler.

**Out-of-Scope:** Garantierte Artefaktfreiheit aller Mischungen.

---

### LH-FA-118 — Pitch Shifting

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Tonhöhenänderung bei gleicher Dauer mit dokumentierter
Phase-/Transientenbehandlung; unabhängige Wahl von Zeit- und Tonhöhenfaktor; zeitbereichsbasierte PSOLA-artige
Alternative Soll bei geeigneter Stimmquelle. Die fachliche Prüfung erfolgt gemäß LH-QA-64.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei ±12 Halbtönen in definierten monophonen/harmonischen Fällen, when die Funktion im
  definierten Referenzprofil ausgeführt wird, then gilt: Frequenzfehler ≤25 Cent median, Dauerfehler ≤1 Sample.
- **Boundary:** Given 0 Halbton, when der Randfall verarbeitet wird, then gilt: neutraler Pfad.
- **Negative:** Given Nicht endliche oder nicht unterstützte Transposition, when die Eingabe oder Konfiguration geprüft
  wird, then gilt: Fehler.

**Out-of-Scope:** Verlustfreie Transposition außerhalb darstellbarer Frequenzen.

---

### LH-FA-119 — Formant Shifting und Formant Preservation

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Plausible Formantverschiebung
unabhängig von F0 und formanterhaltende Tonhöhenänderung durch Quelle-Filter-Modell; Unsicherheit bei Mischungen. Die
fachliche Prüfung erfolgt gemäß LH-QA-64.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei synthetischer Quelle-Filter-Referenz Formantziele ≤10 % Abweichung und F0 ≤25 Cent.
- **Boundary:** Given Unidentifizierbare Hüllkurve, when der Randfall verarbeitet wird, then gilt: unbestimmt, kein
  sicherer Eingriff.
- **Negative:** Given Ungültiges Verhältnis, when die Eingabe oder Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Identitäts- oder Authentizitätsgarantie für menschliche Stimme.

---

### LH-FA-120 — Pitch Correction und Harmonizer

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Konfigurierbare Zielstimmung,
Skala, Korrekturstärke und Übergänge; zusätzliche harmonische Stimmen als separate Ausgaben, Original unverändert. Die
fachliche Prüfung erfolgt gemäß LH-QA-64.

**Akzeptanzkriterien:**

- **Happy Path:** Given Bei monophoner Referenz, when die Funktion im definierten Referenzprofil ausgeführt wird, then
  gilt: korrigierte stabile Töne ≤25 Cent zum Ziel; Harmoniestimmen Intervalle ≤25 Cent und korrekte Frameanzahl.
- **Boundary:** Given Mehrdeutige Zielnote, when der Randfall verarbeitet wird, then gilt: Status, keine ungefragte
  erzwungene Korrektur.
- **Negative:** Given Ungültige Skala/Stimmung, when die Eingabe oder Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Autotune-Garantie bei beliebig komplexer Polyphonie.

---

### LH-FA-121 — Vocoder

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Spektrale Hüllkurve eines
Modulators auf separaten Träger übertragen; Bandzahl, Hüllkurvenzeit und Pegelkonvention dokumentieren. Die fachliche
Prüfung erfolgt gemäß LH-QA-65.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei definiertem 8–32-Band-Referenzprofil Bandhüllkurven-RMS-Distanz ≤2 dB in mindestens 85
  % gültiger Bänder.
- **Boundary:** Given Stummer Modulator oder Träger, when der Randfall verarbeitet wird, then gilt: dokumentierte
  stille/optionale Rauschträgerausgabe.
- **Negative:** Given Nicht passende Raten/Zeitachsen, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Rekonstruktion einer konkreten Person aus Stimmenmodell.

---

### LH-FA-122 — Spektrales Morphing

**Priorität:** Kann

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Überblenden markierter
Spektral-/Klangmodelle einschließlich Gain, Zeit- und Phasenstrategie; Originale getrennt ausgeben. Die fachliche
Prüfung erfolgt gemäß LH-QA-65.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Für bekannte lineare Betragsmischung normierter Spektralfehler ≤0,01; Endpunkte
  entsprechen ihren Modellen.
- **Boundary:** Given Unvergleichbare Zeitachsen, when der Randfall verarbeitet wird, then gilt: explizite Ausrichtung
  nötig oder Ablehnung.
- **Negative:** Given Ungültiger Morphingfaktor oder keine Referenz, when die Eingabe oder Konfiguration geprüft wird,
  then gilt: Fehler.

**Out-of-Scope:** Garantierte klangliche Natürlichkeit jeder Mischung.

---

### LH-FA-123 — Tempo-, BPM- und Beat-Tracking

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Erkennung von Puls, BPM, Beat-Zeitpunkten, Zeitverlauf und
Tempowechseln; halbes/doppeltes Tempo als mögliche Alternative kennzeichnen. Die fachliche Prüfung erfolgt gemäß
LH-QA-66.

**Akzeptanzkriterien:**

- **Happy Path:** Given Auf Referenzen 40–240 BPM, when die Funktion im definierten Referenzprofil ausgeführt wird, then
  gilt: BPM ≤max(2 BPM;3 % Soll) in ≥85 %, Beat-F1 ≥0,85 bei 70 ms Toleranz.
- **Boundary:** Given Freies Tempo oder metrisch mehrdeutig, when der Randfall verarbeitet wird, then gilt:
  Kandidaten/Unbestimmt.
- **Negative:** Given Stille, when die Eingabe oder Konfiguration geprüft wird, then gilt: keine erfundenen Beats.

**Out-of-Scope:** Eindeutiger Beat bei jeder Musik.

---

### LH-FA-124 — Downbeat-, Taktart- und Tempokartenanalyse

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Downbeat, Taktgrenzen, metrische
Gruppierung und Tempoverlauf; Pflichtvokabular 2/4,3/4,4/4,6/8 und 5/4,7/8 als Soll-Erweiterung, optional manuelle
Anker. Die fachliche Prüfung erfolgt gemäß LH-QA-66.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: In vorab identifizierbaren Pflichtmetren Taktartgenauigkeit ≥80 %, Downbeat-F1 ≥0,75 bei
  70 ms.
- **Boundary:** Given Unregelmäßiges Metrum, when der Randfall verarbeitet wird, then gilt: unbekannt/Alternativen.
- **Negative:** Given Unvereinbare erzwungene Anker, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Sichere Taktart jeder freien Musik.

---

### LH-FA-125 — Swing-, Groove- und Timinganalyse

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Swing-Verhältnis, Mikro-Timing
relativ zum geschätzten oder bekannten Raster, dynamische Akzente und Groove-Muster; Zeit- und Konfidenzangaben. Die
fachliche Prüfung erfolgt gemäß LH-QA-66.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei synthetischen Groove-Referenzen Swing-Anteil vom Paarintervall ≤5 Prozentpunkte
  Fehler, Timingoffset median ≤15 ms.
- **Boundary:** Given Kein belastbarer Beat, when der Randfall verarbeitet wird, then gilt: Groove unbestimmt.
- **Negative:** Given Ungültige Rastervorgabe, when die Eingabe oder Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Kulturell universelle Groove-Klassifikation.

---

### LH-FA-126 — Tonart-, Tonleiter- und Modalitätsanalyse

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Tonart und Wechsel, Grundton- und Moduskandidaten, mindestens
Dur/Moll und Modi der diatonischen Skala; enharmonische und modale Mehrdeutigkeit ausweisen. Die fachliche Prüfung
erfolgt gemäß LH-QA-67.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Zeitgewichtete Top-1 bei eindeutigen Dur/Moll ≥80 %, Top-3-Modusklasse ≥80 % auf separatem
  Moduskorpus.
- **Boundary:** Given Kurzer einzelner Ton, when der Randfall verarbeitet wird, then gilt: Tonart nicht sicher
  behaupten.
- **Negative:** Given Stille, when die Eingabe oder Konfiguration geprüft wird, then gilt: keine erzwungene Tonart.

**Out-of-Scope:** Einheitliche Tonalität jeder Aufnahme.

---

### LH-FA-127 — Harmonische Funktionsanalyse

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Akkordfolgen und Funktionen
relativ zu ermittelter/vorgegebener Tonart, Kadenz-/Übergangskandidaten, dokumentiertes Vokabular
Tonika/Subdominante/Dominante und Erweiterungen. Die fachliche Prüfung erfolgt gemäß LH-QA-67.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei eindeutig beschrifteten tonalen Folgen zeitgewichtete Funktionsgenauigkeit ≥75 %.
- **Boundary:** Given Modulation oder gleichwertige Deutung, when der Randfall verarbeitet wird, then gilt:
  Alternativen.
- **Negative:** Given Fehlende Tonart und Evidenz, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  unbestimmt.

**Out-of-Scope:** Universelle harmonische Analyse atonaler Musik.

---

### LH-FA-128 — Musikalische Struktur-, Percussion- und Instrumentenanalyse

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Allgemeine Abschnittsgrenzen und
Wiederholungsgruppen (Refrain LH-FA-25 bleibt Muss); Schlagzeug-/Percussion-Ereignisse mindestens Kick/Snare/Hi-Hat;
Instrumenten-/Stimmenzuordnung um Bass, Schlagzeug, Streicher und Bläser ergänzen, unbekannte Klasse zulassen. Die
fachliche Prüfung erfolgt gemäß LH-QA-67.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Abschnittsgrenzen-F1 ≥0,75 bei 2 s Toleranz, Percussion-Micro-F1 ≥0,80 bei 50 ms,
  erweiterte Instrumentenlabels Micro-F1 ≥0,75 in getrennten Korpora.
- **Boundary:** Given Ähnliche Gruppen oder überlappende Instrumente, when der Randfall verarbeitet wird, then gilt:
  keine eindeutige Zuordnung erzwingen.
- **Negative:** Given Leere Aufnahme, when die Eingabe oder Konfiguration geprüft wird, then gilt: keine Abschnitte oder
  Instrumente.

**Out-of-Scope:** Identifikation konkreter Musiker oder garantierte vollständige Partitur.

---

### LH-FA-129 — Formant-, LPC- und Source-Filter-Synthese

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Separate Anregungsquellen und Resonanz-/LPC-Modelle für
stimmhafte, unvoiced und instrumentelle Klänge; Formantfrequenz, Bandbreite, Stabilität und Hüllkurve steuerbar. Die
fachliche Prüfung erfolgt gemäß LH-QA-68.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei synthetischer Quelle-Filter-Referenz Formantfrequenz ≤2 % und Bandpegel ±1 dB, E≤0,01
  für festes deterministisches LPC-Profil.
- **Boundary:** Given Nullanregung mit Nullzustand, when der Randfall verarbeitet wird, then gilt: stumm.
- **Negative:** Given Instabile LPC-Synthese oder unzulässige Formanten, when die Eingabe oder Konfiguration geprüft
  wird, then gilt: Fehler.

**Out-of-Scope:** Garantierte Nachbildung konkreter Personen oder Stimmidentität.

---

### LH-FA-130 — Pulse-Density- und Phase-Distortion-Synthese

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Reproduzierbare
Pulsdichte-Steuerung und nichtlineare Phasenabbildung mit dokumentierter Bandbegrenzung und Modulationssemantik;
Phase-Distortion getrennt von PM. Die fachliche Prüfung erfolgt gemäß LH-QA-68.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei definierten Profilen Pulsdichtefehler ≤1 Prozentpunkt im vereinbarten Fenster, E≤0,01
  zur unabhängigen Phase-Distortion-Referenz.
- **Boundary:** Given Neutrale Phase, when der Randfall verarbeitet wird, then gilt: definierte Basiskurve.
- **Negative:** Given Unzulässige Dichte oder Phasenfunktion, when die Eingabe oder Konfiguration geprüft wird, then
  gilt: Fehler.

**Out-of-Scope:** Proprietäre Synthesizer-Emulation.

---

### LH-FA-131 — Chaotische, stochastische und Geräuschsynthese

**Priorität:** Kann

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Beschränkte
chaotische/stochastische dynamische Modelle mit Seed, vorab festgelegten statistischen Profilen, Atem-/Frikativanregung
mit Bandhüllkurven; Stabilitätsüberwachung. Die fachliche Prüfung erfolgt gemäß LH-QA-68.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Auf 20 Seeds je Profil Bandpegel ±3 dB in ≥80 % definierten Bändern; reproduzierbarer Seed
  unter gleichem Build; keine NaN/Inf.
- **Boundary:** Given Nullanregung, when der Randfall verarbeitet wird, then gilt: dokumentierter Zustand.
- **Negative:** Given Divergenz oder ungültiger Seed/Parameter, when die Eingabe oder Konfiguration geprüft wird, then
  gilt: kontrollierter Abbruch.

**Out-of-Scope:** Identische Realisierung unbekannter Naturgeräusche oder Sprachimitation konkreter Personen.

---

### LH-FA-132 — Multisampling

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Sample-Zonen nach Notennummer,
Velocity und Artikulation, Crossfade und deterministische Auswahl/Trigger, lokale Ressourcenprüfung; föderiert
bestehende Sample-Funktion. Die fachliche Prüfung erfolgt gemäß LH-QA-69.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei bekanntem Zonenmapping 100 % korrekte Quellwahl bzw. Crossfadegewicht ±1e−5, Timing
  gemäß LH-QA-39.
- **Boundary:** Given Grenze zwischen Zonen, when der Randfall verarbeitet wird, then gilt: dokumentierte Priorität bzw.
  Mischung.
- **Negative:** Given Fehlende Sample-Ressource, when die Eingabe oder Konfiguration geprüft wird, then gilt: expliziter
  Fehler.

**Out-of-Scope:** Mitlieferung geschützter Samplebanken.

---

### LH-FA-133 — Unison, Supersaw, Portamento und Glide

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Mehrere gemeinsam getriggerte
verstimmte Oszillatoren, Stimmungsverteilung, Stereo-/Phasenverhalten und kontinuierliche Tonübergänge; gemeinsame
Stimmenbudgets. Die fachliche Prüfung erfolgt gemäß LH-QA-69.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Detune-Abstand ≤5 Cent Fehler, Glide-Zeit ≤max(2 ms;5 % Soll) in Referenzprofilen; 100 %
  korrekte Triggerzuordnung.
- **Boundary:** Given Unisonzahl eins bzw. Glide null, when der Randfall verarbeitet wird, then gilt: dokumentierter
  Einzelstimmenfall.
- **Negative:** Given Überschrittenes Stimmen-/Modulbudget, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Ablehnung oder gemeldete Begrenzung.

**Out-of-Scope:** Unbeschränkte Unison-Stimmen.

---

### LH-FA-134 — Microtuning und MPE

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Benutzerdefinierte Stimmung mit
Referenzfrequenz, explizite Tonhöhenabweichungen, Import eines dokumentierten textbasierten Stimmformats; MIDI
Polyphonic Expression mit per-note Pitch Bend, Pressure und Timbre, kompatibel zum bestehenden MIDI-Vertrag. Die
fachliche Prüfung erfolgt gemäß LH-QA-69.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Auf 100 Ereignissen Frequenzfehler ≤2 Cent in statischen Referenzen, per-note Zuordnungen
  zu 100 % korrekt.
- **Boundary:** Given Keine spezielle Stimmung/MPE, when der Randfall verarbeitet wird, then gilt:
  Standard-MIDI-Verhalten.
- **Negative:** Given Widersprüchliche MPE-Zonen oder ungültige Frequenzen, when die Eingabe oder Konfiguration geprüft
  wird, then gilt: Fehler.

**Out-of-Scope:** MIDI 2.0 als Pflicht; dessen bisherige Soll-Priorität bleibt.

---

### LH-FA-135 — Arpeggiator

**Priorität:** Kann

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Notenfolge aus gehaltenen Events,
mindestens auf/ab/auf-ab/Zufall mit Seed, Tempo-Sync, Gatezeit, Oktavenbereich und Reset; Ereignisse separat
exportierbar. Die fachliche Prüfung erfolgt gemäß LH-QA-69.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei definierten Modi 100 % korrekte Ereignisreihenfolge und Zeitpunkt ≤1 Sample bei
  Offline-Tempoabbildung.
- **Boundary:** Given Keine gehaltenen Noten, when der Randfall verarbeitet wird, then gilt: keine Ereignisse.
- **Negative:** Given Ungültige Taktteilung oder Tempo, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Vollständiger mehrspuriger Sequencer.

---

### LH-FA-136 — Spektrale und mehrskalige Rekonstruktionsmetriken

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Log-Spectral Distance, Spektraldistanz,
Multi-Resolution-STFT-Loss und Mel-Spektraldistanz mit expliziten Referenzfenstern/Normierungen/Log-Floor; Distanzwerte
getrennt vom Samplefehler. Die fachliche Prüfung erfolgt gemäß LH-QA-70.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei unabhängiger Nachrechnung relativer Fehler ≤1e−5 oder absolut ≤1e−7 (größerer Wert);
  identische Signale haben Distanz null innerhalb 1e−7.
- **Boundary:** Given Stille, when der Randfall verarbeitet wird, then gilt: definierter Floor und endliche Ausgabe.
- **Negative:** Given Nicht vergleichbare Zeit-/Ratenverträge, when die Eingabe oder Konfiguration geprüft wird, then
  gilt: Ablehnung.

**Out-of-Scope:** Unkalibrierte Distanz als subjektive Bewertung ausgeben.

---

### LH-FA-137 — Lautheits- und True-Peak-Messung

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Integrierte, Kurzzeit- und Momentanlautheit in LUFS, True
Peak in dBTP und Lautheitsdifferenz; normbezogenes Profil nach ITU-R BS.1770 und EBU R128 mit festgelegter
Ausgabeversion, Kanalgewichten und Gating. RMS/dBFS bleibt separates Maß. Die fachliche Prüfung erfolgt gemäß LH-QA-70.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Gegen unabhängige normbezogene Referenzvektoren Abweichung ≤0,2 LU bzw. ≤0,3 dBTP.
- **Boundary:** Given Stille, when der Randfall verarbeitet wird, then gilt: nicht messbarer integrierter Wert
  ausdrücklich ausweisen.
- **Negative:** Given Unbekannte Kanalgewichtung, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler/Profil nicht anwendbar.

**Out-of-Scope:** Behauptung einer formalen externen Zertifizierung.

---

### LH-FA-138 — Gehörorientierte Filterbänke und Maskierungsmodelle

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Bark-/ERB-Bänder,
zeitlich/frequenziell dokumentierte Maskierungs- und Lautheitsmerkmale als optionale Bewertungsmodelle; bei geliefertem
Profil dessen Methode und Gültigkeitsbereich angeben; Hörbarkeit nur unter definiertem Modell schätzen. Die fachliche
Prüfung erfolgt gemäß LH-QA-70.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei unabhängig gerechneten Referenzbändern Mittenfrequenz ≤2 % und Maskierungsschwelle ±3
  dB im vereinbarten Profil.
- **Boundary:** Given Unbekannter Schalldruckpegel, when der Randfall verarbeitet wird, then gilt: relative
  Modellbewertung oder unbestimmt.
- **Negative:** Given Ungültige Frequenzen/Kalibrierung, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Universelle individuelle Hörbarkeitsgarantie.

---

### LH-FA-139 — Transienten- und räumliche Fehlerbewertung

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Getrennte Rekonstruktionsmetriken für Onset/Attack, zeitlich
ausgerichteten Pegelverlauf, Mid/Side-Verhältnis, Stereokorrelation und Laufzeitdifferenzen. Die fachliche Prüfung
erfolgt gemäß LH-QA-70.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei synthetischen Störungen Onsetfehler ≤1 ms Messabweichung, Stereo-Korrelationsfehler
  ≤0,02, Laufzeitfehler ≤1 Sample.
- **Boundary:** Given Mono oder stummes Band, when der Randfall verarbeitet wird, then gilt: räumliche Metrik nicht
  anwendbar.
- **Negative:** Given Nicht ausgerichtete Vergleichsdaten ohne deklarierte Transformation, when die Eingabe oder
  Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Globale Klangqualität allein aus Einzelmetrik.

---

### LH-FA-140 — Signalqualitätsmetriken SNR, SDR und SI-SDR

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Standardisierte Formeln, Kanalaggregation, Skaleninvarianz,
Referenzbasis und Sonderfälle dokumentieren; sowohl signalbezogene als auch skaleninvariante Rekonstruktion getrennt
berichten. Die fachliche Prüfung erfolgt gemäß LH-QA-70.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Gegen unabhängige analytische Referenzen ≤0,1 dB Abweichung; perfekte/Nullreferenzfälle
  sind explizit gekennzeichnet.
- **Boundary:** Given Stille Sollquelle oder Nullfehler, when der Randfall verarbeitet wird, then gilt: Sonderstatus
  statt NaN/Inf in JSON.
- **Negative:** Given Unpassende Zeitausrichtung/Format, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Vergleich nicht vergleichbarer Metrikdefinitionen.

---

### LH-FA-141 — Wahrnehmungsorientierte kombinierte Optimierung

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Analysis-by-Synthesis unterstützt separat gewichtete Zeit-,
Spektral-, Wahrnehmungs-, Plausibilitäts- und Komplexitätsterme (Mindest-Wahrnehmungsterm: Mel-Spektraldistanz oder
Lautheitsdifferenz nach LH-FA-136/137; Maskierung nach LH-FA-138 ist optional) mit Profil, Normierung,
Einheitenumrechnung und Vergleichbarkeit; bestehende E-/J-Modi bleiben auswählbar. Kein wörtlicher Gleichsatz von
Wahrnehmungsmodell und menschlichem Urteil. Die fachliche Prüfung erfolgt gemäß LH-QA-70.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei festen Teilwerten kombinierter Score reproduzierbar gemäß LH-QA-24; auf synthetischen
  Skalierungs-/Spektraltests darf akzeptierter Zielfunktionswert nicht steigen über 1e−8 Toleranz.
- **Boundary:** Given Gewicht null, when der Randfall verarbeitet wird, then gilt: jeweiliger Term inaktiv, harte
  Grenzen bleiben.
- **Negative:** Given Negative Gewichte/fehlende Sollnormierung, when die Eingabe oder Konfiguration geprüft wird, then
  gilt: Fehler.

**Out-of-Scope:** Erzwungene subjektive Klanggleichheit allein durch Optimierer.

---

### LH-FA-142 — Denoise und De-Hum

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Stationäre/zeitvariable
Rauschreduktion, Brummgrundfrequenz samt Harmonischen, schmalbandige und breitbandige Störmodelle; Original/Restspur und
Störprofil erhalten. Die fachliche Prüfung erfolgt gemäß LH-QA-71.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: In unabhängigen Referenzen mediane SNR-Verbesserung ≥3 dB und Brummenergie mindestens 15
  dB reduziert, Nichtzielreferenz-Pegelabweichung ≤1 dB in stationären Segmenten.
- **Boundary:** Given Kein identifizierbarer Störanteil, when der Randfall verarbeitet wird, then gilt: neutral oder
  unbestimmt.
- **Negative:** Given Ungültiges Störprofil/Gainlimit, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Garantierte verlustfreie Störgeräuschentfernung.

---

### LH-FA-143 — De-Click und De-Crackle

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Impulse und kurze Störsequenzen
erkennen, selektiv interpolieren oder modelliert rekonstruieren, Stelle und Konfidenz markieren. Die fachliche Prüfung
erfolgt gemäß LH-QA-71.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei künstlich eingefügten Clicks F1 ≥0,85 bei 2 ms Toleranz und Fehlerenergie im
  betroffenen Bereich ≥50 % reduziert bei ≥80 % der Fälle.
- **Boundary:** Given Echte perkussive Transienten oder mehrdeutige Ereignisse, when der Randfall verarbeitet wird, then
  gilt: keine erzwungene Reparatur.
- **Negative:** Given Ungültige Reparaturmaske, when die Eingabe oder Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Garantierte Unterscheidung musikalischer Transienten von Störungen.

---

### LH-FA-144 — Clipping- und Dropout-Analyse mit Reparatur

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Erkennung digitaler Übersteuerung und zusammenhängender
Aussetzer mit Sampleintervallen, dokumentierte Unbestimmtheit bei unbekannter Ursache; modellbasierte Reparatur nach
LH-FA-50 und LH-QA-29, zusätzlich markierte explizite Dropouts. Die fachliche Prüfung erfolgt gemäß LH-QA-72.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei definierten künstlichen Clipping-/Dropoutmasken F1 ≥0,90; Reparaturziele LH-QA-29
  bleiben unverändert.
- **Boundary:** Given Natürliche Stille oder unbekannte Clippingquelle, when der Randfall verarbeitet wird, then gilt:
  nicht als gesicherter Aussetzer behaupten.
- **Negative:** Given Unzulässige Maske, when die Eingabe oder Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Exakte Wiederherstellung verlorener Samples.

---

### LH-FA-145 — Wind- und Plosivlautreduktion

**Priorität:** Kann

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Gezielte spektral/zeitliche
Störklassifikation und begrenzte Absenkung tieffrequenter Wind-/Plosivanteile; Sprache/Instrumentanteile sollen erhalten
bleiben. Die fachliche Prüfung erfolgt gemäß LH-QA-71.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Auf definierten Referenzen mediane Störenergieabsenkung ≥6 dB,
  Nichtziel-SI-SDR-Verbesserung median ≥2 dB gegenüber Mischung.
- **Boundary:** Given Mehrdeutiger Bass/Plosiv, when der Randfall verarbeitet wird, then gilt: Unbestimmt.
- **Negative:** Given Ungültige Filter-/Maskenparameter, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Sicherer Nachweis störender Herkunft jeder tiefen Frequenz.

---

### LH-FA-146 — Bandbreiten- und Quantisierungsrauschrekonstruktion

**Priorität:** Kann

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Modellbasierte Ergänzung fehlender
Frequenzbänder und Reduktion bekannter Quantisierungsartefakte; rekonstruierte Anteile explizit markieren, Originalband
erhalten. Die fachliche Prüfung erfolgt gemäß LH-QA-72.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei definierten identifizierbaren Referenzen E im Zielband ≥30 % verbessert gegenüber
  Bandbegrenzungs-/Quantisierungsbaseline in ≥75 %; Originalbandabweichung E≤0,01.
- **Boundary:** Given Keine ausreichende Evidenz, when der Randfall verarbeitet wird, then gilt: keine unmarkierte
  Erfindung von Inhalt.
- **Negative:** Given Unzulässige Zielrate oder Rekonstruktionsparameter, when die Eingabe oder Konfiguration geprüft
  wird, then gilt: Fehler.

**Out-of-Scope:** Garantierte Wiedergewinnung fehlender Spektralinformation.

---

### LH-FA-147 — Verzerrungs-, Intermodulations- und Signalqualitätsmessung

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: THD, THD+N und IMD unter dokumentierten Testtonpaaren, DC,
Peak, Clippingquote, Quantisierung und Rauschboden getrennt messen; optional physikalische Kalibrierung Soll. Die
fachliche Prüfung erfolgt gemäß LH-QA-72.

**Akzeptanzkriterien:**

- **Happy Path:** Given Referenztöne mit bekannten Produkten, when die Funktion im definierten Referenzprofil ausgeführt
  wird, then gilt: absolute THD/THD+N/IMD-Abweichung ≤0,5 Prozentpunkte im gültigen Messbereich, Peak- und
  Clippingzählung exakt im digitalen Test.
- **Boundary:** Given Keine Grundtonenergie, when der Randfall verarbeitet wird, then gilt: Quotienten unbestimmt.
- **Negative:** Given Unzulässiges Testtonpaar/Nyquistverletzung, when die Eingabe oder Konfiguration geprüft wird, then
  gilt: Fehler.

**Out-of-Scope:** Physikalische SPL-Messung ohne Kalibrierung.

---

### LH-FA-148 — Multi-Rate-DSP-Verarbeitung

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Module dürfen deklarierte Audio-/Steuerraten und Oversampling
verwenden; explizite Ratenübergänge, Samplezeitabbildung und Zustandsübergabe; LH-FA-95 bleibt Konvertierungsvertrag.
Die fachliche Prüfung erfolgt gemäß LH-QA-73.

**Akzeptanzkriterien:**

- **Happy Path:** Given 48k/16k/Control-Rate-Testgraph, when die Funktion im definierten Referenzprofil ausgeführt wird,
  then gilt: Ereignis-/Zeitfehler ≤1 externer Sampleframe, Konvertierung erfüllt LH-FA-95.
- **Boundary:** Given Gleiche Rate, when der Randfall verarbeitet wird, then gilt: kein unnötiger zeitverschiebender
  Konverter.
- **Negative:** Given Inkompatible Raten ohne Konverter, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Unbegrenzte interne Samplefrequenz.

---

### LH-FA-149 — Latenzkompensation und Mehrkanalsynchronisation

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Deklarierte Modulverzögerungen, Ausgleich paralleler Pfade,
gemeinsame Zeitstempel/Sampleposition bei mehreren Kanälen und Quellen, Drift-/Lückenerkennung; physische externe Latenz
separat messen. Die fachliche Prüfung erfolgt gemäß LH-QA-73.

**Akzeptanzkriterien:**

- **Happy Path:** Given Definierte parallele Pfade mit ganzzahligen/nichtganzzahligen Verzögerungen, when die Funktion
  im definierten Referenzprofil ausgeführt wird, then gilt: Restversatz ≤0,1 Sample im gültigen Testband bzw. ≤1 Frame
  an Ereignisgrenzen.
- **Boundary:** Given Unbekannte externe Latenz, when der Randfall verarbeitet wird, then gilt: Schätzung/Unbestimmt
  statt stiller Ausrichtung.
- **Negative:** Given Widersprüchliche Zeitreferenz oder inkompatible Takte ohne Konverter, when die Eingabe oder
  Konfiguration geprüft wird, then gilt: Fehler.

**Out-of-Scope:** Garantierte Synchronität beliebig unabhängiger Hardwaretakte ohne Messung.

---

### LH-FA-150 — Sidechain-Routing und Parameter-Smoothing

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Übergreifender Audio-/Steuer-Sidechain-Vertrag, getrennte
Ports, definierte Raten, zeitliche Ausrichtung und wählbare Glättung (lineare Rampe/zeitkonstantenbezogenes Profil),
keine stille Änderung harter Parameter. Die fachliche Prüfung erfolgt gemäß LH-QA-73.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Referenzrampe trifft Endwert ≤1e−5 und Zielzeit ≤1 Sample; Sidechain-Ausrichtung wie
  LH-FA-149.
- **Boundary:** Given Glättung null oder absichtlich diskreter Parameter, when der Randfall verarbeitet wird, then gilt:
  dokumentierter Sprung.
- **Negative:** Given Falscher Porttyp oder ungültige Glättungszeit, when die Eingabe oder Konfiguration geprüft wird,
  then gilt: Fehler.

**Out-of-Scope:** Zusage knackfreier beliebiger diskreter Topologieänderung.

---

### LH-FA-151 — Dynamische Patchänderung im Betrieb

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Validierte
Patch-/Routing-Änderungen an definierten Block-/Samplegrenzen, Zustandsmigrationsregeln und expliziter Übergang
(Crossfade wenn konfiguriert), atomarer Commit oder Rücknahme. Die fachliche Prüfung erfolgt gemäß LH-QA-73.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei 40 gültigen Referenzänderungen keine verlorenen Frames; Wechselzeit ≤1 Block,
  definierter Crossfade-RMS-Fehler ≤1e−3 gegen Referenz.
- **Boundary:** Given Nicht migrierbarer Zustand, when der Randfall verarbeitet wird, then gilt: dokumentierter Neustart
  oder kontrollierte Ablehnung.
- **Negative:** Given Ungültige Zyklen/Ports, when die Eingabe oder Konfiguration geprüft wird, then gilt: altes Patch
  bleibt aktiv.

**Out-of-Scope:** Beliebige Änderungen ohne Latenz oder Übergangsstörung.

---

### LH-FA-152 — Zustands-Snapshot und Wiederaufnahme

**Priorität:** Soll

**Beschreibung:** Bei Lieferung der Funktion muss das System Folgendes bereitstellen: Versionierter Snapshot aktiver
Modulzustände, Filter-/Oszillatorphase, Puffer, Seeds, Stimmen, Zeitposition und Profil; atomar an dokumentierter
Grenze; kein ausführbarer Inhalt, Ressourcenprüfsumme. Die fachliche Prüfung erfolgt gemäß LH-QA-74.

**Akzeptanzkriterien:**

- **Happy Path:** Given Auf gleichen Build/Ressourcen, when die Funktion im definierten Referenzprofil ausgeführt wird,
  then gilt: fortgesetztes PCM gegenüber ununterbrochenem Render maximaler Samplefehler ≤1e−6, Eventposition exakt.
- **Boundary:** Given Snapshot ohne optionale nicht wiederherstellbare Adapterzustände, when der Randfall verarbeitet
  wird, then gilt: Teilstatus bzw. definierter Neustart.
- **Negative:** Given Inkompatible Version oder Ressourcenfingerprint, when die Eingabe oder Konfiguration geprüft wird,
  then gilt: Fehler.

**Out-of-Scope:** Wiederaufnahme fremder Prozessspeicher oder physischer Gerätezustände ohne Vertrag.

---

### LH-FA-153 — Deterministische Block-/Sampleverarbeitung und Rendering

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Module deklarieren Block-/Samplefähigkeit; reproduzierbares
Rendering, variierende gültige Blocklängen und EOF, gleiche Zeitreferenz und Seeds, Zeitlimit-Ausnahmen wie LH-QA-05.
Die fachliche Prüfung erfolgt gemäß LH-QA-74.

**Akzeptanzkriterien:**

- **Happy Path:** Given Für deterministische DSP-Referenzen mit 128/1024/8192 und Teilblock, when die Funktion im
  definierten Referenzprofil ausgeführt wird, then gilt: maximaler Samplefehler ≤1e−5 bei blockgrößeninvarianten
  Profilen; abweichend deklarierte Profile separat geprüft.
- **Boundary:** Given Letzter einzelner Frame oder Reset, when der Randfall verarbeitet wird, then gilt: kein Verlust
  oder alte Zustände.
- **Negative:** Given Unzulässige Blocklänge/Format, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler.

**Out-of-Scope:** Erzwungene bitgenaue Gleichheit blockabhängiger Analysefenster ohne Vergleichsvertrag.

---

### LH-FA-154 — Echtzeit-Diagnostik und Ressourcenüberwachung

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Zeitgestempelte
CPU-/Speicher-/Puffer-/Latenz-/Underrun-/Overrun-/Dropout-Ereignisse und Auslastung pro Auftrag/Modul wo messbar;
getrennte Rechen-, Beobachtungs- und Gerätelatenz; keine Audiosamples in Diagnoselogs. Die fachliche Prüfung erfolgt
gemäß LH-QA-74.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei vorsätzlich erzeugten 20 Überläufen/Lücken werden alle als Ereignis oder
  kontrollierter Abbruch gemeldet; Sampleposition ±1 Frame; Messergebnisse mit maximal 1 s Aktualisierungsintervall
  während aktivem Standardstream.
- **Boundary:** Given Keine verfügbaren Hardwaremetriken, when der Randfall verarbeitet wird, then gilt: Status
  unbekannt statt null.
- **Negative:** Given Ungültige Telemetrieeinstellung, when die Eingabe oder Konfiguration geprüft wird, then gilt:
  Fehler ohne Unterbrechung regulärer Audioverarbeitung, sofern möglich.

**Out-of-Scope:** Exakte CPU-Zuordnung asynchroner Treiber oder Hard-Realtime-Garantie.

---

### LH-FA-155 — Virtuelles DSP-Messlabor und Testsignalgenerator

**Priorität:** Muss

**Beschreibung:** Das System muss Folgendes bereitstellen: Reproduzierbare Sinus-, Mehrton-, Impuls-, Sweep/Chirp-, MLS-
und Rauschreferenzen, definierte Pegel/Phase/Seed/Zeitbezug; automatisierte Frequenzgang-, Verzerrungs-, Latenz- und
Roundtrip-Prüfung mit unabhängigen Sollprofilen und versionierten Berichten. Erweiterung von LH-FA-30, LH-QA-11. Die
fachliche Prüfung erfolgt gemäß LH-QA-74.

**Akzeptanzkriterien:**

- **Happy Path:** Given die beschriebene Referenz oder Randbedingung, when die Funktion im definierten Referenzprofil
  ausgeführt wird, then gilt: Bei mindestens 40 Referenzmessungen werden vorgegebene Frequenz/Gain/Latenz/Verzerrung
  innerhalb zugehöriger FA-Toleranz und mit reproduzierbarem Manifest ausgewiesen.
- **Boundary:** Given Stille oder unzureichende Anregung, when der Randfall verarbeitet wird, then gilt: Messung
  unbestimmt.
- **Negative:** Given Ungültiges Testsignal oder fehlende Sollreferenz, when die Eingabe oder Konfiguration geprüft
  wird, then gilt: Fehler.

**Out-of-Scope:** Externe Kalibrier-/Zertifizierungslabore ersetzen.

---

### LH-FA-156 — Lokale Web-GUI zur Dateianalyse

**Priorität:** Muss

**Lieferumfang:** Ab der ersten Auslieferung im Full-Build gemäß LH-RB-04.

**Beschreibung:** Nutzer müssen die lokale Web-GUI mit `dsp-analyser web` starten und die ausgegebene
Browseradresse auf demselben Rechner öffnen können. Die Anwendung bindet ausschließlich an 127.0.0.1.
Sie liefert alle benötigten Inhalte lokal aus. CLI und Go-API bleiben unabhängig vom Browser nutzbar.

Die Oberfläche bietet Dateiauswahl gemäß LH-FA-26, Modulwahl und Parametereingabe gemäß LH-FA-03 und
LH-FA-09, Start, Fortschritt, Fehleranzeige und Abbruch. Spektrum, Pegel, erkannte Töne und Effekte
teilen eine Zeitachse. Die Chorus-Simulation aus LH-FA-24 reagiert auf Rate, Tiefe und Grundverzögerung
getrennt vom gemessenen Verlauf. Nutzer können abgeschlossene Ergebnisse als JSON, JSONL und CSV herunterladen.

Beim Web-Start gibt die CLI zusätzlich einen einmaligen Zugangscode für den Browser aus. Nach Eingabe des
Codes bleibt die Sitzung beim Neuladen im selben Tab aktiv. Die Sitzung verarbeitet jeweils einen Auftrag.
Das Ergebnis bleibt bis zur Annahme des Folgeauftrags oder zum Serverende abrufbar.

Mit der Option `--ohne-startcode` entfällt der Zugangscode, und die ausgegebene Adresse öffnet die Sitzung direkt.
Die CLI weist dabei darauf hin, dass dann jedes Programm und jeder Nutzer desselben Rechners Zugriff hat.
Ohne diese Option verlangt jeder Web-Start den Code.

Für Übertragung und Diagnose gelten LH-FA-08, LH-FA-29 und LH-QA-13.

**Akzeptanzkriterien:**

- **Happy Path:** Bei deaktiviertem externem Netz startet der Nutzer den Web-Befehl, öffnet die angezeigte
  Adresse und wählt eine lokale Datei, zwei verfügbare Module und einen gültigen Parameterwert aus.
  Nach dem Start sieht er den Fortschritt und anschließend die Ergebnisse. Alle drei Exportformate
  entsprechen fachlich demselben CLI-Auftrag gemäß LH-QA-75. Eine Simulation verändert die angezeigte
  Modellkurve. Die exportierten Analysewerte bleiben dabei erhalten.
- **Boundary:** Beim Neuladen im selben Tab bleibt der laufende Auftrag unter derselben Kennung erreichbar.
  Die Ansicht übernimmt seinen aktuellen Stand. Ein Abbruch hat einen eigenen Abschlussstatus. Nach Ende
  des Servers sind die Sitzung und ihre Ergebnisse über die bisherige Adresse unzugänglich. Mit
  `--ohne-startcode` öffnen mehrere Tabs dieselbe Sitzung ohne Eingabe.
- **Negative:** Ein ungültiger Parameter, eine defekte oder zu große Datei und ein unzulässiger Browserzugriff
  liefern getrennt prüfbare Fehler. Der Nutzer kann nach einem korrigierbaren Eingabefehler erneut starten.
  Fremde Webseiten und andere Geräte erhalten keinen Zugriff auf Aufträge oder Ergebnisse, auch nicht mit
  `--ohne-startcode`.

**Out-of-Scope:** Fernzugriff, dauerhafte Auftragshistorie und Mehrbenutzerbetrieb. Hörprobe,
Klangwerkstatt, Messansicht und Bedienwege im Browser regelt LH-FA-157. Die Lieferpflichten der
zugehörigen Fachfunktionen an anderen Schnittstellen gelten weiter. Vom Nutzer gespeicherte Projektdateien
regelt LH-FA-158.

---

### LH-FA-157 — Erweiterte Werkstatt in der lokalen Web-GUI

**Priorität:** Soll

**Lieferumfang:** Im Full-Build als Erweiterung der Web-GUI nach LH-FA-156.

**Beschreibung:** Die lokale Web-GUI soll folgende zusätzliche Ansichten anbieten:

- Hörprobe der gewählten Datei mit Wiedergabeposition, Schleife und Sprung zu einem Befund.
- Klangansicht mit Synthesizer- und Stimmenparametern einschließlich hörbarer Vorschau nach LH-FA-56 bis LH-FA-72.
- Quellenvergleich zwischen Original, getrennten oder bearbeiteten Fassungen und deren Differenz.
- Messansicht für Spektrum, Impulsantwort eines Filters, Raumantwort und Fehlermaße nach LH-FA-136 und LH-FA-140.
- Aufgabenübersicht mit Bedienweg, Eingaben, Ergebnis und Gegenprobe je Fachaufgabe sowie Suche und Merkliste.

Jede Ansicht unterscheidet gemessene Werte, Simulationen und mitgelieferte Beispieldaten sichtbar.
Beispiele, Vorschau und Merkliste verändern weder die Quelldatei noch bestätigte Analyseergebnisse.
Nicht gelieferte Fachfunktionen erscheinen als nicht verfügbar. Zugang, Sitzung und lokale
Verarbeitung folgen LH-FA-156. Die fachliche Prüfung erfolgt gemäß LH-QA-76.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein abgeschlossener Dateiauftrag mit Zeitbefunden, when der Nutzer einen Befund wählt und die
  Schleife startet, then spielt die Hörprobe genau den zugehörigen Ausschnitt und zeigt Position und Befund gemeinsam.
- **Boundary:** Given ein Beispiel ohne zugehörigen Auftrag, when seine Ansicht geöffnet wird, then ist es als Beispiel
  gekennzeichnet und steht für den Export von Analyseergebnissen nicht zur Verfügung.
- **Negative:** Given ein unzulässiger Klang- oder Messparameter, when er eingegeben wird, then nennt die Ansicht Feld
  und Grenze und behält den letzten gültigen Stand.

**Out-of-Scope:** Live-Aufnahme und Gerätezugriff im Browser, freie Bearbeitung des Patch-Graphen, Fernzugriff,
dauerhafte Speicherung von Entwürfen und zertifizierte Messungen. Geprüfte Profile in Projektdateien regelt LH-FA-158.

---

### LH-FA-158 — Lokale Projektdatei

**Priorität:** Muss

**Lieferumfang:** Im Full-Build gemäß LH-RB-04 über CLI und lokale Web-GUI.

**Beschreibung:** Nutzer müssen zusammengehörige Aufnahmen, Analyseprofile und Ergebnisse in einer lokalen
Projektdatei ordnen, speichern und später wieder öffnen können. Die Projektdatei ist ein versioniertes
JSON-Dokument im Besitz des Nutzers. Sie enthält:

- Projektname, Projektkennung und Notizen.
- je Aufnahme Dateiname, Größe und Prüfsumme, innerhalb des Projektordners den relativen Pfad, bei RAW die
  Formatangaben, auf Wunsch eine Notiz.
- je Analyseprofil die vollständige wirksame Konfiguration nach LH-FA-09.
- je übernommenem Lauf Aufnahme, Profil, Programm- und Modulversionen, Seeds sowie Prüfsumme der Ergebnisdatei.
- Verweise mit Prüfsumme auf Signalmodelle, Annahmenprofile und Patches nach LH-FA-42, LH-FA-54 und LH-FA-72 sowie
  auf weitere lokale Dateien, die ein Profil benötigt.

Audiodaten und Ergebniswerte bleiben in ihren eigenen Dateien. Das System weist je Verweis aus, ob die Datei
unverändert vorliegt, verändert ist, fehlt oder nicht lesbar ist. Die CLI prüft beim Öffnen. Der Browser prüft, sobald
der Nutzer den Projektordner oder einzelne Dateien auswählt, und weist Verweise bis dahin als ungeprüft aus. Zu
einer Datei außerhalb des Projektordners zeigt das System den Dateinamen mit dem Hinweis „Pfad fehlt“, bis der
Nutzer die Datei angibt. Ein Lauf gelangt nur durch ausdrückliche Übernahme in das Projekt. Ein übernommener Lauf
lässt sich mit derselben Aufnahme, demselben Profil und denselben Seeds erneut starten. Speichern verändert weder
Aufnahmen noch Ergebnisdateien. Die fachliche Prüfung erfolgt gemäß LH-QA-77.

**Akzeptanzkriterien:**

- **Happy Path:** Given ein gespeichertes Projekt mit zwei Aufnahmen, einem Profil und einem übernommenen Lauf, when es
  auf demselben Rechner geöffnet und im Browser der Projektordner ausgewählt wird, then sind alle Einträge erhalten,
  die Verweise als unverändert ausgewiesen und der Lauf ist mit demselben Profil und denselben Seeds erneut startbar.
- **Boundary:** Given eine fehlende, veränderte oder ungeprüfte Aufnahme, when das Projekt geöffnet ist, then bleiben
  alle übrigen Einträge nutzbar, der betroffene Verweis nennt seinen Zustand und ein Start mit ihm ist gesperrt.
- **Negative:** Given eine beschädigte Datei, eine unbekannte Version oder ein Pfad außerhalb des Projektordners, when
  das Projekt geöffnet wird, then wird es mit konkreter Meldung abgelehnt und die Datei bleibt unverändert.

**Out-of-Scope:** Automatische Auftragshistorie, Mehrbenutzerbetrieb, Abgleich zwischen Rechnern, Versionsverwaltung,
Einbettung von Audiodaten und Speicherung ungeprüfter Entwürfe.

---

## 4. Nichtfunktionale Anforderungen und Randbedingungen

Die Muss-/Soll-/Kann-Regel aus FA-03 gilt dokumentweit. Die folgenden Zahlenwerte sind Abnahmeziele, keine bereits
nachgewiesenen Leistungswerte. Die Referenzbedingungen in LH-QA-11 gelten für alle Qualitätsmessungen. Das Dokument
bleibt Draft bis zur Freigabe durch den Auftraggeber.

### LH-QA-01 — Verarbeitungsgeschwindigkeit

- **Anforderung:** Bei 48 kHz Stereo und gleichzeitig aktivierten Grundanalyse-, Ton- und Chorus-Modulen beträgt die
  Verarbeitungszeit einer 60-sekündigen Datei höchstens 60 Sekunden auf der Linux-Referenzhardware gemäß LH-QA-11. Nach
  ausreichender Beobachtungszeit werden Zwischenergebnisse mindestens einmal pro Sekunde bereitgestellt.
- **Messmethode:** Reproduzierbarer Benchmark mit festgelegtem Referenzsignal, Hardware und Konfiguration;
  Beobachtungszeit getrennt von Rechenzeit erfassen.

### LH-QA-02 — Genauigkeit der Tonerkennung

- **Anforderung:** Auf einem vereinbarten Referenzkorpus mit ein bis vier Tönen beträgt der notenbezogene F1-Wert
  mindestens 0,90; Frequenzabweichung korrekt erkannter stabiler Töne höchstens 25 Cent im Median.
- **Messmethode:** Vergleich mit bekannten Grundtönen auf getrenntem Abnahmekorpus; eindeutige Zuordnung pro Zeitfenster
  mit maximal 50 Cent Abweichung. Unbestimmte positive Referenzfälle zählen als nicht erkannt.

Auswertung auf festen 100-ms-Fenstern, deren Mitte innerhalb eines stabilen Referenztonintervalls liegt; pro Fenster
eindeutige 1:1-Zuordnung, nicht zugeordnete Vorhersagen sind FP, nicht zugeordnete Solltöne FN. Micro-F1 über alle
Fenster; zusätzlich nach Polyphoniegrad berichten. Stille und tonlose Signale sind als Negativfenster einzubeziehen.

### LH-QA-03 — Qualität der Chorus-Erkennung

- **Anforderung:** Auf dem vereinbarten Abnahmekorpus mit ausreichend langen, definierten positiven und negativen
  Beispielen mindestens 85 % Sensitivität und 90 % Spezifität. Unbestimmte Ergebnisse zählen für die jeweilige Klasse
  nicht als korrekt.
- **Messmethode:** Konfusionsmatrix auf einem von Entwicklungsdaten getrennten Korpus mit trockenen Signalen, Chorus,
  natürlichen Schwebungen und konkurrierenden Effekten; Mono und Stereo getrennt berichten. Ergebnisse für reale
  Aufnahmen zusätzlich ausweisen.

Je Kanalmodus müssen beide Schwellen erreicht werden. Sensitivität = korrekt erkannt / alle positiven Fälle; Spezifität
= korrekt nicht erkannt / alle negativen Fälle. Unbestimmt und technische Fehler verbleiben im Nenner. Pro Clip wird der
vorab festgelegte Auswertungszeitpunkt nach ausreichender Beobachtung verwendet.

### LH-QA-04 — Genauigkeit der Parameterschätzung

- **Anforderung:** Bei mindestens 80 % der vereinbarten eindeutig identifizierbaren Ein-Stimmen-Chorus-Referenzfälle
  werden alle drei Parameter innerhalb folgender Fehlergrenzen geschätzt: Rate maximal 10 % oder 0,05 Hz (größerer
  Wert), Grundverzögerung maximal 2 ms, Tiefe maximal 1 ms. Unbestimmte Werte zählen als nicht bestanden.
- **Messmethode:** Vergleich mit bekannten Effektparametern synthetischer Referenzsignale über mindestens drei
  Modulationsperioden.

### LH-QA-05 — Reproduzierbarkeit

- **Anforderung:** Identische Eingaben, Konfigurationen und Seeds erzeugen auf derselben Build- und Laufzeitumgebung
  identische fachliche Ergebnisse bei vollständig abgearbeitetem deterministischem Schrittbudget; Laufzeitmetadaten sind
  ausgenommen. Zeitlimit- oder benutzerbedingt abgebrochene iterative Läufe dürfen sich im erreichten Zwischenzustand
  unterscheiden und sind ausdrücklich als unvollständig zu kennzeichnen (LH-QA-30).
- **Messmethode:** Wiederholte Analyse und Vergleich der fachlichen Ausgabedaten.

### LH-QA-06 — Wartbarkeit

- **Anforderung:** Jedes gelieferte Modul besitzt automatisierte Tests für Happy Path, Boundary und Negative. Ein
  zusätzliches Testmodul ist ohne Änderung bestehender Detektoren integrierbar.
- **Messmethode:** Automatisierter Testlauf und Integration eines unabhängigen Testmoduls.

### LH-QA-07 — Robustheit und Speicherbedarf

- **Anforderung:** Bei fortlaufender Analyse bleibt der Speicherbedarf nach der Aufwärmphase unabhängig von der
  Gesamtdauer begrenzt; ungültige Eingaben führen nicht zu einem unkontrollierten Programmabbruch.
- **Messmethode:** Einstündiger Streaming-Test mit Speicherprofil und Tests fehlerhafter Eingaben. Obergrenze: 256 MiB
  Prozess-RSS für Grundanalyse, Ton- und Chorus-Module; für die vollständige klassische Analyse 1 GiB, für
  Quellentrennung und Modelladapter 4 GiB. Dateibasierte Gesamtauswertungen dürfen temporäre Dateien verwenden.

RSS-Grenzen gelten für den gesamten Analyseprozess einschließlich nativer Bibliotheken und zugehöriger Kindprozesse
(Summe der RSS als konservative Messgröße); Messung mindestens einmal pro Sekunde ab Start. Die Grenze für Modelladapter
gilt bei CPU-only-Ausführung. Für den isolierten Synthese-/Residualbetrieb ohne Modelle gilt das zusätzliche Profil
LH-QA-18; mit Modellen gilt die 4-GiB-Grenze. Temporäre Dateien werden nach regulärem Abschluss oder kontrolliertem
Abbruch entfernt.

### LH-QA-08 — Weitere Effektdetektoren

- **Anforderung:** Je Effekt mindestens 85 % Sensitivität und 90 % Spezifität auf einem vereinbarten getrennten
  Abnahmekorpus; unbestimmte Fälle zählen nicht als korrekt.
- **Messmethode:** Konfusionsmatrix je Effekt, einschließlich kombinierter Effekte und trockener Referenzen.

Die Zählregeln aus QA-03 gelten je Effekt und Kanalmodus. Bei kombinierten Effekten ist jeder tatsächlich vorhandene
Effekt positiv und jeder nicht vorhandene Effekt negativ zu labeln. Referenzbereiche für die weiteren Effekte: Flanger
0,5–9 ms Grunddelay, Rate 0,1–5 Hz; Phaser 2–12 Allpass-Stufen, Rate 0,1–5 Hz; Vibrato 0,5–8 Hz, 10–100 Cent; Tremolo
0,5–10 Hz, 10–90 % Tiefe; Delay 40–1000 ms, Wet 10–50 %; Reverb RT60 0,2–3 s; Distortion mit dokumentierter
nichtlinearer Kennlinie und mindestens 1 % THD am Sinusreferenzsignal. Grenzfälle und natürliche Modulationen sind
separat auszuweisen.

### LH-QA-09 — Erweiterte Analysequalität

- **Anforderung:** Abnahmeziele: Akkordgenauigkeit mindestens 85 %, Notenereignis-F1 mindestens 0,85 bei 50 ms
  Onset-Toleranz, Refrain-Zeitfenster-F1 mindestens 0,75, Quellentrennung mediane SI-SDR-Verbesserung mindestens 3 dB
  bei vereinbarten trennbaren Mischungen. Für erweiterte Chorus-Parameter: Wet/Dry-Abweichung maximal 10 Prozentpunkte
  und korrekte Stimmenzahl in mindestens 80 % eindeutig identifizierbarer Referenzen.
- **Messmethode:** Getrennte beschriftete Referenzkorpora, Vergleich mit Sollwerten; unbestimmte Ergebnisse nicht als
  Treffer werten. Die Erreichbarkeit ist durch die Abnahmetests nachzuweisen.

Akkorde: zeitgewichtete korrekte Grundton-/Qualitätslabels einschließlich Kein-Akkord; Noten: eindeutige 1:1-Zuordnung
gleicher MIDI-Note mit Onset ≤50 ms und Offset ≤max(50 ms, 20 % Solldauer). Refrain: Micro-F1 auf festen 1-s-Fenstern
nach Mittelpunktlabel, einschließlich Nicht-Refrain. Quellentrennung: permutationsoffene 1:1-Zuordnung der zeitlich
ausgerichteten Spuren, SI-SDR-Verbesserung gegenüber der Eingangsmischung je nichtstummer Referenzquelle; fehlende
Spuren zählen als nicht bestanden, mindestens 90 % der Sollquellen müssen geliefert werden. Wet/Dry und Stimmenzahl
müssen gemeinsam in mindestens 80 % der vorab definierten identifizierbaren Fälle die genannten Grenzen erfüllen.
Stereobreite: absolute Abweichung des Side/Mid-RMS-Verhältnisses höchstens 0,1 in mindestens 80 % gültiger
Stereo-Referenzen.

### LH-QA-10 — Formatinteroperabilität

- **Anforderung:** Alle Muss-Formate besitzen automatisierte Import- bzw. Exporttests; Soll-Formate werden bei Lieferung
  analog geprüft. Verlustfreie Audio-Roundtrips erhalten Sampleanzahl, Abtastrate und Kanalzuordnung innerhalb des
  vereinbarten Datenvertrags; strukturierte Ausgaben entsprechen dem versionierten Schema.
- **Messmethode:** Referenzdateien, unabhängige Decoder bzw. Parser, Roundtrip-Tests und Schema-Validierung;
  komprimierte Formate getrennt anhand dekodierter Referenzen prüfen.

Quantisierungstoleranzen gemäß FA-31; Roundtrip-Gleichheit nur für kompatible verlustfreie Profile ohne Resampling. Bei
verlustbehafteten Formaten sind Kanalzahl, dekodierte Dauer unter Berücksichtigung dokumentierter Encoder-Verzögerung
und Lesbarkeit zu prüfen.

### LH-QA-11 — Verbindliche Referenzbedingungen

- **Anforderung:** Referenzsystem: Linux amd64, vier x86-64-vCPUs, 8 GiB RAM, CPU-only. Das Betriebssystem
  begrenzt den Messlauf einschließlich aller Kindprozesse auf 4 CPU und 8 GiB Speicher. CPU-Modell, Betriebssystem,
  wirksame Grenzen, Prüfprotokoll der Umgebung nach LH-RB-02 und Build-Version werden im Messbericht festgehalten.
  Standardanalyse: 48 kHz, Mono und Stereo getrennt, Float32, Blockgröße 1024. Die Referenzkorpora einschließlich der
  Hypothesentests werden vor Optimierung eingefroren und mit Manifest, Prüfsummen, Lizenz, Sollwerten und Generator-Seed
  versioniert. Entwicklungs- und Abnahmedaten dürfen keine gemeinsamen Ausgangsaufnahmen enthalten.
- **Messmethode:** Drei Benchmark-Wiederholungen, Median berichten; alle Genauigkeitsmessungen auf dem eingefrorenen
  Abnahmekorpus. Mindestens 100 positive und 100 negative Beispiele je Effekttyp, davon mindestens 50 je Kanalmodus;
  trockene Signale und konkurrierende oder kombinierte Effekte ohne den jeweiligen Zieleffekt als Negativfälle.
  Mindestens 200 Tonbeispiele mit gleichmäßig vertretenen Polyphoniegraden 1–4, Frequenzbereich gemäß LH-FA-05, Sinus-
  und harmonischen Instrumentensignalen, unterschiedlichen Pegeln und Überlappungen. Mindestens 100 eindeutige
  Ein-Stimmen-Chorus-Fälle mit drei LFO-Perioden, einschließlich Randwerten. Mindestens 100
  Akkord-/Transkriptionsbeispiele, 40 beschriftete Musikstücke für Refrain und 40 Mischungen mit bekannten Einzelspuren
  für Quellentrennung. Reale, rechtmäßig nutzbare Aufnahmen separat auswerten; je Kategorie mindestens 20 reale
  Beispiele, soweit die Referenzlabels objektiv bestimmbar sind. Für nicht objektiv bestimmbare Effektparameter
  ausschließlich bekannte Referenzsignale bewerten. Alle Fälle und Ausschlüsse vor dem Test festlegen. Unbestimmt zählt
  nicht als korrekter Treffer. Die Mindestgrößen sind Abnahmevorgaben, kein bereits vorhandener Datensatz.

Die Referenzhardware ist vor der ersten Leistungsabnahme durch den Auftraggeber als konkretes CPU-Modell festzulegen und
danach für Vergleiche unverändert zu verwenden; bis dahin sind Performance-Messungen vorläufig. Je Effekt und Kanalmodus
mindestens 50 positive und 50 negative Beispiele. Identifizierbarkeit und Ausschlüsse werden anhand der
Referenzkonstruktion vorab festgelegt, niemals anhand der Detektorausgabe. Mindestens 100 getrennte Beispiele jeweils
für Akkorde und Transkription; mindestens 20 Negativfenster für Tonerkennung. Alle Muss-Formate und Module erhalten
eigene Abnahmetests. Reale Daten ohne objektive Labels dienen nur explorativen Tests.

### LH-QA-12 — Streaming und Beobachtungszeit

- **Anforderung:** Für die Grundanalyse ohne iterative Optimierung beträgt die erste Ergebnislatenz höchstens 250 ms bei
  Standardbedingungen; Tonanalyse liefert erste Kandidaten innerhalb einer Sekunde. Für LFO-Parameterschätzung sind
  mindestens drei Perioden Beobachtung zulässig (bei 0,1 Hz bis 30 s); anschließend mindestens ein Update pro Sekunde.
  Vor ausreichender Evidenz wird unbestimmt gemeldet. Refrain, Quellentrennung und die iterativen Funktionen gemäß
  LH-FA-36–41 und LH-FA-44–55 dürfen dateibasiert erfolgen; keine Echtzeitgarantie für diese Module. Simultane
  Aktivierung darf die bestehenden Latenzziele der separat geprüften Grundmodule nicht verändern; die iterative
  Betriebsart hat eigene Grenzen gemäß LH-QA-18.
- **Messmethode:** Zeitgestempelter PCM-Teststrom auf dem Referenzsystem; Beobachtungszeit, Verarbeitungslatenz und
  Datenverluste getrennt messen. Bei Überlastung muss ein Fehler oder eine explizite Lückenmeldung erfolgen.

Nach ausreichender Beobachtung darf die Verarbeitung eines fälligen Updates der normalen Streamingmodule höchstens 1 s
dauern; erste Kandidaten sind keine garantierten endgültigen Klassifikationen. Die Drei-Perioden-Regel gilt auch für die
Chorus-Erkennung; bei 0,1 Hz spätestens nach 30 s Beobachtung plus 1 s Verarbeitung ein bewertetes Ergebnis, sofern
genügend Signal vorliegt.

### LH-QA-13 — Sicherheit und Datenschutz

- **Anforderung:** Keine unaufgeforderte Netzwerkübertragung, keine Audiodaten in Standardlogs, keine Netzwerklistener
  ohne explizite Aktivierung. Fehlerhafte Dateien und Streams werden kontrolliert abgewiesen; Ressourcenlimits sind
  konfigurierbar.
- **Messmethode:** Offline-Test, Prüfung der Listener und Logs, fehlerhafte und übergroße Eingaben, Prüfung von
  Authentisierung und TLS für externe Netzwerkverbindungen.

Standardlimits für Full: maximal 4 GiB Eingabedatei, maximal 8 Kanäle, maximal 192 kHz; konfigurierbare Dauer- und
Speicherlimits müssen dokumentierte Standardwerte besitzen. Fortlaufende Streams dürfen ohne festes Dauerlimit laufen,
sofern Speichergrenzen eingehalten werden. Externe Netzwerkadapter müssen unautorisierte Zugriffe ablehnen; Zugangsdaten
dürfen nicht in Logs erscheinen.

### LH-QA-14 — Synthese- und Phasengenauigkeit

- **Anforderung:** Bei 48 kHz, Mono/Stereo, stationären Sinusreferenzen 100–2000 Hz und −30 bis −6 dBFS: Frequenzfehler
  ≤0,1 %, Amplitudenfehler ≤0,2 dB, Phasenfehler ≤5° je Kanal (zirkulär). Bei gleicher Konfiguration muss
  Blockverarbeitung gegenüber Einmalverarbeitung einen maximalen absoluten Samplefehler ≤1e−5 aufweisen.
- **Messmethode:** Mindestens 40 Referenzen einschließlich verschiedener Startphasen, Kanalphasen, Blockgrößen
  128/1024/8192 und Teilblöcke; analytische Sollwerte; keine nachträgliche Phasen- oder Zeitoptimierung beim Vergleich.

### LH-QA-15 — Rekonstruktionsqualität

- **Anforderung:** Für nichtstummes Original x und Modell h gilt E = Summe((x−h)²)/Summe(x²) über alle Samples/Kanäle;
  bei Stille ist stattdessen der absolute RMS-Fehler zu verwenden (≤1e−6). Für mindestens 90 % der synthetischen,
  deterministischen harmonischen Referenzen E ≤0,01 (−20 dB).
- **Messmethode:** Mindestens 100 Referenzen mit 1–4 Tönen, variierenden Hüllkurven und Phasen, einschließlich Stereo;
  keine freie nachträgliche Pegel- oder Zeitausrichtung. Stochastische Anteile separat über bandbezogenen RMS-Pegel (±3
  dB in mindestens 80 % der nichtstummen vorab definierten Oktavbänder) und Hüllkurve bewerten; keine samplegenaue
  Rauschrekonstruktion verlangen.

### LH-QA-16 — Residualkonsistenz

- **Anforderung:** Für endliches Float32-PCM mit |x|, |h| ≤ 1 gilt max|x−(h+r)| ≤ 2e−6; für größere zulässige Werte
  relative Toleranz 2e−6 bezogen auf max(1,|x|,|h|,|r|). Framezahl und Kanalzuordnung müssen exakt übereinstimmen. Keine
  NaN/Inf-Ausgaben.
- **Messmethode:** Mindestens 100 Testvektoren inkl. Stille, exakt passenden Komponenten, Gegenphase, Stereo und
  Teilblöcken; Prüfung vor Quantisierung. Rundungsfehler bei Datei-Export gesondert nach LH-FA-31.

### LH-QA-17 — Iterative Verbesserung und schwache Komponenten

- **Anforderung:** Bei Standardzielfunktion steigt E zwischen akzeptierten Revisionen nicht um mehr als 1e−8 absolut;
  bester Zustand ist abschließend verfügbar. Auf mindestens 80 % von 60 Referenzen mit verstimmten Startparametern sinkt
  E gegenüber dem Start um mindestens 50 %. Bei mindestens 80 % von 60 getrennten Zweiton-/Obertonmischungen mit 12–24
  dB Pegeldifferenz und mindestens 100 Cent Abstand werden beide Grundtöne innerhalb 50 Cent erkannt.
- **Messmethode:** Referenzen vorab einfrieren, Iterationsverlauf und finalen Zustand vergleichen; auch eine
  nichtiterative Baseline berichten. Nicht identifizierbare Fälle vorab definieren; Fehler oder unbestimmte Pflichtfälle
  zählen als nicht bestanden.

### LH-QA-18 — Begrenzte Optimierung und Stabilität

- **Anforderung:** Im CPU-only-Profil LH-QA-11: klassische iterative Referenzanalyse einer 30-s-Stereo-Datei höchstens
  120 s, maximal 1 GiB Summen-RSS, maximal 32 bewertete Schritte je Abschnitt, maximal 4096 Modellkomponenten je
  Abschnitt (konfigurierbar nach unten). Standard-Zeitlimit 120 s je Auftrag, Abbruch spätestens 2 s nach Limit oder
  Nutzeranforderung, Ausgabe des besten gültigen Zustands oder explizit kein Ergebnis. Temporäre Dateien standardmäßig
  höchstens 4 GiB.
- **Messmethode:** Drei Wiederholungen mit 30-s-Referenz, Median für Laufzeit, jede Wiederholung muss Ressourcen- und
  Abbruchgrenzen einhalten. Außerdem erzwungene Divergenz, Zeitlimit, Speicherlimit, Abbruch, Stille und Reset prüfen.
  Keine Echtzeitpflicht für iterative Funktionen; beim Streaming nur begrenzte Fenster oder dateibasierte
  Weiterverarbeitung nach Abschluss.

### LH-QA-19 — Qualität der Effektrekonstruktion

- **Anforderung:** Je unterstütztem Effekt müssen mindestens 90 % der deterministischen Vorwärtsreferenzen mit bekannten
  Parametern den normierten quadratischen Fehler E ≤0,01 gegenüber dem unabhängig erzeugten Sollsignal erreichen;
  mindestens 20 Fälle je Effekt (10 Mono, 10 Stereo). Referenzprofil, Initialzustand, Effektparameter, Verlauf und
  Nachhallzeitraum werden vorab festgelegt.
- **Messmethode:** Unabhängig berechnete Referenzen mit parametrischem Chorus, Flanger, Phaser, Vibrato, Tremolo, Delay,
  Reverb und Distortion aus den Bereichen LH-FA-06/23 und LH-QA-08; Abgleich auf gemeinsamer Zeitachse, einschließlich
  Tail. Kein nachträgliches Anpassen von Phase oder Gain.

### LH-QA-20 — Selektive Bearbeitungsqualität

- **Anforderung:** Bei identifizierbaren additiven Referenzen mit Zielanteil z und Nichtzielanteil n muss für mindestens
  80 % der Fälle die bearbeitete Ausgabe y bei vollständiger Entfernung einen Fehler ||y−n||²/||z||² ≤0,1 erreichen und
  ||y−n||²/||n||² ≤0,01 (beide Sollanteile nichtstumm); dies entspricht Fehlergrenzen relativ zu Ziel- und
  Nichtzielenergie, nicht einem Beweis perfekter Isolation. Für die Effektdämpfung gilt bei bekannter trockener Referenz
  s und Eingang x: ||y−s||²/||x−s||² ≤0,5 bei mindestens 80 % je Effekt der vorab als identifizierbar definierten
  Blindfälle mit positiver Differenzenergie. Bei x = s entfällt der Quotient. Diese Fälle werden separat berichtet
  und zählen weder zur 80-%-Quote noch zur Mindestzahl von 20 Bearbeitungsfällen je Effekt. Für alle Fälle zusätzlich
  den Fehler gegenüber s gemäß LH-QA-15 berichten. Bei veränderten Parametern muss der Fehler relativ zur unabhängigen
  neu parametrisierten Sollausgabe ≤0,1 bei mindestens 80 % dieser Fälle sein.
- **Messmethode:** Mindestens 60 additive Fälle, einschließlich Noten, Instrumenten/Stimmen, Transienten und Rauschen
  mit bekannten Spuren; mindestens 20 identifizierbare Bearbeitungsfälle je Effekt (Mono/Stereo ausgeglichen). Trockene
  Sollsignale sind im Blindtest nicht als Eingang zugänglich. Mindestens 20 zusätzliche mehrdeutige/nichtinvertierbare
  Fälle zur Prüfung des Unbestimmt- und Schutzverhaltens. Originalbytes vor/nach Bearbeitung vergleichen; keine
  ungemeldete Normalisierung oder Überschreibung.

### LH-QA-21 — Modellinteroperabilität und Wiederholbarkeit

- **Anforderung:** Alle verpflichtenden klassischen Modelltypen müssen einen Export/Import ohne fachlichen Feldverlust
  bestehen. Auf identischer Build- und Laufzeitumgebung muss die erneute Synthese mit gleichen Seeds und Parametern
  gegenüber der ursprünglichen Rekonstruktion maximal 1e−6 absoluten Samplefehler bei nominalem Wertebereich aufweisen;
  Sampleanzahl, Abtastrate und Kanalzahl sind exakt.
- **Messmethode:** Mindestens 40 kombinierte Modelle, alle Pflichtmodelltypen, fehlende optionale Residuen,
  versionsinkompatible Modelle, ungültige Parameter und Ressourcenlimits prüfen; eine autonome Resynthese ohne
  Originalaufnahme und ohne Netzwerk durchführen.

### LH-QA-22 — Modellprofil- und Vorwärtsvertrag

- **Anforderung:** Alle zehn Pflichtfamilien und Quellannahmen gemäß LH-FA-44 müssen validierbare Profile besitzen. Für
  Kompressor: Threshold −36 bis −6 dBFS, Ratio 1:1–8:1, Attack 1–100 ms, Release 20–1000 ms; EQ: 1–4 parametrische
  Peak-Filter, 80–8000 Hz, Gain −12 bis +12 dB, Q 0,5–4 bei 48 kHz. Für diese beiden zusätzlichen Familien muss auf
  mindestens 90 % je 20 unabhängigen deterministischen Vorwärtsreferenzen E ≤0,01 nach LH-QA-15 erreicht werden; die
  bestehenden acht Familien folgen LH-QA-19.
- **Messmethode:** Testprofile mit expliziter Kennlinie, Detektor-/Filterdefinition, Zuständen und Parametern vorab
  einfrieren, Mono/Stereo ausgeglichen. Zusätzliche Rand-, ungültige und widersprüchliche Profile je Familie; alle
  harten Grenzen und Einheiten müssen korrekt interpretiert werden.

### LH-QA-23 — Hypothesenerzeugung und Vorgabentreue

- **Anforderung:** 100 % der generierten Kandidaten in mindestens 60 synthetischen oder rein deklarativen
  Suchraumszenarien erfüllen harte Vorgaben; bei vollständig aufgezählten kleinen Suchräumen (höchstens 12 zulässige
  diskrete Strukturen) werden alle Strukturen innerhalb des Budgets erzeugt, einschließlich Dry bei offenem Profil und
  Wiederholungen, wenn erlaubt.
- **Messmethode:** Mit unabhängiger Soll-Aufzählung prüfen; Parametergrenzen, feste Werte, erzwungene/ausgeschlossene
  Effekte, leere Kette und widersprüchliche Profile berücksichtigen. Für größere Räume expliziten Abdeckungsstatus
  prüfen; nicht erhobene Kandidaten gelten nicht als ausgeschlossen.

### LH-QA-24 — Bewertungs- und Regularisierungskonsistenz

- **Anforderung:** Bei gleicher Eingabe, Profil und Kandidatenrekonstruktion ist der dokumentierte J-Wert aus Teilwerten
  bis auf 1e−8 absolut oder 1e−6 relativ (größerer Wert) reproduzierbar. Bei 40 kontrollierten Paaren mit identischem
  E/R/P und unterschiedlicher C muss bei λC > 0 stets das einfachere Modell einen niedrigeren Score erreichen; bei λC =
  0 muss Gleichwertigkeit gelten.
- **Messmethode:** Unabhängige Nachrechnung, wiederholte Rangbildung; zusätzlich mindestens 40 Referenzfälle mit
  voneinander getrennten Fixierungs- und Auswertungsbereichen oder unabhängigen Signalen mit identischer Effektkette.
  Für Validierung dürfen Effektparameter und deren Auswahl nicht am Validierungssignal nachoptimiert werden;
  Quellparameter dürfen nach einem vorab festgelegten Verfahren neu geschätzt werden. Bei rein dateibasiertem Fit ohne
  unabhängige Validierung Ergebnis ausdrücklich als In-Sample kennzeichnen; keine Generalisierungsbehauptung.

### LH-QA-25 — Erkennung von Effektketten

- **Anforderung:** Auf mindestens 120 vorab definierten identifizierbaren Blindreferenzen mit null bis drei Stufen aus
  den zehn Familien erreicht exakte geordnete Typfolge Top-1 ≥60 % und Top-5 ≥85 %. Wiederholte Effekte werden als
  einzelne Stufen gezählt; Reihenfolge und Länge müssen übereinstimmen. Top-5 umfasst maximal fünf tatsächlich bewertete
  konkrete Ketten, bei numerischem Gleichstand deterministisch nach kanonischer Kandidatenkennung geordnet; Top-1 zählt
  nur bei eindeutiger Rangspitze außerhalb der Toleranz aus LH-QA-26. Eine Dry-Referenz ist die leere Kette. Unbestimmt
  oder nicht untersuchte richtige Ketten zählen als Fehlschläge.
- **Messmethode:** Mindestens 20 Dry-, 20 Einzel-, 40 Doppel- und 40 Dreifachketten, Mono/Stereo ausgeglichen; alle
  Familien mindestens zehnmal vertreten (über Stufen), mindestens 20 Fälle mit Wiederholung; geeignete Bereiche gemäß
  LH-QA-08/19/22. Unterscheidbarkeit vorab anhand unabhängiger Vorwärtsmodelle und Profile dokumentieren, keine
  Sollkette im Blindinput. Für zusätzliche 40 vorab als äquivalent/mehrdeutig definierte Fälle gilt LH-QA-26.

### LH-QA-26 — Mehrdeutigkeit und Sensitivität

- **Anforderung:** Für mindestens 90 % der 40 mehrdeutigen Referenzen aus LH-QA-25 wird keine eindeutige Reihenfolge
  behauptet. Bei vergleichbaren Kandidaten gilt |J1−J2| ≤ max(1e−6, 0,01·max(|J1|,|J2|)) als Score-Gleichwertigkeit,
  nicht als physischer Äquivalenzbeweis. Nicht untersuchte Alternativen oder fehlende Validierung müssen als solche
  erkennbar sein. Bei mindestens 40 lokalen Sensitivitätstests werden für jeden getesteten freien Parameter die
  zulässigen Störwerte und J-Änderungen nachvollziehbar berechnet; relative/absolute Rechentoleranz wie LH-QA-24.
- **Messmethode:** Vorab definierte kommutierende Ketten, identische Vorhersagen, Gain-Mehrdeutigkeit und beschränkte
  Suche prüfen. Standard-Störung ±1 % der Breite des endlichen Parameterbereichs, begrenzt auf zulässige Werte;
  einseitig an Grenzen; bei unbeschränktem Bereich dokumentierte positive Schrittweite. Statistische Intervalle bei
  Lieferung separat auf unabhängigen Fällen mit bekannter Wahrheit und dokumentierter empirischer Abdeckung prüfen;
  keine nominelle Wahrscheinlichkeit ohne Kalibrierung behaupten.

### LH-QA-27 — Gemeinsames Hypothesenbudget

- **Anforderung:** Für klassische Hypothesensuche gilt auf dem CPU-only-Profil LH-QA-11: standardmäßig höchstens 32
  bewertete Schritte je Analyseabschnitt je Kandidat gemäß LH-QA-18, zusätzlich maximal 64 verschiedene
  Kandidatenstrukturen und 256 vollständige Vorwärts-/Score-Auswertungen je Auftrag einschließlich Verfeinerung und
  Sensitivitätsauswertung, maximal 3 Effektstufen, 120 s Gesamtzeit, 1 GiB Summen-RSS, 4 GiB temporäre Dateien. Die
  Anzahlgrenzen sind nach unten konfigurierbar; Erweiterung der Kandidaten-/Schritt- und Kettenlängengrenze nach oben
  nur ausdrücklich unter endlichen Grenzen und dokumentierten Limits; bestehende Standard-Zeit-, Speicher- und temporäre
  Dateigrenzen gelten weiterhin für die Abnahme. Abbruch innerhalb 2 s nach Zeitlimit oder Nutzeranforderung; bestes
  gültiges Ergebnis oder explizit keines. Full mit Modelladaptern behält die 4-GiB-RSS-Grenze aus LH-QA-07.
- **Messmethode:** Drei Wiederholungen eines 30-s-Stereo-Referenzauftrags und mindestens zehn erzwungene
  Budget-/Abbruch-/Divergenzfälle; alle Limits auch bei paralleler Kandidatenbewertung gemeinsam zählen. Zeitlimit und
  Teilergebnis sind kein Nachweis erfolgreicher Genauigkeitsabnahme; die Pflichtkorpora aus QA-25/28/29 werden im
  dokumentierten Standardprofil geprüft. Normale Streaming-Analyse bleibt separat bewertet.

### LH-QA-28 — Gemeinsame Optimierung und Verfeinerung

- **Anforderung:** Unter Standard-Hypothesenzielfunktion darf J akzeptierter Revisionen nicht um mehr als 1e−8 absolut
  steigen; bei mindestens 80 % von 60 vorab identifizierbaren Referenzen mit absichtlich abweichenden Quell- und
  Effektstartparametern muss J gegenüber der initialen Schätzung um mindestens 30 % sinken und E darf nicht schlechter
  als initial sein. Harte Grenzen gelten in jedem akzeptierten Schritt. Die reine Fehleroptimierung folgt weiterhin
  LH-QA-17; bei nichtnull Regularisierung werden E und J getrennt berichtet.
- **Messmethode:** Eingefrorene unabhängige Referenzen, definierte positive Startfehler, Startwerte und Gewichte;
  Blindoptimierung ohne trockene Sollspur. Vergleich mit nichtadaptiver Baseline; mindestens 20 zusätzliche Fälle mit
  fehlender neuer Evidenz oder Fixierungen zur Prüfung des Stopps und der Vorgabentreue.

### LH-QA-29 — Qualität modellbasierter Wiederherstellung

- **Anforderung:** Bei mindestens 80 % je 40 vorab identifizierbarer harmonischer Referenzen mit Clipping bzw. kurzen
  bekannten Samplelücken muss der normierte quadratische Fehler in den verlorenen Bereichen gegenüber einer vorab
  festgelegten einfachen Baseline um mindestens 30 % sinken; Baseline: unverändertes geclipptes Signal bzw. lineare
  Interpolation der Lücke. Referenzen haben nichtstummen Sollbereich und positiven Baselinefehler. Beobachtete
  unveränderte Samples außerhalb der Zielbereiche bleiben im reinen Reparaturmodus innerhalb LH-QA-16; global
  modellierte Ausgaben werden als solche gekennzeichnet.
- **Messmethode:** Blindtest gegen trockene bekannte Sollsignale, Lücken 1–20 ms und Clipping-Schwellen 0,3–0,8 des
  normierten Spitzenwerts, Mono/Stereo ausgeglichen. Zusätzliche je 20 explorative Beispiele für Nachhall,
  Bandbegrenzung und nichtinvertierbare Effektketten, inklusive negativer/unbestimmter Fälle; alle müssen korrekte
  Herkunftskennzeichnung und Erhalt des Originals zeigen. Selektive De-FX-Güte bleibt gemäß LH-QA-20 verpflichtend;
  keine empirisch unbegründete Garantie für neue unidentifizierbare Fälle.

### LH-QA-30 — Profilinteroperabilität und Reproduzierbarkeit

- **Anforderung:** Bei mindestens 40 gültigen Profil-/Hypothesenroundtrips bleiben sämtliche fachlichen Annahmen,
  Gewichtungen, Fixierungen, Modellversionen, Provenienz und Unsicherheitsfelder erhalten. Auf identischer
  Build-/Laufzeitumgebung mit gleichen Ressourcen, Seeds und vollständig ausgewertetem festem Schrittbudget muss die
  Rangfolge inklusive Gleichstandskennzeichnung identisch sein; Score-Toleranz gemäß LH-QA-24, Resynthese gemäß
  LH-QA-21. Zeitbedingt unvollständige Läufe müssen statt erzwungener Identität ihren Teilergebnisstatus ausweisen.
- **Messmethode:** JSON-Schema- und semantischer Roundtrip, Offline-Wiederholung, mindestens 20 ungültige
  Versionen/Profile/Ressourcenverweise; Nutzerbeschränkungen mit CLI/YAML-Vorrang, Inkompatibilität und Prägung als
  Nutzerannahme prüfen. Keine impliziten Downloads oder Codeausführung.

### LH-QA-31 — Oszillator- und additive Synthesegenauigkeit

- **Anforderung:** Unter Referenzbedingungen LH-QA-11 und 100–2000 Hz: Sinusfrequenzfehler ≤0,1 %, Amplitudenabweichung
  ≤0,2 dB und zirkulärer Phasenfehler ≤5° wie LH-QA-14. Additive deterministische Referenzen mit bis 32 darstellbaren
  Teiltönen: E ≤0,001 gemäß LH-QA-15. Pulsweite 10–90 %: Abweichung ≤2 Prozentpunkte bezogen auf die nominale Periode;
  Sync-/Reset-Zeitfehler ≤1 Sampleframe.
- **Messmethode:** Mindestens 60 analytische Referenzen, alle Pflichtwellenformen, Mono/Stereo, mehrere Phasen,
  Blockgrenzen und Sync. Frequenzen/Teiltöne mit ausreichend Abstand zu Nyquist; Rauschgeneratoren gesondert nach
  LH-QA-35 prüfen.

### LH-QA-32 — Modulationsgenauigkeit

- **Anforderung:** Für AM, FM, PM und Ringmodulation im vorab bandbegrenzten analytischen Referenzbereich (Träger
  200–2000 Hz, Modulator 20–500 Hz, AM-Tiefe 0–1, FM/PM-Index 0–5): E ≤0,001 in mindestens 95 % je 20 harmonischen
  Referenzen, Träger-/Modulationsfrequenzfehler ≤0,1 %, relevante Sollseitenbänder ab −40 dBc mit Pegelabweichung ≤1 dB.
- **Messmethode:** Vergleich mit unabhängig erzeugten analytischen Zeitverläufen (FM über integrierte Momentanfrequenz)
  und Spektren, feste Initialphase, keine nachträgliche Ausrichtung; relevante Seitenbänder müssen innerhalb der
  dargestellten Bandbreite liegen. Nullmodulation und Grenzfälle separat prüfen.

### LH-QA-33 — Wavetable-, Sample-, Granular-, Spektral- und Vektorsynthese

- **Anforderung:** Für deterministische Pflichtprofile: Wavetable- und Vektor-Interpolation bei bekannten Daten maximal
  absoluter Samplefehler ≤1e−5 gegenüber dokumentierter Interpolations-/Mischsemantik, Samplewiedergabe ohne
  Transposition bitgenau für Float32 ohne Gainänderung, Transposition stabiler Sinusreferenz ≤5 Cent, Grainstart/Dauer
  ≤1 Sampleframe Abweichung, Spektralkomponenten mit bekannter Phase E ≤0,001.
- **Messmethode:** Mindestens 20 Fälle je der fünf Familien (Mono/Stereo gemäß jeweiligem Modulprofil); unabhängige
  Referenzrechnung, Loop- und Endgrenzen, Interpolationsstützpunkte sowie Seed-Wiederholung, keine freie nachträgliche
  Zeitausrichtung.

### LH-QA-34 — Filter- und Resonanzgenauigkeit

- **Anforderung:** Im linearen, zeitinvarianten Referenzprofil bei 48 kHz und Mitten-/Grenzfrequenz 80–8000 Hz liegt die
  Grenz-/Mittenfrequenz innerhalb ±2 % der unabhängigen Profilreferenz. Betragsabweichung an vorab festgelegten
  Pass-/Übergangsbandmesspunkten mit Sollpegel ≥−40 dB: ≤1 dB; Sperrbandpunkte mit Sollpegel <−40 dB: mindestens 35 dB
  Dämpfung. Bei Allpass ≤0,2 dB Betragsabweichung und ≤5° zirkulärer Phasenabweichung an Messpunkten mit definiertem
  Sollphasenverlauf.
- **Messmethode:** Mindestens 10 Fälle je Pflichtfiltertyp einschließlich Ladder- und State-Variable-Modell im linearen
  freigegebenen Profil; unabhängige Impuls-/Frequenzgangreferenzen, eindeutige Definition je Filtertyp; keine
  Tiefpass-Grenzfrequenzsemantik auf Allpass erzwingen. Nichtlinearer Ladder und Selbstoszillation zusätzlich gemäß
  LH-QA-37. RC-, Ordnungs-, Dioden-/OTA-, Multimode- und Topologiereferenzen sowie dynamische Filter werden durch
  LH-QA-45–50 zusätzlich geprüft; LH-QA-34 gilt weiterhin für die linearen Pflichtfiltertypen mit typenadäquatem
  Profil, nicht als Messvorschrift für zeitvariable oder sättigende Filter.

### LH-QA-35 — Physikalische und statistische Klangmodelle

- **Anforderung:** Saite, Luftsäule und Modalresonatoren: definierte dominante Resonanzfrequenzen ≤2 % Abweichung,
  modellbezogenes RT60 binnen ±15 % bei nichtstummen stabil abklingenden Referenzen. Weißes/rosa/braunes Rauschen:
  mittlere spektrale Leistungsdichtesteigung in 100–8000 Hz innerhalb ±1,5 dB/Oktave um 0/−3/−6 dB/Oktave auf unabhängig
  definierten 30-s-Referenzstatistiken; Seed-Reproduzierbarkeit gemäß LH-QA-41. Analogdrift: dokumentierter RMS-Wert
  der Frequenzabweichung über vorab festgelegtes Zeitfenster binnen ±20 % (bei aktivem nichtnull Ziel); Waveshaping: E
  ≤0,001 für unabhängige statische Kennlinien ohne Oversamplingunterschied.
- **Messmethode:** Je mindestens 20 Fälle für Saite, Luftsäule, Modalsynthese, Waveshaping und Drift; je Rauschfarbe
  mindestens 10 Seeds; Messmethode und Normalisierung vorab definieren. Keine samplegenaue Vorhersage ungesäter
  Naturgeräusche.

### LH-QA-36 — Hüllkurven- und Modulationsroutengenauigkeit

- **Anforderung:** Für stückweise definierte Referenzhüllkurven und Steuersignale: Ereignis-/Segmentgrenzen innerhalb
  max(1 Sampleframe, 1 ms), normierter Pegel bzw. Steuersignalfehler ≤0,01 absolut; LFO-Frequenzfehler ≤0,1 % nach
  ausreichender Beobachtung. Summen-/Skalierungswerte der Modulationsmatrix innerhalb 1e−5 normierter Einheiten, sofern
  nicht explizit quantisiert.
- **Messmethode:** Mindestens 40 ADSR-/Mehrsegment-/Retrigger-/Step-/LFO-/Zufallsfälle sowie mindestens 20 Matrixfälle
  mit mehreren Quellen, Grenzwert und Nulltiefe. Unabhängige Kurvenreferenzen für definierte Interpolation,
  LFO-Testdauer mindestens drei Perioden; Tests bei wechselnden Blockgrößen.

### LH-QA-37 — Numerische Stabilität und Feedbackschutz

- **Anforderung:** Für alle gültigen Referenzpatches keine NaN/Inf, keine unerlaubten algebraischen Zyklen und kein
  ungemeldetes Überlaufen; interne absolute Floatwerte standardmäßig höchstens 16 im Syntheseauftrag. Bei Überschreitung
  muss Verarbeitung kontrolliert stoppen oder eine ausdrücklich konfigurierte Begrenzung melden; Aussteuerung ins
  Ausgabeformat gemäß LH-FA-31. Kontrollierte Selbstoszillation bleibt in vorab definiertem Amplitudenbereich des
  Profils.
- **Messmethode:** Mindestens 100 gültige/ungültige Routing- und Feedbackfälle, darunter verzögerte Schleifen, Nullgain,
  Selbstoszillation, Resonanzextrema, starke Sättigung, Modulationszyklen, Bereichsverletzungen und 60-min-Dauertest des
  Referenzpatches. Kein akustisches Hardwarefeedback.

### LH-QA-38 — Polyphonie, Rechenleistung und Ressourcen

- **Anforderung:** 16 Stimmen bei 48 kHz Stereo und Block 1024 für einen festgelegten einfachen Referenzpatch (je Stimme
  zwei bandbegrenzte Oszillatoren, ADSR, Tiefpass, ein LFO, VCA; gemeinsamer Stereo-Mixer) in CPU-only-Profil LH-QA-11:
  60 s Audio in ≤60 s, Summen-RSS ≤512 MiB, keine verlorenen Noten; für lokale Echtzeit-Synthese dieses Profils p95 Zeit
  von eingegangenem, sofort fälligem MIDI-Ereignis bis zum erzeugten PCM-Block mit seinem ersten Ausgabesample ≤50 ms
  ohne externe Gerätelatenz. Ein physisches Audioausgabegerät bleibt Soll nach LH-FA-31; gemessen wird an der digitalen
  Ausgabeschnittstelle. Standardgraphbudget 256 Module/512 Verbindungen je Patch, 128 aktive Stimmen als konfigurierbare
  Obergrenze (keine Leistungszusage), 4096 aktive Modulinstanzen je Auftrag; Gesamt-RSS für klassische komplexe Synthese
  ≤1 GiB, native Modelle ≤4 GiB.
- **Messmethode:** Drei Wiederholungen, Median Laufzeit, p95 auf mindestens 200 zeitgestempelten Ereignissen, separate
  Messung externer Gerätelatenz; Voice-Stealing, Sustain, gleiche Noten, Wechsel der Blockgröße und 60-min-Stresstest.
  Sample-/Wavetable-/Grain-Puffer zählen mit; Graph-, Stimmen- und Dateigrenzen sind vor Renderstart soweit möglich zu
  validieren. Iterative Patchsuche bleibt gemäß LH-QA-27 getrennt.

### LH-QA-39 — MIDI- und Automationszeitgenauigkeit

- **Anforderung:** Für vorher bekannte zeitgestempelte SMF-/API-Ereignisse und Automation maximal 1 Sampleframe
  Abweichung gegenüber definierter Originalzeitachse; SMF-Ausgabe behält die frühere 10-ms-Quantisierungstoleranz nach
  LH-FA-13. Pitch Bend und CC müssen der dokumentierten Zuordnung entsprechen, normierter Zielfehler ≤1e−5 bzw.
  innerhalb eines MIDI-Quantisierungsschritts. Keine hängenden Stimmen nach All Sound Off (innerhalb eines Blocks);
  reguläres All Notes Off folgt dokumentierter Release-Semantik.
- **Messmethode:** Mindestens 100 Ereignisfolgen einschließlich simultaner Events, Tempo-/Pitch-Bend-Änderung, Sustain,
  mehrfachen gleichen Noten, API/SMF und Full-ALSA-Liveadapter. Bei Liveevents tatsächliche Ankunftszeit und interne
  Scheduling-Zeit messen, keine Samplegenauigkeitszusage für externe Hardware.

### LH-QA-40 — Aliasing-Unterdrückung und Oversampling

- **Anforderung:** Für definierte stationäre Rechteck-/Säge-/PWM-, Sync-, FM- und Waveshaping-Referenzen im
  Qualitätsprofil bei 48 kHz (4×/8× oder anderes dokumentiertes Bandbegrenzungsverfahren) muss die Summe der eindeutig
  identifizierbaren Aliasbin-Energien relativ zur in-band Sollsignalenergie in mindestens 90 % der Fälle je Familie ≤−50
  dB betragen. Bei Fällen ohne isolierbare Aliasbins wird ersatzweise E ≤0,01 gegen unabhängige hochratige bandbegrenzte
  Referenz geprüft, nicht als reines Aliasmaß bezeichnet. Dokumentierte interne Latenzabweichung nach Kompensation ≤1
  externer Sampleframe.
- **Messmethode:** Mindestens 20 vorab festgelegte periodische Fälle je Familie, davon mindestens zehn mit eindeutig
  isolierbaren Aliasbins; die Ersatzmetrik wird getrennt berichtet und muss in mindestens 90 % ihrer eigenen Fälle je
  Familie erfüllt sein; kohärente Auswertungsfenster, analytisch oder per unabhängigem 32×-Referenzrenderer berechnete
  Sollspektren; Frequenzen und Modulations-/Sättigungsparameter vorab einfrieren, gewünschte Harmonische nicht als Alias
  zählen. Oversampling 1×/2×/4×/8× auf Funktion, Zeitbezug und Ressourcen testen; keine universelle −50-dB-Garantie bei
  beliebigem Patch.

### LH-QA-41 — Patch- und Preset-Roundtrip

- **Anforderung:** Alle Pflicht-Modultypen, Graphen, Matrixrouten, Stimmen-/Ereigniszuordnung, Seeds und vertonte
  Referenzen müssen ohne fachlichen Feldverlust exportier- und importierbar sein. Auf identischer
  Build-/Laufzeitumgebung mit denselben Ressourcen, Eingangsereignissen und Seeds: maximaler absoluter Samplefehler
  ≤1e−6 im nominalen Bereich, identische Framezahl, Rate und Kanalzuordnung.
- **Messmethode:** Mindestens 60 Patchroundtrips mit allen Pflichtfamilien, einschließlich Hybrid, Seed/Rauschen,
  Sample-/Wavetable-Referenzen und Automation; Offline-Resynthese ohne Originalaufnahme außer ausdrücklich benötigten
  zugelassenen Sample-Ressourcen. Mindestens 20 defekte/inkompatible/ressourcenüberschreitende Patches auf kontrollierte
  Ablehnung prüfen.

### LH-QA-42 — Syntheseverfahren-Erkennung

- **Anforderung:** Auf mindestens 120 vorab definierten identifizierbaren Blindreferenzen: Micro-F1 ≥0,80 für
  Mehrfachlabels der Pflicht-Familien (additiv, subtraktiv, AM, FM/PM als Äquivalenzgruppe, Ring, Wavetable, Sampling,
  Granular, Waveguide/physikalisch, modal, spektral, Vektor, Waveshaping; Gruppen und zulässige Mehrfachlabels vorab
  festlegen). Zusätzlich mindestens 40 Hybrid-/Mehrdeutigkeitsreferenzen: ≥90 % korrekte Kennzeichnung von
  Mehrdeutigkeit in vorab als nicht eindeutig definierten Fällen, und mindestens 40 Negativbeispiele: ≥90 % ohne
  unberechtigte gesicherte Familienbehauptung. Unbestimmte Pflichtfälle zählen als FN, keine korrekte Herkunft allein
  aus Klangähnlichkeit.
- **Messmethode:** Getrennte Entwicklungs- und Abnahmepatches mit unabhängigen Renderern und vorab beschrifteten
  Familien; je Familienlabel mindestens zehn positive identifizierbare Vorkommen (Mehrfachlabels zulässig), Mono/Stereo
  ausgewogen; keine Original-Patchdaten an den Blindanalysator. Labels müssen unabhängig genug sein, um die
  Abnahmeklasse zu rechtfertigen, sonst Äquivalenzgruppe.

### LH-QA-43 — Genauigkeit inverser Synthesizerparameter

- **Anforderung:** Mindestens 80 % je definierter Parametertestgruppe müssen sämtliche als identifizierbar vorab
  ausgewählten Zielparameter innerhalb der folgenden Grenzen schätzen: Frequenz ≤25 Cent, statischer Pegel ≤1 dB,
  AM-Tiefe/PWM-Pulsweite ≤10 Prozentpunkte, FM-/PM-Index ≤max(0,2; 10 % Soll), Modulationsrate ≤max(0,1 Hz; 10 % Soll),
  Hüllkurvenzeit ≤max(10 ms; 10 % Soll), Filterfrequenz ≤10 %, Güte ≤max(0,2; 20 % Soll). Phase bei phasenreferenzierten
  Sinusfällen ≤10° zirkulär.
- **Messmethode:** Mindestens 20 unabhängige Referenzen je Gruppe Oszillator/Phase, AM/FM/PM, PWM, Hüllkurve, Filter und
  Modulation; Werte und Identifizierbarkeit vorab festlegen. Blindinput ohne Sollparameter außer explizit vereinbarten
  Fixierungen; vorgegebene Werte nicht als Erkennung bewerten. Unbestimmt bei Pflichtparametern zählt als nicht
  bestanden.

### LH-QA-44 — Güte und Grenzen der automatischen Patch-Rekonstruktion

- **Anforderung:** Auf mindestens 80 vorab als identifizierbar definierten Blindpatches aus dem Standardsuchraum
  LH-FA-75 muss eine renderbare Hypothese bei mindestens 75 % E ≤0,1 nach LH-QA-15 erreichen, und gegenüber einer
  vorab festgelegten einfachen Baseline (ein Sinusoszillator mit geschätztem Ton-/Pegelverlauf je erkannter Stimme) muss
  bei mindestens 75 % der Fälle mit positivem Baselinefehler E um ≥30 % sinken. Die Baseline nutzt die gleichen
  Eingabeinformationen wie der Prüfling. Top-3-Abdeckung der vorab festgelegten kanonischen
  Modellfamilien-/Routing-Äquivalenzgruppe ≥70 %; dies beweist keinen historischen Patch. Bei mindestens 30 zusätzlichen
  absichtlich äquivalenten/nicht identifizierbaren Fällen ≥90 % ohne falsche Eindeutigkeitsbehauptung.
- **Messmethode:** Unabhängig gerenderte Referenzen mit 1–4 Klang-/Filtermodulen und bis vier Steuergeneratoren/Mixern,
  davon jede Pflicht-Synthesefamilie mindestens fünfmal vertreten (Mehrfachvorkommen zulässig), einschließlich ≥20
  Hybridpatches und ≥20 mit Effekten. Tests je zur Hälfte mit bekannten Notenereignissen (nur Events, keine
  Patchstruktur) und ohne diese; für beide Teilmengen Ziele separat berichten und einhalten. Referenzen haben 1–10 s
  Dauer bei 48 kHz, Note-/Stimmenbereiche und Gold-Äquivalenzgruppen werden vorab festgelegt; Kandidaten im Top-3 sind
  tatsächlich ausgewertete verschiedene Strukturen, bei Gleichstand erfolgt kanonische Reihenfolge wie LH-QA-25. Kein
  erzwungener eindeutiger Gewinner. Parameter-, Struktur- und Zeitfehler getrennt berichten; gleiche
  Vergleichszeitachse, keine nachträgliche freie Ausrichtung, kein Sollpatch am Eingang. Standard-Auftragsbudget
  LH-QA-27 einschließlich Synthese- und Sensitivitätsauswertungen; Abbruch zählt als nicht bestanden, wenn Sollgrenzen
  nicht erreicht werden.

### LH-QA-45 — RC-, Filterordnungs- und Flankenmessung

- **Anforderung:** Für lineare RC- und Ordnungsprofile 1–4 (LP/HP) bei 48 kHz: Cutoff im definierten Gesamtprofil ≤2 %
  Abweichung, Durchlassgain ≤0,2 dB Abweichung, Betragsgang gemäß LH-QA-34; nominale asymptotische Steilheit 6/12/18/24
  dB pro Oktave, nachweisbar im vorab ausgewiesenen asymptotischen Frequenzbereich mit Abweichung ≤1 dB/Oktave je
  gemessenem Intervall zur unabhängigen digitalen Sollantwort. Der Sollbereich muss selbst innerhalb ±1,5 dB/Oktave der
  nominalen analogen Steilheit liegen. RC-Zeitkonstante im Sprungantwort-Referenzprofil ≤5 % Abweichung zur unabhängigen
  digitalen Referenz.
- **Messmethode:** Mindestens 10 Fälle je Ordnung und Richtung (80), darunter geeignete niedrige LP- bzw. hohe
  HP-Cutoffwerte, mit mindestens einem vorab festgelegten asymptotischen Oktavintervall fern von Übergangszone/Nyquist
  und oberhalb der Messrauschgrenze pro Filterrichtung und Ordnung. Cutoff, Gain und Zeitkonstante auch außerhalb des
  Flankenmessintervalls testen; analoges Prototypprofil und digitale Referenzantwort vorab dokumentieren, keine Messung
  der nominellen Steilheit am Cutoff.

### LH-QA-46 — Virtuell-analoge Ladder- und OTA-Modellgüte

- **Anforderung:** Je Transistor-Ladder, Dioden-Ladder und OTA: im definierten Kleinsignalprofil Einhaltung der
  LH-QA-34-Grenzen, soweit der betreffende Modus davon erfasst ist. Bei nichtlinearen Referenzen mit festem Drive,
  Resonanz und Anregung: E ≤0,01 nach LH-QA-15 gegen unabhängigen Referenzrenderer bei mindestens 85 % der
  nichtlinearen Fälle je Familie; THD-Abweichung maximal 3 absolute Prozentpunkte für definierte stationäre Sinusfälle
  und Pegelabweichung ≤1 dB für definierte stationäre Sinus-/Multitonprofile bei jeweils mindestens 85 % der für diese
  Metrik gültigen nichtlinearen Fälle je Familie. Dies bewertet das vereinbarte Modellprofil, nicht historische
  Hardwareidentität.
- **Messmethode:** Mindestens 30 Fälle je Familie, davon je mindestens 10 lineare Kleinsignalfälle, 20 nichtlineare
  Fälle; darunter mindestens zehn stationäre Sinusfälle je Familie, mehrere Cutoffs, Drive-/Pegelstufen und
  Resonanzwerte, getrennte Modellreferenzen für die drei Typen. THD bei stationären Sinusfällen als RMS-Verhältnis
  harmonischer Anteile zur Grundschwingung (nicht THD+N), Multiton über E und Pegel bewerten. Alle Initialzustände,
  Raten und Modulationen vorab festlegen.

### LH-QA-47 — Multimode- und Kaskadenkonsistenz

- **Anforderung:** Für die gleichzeitig ausgegebenen LP-/HP-/BP-Modi sowie separat gewählte Notch-/Allpass-Ausgänge
  müssen die linearen Profile die anwendbaren LH-QA-34-Grenzen erfüllen. Bei zwei bis vier dokumentierten linearen
  Kaskaden ist die komplexe Antwort gegenüber dem Produkt der Einzelantworten an vorab festgelegten, nicht nahe Null
  liegenden Punkten in Betrag ≤0,5 dB und Phase ≤5° abweichend; Zustands-/Moduswechsel liefern ausschließlich endliche
  Werte ohne ungemeldeten Zustandsreset.
- **Messmethode:** Mindestens 20 Multimodefälle und 20 Kaskadenfälle einschließlich verschiedener Ordnungen, simultaner
  Ausgänge, Resonanz, Moduswechsel und Bypass; unabhängige komplexe Referenz, vorab definierte Latenzausrichtung. Nahe
  Null (Sollbetrag <−60 dB relativ zur Referenzamplitude 1) über absolute Amplitudenabweichung ≤0,001 statt Phase
  prüfen.

### LH-QA-48 — Stabilität und Selbstoszillation

- **Anforderung:** Bei definierten stabilen Selbstoszillationsprofilen: Frequenzfehler ≤5 % und stationärer RMS-Pegel
  innerhalb ±3 dB des unabhängigen Modellprofils nach dessen dokumentierter Einschwingzeit; interne Werte bleiben
  innerhalb LH-QA-37. In deaktiviertem Nullzustand mit Nullinput absoluter RMS ≤1e−6. Bei unzulässiger Konfiguration
  entsteht kein ungemeldetes instabiles oder nicht endliches Signal.
- **Messmethode:** Mindestens 20 gültige Selbstoszillationsfälle je verpflichtender Modellfamilie (mindestens zwei),
  einschließlich unterschiedlicher Seeds/Startanregungen, Cutoffs/Resonanzen und Oversamplingfaktoren; mindestens 20
  negative Tests mit Grenzverletzung oder Divergenz; 60-s-Stabilitätstest je Pflichtfamilie sowie bestehender Dauertest
  LH-QA-37. Frequenz und Energie nach Einschwingzeit vergleichen, nicht freie Oszillatorphase.

### LH-QA-49 — Keytracking und zeitvariable Filtersteuerung

- **Anforderung:** Bei gültigen nominalen Frequenzen ohne Begrenzung relativer Soll-Cutoff-Steuerfehler ≤0,5 % für
  Keytracking, Hüllkurven- und LFO-Steuerung; Ereignis-/Segmentgrenzen gemäß LH-QA-36. Die tatsächliche Filterausgabe
  in vorab definierten zeitvarianten RC-/Ordnungs-/Ladder-/OTA-Profilen muss gegenüber der unabhängigen zeitvarianten
  Referenz in mindestens 90 % je Familie E ≤0,01 erreichen; Steuerwert ist nicht mit zeitinstantan messbarem −3-dB-Punkt
  gleichzusetzen. Begrenzte Frequenzwerte und Verzögerung werden explizit ausgewiesen.
- **Messmethode:** Mindestens 40 Steuerfälle für k=−1/0/0,5/1/2, Velocity, ADSR, Mehrsegment-, LFO- und kombinierte
  Modulationen, mindestens 20 dynamische Referenzfälle je der vier Profilgruppen mit dokumentiertem
  Trigger-/Initialzustand; aktive Stimmen und Blockgrenzen testen. Grenzfälle separat mit expliziter Begrenzungsmeldung
  bewerten.

### LH-QA-50 — Phasen- und Topologiekonsistenz

- **Anforderung:** Serielle, parallele und gemischte lineare Graphen mit bis vier Filterstufen müssen bei identischen
  Eingangsdaten und definierten Initialzuständen gegenüber unabhängiger Referenz E ≤0,001 in mindestens 95 % der
  gültigen Profile erreichen. Komplexe Antwortwerte an nicht ausgelöschten vorab ausgewählten Punkten: Betrag ≤0,5 dB,
  Phase ≤5° relativ zur Referenz; bei phasenbedingter Auslöschung (Sollbetrag <−60 dB relativ zur Referenzamplitude 1)
  absolute Amplitudenabweichung ≤0,001, keine undefinierte Phase erzwingen. Bypass ohne ausdrücklich vereinbarte Latenz:
  innerhalb LH-QA-16.
- **Messmethode:** Mindestens 60 Profile, gleichmäßig seriell/parallel/gemischt; negative Gewichte, Auslöschungen,
  Kanalzuordnung, Laufzeitkompensation und Bypass testen. Mindestens 20 ungültige Routen/Zyklen/Ports kontrolliert
  ablehnen. Nichtlineare Graphen zusätzlich mit Vorwärtsreferenz LH-QA-46; keine Multiplikation linearer
  Übertragungsfunktionen für nichtlineare Systeme.

### LH-QA-51 — Genauigkeit inverser Filteranalyse mit Eingang/Ausgang

- **Anforderung:** Auf mindestens 85 % identifizierbarer LTI-Referenzpaare müssen sämtliche vorab als messbar
  definierten Parameter innerhalb folgender Grenzen rekonstruiert werden: Cutoff-/Mittenfrequenz ≤5 %, Güte/Resonanz
  ≤max(0,1; 15 % Soll) in deklarierter Einheit bzw. normiertem Resonanzparameter, Gain ≤1 dB, Modus und Ordnung exakt
  für vorab unterscheidbare Ordnungsprofile, Laufzeit ≤1 Sampleframe bei ganzzahliger Soll-Laufzeit. Komplexe Antwort an
  beobachtbaren nicht ausgelöschten Frequenzpunkten: Betrag ≤1 dB und Phase ≤10° in mindestens 90 % der pro Fall
  definierten Messpunkte. Nicht beobachtbare Bereiche dürfen nicht mit geschätzten sicheren Werten gefüllt werden.
- **Messmethode:** Mindestens 80 unabhängige LTI-Referenzpaare, LP/HP/BP/Notch/Allpass, Ordnungen 1–4 und Profile aus
  LH-FA-78–83, Mono/Stereo ausgewogen; breitbandige Anregung (Impuls, Sweep oder Multiton mit vorab definierten
  Frequenzpunkten) und zusätzliche 30 schmalbandige/stumme oder versetzte Negativ-/Randfälle. Nur sicher vorhandene
  Referenzpaare im Referenzmodus; nicht angeregte Frequenzen, Nullstellen und unbekannte Laufzeit separat ausweisen.
  Mindestens 90 % der zusätzlichen Fälle mit korrekt gekennzeichneter Unbestimmtheit/Ablehnung.

### LH-QA-52 — Blinde Filterfamilien- und Topologieerkennung

- **Anforderung:** Auf mindestens 120 vorab als identifizierbar definierten Blindfällen: Top-1 ≥60 % und Top-3 ≥80 % für
  die jeweils vorab definierte kanonische Filterantwort-/Topologie-Äquivalenzgruppe (incl. Modus und unterscheidbare
  Ordnung), nicht für einen bestimmten Gerätehersteller. Bei mindestens 80 % der Fälle mit vorab identifizierbaren
  Cutoff-/Mittenfrequenzen müssen die Schätzwerte innerhalb 10 % liegen, und bei mindestens 75 % E ≤0,1 relativ zum
  beobachteten Signal erreicht werden. Bei ≥90 % von mindestens 40 zusätzlichen bewusst mehrdeutigen/negativen Fällen
  keine unberechtigte eindeutige Filterbehauptung. Unbestimmt bei Pflichtfällen zählt als nicht bestanden.
- **Messmethode:** Unabhängig gerenderte Blindfälle mit unbekannten Quellen, ≥30 Fälle je RC/Ordnungs-, nichtlinearer
  Ladder/OTA-, Multimode-/Graph-Gruppe und mindestens 30 weitere frei verteilte Fälle; zusätzlich mindestens zehn
  Vorkommen je Transistor-, Dioden- und OTA-Modell in den 120 Fällen. Das Familienlabel selbst ist nur dort Bestandteil
  der Soll-Äquivalenzgruppe, wo seine Unterscheidbarkeit vorab anhand unabhängiger Referenzen begründet ist; sonst ist
  die beobachtbare Antwortklasse maßgeblich. Alle drei Modelle werden zusätzlich als Vorwärtsmodelle gemäß LH-QA-46 und
  in der gezielten Rekonstruktion geprüft. Quellmodelle und Filterprofile vorab einfrieren, Mono/Stereo ausgewogen, kein
  Zugriff auf trockene Sollspur. Top-k nach Regeln LH-QA-25/26 (maximal drei konkrete Kandidaten); explizite Abstinenz
  bei vertauschbaren LTI-Kaskaden/Quell-Gain-Mehrdeutigkeit. Standardbudget LH-QA-27.

### LH-QA-53 — Rekonstruktionsgüte dynamischer Filter und adaptive Verbesserung

- **Anforderung:** Bei mindestens 80 % von 60 identifizierbaren dynamischen Referenzen (bekannte Referenzanregung) und
  mindestens 70 % von 60 separat ausgewerteten identifizierbaren Blindreferenzen: der Median der relativen
  Cutoff-Abweichung je gültigem Verlauf ≤10 %, Modulationsrate ≤max(0,1 Hz, 10 % Soll), Modulationstiefe in Oktaven
  ≤max(0,1 Oktave, 15 % Soll), Keytracking ≤0,15 und Hüllkurvenzeiten ≤max(10 ms, 10 % Soll), soweit jeweils vorab als
  Zielparameter ausgewählt. Gegenüber vorab festgelegten absichtlich abweichenden Startwerten (mindestens ein freier
  Parameter mit ≥20 % relativer Abweichung bzw. bei Nullwerten definierter positiver absoluter Versatz; Start-J/E
  messbar und Start-E >0) muss für mindestens 80 % der Referenzpaare bzw. 70 % der Blindfälle E um mindestens 30 %
  sinken und J bei aktiver Regularisierung die Akzeptanzregel LH-QA-28 erfüllen. Parameterverläufe nur bei
  ausreichender Anregung bewerten, unbekannte Anteile im Pflichtfall sind FN.
- **Messmethode:** Je 60 Referenz- und Blindfälle mit zeitvariablen RC-/Ordnungs-, Ladder-, OTA-/Multimode-Modellen, je
  mindestens 10 Vorgänge mit Keytracking/Hüllkurve/LFO; in Blindfällen keine trockene Sollspur. Vorab festgelegte
  Zeitpunkte im Abstand 10 ms, Frequenzbereiche, Time-Alignment, Identifizierbarkeit, Startparameter und Baselines.
  Optionale Filterkompensation bei Lieferung zusätzlich auf mindestens 20 sicher invertierbaren und 20
  nichtinvertierbaren Fällen prüfen: für sichere Fälle E gegenüber bekannter trockener Referenz um ≥30 % gegenüber
  unverändertem Input bei ≥80 % verbessern, für nichtinvertierbare keine ungemeldete Überschreitung der Schutzgrenzen
  bzw. keine sichere Rückgewinnungsbehauptung. Die optionale Kompensation muss Korrekturverstärkung und interne Zustände
  dokumentiert begrenzen (Standard: normierter Korrekturgain maximal +12 dB; bei LTI-Kompensationsfiltern gemessen als
  maximaler Betrag der Korrekturantwort im Nutzband); keine ungemeldete Überschreitung der Sample-/Schutzgrenzen
  LH-QA-37. Bei zeitvariablen/nichtlinearen Korrekturen ist die profilbezogene Verstärkungsgrenze durch unabhängige
  Referenzanregungen zu prüfen.

### LH-QA-54 — Filterressourcen, Timing und Modell-Roundtrip

- **Anforderung:** Für reine Vorwärtsfilterung eines 30-s-Stereosignals bei 48 kHz mit vier stimmglobalen Filterstufen
  im dokumentierten Standardqualitätsprofil (ein 4-stufiger linearer LP/HP-Graph mit Ordnung 1–4 je Filter und ein
  gemischter Graph mit je einem Transistor-Ladder, Dioden-Ladder, OTA und linearen Filter bei dokumentiertem
  4×-Oversampling der nichtlinearen Modelle): Laufzeit ≤30 s, Summen-RSS ≤512 MiB auf LH-QA-11. Interne
  Latenz-/Oversampling-Kompensation gemäß LH-QA-40. Filterinverse und Blindanalyse einschließlich Patchsuche
  unterliegen LH-QA-18/27 (kein zusätzliches Budget), keine Echtzeitzusage. Filterprofile, Topologie,
  Modulationszustandsdefinition und Seed müssen fachlich verlustfrei import/exportierbar sein; laufende interne
  Filterzustände werden nur bei ausdrücklich vereinbartem Snapshot als Persistenzbestandteil verlangt; identischer
  Renderauftrag gemäß LH-QA-41.
- **Messmethode:** Drei Wiederholungen je Referenzgraph, Median Laufzeit, jede RSS-Grenze einhalten, alle
  Oversamplingfaktoren auf Funktions-/Zeitrichtigkeit testen; mindestens 40 Roundtrips aller neuen Profilfamilien
  einschließlich Keytracking/Modulation und mindestens 20 ungültige Profile oder gezielte Suchabbruchfälle. Mehrere
  aktive Module teilen das Auftragsbudget; beste gültige Hypothese und Abbruchgrund prüfen.

### LH-QA-55 — Transformations-Roundtrip und Zeitbezug

- **Anforderung:** LH-FA-90/91: alle verpflichtenden Referenz-Roundtrips erfüllen die dortigen absoluten Fehler- und
  Längengrenzen; CQT/Wavelet bei Lieferung nach ihren separaten E-/Samplefehlergrenzen. Transformationskoeffizienten
  einer unabhängigen identischen DFT-Konvention müssen für nominale Eingaben relativ ≤1e−5 bzw. absolut ≤1e−5·N
  (größerer Wert) abweichen; invertierbare Fenster/Hop-Profile sind explizit dokumentiert.
- **Messmethode:** Je mindestens 30 FFT/STFT-Fälle und bei Lieferung je 30 CQT/Wavelet-Fälle mit Stille, Impuls, Zufall,
  Mehrton, verschiedener Länge, Phase und Teilblock. Analytische DFT plus unabhängige Referenzrechnung, kein
  nachträglicher Zeit-/Gainfit; Randpadding/Originalframezahl protokollieren.

### LH-QA-56 — DSP-Operatoren, Faltung und Filterbanken

- **Anforderung:** LH-FA-92–94: sämtliche Pflichtgrenzen im definierten Testprofil. Faltung einschließlich
  partitionierter Verarbeitung liefert dieselbe Länge und Ausrichtung wie direkte lineare Faltung; FIR/IIR und
  rekonstruierbare Filterbank erfüllen die angegebenen Frequenz- und Summenfehlergrenzen.
- **Messmethode:** Je mindestens 30 Fälle für Hilbert/Korrelation/Cepstrum, Faltung und Filterdesign/-bank; Hilbert- und
  Cepstrum-Peaks nur vorab gültige Regionen, direkte Faltung mit begrenztem nominalem Sollpegel, Lange-IR-Test 10 s bei
  48 kHz, Filterentwurf auf vorab fixierten machbaren Übergangsbandbreiten 4–8 kHz bei 48 kHz, Filterbank-Summe ohne
  nachträgliche Gainkorrektur.

### LH-QA-57 — Ratenkonvertierung, Fractional Delay und Quantisierungsqualität

- **Anforderung:** LH-FA-95/96: Testprofile erfüllen Passband, Aliasunterdrückung, Zeitbezug, Quantisierung und bei
  Lieferung DC-/Dither-Ziele. Für nicht explizit invertierbare Resampling-Profile gilt keine Samplegleichheit; bei
  identischer Rate innerhalb LH-QA-16.
- **Messmethode:** Mindestens 40 Ratenreferenzen einschließlich 8/192 kHz, 20 Fractional-Delay-Fälle (0–1 Frame,
  100–8000 Hz bei 48 kHz), unabhängige hochratige bandbegrenzte Referenz; falls LH-FA-96 geliefert je 20
  Dither-/DC-/Shaping-Referenzen mit bekannten Quantisierungswerten, festgelegtem In-Band-Bereich (z. B. 100–8000 Hz bei
  48 kHz) und Seeds.

### LH-QA-58 — Partial-, Formant-, Onset- und Trennqualität

- **Anforderung:** Harte Abnahmeschwellen aus LH-FA-97/98/101 über je eigenen eingefrorenen Korpus, Partial-/Onset-F1
  mittels eindeutiger zeit-/frequenzbezogener 1:1-Zuordnung (Partialfenster 100 ms mit Frequenzzuordnung ≤50 Cent;
  Onsets ≤30 ms). Mindestens 80 % identifizierbare Formantfälle erfüllen alle Zielgrenzen; H/P-Trennung und
  Summenkonsistenz getrennt prüfen.
- **Messmethode:** Mindestens je 100 Partial- und Onsetfälle, je 60 Formant- und H/P-Fälle, vorab definierte Tondauer,
  Polyphonie, Anregung und Negativfenster; unabhängige Referenzen inklusive Inharmonizität und getrennten H/P-Spuren.
  Unbestimmt in Pflichtfällen als FN zählen.

### LH-QA-59 — Klangmerkmale, Rausch-/Modulationsprofil und Fingerprint

- **Anforderung:** LH-FA-99/100/102/103: Pflichtmerkmale und gelieferte Soll-/Kann-Merkmale erfüllen Grenzwerte;
  Fingerprint-False-Match-Rate = falsche Matches / alle Nichttreffer, Top-1 mit korrekter Quell-ID.
- **Messmethode:** Je 40 analytisch bekannte Merkmals-/Rauschprofile, Modulationsbeobachtung mindestens drei Perioden;
  falls Fingerprint geliefert 100 bekannte lokale Referenzen mit Varianten und 100 quellenverschiedene Negativbeispiele;
  getrennte Entwicklung und Abnahme, keine externen Aufnahmen abrufen.

### LH-QA-60 — Dynamikprozessoren und Steuerzeit

- **Anforderung:** LH-FA-104–108: vorhandene Pflicht- und gelieferte Soll-Profile erfüllen jeweils explizite
  Gain-/Zeit-/Rekombinationsgrenzen in ≥90 % der nominal gültigen Fälle; Neutralfälle, Limits, Fehler- und Latenzpfade
  in 100 % der Prüfungen.
- **Messmethode:** Mindestens 30 Referenzen je Kompressor, Sidechain/Lookahead bzw. gelieferter Prozessorfamilie;
  definierte Detektorstufe, Peak/RMS, Knee, zeitliche Sollkurve, Impuls-/Step-Signale, neutraler Crossover und
  Samplepeak vs. True Peak getrennt. Unabhängige Vorwärtsreferenz, nicht Controllerparameter mit Messpegel verwechseln.

### LH-QA-61 — Inverse Dynamikgüte

- **Anforderung:** LH-FA-109/110: Mindestquoten gelten je separatem Referenzpaar- und Blindkorpus; unbekannte/nicht
  identifizierbare Parameter zählen in Pflichtfällen als nicht bestanden. Optionale Inversion nur unter den angegebenen
  Gain-/Informationsverlustgrenzen.
- **Messmethode:** Mindestens 80 bekannte Paare und 80 blind identifizierbare Fälle, verschiedene
  Threshold/Ratio/Knee/Zeiten/Makeup, je 20 zusätzliche nicht identifizierbare Seitenketten-/Clipping-/Gatefälle;
  optional 60 separate invertierbare Fälle gegen trockene Referenz und 20 nichtinvertierbare zur Prüfung des Schutzes.
  Trockene Sollspur nicht ins Blindverfahren einspeisen.

### LH-QA-62 — Systemidentifikation und Raumakustik

- **Anforderung:** LH-FA-111/112: mindestens 85 % der vorab als identifizierbar definierten Referenzen treffen
  jeweilige IR-/Laufzeit-/Raumparametergrenzen; LH-FA-113 bei Lieferung mit eigener 75-%-Verbesserungsgrenze. Nicht
  angeregte Frequenzen, nicht separierbare Übertragungsketten oder zu kurze Tails werden ausdrücklich gekennzeichnet.
- **Messmethode:** Mindestens je 60 unabhängige LTI-System- und Raumreferenzen (Mono/Stereo, frühe/späte Komponenten,
  definierter direkter Pfad, RT60/EDT-Schätzbereich); ≥20 zusätzliche nicht anwendbare Fälle; wenn geliefert 40
  Entfaltungs-/Dereverbfälle und 20 nichtinvertierbare Referenzen. Akustische Modellrichtungen und Dry/IR nicht als
  Blindinput bereitstellen; IR-Länge und Tail explizit auswerten.

### LH-QA-63 — Räumliche Analyse und Mehrkanalsynthese

- **Anforderung:** LH-FA-114–116: Pflicht-Stereo- und gelieferte Raumprofile erfüllen spezifische Ziele in ≥90 %
  gültiger Referenzfälle, außer der explizit medianbezogenen Richtungs-/Störverbesserung. Kanal- und
  Normierungskonventionen sind obligatorisch.
- **Messmethode:** Mindestens 40 Stereo-/M/S-/Laufzeitfälle; bei Lieferung je 30 unabhängige HRIR-/Ambisonics- und
  Beamforming-Fälle mit synchronisierten Kanälen, definierter Geometrie, dokumentierter Achsen-/Normierungskonvention
  und ≥10 unidentifizierbaren Fällen. Keine persönliche Ortung ableiten.

### LH-QA-64 — Zeit-, Tonhöhen- und Formantbearbeitung

- **Anforderung:** LH-FA-117–120: Duration/Framezahl wie dort, Pitch- und Formantgrenzen in ≥85 % der je Verfahren
  gültigen Referenzen, in Original- bzw. Zielzeitachse; unbestimmte Pflichtfälle zählen nicht als Erfolge. Neutralfälle
  in 100 % der Tests.
- **Messmethode:** Je mindestens 60 Time-Stretch/Pitch-Shifting und bei Lieferung je 40
  Formant-/Korrektur-/Harmonizer-Fälle (harmonisch, perkussiv, Stimme), unabhängige Sollereignisse und synthetische
  Signalparameter, Endpunkte und Latenz; keine geschützte Fremdaufnahme erforderlich.

### LH-QA-65 — Vocoder- und Morphing-Qualität

- **Anforderung:** Gelieferte LH-FA-121/122 erfüllen eigene Band-/Spektralgrenzen in ≥85 % der vorab gültigen Profile;
  Endpunkt und Stille in allen Fällen.
- **Messmethode:** Je mindestens 30 unabhängige Träger-/Modulator-/Morphing-Profile einschließlich verschiedener
  Bandzahl, Zeitverlauf, leeren Quellen und Inkompatibilität; Phasenstrategie im Sollprofil dokumentieren.

### LH-QA-66 — Rhythmus, Metrum und Groove

- **Anforderung:** LH-FA-123–125: Beat-/Downbeat-F1 über eindeutig zugeordnete 1:1-Ereignisse; Tempoquote,
  Taktartgenauigkeit und Swing-/Timingfehler wie dort, mindestens 80 % gültige Grooveprofile bei Lieferung erfüllen alle
  Zielparameter.
- **Messmethode:** Mindestens 100 getrennte BPM-/Beat-Referenzen inkl. Tempowechsel, 40–240 BPM, Hälfte mit wechselndem
  Tempo; wenn geliefert 80 Metrum-/Downbeat- und 60 Grooveprofile, Pflichtmetren ausgewogen; 20 zusätzliche metrisch
  mehrdeutige/stumme Fälle, halbes/doppeltes Tempo gesondert berichten, kein stilles Umdeuten der Soll-BPM.

### LH-QA-67 — Tonale, strukturelle und instrumentale Analyse

- **Anforderung:** LH-FA-126–128: definierte Top-k-/Zeitgewichtungs- und F1-Schwellen jeweils auf eigenem Korpus. Top-k
  zählt höchstens k konkrete Kandidaten, unbestimmte Sollfälle als falsch. Keine Absenkung bisheriger Akkord-, Refrain-,
  Ton- oder Quellentrennungsziele.
- **Messmethode:** Mindestens 120 Tonart-/Modusfälle (50 % Dur/Moll, Rest Modi), Wechsel/mehrdeutige Fälle separat;
  falls geliefert je 60 Funktions-, Struktur- und Instrumenten-/Percussionfälle mit festem Vokabular und Sollgrenzen,
  spezifische F1-Toleranzen aus LH-FA-128. Keine Personenerkennung.

### LH-QA-68 — Zusätzliche Klangmodelle und numerische Stabilität

- **Anforderung:** LH-FA-129–131: Vorwärtsgrenzen in jeweils ≥90 % gültiger analytischer Profile; Seed-Wiederholung und
  Stabilität in sämtlichen Fällen. Für stochastische Modelle keine samplegenaue Vorhersage ungesäter Geräusche.
- **Messmethode:** Je mindestens 30 Quelle-Filter-/Formant-/LPC-, bei Lieferung je 30
  Pulse-Density-/Phase-Distortion-Fälle und 20 Seeds je chaotisch/stochastischem Profil; unabhängige Profilreferenzen,
  Nullinput und Grenzparameter, LH-QA-37 gilt auch hier.

### LH-QA-69 — Spielweisen, Samplezonen und Ausdruckssteuerung

- **Anforderung:** LH-FA-132–135 bei Lieferung: spezifische Frequenz-/Glide-/Timing-/Mappinggrenzen in ≥90 % der
  nominalen Referenzen; explizite 100-%-Zuordnungskriterien gelten unverändert, Fehlpfade müssen kontrolliert bleiben.
- **Messmethode:** Je mindestens 40 Referenzereignisfolgen je gelieferter Funktion, MPE-Kanalwechsel/mehrere Noten,
  Tuningreferenzen, Velocity-/Notenzonen, Unison-/Glide-Limits und Arpeggiator-Seed; bisheriger MIDI- und
  Polyphonievertrag bleibt.

### LH-QA-70 — Reproduzierbare Wahrnehmungs- und Qualitätsbewertung

- **Anforderung:** LH-FA-136–141: alle deterministischen Metrik-Nachrechnungen erfüllen jeweilige Toleranz;
  Lautheit/True-Peak gegen unabhängige normbezogene Referenzen konfigurieren; bei aktivem kombinierten J bleiben
  akzeptierte Revisionen monoton innerhalb 1e−8 absoluter Toleranz. Heuristische Wahrnehmungswerte sind keine
  nachgewiesenen subjektiven Hörurteile.
- **Messmethode:** Mindestens 50 Metrik-/Score-Rechnungen einschließlich Stille, Pegel, Zeitversatz, Transienten,
  Stereo, Spektralstörungen und Nullreferenz; je mindestens 20 LUFS- und dBTP-Referenzen je dokumentiertem Profil; bei
  geliefertem LH-FA-138 40 Filterbank-/Maskierungsfälle. Gewichte, Fenster, Datenversion und Normprofil vorab
  einfrieren, Teilwerte getrennt berichten.

### LH-QA-71 — Gezielte Audiorestaurierung

- **Anforderung:** LH-FA-142/143/145 bei Lieferung: jeweilige SNR-/Stördämpfungs-, F1- und Signalbewahrungsgrenzen; bei
  mehrdeutigen Zielanteilen keine unmarkierte Reparatur. Original unverändert.
- **Messmethode:** Je mindestens 60 unabhängige positive Denoise/De-Hum-, De-Click/Crackle- bzw. Wind-/Plosivfälle und
  zusätzlich je mindestens 20 Negativ- oder mehrdeutige Fälle, zusammen je mindestens 80 Fälle; getrennte Störspur als
  Soll, nicht als Blindinput. Nichtzielanteile gesondert beurteilen.

### LH-QA-72 — Informationsverlust und Verzerrungsmessung

- **Anforderung:** LH-FA-144/146/147: Clipping-/Dropoutmasken-F1, Verzerrungs-/Pegelgrenzen und gelieferte
  Bandrekonstruktionsziele gemäß FA; bei irreversiblen Daten Modellkennzeichnung und alte LH-QA-29-Grenzen verbindlich.
  THD, THD+N und IMD werden in dokumentiertem linearem RMS-Verhältnis und/oder dB mit definiertem Bezugswert angegeben.
- **Messmethode:** Je 50 Clipping/Dropout-Testvektoren, 40 Verzerrungs-/Intermodulationsmessungen; falls geliefert 60
  Bandbegrenzungs-/Quantisierungsfälle. Unabhängige harmonische/Testtonreferenzen, bekannte IM-Produkte, keine Aliase
  als Verzerrungsgrundton interpretieren, Stille und Unmessbarkeit separieren.

### LH-QA-73 — Multi-Rate-, Timing- und Routing-Interoperabilität

- **Anforderung:** LH-FA-148–150: alle nominalen deterministischen Referenzfälle erfüllen
  Raten-/Zeit-/Smoothing-Toleranzen; bei geliefertem LH-FA-151 ≥90 % gültige Patchwechsel erfüllen
  Wechsel-/Crossfade-Ziele, alle müssen frühere Zustände bei ungültiger Änderung erhalten. Keine versteckte Latenz- oder
  Zeitverschiebung.
- **Messmethode:** Mindestens 60 Graphen mit gemischten Raten, Kanalpfaden, Sidechain und bekannten Verzögerungen,
  Ausgleich in ursprünglicher Zeitachse, Fractional-Delay-Testband wie LH-QA-57. Wenn geliefert 40 Patchwechsel
  (einschließlich Konflikte/Abbrüche) und unabhängige Crossfade-Referenz.

### LH-QA-74 — DSP-Betriebsfestigkeit, Snapshot und Messlabor

- **Anforderung:** LH-FA-152–155: gelieferte Snapshot-/Pflicht-Block-/Diagnostik- und Laborverträge erfüllen ihre
  jeweiligen quantitativen Grenzen; alle veröffentlichten Messwerte besitzen Profil, Version, Eingangsreferenz,
  Zeitbezug und Status. Vor der Freigabe und während der Qualitätsmessung bleiben alle definierten Ressourcengrenzen
  wirksam.
- **Messmethode:** Je mindestens 40 Block-/Render- und falls geliefert Snapshotfälle, mindestens 20 erzwungene Dropouts
  plus 20 gesunde Streams und 40 Laborprüfungen. 60-min-Dauertest des bestehenden klassischen Referenzprofils;
  allgemeine Tests nicht ohne zusätzlichen Auftrag gleichzeitig aktivieren. Vorhandene LH-QA-07/12/18/27/38/54 und
  Core-/Full-Verträge gelten weiterhin.

### LH-QA-75 — Gleichwertigkeit und Isolation der lokalen Web-GUI

- **Anforderung:** Für alle vollständig ausgewerteten Pflichtfälle aus LH-FA-156 ergeben dieselbe Datei,
  effektive Konfiguration, Profilversion und Seeds in CLI und Browser dieselben fachlichen Ergebnisse
  gemäß LH-QA-05 und LH-QA-10. Die Gegenprobe bindet ein deterministisches Schrittbudget.
  Das Neuladen im selben Tab erhält die Framefolge und die Kennung des laufenden Auftrags.
  Ohne expliziten Start bleibt der Listener geschlossen. Im Web-Modus gilt ausschließlich Loopback.
- **Messmethode:** Der Abnahmelauf verwendet den Full-Build in einem lokalen Browser mit gesperrtem externem
  Netz. Er vergleicht je einen Mono- und Stereofall pro Pflichtformat nach LH-FA-26 in allen drei
  Ergebnisformaten. Er prüft zusätzlich einen abgebrochenen Lauf, einen Verbindungsverlust, eine erneute
  Zustellung, alle Fehlerfälle aus LH-FA-156 und einen Serverneustart mit altem Zugang.
  Er protokolliert die Zahl der Kernstarts, die gebundenen Adressen, temporäre Dateien und die Logausgabe.
  Jeder Pflichtfall muss sein Soll erfüllen. Für Diagnose und Ressourcenschutz gilt LH-QA-13.

### LH-QA-76 — Zeitbezug und Trennung in der erweiterten Werkstatt

- **Anforderung:** Bei Lieferung von LH-FA-157: Schleifengrenzen und Befundsprünge treffen die Originalposition auf
  höchstens ein Sample im erzeugten Wiedergabepuffer. Angezeigte Messwerte stimmen innerhalb der Toleranzen des
  jeweiligen Qualitätsziels mit einer unabhängigen Rechnung überein. Beispiel, Simulation und Messung sind in
  jeder Ansicht unterscheidbar. Exporte nach LH-FA-156 bleiben nach Nutzung jeder Ansicht unverändert.
- **Messmethode:** Mindestens 20 Schleifen- und Sprungfälle in Mono und Stereo, mindestens 20 Messansichten mit
  bekannten Sollwerten einschließlich Stille und fehlender Referenz, je ein ungültiger Wert pro Parametergruppe.
  Export vor und nach der Nutzung jeder Ansicht vergleichen. Ausführung bei gesperrtem externem Netz.

### LH-QA-77 — Erhalt und Schutz der Projektdatei

- **Anforderung:** Für LH-FA-158 gilt: Speichern und erneutes Öffnen erhalten alle fachlichen Felder und ihre
  Reihenfolge. Jeder unveränderte, veränderte, fehlende, nicht lesbare und ungeprüfte Verweis sowie jeder fehlende
  Pfad wird richtig ausgewiesen. Ein erneut gestarteter Lauf erfüllt bei gleicher Umgebung LH-QA-05. Ein
  unterbrochener Speichervorgang hinterlässt die vorige oder die neue vollständige Fassung. Aufnahmen und
  Ergebnisdateien bleiben bitgleich.
- **Messmethode:** Mindestens 20 Projekte einschließlich eines leeren Projekts und eines Projekts mit 1000 Aufnahmen
  über CLI und Browser wechselseitig speichern und öffnen. Je mindestens 10 veränderte, fehlende, verschobene und
  nicht lesbare Dateien, 10 wiederholte Läufe mit Seeds, 10 unterbrochene Speichervorgänge und 10 unzulässige
  Projektdateien prüfen. Prüfsummen aller verwiesenen Dateien vor und nach jedem Fall vergleichen. Ausführung bei
  gesperrtem externem Netz.

### LH-QA-78 — Umgebungs-Zusage

- **Anforderung:** Build, Tests und Gates laufen in der Umgebung, die das Repository festlegt, und jeder Lauf belegt,
  welche es war. Jede Abweichung eines Pflichtwerkzeugs beendet den Lauf vor Build und Tests.
- **Messmethode:** Die Umgebungsprüfung vergleicht bei jedem Lauf alle Werkzeuge des Inventars mit ihrem Soll und gibt
  Soll und Ist aus. Je ein fehlendes Werkzeug, eine abweichende Version und ein vom Inventar abweichender Pin müssen zum
  Abbruch führen.

### LH-RB-01 — Programmiersprache

- **Art:** technisch
- **Vorgabe:** Die Bibliothek und CLI werden in Go entwickelt. Der klassische DSP-Kern benötigt weder CGO noch Python
  zur Laufzeit. Optionale Hardware- und Modelladapter dürfen native Bibliotheken nutzen; Python ist keine zwingende
  Laufzeitabhängigkeit.
- **Nachweis:** Erfolgreicher Build und Testlauf des DSP-Kerns mit CGO_ENABLED=0; separate Integrationstests für
  optionale Adapter.

### LH-RB-02 — Zielplattform und Build

- **Art:** technisch
- **Vorgabe:** Linux amd64 ist Muss; Linux arm64 ist Soll. Build und Tests laufen in einer festgelegten und
  belegbaren Umgebung. Die Versionen der Build- und Testwerkzeuge und der verwendeten nativen Bibliotheken sind im
  Repository gepinnt. Eine Prüfung vergleicht sie vor Build und Tests mit der vorhandenen Umgebung und lehnt
  Abweichungen ab. Docker ist keine Voraussetzung.
- **Nachweis:** Prüfprotokoll mit Werkzeug oder Bibliothek, Soll und Ist, danach erfolgreicher Build und
  automatisierter Testlauf.

### LH-RB-03 — Lokale Verarbeitung

- **Art:** technisch
- **Vorgabe:** Lokale Audioanalyse und Ergebnisbereitstellung funktionieren ohne Netzwerkzugriff oder externe
  Cloud-Dienste. Explizit gewählte Netzwerk-Ein- und -Ausgaben dürfen Netzwerkzugriff benötigen; sie sind keine
  Voraussetzung für lokale Analysen. Die lokale Web-GUI nach LH-FA-156 nutzt ausschließlich
  den explizit gestarteten Loopback-Zugang. CLI und Bibliothek funktionieren bei deaktiviertem Netzwerk.
- **Nachweis:** Abnahmetests bei deaktiviertem Netzwerk.

### LH-RB-04 — Build-Varianten

- **Art:** technisch
- **Vorgabe:** Core ist ohne CGO und ohne Python-Laufzeit baubar und enthält den klassischen DSP-Kern mit
  PCM-Schnittstelle. Full ergänzt alle verpflichtenden Formate sowie die gelieferten optionalen Codec-, Hardware- und
  Modelladapter. Beide Varianten sind in der geprüften Umgebung nach LH-RB-02 reproduzierbar baubar. Native
  Abhängigkeiten sind dokumentiert, versioniert und Teil dieser Prüfung; die Muss-Anforderungen gelten für Full,
  sofern nicht ausdrücklich Core zugeordnet. Core muss zusätzlich
  LH-FA-32–38 und LH-FA-42–43 für die verpflichtenden klassischen Referenzmodelle auf PCM und LH-FA-39–41 für die
  synthetischen klassischen Referenzfälle ohne native Laufzeit erfüllen. Core muss auch LH-FA-44–55 und LH-FA-56–77
  für die verbindlichen klassischen Referenzmodelle, PCM und zeitgestempelte MIDI-Ereignisse ohne native Laufzeit
  erfüllen. Core muss auch LH-FA-78–89 für die klassischen Filterprofile und PCM-Referenz-/Blindanalyse erfüllen. Von
  LH-FA-90–155 sind die ausdrücklich als Muss bezeichneten klassischen PCM-/MIDI-Grundfunktionen und Referenzprofile
  ebenfalls im Core ohne native Laufzeit bereitzustellen; Soll/Kann nach deklarierter Build-Unterstützung, normbezogene
  Softwaremessungen sind keine externe Zertifizierung. Full enthält alle Muss-Funktionen und gelieferten
  Soll-/Kann-Funktionen einschließlich entsprechender Adapter; Full ergänzt Audio- und Geräteadapter. Full stellt
  zusätzlich Live-MIDI-Geräteanbindung sowie die verpflichtende Dateiformat-/Audioadapterintegration bereit; physische
  Klangerzeuger sind nicht erforderlich. Die lokale Web-GUI nach LH-FA-156 gehört ab der ersten Auslieferung
  zum Full-Build.
- **Nachweis:** Separate Builds und automatisierte Tests für Core und Full; Format- und Adaptertests für Full.

---

## 5. Globale Out-of-Scope-Punkte

- Unbegrenzte rekursive Rückkopplung in reale Audioeingänge, automatische Überschreibung der Quelle, garantierte
  perfekte Inversion unbekannter oder nichtinvertierbarer Effekte. Selektive digitale Effektbearbeitung und Resynthese
  sind Bestandteil des Systems.
- Vollständige DAW, VST/LV2-Plugins, Cloud-Betrieb, globale Musik-Fingerprint-Datenbanken und Identifikation konkreter
  Personen.
- Garantierte Hard-Realtime-Verarbeitung, eindeutige Effekterkennung beliebiger Musikmischungen oder Nachweis der
  tatsächlichen historischen Effektkette allein anhand niedriger Modellfehler.
- Eigenes Training neuronaler Netze ist nicht zwingend gefordert; vortrainierte Modelle sind zulässig.

## 6. Glossar

| Begriff                  | Bedeutung im Lastenheft                                                                                                                                            |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| DSP                      | Digitale Signalverarbeitung                                                                                                                                        |
| PCM                      | Digitales Audiosignal aus diskreten Samplewerten                                                                                                                   |
| JSONL                    | Ein vollständiger JSON-Datensatz pro Zeile                                                                                                                         |
| SMF                      | Standard MIDI File                                                                                                                                                 |
| Core / Full              | Minimaler DSP-Build / vollständiger Build mit Adaptern                                                                                                             |
| Polyphon                 | Mehrere gleichzeitig erklingende musikalische Grundtöne                                                                                                            |
| Grundton                 | Frequenz, die der wahrgenommenen Tonhöhe zugeordnet wird                                                                                                           |
| Cent                     | Ein Hundertstel eines gleichstufigen Halbtons                                                                                                                      |
| Chorus                   | Effekt aus Überlagerung des Signals mit modulierten verzögerten Kopien                                                                                             |
| LFO                      | Niederfrequente Modulation eines Effektparameters                                                                                                                  |
| Modulationstiefe         | Maximale Abweichung der Verzögerung von ihrer Grundverzögerung                                                                                                     |
| Konfidenz                | Dokumentierter Bewertungswert zwischen 0 und 1; ohne Kalibrierung keine statistische Wahrscheinlichkeit                                                            |
| Unbestimmt               | Die vorhandene Evidenz reicht für eine belastbare Aussage nicht aus                                                                                                |
| Referenzkorpus           | Vereinbarte Audiosignale mit bekannten Soll-Ergebnissen                                                                                                            |
| Sensitivität             | Anteil korrekt erkannter positiver Referenzfälle                                                                                                                   |
| Spezifität               | Anteil korrekt erkannter negativer Referenzfälle                                                                                                                   |
| F1                       | Harmonisches Mittel aus Precision und Recall                                                                                                                       |
| RMS                      | Effektivwert eines Signals                                                                                                                                         |
| MIDI                     | Format für musikalische Ereignisse                                                                                                                                 |
| Wet/Dry                  | Verhältnis von Effekt- und Originalsignal                                                                                                                          |
| Mid/Side                 | Darstellung von Stereo-Mitten- und Differenzsignal                                                                                                                 |
| Analysis-by-Synthesis    | Modellanpassung durch Vergleich der Resynthese mit dem Original                                                                                                    |
| Residuum                 | Differenz zwischen Original und akzeptierter Gesamtrekonstruktion                                                                                                  |
| Resynthese               | Erzeugen von Audio aus einem gespeicherten Signalmodell                                                                                                            |
| Modellrevision           | Version des aktuell bewerteten Parametersatzes                                                                                                                     |
| Identifizierbarkeit      | Eindeutige oder hinreichend begrenzte Schätzung unter definierten Referenzbedingungen                                                                              |
| Hypothese                | Prüfbare Kombination aus Quellmodell, Effektkette, Parametern und Annahmen; keine Feststellung historischer Ursache                                                |
| Vorwärtsmodell           | Simulation der Wirkung einer Quelle und Effektkette auf das beobachtete Signal                                                                                     |
| Regularisierung          | Zusatzbewertung von Plausibilität, Komplexität oder weichen Annahmen im inversen Problem                                                                           |
| Harte / weiche Annahme   | Unverletzliche Beschränkung / gewichtete Präferenz                                                                                                                 |
| Top-k                    | Anteil der Fälle, in denen eine korrekte Kette in den ersten k bewerteten Kandidaten vorkommt; Äquivalenzgruppen dürfen nicht als eindeutiger Top-1-Treffer gelten |
| In-Sample                | Bewertung auf denselben Daten, die zur Modellanpassung dienten                                                                                                     |
| Sensitivität (Parameter) | Änderung der Zielfunktion bei definierten Parameterstörungen; nicht die Erkennungs-Sensitivität                                                                    |
| Patch                    | Versionierte Modulstruktur mit Ports, Parametern, Modulation und Routing eines Synthesizers                                                                        |
| VCO / DCO / VCF / VCA    | Virtuell-analoge Oszillator-, Filter- und Verstärker-Funktionsmodelle                                                                                              |
| AM / FM / PM             | Amplituden-, Frequenz- und Phasenmodulation                                                                                                                        |
| PWM                      | Pulsweitenmodulation                                                                                                                                               |
| ADSR                     | Attack, Decay, Sustain, Release                                                                                                                                    |
| Oversampling             | Verarbeitung mit höherer interner Abtastrate als die Ausgabe                                                                                                       |
| Aliasing                 | Faltung nicht darstellbarer Frequenzanteile in das Nutzband                                                                                                        |
| Voice Stealing           | Kontrollierte Wiederverwendung einer Stimme bei Kapazitätsgrenze                                                                                                   |
| Inverse Klangsynthese    | Schätzung plausibler Synthesizerstruktur und Parameter aus Audiodaten                                                                                              |
| RC-Filter                | Filtermodell erster Ordnung mit definiertem Tief-/Hochpass-Prototyp und Zeitkonstante                                                                              |
| Filterordnung            | Grad des definierten Übertragungsmodells; nicht identisch mit lokal gemessener Flankensteilheit                                                                    |
| Ladder / OTA             | Generische virtuell-analoge Modellfamilien; OTA bezeichnet einen Operational Transconductance Amplifier                                                            |
| Keytracking              | Änderung der nominalen Filterfrequenz in Abhängigkeit von Tonhöhe/MIDI-Note                                                                                        |
| LTI                      | Lineares zeitinvariantes System                                                                                                                                    |
| Referenzpaar             | Zeitlich zugeordnetes Anregungs- und Ausgangssignal                                                                                                                |
| THD                      | Verhältnis des RMS-Pegels harmonischer Verzerrungsanteile zum RMS-Grundton                                                                                         |
| Inverse Filteranalyse    | Schätzung von Filterverhalten, Parametern oder plausibler Topologie aus beobachteten Signalen                                                                      |
| STFT / ISTFT             | Kurzzeit-Fouriertransformation und inverse Transformation                                                                                                          |
| CQT                      | Constant-Q-Transformation                                                                                                                                          |
| LPC                      | Lineare prädiktive Kodierung/Analyse des Quelle-Filter-Modells                                                                                                     |
| MFCC                     | Mel-Frequenz-Cepstrumkoeffizienten                                                                                                                                 |
| HRTF / HRIR              | Richtungsabhängige kopfbezogene Übertragungsfunktion / Impulsantwort                                                                                               |
| EDT / DRR                | Early Decay Time / Direct-to-Reverberant Ratio                                                                                                                     |
| MPE                      | MIDI Polyphonic Expression, Ausdruck pro Note                                                                                                                      |
| LUFS / dBTP              | Lautheitseinheit relativ zu Full Scale / True-Peak-Pegel                                                                                                           |
| IMD                      | Intermodulationsverzerrung                                                                                                                                         |
| MLS                      | Maximum-Length-Sequence als definierte Testanregung                                                                                                                |
| RSS                      | Resident Set Size, physisch belegter Prozessspeicher                                                                                                               |

## 7. Historie

| Version | Datum      | Änderung         | Verweis |
| ------- | ---------- | ---------------- | ------- |
| 0.1.0   | 2026-12-25 | Initiale Fassung | —       |
| 0.2.0 | 2026-12-27 | Lokale Web-GUI ab erster Full-Auslieferung und Vergleich mit der CLI | LH-FA-156, LH-QA-75 |
| 0.3.0 | 2026-12-27 | Erweiterte Werkstatt im Browser, Fallzahlen der Audiorestaurierung | LH-FA-157, LH-QA-71, LH-QA-76 |
| 0.4.0 | 2026-12-29 | Lokale Projektdatei für Aufnahmen, Profile und Ergebnisse | LH-FA-158, LH-QA-77 |
| 0.5.0 | 2026-12-30 | Build, Tests und Referenzmessungen in geprüfter Umgebung mit gepinnten Werkzeugen, Docker ist keine Voraussetzung | LH-QA-11, LH-RB-02, LH-RB-04 |
| 0.6.0 | 2026-12-31 | Umgebungs-Zusage als eigene Qualitätsanforderung mit der Umgebungsprüfung als Messmethode | LH-QA-78 |
| 0.7.0 | 2027-01-02 | Web-Start ohne Zugangscode mit der Option `--ohne-startcode` | LH-FA-156 |
