# Review-Report: tiefenpruefung-3284dd9 — 2026-12-26

**Review-Art:** Design — Fachliche Vertragsprüfung im Erstellerkontext

**Gegenstand:** `3284dd9` · LH-FA-01 bis LH-FA-155

**Skill:** `.harness/skills/reviewer.md` @ `3284dd9` · **Modell:** Codex · **Datum:** 2026-12-26

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext**

- `spec/lastenheft.md`, `spec/specification.md`, `spec/architecture.md`
- Zugeordnete LH-QA-Verträge und `AGENTS.md`

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Bei perfekter Mischung und orthogonaler Schätzung ist die Verbesserung eindeutig negativ unendlich. Die Rangregel greift ausdrücklich nur bei endlicher Basis und definiert diesen Fall nicht. | LH-FA-14, LH-FA-140, LH-QA-09 | `spec/specification.md` · „Bei endlicher Basis“ | nein — Fall A | Unvollständige Grenzwertarithmetik |
| F-2 | MEDIUM | Die Wahl der Referenzen bei weniger Spuren als Sollquellen kann gleich gute Zuordnungen mit verschiedenen Verbesserungen liefern. Die Folge der Spurkennungen unterscheidet diese Fälle nicht. | LH-FA-14, LH-QA-09 | `spec/specification.md` · „kleinste Folge von Spurkennungen“ | nein — Fall B | Unvollständiger Gleichstand |
| F-3 | MEDIUM | Bei einem einzigen überlappenden Sample ergibt jede gleichpolige Paarung den Wert eins. Ein Randlag kann dadurch die tatsächliche Verzögerung bei geringstem Rauschen verdrängen. | LH-FA-92, LH-QA-56 | `spec/specification.md` · „Nur gültige Lags nehmen an der Maximumsuche teil“ | nein — Fall C | Unzureichende Überdeckung |
| F-4 | LOW | Der Pflichtbereich für Körner steht im Lastenheft, die Abbildung nichtganzzahliger Dauern und Einsatzabstände bleibt offen. | LH-FA-62 | `spec/specification.md` · „Start, Fenster, Dauer und Pitch“ | nein — Fall D | Rundung an Zeitgrenzen |

## Fachliche Nachweise

- **A** Für s = (1, −1), Mischung s und Ausgabe (1, 1) ist die Basis perfekt und die Projektion null.
  Auch der umgekehrte Fall einer orthogonalen Mischung mit endlicher Schätzung braucht eine Rangregel.
  Die Abnahme benötigt eine vollständige Tabelle für Basis und Schätzung einschließlich Stille.
- **B** Zehn aktive Referenzen, neun Ausgaben. Acht isolierte Paare sind perfekt.
  Für die beiden übrigen Referenzen a = (1, −1, 0, 0) und b = (1, 0, −1, 0) ist die letzte Spur a+b.
  Beide Projektionen liefern dasselbe Verhältnis 3. Bei Mischung 2a+b
  bei Referenzen 2a und b ergeben sich jedoch für a und b
  unterschiedliche Basen. Eine zweifache Amplitude von a ändert den Zuordnungsscore wegen Skaleninvarianz
  nicht. Die Spurfolge ist gleich. Die unbelegte Referenz braucht einen expliziten Platzhalter.
- **C** x = (1, 2, 3, 4), y = (1, 2, 3, 3,99). Bei Lag null ist der Quotient kleiner als eins.
  Bei ±3 ist er exakt eins. Die Regel wählt −3 trotz fehlender Verschiebung.
  Für längere positive Signale gilt derselbe Effekt. Mindestüberdeckung oder Suchfenster festlegen.
- **D** 5 ms bei 44,1 kHz ergeben 220,5 Frames. Bei 49 Körnern/s ergeben sich
  900 Frames je Einsatzintervall.
  Bei 48 Körnern/s sind es 918,75. Wiederholtes Runden auf 919 verschiebt 48 Intervalle um zwölf Frames.
  Eine absolute Zeitbasis für Start und Ende verhindert diese Drift.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Kennungen | 155 eindeutige Paare aus Lastenheft und Spezifikation. |
