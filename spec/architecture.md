# Architektur — Modularer DSP-Analyser

**Status:** Aktiv. **Letzte Änderung:** 2027-01-01.

Die Sicht leitet sich aus der [Spezifikation](specification.md) und dem [Lastenheft](lastenheft.md) ab.
Sie zeigt, wie ein Auftrag lokale Analyse, Klangerzeugung und Modellvergleich verbindet.

## 1. Komponenten-Übersicht

Die Pfeile zeigen Datenflüsse. Eine reine Analyse führt vom Eingang über die Zeitaufbereitung zu den
Detektoren. Die Modellsuche nutzt denselben Renderer wie die eigenständige Synthese.

```mermaid
flowchart LR
    Client["CLI und Bibliothek"] --> Entry["Auftragseingang"]
    Browser["Lokaler Browser"] --> Web["HTTP Driving Adapter"]
    Web --> Entry
    Entry --> Plan["Planung"]
    Plan --> Run["Auftragssteuerung"]
    Input["Audio und Ereignisse"] --> Time["Zeitaufbereitung"]
    Time --> Analysis["Analyse"]
    Time --> Render["Renderer"]
    Time --> Compare["Vergleich"]
    Analysis --> Search["Modellsuche"]
    Search --> Render
    Render --> Compare
    Compare -->|Score und Residuum| Search
    Analysis --> Output["Ergebnisse"]
    Search --> Output
    Render --> Output
    Compare --> Output
    Run --> Output
    Lab["Messlabor"] -->|Prüfauftrag| Entry
    Output -->|Messdaten| Lab
    Lab -->|Prüfbericht| Client
    Run --> Time
    Run --> Analysis
    Run --> Search
    Run --> Render
    Output --> Client
```

Der Rückweg vom Vergleich zur Suche verbindet abgeschlossene Modellbewertungen. Die kausalen
Rückführungen innerhalb eines Patches liegen vollständig im Renderer.

| ID | Komponente | Rolle |
|---|---|---|
| ARC-001 | Fachtypen | Zeitachsen, Audioblöcke, Ereignisse und Modellbeschreibungen |
| ARC-002 | Auftragseingang | Übersetzt Bibliotheksaufrufe und Kommandozeilenargumente in Aufträge |
| ARC-003 | Planung | Prüft Konfiguration, löst Modulabhängigkeiten auf und bindet Profile |
| ARC-004 | Auftragssteuerung | Besitzt Laufzustand, Puffer, Budgets, Abbruch und Abschluss |
| ARC-005 | Zeitaufbereitung | Ordnet PCM und Steuerereignisse der gemeinsamen Zeitachse zu |
| ARC-006 | Signaloperatoren | Transformationen, Filter, Ratenwandlung, Faltung und Messgrößen |
| ARC-007 | Analyse | Liefert Merkmale, Tonverläufe, Quellen, musikalische Struktur und Effektbefunde |
| ARC-008 | Renderer | Berechnet Stimmen, Filter, Effektketten und Bearbeitungen aus dem Signalgraphen |
| ARC-009 | Modellsuche | Erzeugt, bewertet und verfeinert Hypothesen unter gemeinsamen Grenzen |
| ARC-010 | Vergleich | Richtet Referenz und Modell aus, bildet Residuen und berechnet Fehlerterme |
| ARC-011 | Ergebnisse | Bildet fachliche Revisionen, Status und Abschlüsse vor der Ausgabe |
| ARC-012 | Adapterbindung | Verdrahtet beim Start Dienste, Portimplementierungen und Zugangspunkte |
| ARC-018 | Prüfsteuerung | Bindet die Referenzfälle des Messlabors an Aufträge und unabhängige Sollwerte |
| ARC-019 | Lokale Web-GUI | Bindet die Browsersitzung an dieselben Aufträge wie die CLI gemäß SPEC-067 |

Die Verträge aus SPEC-001 bis SPEC-004 verbinden die Komponenten. Der lokale Kern umfasst die
Signalverarbeitung und die ihm in LH-RB-04 zugewiesenen Profile. Full bindet zusätzliche Formate,
Geräte und gelieferte Erweiterungen über die Adapterbindung ein.

### Fachliche Zuständigkeiten

| Funktion | Federführung | Übergabe |
|---|---|---|
| Auftrag, Aufnahme und Formate | ARC-002, ARC-012 | Geprüfte Blöcke über ARC-005, Berichte über ARC-011 |
| Teilton-, Stimmen- und Strukturanalyse | ARC-007 | Zeitverläufe, Masken und anonyme Teilspuren |
| Effekt- und Dynamikanalyse | ARC-007 | Zeitlich abgegrenzte Urteile und konkurrierende Erklärungen |
| Synthese, Modulation und Routing | ARC-008 | Gerenderte Stimmen und ausgerichtete Summensignale |
| Filter und Grundoperationen | ARC-006 | Getrennte Instanzzustände für Analyse und Wiedergabe |
| Raum-, Zeit- und Tonhöhenbearbeitung | ARC-008 | Kanalbezogene Blöcke mit Abbildung der Zielzeit |
| Restaurierung | ARC-007, ARC-009, ARC-008 | Verlustmaske, Modellanteil und getrennte Bearbeitung |
| Rekonstruktion und Optimierung | ARC-009, ARC-010 | Revision, Score, Restspur und Unsicherheit |
| Raten, Zeit und Diagnose | ARC-004, ARC-005 | Fällige Ereignisse und positionsgenaue Störungsmeldungen |
| Virtuelles Messlabor | ARC-018 | Fallkennung, Sollprofil und ausgerichteter Ergebnisvergleich |
| Lokale Web-GUI | ARC-019, ARC-002 | Modulwahl, Status, Abbruch, Ergebnisabruf und Export |
| Projektdatei | ARC-003, ARC-015, ARC-019 | Geprüfte Verweise sowie Aufnahme, Profil und Seeds für die Planung |

ARC-018 bezeichnet die Prüfsteuerung des Messlabors aus LH-FA-155.a. Sie erzeugt eine definierte
Anregung, legt das Auswerteprofil fest und betreibt den Prüfling über den regulären Auftragseingang.
Eingefrorene Sollgrößen liegen außerhalb des zu bewertenden Analysepfads. Der Vergleich aus ARC-010
stellt die gemeinsamen Rechenoperationen bereit. Die unabhängige Sollberechnung bleibt beim Messlabor.

## 2. Schichten und Abhängigkeitsregeln

### Hexagonale Architektur

Die Rolle eines Ports folgt dem Aufrufer. Bei direkter PCM-Übergabe ruft der Client den Kern über
einen Driving Port auf. Beim Lesen einer Datei ruft der Kern den Decoder über einen Driven Port auf.
In beiden Fällen fließen Samples zum Kern.

Der Kern besitzt beide Portverträge. Ein Driving Adapter ruft einen Driving Port auf.
Ein Dienst implementiert den Anwendungsfall und nutzt Driven Ports für externe Leistungen.
Ein Driven Adapter implementiert jeweils die benötigte Leistung. Die Pfeile in diesem Diagramm
bezeichnen statische Abhängigkeiten. Die Abläufe in Abschnitt 4 zeigen dagegen den Nachrichtenfluss.

```mermaid
flowchart LR
    D["Driving Adapters: CLI, Bibliotheksfassade, Messlabor, lokale Web-GUI"] --> I
    subgraph Kern["Hexagon"]
        I["Driving Ports"] --> M["Fachmodell"]
        S["Dienste: planen und ausführen"] -->|implementieren| I
        S --> M
        S --> O["Driven Ports"]
        O --> M
    end
    A["Driven Adapters: Medien, Geräte, Ressourcen, Ergebnisziele"] -->|implementieren| O
    W["Bootstrap"] --> D
    W --> S
    W --> A
```

| Bereich | Verantwortung | Zulässige direkte Abhängigkeiten im Projekt |
|---|---|---|
| `src/hexagon/model` | ARC-001 und fachliche Zustandswerte | keine äußere Schicht |
| `src/hexagon/ports/driving` | Aufträge steuern gemäß SPEC-044 | Modell |
| `src/hexagon/ports/driven` | Quellen, Ziele und Ressourcen gemäß SPEC-044 | Modell |
| `src/hexagon/services` | ARC-003 bis ARC-011 | Modell sowie die unten je Komponente genannten Portgruppen und Dienste |
| `src/adapters/driving` | ARC-002, ARC-018 und ARC-019 | Driving Ports und Modell |
| `src/adapters/driven` | ARC-013 bis ARC-017 einschließlich Berichtsexport | Driven Ports und Modell |
| `src/bootstrap` | ARC-012 als einziger Ort der konkreten Verdrahtung | Dienste, Ports, Modell und beide Adaptergruppen |

Innerhalb der Dienste gelten folgende direkte Abhängigkeiten zusätzlich zum Modell. Eine dort nicht genannte
Portgruppe darf die Komponente nicht verwenden.

| Komponente | Fachliche Abhängigkeiten |
|---|---|
| ARC-006 | keine |
| ARC-005, ARC-007, ARC-008, ARC-010 | ARC-006 |
| ARC-009 | ARC-007, ARC-008, ARC-010 |
| ARC-003 | Driving Ports. Driven Ports für Profilbeschreibungen (Ressourcenport) sowie Projektdatei und Dateiverweise (Projektport) |
| ARC-004 | ARC-003 und ARC-005 bis ARC-011 sowie erforderliche Auftragsports aus Driving und Driven Ports |
| ARC-011 | Driving Ports. Driven Ports für Anlegen des Ergebnisstands, Veröffentlichung und bestätigte Revisionen |

ARC-012 erzeugt die konkreten Adapter und injiziert die benötigten Ports vor dem ersten Auftrag.
ARC-003 entscheidet anhand der angebotenen Fähigkeiten über die fachliche Zulässigkeit.
ARC-004 hält die Bindungen für die Auftragsdauer. In den Sequenzdiagrammen bezeichnet „Adapterbindung“
die gebundene Laufzeitschnittstelle. Der Aufbau selbst ist mit dem Start abgeschlossen.

ARC-016 nimmt optional Aufträge über das Netz entgegen. Liest der Auftrag über denselben Transport
PCM oder schreibt er Ergebnisse, übernimmt ein getrennter Driven Adapter diese Rolle.
Die Ressource kann gemeinsam genutzt werden. Der Kern erhält ausschließlich die Portverträge.
Das Messlabor ruft denselben Eingang wie die CLI auf und verwendet unabhängige Sollwerte.

Die Planung liest die Modulprofile aus dem gebundenen Angebot. Ein interner Detektor kann als Vorleistung
dienen, ohne eigene Ergebnisse zu veröffentlichen. Die Ausführung besitzt den veränderlichen Zustand je
Auftrag. Zwei Aufträge können dieselbe unveränderliche Profildarstellung verwenden.

### Port und Adapter je Anwendungsfall

| Portrolle | Port im Kern | Adapter außerhalb des Kerns | Aufrufer |
|---|---|---|---|
| Driving | Auftrag planen und Lauf steuern | Driving Adapter für CLI, Bibliothek, Messlabor oder lokale Web-GUI | ARC-002, ARC-018 oder ARC-019 |
| Driving | Module, Status und bestätigte Ergebnisse abrufen | CLI, Bibliothek und lokaler HTTP-Adapter | ARC-002 und ARC-019 |
| Driving | Projekt verwalten | Driving Adapter für CLI | ARC-002 |
| Driven | Ergebnisstand anlegen und bestätigte Revisionen bereitstellen | Lokaler Ergebnisadapter mit Lesezugriff | ARC-011 |
| Driving | PCM direkt übergeben | Driving Adapter für Bibliotheksaufrufe | ARC-002 |
| Driven | Audio lesen oder schreiben | Driven Adapter für Datei, Gerät oder Netzwerk | ARC-004 |
| Driven | Ressourcen auflösen | Driven Adapter für lokale Profile und Sollreferenzen | ARC-003 |
| Driven | Projektdatei ablegen und Dateiverweise prüfen | Driven Adapter für lokale Projektdateien | ARC-003 |
| Driven | Ergebnis veröffentlichen | Driven Adapter für Speicher, Datei oder Ergebnisstrom | ARC-011 |

