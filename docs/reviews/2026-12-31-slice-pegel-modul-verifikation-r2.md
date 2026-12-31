# Verifikation: slice-pegel-modul — 2026-12-31, zweiter Lauf

**Gegenstand:** `slice-pegel-modul`, Commit `ad5de67` auf `main`, Diff `3c9681e..ad5de67`

**Rolle:** Verifier, Nachprüfung der Befunde V-1 bis V-9 aus `2026-12-31-slice-pegel-modul-verifikation.md` ·
**Modell:** claude-opus-5-6

**Bezug:** [LH-FA-04](../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
[LH-QA-06](../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
[SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung),
[SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl)

**Umgebung:** linux/amd64, neue Kopie außerhalb des Arbeitsbaums mit 2 GB Speichergrenze, alle Läufe über
`make test`. `make gates` wurde nicht wiederholt, der grüne Lauf auf `ad5de67` ist eine Angabe des Auftrags.

## Ergebnis

Acht der neun Befunde sind behoben, darunter beide MEDIUM. Von V-3 bleibt ein Rest. Die drei Liefer-Punkte der DoD
sind auch am neuen Stand erfüllt. Neu sind vier Befunde der Stufe LOW und einer der Stufe INFO. R-1, eine
versehentlich eingecheckte Datei, sollte vor dem Schließen weg.

| Liefer-Punkt | Urteil | Beleg |
|---|---|---|
| 1: Sollwerte, Stille, Sinus | erfüllt | `TestReferenzauftrag`, `TestRestfenster` und `TestSinus` grün, der Sinustest prüft jetzt auch `rms_dbfs`. Rechenweg gegenüber dem ersten Lauf unverändert |
| 2: Aufteilungen und Lücke | erfüllt | Eigene Rechnung nach Definition wiederholt: Rauschen auf drei Kanälen, acht Paare aus Fenster und Hop, drei Aufteilungen, Lücke, Abbruch, dieselbe Instanz nach mehrfachem Zurücksetzen. Alle Intervalle und Werte stimmen |
| 3: Vertragstest | erfüllt | `TestVerstoesse` meldet jetzt 32 Verstöße, je Operation mindestens einen. `TestDurchgaenge` belegt, dass ein Modul mit signalabhängigen Messungen besteht |

**Puffer und Speicherangabe:** Sie stimmen überein. Gemessen mit zwei Kanälen und sechs Paaren von 5/9 bis
192 000/3000, auch nach Lücke und zweimaligem Zurücksetzen: Belegt ist jeweils genau Fenster · Kanäle · 8 Bytes.

## Stand der Befunde

| ID | Stand | Beleg |
|---|---|---|
| V-1 | behoben | `TestRestfenster` rechnet überlappende und verkürzte Fenster auf zwei Kanälen, mit Abschluss und mit Abbruch. M-3, M-6, M-15 und M-20a sind rot |
| V-2 | behoben | Verlorener Rest, verlorener Teilstand und ein Modul ohne jede Messung werden gemeldet |
| V-3 | offen, zum größten Teil behoben | Gemeldet werden fremder Abschnitt, Vorgabe außerhalb der Grenzen, negativer Bedarf und zu kleine Latenz. Fehlende einzelne Ausgaben stehen unter „GRENZE“. Rest in R-2 und R-3 |
| V-4 | behoben | Siehe „Puffer und Speicherangabe“ |
| V-5 | behoben | `pegel`, `operatoren` und `vertrag` tragen den Hinweis, dazu `modul` und `umwandlung` |
| V-6 | behoben | Plan §3 nennt die Änderung der Spezifikation. `TestGrenzen` hält Vorgabe und Grenzen, M-24 ist in beide Richtungen rot |
| V-7 | behoben | Plan §3 sagt, dass das Paket des Vertragstests keine Ausnahme braucht |
| V-8 | behoben | „GRENZE“ in `modul.go` nennt den Beobachtungsbedarf |
| V-9 | behoben | `TestSinus` prüft `rms_dbfs` und einen Pegel von −120 dBFS. M-14 ist rot |

## Mutationen am Modul

Gewertet sind nur die mitgelieferten Tests.

| Nr. | Änderung | Erster Lauf | Jetzt |
|---|---|---|---|
| M-3 | Beim Weiterrücken entfallen die neuesten Samples | überlebt | rot, `TestRestfenster` |
| M-6 | Abbruch ohne Teilstand | überlebt | rot, `TestRestfenster` und `TestVertrag` |
| M-14 | Stille schon bei RMS bis 0,005 | überlebt | rot, `TestSinus` |
| M-15 | Verkürzte Fenster mit Nullen aufgefüllt, auf 1024 Frames oder auf die Fensterlänge | überlebt | rot, `TestRestfenster` |
| M-20a | Restfenster nach Kanal statt nach Beginn geordnet | überlebt | rot, `TestRestfenster` |
| M-20b | Andere Kennung der Lücke | überlebt | überlebt. Die Schreibweise ist nirgends festgelegt, kein Befund |
| M-21a | Latenz um einen Frame zu groß | überlebt | rot, `TestGrenzen` |
| M-21a | Latenz um einen Frame zu klein | überlebt | rot mit den Vorgaben. Mit allen Proben bricht der Lauf ohne Meldung ab, siehe R-4 |
| M-21b | Speicher falsch | überlebt | rot, `TestGrenzen` |
| M-21c | Bedarf bis zur nächsten Ausgabe falsch | überlebt | **überlebt**, siehe R-2 |
| M-24 | Längstes Fenster 48 000 oder 200 000 Frames | überlebt | rot, `TestGrenzen` |
| P-1 | Puffer ohne feste Größe angelegt, er wächst wieder | neu | **überlebt**, siehe R-5 |
| P-2 | Puffer bei Lücke und Zurücksetzen nicht geleert | neu | rot, `TestLuecke` und `TestVertrag` |

M-20 und M-21 waren im ersten Lauf gebündelt, jetzt steht jede Änderung einzeln.

## Verstöße gegen den Modulvertrag

Hülle um das Pegelmodul mit zwei Kanälen, Fenster 100 und Hop 40. Ohne Verstoß gibt es keinen Befund.

| Verstoß | Erster Lauf | Jetzt | In „GRENZE“ |
|---|---|---|---|
| Vorgabe außerhalb der eigenen Grenzen | überlebt | rot | — |
| Latenz zu klein, 3 oder 99 statt 100 | überlebt | rot | — |
| Bedarf negativ | überlebt | rot | — |
| Beim Verarbeiten alle Ausgaben unterdrückt, Rest beim Abschluss vorhanden | überlebt | überlebt | sinngemäß |
| Beim Verarbeiten fehlt der letzte Kanal, Rest beim Abschluss vorhanden | überlebt | überlebt | ja |
| Lücke aus fremdem Abschnitt angenommen | überlebt | rot | — |
| Restfenster beim Abschluss verloren | überlebt | rot | — |
| Teilstand beim Abbruch verloren | überlebt | rot | — |
| Modul liefert nie eine Messung | überlebt | rot | — |
| Abgelehntes Zurücksetzen beendet den Lauf | überlebt | rot | — |
| Latenz zu groß, 1000 statt 100 | neu | überlebt | ja |
| Speicher falsch, Bedarf falsch, aber nicht negativ | neu | überlebt | ja |
| Abschluss oder Abbruch liefert nur die erste Ausgabe | neu | überlebt | ja |
| Lücke aus fremdem Strom oder mit fremder Rate angenommen | neu | überlebt | **nein**, siehe R-3 |

## Liste unter „GRENZE“

**Stimmt:** Jede Aussage ist zutreffend. Die Aussagen zu Latenz, Bedarf, Speicher und fehlenden Ausgaben sind mit je
einem Verstoß bestätigt, die übrigen am Code gelesen.

**Nicht vollständig:**

- Bei einer Lücke prüft der Test nur Position, fremden Abschnitt und leere Lücke, nicht Strom und Rate (R-3).
- „Einzelne Ausgaben“ ist zu eng: Auch der Verlust aller Messungen beim Verarbeiten bleibt unbemerkt, solange der
  Abschluss für jeden Kanal eine liefert.
- „Gleichzeitig“ läuft abwechselnd in einer Goroutine. Ein Wettlauf zweier Instanzen fällt dort nicht auf.

## Neue Befunde

HIGH und MEDIUM: keine.

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| R-1 | LOW | Die Datei `treiber.go.orig` ist eingecheckt. Sie ist ein Rest der Bearbeitung mit einer Zwischenfassung von `treiber.go`, steht nicht im Plan, und kein Gate meldet sie | `src/hexagon/model/modul/vertrag/treiber.go.orig:1` | Datei löschen |
| R-2 | LOW | Kein Test hält `Bedarf.Frames` des Pegelmoduls (M-21c). „GRENZE“ nimmt den Wert vom Vertragstest aus, der Test des Moduls prüft ihn auch nicht. SPEC-033 nennt den Bedarf als Ausgang des Verarbeitens | `src/hexagon/services/analyse/pegel/lauf.go:51` | In `pegel_test.go` den Bedarf nach einem Teilverbrauch prüfen |
| R-3 | LOW | Der Vertragstest nimmt eine Lücke aus fremdem Strom oder mit fremder Rate hin. Bei Blöcken prüft er beides. „GRENZE“ nennt die Lücke nicht (`AGENTS.md` §3.8) | `src/hexagon/model/modul/vertrag/operationen.go:290` | Dieselben fremden Orte wie bei Blöcken verwenden |
| R-4 | LOW | Die Zahl der Befunde ist nicht begrenzt. Gibt das Pegelmodul die Latenz um einen Frame zu klein an, wächst der Test über 2 GB und wird beendet, bevor er einen Befund ausgibt. Ohne Speichergrenze trifft das den ganzen Rechner. Mit den Vorgaben allein erscheinen zehn Befunde | `src/hexagon/model/modul/vertrag/treiber.go:152` | Je Operation nach einigen gleichartigen Befunden abbrechen oder nur zählen |
| R-5 | INFO | Dass der Puffer nicht wächst, hält kein Test (P-1). `TestGrenzen` prüft nur die Angabe | `src/hexagon/services/analyse/pegel/pegel_test.go:312` | Annehmen oder den belegten Speicher messen |

## Nicht geprüft

- `make gates` und `make lint` am neuen Stand
- Ausführung auf arm64 und Rechenzeit
- Welche Probe in R-4 den Speicher füllt. Der Abbruch durch die Speichergrenze ist im Systemprotokoll belegt
- Verhalten nach abgelehnter Lücke oder abgelehntem Abbruch. Der Vertrag regelt es nicht

## Vor dem Schließen zu tun

1. R-1 entfernen, R-2 bis R-4 beheben oder annehmen und „GRENZE“ ergänzen.
2. Ausgänge der zwei Risiken setzen, Register fortschreiben, §7 mit Lerneintrag füllen, DoD abhaken, `make gates`.