| PCM und Export | Die Originalcodes unterscheiden die beiden zuvor kollidierenden Werte. |
| Rangbildung | Alle sechs Permutationen des Dreierbeispiels ergeben dieselbe Gruppenfolge. |
| Mel-Distanz | Die inneren Dreiecksgewichte ergeben beim isolierten Bin zusammen eins. |

## Einzelprüfung

Jede Zeile stellt dem technischen Verfahren einen gezielten Grenz- oder Gegenfall gegenüber.
Die Fundstelle bezeichnet den Beginn des jeweiligen Vertrags. Ein Strich bedeutet, dass für die
angegebene Probe kein eigener Widerspruch festgehalten wurde. Die Prüfung betrifft das dokumentierte
Zielbild. Die Proben sind Prüfaufträge für die spätere Implementierung.

| Kennung | Vertragsstelle in specification.md | Fachliche Probe | Befund |
|---|---|---|---|
| LH-FA-01 | Z. 17 | WAV mit abweichender Rate gegen RAW ohne Profil | — |
| LH-FA-02 | Z. 27 | Abschluss mit Restblock gegen vorzeitigen Abbruch | — |
| LH-FA-03 | Z. 44 | Modul mit interner Abhängigkeit ohne zusätzliche Ausgabe | — |
| LH-FA-04 | Z. 67 | Stille und voller Sinus, DC ohne Verdopplung | — |
| LH-FA-05 | Z. 82 | Gemeinsamer Oberton zweier Grundtöne | — |
| LH-FA-06 | Z. 102 | Periodisches Delay gegen statische Kopie | — |
| LH-FA-07 | Z. 118 | Fehlende Modulationsperiode und Tiefeneinheit | — |
| LH-FA-08 | Z. 131 | Vorläufiges Ergebnis gegen endgültige Revision | — |
| LH-FA-09 | Z. 146 | Widerspruch zwischen YAML und CLI | — |
| LH-FA-10 | Z. 166 | Geräteverlust nach erstem Block | — |
| LH-FA-11 | Z. 175 | Offenes Notenende und Originalzeit | — |
| LH-FA-12 | Z. 181 | Dur und Moll mit identischem Grundton | — |
| LH-FA-13 | Z. 192 | Sehr kurze Note bei Tickrundung | — |
| LH-FA-14 | Z. 209 | Vertauschte perfekte Spuren und stumme Schätzung | F-1, F-2 |
| LH-FA-15 | Z. 244 | Bewegter Kamm gegen festes Echo | — |
| LH-FA-16 | Z. 254 | Nicht äquidistante Kerben gegen Flanger | — |
| LH-FA-17 | Z. 260 | Tonhöhenbewegung bei konstantem Pegel | — |
| LH-FA-18 | Z. 269 | Pegelmodulation bei konstanter Tonhöhe | — |
| LH-FA-19 | Z. 276 | Ein Echo gegen periodische Quelle | — |
| LH-FA-20 | Z. 286 | Kurzer Abfall ohne belastbaren Nachhall | — |
| LH-FA-21 | Z. 292 | Obertöne gegen bereits harmonische Quelle | — |
| LH-FA-22 | Z. 298 | Positives Einzelurteil bei fehlender Evidenz weiterer Module | — |
| LH-FA-23 | Z. 309 | Gegenphase mit Mid null und Mono | — |
| LH-FA-24 | Z. 322 | Fehlende Werte in Bericht und Grafik | — |
| LH-FA-25 | Z. 334 | Wiederholte Strophe gegen Refrain | — |
| LH-FA-26 | Z. 341 | Falsche Dateiendung bei gültiger Signatur | — |
| LH-FA-27 | Z. 354 | PCM32-Codes mit gleicher Float32-Sicht | — |
| LH-FA-28 | Z. 384 | Abbruch innerhalb eines RAW-Frames | — |
| LH-FA-29 | Z. 396 | Fehlwerte und Einheiten über Serialisierer | — |
| LH-FA-30 | Z. 407 | Gleiche Startphase bei anderer Blockteilung | — |
| LH-FA-31 | Z. 414 | PCM32-Grenzwerte und Dither | — |
| LH-FA-32 | Z. 437 | Phasenfortsetzung über Blockwechsel | — |
| LH-FA-33 | Z. 453 | Transient neben harmonischem Anteil | — |
| LH-FA-34 | Z. 460 | Frequenzsprung bei kontinuierlicher Phase | — |
| LH-FA-35 | Z. 467 | Gleiche Länge mit anderem Zeitursprung | — |
| LH-FA-36 | Z. 477 | Schlechtere Probe nach gültiger Revision | — |
| LH-FA-37 | Z. 484 | Fixierter Parameter am Suchrand | — |
| LH-FA-38 | Z. 491 | Nullfehler und Budgetende im selben Schritt | — |
| LH-FA-39 | Z. 510 | Nicht eindeutige Quell-Effekt-Kombination | — |
| LH-FA-40 | Z. 522 | Entfernen einer überlappenden Teilspur | — |
| LH-FA-41 | Z. 534 | Nichtinvertierbare Sättigung | — |
| LH-FA-42 | Z. 545 | Fehlende lokale Ressource beim Export | — |
| LH-FA-43 | Z. 552 | Unbekannte Modellversion | — |
| LH-FA-44 | Z. 562 | Widerspruch harter Grenzen | — |
| LH-FA-45 | Z. 584 | Dry als Kandidat bei freiem Profil | — |
| LH-FA-46 | Z. 591 | Gleiche Validierungsintervalle für alle Kandidaten | — |
| LH-FA-47 | Z. 598 | Drei paarweise überlappende Kostenbereiche | — |
| LH-FA-48 | Z. 631 | Vertauschte nichtkommutierende Effekte | — |
| LH-FA-49 | Z. 638 | Verschlechterung nach gemeinsamem Schritt | — |
| LH-FA-50 | Z. 645 | Clippingmaske und unveränderte Beobachtungen | — |
| LH-FA-51 | Z. 652 | Beste Revision gegen letzte Probe | — |
| LH-FA-52 | Z. 663 | Zusätzlicher freier Parameter bei gleichem Fehler | — |
| LH-FA-53 | Z. 677 | Einseitige Störung am Parameterlimit | — |
| LH-FA-54 | Z. 684 | Profil mit geänderter Ressourcenprüfsumme | — |
| LH-FA-55 | Z. 691 | Erzwungene und ausgeschlossene Familie | — |
| LH-FA-56 | Z. 705 | Seedwechsel bei analoger Drift | — |
| LH-FA-57 | Z. 713 | Ressourcenfreigabe nach Stimmenende | — |
| LH-FA-58 | Z. 720 | Pulsbreite nahe Grenzwert | — |
| LH-FA-59 | Z. 732 | Nulltiefe und bipolarer Modulator | — |
| LH-FA-60 | Z. 739 | 32 Teiltöne mit oberem Bin am Nyquistpunkt | — |
| LH-FA-61 | Z. 746 | Tabellenwechsel an letzter Position | — |
| LH-FA-62 | Z. 753 | 5 und 200 ms bei 1 und 50 Körnern je Sekunde | F-4 |
| LH-FA-63 | Z. 760 | Laufzeit bei sehr hoher Grundfrequenz | — |
| LH-FA-64 | Z. 767 | Wechsel zwischen linearem und gesättigtem Filter | — |
| LH-FA-65 | Z. 774 | Nullzeitkette sowie LFO 0,01 und 20 Hz | — |
| LH-FA-66 | Z. 781 | Zwei gegenläufige Modulationsquellen | — |
| LH-FA-67 | Z. 790 | Zyklus mit und ohne verzögernde Kante | — |
| LH-FA-68 | Z. 808 | 17. Note bei 16 belegten Stimmen | — |
| LH-FA-69 | Z. 824 | Halber Frame und gleichzeitiges Note-off | — |
| LH-FA-70 | Z. 845 | Identischer Seed bei geänderter Stimmenreihenfolge | — |
| LH-FA-71 | Z. 852 | Faktorwechsel und zugehörige Filterlatenz | — |
| LH-FA-72 | Z. 859 | Fehlende Ressource beim Patchimport | — |
| LH-FA-73 | Z. 868 | Mehrfachlabel bei ähnlichen Seitenbändern | — |
| LH-FA-74 | Z. 875 | Nicht identifizierbare Pulsweite | — |
| LH-FA-75 | Z. 882 | Fünftes Modul bei erschöpftem Budget | — |
| LH-FA-76 | Z. 890 | Stimmenende bei gemeinsamem Effektzustand | — |
| LH-FA-77 | Z. 902 | Interpolation über Phasensprung | — |
| LH-FA-78 | Z. 911 | Halbe Leistung am Grenzpunkt | — |
| LH-FA-79 | Z. 918 | Steigung der Ordnungen zwei bis vier | — |
| LH-FA-80 | Z. 925 | Kleinsignal gegen starke Rückführung | — |
| LH-FA-81 | Z. 932 | Asymmetrische Anregung des Diodenmodells | — |
| LH-FA-82 | Z. 943 | Transkonduktanzänderung bei festem Eingang | — |
| LH-FA-83 | Z. 954 | Gleichzeitige Ausgänge aus gleichem Zustand | — |
| LH-FA-84 | Z. 961 | Selbstoszillation bei Eingang null | — |
| LH-FA-85 | Z. 968 | Oktavsprung bei Trackingfaktor eins | — |
| LH-FA-86 | Z. 975 | Parallele Gegenphase bei gleichen Beträgen | — |
| LH-FA-87 | Z. 984 | Unangeregtes Messband | — |
| LH-FA-88 | Z. 995 | Alternative Quelle mit gleicher Übertragung | — |
| LH-FA-89 | Z. 1002 | Zeitabhängiger Cutoff im Export | — |
| LH-FA-90 | Z. 1016 | Hop null und nicht invertierbare Fenster | — |
| LH-FA-91 | Z. 1034 | Oberstes Band nahe Nyquist | — |
| LH-FA-92 | Z. 1041 | Nullnorm, negative Lags und Phase bei Stille | F-3 |
| LH-FA-93 | Z. 1063 | Letzter Faltungstail nach Eingabeende | — |
| LH-FA-94 | Z. 1070 | Instabile Pole und Filterbankrekombination | — |
| LH-FA-95 | Z. 1086 | Halbframe am Ende eines geteilten Stroms | R-1 |
| LH-FA-96 | Z. 1099 | Dither mit gleichem Seed bei Blockwechsel | — |
| LH-FA-97 | Z. 1109 | Kreuzende Teiltonspuren | — |
| LH-FA-98 | Z. 1116 | Singuläre Autokorrelation bei Stille | — |
| LH-FA-99 | Z. 1131 | Profilboden bei Energie null | — |
| LH-FA-100 | Z. 1138 | Schwerpunkt bei leerem Spektrum | — |
| LH-FA-101 | Z. 1145 | Zwei nahe Einsätze und Restanteil | — |
| LH-FA-102 | Z. 1153 | Kontaminiertes Rauschprofil | — |
| LH-FA-103 | Z. 1160 | Leere Trefferliste und Zeitversatz | — |
| LH-FA-104 | Z. 1169 | Ratio eins und Pegel genau an Schwelle | — |
| LH-FA-105 | Z. 1185 | Schließen und Wiederöffnen des Gates | — |
| LH-FA-106 | Z. 1192 | Neutrale Rekombination aller Bänder | — |
| LH-FA-107 | Z. 1199 | Konstanter Pegel ohne Transienten | — |
| LH-FA-108 | Z. 1206 | Externer Steuerkanal mit abweichender Latenz | — |
| LH-FA-109 | Z. 1217 | Unangeregter Bereich oberhalb der Schwelle | — |
| LH-FA-110 | Z. 1228 | Inverse Verstärkung bei verlorener Dynamik | — |
| LH-FA-111 | Z. 1237 | Laufzeit und Energie bei fehlender Anregung | — |
| LH-FA-112 | Z. 1249 | Direktimpuls ohne Reflexionen | — |
| LH-FA-113 | Z. 1261 | Nullstelle der Übertragung | — |
| LH-FA-114 | Z. 1268 | Gegenphasiges Stereo und Monosumme | — |
| LH-FA-115 | Z. 1275 | Fehlende Richtungsstützstelle | — |
| LH-FA-116 | Z. 1282 | Spiegelsymmetrische Mikrofonanordnung | — |
| LH-FA-117 | Z. 1292 | Einheitsdauer und einzelner Transient | — |
| LH-FA-118 | Z. 1304 | Ungerade Länge bei halber Dauer | — |
| LH-FA-119 | Z. 1311 | Unstimmhafte Abschnitte ohne Formantziel | — |
| LH-FA-120 | Z. 1318 | Gleicher Centabstand zu zwei Zielen | — |
| LH-FA-121 | Z. 1325 | Stummer Träger und Modulator | — |
| LH-FA-122 | Z. 1332 | Identische Endpunkte der Überblendung | — |
| LH-FA-123 | Z. 1341 | Halbes und doppeltes Tempo | — |
| LH-FA-124 | Z. 1348 | Auftakt vor erstem vollständigem Takt | — |
| LH-FA-125 | Z. 1355 | Gleichzeitige Rasterereignisse | — |
| LH-FA-126 | Z. 1362 | Relative Dur- und Molltonart | — |
| LH-FA-127 | Z. 1375 | Tonartwechsel innerhalb eines Akkords | — |
| LH-FA-128 | Z. 1382 | Gleicher Abschnitt mit anderer Instrumentierung | — |
| LH-FA-129 | Z. 1391 | Unstabile LPC-Synthese | — |
| LH-FA-130 | Z. 1398 | Dichte null und eins | — |
| LH-FA-131 | Z. 1405 | Gleiche Startwerte über Blockgrenzen | — |
| LH-FA-132 | Z. 1412 | Überlappende Velocityzonen | — |
| LH-FA-133 | Z. 1419 | Freigabe einer vollständigen Unison-Gruppe | — |
| LH-FA-134 | Z. 1426 | Konflikt zwischen Stimmung und Pitch-Bend | — |
| LH-FA-135 | Z. 1433 | Leere Notenliste und Richtungswechsel | — |
| LH-FA-136 | Z. 1442 | Isolierte Binleistung gegen Stille | — |
| LH-FA-137 | Z. 1467 | Kein gültiger Block nach Gating | — |
| LH-FA-138 | Z. 1480 | Bandgrenze und Gültigkeit des Hörprofils | — |
| LH-FA-139 | Z. 1487 | Fehlende Onsets und verschwindendes Mid | — |
| LH-FA-140 | Z. 1494 | Nullreferenz, perfekte und orthogonale Ausgabe | F-1 |
| LH-FA-141 | Z. 1509 | Aktiver Term mit ungültiger Skalierung | — |
| LH-FA-142 | Z. 1519 | Nutzton direkt neben Netzbrummen | — |
| LH-FA-143 | Z. 1527 | Klick am ersten Sample | — |
| LH-FA-144 | Z. 1534 | Mehrdeutige Grenzwertfolge | — |
| LH-FA-145 | Z. 1550 | Bassanschlag gegen Windgeräusch | — |
| LH-FA-146 | Z. 1557 | Fehlendes Hochband ohne Referenz | — |
| LH-FA-147 | Z. 1568 | Oberwelle außerhalb des Messbands | — |
| LH-FA-148 | Z. 1578 | Restphase bei Wechsel der Blockgröße | R-1 |
| LH-FA-149 | Z. 1589 | Parallele Pfade mit gebrochener Verzögerung | — |
| LH-FA-150 | Z. 1596 | Steuerzyklus ohne Verzögerung | — |
| LH-FA-151 | Z. 1603 | Ungültiger Ersatzplan während Wiedergabe | — |
| LH-FA-152 | Z. 1611 | Snapshot mit ausstehendem Ereignis | — |
| LH-FA-153 | Z. 1624 | Ereignis exakt am Blockende | R-1 |
| LH-FA-154 | Z. 1632 | Überlauf des Diagnosepuffers | — |
| LH-FA-155 | Z. 1649 | Unabhängige Sollkurve gegen fehlerhaften Prüfling | — |

## Zusammenfassung

1 HIGH, 2 MEDIUM, 1 LOW, 0 INFO. R-1 verweist auf das separate unabhängige Designreview.

**Finding-Klassen dieses Laufs:** Unvollständige Grenzwertarithmetik, Unvollständiger Gleichstand,
Unzureichende Überdeckung, Rundung an Zeitgrenzen.

## Verdikt

**Merge-blockierend:** ja — F-1 bis F-3 beeinflussen Bewertung und Messentscheidung.

**Übergabe:** Die Abnahmeregeln für unendliche Werte, fehlende Spuren und Randlags benötigen eine Präzisierung.
Die unabhängige Prüfung der einzelnen Akzeptanzfälle bleibt offen.
