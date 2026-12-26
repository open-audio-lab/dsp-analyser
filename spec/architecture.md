# Architektur — Modularer DSP-Analyser

**Status:** Aktiv. **Letzte Änderung:** 2026-12-26.

Die Sicht leitet sich aus der [Spezifikation](specification.md) und dem [Lastenheft](lastenheft.md) ab.
Sie zeigt, wie ein Auftrag lokale Analyse, Klangerzeugung und Modellvergleich verbindet.

## 1. Komponenten-Übersicht

Die Pfeile zeigen Datenflüsse. Eine reine Analyse führt vom Eingang über die Zeitaufbereitung zu den
Detektoren. Die Modellsuche nutzt denselben Renderer wie die eigenständige Synthese.

```mermaid
flowchart LR
    Client["Aufrufer"] --> Entry["Auftragseingang"]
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
| ARC-011 | Ergebnisse | Ordnet Revisionen zu und serialisiert Befunde, Modelle, Spuren und Abschlüsse |
| ARC-012 | Adapterbindung | Verbindet verfügbare Quellen und Ziele mit dem gewählten Betriebsprofil |
| ARC-018 | Prüfsteuerung | Bindet die Referenzfälle des Messlabors an Aufträge und unabhängige Sollwerte |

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

ARC-018 bezeichnet die Prüfsteuerung des Messlabors aus LH-FA-155.a. Sie erzeugt eine definierte
Anregung, legt das Auswerteprofil fest und betreibt den Prüfling über den regulären Auftragseingang.
Eingefrorene Sollgrößen liegen außerhalb des zu bewertenden Analysepfads. Der Vergleich aus ARC-010
stellt die gemeinsamen Rechenoperationen bereit. Die unabhängige Sollberechnung bleibt beim Messlabor.

## 2. Schichten und Abhängigkeitsregeln

Die Tabelle zeigt zulässige direkte Abhängigkeiten innerhalb des Systems. Die Auftragssteuerung reicht
Eingaben und Ergebnisse über gebundene Schnittstellen weiter. Die fachlichen Module kennen dadurch
weder Geräte noch Ausgabepfade.

| Komponente | Schicht | Direkte Abhängigkeiten |
|---|---|---|
| ARC-001 | Fachtypen | keine |
| ARC-006 | Grundoperationen | ARC-001 |
| ARC-005, ARC-007, ARC-008, ARC-010 | Signalverarbeitung | ARC-001, ARC-006 |
| ARC-009 | Modellvergleich | ARC-001, ARC-007, ARC-008, ARC-010 |
| ARC-003 | Planung | ARC-001 einschließlich Modulprofilen |
| ARC-004 | Ausführung | ARC-001, ARC-003, ARC-005, ARC-007, ARC-008, ARC-009, ARC-010 |
| ARC-011 | Darstellung | ARC-001 |
| ARC-012 | Integration | ARC-001, ARC-003, ARC-004, ARC-011 und gewählte Adapter |
| ARC-002 | Zugang | ARC-001, ARC-012 |
| ARC-018 | Prüfsteuerung | ARC-001, ARC-002, ARC-010, ARC-011 |

Die Planung liest die Modulprofile aus dem gebundenen Angebot. Ein interner Detektor kann als Vorleistung
dienen, ohne eigene Ergebnisse zu veröffentlichen. Die Ausführung besitzt den veränderlichen Zustand je
Auftrag. Zwei Aufträge können dieselbe unveränderliche Profildarstellung verwenden.

## 3. Externe Abhängigkeiten

| ID | Schnittstelle | Daten und Rolle | Austauschbarkeit |
|---|---|---|---|
| ARC-013 | Lokale Medien | Dateien und Standardströme für Audio und Berichte | Decoder und Encoder je Formatprofil |
| ARC-014 | Geräte | Live-Audio und zeitgestempelte Steuerereignisse | Aufnahme- und Ereignisadapter |
| ARC-015 | Lokale Ressourcen | Patches, Modelle, Sampledaten, Profile und Prüfsummen | Lokale Leser je Dokumentart |
| ARC-016 | Netzwerk | Optionale Übertragung von Dateien, PCM und Ergebnissen | Explizit aktivierter Transport |
| ARC-017 | Modelladapter | Auswertung lokal verfügbarer Modelle | Je nach ausgewiesenem Modulprofil |

Die Adapterbindung wählt für jeden Auftrag die passenden Schnittstellen. Bei direkter PCM-Übergabe
läuft die Verarbeitung vollständig innerhalb des aufrufenden Prozesses. Die lokale Ablage verwendet
Dateien für persistente Artefakte und temporäre Daten gemäß SPEC-024.

## 4. Sequenz-Diagramme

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
    E->>L: Geprüfter Auftrag über Adapterbindung
    L-->>M: Messergebnisse und Abschlussstatus
    alt Vollständiger Lauf mit ausreichender Evidenz
        M->>V: Soll und Ist auf gemeinsamer Zeitachse
        V-->>M: Abweichung je Messgröße
        M->>Z: Versionierter Prüfbericht mit Einzelurteilen
    else Abbruch oder unzureichende Anregung
        M->>Z: Teilstatus und Grund je fehlender Messung
    end
```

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
| Beschädigte Daten | Eingangsadapter und Zeitaufbereitung | Kontrollierte Ablehnung gemäß SPEC-012 |
| Aufnahmeverlust | Auftragssteuerung und Analyse | Getrennte Ereignisse und Lückenmeldung gemäß SPEC-013 |
| Erschöpftes Suchbudget | Modellsuche und Auftragssteuerung | Teilstand oder kein Ergebnis gemäß SPEC-014 |
| Schreibfehler | Ergebnisadapter | Unvollständige Ausgabe und Diagnose gemäß SPEC-015 |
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
| ARC-013 | Dateisystem und Pipes | Medienadapter | Containerdaten, RAW-Metadaten, PCM und Exportdaten |
| ARC-014 | Lokale Geräte | Zeitaufbereitung über Adapterbindung | Samples, Steuerereignisse und Gerätezeit |
| ARC-015 | Fremde Dokumente und Ressourcen | Import und Planung | Profile, Graphen, Seeds und Ressourcen |
| ARC-016 | Optionaler Kommunikationspartner | Transportadapter | Authentisierung, Metadaten, Audio und Ergebnisstrom |
| ARC-017 | Externes Modellpaket | Modelladapter | Modellressourcen, Eingabefenster und geschätzte Ausgaben |

Die Netzwerkgrenze folgt SPEC-023. Lokale Aufträge benötigen ausschließlich die ausgewählten lokalen Eingänge.
Diagnosen verlassen den Auftrag über den getrennten Diagnosekanal gemäß SPEC-017.
