# Spezifikation — Modularer DSP-Analyser

Dieses Zielbild präzisiert das [Lastenheft](lastenheft.md). Dessen Prioritäten, Referenzprofile und
Abnahmekriterien haben Vorrang. Die beschriebenen Abläufe gelten jeweils für den vereinbarten Lieferumfang
und die vom Modul ausgewiesene Betriebsart.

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

Für N gültige Samples je Kanal gelten RMS = √(Σx²/N) und Peak = max(abs(x)). Die Pegelumrechnung verwendet
20·log₁₀(Pegel/1) in dBFS. Bei Stille bleibt der lineare Wert null und der Logarithmus fehlt mit Grund
Stille. Das einseitige Amplitudenspektrum teilt durch die Fenstersumme und verdoppelt innere Bins. Eine
Parabel um das stärkste isolierte Maximum verfeinert die Frequenzschätzung.

Die Spektralachse trägt k·fs/N in Hz, die Amplitude die Einheit FS. Die Pegelstatistik zählt nur echte
Samples ohne Fenstergewichtung. Für einen Block [−1,0,1,0] entstehen Peak 1 und RMS √0,5. Bei leerem
Intervall entfällt die Messung.

Beim periodischen Hann-Profil liegt Bin 100 mit 2048 Frames und 48 kHz bei 2343,75 Hz. Ein Randmaximum wird
ohne ungültigen Nachbarzugriff bewertet. Die Sinusprüfung vergleicht den Pegel mit den tatsächlichen Samples
statt mit einem angenommenen idealen Spitzenwert.

#### LH-FA-05.a — Mehrstimmige Töne erkennen

Aus lokalen Spektralmaxima entstehen Grundtonkandidaten durch Division durch mögliche Harmonischenordnungen.
Der Detektor bewertet gemeinsam erklärbare Teiltöne und konkurrierende Grundtöne pro Fenster. Dabei zählt
ein geteilter Partialton mit höchstens seiner beobachteten Energie. Zeitliche Zuordnung verbindet Kandidaten
über benachbarte Fenster anhand von Frequenzabstand und Pegelverlauf. Mehrdeutige Zuordnungen bleiben
sichtbar. Für Frequenz f und Referenz a ergibt sich die kontinuierliche Notennummer 69 + 12·log₂(f/a). Die
Abweichung in Cent ergibt sich als 100·(Notennummer − gerundete Notennummer).

Das Referenzprofil prüft bis zu vier Grundtöne von 82,4 bis 2093 Hz. Stille liefert keine bestätigte Note.
Für die Abnahme werden Treffer, Fehlalarme und Auslassungen je 100-ms-Fenster nach LH-QA-02 gezählt.
Kandidaten ohne gesicherte Zuordnung tragen eigene Evidenzwerte.

Bei A4=440 Hz ergibt die Referenz 440 Hz die Note 69 mit null Cent Abweichung. Bei mehr als vier Kandidaten
weist das Vier-Ton-Profil die Auswahlgrenze und offene Alternativen aus.

Das Auswerteraster aus LH-QA-02 umfasst stabile Sollintervalle sowie stumme und tonlose Negativfenster. Bei
Überlappungen ist die Zuordnung eineindeutig. Aus zwei korrekt zugeordneten Tönen, einem verpassten Ton und
einem Fehlalarm ergibt sich F1 = 4/6.

#### LH-FA-06.a — Chorus-Effekt erkennen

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
10·log₁₀(3) dB für die Mischung und −10·log₁₀(3) dB für die falsche Spur.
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
Verzögerungsspuren zählen einmal je Kopie, oberhalb von vier als Sammelklasse. Für M=(L+R)/2 und S=(L−R)/2
gilt Breite = RMS(S)/RMS(M). Bei verschwindendem Mid bleibt sie unbestimmt, bei Mono entfällt sie. Die
gemeinsame Trefferquote folgt LH-QA-09.

Für die Anpassung gilt w im Zielbereich 0,1 bis 0,5. Bei w=0,25 erhält die trockene Spur den Faktor 0,75.
Bei Stereo mit L=R und positiver Energie ist die Breite exakt null. Unzureichende Trennbarkeit lässt die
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