Eine CLI, die JSONL auf stdout schreibt, aktiviert zwei Rollen. Der Driving Adapter startet den Auftrag.
Der Driven Adapter für Ergebnisse besitzt den Schreiber. Die Verdrahtung über ARC-012 stellt sicher,
dass nur dieser Schreiber den Ergebnisstrom bedient. Der Driving Adapter erhält die Abschlussdiagnose
über den Rückgabewert. Das verhindert eine zweite Ausgabe desselben Abschlusses.

Für LH-FA-155 liefert der Driving Adapter des Messlabors die Referenzkennung. ARC-003 prüft die Bindung
über den Driven Port für Ressourcen. Fehlt die Sollreferenz, erreicht SPEC-011 den Aufrufer vor dem Start.
Bei gültiger Referenz bewertet ARC-010 die Anregung. ARC-011 veröffentlicht auch unbestimmte Messungen
über denselben Driven Port wie reguläre Messwerte. Für LH-FA-141 prüft ARC-003 vorab Gewichte und Skalen.
Bei LH-FA-13 bestimmt der Dienst die Tickintervalle und Kanalbelegung. Der Driven Adapter für MIDI
schreibt diese Ereignisse in das Zielformat und meldet das Ergebnis der Rückleseprüfung.

## 3. Externe Abhängigkeiten

| ID | Schnittstelle | Daten und Rolle | Austauschbarkeit |
|---|---|---|---|
| ARC-013 | Lokale Medien | Dateien und Standardströme für Audio und Berichte | Decoder und Encoder je Formatprofil |
| ARC-014 | Geräte | Live-Audio und zeitgestempelte Steuerereignisse | Aufnahme- und Ereignisadapter |
| ARC-015 | Lokale Ressourcen | Patches, Modelle, Sampledaten, Profile, Projektdateien und Prüfsummen | Lokale Leser je Dokumentart, Schreiber für Projektdateien |
| ARC-016 | Netzwerk | Optionale Übertragung von Dateien, PCM und Ergebnissen | Explizit aktivierter Transport |
| ARC-017 | Driven Adapter für Modelle | Auswertung lokal verfügbarer Modelle | Je nach ausgewiesenem Modulprofil |

Der Plan wählt für jeden Auftrag die benötigten gebundenen Ports. Bei direkter PCM-Übergabe
läuft die Verarbeitung vollständig innerhalb des aufrufenden Prozesses. Die lokale Ablage verwendet
Dateien für persistente Artefakte und temporäre Daten gemäß SPEC-024.

## 4. Abläufe und Entscheidungen

Die Übersicht ordnet jede Funktion ihrem Hauptablauf zu. Die Bereiche umfassen beide Endpunkte.
Für Detektoren und Signaloperatoren mit gleichem Ablauf beschreibt die Spezifikation die jeweilige Rechnung.
Eigene Diagramme zeigen Entscheidungen, die mehrere Komponenten oder unabhängige Zustände betreffen.
Für die Lieferpriorität jedes Zweigs gilt das Lastenheft.

| Kennungen | Hauptablauf | Ergänzende Sicht |
|---|---|---|
| LH-FA-01 bis LH-FA-10 | Auftrag vorbereiten und PCM analysieren | Planung, Strom und Ergebnisse |
| LH-FA-11 bis LH-FA-25 | Befunde auswerten | Quellentrennung und Dry-Status |
| LH-FA-26 bis LH-FA-31 | Medien und Berichte austauschen | Adapter, Zeitbasis und Abschluss |
| LH-FA-32 bis LH-FA-43 | Modell rendern und bearbeiten | Konvergenz, Abbruch und Modellimport |
| LH-FA-44 bis LH-FA-55 | Hypothesen vergleichen | Inverse Suche und gemeinsames Budget |
| LH-FA-56 bis LH-FA-72 | Stimmen und Patches ausführen | Routing und Ereignisse |
| LH-FA-73 bis LH-FA-89 | Synthese und Filter rekonstruieren | Vorwärtsmodell und Suchschleife |
| LH-FA-90 bis LH-FA-103 | Signal und Merkmale transformieren | Rasterwechsel und Ergebniszeit |
| LH-FA-104 bis LH-FA-116 | Dynamik und Raumantwort untersuchen | Signalweg und Paarvergleich |
| LH-FA-117 bis LH-FA-128 | Zeit und musikalische Ereignisse abbilden | Ereigniszeit und Revisionen |
| LH-FA-129 bis LH-FA-135 | Spielweisen und Quellen rendern | Stimmenbindung und Patch |
| LH-FA-136 bis LH-FA-141 | Modellgüte bewerten | Unabhängige Messung und Bewertung |
| LH-FA-142 bis LH-FA-146 | Störungen erkennen und behandeln | Reparaturmaske und Schutzstatus |
| LH-FA-147 | Signalqualität messen | Messband, RMS-Bezug und unabhängiger Sollvergleich |
| LH-FA-148 bis LH-FA-155 | Ausführung koordinieren und messen | Zeitraster, Wechsel, Snapshot und Messlabor |
| LH-FA-156 | Lokale Dateianalyse bedienen | Web-GUI, Fortschritt, Ergebnisanzeige und Export |
| LH-FA-157 | Erweiterte Werkstatt bedienen | Hörprobe, Klangansicht, Messansicht und lokale Beispiele |
| LH-FA-158 | Projektdatei verwalten | Verweise prüfen, speichern und Lauf wiederholen |

### Bedienwege und Portgrenzen

