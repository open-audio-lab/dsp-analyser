# Review-Report: slice-pegel-lesebetrieb und make race-check — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** Diff `2b24ec5..807e6d1` mit zwei Teilen: Gate `make race-check` (`088a135`) und
`slice-pegel-lesebetrieb` (Spezifikation `973e962`, Plan `ec47d9e` und `70da43c`, Code `807e6d1`)

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-01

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

**Eingangs-Kontext** (die Verträge, gegen die geprüft wurde — ohne
diese Liste ist der Lauf nicht reproduzierbar):

- Slice-Plan `slice-pegel-lesebetrieb`, dazu `slice-pegel-wav` in `open/`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-FA-01](../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren),
  [LH-FA-02](../../spec/lastenheft.md#lh-fa-02--fortlaufende-audiodaten-analysieren) mit den Abschnitten LH-FA-01.a und
  LH-FA-02.a der Spezifikation, [LH-FA-10](../../spec/lastenheft.md#lh-fa-10--live-audioaufnahme),
  [LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag),
  [LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit)
- [SPEC-026](../../spec/specification.md#spec-026--betriebsgrenzen),
  [SPEC-030](../../spec/specification.md#spec-030--auftragsgrenzen-und-ablauf),
  [SPEC-037](../../spec/specification.md#spec-037--pcm-freigabe-und-modulzustände),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-046](../../spec/specification.md#spec-046--zeitauflösung-medien-und-zustandsgrenzen),
  [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
  [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
  [SPEC-123](../../spec/specification.md#7-festlegungen-der-harness-werkzeuge) und die
  [Fehler-Codes](../../spec/specification.md#4-fehler-codes-und-logging-felder)
- Architektur §1, §2, §4 und §5 mit ARC-003, ARC-004, ARC-005 und ARC-013
- `AGENTS.md` §3
- Beobachtungen `BEO-GES/datenrennen-ungeprueft`, `BEO-GES/pruefung-laesst-umwege-offen` und
  `BEO-GES/pruefung-sperrt-zulaessigen-code`
- Reports zu `slice-pegel-lauf`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Nach einem Abbruch fordert der Dienst weiter Blöcke an. Die Schleife nimmt die Sperre sofort wieder, bevor der wartende Abbruch sie erhält. Fall: Dauert eine Leseanforderung 50 ms, beginnt nach dem Abbruch in jedem von zehn Läufen noch eine ganze weitere. Ohne Wartezeit in der Quelle waren es bis zu 3286. Der Kommentar sagt zu, dass der Abbruch vor der nächsten Anforderung wirkt, und der Port, dass er nur auf den laufenden Aufruf wartet. SPEC-052 verlangt, das Einlesen zu stoppen. Der Testkommentar „eine dritte Anforderung folgt nicht“ ist ungeprüft, der Test zählt die Anforderungen nach dem Abbruch nicht. Ergebnis und Position bleiben richtig. | [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port), Plan §2, `AGENTS.md` §3.7 | `src/hexagon/services/steuerung/lesebetrieb.go:104` · „Zwischen zwei Aufrufen ist die Sperre frei“, `src/hexagon/ports/driven/quelle.go:29` · „Ein Abbruch wartet auf den laufenden Aufruf“, `src/hexagon/services/steuerung/lesebetrieb_test.go:219` | ja — Probe P-1 | Zusage zur Nebenläufigkeit nicht gehalten |
| F-2 | MEDIUM | Eine Grenze, die die Quelle im Lauf erreicht, hat zwei Enden. Nach SPEC-026 endet der Auftrag bei mehr als 4 GiB unbekannter Länge mit SPEC-014, und SPEC-052 ordnet diesem Code den unvollständigen Abschluss und Exitcode 3 zu. Die neue Regel macht aus jedem Fehler der Quelle `failed` und übernimmt den Code der Ursache. Fall: PCM über die Standardeingabe überschreitet 4 GiB, das Ergebnis trägt `failed` mit `technical_error`, die Diagnose SPEC-014. Der Port kennt kein eigenes Ende durch eine Grenze, und ein Test hält `failed` mit SPEC-014 fest. | [SPEC-026](../../spec/specification.md#spec-026--betriebsgrenzen), [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) | `spec/specification.md:10335` · „Meldet die Quelle im Lesebetrieb einen technischen Fehler“, `src/hexagon/services/steuerung/lesebetrieb_test.go:375` · „Ursache mit Code“ | ja — der vorhandene Test belegt das Verhalten | Zwei Stellen der Spezifikation uneinig über Inhalt |
| F-3 | MEDIUM | Der Port lässt beim Öffnen nur `audio.Eingabefehler` zu, also SPEC-012. Für eine vor dem Start erkannte Grenzüberschreitung nennt die Spezifikation SPEC-011. Fall: Der folgende WAV-Leser erkennt beim Öffnen eine Datei über 4 GiB nach SPEC-026. Meldet er SPEC-011, verletzt er den Port, und der Vertragstest meldet ihn, sobald die Probe diesen Fall nennt. Meldet er SPEC-012, ergibt das Exitcode 1 statt 2. | [Fehler-Codes](../../spec/specification.md#4-fehler-codes-und-logging-felder), [SPEC-026](../../spec/specification.md#spec-026--betriebsgrenzen) | `src/hexagon/ports/driven/quelle.go:11` · „Eine Ablehnung ist ein audio.Eingabefehler“, `src/hexagon/ports/driving/lauf.go` · „Fehler sind audio.Eingabefehler zur Quelle“ | ja — Probe P-3 | Vertragstest sperrt zulässige Implementierung |
| F-4 | MEDIUM | Der Fall „Freigabe“ prüft nur, dass `Lies` nach `Schliesse` scheitert. Eine Quelle, die nichts freigibt, besteht den Test, und die „GRENZE“ nennt das nicht. Auch eine Datei, die nach abgelehntem Öffnen offen bleibt, fällt nicht auf. Fall: Ein Leser merkt sich nur das Schließen. Der Vertragstest ist grün, neun Dateien bleiben offen, und in einer langen Websitzung wächst ihre Zahl mit jedem Auftrag. | `AGENTS.md` §3.8, [SPEC-037](../../spec/specification.md#spec-037--pcm-freigabe-und-modulzustände), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) | `src/hexagon/ports/driven/vertrag/quelle.go:239` · „freigabe schließt mitten im Lesen“, dort auch Zeile 59 · „GRENZE: Die längste Quelle“ | ja — Probe P-3 | Prüfung deckt weniger ab, als sie zusagt |
| F-5 | MEDIUM | `make race-check` sagt zu, jedes Paket mit `sync` zu melden, sieht aber nur Dateien, die mit CGO und `race` auf der Plattform des Hosts gebaut werden. Steht der einzige Import hinter `!cgo`, `!race` oder in einer Datei für arm64, bleibt das Gate grün. Fall: Core entsteht ohne CGO. Ein neues Paket sperrt in seiner Fassung für `!cgo` über `sync` und wird nie eingeordnet. Ebenso grün bleibt ein geprüftes Paket, dessen Testdateien keinen Test enthalten, obwohl die Sensor-Seite ein Paket ohne Tests als Befund nennt. Beide Umwege fehlen unter „Grenze“. | `AGENTS.md` §3.8, [SPEC-123](../../spec/specification.md#7-festlegungen-der-harness-werkzeuge) | `tools/harness/race-check.sh:4` · „Jedes Paket des eigenen Moduls“, `harness/sensors/race-check.md:21` · „ein geprüftes Paket ohne Tests“ | ja — Probe P-4 | Prüfung deckt weniger ab, als sie zusagt |
| F-6 | LOW | Der Fall „Lesefehler“ meldet zulässige Quellen, die vorauslesen. Der Port erlaubt das, und die Probe darf Frames im Speicher noch liefern. Die Testquelle umfasst aber nur 40 000 Byte. Ein Dateileser mit 64 KiB Puffer hat sie nach der ersten Anforderung ganz im Speicher und endet richtig mit dem Ende, der Test meldet „Ende statt Fehler“. Nicht MEDIUM, weil der Adapter den Ausfall selbst auslöst und dafür einen kleineren Puffer wählen kann. | `AGENTS.md` §3.8, `BEO-GES/pruefung-sperrt-zulaessigen-code` | `src/hexagon/ports/driven/vertrag/quelle.go:230` · „Ende statt Fehler“, dort auch Zeile 43 · „Ausfall lässt geöffnete Quellen“ | ja — Probe P-3 | Vertragstest sperrt zulässige Implementierung |
| F-7 | LOW | Wechseln die Kanalbezeichnungen von Block zu Block, meldet das niemand. Der Vertragstest vergleicht Samples nur über den Index, seine „GRENZE“ nennt die Bezeichnungen nicht, und die Zeitachse prüft nur die Kanalzahl. LH-FA-27 verlangt eine richtige Kanalzuordnung. Ohne Wirkung auf heutige Ergebnisse, weil sie nur den Index führen. | [LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag), `AGENTS.md` §3.8 | `src/hexagon/ports/driven/vertrag/quelle.go:414` · „Anhaengen(nil, block, k, 0, block.Frames())“ | ja — Probe P-3 | Prüfung deckt weniger ab, als sie zusagt |
| F-8 | LOW | PCM an einen beendeten Lauf aus einer Quelle scheitert mit SPEC-011. Die Tabelle in SPEC-052 nennt für weitere PCM im terminalen Zustand ohne Einschränkung SPEC-086, der Absatz zum Laufende ebenso. SPEC-044 nennt SPEC-011 nur für gleichzeitige Einspeisung. Der Block wird in beiden Fällen ohne Verbrauch zurückgewiesen, es unterscheiden sich nur Code und Exitcode. | [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering), [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) | `src/hexagon/services/steuerung/ausfuehrung.go:49` · „Frames kommen aus einer Quelle“, `spec/specification.md:10321` · „Terminaler Zustand, weitere PCM-Übergabe“ | ja — der vorhandene Test `TestBetriebsart` belegt das Verhalten | Zwei Stellen der Spezifikation uneinig über Inhalt |
| F-9 | LOW | Dass die Steuerung Ausgaben eines Moduls zu einer Lücke kopiert, hält kein Test. Ohne die Kopie bleibt `make test` für die Pakete grün. Ein Modul, das seinen Speicher wiederverwendet, änderte dann eine bei Rückstau zurückgehaltene Lückenmeldung. Der vorliegende Code ist richtig. | `AGENTS.md` §3.8 | `src/hexagon/services/steuerung/messung.go:46` · „eigene kopiert Ausgaben“ | ja — Probe P-5 | Test hält neue Zusage nur zum Teil |
| F-10 | INFO | Nur die Quelle bestimmt das reguläre Ende. Eine Aufnahme nach LH-FA-10 stoppt aber der Nutzer, und die Spezifikation trennt diesen regulären Stop vom Geräteverlust. Dem Dienst bleibt dafür nur der Abbruch mit `cancelled`. Der Plan nimmt Livequellen aus, die neue Regel in SPEC-044 gilt für alle Quellen. Zuständig ist der Planner. | [LH-FA-10](../../spec/lastenheft.md#lh-fa-10--live-audioaufnahme), [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering) | `spec/specification.md:10099` · „Nur die Quelle bestimmt das reguläre Ende“ | nein — gelesen | Regel ohne späteren Anwendungsfall |
| F-11 | INFO | Die Ausnahme für den Webzugang begründet das Skript damit, dass der Mutex kein Messergebnis schützt. Er schützt Startcode und Sitzungstoken, also den Zugang. Die Tests des Pakets bestehen unter dem Race Detector und dauern rund 10 s. | [SPEC-123](../../spec/specification.md#7-festlegungen-der-harness-werkzeuge) | `tools/harness/race-check.sh:20` · „Die Sitzung schuetzt mit einem Mutex“ | ja — Probe P-4 | Ausnahme mit schwacher Begründung |

## Ergänzungen der Spezifikation

Code und neue Absätze in SPEC-044 und SPEC-052 stimmen überein: Ablauf, Länge mit Lücken, Lesefehler, Anschluss,
Code der Ursache und Freigabe. Zu Verbindungsfehlern nach SPEC-046, Verlust unbekannter Dauer nach SPEC-030 und
Decoderfehlern nach SPEC-067 passt die Regel. Auch Kontrollfall 01 mit drei verwaisten Bytes lässt sich am Port
abbilden: 1024 Frames, danach ein Fehler. Offen sind F-2, F-3, F-8 und F-10.

## Belege

Die Proben liefen in einer Kopie von `807e6d1` über `make test`, dort auf einzelne Pakete begrenzt, und über
`make race-check`. Die Kopie ist gelöscht.

- **P-1, Abbruch.** Je zehn Läufe mit einer endlosen Quelle. Gezählt sind Anforderungen, die nach dem Aufruf von
  `BrichAb` beginnen.

  | Dauer einer Anforderung | höchstens je Lauf | Summe | längste Wartezeit |
  |---|---:|---:|---:|
  | 0 | 3286 | 12 768 | 7,5 ms |
  | 20 µs | 3 | 21 | 3,4 ms |
  | 5 ms | 1 | 10 | 10,4 ms |
  | 50 ms | 1 | 10 | 84,7 ms |

- **P-2, Zufallsvergleich.** 3000 Inhalte mit Lücken, zwei Pegelmodulen, zufälligen Blöcken und Rückstau. Die Quelle
  überschreibt ihren Puffer bei jedem `Lies` und `Schliesse` mit NaN. Die Ergebnisse gleichen dem ungestörten Lauf, auch
  die endgültigen Messungen vor einem Abbruch. Jede Quelle wurde genau einmal freigegeben, kein `Lies` danach.
- **P-3, Vertragstest mit Dateileser.** Ein Leser für 16-Bit-Dateien in der Art von `slice-pegel-wav`, der Ausfall
  kürzt die Datei.

  | Bauart | Befunde |
  |---|---|
  | Puffer 4 KiB | keine |
  | Puffer 64 KiB | „Lesefehler: Ende statt Fehler“ |
  | schließt die Datei nie | keine, neun Dateien offen |
  | vertauscht Kanalbezeichnungen je Block | keine |
  | lehnt beim Öffnen mit SPEC-011 ab | „Ablehnung: Soll Eingabefehler“ |

- **P-4, Gate für Datenrennen.** Rot: `Lies` ohne Sperre (17 Meldungen), dasselbe mit abschaltendem `GORACE` des
  Aufrufers, neues Paket mit `sync`, auch mit Importname. Grün: Import nur hinter `!race`, nur hinter `!cgo`, nur für
  arm64, geprüftes Paket mit Testdateien ohne Test. Mit dem Webzugang in der Liste der geprüften Pakete bleibt es grün.
- **P-5, Verstöße in der Steuerung.** 15 Änderungen einzeln, 13 rot. Grün sind die fehlende Kopie aus F-9 und eine
  Freigabe erst nach dem ersten Zustellversuch des Abschlusses, die kein Aufrufer unterscheiden kann. Rot sind etwa
  ungeprüfte Länge und Lesung, beide Betriebsarten, Bedarf nach einer Lücke, zweite und fehlende Freigabe, fehlende
  Sperren und ein Abbruch, der auf das ganze Lesen wartet.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/ports/driven` | geprüft, ohne weiteren Befund als F-1 und F-3: kleine Schnittstelle, Länge darf fehlen, kein Bezug auf WAV |
| `src/hexagon/ports/driven/vertrag` | geprüft, ohne weiteren Befund als F-3, F-4, F-6 und F-7: Blocklänge, erste Position und fehlende Länge sind frei |
| `src/hexagon/ports/driving` | geprüft, ohne weiteren Befund als F-3 |
| `src/hexagon/services/steuerung` | geprüft, ohne weiteren Befund als F-1, F-8 und F-9: Freigabe bei Ablehnung, Ende, Abbruch, Lesefehler, Modulfehler, Grenze und Zielausfall, kein Zugriff auf Samples nach Ablauf des Blocks |
| `src/hexagon/services/zeit` | geprüft, ohne Befund: Position bleibt bei abgelehnter Lücke |
| `src/hexagon/model` | geprüft, ohne Befund: Lesung mit genau einer Angabe, Ursache nicht in der Fehlerkette |
| `src/bootstrap/full` | geprüft, ohne Befund: nur ein Test, Vertragsprobe aus SPEC-044 mit Sollwerten der direkten Übergabe |
| `tools/harness`, `repo.mk` | geprüft, ohne weiteren Befund als F-5 und F-11: Umgebungsprüfung davor, `gcc` im Inventar |
| `harness`, `README.md`, `README.de.md` | geprüft, ohne weiteren Befund als F-5: Gate in Index und beiden Fassungen genannt |
| `spec/specification.md` | geprüft, ohne weiteren Befund als F-2, F-8 und F-10: SPEC-123 nur einmal vergeben, keine `ARC-*`-Kennung in der Änderung |
| `spec/architecture.md` | gelesen, nicht geändert: ARC-004 darf Planung und Driven Port für Audio verwenden |
| `docs/plan/planning` | geprüft, ohne Befund: reine Verschiebungen als eigene Commits, Zustandsfelder ohne Chronik |

**Nicht geprüft:** `make gates` (laut Auftrag auf `807e6d1` grün, nicht wiederholt), arm64, Verstöße in
`src/bootstrap/full`, Laufzeit bei acht Kanälen, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 5 |
| LOW | 4 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Zusage zur Nebenläufigkeit nicht gehalten · Zwei Stellen der Spezifikation uneinig
über Inhalt · Vertragstest sperrt zulässige Implementierung · Prüfung deckt weniger ab, als sie zusagt · Test hält neue
Zusage nur zum Teil · Regel ohne späteren Anwendungsfall · Ausnahme mit schwacher Begründung

„Zwei Stellen der Spezifikation uneinig über Inhalt“ und „Test hält neue Zusage nur zum Teil“ traten schon in den
Reviews zu `slice-pegel-lauf` auf. F-4, F-5 und F-7 gehören zu `BEO-GES/pruefung-laesst-umwege-offen`, F-3 und F-6 zu
`BEO-GES/pruefung-sperrt-zulaessigen-code`.

## Verdikt

**Merge-blockierend:** ja, wegen F-1 bis F-5. Ein falsches Messergebnis oder eine nicht freigegebene Quelle im Dienst
fand sich nicht.

**Übergabe:** Findings gehen an den Implementer, F-2, F-3, F-8 und F-10 zusätzlich als offene Fragen zur Spezifikation
an den Planner. Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ersetzt keine Verifikation gegen die DoD.