Der Decoder skaliert vorzeichenbehaftete Integerwerte mit B Bit durch Division durch 2^(B−1).
Vor der Rundung auf Float32 bewahrt der Decoder für unveränderten Integerexport die signierten
Originalwerte mit Bittiefe, Kanal und absolutem Frameindex. Die Analyse erhält eine separate Float32-Sicht.
Der Exportauftrag besitzt die Originaldaten bis zum Abschluss oder Abbruch, auch nach Rückgabe des
Analyseblocks. Bei Streaming reicht die Aufbewahrung bis zur bestätigten Übernahme durch den Export.
Endliche Float32-Werte bleiben beim Einlesen einschließlich Spitzen außerhalb von [−1, +1] erhalten.
Der Eingang weist nicht endliche Werte vor der Übergabe an ein Modul zurück. Kanalgetrennte Puffer teilen
sich eine Frameposition. Ein Downmix ist eine explizite Operation mit ausgewiesener Kanalmatrix.

Ein Frame i relativ zum Abschnittsbeginn hat den Zeitpunkt t₀ + i/f bei Eingaberate f. Für eine interne Rate
g entspricht der lokale Index j nach Abzug der ausgewiesenen Verzögerung d in internen Frames der Position
(j−d)·f/g im Eingabeabschnitt. Die Abbildung verwendet ganzzahlige Zähler und Nenner über Blockgrenzen hinweg.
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
RAW übernehmen Float32 im unveränderten Pfad bitgenau. Für B-Bit-PCM wird mit 2^(B−1) skaliert und auf die
nächste darstellbare Stufe gerundet, bei gleichem Abstand zur geraden Zahl.

**Wahl des Exportpfads.** Ohne Dither bei gleicher Bittiefe, Rate und unveränderten Kanalwerten
schreibt der Export die Originalcodes aus LH-FA-27.a in der Bytefolge des Zielformats.
Eine reine Blockteilung ändert die Zuordnung nicht. Bearbeitung, Resampling oder Mischung entwerten
die Originalzuordnung der betroffenen Samples auch dann, wenn der Float32-Wert gleich erscheint.
Fehlen erforderliche Originalcodes, schlägt der angeforderte verlustfreie Export vor Freigabe fehl.
Für konvertierte Werte prüft der Export den gerundeten Code gegen [−2^(B−1), 2^(B−1)−1].
Eine Überschreitung wird gemeldet. FLAC erhält die gewählte
Integerbreite. Beim unveränderten PCM32-Export müssen 1 073 741 824 und 1 073 741 888 trotz identischer
Float32-Sicht getrennt erhalten bleiben. Dasselbe gilt für −2³¹ und 2³¹−1 als Randwerte.
RAW trägt ein separates Formatprofil mit Rate, Kanälen, Sampletyp und Zeitursprung.

Im Integerprofil ist der kleinste Wert −1, der größte 1−2^(1−B). Das obere Ende wird vor der Rundung auf
Darstellbarkeit geprüft. Der Vergleich ohne Dither erlaubt bei nicht übersteuerten Werten höchstens eine
Quantisierungsstufe. Bei einem stummen Export mit null Frames bleiben Header und Metadaten lesbar.

### Synthese und Residualanalyse

#### LH-FA-32.a — Modulare Audiosynthese

Ein Renderprofil setzt die Phase jeder Sinuskomponente am Start und integriert danach die Momentanfrequenz
je Frame. Pegelkurven multiplizieren die Stimmen vor der Summe. Transienten starten an absoluten
Framepositionen. Rauschquellen haben eigene Zufallszustände je Stimme. Null Länge erzeugt null Frames,
Nullpegel bei positiver Länge exakt die bestellte Zahl stiller Frames. Ungültige Einheiten stoppen die
Planung.

Die Phase mit Startwert φ₀ und konstanter Frequenz f beträgt am Frame n genau φ₀+2πfn/fs modulo 2π. Das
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

Die Phase am Frame n ergibt sich aus der Startphase plus 2π mal der bis n integrierten Frequenz in Zyklen.
Der Folgeblock übernimmt den Endzustand einschließlich kanalweiser Laufzeit und Interpolationsphase. Vor
einer Subtraktion prüft der Renderer die gemeinsame Zeitbasis. Bei unbekanntem Versatz stoppt die
Subtraktion. Der Phasenvergleich erfolgt zirkulär ohne nachträgliche Ausrichtung gemäß LH-QA-14.

#### LH-FA-35.a — Signal- und Residualbildung

Nach Prüfung von Rate, Framezahl, Zeitursprung und Kanalbelegung wird das gesamte akzeptierte Modell h
gegen das unveränderte Original x gerendert. Pro Kanal und Frame gilt r = x − h. Jede Revision berechnet
r erneut aus x. Der Summenvergleich h + r gegen x erfolgt vor der Ausgabequantisierung gemäß LH-QA-16.
Bei selektiver Bearbeitung bleiben Original, geschätzter Anteil und bearbeitete Spur getrennt adressierbar.