[Die Aufgaben aus SPEC-069](specification.md#spec-069--bedienwege-und-ergebnisse-je-fachaufgabe)
binden je einen Hauptweg. Die bestehenden Driving Ports für Planung, Laufsteuerung und Ergebnisabruf
tragen die fachlichen Eingaben. Die Portwahl folgt dem fachlichen Vorgang. Eine Bildschirmseite kann mehrere
Vorgänge bedienen, etwa eine Filterantwort betrachten und anschließend zwei gemessene Signale vergleichen.

#### Wer den Zustand besitzt

| Zustand | Zuständig | Übergabe und Gültigkeit |
|---|---|---|
| Suche, Bereich, Fokus, Cursor, Zoom | Präsentation im jeweiligen Driving Adapter | Lokale Navigation, keine neue Fachrevision |
| Varianten und Merkliste | Lokale Bedienprobe im Adapter | Deklarative Beispieldaten, direkter Download innerhalb der Ansicht |
| Auswahl, Eingabefehler, Vorschau | Aufrufender Adapter | Sendet nur fachliche Eingaben an die Planung. Geräte und Dateien bleiben an ihren Zugang gebunden. |
| Projekt über CLI | ARC-003 | Hält das Projekt je Aufruf. Gültig ist die über ARC-015 ersetzte Datei. |
| Projekt im Browser | Präsentation in ARC-019 | Bleibt im Tab bis zum Herunterladen. Der Dienst erhält nur Aufnahme, Auftragsprofil und dessen Ressourcen. |
| Aufgelöstes Profil | ARC-003 | Prüft Abhängigkeiten, Ressourcen und Fähigkeiten erneut und liefert Plan oder Diagnose |
| Reservierung und Zugang | ARC-019 für die lokale Dateisitzung | Bindet Sitzung und Anforderungskennung an höchstens eine aktive Auftragskennung |
| Ausführung | ARC-004 | Besitzt Zeitposition, Budget, Abbruch, Schaltgrenzen und Laufende |
| Stimmen und wirksamer Patch | ARC-008 im Ausführungskontext von ARC-004 | Schaltet nur geprüfte Graphen und quittiert Ereignisse mit Identität und Position |
| Kandidat und Bewertung | ARC-009 und ARC-010 | Suche besitzt den Kandidaten, Vergleich liefert unabhängige Terme mit Referenzbezug |
| Bestätigter Ergebnisstand | ARC-011 und gebundene Ergebnisablage | Veröffentlicht Revision, Gültigkeit und Abschluss. Der Adapter liest über den Ergebniszugang. |
| Kontrollurteil des Messlabors | ARC-018 | Verknüpft freigegebene Messdaten mit separat gebundenen Sollwerten und Prüfprofil |

Lokale Beispiele nutzen keine fachlichen Ports. Der Wechsel zur Berechnung erzeugt einen getrennten
Entwurf im Driving Adapter. Der Messvergleich im HTML-Prototyp verwendet lokale Signalpaare. Für eine
fachliche Messung bindet ARC-010 die beiden Eingänge erneut anhand ihrer Herkunft. Ein Bericht liest die
bestätigte Revision. Ansichtszustand, Modellkurve und Beispielvergleich gelangen weder in die Rangbildung
noch in den Ergebnisport. Ein lokaler Dateiname verleiht keine Leseberechtigung auf dem Server.

#### Zuordnung der Wege aus SPEC-069

Die Tabelle benennt pro Weg den zuständigen Dienst nach der Eingangsprüfung und den Rückweg.
ARC-012 bindet die benötigten Adapter beim Start. Die Präfixe der Aufgaben stehen ausschließlich in
der Dokumentation. Ein Aufruf übergibt die fachliche Modulwahl und das Profil gemäß SPEC-001.

| Weg | Driving Port und fachlicher Pfad | Rückweg und Konflikt |
|---|---|---|
| E | Eingaben planen. ARC-003 prüft das Profil, ARC-004 liest über den Medienport und ARC-005 bildet die Zeitachse. | ARC-011 liefert Medienbefund oder Decoderdiagnose. Ein defekter Eingang erreicht keinen Detektor. |
| P | Profil planen. ARC-003 löst Regeln und lokale Ressourcen über ARC-015 auf. | Wirksame Bindung oder Feldkonflikt zurück zum Adapter. Die Planung schaltet keinen aktiven Graphen um. |
| A | Analyse beauftragen. ARC-004 führt ARC-005 und ARC-007 mit den Operatoren aus ARC-006 aus. | ARC-011 publiziert Befunde und Gültigkeit. Ein fehlender Befund bleibt vom Modulfehler unterscheidbar. |
| T | Transformation beauftragen. ARC-004 bindet Raster aus ARC-005 und die Operatorfolge aus ARC-006. | ARC-011 gibt Koeffizienten, Zeitbezug oder Signal frei. Ein unzulässiger Bereich stoppt den betroffenen Plan. |
| R | Rendering beauftragen. ARC-004 übergibt Graph und geordnete Ereignisse an ARC-008 mit ARC-006. | ARC-011 bestätigt Ausgang und Schutzstatus. Ein ungültiger Graph bleibt außerhalb des Renderers. |
| C | Vergleich beauftragen. ARC-005 ordnet Zeitachsen zu, ARC-010 prüft Ausrichtung und Referenz und nutzt ARC-006. | ARC-011 veröffentlicht Fehlerterme mit Gültigkeit. Fehlende Überdeckung erzeugt keinen numerischen Gewinner. |
| S | Suche beauftragen. ARC-009 nutzt ARC-007 für Evidenz, ARC-008 für Kandidaten und ARC-010 zur Bewertung. | ARC-004 begrenzt das gemeinsame Budget. ARC-011 veröffentlicht angenommene Revisionen und den Abschlussgrund. |
| L | Lauf und Ereignisse steuern. ARC-004 koordiniert Blockgrenzen und Bestätigungen, ARC-005 ordnet den Ereigniszeitpunkt zu. | ARC-011 liefert Status und Endstand. Der Diagnosekanal führt Ressourcenbefunde getrennt. |
| B | Stand abrufen oder gebundenes Dokument übertragen. ARC-003 prüft Importe, ARC-004 steuert den Transfer, ARC-011 bestätigt den Stand. | Ein Lese- oder Schreibfehler ändert keine bestätigte Quellrevision. Der Zieladapter meldet den Übertragungsstatus. |
| V | Vorhandene Ergebnisse lesen. Der Adapter legt Ansicht und lokale Modellkurve über die Daten von ARC-011. | Rückkehr verwirft die Ansichtsänderung und erhält die Messdaten. |
| I | Status oder Nachweise lesen. ARC-004 liefert Laufbezug, ARC-011 die belegten Daten. Der Diagnosekanal folgt SPEC-017. | Fehlende Protokolle bleiben offen. Die Ansicht hat keinen schreibenden Zugriff auf Echtzeitzustand. |
| M | ARC-018 stößt über den Driving Port einen Prüflauf an. ARC-003 bindet das Sollprofil und ARC-010 bewertet die Antwort. | ARC-011 liefert Messdaten. ARC-018 bildet das unabhängige Urteil oder nennt die fehlende Referenz. |
| W | ARC-019 bindet die Dateisitzung an Planung, Laufsteuerung und Lesezugang gemäß SPEC-067. | Status per SSE oder Abruf und Download derselben Revision. Ein Sitzungsfehler bleibt an der HTTP-Grenze. |

#### Bindung von Quellen, Senken und Ereignissen

| Aufgabe | Zusätzlicher Übergang | Entscheidung bei Störung |
|---|---|---|
| LH-FA-01, LH-FA-26 und LH-FA-30 | ARC-013 liest die angegebene Datei. ARC-005 übernimmt auch das Zeitraster der Referenzereignisse. | Fehlende RAW-Angaben oder eine ungültige Zeitkarte stoppen die jeweilige Bindung. |
| LH-FA-02 und LH-FA-28 | Die Bibliothek übergibt Blöcke direkt. Bei gebundenem Transport liest oder schreibt ARC-004 über den jeweiligen Driven Port. | Der bestätigte Verbrauch und die bestätigte Ausgabe bleiben getrennt. |
| LH-FA-10, LH-FA-69 und LH-FA-134 | ARC-014 liefert lokal freigegebene Geräteereignisse. Der Dateipfad nutzt ARC-013. ARC-005 ordnet beide Zeitquellen. | Geräteverlust löst Freigabe und Diagnose aus. Ein verlorener Browserkontakt hat keine Gerätehoheit. |
| LH-FA-08, LH-FA-13, LH-FA-29 und LH-FA-31 | ARC-011 übergibt die Revision an den Ergebnisadapter. Für gerenderte Samples nutzt ARC-004 die Audiosenke. | Nur der gewählte Schreiber besitzt den Ausgabestrom. Ein Abbruch hinterlässt einen erkennbaren Teilstand. |
| LH-FA-42 bis LH-FA-44, LH-FA-54 und LH-FA-72 | ARC-015 liefert deklarative Ressourcen an die Planung. Der Export nutzt die bestätigte Modellbeschreibung. | Versions- und Ressourcenfehler beenden die Prüfung vor dem Ersetzen. |
| LH-FA-87, LH-FA-93, LH-FA-111 und LH-FA-112 | ARC-003 prüft Rollen und Kanalpaare. ARC-005 führt die Achsen zusammen. ARC-006 berechnet die Signaloperation. | Bei fehlender Referenz bleibt die Messung gesperrt. Eine vorhandene IR kann getrennt zur Faltung dienen. |
| LH-FA-148, LH-FA-149 und LH-FA-153 | ARC-005 liefert die Zeitabbildung, ARC-004 protokolliert Blockgrenzen und Abschluss. ARC-010 prüft vergleichbare Läufe. | Fehlender Beleg und nachgewiesene Abweichung bleiben getrennte Zustände. |
| LH-FA-150 bis LH-FA-152 | ARC-003 prüft den Steuerweg, die Zielversion oder den Snapshot. ARC-004 koordiniert die sichere Grenze mit ARC-008. | Eine abgelehnte Änderung lässt Zustand und wirksame Revision unangetastet. |
| LH-FA-154 und LH-FA-155 | Die Laufdiagnose beobachtet ARC-004. ARC-003 bindet die Sollwerte über den Ressourcenport für den von ARC-018 angeforderten Messlauf. | Diagnoseverlust markiert eine Lücke. Ein unvollständiges Messprofil liefert kein positives Urteil. |

Die lokale Web-GUI verwendet ausschließlich die nach SPEC-067 erlaubten Operationen und Dateimodule.
Die Adapter für Geräte, Mehrfacheingänge und Prüfsteuerung behalten ihre eigenen Fähigkeiten.
Bei einem nur intern benötigten Übergang wie LH-FA-27 liefert der vorhandene Auftrag die Diagnose.
Die Oberfläche zeigt die für die Entscheidung nötige Kanal- und Zeitinformation.

#### Vom Beispiel zur bestätigten Revision

```mermaid
sequenceDiagram
    actor U as Nutzer
    participant UI as Bedienansicht
    participant D as Driving Adapter
    participant P as Auftragseingang und Planung
    participant L as Auftragssteuerung über Driving Port
    participant F as Fachlicher Dienst
    participant O as Ergebnisdienst
    U->>UI: Variante wählen und merken
    UI-->>U: Gekennzeichneten Beispielfall zeigen
    U->>UI: Werkzeug öffnen
    UI->>D: Zugang und verfügbare Profile prüfen
    alt Benötigter Zugang fehlt
        D-->>UI: Grund und geeignete Betriebsart
    else Zugang vorhanden
        U->>UI: Eigene Eingaben bestätigen
        UI->>D: Konfiguration und Eingabebindung
        D->>P: Über Driving Port prüfen und planen
        alt Plan ungültig
            P-->>D: Feld und Diagnose
            D-->>UI: Entwurf erhalten
        else Plan gültig
            P-->>D: Aufgelöster Plan
            U->>UI: Start bestätigen
            UI->>D: Geprüften Stand starten
            D->>L: Auftrag mit wirksamer Bindung
            L->>F: Fachoperation im Auftragskontext
            alt Ausführung erfolgreich
                F-->>L: Signal oder Befund mit Gültigkeit
                L->>O: Revision und Abschluss bestätigen
            else Abbruch oder Fehler
                L->>O: Grund und bestätigten Umfang festhalten
            end
            D->>O: Stand über Leseport abrufen
            O-->>D: Kennung, Revision und Status
            D-->>UI: Zugehörigen Stand anzeigen
        end
    end
```

Der Ablauf zeigt die fachliche Reihenfolge. Im Dateiprofil erstellt die Ansicht zunächst die Vorschau
aus den Modulbeschreibungen. Der Server prüft den Entwurf beim Start innerhalb von SPEC-067.
Die Planprüfung und Annahme verwenden dort denselben Startversuch. Der Wechsel des Werkstattbereichs
ändert ausschließlich die Ansicht. Eine ältere Meldung darf keine neuere Revision verdrängen.
Nach Verbindungsverlust fragt ARC-019 den Stand über die bestehende Zuordnung ab. Ein Abbruch konkurriert
mit dem fachlichen Abschluss ausschließlich in ARC-004. Die Ansicht übernimmt das bestätigte Urteil.

#### Ereignisse, Annahme und Wiederherstellung

Bei einem offenen Lauf bezeichnet die Ansicht die aktive Graphversion und die letzte bestätigte Position.
Änderungen an einem Entwurf und Änderungen im laufenden Signalweg haben unterschiedliche Lebenszeiten.
Eine bestätigte Planung kann erneut scheitern, wenn der Lauf vor der Umschaltgrenze endet.

```mermaid
sequenceDiagram
    actor U as Bediener
    participant A as Freigegebener Driving Adapter
    participant D as Auftragsdienst
    participant P as Planung
    participant Z as Zeitaufbereitung
    participant R as Renderer
    participant E as Ergebnisdienst
    U->>A: Patch oder Sicherungsstand auswählen
    A->>D: Änderung mit Laufbezug und Zielposition
    D->>P: Ressourcen, Graph und Kompatibilität prüfen
    alt Eingabe oder Profil ungültig
        P-->>D: Diagnose
        D-->>A: Aktiven Stand erhalten
    else Zulässig
        P-->>D: Geprüfter Plan
        D->>Z: Zulässige Ereignisgrenze bestimmen
        Z-->>D: Position auf der wirksamen Zeitachse
        alt Lauf bereits beendet
            D-->>A: Bestehender Abschluss
        else Grenze erreicht
            D->>R: Geprüften Übergang ausführen
            R-->>D: Wirksamer Zustand oder Ablehnungsgrund
            D->>E: Tatsächliche Version und Position bestätigen
            E-->>D: Veröffentlichten Stand melden
            D-->>A: Bestätigung mit Ereignisbezug
        end
    end
    A-->>U: Aktive Version und Diagnose anzeigen
```

Der Dienst ist der von ARC-004 gesteuerte Anwendungsfall. Die Darstellung fasst ihn mit seinem Driving Port
zusammen. Eine eingereichte Änderung bleibt bis zur Bestätigung als ausstehend markiert. Der Snapshot bindet
den Zustand an seiner konsistenten Grenze. Erst nach vollständiger Prüfung dürfen Phasen, Stimmen, Puffer und
Zufallszustände gemeinsam übernommen werden. Bei einem fehlgeschlagenen Wechsel liefert der Ergebnisdienst
die tatsächlich wirksame Version. Ein verspätetes Ereignis für eine ersetzte Stimme trifft auf die bisherige
Ereigniskennung und erhält eine Diagnose gemäß LH-FA-68.a.

#### Lesefehler, Navigationswechsel und Wiederholung

| Situation | Entscheidung an der Grenze | Beobachtbares Ergebnis |
|---|---|---|
| Zwei Ansichten zeigen unterschiedliche Stände | Der Driving Adapter prüft Auftragskennung und Revisionsfolge vor der Übernahme. | Der ältere Stand kann einen neuen Abschluss nicht verdrängen. |
| Quelle oder Profil seit Vorschau geändert | ARC-003 prüft die tatsächliche Bindung beim Start. | Der Adapter zeigt den betroffenen Eingang oder Feldfehler und bewahrt die letzte gültige Ausgabe gemäß SPEC-067. |
| Gültiges Signal ohne Messgrundlage | ARC-007 oder ARC-010 liefert den fachlichen Status über ARC-011. | Die Zeitstelle bleibt auswählbar. Der Export enthält den fachlichen Grund. |
| Anwender wechselt von Messung zu Modell | Der Adapter hält die Quellrevision fest und verändert ausschließlich die Modellansicht. | Die Rückkehr rekonstruiert die Messansicht aus derselben Revision. |
| Laufender Vergleich verliert eine Ressource | ARC-004 beendet die betroffene Berechnung gemäß Profil und meldet den Grund an ARC-011. | Die Ansicht trennt abgeschlossene Vergleiche von offenen Fällen und zeigt den letzten bestätigten Stand. |
| Übertragung des Berichts bricht ab | Der Ergebnisadapter beendet die Übertragung und gibt die Lesebindung frei. | Ein erneuter Abruf derselben verfügbaren Revision löst keine DSP-Ausführung aus. |

### LH-FA-01, LH-FA-08 und LH-FA-28 — Dateianalyse über Driving und Driven Adapters

```mermaid
sequenceDiagram
    participant D as Driving Adapter · CLI
    participant I as Driving Port · Analyseauftrag
    participant S as Auftragsdienst
    participant Q as Driven Adapter · WAV
    participant Z as Driven Adapter · JSONL
    D->>I: Analyse anfordern
    I->>S: Auftrag an gebundenen Dienst übergeben
    loop Bis Ende oder Fehler
        S->>Q: Über Driven Port nächsten Block lesen
        Q-->>S: PCM, Ende oder Lesefehler
        alt Gültiger Block
            S->>S: Merkmale und fachliche Revision bilden
            S->>Z: Über Driven Port Ereignis veröffentlichen
            Z-->>S: Übernahme, Rückstau oder Schreibfehler
        else Reguläres Ende
            S->>S: Restfenster einmal auswerten
            S->>Z: Restereignisse und Abschluss über Ergebnisport
        else Lesefehler
            S->>Z: Fehlerabschluss bei verfügbarem Ziel
        end
    end
    S-->>I: Abschlussstatus und Diagnose
    I-->>D: Auftragsresultat
```

Der Driving Adapter übersetzt Argumente und setzt den Exitcode gemäß SPEC-052. Der Driven Adapter für WAV
dekodiert Frames. Der Driven Adapter für JSONL serialisiert die bereits zugeordneten Revisionen.
Bei Rückstau pausiert die Dateiquelle bis zur Bestätigung. Bei Schreibfehler endet der Versand gemäß SPEC-044.
Die Diagnose erreicht die CLI über den Driving Port auch bei ausgefallenem Ziel.

### LH-FA-156 — Lokale Dateianalyse aus dem Browser

Die CLI startet im Full-Build mit `dsp-analyser web` die lokale Sitzung. ARC-012 verbindet den HTTP-Adapter
ARC-019 mit denselben Driving Ports wie die CLI-Dateianalyse. Der Browser liefert die gewählte Datei und die
fachlichen Eingaben. ARC-019 prüft Herkunft, Sitzung und Eingabegrenzen gemäß SPEC-067 und übersetzt das
Formular in SPEC-001. ARC-003 entscheidet über die gültige Modulwahl. ARC-004 besitzt die Ausführung.

ARC-019 verwaltet den lokalen Zugang und die Zuordnung zwischen Anforderungs- und Auftragskennung.
Der Driven Adapter für das Ergebnisziel übernimmt über ARC-011 die Revisionen gemäß SPEC-052.
Die Sitzung hält eine lesbare Sicht auf bestätigte Daten. Die Browseransicht ordnet diese Daten zeitlich
nach LH-FA-156.a und zeichnet die Chorus-Simulation aus LH-FA-24.a mit eigenen Steuereingaben.
Der Kern kennt Aufträge, Fortschrittsstände und Abschlussgründe. HTTP, Browserzustand und SSE gehören
zum Adapter. Die lokale Dateianalyse über den Browser benötigt keine Aktivierung von ARC-016.

```mermaid
sequenceDiagram
    actor U as Nutzer
    participant C as CLI und Startbindung
    participant B as Browser
    participant W as ARC-019 · HTTP Driving Adapter
    participant P as Driving Ports · Auftrag
    participant S as Planung und Auftragsdienst
    participant Q as Driven Adapter · lokale Datei
    participant Z as Driven Adapter · Ergebnisablage
    U->>C: dsp-analyser web
    C->>W: Lokalen Listener und Sitzung starten
    W-->>C: Adresse und einmaliger Zugang
    C-->>U: Adresse und Startcode am Terminal, auf Wunsch ohne Code
    U->>B: Adresse öffnen und verlangten Code eingeben
    B->>W: Sitzung öffnen und Module abfragen
    W->>P: Verfügbare Profile anfordern
    P-->>W: Module, Einheiten und Grenzen
    W-->>B: Formular mit wirksamen Vorgaben
    U->>B: Datei wählen, Module konfigurieren und starten
    B->>W: POST /api/jobs mit Datei, Profil, Ressourcen und Anforderungskennung
    W->>P: Auftrag mit lokaler Medienreferenz planen
    P->>S: Profil und Ressourcen prüfen
    alt Planung abgelehnt
        S-->>P: Diagnose mit Feld oder Eingang
        P-->>W: Ablehnung
        W-->>B: Korrigierbare Fehlermeldung
    else Plan gültig
        S-->>P: Gebundener Plan
        P-->>W: Plan bestätigt
        W->>P: Lauf einmal starten
        P->>S: Auftrag ausführen
        P-->>W: Auftragskennung
        W-->>B: 202 mit Statusadresse
        B->>W: Ereignisstrom öffnen
        loop Bis zum Endzustand
            S->>Q: Eingabeblock über Medienport lesen
            Q-->>S: PCM, Ende oder Fehler
            S->>Z: Revision über Ergebnisport veröffentlichen
            Z-->>S: Bestätigung oder Rückstau
            W->>P: Letzten Auftragsstand abfragen
            P-->>W: Phase, Frameposition und Status
            W-->>B: SSE mit aktuellem Stand
            opt Nutzer fordert Abbruch an
                B->>W: POST /api/jobs/{id}/cancel
                W->>P: Abbruch für dieselbe Kennung
                P->>S: Abbruch gemäß SPEC-052 verarbeiten
            end
        end
        alt Erfolg mit bestätigtem Abschluss
            B->>W: Ergebnis oder Export abrufen
            W->>P: Freigegebenen Stand anfordern
            P->>S: Ergebnis für die Auftragskennung lesen
            S->>Z: Bestätigte Revisionen über Leseport abrufen
            Z-->>S: Unveränderlicher Ergebnisstand
            S-->>P: Daten nach SPEC-003
            P-->>W: Bestätigte Ergebnisdaten
            W-->>B: Zeitverlauf oder Export gemäß SPEC-027
            B-->>U: Messwerte und getrennte Simulation anzeigen
        else Abbruch oder technischer Fehler
            W-->>B: Endstatus mit Diagnose und erreichtem Stand
        end
    end
```

Der Dienst setzt den Lauf auch bei getrennter Browserverbindung fort. Der Statusabruf beobachtet die
Verarbeitung. Die Bestätigung am Ergebnisport steuert den Rückstau. Bei einer erneuten Verbindung genügt
die vorhandene Auftragskennung für den Vergleich der Stände innerhalb der autorisierten Sitzung.

### LH-FA-157 — Erweiterte Werkstatt im Browser

Die Werkstatt ist eine Präsentation im Driving Adapter ARC-019. Sie verwendet Sitzung und Ports der lokalen
Dateianalyse. Messwerte liest sie über den Ergebniszugang von ARC-011. Hörprobe, Klangvorschau,
Quellenvergleich, Messansichten, Beispiele und Merkliste rechnen im Browser. Ihr Zustand bleibt dort und
erreicht keinen fachlichen Port. Eine zweite Vergleichsdatei verlässt den Browser nicht. Getrennte und
bearbeitete Fassungen entstehen über CLI oder Bibliothek und gelangen als Datei in den Vergleich. Die
Ansicht führt die Herkunft Messung, Simulation oder Beispiel an jedem dargestellten Wert mit. Geräte und
freie Bearbeitung des Patch-Graphen gehören zu anderen Adaptern.

### LH-FA-158 — Projektdatei öffnen und speichern

ARC-002 übersetzt die Projektbefehle der CLI in Aufrufe am Driving Port. ARC-003 prüft Aufbau, Kennungen und Verweise
und plant aus Aufnahme, Profil und Seeds eines Eintrags einen regulären Auftrag. ARC-015 liest und ersetzt die Datei
über den Driven Port und liefert Größe und Prüfsumme verwiesener Dateien. ARC-004 führt den Auftrag ohne Kenntnis des
Projekts aus. Die Aufnahme liest es über ARC-013 und vergleicht die dabei gebildete Prüfsumme mit der im Plan
gebundenen. Den JSON-Export schreibt ARC-011 über ARC-013.

Die Übernahme eines Laufs ist ein eigener Aufruf nach dessen Abschluss. ARC-002 erhält Endstand, Versionen und Seeds
über den Driving Port des Auftrags und übergibt sie mit dem Ort der Ergebnisdatei an den Driving Port des Projekts.
ARC-003 prüft den Eintrag gegen die aktuelle Fassung und lässt ihn über ARC-015 speichern. Zwischen ARC-003 und ARC-004
entsteht dadurch keine zusätzliche Abhängigkeit.

Das Diagramm zeigt `project run` mit Übernahme über die CLI.

```mermaid
sequenceDiagram
    actor U as Nutzer
    participant C as ARC-002 · CLI Driving Adapter
    participant P as ARC-003 · Projekt und Planung
    participant S as ARC-004 · Auftragsdienst
    participant M as ARC-013 · Driven Adapter Medien
    participant D as ARC-015 · Driven Adapter Ressourcen
    U->>C: Lauf mit Projekt, Aufnahme, Profil und Übernahme anfordern
    C->>P: Driving Port · Projekt öffnen und Start planen
    P->>D: Projektdatei lesen
    D-->>P: Inhalt und Prüfsumme der Fassung
    P->>P: Aufbau, Kennungen und Pfade prüfen
    alt Projekt ungültig
        P-->>C: Ablehnung mit Feld und Grund
        C-->>U: Diagnose, verwiesene Dateien bleiben ungelesen
    else Projekt gültig
        P->>D: Benötigte Verweise und Ausgabeziel prüfen
        D-->>P: Größe, Prüfsumme oder Lesefehler, Ziel frei oder belegt
        alt Verweis nicht unverändert oder Ziel belegt
            P-->>C: Ablehnung mit Eintrag und Zustand oder Ziel
            C-->>U: Diagnose ohne Start
        else Start zulässig
            P-->>C: Plan mit gebundener Prüfsumme und Seeds
            C->>S: Driving Port · Auftrag ausführen
            loop Bis Dateiende, Fehler, Limit oder Abbruch
                S->>M: Eingabeblock lesen
                M-->>S: PCM, Prüfsumme läuft mit, oder Lesefehler
            end
            opt Dateiende erreicht
                M-->>S: Größe und Prüfsumme der ganzen Datei
                S->>S: Mit dem Plan vergleichen
            end
            S->>M: JSON-Export über ARC-011 schreiben und abschließen
            M-->>S: Vollständig geschrieben oder Schreibfehler
            alt Abweichung vom Plan, Lauf unvollständig oder Export gescheitert
                S-->>C: Endstand mit Grund, Lauf nicht übernehmbar
                C-->>U: Diagnose, Projektdatei unverändert
            else Lauf vollständig und Export geschrieben
                S-->>C: Endstand, Versionen und Seeds
                C->>P: Driving Port · Lauf mit Ort der Ergebnisdatei übernehmen
                P->>D: Projektdatei erneut lesen, Ergebnisdatei prüfen
                D-->>P: Aktuelle Fassung, Größe und Prüfsummen
                alt Aufnahme oder Profil im Projekt geändert
                    P-->>C: Konflikt
                    C-->>U: Diagnose, Ergebnisdatei bleibt erhalten
                else Eintrag passt zur aktuellen Fassung
                    P->>D: Neue Fassung mit Prüfsumme der gelesenen speichern
                    D->>D: Temporäre Datei schreiben
                    D->>D: Sperre nehmen, Prüfsumme vergleichen
                    alt Projektdatei geändert oder Schreibfehler
                        D->>D: Sperre lösen, temporäre Datei entfernen
                        D-->>P: Grund, vorhandene Fassung bleibt
                        P-->>C: Übernahme abgelehnt
                        C-->>U: Diagnose, Ergebnisdatei bleibt erhalten
                    else Fassung unverändert
                        D->>D: Durch Umbenennen ersetzen, danach Sperre lösen
                        D-->>P: Gespeichert
                        P-->>C: Neue Revision mit übernommenem Lauf
                        C-->>U: Bestätigung
                    end
                end
            end
        end
    end
```

Im Browser bleibt das Projekt Zustand der Präsentation in ARC-019. Sie öffnet, prüft und übernimmt nach denselben
Regeln aus SPEC-110. Gemeinsame Prüffälle vergleichen ihre Zustände mit denen aus ARC-003. Der HTTP-Adapter erhält nur
Aufnahme, Auftragsprofil und dessen Ressourcen. Sitzung und Ergebnisablage der lokalen Dateianalyse bleiben
unverändert.

### LH-FA-02, LH-FA-04 und LH-FA-29 — Verbrauch und Ausgabe getrennt bestätigen

Der Vertrag aus SPEC-050 bis SPEC-052 hat zwei Bestätigungspunkte. ARC-004 quittiert dem Driving Adapter
die verbrauchten Frames. ARC-011 erhält über den Driven Port die Bestätigung des Ergebnisziels.
Der Analysezustand bleibt beim Dienst, die bereits geschriebenen Bytes verwaltet der Driven Adapter.

```mermaid
sequenceDiagram
    participant D as Driving Adapter · PCM
    participant L as Auftragssteuerung
    participant A as Pegelmessung
    participant E as Ergebnisdienst
    participant Z as Driven Adapter · Speicherziel
    D->>L: Driving Port · Frames 0 bis 1023
    L->>A: Fenster mit 1024 Frames
    A-->>L: RMS und Peak
    L->>E: Ereignis für Kanal 0 bilden
    E->>Z: Driven Port · Ereignis 0:0, Revision 0
    Z-->>E: Rückstau vor Übernahme
    E-->>L: Revision gepuffert
    L-->>D: 1024 Frames verbraucht, Ziel blockiert
    D->>L: Fortsetzen ohne neue Frames
    L->>E: Offene Revision zustellen
    E->>Z: Ereignis 0:0, Revision 0
    alt Übernahme bestätigt
        Z-->>E: Vollständig übernommen
        E-->>L: Revision freigeben
        L-->>D: Bereit für Frame 1024
    else Technischer Schreibfehler
        Z-->>E: SPEC-015
        E-->>L: Ziel geschlossen
        L-->>D: Fehler und bestätigter Verbrauch
    end
```

Der Driving Adapter darf seinen ersten Block nach der Verbrauchsbestätigung freigeben. ARC-011 hält den
Messwert mit seinem Schlüssel unabhängig vom PCM-Puffer. Bei erneutem Rückstau bleibt die Revision offen.
Bei Ausgabe über eine Datei gilt derselbe Ablauf für den Driven Adapter der Quelle. ARC-004 verschiebt den
nächsten Leseaufruf bis zur Freigabe. Die Zeitaufbereitung erhält jeden Quellframe genau einmal.

| Vertragsprobe | Beobachtung am Driving Port | Beobachtung am Driven Port |
|---|---|---|
| SPEC-050 mit regulärem EOF | 1025 Frames verarbeitet und vollständig abgeschlossen | Zwei Messungen gefolgt von einem Abschluss |
| Leere WAV mit gültigem Profil | Null Frames und vollständiger Abschluss | Ein Abschluss ohne Messung |
| Zweimaliger Rückstau | Verbrauch bleibt bis zur Freigabe bei 1024 | Drei Angebote derselben Revision und eine Übernahme |
| Ausfall während der Abschlusszeile | Diagnose SPEC-015 und technischer Fehler | Kein weiterer Schreibversuch auf diesem Ziel |

Die Vertragsprüfung variiert Quelle und Ziel unabhängig. Ein Driving Adapter für die Bibliothek speist
die Frames direkt ein. Ein Driving Adapter für die CLI übergibt die lokale Referenz. Die Gegenprobe
vergleicht die Ereignisse aus dem Speicherziel mit unabhängig eingelesenen JSONL-Zeilen gemäß SPEC-025.

### LH-FA-03 — Module auswählen und Auftrag binden

```mermaid
flowchart TD
    Entry["Driving Adapter: Konfiguration"] --> UseCase["Driving Port: Auftrag planen"]
    UseCase --> Plan
    Bind["Driven Port: verfügbare Profile"]
    Bind --> Plan["Planung: interne Abhängigkeiten auflösen"]
    Plan --> Check{"Ports, Raten und Grenzen gültig?"}
    Check -->|Nein| Fail["Diagnose mit Modul und Port vor dem Start"]
    Check -->|Ja| Run["Auftragssteuerung: eigene Zustände anlegen"]
    Run --> Internal["Interne Vorleistung"]
    Internal --> Module["Gewähltes Modul"]
    Run --> Module
    Module --> Output["Nur angeforderte Ergebnisarten veröffentlichen"]
```

Der direkte Weg gilt für eigenständige Module. Der zweite Weg stellt auch intern benötigte Berechnungen
bereit, wenn der eigenständige öffentliche Detektor fehlt. Die Registrierung folgt SPEC-033.

### LH-FA-02 — Analyse eines PCM-Stroms

```mermaid
sequenceDiagram
    participant Q as Quelle
    participant L as Auftragssteuerung
    participant T as Zeitaufbereitung
    participant A as Analyse
    participant Z as Ergebnisziel
    Q->>L: Format und Auftrag
    L->>L: Plan validieren und Zustand anlegen
    loop Bis zum Ende des Stroms
        Q->>L: Frames oder Lücke
        L->>T: Abschnitt und Position
        alt Lücke
            T-->>L: Beginn und Dauer
            L->>A: Offene Verläufe trennen
            L->>Z: Lücke melden
        else Daten
            T->>A: Zugeordnete Frames
            A-->>L: Fällige Ereignisse und Revisionen
            L->>Z: Datensätze veröffentlichen
        end
    end
    Q->>L: Reguläres Ende
    L->>T: Rest ausgeben
    T->>A: Letzte gültige Frames
    A-->>L: Endgültige Revisionen
    L->>Z: Ergebnisse und Abschluss
```

### LH-FA-08 — Vorläufige Ergebnisse und Abschluss

```mermaid
stateDiagram-v2
    [*] --> Offen: Erste Revision
    Offen --> Offen: Gleiche Ereigniskennung, höhere Revision
    Offen --> Finalisiert: Letzte Revision des Ereignisses
    Offen --> Verworfen: Reset vor Abschluss
    Offen --> Teilstand: Abbruch vor Abschluss
    Finalisiert --> [*]
    Verworfen --> [*]
    Teilstand --> [*]
```

Die Zustände gelten je Ereignis. Die Auftragssteuerung beendet den gesamten Ergebnisstrom gesondert.
Ein endgültiges Ereignis kann deshalb auch in einem später abgebrochenen Auftrag vorkommen.
Beim Reset aus LH-FA-09.a trennt die Analysekennung die beiden Aufträge gemäß SPEC-003.

### LH-FA-14 — Quellen trennen und anonym bewerten

```mermaid
flowchart LR
    Mix["Mischung"] --> T["Zeitaufbereitung"]
    T --> A["Analyse: Merkmale und Masken"]
    A --> Tracks["Anonyme, zeitgleiche Spuren"]
    A --> Unknown["Unklare Zuordnung und Rest"]
    Tracks --> Out["Driven Adapter für Ergebnisse"]
    Unknown --> Out
    Tracks --> Test["Prüfsteuerung: Spuren zuordnen"]
    Mix --> Test
    Gold["Isolierte Referenzen im Prüflauf"] --> Test
    Test --> Assignment["Vollständiger Vektor mit Leerstellen"]
    Assignment --> Coverage["Abdeckung aktiver Quellen"]
    Assignment --> Score["Grenzfälle je Quelle klassifizieren"]
    Coverage --> Decision{"Genug gültige Quellen und Rangwerte?"}
    Score --> Decision
    Decision -->|Ja| Median["Median und Grenzstatus"]
    Decision -->|Nein| Fail["Abnahmeziel verfehlt"]
    Median --> Report["Prüfbericht je Quelle"]
    Fail --> Report
```

Nur die Auswertung erhält Sollspuren. Der Produktionspfad endet am Driven Adapter für Ergebnisse.
Gleiche Klassen können getrennte Quellen liefern. Das Prüfprofil ordnet sie gemäß LH-QA-09 einzeln zu.

### LH-FA-22 — Dry-Status aus einzelnen Urteilen ableiten

```mermaid
flowchart TD
    Start["Einzelurteile für dasselbe Intervall erhalten"] --> Missing{"Pflichturteil fehlt oder ist unbestimmt?"}
    Missing -->|Ja| Unsure["Dry unbestimmt"]
    Missing -->|Nein| Found{"Anwendbarer positiver Befund?"}
    Found -->|Ja| Wet["Dry ausgeschlossen"]
    Found -->|Nein| All{"Mindestens ein anwendbarer Detektor und alle anwendbaren Urteile negativ?"}
    All -->|Ja| Dry["Dry im unterstützten Vokabular"]
    All -->|Nein| Unsure
```

Die Kombination in ARC-007 erhält den Ausführungszustand jedes Detektors. Ein unbestimmter Gesamtstatus
lässt gesicherte Einzelbefunde sichtbar. ARC-011 veröffentlicht die Urteile mit demselben Zeitbezug.

### LH-FA-38 — Konvergenz und kontrollierter Abbruch

Die Auftragssteuerung (ARC-004) überwacht die Grenzen während der gesamten Berechnung.
Die Modellsuche (ARC-009) hält das beste gültige Modell mit seinem Residuum getrennt vom laufenden Versuch.
Die Entscheidungen beziehen sich auf LH-FA-36.a bis LH-FA-38.a sowie SPEC-007, SPEC-009 und SPEC-036.

```mermaid
flowchart TD
    Init["Ausgangsstand prüfen, gültigen Stand sichern"] --> Guard
    Guard{"Nutzerabbruch oder Limit?"} -->|Ja| Abort
    Guard -->|Nein| Zero{"Reiner Fehlermodus und E = 0?"}
    Zero -->|Ja| Done["Reguläres Ende mit Grund"]
    Zero -->|Nein| More{"Zulässiger Vorschlag vorhanden?"}
    More -->|Nein| Done
    More -->|Ja| Reserve["Schritt und gemeinsames Budget reservieren"]
    Reserve --> Trial["Separat rendern und bewerten"]
    Trial -->|Abbruch oder Limit während der Probe| Abort
    Trial -->|Bewertung beendet| Valid{"Endlich und zulässig?"}
    Valid -->|Nein| Drop["Probe verwerfen, Fehlschläge hochzählen"]
    Valid -->|Ja| Score["Aktives Ziel prüfen, besten gültigen Stand sichern"]
    Score --> Improved{"Mindestverbesserung erreicht?"}
    Improved -->|Ja| Reset["Erfolgslose Serie auf null setzen"]
    Reset --> Guard
    Improved -->|Nein| Count["Erfolglose Serie um eins erhöhen"]
    Drop --> Stop{"Drei Fehlschläge in Folge?"}
    Count --> Stop
    Stop -->|Nein| Guard
    Stop -->|Ja| Done
    Abort["Offene Arbeit stoppen und Teilstatus setzen"] --> Output
    Done --> Output["Grund, Zähler und besten gültigen Stand oder explizit kein Ergebnis ausgeben"]
```

Im Standardprofil sind pro Abschnitt höchstens 32 bewertete Schritte möglich. Bei der Hypothesensuche
gilt diese Grenze je Kandidat und Abschnitt innerhalb des gemeinsamen Auftragsbudgets aus LH-QA-27.
Der Nullfehlerzweig gilt ausschließlich für die reine Fehleroptimierung. Im regularisierten Modus bleiben
Komplexität, Nebenbedingungen und konkurrierende Hypothesen Teil der Entscheidung.
Für die kombinierte Suche bindet LH-FA-141.a die Annahme an den aktiven und den besten Stand.

Bei Benutzerabbruch oder Zeitlimit endet der Lauf gemäß LH-QA-18 spätestens nach zwei Sekunden.
Ein abgebrochener Versuch verändert den gesicherten Stand nicht. Der Abschluss weist auch dann den
Abbruch aus, wenn eine fachlich gültige Revision verfügbar ist.

### LH-FA-47 — Rekonstruktion aus einer Beobachtung

```mermaid
sequenceDiagram
    participant L as Auftragssteuerung
    participant S as Modellsuche
    participant R as Renderer
    participant V as Vergleich
    participant Z as Ergebnisziel
    L->>V: Unveränderliche Beobachtung und Auswertungsintervalle
    L->>S: Annahmen, Evidenz und Budget
    loop Solange Kandidaten und Budget verfügbar sind
        S->>S: Harte Grenzen prüfen und Budget reservieren
        S->>R: Quelle und geordnete Effektkette
        R->>V: Ausgerichtete Rekonstruktion
        V-->>S: Residuum und Fehler
        S->>S: Teilwerte vergleichen und beste gültige Revision sichern
    end
    S-->>L: Hypothesen, Abdeckung und Abbruchgrund
    L->>Z: Modellstand mit Vollständigkeitsstatus
```

### LH-FA-141 — Kombinierte Bewertung und Revisionsannahme

Der Driving Adapter übergibt die Profilwahl einmal je Auftrag. ARC-003 bindet Gewichte und Skalen nach
SPEC-047 und bildet den Vergleichsschlüssel gemäß LH-FA-141.a. ARC-004 besitzt das gemeinsame Budget.
ARC-009 hält den zuletzt akzeptierten Stand und das numerische Minimum getrennt je Suchverlauf.
ARC-010 erhält für dieselbe Rekonstruktion den eingefrorenen Messbereich und die ungewichteten Modelldaten.

```mermaid
sequenceDiagram
    participant L as Auftragssteuerung
    participant S as Modellsuche
    participant R as Renderer
    participant V as Vergleich
    participant Z as Ergebnisdienst
    L->>S: Freigegebenes Profil und Abschnitt
    S->>S: Kandidat gegen harte Vorgaben prüfen
    alt Harte Grenze verletzt
        S-->>L: Ablehnung mit verletzter Regel
    else Zulässige Hypothese
        S->>L: Bewertung reservieren
        alt Budget erschöpft
            L-->>S: Ende mit bestem gültigem Stand
        else Platz reserviert
            L-->>S: Versuchsnummer und Vergleichsschlüssel
            S->>R: Versuch auf separatem Zustand rendern
            R-->>S: Gerenderter Abschnitt mit Zeitbezug
            S->>V: Referenz, Abschnitt, Rohstrafen und Profil
            V->>V: Aktive Terme messen, normieren und summieren
            V-->>S: Beiträge und Score oder Ungültigkeitsgrund
            alt Messung ungültig oder Annahmegrenze verletzt
                S->>S: Versuch verwerfen, gesicherte Stände erhalten
            else Beide Schranken eingehalten
                S->>S: Aktive Revision wechseln und Minimum prüfen
            end
            S-->>L: Beiträge, Entscheidung und Bestkennung
        end
    end
    L->>Z: Versuch oder Abschluss mit Status veröffentlichen
```

Der kombinierte Auftrag nutzt die Analyseoperationen über ARC-006. Die Mel-Auswertung und der
Spektralvergleich teilen die 1024er Transformation nur bei identischem Fenster und Zeitraster.
Die Modellzählung liefert ARC-009 vor der numerischen Gewichtung. ARC-010 wendet die Skalen und Gewichte
jeweils einmal an. ARC-011 erhält die fertig getroffene Entscheidung und schreibt sie über den
Driven Port für Ergebnisse. Eine spätere Änderung des Berichtsformats lässt den Rang unverändert.

**Abbruch zwischen zwei Revisionen.** Nach einer tolerierten Verschlechterung können der aktive Stand
und das numerische Minimum verschiedene Kennungen haben. ARC-004 fordert beim Stopp die beste gültige
Revision samt zugehörigem Modell, Residuum und Teilwerten an. Das Ergebnisziel erhält die zurückgegebene
Kennung und den Abbruchgrund. Der gesonderte Abnahmeauftrag aus ARC-018 liest das eingefrorene Prüfmanifest
und berechnet die erwarteten Summen unabhängig vom Laufzustand der Modellsuche.

### LH-FA-67 — Routing und kausale Rückführung

```mermaid
flowchart LR
    Input["Signal"] --> Split["Verzweigung"]
    Split --> Dry["Direkter Pfad mit Laufzeitausgleich"]
    Split --> Add["Eingangssumme"]
    Add --> Filter["Filterzustand je Stimme"]
    Filter --> Gain["Rückführungspegel"]
    Gain --> Delay["Deklarierte Verzögerung von mindestens einem Sample"]
    Delay -->|Gespeicherter Wert| Add
    Filter --> Mix["Gewichtete Mischung"]
    Dry --> Mix
    Mix --> Output["Ausgang"]
```

Die Planung aus ARC-003 prüft den Graphen nach dem Auftrennen der verzögerten Kante. Ein verbleibender
Zyklus verhindert die Aktivierung. ARC-008 hält die Rückführung innerhalb des Patches. Der Laufzeitausgleich
der parallelen Wege liegt vor dem Mixer und außerhalb der Rückführung. Diese Trennung gilt auch für die
Filterzweige aus LH-FA-86 und die Sidechain aus LH-FA-108.

### LH-FA-66, LH-FA-68 und LH-FA-85 — Stimmenwechsel und Filtersteuerung

ARC-005 ordnet Steuerereignisse der ursprünglichen Zeitposition zu. ARC-008 verwaltet Anschläge,
Stimmen und deren lokale Matrixbeiträge. ARC-006 berechnet den Filterschritt für den übergebenen Zustand.
ARC-004 stellt die Grenzen des verarbeitbaren Intervalls bereit und nimmt die Freigabe des Frames entgegen.

```mermaid
flowchart TD
    Time["Zeitaufbereitung: absolute Position und Ereignisfolge"] --> Match{"Anschlag zugeordnet?"}
    Match -->|Ersetzter Anschlag| Retire["Platzhalter entfernen"]
    Match -->|Aktive Stimme| Voice["Gate und Pedal je Voice-ID aktualisieren"]
    Match -->|Unbekannte Freigabe| Warn["Diagnose mit Zeit und Kanal"]
    Retire --> Raster["Stimmen am aktuellen Raster auswerten"]
    Voice --> Raster
    Warn --> Raster
    Raster --> Matrix["Beiträge in Oktaven je Stimme addieren"]
    Matrix --> Target["Nominalwert und begrenzten Wert trennen"]
    Target --> Coeff["Profil und interne Rate auf Stufen abbilden"]
    Coeff --> Calc["Privaten Folgezustand je Kanal berechnen"]
    Calc --> Check{"Alle Teilpfade gültig?"}
    Check -->|Ja| Sum["Gültige Stimmen in fester Reihenfolge mischen"]
    Sum --> Global["Gemeinsamen Summenpfad berechnen und prüfen"]
    Global --> Commit{"Gesamter Frame gültig?"}
    Commit -->|Ja| Publish["Zustand und Ausgabe gemeinsam freigeben"]
    Commit -->|Nein| Stop["Letzte gültige Grenze an Auftragssteuerung melden"]
    Check -->|Nein| Stop
```

**Bindungsgrenze.** Die zeitliche Hüllkurve einer Stimme darf nur die Filterinstanz derselben Voice-ID
direkt steuern. Ein gemeinsam genutztes Summenfilter benötigt einen explizit gebundenen Aggregator für
stimmbezogene Quellen. Der Planer weist eine direkte mehrdeutige Verbindung vor der Aktivierung zurück.
Die Summenstufe besitzt einen eigenen Speicher unabhängig von der Anzahl belegter Stimmen.

**Wiederaufnahme.** Ein Snapshot erfasst Tastenlisten einschließlich stummer Platzhalter, Pedalzustand,
nächste Voice-ID, offene Freigaben, laufende Rampen, gehaltene Steuerwerte und die nächste Rasterposition.
Die Zustandsprüfung bindet jede Historie an die zugehörige Graphrevision. Eine Teilung direkt zwischen
Ersatz und verspätetem Note-off verwendet den Kontrollfall aus LH-FA-68.a. Ein zweiter Vergleich setzt
die Grenze zwischen Parameterereignis und nächstem Steuerraster gemäß LH-FA-85.a.

**Fehlerposition.** Bei einem fehlgeschlagenen Filterschritt auf Stimme 7 im internen Teilframe 2 von 4
meldet der Renderer den ursprünglichen externen Frame und den nullbasierten Teilindex 2. Die Steuerung
beendet den Referenzlauf an der letzten vollständig gültigen externen Grenze. Das Ziel erhält die bis
dahin freigegebenen Frames und den technischen Status. Das Messlabor bindet die unabhängige Rückrechnung
aus LH-FA-84.a über seinen eigenen Prüflauf. Der aktive Stimmengraph besitzt keinen Zugriff auf die Sollspur.

### LH-FA-69 — Noten und Steuerdaten einer Stimme zuordnen

```mermaid
sequenceDiagram
    participant Q as Ereignisquelle
    participant T as Zeitaufbereitung
    participant R as Renderer
    participant Z as Ergebnisziel
    Q->>T: Kanal, Zeitstempel und Ereignis
    T->>R: Zielframe und stabile Reihenfolge
    alt Note mit positiver Velocity
        R->>R: Stimme reservieren oder Überlastregel ausführen
        R-->>Z: Zuordnung oder Überlastmeldung
    else Note-off oder Note-on mit Velocity null
        R->>R: Älteste passende gedrückte Stimme finden
        alt Sustain aktiv
            R->>R: Freigabe bis zum Pedalende vormerken
        else Sustain inaktiv
            R->>R: Release starten
        end
    else All Notes Off
        R->>R: Reguläre Freigabe des Kanals mit Sustain-Regel
    else All Sound Off
        R->>R: Betroffene Stimmen innerhalb eines Blocks stummschalten
    else Steuerdaten
        R->>R: Kanalzustand oder zugeordnetes Automationsziel aktualisieren
    end
```

Die Ereigniszeit bestimmt die Zuordnung vor der Verarbeitung des Zielframes. Die Stimmkennung aus
LH-FA-68.a trennt wiederholte Noten gleicher Höhe. Bei Lieferung von LH-FA-134 bindet derselbe Pfad
den Ausdruck je Note an den zugehörigen Mitgliedskanal.

### LH-FA-72 — Patch wiedergeben

```mermaid
sequenceDiagram
    participant B as Adapterbindung
    participant P as Planung
    participant L as Auftragssteuerung
    participant R as Renderer
    participant Z as Audioziel
    B->>P: Patch, geprüfte Ressourcen und Ereignisprofil
    P->>P: Ports, Verzögerungen und Ressourcenbedarf prüfen
    alt Plan gültig
        P-->>B: Ausführbarer Graph
        B->>L: Graph und Ereignisstrom
        L->>R: Initialzustand und zeitgeordnete Ereignisse
        R-->>L: Gerenderte Blöcke mit Zeitbezug
        L->>Z: PCM und Abschluss
    else Validierung fehlgeschlagen
        P-->>B: Fehlerort und Grund
    end
```

### LH-FA-64, LH-FA-71 und LH-FA-94 — Filter entwerfen und an Stimmen binden

Die Planung übergibt den Entwurfsauftrag über gemeinsame Modelltypen. Die Auftragssteuerung lässt ihn
vor dem Start oder parallel zum aktiven Renderpfad durch ARC-006 auswerten. Ein importiertes Profil
durchläuft dieselbe Prüfung der Zielpräzision wie ein lokal berechneter Entwurf.
Die gemeinsame Modellbeschreibung enthält Koeffizienten und Zeitbezug. Die veränderliche Historie gehört
dem jeweiligen Verarbeitungspfad.

```mermaid
sequenceDiagram
    participant A as Driving Adapter für Patch oder Filterauftrag
    participant L as Auftragssteuerung
    participant P as Planung
    participant F as Signaloperatoren
    participant R as Renderer
    A->>L: Driving Port · Profil und Zielrate
    L->>P: Ressourcen, Porttypen und Raten prüfen
    P-->>L: Geprüfte Entwurfsparameter oder Ablehnung
    opt Plan zulässig
        L->>F: Filter entwerfen oder Koeffizienten importieren
        F->>F: Zielpräzision, Stabilität, Antwort und Laufzeit prüfen
        alt Prüfung erfolgreich
            F-->>L: Unveränderliches Filterprofil mit Kennung und Laufzeit
            L->>R: Profil und vorbereiteten Zustand an Zeitgrenze aktivieren
            R->>F: Je Kanal und Stimme einen Schritt berechnen
            F-->>R: Ausgänge und gültiger Folgezustand
            R-->>L: Aktivierte Revision und Frameposition
        else Entwurfsfehler
            F-->>L: Fehler mit Sektion und verletzter Grenze
            L-->>A: Ablehnung mit aktiver Revisionskennung, sofern vorhanden
        end
    end
```

| Eigentümer | Gemeinsame Daten | Veränderlicher Zustand |
|---|---|---|
| ARC-003 Planung | Zielrate, Bandgrenzen, Profilkennung und Ressourcenlimit | Bindung des geprüften Angebots je Plan |
| ARC-006 Signaloperatoren | Impulsantwort, Polpaare, Stufenbilanz und Normierung | Arbeitsbereich der aktuellen Berechnung |
| ARC-008 Renderer | Aktivierte Graphrevision und unveränderliche Filterdaten | Phasen, Stimmen, Filterhistorien und Ratenphasen je Instanz |
| ARC-004 Auftragssteuerung | Freigegebene Revision und deklarierte Laufzeiten | Wechselgrenze, Reservierung und Abbruchgrund |

**Beispiel mit zwei Stimmen.** Die Stimmen teilen sich einen geprüften Butterworth-Entwurf.
Ein Impuls auf der ersten Stimme darf bei stummer zweiter Stimme deren Anfangszustand nicht verändern.
Ein separater Summenfilter erhält erst den gemischten Block und führt seine eigene Historie. Die
Steuerung berücksichtigt bei einem Crossfade gemäß LH-FA-151.a den Bedarf beider gleichzeitig aktiven Pläne.

**Trennung der Fehlerpfade.** Ein instabiler Pol beim Import verhindert die Bindung der neuen Revision.
Der aktive Renderer setzt den alten Plan fort. Eine fehlgeschlagene Newton-Iteration im aktiven Graphen
betrifft die Berechnung eines bereits laufenden Frames. ARC-008 meldet den letzten gültigen Stand an ARC-004.
ARC-011 veröffentlicht den technischen Zustand über den Driven Port für Ergebnisse gemäß SPEC-044.
Der Driving Adapter erhält die Diagnose auch bei ausgefallenem Ergebnisziel.

### LH-FA-151 — Dynamischer Patchwechsel und Wiederaufnahme

Der obere Ablauf beschreibt den Wechsel während des Betriebs. Der untere Ablauf beschreibt die gesondert
lieferbare Wiederaufnahme nach LH-FA-152. Ein gespeichertes Patch aus LH-FA-72 beschreibt die Struktur.
Ein Snapshot umfasst zusätzlich den laufenden Zustand gemäß SPEC-024.

```mermaid
sequenceDiagram
    participant B as Adapterbindung
    participant P as Planung
    participant L as Auftragssteuerung
    participant R as Renderer
    B->>P: Geänderte Struktur und Parameter
    P->>P: Ports, Zyklen, Laufzeit und Übergangsbedarf prüfen
    alt Plan ungültig
        P-->>B: Diagnose, laufender Graph bleibt aktiv
    else Plan zulässig
        P-->>B: Geprüfter Folgeplan
        B->>L: Folgeplan und Zielgrenze
        L->>R: Migration an der Grenze prüfen
        alt Übergang zulässig
            R->>R: Zustand übernehmen oder vereinbart neu starten
            R->>R: Atomar aktivieren, ggf. ausgerichtet überblenden
            R-->>L: Aktive Revision und erster betroffener Frame
        else Zustandsübernahme abgelehnt
            R-->>L: Bisherige Revision bleibt aktiv
        end
    end
```

```mermaid
sequenceDiagram
    participant L as Auftragssteuerung
    participant R as Renderer
    participant B as Adapterbindung
    participant D as Lokale Ressourcen
    L->>R: Gemeinsame Framegrenze erreichen
    R-->>L: Zustände, Puffer, Zufallszustände und offene Ereignisse
    L->>B: Konsistenter Stand und nächste Position
    B->>D: Snapshot mit Version und Ressourcenprüfsumme
    D-->>B: Lokaler Stand für Wiederaufnahme
    B->>B: Version, Ressourcen und Prüfsumme prüfen
    alt Kompatibel
        B->>L: Geprüfter Zustand und Profil
        L->>R: Ab erstem unverarbeiteten Frame fortsetzen
    else Pflichtressource fehlt oder ist inkompatibel
        B-->>B: Import ablehnen, laufenden Zustand bewahren
    end
```

### LH-FA-144 — Markierte Abschnitte einer Aufnahme reparieren

```mermaid
sequenceDiagram
    participant L as Auftragssteuerung
    participant A as Analyse
    participant S as Modellsuche
    participant R as Renderer
    participant V as Vergleich
    participant Z as Ergebnisziel
    L->>A: Beobachtung und explizite Verlustmeldungen
    A-->>L: Defektintervalle mit Herkunft und Unsicherheit
    alt Freigegebene Maske und ausreichende Evidenz
        L->>S: Gültiger Kontext und Zielmaske
        S->>R: Komponente in der Lücke rendern
        R-->>S: Geschätzte Ergänzung
        S-->>L: Markierte Hypothese
        L->>V: Original, Modell und Maske
        V-->>L: Konsistenz außerhalb der Zielintervalle
        L->>Z: Separate Bearbeitung, Maske und Unsicherheit
    else Mehrdeutige oder fehlende Evidenz
        L->>Z: Befund und Schutzstatus
    end
```

Der Reparaturauftrag sieht die Beobachtung und die freigegebenen Intervalle. Die isolierte Sollspur eines
Referenzfalls liegt bei der Prüfsteuerung. Dort entstehen die getrennten Vergleiche für Maskentreffer und
Reparaturqualität aus LH-QA-72.

### LH-FA-142, LH-FA-143, LH-FA-144, LH-FA-145 und LH-FA-146 — Blindbefund und Reparaturprüfung

Der Driving Adapter für das Messlabor erzeugt aus einem freigegebenen Manifest zwei getrennte Aufträge.
Die fachliche Ausführung sieht nur die Daten für ihren Modus. Die Maskenbezeichnungen folgen dem Vertrag
aus Abschnitt „Restaurierung und Messung“ der Spezifikation.

```mermaid
flowchart TD
    Lab["ARC-018: Fall und Originalachse binden"] --> Blind["Blindauftrag mit gestörter Eingabe"]
    Lab --> Guided["Reparaturauftrag mit erklärtem Verlust"]
    Lab --> Vault["Getrennte Sollmaske und saubere Referenz"]
    Blind --> Detect["ARC-007: Befunde mit Evidenz"]
    Detect --> Freeze["ARC-011: Analysemaske D abschließen"]
    Freeze --> Score["ARC-018: Treffer je Klasse und Kanal"]
    Vault --> Score
    Guided --> Validate["ARC-004: Eingabe und Freigabe prüfen"]
    Validate -->|Freigegeben| Model["ARC-009: Im gültigen Kontext schätzen"]
    Validate -->|Fehler| Reject["Diagnose vor erstem Schreibzugriff"]
    Model --> Draw["ARC-008: Hypothese und tatsächliche Änderungen"]
    Draw --> Protect["ARC-010: Außerhalb der Freigabe vergleichen"]
    Protect -->|Schutz verletzt| Reject
    Protect -->|Schutz erfüllt| Evaluate["ARC-018: Gegen die vorher gebundene Basislinie prüfen"]
    Vault --> Evaluate
    Score --> Report["Getrennte Abnahmeentscheidungen"]
    Evaluate --> Report
    Reject --> Report
```

**Freigabe und Quellenbindung.** ARC-004 besitzt die geprüfte Quellrevision, die Auswahl der betroffenen
Kanäle und den Änderungsauftrag. ARC-007 gibt die Detektion als eigene Revision frei. Ein erneuter Versuch
mit anderer Maske erhält eine eigene Auftragskennung. Die Laborprobe mit bekannter Lücke nutzt die ursprüngliche
Beobachtung von ARC-013 und eine separate Freigabe am Driving Port. Die Detektionsrevision bleibt unverändert.

**Schutz der Zielwerte.** Der Sollzugriff bleibt bei ARC-018. Der Ressourcenadapter für ARC-003 löst im
Blindlauf nur die für diesen Lauf erlaubten lokalen Ressourcen auf. Die kausalen Messpfade erhalten keine
Sollmaske. Die Prüfung in ARC-010 vergleicht Eingabe und Ausgabe außerhalb des freigegebenen Bereichs.
Nach Fertigstellung wertet das Messlabor die ausgegebenen Spuren gegen die separat gebundenen Sollwerte aus.

**Spektrale Bearbeitung.** Für zeitabhängige Gains bildet ARC-008 mithilfe von ARC-006 die Zeitstütze.
ARC-011 veröffentlicht auch den Zeitbezug der Gewichte zur Gegenrechnung nach LH-FA-145.a.
Bei einer verzögerten Entscheidungsgrundlage bindet ARC-003 den benötigten Blick nach vorn.
Am Übergang zwischen Blöcken erhält die Analyse denselben Kontext wie im zusammenhängenden Messlauf.
Der Ergebnisdienst hält den Bearbeitungsnachweis und den unveränderten Ursprung über getrennte Kennungen bereit.

### LH-FA-147 — Digitale Messung und unabhängiges Prüfurteil

```mermaid
sequenceDiagram
    participant P as Prüfsteuerung
    participant L as Auftragssteuerung
    participant G as Planung
    participant A as Analyse
    participant O as Signaloperatoren
    participant E as Ergebnisdienst
    P->>L: Driving Port mit Messprofil und Eingabereferenz
    L->>G: Testpaar, Band und Produktplan prüfen
    alt Produkt außerhalb des Bands oder Kollision
        G-->>L: SPEC-011 mit betroffenen Frequenzen
        L-->>P: Auftrag vor Messbeginn abgelehnt
    else Zulässiges Raster
        G-->>L: Binmengen und RMS-Bezug je Kanal
        L->>A: Gültiger Messabschnitt mit Originalcodes
        A->>O: DC, Grenzwerte und Samplepeak auf Originalachse
        O-->>A: Kanalzähler und Spitzenpositionen
        A->>O: Einseitige Leistung und Energiebilanz
        O-->>A: Leistung je Bin und Bezugsenergie
        alt Pflichtträger fehlt
            A-->>L: Gültige Einzelwerte und unbestimmter Quotient
        else Träger messbar
            A-->>L: Quotienten mit Zähler, Nenner und Produktliste
        end
        L->>E: Kanalbefunde und Messstatus veröffentlichen
        E-->>L: Bestätigung des Driven Adapters
        L-->>P: Abschluss und Messbericht
        P->>P: Unabhängige Sollwerte und Prozentpunktvergleich
    end
```

ARC-018 erzeugt die analytischen Sollquotienten aus dem Fallmanifest. Die Berechnung verwendet die
bekannten Linienamplituden ohne den gemessenen Frequenzgang der Analyse. Der Vergleich prüft zusätzlich
die Binliste. Diese Gegenprobe erkennt eine falsche Produktzuordnung selbst bei zufällig richtiger Summe.
Der Driving Adapter kann eine gültige Einzelmessung auch außerhalb des Messlabors starten. Dort liefert
der Dienst Messwerte und Status. Die fachliche Abnahme erfordert das unabhängig gebundene Sollprofil.

### LH-FA-155 — Referenzmessung mit lokalem Ziel

```mermaid
sequenceDiagram
    participant M as Messlabor
    participant E as Auftragseingang
    participant L as Auftragssteuerung
    participant V as Vergleich
    participant Z as Ergebnisziel
    M->>M: Prüffall und unabhängige Sollwerte binden
    M->>E: Konfiguration, Anregung und Zeitbasis
    E->>L: Auftrag über Driving Port
    L-->>M: Messergebnisse und Abschlussstatus
    alt Vollständiger Lauf mit ausreichender Evidenz
        M->>V: Soll und Ist auf gemeinsamer Zeitachse
        V-->>M: Abweichung je Messgröße
        M->>Z: Versionierter Prüfbericht mit Einzelurteilen
    else Abbruch oder unzureichende Anregung
        M->>Z: Teilstatus und Grund je fehlender Messung
    end
```

### LH-FA-92 — Verzögerung aus der Korrelationsfolge bestimmen

```mermaid
flowchart LR
    Pair["Kanalfenster"] --> Corr["Korrelation je Lag"]
    Corr --> Series["Messreihe mit Normstatus und Paarzahl"]
    Series --> Selection["Suchbereich und Mindestüberdeckung prüfen"]
    Profile["Messprofil"] --> Selection
    Selection --> Valid{"Kandidaten vorhanden?"}
    Valid -->|Ja| Peak["Maximum mit Gleichstandsregel"]
    Valid -->|Nein| Missing["Verzögerung unbestimmt"]
```

Der Messoperator liefert die vollständige Reihe. Die Laufzeitschätzung besitzt die Auswahlregel aus
LH-FA-92.a. Systemidentifikation und Kanalabgleich übernehmen den ausgewählten Lag samt Zeitbasis und
Gültigkeit. Ein fehlender Lag verhindert die automatische Verschiebung. Der Bericht erhält die Messreihe
auch bei fehlender Schätzung.

### LH-FA-62, LH-FA-95 und LH-FA-148 — Kornstarts und Ratenübergänge

```mermaid
sequenceDiagram
    participant P as Auftragsplanung
    participant T as Zeitaufbereitung
    participant S as Stimme
    participant K as Ratenkonverter
    P->>T: Ursprung, Raten und Intervall
    T-->>S: Absolute Grenzen und fällige Starts
    S->>S: Kornindex und Fensterposition fortführen
    S->>K: Gültige Quellframes
    T-->>K: Zielgrenzen desselben Intervalls
    K->>K: Historie und Restphase fortschreiben
    K-->>P: Zielbereich und tatsächlich erzeugte Frames
```

Die Zeitaufbereitung besitzt die gemeinsame Rundungsregel aus LH-FA-95.a. Die Stimme hält Dichtephase,
Kornindex und aktive Fenster. Der Konverter hält Filterhistorie und Leseposition. Bei Wiederaufnahme
gehören diese Zustände zur selben Grenze aus LH-FA-152. Ein Ereignis am rechten Rand fällt in das folgende
Intervall. Ein leerer Zielbereich verbraucht keine ausstehenden Steuerereignisse.

### LH-FA-152 — Zustand an einer gemeinsamen Framegrenze übernehmen

```mermaid
sequenceDiagram
    participant L as Auftragssteuerung
    participant R as Renderer
    participant S as Zustandsspeicher
    participant V as Ressourcenprüfung
    L->>R: Grenze b vereinbaren
    R->>S: Konsistenter Zustand vor Frame b samt offenen Ereignissen
    S->>V: Version, Profil und Ressourcenfingerabdrücke
    alt Pflichtprüfung erfolgreich
        V-->>L: Geprüfter Zustand und Status optionaler Adapter
        L->>R: Zustand atomar übernehmen
        R-->>L: Erste offene Position je Raster
    else Pflichtprüfung fehlgeschlagen
        V-->>L: Importfehler mit betroffener Ressource
        L-->>R: Aktiven Plan weiterführen
    end
```

Der Zustandsspeicher liest eine abgeschlossene Kopie. Die Auftragssteuerung aktiviert den geprüften
Zustand als Einheit. Die Zeitaufbereitung hält fällige Ereignisse bei leerem Zielintervall zurück.
Der Renderer quittiert ihre Übernahme am ersten verfügbaren Zielframe gemäß LH-FA-152.a.

### LH-FA-153 — Verarbeitung auf mehreren Zeitrastern

```mermaid
sequenceDiagram
    participant L as Auftragssteuerung
    participant T as Zeitaufbereitung
    participant R as Renderer
    participant D as Diagnose
    participant Z as Ergebnisziel
    L->>T: Gültiger Bereich und fällige Ereignisse
    T-->>L: Aufteilung nach Zeitgrenzen
    loop Je Teilintervall
        L->>R: Frames und Ereignisse am linken Rand
        R->>R: Rate umsetzen und Zustand fortschreiben
        R-->>L: Gültige Ausgabeframes und Restphase
        L-->>D: Zähler und Laufzeiten
        L->>Z: Ausgerichteter Audioblock
    end
    opt Reguläres Ende
        L->>R: Verbleibende gültige Ausgaben anfordern
        R-->>L: Teilblock und ausgewiesener Nachlauf
        L->>Z: Rest und Abschluss
    end
```

Der zeitliche Vertrag aus SPEC-032 und SPEC-038 gilt für alle beteiligten Zweige. Das Zustandsmodell
aus SPEC-037 ordnet auch bei überlappender Bearbeitung jedes Ereignis der richtigen Graphrevision zu.

## 5. Fehlermodelle und Resilienz

| Fehlerquelle | Behandlung | Sichtbares Ergebnis |
|---|---|---|
| Konfiguration oder Patch | Planung vor Aktivierung | Betroffener Schlüssel oder Port gemäß SPEC-011 |
| Beschädigte Daten | Driven Adapter für Medien und Zeitaufbereitung | Kontrollierte Ablehnung gemäß SPEC-012 |
| Aufnahmeverlust | Auftragssteuerung und Analyse | Getrennte Ereignisse und Lückenmeldung gemäß SPEC-013 |
| Erschöpftes Suchbudget | Modellsuche und Auftragssteuerung | Teilstand oder kein Ergebnis gemäß SPEC-014 |
| Schreibfehler | Driven Adapter für Ergebnisse | Unvollständige Ausgabe und Diagnose gemäß SPEC-015 |
| Ressourcenabweichung | Modellimport | Ablehnung gemäß SPEC-016 vor Zustandsübernahme |

### Auftragszustand und Ressourcen

Die Steuerung trennt das Leeren der Puffer bei regulärem Ende von einem vorzeitigen Abbruch.
Der Renderer übernimmt im Graphwechsel ausschließlich die freigegebene Revision. Solange die Planung einen
Nachfolger prüft, bleibt der aktive Zustand der Bezug für laufende Stimmen und Timings. Der Zustandsübergang
folgt SPEC-037. Die optionale Wiederaufnahme liest den lokalen Zustand über ARC-015.

Bei einem Verlust an der Geräte- oder Transportgrenze veranlasst die Steuerung die Unterbrechung der
Zeitverläufe und die Meldung über ARC-011. Die Ausführung verwendet die Blockübergaben aus SPEC-033.
Lokale Eingänge mit Rückstau behalten den noch ausstehenden Abschnitt. Die Ressourcengrenzen stammen aus
SPEC-026. Gerätebeobachtung und fachliche Ausgaben treffen erst im Prüfbericht zusammen.

Bei regulärem Ende und kontrolliertem Abbruch gibt die Auftragssteuerung Puffer, Geräte und temporäre
Dateien frei. Der Ausführungszustand bleibt vom fachlichen Urteil des Detektors getrennt.

## 6. Vertrauensgrenzen und Datenflüsse

| Grenze | Außen | Innen | Was kreuzt |
|---|---|---|---|
| ARC-002 | Aufrufende Anwendung oder Nutzer | Auftragseingang | Auftrag, PCM, Abbruch und Ergebnisse |
| ARC-013 | Dateisystem und Pipes | Driven Adapter für Medien | Containerdaten, RAW-Metadaten, PCM und Exportdaten |
| ARC-014 | Lokale Geräte | Zeitaufbereitung über Adapterbindung | Samples, Steuerereignisse und Gerätezeit |
| ARC-015 | Fremde Dokumente und Ressourcen | Import und Planung | Profile, Graphen, Seeds und Ressourcen |
| ARC-016 | Optionaler Kommunikationspartner | Driving Adapter für Aufträge und Driven Adapter für Daten | Authentisierung, Metadaten, Audio und Ergebnisstrom |
| ARC-017 | Externes Modellpaket | Driven Adapter für Modelle | Modellressourcen, Eingabefenster und geschätzte Ausgaben |
| ARC-019 | Lokaler Browser | HTTP Driving Adapter an der Loopback-Grenze | Sitzung, Upload, Plan, Status und Ergebnis |

ARC-019 akzeptiert ausschließlich die lokale Browserherkunft und eine gültige Sitzung für Auftragsdaten.
Ein kontrollierter Stopp über die CLI entzieht den Zugriff und gibt den Auftragsbereich frei.
Die Netzwerkgrenze folgt SPEC-023. Für ARC-019 gilt zusätzlich SPEC-067.
Lokale Aufträge benötigen ausschließlich die ausgewählten lokalen Eingänge.
Diagnosen verlassen den Auftrag über den getrennten Diagnosekanal gemäß SPEC-017.