Für x=0,75 und h=−0,5 bleibt das positive Residuum 1,25 vor der Quantisierung erhalten. Eine Begrenzung auf
eins würde die Summenprüfung verletzen. Stille mit h=0 ergibt ein stilles Residuum bei unveränderter Länge.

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
beträgt die entfernte Spur (1−a)·z und die Ausgabe x−(1−a)·z. Bei a=1 bleibt die Referenz erhalten. Eine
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
Eingangs x. Bei x=s entfällt der Quotient und der Fall zählt separat außerhalb der Mindestzahl. Die absolute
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

Eine Hypothese verbindet Quelle s, geordnete Effektkette F und Annahmenprofil. Der Renderer erzeugt h = F(s).
Die Bewertung verwirft Verletzungen harter Grenzen vor der Rangbildung. Für nichtstummes x gilt
E = Σ(x−h)² / Σx² über denselben Ausschnitt und alle Kanäle. Bei Stille greift die RMS-Regel aus LH-QA-15.
Der Vergleich verwendet J = E + λR·R + λC·C + λP·P mit den profilgebundenen Strafen für Quellenplausibilität,
Komplexität und weiche Vorgaben. Die reine Fehleroptimierung bewertet E separat.

Die Suche erzeugt zulässige Strukturen, rendert und bewertet Kandidaten, verfeinert freie Parameter und
speichert die beste gültige Revision. Alle Kandidaten teilen ein Auftragsbudget einschließlich Sensitivitätsproben.
Vergleichbare Ergebnisse tragen denselben Ausschnitt, dieselbe Normierung und dieselben Gewichte.
**Rangbildung.** Innerhalb einer vergleichbaren Menge sortiert die Suche gültige endliche Kosten J
aufsteigend. Die kleinste verbleibende Zahl A eröffnet eine Gruppe. Jeder weitere Wert J gehört genau dann
dazu, wenn |J−A| ≤ max(10⁻⁶, 0,01·max(|J|,|A|)). Beim ersten Überschreiten beginnt die nächste Gruppe.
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
Parameterstrafen. Ein leeres Strafenprofil ergibt null. Bei E=0,01, R=P=0 und zwei aktiven Stufen, einer
aktiven Quelle und einem freien Parameter ergeben sich C=2,2 und J=0,0122. Die erneute Berechnung verwendet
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
Bericht enthält die drei Zähler vor der Gewichtung. Bei λC=0 entfällt der Beitrag.

Im gemeinsamen Vergleich bei sonst identischen Werten erhöht ein zusätzlicher freier Parameter C um 0,1. Ein
zusätzliches aktives Effektmodul mit ausschließlich fixierten Parametern erhöht C um eins. Der Vergleich
nutzt auch bei unterschiedlicher Kandidatenzahl dieselbe Normierung je Profil.

Die Kandidatenprüfung unterscheidet den Rohwert C und den Beitrag λC·C. Bei zwei Stufen, einer aktiven
Quellkomponente und einem freien Parameter beträgt C=2,2. Der Score enthält davon standardmäßig 0,0022.
Ein nachträglich fixierter Parameter ist im Vergleichsprotokoll sichtbar.

#### LH-FA-53.a — Unsicherheits- und Sensitivitätsanalyse

Der Sensitivitätslauf verschiebt jeden freien Parameter um ±1 % seiner endlichen Bereichsbreite und begrenzt
auf zulässige Werte. An der Grenze bleibt die gültige Richtung. Freie unbeschränkte Parameter nutzen den
dokumentierten Profilschritt. Jede Probe hält die übrigen Parameter fest und berichtet ΔJ. Fixierte Werte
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

#### LH-FA-59.a — AM, FM, PM und Ringmodulation

Bei normiertem Modulator m skaliert AM den Träger mit 1+Tiefe·m, Ringmodulation mit m. FM integriert die um
Hub·m veränderte Frequenz, PM addiert Index·m zur Phase in Radiant. Kaskaden verwenden den berechneten
Operatorausgang als Folgemodulator. Bei Modulationsfrequenz null entfällt die Division für den FM-Index. Die
Referenz vergleicht Seitenbänder und Zeitverlauf gemäß LH-QA-32.

#### LH-FA-60.a — Additive und subtraktive Synthese

Eine Stimme summiert mindestens 32 unabhängig einstellbare Teiltöne in stabiler Reihenfolge. Das
Referenzprofil blendet oberhalb des nutzbaren Bands liegende Komponenten aus und kennzeichnet die
Begrenzung. Eine leere Summe ist null. Der subtraktive Weg hält Filter- und Verstärkerzustand getrennt. Bei
Überschreitung der Kapazität erfolgt eine Meldung vor jeder Begrenzung.

#### LH-FA-61.a — Wavetable-Synthese

Die Tabellenbank prüft 1–64 gleich lange Monotabellen mit je 256–4096 endlichen Werten. Die normierte Phase
adressiert benachbarte Samples zyklisch, die Tabellenposition interpoliert linear zwischen zwei Tabellen. An
der letzten Position gilt ausschließlich die letzte Tabelle. Bei einer einzigen Tabelle entfällt die zweite
Interpolation. Ungleiche Längen verhindern die Aktivierung.

#### LH-FA-62.a — Sample-basierte und granulare Synthese

Ein gebrochener Lesezeiger berücksichtigt Tonverhältnis und Quellrate. Loopintervalle sind halboffen und
werden vor dem ersten Zugriff geprüft. Außerhalb eines einmalig gespielten Samples endet die Quelle. Bei
Granularbetrieb bestimmt der Seed die Variation je Korn. Start, Fenster, Dauer und Pitch werden je Korn
fixiert.

Das Referenzprofil akzeptiert 5 bis 200 ms und 1 bis 50 Körner/s je Stimme einschließlich der Grenzen.
Für konstante Dichte r, Startframe t und Rate fs beginnt Korn j ab j = 0 bei t + R(j·fs/r).
Das exklusive Ende ist t + R(j·fs/r + Dauer_ms·fs/1000). R ist die Rundung aus LH-FA-95.a.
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

Das RC-Profil bildet den analogen Prototyp mit τ=1/(2πfc) bilinear mit Vorverzerrung am Soll-Cutoff ab. Für
K=tan(πfc/fs) ist der digitale Pol (1−K)/(1+K). Der Tiefpass hat die Zählerkoeffizienten (K,K)/(1+K), der
Hochpass (1,−1)/(1+K). Der Startzustand wird je Kanal gesetzt. Die Prüfung umfasst Sprung und Frequenzgang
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

#### LH-FA-85.a — Filter-Keytracking und Filterhüllkurven

Die Steuerung bildet log₂(f_ref)+k·(n−69)/12 und addiert Velocity-, Hüllkurven- und Matrixbeiträge in
Oktaven. Rückumrechnung und Bereichsprüfung erfolgen nach der Summe. Bei k=1 und zwölf Halbtönen Abstand
verdoppelt sich die nominale Frequenz ohne Begrenzung. Der Bericht trennt nominale und begrenzte Steuerwerte
von der gemessenen Antwort.

#### LH-FA-86.a — Serielle und parallele Filtertopologien

Der lineare Referenzrechner multipliziert komplexe Antworten in Serie und addiert sie parallel mit
vorzeichenbehafteten Gewichten und den Phasen ihrer Laufzeiten. Ein Bypass führt den ausgerichteten Eingang.
Bei Auslöschung greift die absolute Toleranz aus LH-QA-50. Für nichtlineare Stufen vergleicht der Prüfer
gerenderte Signale bei gleichem Anfangszustand.

### Inverse Filteranalyse

#### LH-FA-87.a — Inverse Filterparameteranalyse mit Referenzsignal

Der Paarmodus prüft Zeitbezug und Anregung vor der Schätzung. In beobachtbaren Bändern liefert das
gemittelte Kreuzspektrum Y·konj(X) geteilt durch die mittlere Eingangsleistung die lineare Antwort. Laufzeit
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
mit den komplexen Koeffizienten. Für N Samples nutzt die DFT den Kern exp(−2πikn/N) ohne Skalierung, die
Inverse das positive Vorzeichen mit Faktor 1/N. Für reelle Eingabe sind DC und ein vorhandener Nyquistwert
reell. Die lokale Phase bezieht sich auf den Fensterbeginn.

Das invertierbare STFT-Referenzprofil verwendet periodisches Hann w[n]=(1−cos(2πn/N))/2 bei N=2048 und Hop
512. Das erste Fenster ist um Frame null zentriert. Die Analyse ergänzt außerhalb der Aufnahme Nullen und
verarbeitet Rasterzentren bis zur aufgerundeten Hop-Grenze am Ende. Leere Eingabe bleibt leer. Die Inverse
multipliziert mit demselben Fenster, addiert die Überlappungen und dividiert je Frame durch die Summe der
Fensterquadrate. Ungedeckte gültige Frames verhindern den inversen Lauf. Nach Entfernen des Paddings bleibt
exakt die Originalframezahl. Der Vergleich nach LH-QA-55 erfolgt ohne nachträgliche Zeitkorrektur.

Für reelle Eingabe übernimmt die komplexe Rücktransformation die konjugiert ergänzten Koeffizienten. Eine
reelle Ausgabe setzt ein hermitesches Spektrum voraus. Ein ungültiges Raster mit Hop null oder ein nicht
invertierbares Fensterprofil liefert vor der inversen Verarbeitung eine Konfigurationsdiagnose.

#### LH-FA-91.a — Musikalische und mehrskalige Transformationen · Soll

Das CQT-Profil setzt die Bandmitten auf f_min·2^(k/B) mit B Bändern je Oktave. Die Inverse verwendet die zum
Analyseprofil gehörigen dualen Fenster einschließlich Randbändern. Fehlende Abdeckung markiert das Profil
als rein analytisch. Das Haar-Profil bildet orthonormale Summen und Differenzen benachbarter Frames. Eine
ungerade Restlänge wird je Ebene festgehalten und beim Rückweg wiederhergestellt.

#### LH-FA-92.a — Hilbert-, Korrelations- und Cepstrumanalyse · Muss

Die Hilbert-Referenz verdoppelt positive Frequenzbins und löscht negative, DC und ein vorhandener
Nyquist-Bin bleiben einfach. Betrag und Argument liefern Hüllkurve und Phase, entfaltete Phasendifferenzen
die Momentanfrequenz in Hz. Bei Nullamplitude sind beteiligte Phasendifferenzen maskiert. Die normierte
Korrelation summiert x[n]·y[n+k] über gültige Paare und teilt durch das Produkt ihrer Normen.
Für N und M Samples umfasst ein Lag k genau die ganzzahligen n mit 0 ≤ n < N und 0 ≤ n+k < M.
Beide Normen verwenden ausschließlich diese Paare. Das Ergebnis je Lag trägt k, Paarzahl und Status.

| Bedingung in Prüfpriorität | Status | Wert |
|---|---|---|
| Keine Paare | keine Überdeckung | null (JSON) |
| Mindestens eine Norm ist null | Nullnorm | null (JSON) |
| Beide Normen positiv | gültig | Quotient, auf [−1, 1] begrenzt |

**Verzögerungsschätzung.** Die vollständige Korrelationsfolge bleibt einschließlich Randwerten verfügbar.
Für die Suche legt das Profil vor der Messung ein inklusives Lagintervall und eine Mindestpaarzahl fest.
Ohne Einschränkung gilt [1−N, M−1] für nichtleere Eingaben. Die Standarduntergrenze beträgt
max(2, ceil(min(N,M)/2)). Eine strengere Profilgrenze hat Vorrang. Bei leerer Eingabe fehlt die Schätzung.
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

Für B Bänder liefern B−1 Tiefpässe T₁ bis T_(B−1) den ersten Zweig T₁, die inneren Differenzen T_i−T_(i−1)
und den Rest D−T_(B−1) mit gemeinsamer Verzögerung D. Für B=2 ergibt das direkt T₁+(D−T₁)=D. Die Messung
erfolgt ohne nachträgliche Verstärkungskorrektur.

Ein Koeffizientensatz verwendet aufsteigende Verzögerungspotenzen. Für Zähler b und Nenner a mit a₀=1 gilt
y[n]=Σb_k·x[n−k]−Σa_k·y[n−k], wobei der Nennerterm bei k=1 beginnt. Die Koeffizientenprüfung erfasst auch
nicht endliche Werte und den Fall a₀=0 vor der Normierung.

#### LH-FA-95.a — Resampling und Fractional Delay · Muss

Für Ausgangsframe j bestimmt die Position j·f_in/f_out den Eingangsnachbarn und den gebrochenen
Phasenanteil. Ein bandbegrenztes Interpolationsfilter berücksichtigt die kleinere Nyquistfrequenz. Rationale
Verhältnisse nutzen einen ganzzahligen Phasenzähler, andere einen fortlaufenden Phasenakkumulator. Der
Restzustand überlebt Blockwechsel. Bei gleicher Rate und Nullversatz greift der direkte Pfad. Negative
Verzögerung benötigt ausgewiesenen Vorlauf.

Das Fractional-Delay-Profil wertet für einen positiven Versatz δ die um δ Frames frühere Eingangsposition
mit demselben Bandfilter aus. Die Impulsreferenz prüft den ausgewiesenen ganzzahligen Anteil separat von der
Phasensteigung im Messband. Die Ziellänge beträgt bei reiner Ratenumsetzung die auf den nächsten Frame
gerundete skalierte Gesamtlänge.

**Gemeinsame Zeitabbildung für LH-FA-62, LH-FA-95, LH-FA-117, LH-FA-118, LH-FA-148 und LH-FA-153.**
Für nichtnegative Positionen gilt R(x) = floor(x + ½). Bei ganzzahligen Raten gilt für Eingabegrenze n
die Zielgrenze B(n) = R(n·f_out/f_in). Für Quotient q und Rest r der ganzzahligen Division erhöht
die Umsetzung q genau dann um eins, wenn r ≥ f_in−r. Zwischenprodukte werden vor Überlauf geschützt.
Die Rundung betrifft diskrete Grenzen. Der Interpolator behält seine gebrochene Leseposition.

Das Intervall [a,b) liefert B(b)−B(a) Nutzframes. Für 48 auf 24 kHz und Grenzen 0, 63 und 129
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
Spur erscheinen ID, Intervall, Frequenz, Pegel, gültige Phase und Abweichung 1200·log₂(f_partial/(k·f₀)) in
Cent. Kreuzungen mit gleichwertigen Zuordnungen bleiben mehrdeutig. In den 100-ms-Fenstern nach LH-QA-58
zählt jeder Referenzpartial höchstens einmal.

#### LH-FA-98.a — Formant-, LPC- und spektrale Hüllkurvenanalyse · Muss

Die Analyse löst die normalisierten Autokorrelationsgleichungen per Levinson-Durbin und prüft die
Reflexionskoeffizienten auf Betrag kleiner eins. Für einen komplexen Pol p liefern Winkel und Radius die
Resonanzfrequenz und die Bandbreite −fs·ln(abs(p))/π. Schwach angeregte Formanten bleiben maskiert. Stille
liefert keine belastbare Schätzung. Instabile Modelle werden zur Rücksynthese abgewiesen.

Die LPC-Ordnung ist kleiner als die Zahl der gültigen Beobachtungen. Die Modellantwort 1/A(z) liefert die
spektrale Hülle auf dem Frequenzraster. Die ersten drei belegbaren Formanten werden aufsteigend ausgegeben.
Ein unzureichend angeregter Resonanzbereich trägt einen eigenen Grund.

Die Hüllkurve des Referenzprofils wird aus der stabilen Vorhersageantwort je Kanal berechnet. Für die drei
ersten identifizierbaren Resonanzen liefert der Bericht Polwinkel, Bandbreite und Evidenz im angeregten
Frequenzbereich. Fehlende Anregung bleibt von einer tatsächlich fehlenden Resonanz unterscheidbar.

#### LH-FA-99.a — Mel-Spektrogramm und MFCC · Soll

Das Profil projiziert das Leistungsspektrum auf dreieckige Mel-Bänder mit m=2595·log₁₀(1+f/700). Es hält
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

Im Hard-Knee-Profil oberhalb der Schwelle T beträgt die Pegelreduktion (L−T)·(1−1/Ratio) in dB. Im
Soft-Knee-Bereich interpoliert ein quadratischer Übergang zwischen beiden Geraden. Der Peak- oder
RMS-Detektor speist Attack, Hold und Release. Die Ausgabe trennt Reduktion und Makeup. Bei Ratio 1:1 und
neutralem Makeup bleibt der Signalweg neutral.

Bei einem stationären Eingang 12 dB über der Schwelle und Ratio 4:1 reduziert das harte Profil den Pegel um
9 dB vor Makeup. Für eine Zeitkonstante τ verwendet der Detektor den Gedächtnisfaktor exp(−1/(fs·τ)) je
Frame, bei null den sofortigen Zielwert. Hold zählt ab dem letzten Überschreiten der Freigabebedingung.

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

Bei bekannter Übertragung H und Ziel T verwendet die Korrektur T·konj(H)/(abs(H)²+λ) mit positiver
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

Das Referenzprofil akkumuliert pro Bin den erwarteten Phasenschritt 2πkH/N plus die auf das Hauptintervall
gefaltete Restabweichung und skaliert ihn mit dem Verhältnis von Synthese- zu Analysehop. Markierte
Attackpositionen dienen als lokale Phasenanker. Die Randbehandlung verkürzt nur den letzten gültigen
Teilblock auf die Sollzahl.

#### LH-FA-118.a — Pitch Shifting · Muss

Für Tonhöhenfaktor p und Dauerfaktor d streckt der Renderer zunächst um d·p und liest danach mit Schritt p
auf der Zielachse. Die Endlänge wird aus d und der ursprünglichen Framezahl ermittelt. Der Bandfilter
berücksichtigt die Transposition. Bei p=d=1 bleibt der Pfad neutral. Nicht positive oder nicht endliche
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
Bin ergibt sich aus (1−w)·A+w·B. Die Phase folgt dem vereinbarten kontinuierlichen Phasenprofil. Für w=0 und
w=1 wird das jeweilige vollständige Modell verwendet. Die beiden Originale bleiben getrennt. Ohne gültige
Ausrichtung oder bei w außerhalb [0,1] endet der Auftrag mit Fehler.

### Rhythmus und musikalische Struktur

#### LH-FA-123.a — Tempo-, BPM- und Beat-Tracking · Muss

Die Pulssuche vergleicht periodische Maxima der Einsatzstärke und verbindet Pulspositionen über einen
zeitabhängigen Pfad mit Kosten für abrupte Tempoänderungen. Bei Abstand Δt in Sekunden gilt BPM=60/Δt.
Halbes und doppeltes Tempo bleiben explizite Kandidaten. Stille setzt keine Beats. Die 1:1-Zuordnung nach
LH-QA-66 zählt jede Schätzung höchstens einmal.

#### LH-FA-124.a — Downbeat-, Taktart- und Tempokartenanalyse · Soll

Die Metrumsuche bewertet zyklische Akzentfolgen für 2/4, 3/4, 4/4 und 6/8 auf dem Pulsraster. Die Ausgabe
trennt Gruppierung, Zähleinheit, Downbeat und Taktintervall. Im 6/8-Profil sind zwei Dreiergruppen von sechs
Achtelpulsen unterscheidbar. Nicht vereinbare feste Anker erzeugen einen Fehler. Uneindeutige Gruppierungen
bleiben Alternativen.

#### LH-FA-125.a — Swing-, Groove- und Timinganalyse · Soll

Für drei aufeinanderfolgende Rasterereignisse t₀, t₁, t₂ beträgt der Swing-Anteil 100·(t₁−t₀)/(t₂−t₀)
Prozent. Mikro-Timing ist die signierte Differenz zum zugeordneten Raster in ms. Die Zusammenfassung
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
Resonanzpaare mit Radius exp(−π·Bandbreite/fs) und Winkel 2π·Formantfrequenz/fs formen die Hülle. Der
LPC-Pfad prüft das Nennerpolynom vor dem Rendern. Ohne Anregung und mit Nullzustand entsteht Stille. Der
deterministische Vergleich hält Seed und Filterzustand fest.

#### LH-FA-130.a — Pulse-Density- und Phase-Distortion-Synthese · Soll

Die Pulsdichtesteuerung addiert den Sollanteil je internem Schritt zum Akkumulator und gibt bei Überlauf
einen Puls aus. Die Messung zählt Pulse im Profilfenster vor der Bandbegrenzung. Phase Distortion bildet die
normierte Phase stückweise monoton innerhalb einer Periode ab. Die neutrale Kurve ist die Identität. Eine
unstetige Periodenzuordnung ohne gültiges Profil wird abgelehnt.

#### LH-FA-131.a — Chaotische, stochastische und Geräuschsynthese · Kann

Das chaotische Referenzprofil verwendet die beschränkte Folge x_next=r·x·(1−x) mit zulässigem Startzustand
in [0,1] und r in [0,4]. Stochastische Quellen verwenden getrennte Zufallszustände und Bandhüllen für Atem-
und Reibelaute. Zustandsverletzungen stoppen den Lauf vor Ausgabe ungültiger Werte. Die statistische Prüfung
gruppiert die Seeds je Profil gemäß LH-QA-68.

#### LH-FA-132.a — Multisampling · Soll

Eine Zone enthält inklusive Noten- und Velocitygrenzen, Artikulation, lokale Ressourcenkennung, Priorität
und Mischbereich. Bei gleicher Priorität entscheidet außerhalb eines Mischbereichs die stabile Zonenkennung.
Im Überlappungsprofil ergänzen sich die linearen Gewichte zu eins. Die Auswahl erfolgt vor der
Stimmaktivierung. Eine fehlende Pflichtdatei verhindert den Trigger mit Diagnose.

#### LH-FA-133.a — Unison, Supersaw, Portamento und Glide · Soll

Ein Trigger bildet eine Gruppe mit gemeinsamem Beginn und individuellen Phasen und Stereogewichten. Die
Frequenz jeder Unterstimme ist f·2^(Versatz_in_Cent/1200). Bei einer Stimme entfällt die Spreizung. Glide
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

Das Referenzprofil nutzt periodische Hann-Fenster der Längen 512, 1024 und 2048 mit Hop N/4 und gleicher
Randregel wie im Fourier-Profil aus Abschnitt 1. Je Raster vergleicht es Beträge über die mittlere absolute
Differenz und Logpegel über die RMS-Differenz von 20·log₁₀(max(Betrag,1e−8)) nach Fensternormierung.
Der mehrskalige Verlust mittelt die drei Betragsdistanzen gleichgewichtet.

**Mel-Referenzprofil.** Für gleiche Rate fs, Kanalzahl und Länge verwendet die Auswertung das
1024er Raster mit Hop 256 aus diesem Abschnitt. Ungleiche Raster erfordern vorab eine dokumentierte
Angleichung. Ein leerer Vergleich liefert den Status „keine Frames“. Für jeden Kanal und Frame gilt:

1. Bilde für k = 0 bis 512 die Leistung P[k] = (|DFT[k]| / 512)² aus der unskalierten Vorwärts-DFT.
   Die Fenstersumme beträgt 512. Innere Bins erhalten keinen zusätzlichen Faktor zwei.
2. Setze m(f) = 2595·log₁₀(1+f/700). Für i = 0 bis 41 gilt
   fᵢ = 700·(10^(i·m(fs/2)/(41·2595))−1). Die beiden Randpunkte sind exakt 0 und fs/2.
3. Für Band i = 1 bis 40 steigt das Gewicht linear in Hz von 0 bei fᵢ₋₁ auf 1 bei fᵢ und fällt
   linear auf 0 bei fᵢ₊₁. Außerhalb gilt 0. Werte die Flanken direkt bei k·fs/1024 aus.
   Die Spitze hat Höhe eins. Es erfolgt weder Flächen- noch Summennormierung.
4. Summiere Gewicht mal P[k] je Band. Bilde den Betrag der Differenz beider Bandsummen vor der Mittelung.
   Dividiere die Gesamtsumme durch 40 mal Framezahl mal Kanalzahl. Der Log-Floor gilt nur für Logpegel.

**Kontrollwerte.** Identische Signale einschließlich Stille ergeben 0. Bei einem Frame und Kanal
gegen Stille ergibt eine isolierte Leistung 1 zwischen zwei inneren Bandspitzen 1/40 = 0,025,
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

Für Referenz s und Schätzung y ist der signalbezogene SDR gleich 10·log₁₀(Σs²/Σ(y−s)²). SNR nutzt dieselbe
Energieform mit expliziter Störspur als Nennerbasis. Für SI-SDR ersetzt die Projektion p=s·⟨y,s⟩/⟨s,s⟩ die
Referenz in Zähler und Differenz. Der Gesamtwert verwendet verkettete Kanalvektoren, Einzelkanäle werden
separat ausgewiesen. Nullreferenz, perfekte Rekonstruktion und verschwindende Projektion erhalten eigene
Zustände. JSON enthält dabei einen fehlenden Zahlenwert.

Die Auswertung prüft zuerst die Referenzenergie und danach die Ausgabeenergie. Bei Nullreferenz
ist das Paar ausgeschlossen, bei stummer Ausgabe und aktiver Referenz fehlgeschlagen.
Für die übrigen Paare gilt bei Residualenergie null der obere Grenzwert, bei Projektionsenergie null
der untere Grenzwert. Sonst liefert 10·log₁₀(⟨p,p⟩/⟨y−p,y−p⟩) den endlichen Wert.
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
verwendet den Gedächtnisfaktor exp(−1/(fs·τ)) je Sample. Bei τ=0 greift der Sprung. Diskrete und harte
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
gegenüber dem durchgehenden Lauf je Kanal höchstens 10⁻⁶ betragen. Ereignispositionen stimmen exakt überein.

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
Bei gleicher Abweichung entscheidet die stabile Kennung. Micro-F1 ist 2·TP/(2·TP+FP+FN) über summierte Zähler.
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
Halbspektrum hält für N Frames genau floor(N/2)+1 komplexe Werte. Zur Inversion wird die konjugierte Hälfte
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
0,001. Bei λC=0 ändert sich J im selben Beispiel um null. Ein numerischer Gleichstand bleibt ausgewiesen.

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
0 ≤ Beginn < Ende ≤ Auftragslänge und eine eindeutige Kanalabbildung. Verschiedene Komponenten dürfen sich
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
| 131 | Der autonome Zweig führt die Folge aus dem gespeicherten Startwert auch bei Nullanregung fort. Bei x₀=0 bleibt die Folge null. Ein externer Anregungszweig mit Nullzustand und Eingang null bleibt still. |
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
| [0,1024) | 1024 | 128 | √(1/8) | 0,5 | −9,030899869919436 |
| [1024,1025) | 1 | 0 | 0 | 0 | null mit Grund Stille |

Die Kontrolle berechnet die Quadratsumme aus den Integercodes dividiert durch 32768².
Der Vergleich verlangt exakte Positionen, Kanalindizes, Status und Ereigniszahlen. Für diese Probe gelten
absolute Fehlergrenzen von 10⁻⁶ FS und 10⁻⁵ dB. Strengere Grenzen des Lastenhefts behalten Vorrang.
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
