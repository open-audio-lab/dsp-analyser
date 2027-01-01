# Review-Report: slice-pegel-lesebetrieb, Nachprüfung — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-lesebetrieb`, Commit `67a9091` (Diff `79deb3a..67a9091`), der F-1 bis F-11 aus
`2027-01-01-slice-pegel-lesebetrieb.md` und V-1 bis V-7 aus `2027-01-01-slice-pegel-lesebetrieb-verifikation.md`
beheben soll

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

- Slice-Plan `slice-pegel-lesebetrieb`, dazu `slice-pegel-wav` in `open/`, und die beiden oben genannten Reports
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
  [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [SPEC-026](../../spec/specification.md#spec-026--betriebsgrenzen),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) mit der
  Exitcode-Tabelle, [SPEC-123](../../spec/specification.md#7-festlegungen-der-harness-werkzeuge) und die
  [Fehler-Codes](../../spec/specification.md#4-fehler-codes-und-logging-felder)
- `AGENTS.md` §3, vor allem §3.7 und §3.8
- Beobachtungen `BEO-GES/pruefung-laesst-umwege-offen` und `BEO-GES/pruefung-sperrt-zulaessigen-code`

---

## Stand der früheren Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1 | teilweise | Beim fortlaufenden Lesen folgt nach einem Abbruch keine weitere Anforderung (P-1). Nach einem Rückstau kann noch eine ganze folgen, siehe N-1 |
| F-2 | behoben | Die Längengrenze endet `incomplete` mit SPEC-014, das passt zu SPEC-026, SPEC-052 und Exitcode 3. Scheitert dabei ein Modul, siehe N-2 |
| F-3 | behoben | Der Port nennt beide Fehlerarten beim Öffnen, der Vertragstest lässt beide zu. Er unterscheidet sie nicht, siehe N-3 |
| F-4 | behoben | Der Vertragstest meldet offene Dateien nach Schließen, Ausfall und abgelehntem Öffnen (P-3). Die Zählung liefert der Adapter, die „GRENZE“ nennt das |
| F-5 | behoben | Import nur hinter `!cgo`, nur hinter `!race` oder nur für arm64 und Testdateien ohne Test sind jetzt rot (P-4). Folgen siehe N-5 und N-6 |
| F-6 | behoben | Dateileser mit Puffern von 4 KiB bis 1 MiB bestehen. Die Grenze von 2 MiB steht im Kommentar, kein Test hält sie, siehe N-4 |
| F-7 | behoben | Wechselnde Kanalbezeichnungen sind ein Befund, der Port nennt die Regel |
| F-8 | behoben | PCM nach dem Laufende scheitert mit SPEC-086, vorher mit SPEC-011. `TestBetriebsart` hält beides |
| F-9, V-4 | behoben | Die fehlende Kopie und der Vergleich nur von Kanal 0 färben `make test` rot (P-2) |
| F-10 | behoben | SPEC-044 regelt den regulären Stop einer Aufnahme über die Quelle |
| F-11 | behoben | Der Webzugang gehört zu den geprüften Paketen, die Ausnahmeliste ist entfallen |
| V-1 | behoben | Ein Block ohne Frames ist ein Lesefehler, ein Test hält das |
| V-2 | behoben | Der Port verlangt eine zusammenhängende Lücke in einer Lesung |
| V-3 | behoben | Ende und Fehler werden dreimal verlangt, Bezeichnungen verglichen |
| V-5 | behoben | SPEC-044 bindet die Betriebsart beim Start wie der Code |
| V-6 | behoben | wie F-8 |
| V-7 | behoben | Die „GRENZE“ nennt die Dauer einer Leseanforderung |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | Rest von F-1: `lies` prüft den Abbruch vor der Zustellung des Ausstehenden, danach nicht mehr. Fall: Das Ziel meldet Rückstau, der Aufrufer ruft `Lies` erneut auf, und das Ziel braucht 50 ms für die Übernahme. Ein Abbruch in dieser Zeit verhindert die nächste Leseanforderung nicht. In zehn von zehn Läufen begann danach noch eine ganze, ihr Block zählt als verbraucht, und der Abbruch wartete bis zu 97 ms. SPEC-044 sagt seit diesem Commit ohne Ausnahme zu, dass keine weitere folgt, der Kommentar an `lies` ebenso. Es bleibt bei höchstens einer, Ergebnis und Position stimmen. | [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering), `AGENTS.md` §3.7 | `src/hexagon/services/steuerung/lesebetrieb.go:115` · „if a.abbruch.Load() {“, `spec/specification.md` · „eine weitere folgt nicht“ | ja — Probe P-1 | Zusage zur Nebenläufigkeit nicht gehalten |
| N-2 | LOW | Erreicht die Quelle ihre Längengrenze und scheitert ein Modul beim Teilstand, endet der Lauf `incomplete` mit SPEC-014. Dass das Modul gescheitert ist und seine angefangene Messung fehlt, steht weder in der Diagnose noch im Ergebnis. Beim Abbruch führt derselbe Modulfehler zu `failed` mit SPEC-122. SPEC-052 regelt das Zusammentreffen nicht. Vorher endete dieser Weg immer `failed`. `make test` bleibt grün, wenn das Ende hier auf `failed` wechselt, obwohl der Kommentar das Gegenteil zusagt. Nicht MEDIUM, weil das einzige Modul im Repo beim Teilstand nicht scheitert. | [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port), `AGENTS.md` §3.8 | `src/hexagon/services/steuerung/ausfuehrung.go:123` · „_ = a.sammle(a.teilstand)“ | ja — Proben P-1 und P-2 | Modulfehler ohne Meldung |
| N-3 | LOW | Der Vertragstest lässt bei jeder ungültigen Quelle beide Fehlerarten zu, der Port ordnet sie aber zu. Die Probe kann nicht angeben, welche sie erwartet, und die „GRENZE“ nennt das nicht. Fall: Ein WAV-Leser meldet für eine beschädigte Datei SPEC-011 oder für neun Kanäle SPEC-012. Beides besteht, die Exitcodes 1 und 2 sind dann vertauscht. | [Fehler-Codes](../../spec/specification.md#4-fehler-codes-und-logging-felder), `AGENTS.md` §3.8 | `src/hexagon/ports/driven/vertrag/quelle.go:192` · „ablehnung verlangt einen Eingabefehler oder Konfigurationsfehler“ | ja — Probe P-3 | Prüfung deckt weniger ab, als sie zusagt |
| N-4 | LOW | Dass eine Quelle 2 MiB vorauslesen darf, hält kein Test. Mit der früheren Länge von 20 000 Frames bleibt `make test` grün, und ein Leser mit 64 KiB Puffer würde wieder zu Unrecht gemeldet. Die Klasse war schon zweimal LOW. Nicht MEDIUM, weil ein solcher Rückfall keinen Fehler verdeckt, sondern beim ersten Adapter auffällt. | `AGENTS.md` §3.8 | `src/hexagon/ports/driven/vertrag/quelle.go:53` · „const vorausgelesenFrei = 1 << 20“ | ja — Probe P-2, `make test` bleibt grün | Test hält neue Zusage nur zum Teil |
| N-5 | LOW | `make race-check` kann für zulässigen Code nicht grün werden. SPEC-123 verlangt bei einem Import unter einer Baubedingung, dass das Paket als geprüft eingetragen ist. Das Skript meldet die Datei auch dann. Fall: `src/adapters/driven/speicher` steht in der Liste und erhält eine Datei für arm64 mit `sync`, der Lauf ist rot. Dasselbe gilt für ein Dateipaar für `cgo` und `!cgo`, auch ohne `sync`. Seit dem Wegfall der Ausnahmeliste hilft nur eine Änderung am Skript. Die Sensor-Seite nennt das Verhalten, heute gibt es keine solche Datei. | [SPEC-123](../../spec/specification.md#7-festlegungen-der-harness-werkzeuge), `BEO-GES/pruefung-sperrt-zulaessigen-code` | `tools/harness/race-check.sh` · „verwendet sync und entfaellt im Lauf“ | ja — Probe P-4 | Gate sperrt zulässigen Code |
| N-6 | INFO | Dateien, die der Lauf übergeht, liest nur eine Textsuche. Rot ist deshalb auch eine arm64-Datei, in der nur die Zeichenkette `"sync"` vorkommt, und eine Datei unter `testdata`. Grün bleibt der Import in der Schreibweise `"sy\x6ec"` in einer arm64-Datei. Die Sensor-Seite nennt diesen Umweg nicht. Mit Absicht schreibt das niemand. | `AGENTS.md` §3.8 | `tools/harness/race-check.sh` · „liest nur die Textsuche“ | ja — Probe P-4 | Prüfung deckt weniger ab, als sie zusagt |

## Belege

Die Proben liefen in einer Kopie von `67a9091` über `make test`, dort auf einzelne Pakete begrenzt, und über
`make race-check`. Die Kopie ist gelöscht.

- **P-1, Abbruch und Enden, mit Race Detector.** Je zehn Läufe, gezählt sind Anforderungen, die nach dem Aufruf von
  `BrichAb` beginnen.

  | Lage | höchstens je Lauf | Summe | längste Wartezeit |
  |---|---:|---:|---:|
  | Anforderung ohne Wartezeit | 2 | 9 | 0,2 ms |
  | Anforderung 20 µs | 0 | 0 | 1,7 ms |
  | Anforderung 5 ms | 0 | 0 | 5,2 ms |
  | Anforderung 50 ms | 0 | 0 | 14,3 ms |
  | Abbruch während der Zustellung nach Rückstau, Ziel und Anforderung je 50 ms | 1 | 10 | 97,3 ms |

  Die neun Anforderungen der ersten Zeile liegen zwischen der Zählmarke der Probe und der Anmeldung im Dienst.

  Dazu 3000 Zufallsläufe mit zwei gleichzeitigen Lesern, direkter Übergabe, `SetzeFort` und `Schliesse` nebenher,
  Rückstau bei jedem dritten Angebot, mit und ohne Längengrenze, jeder zweite mit Abbruch: 1721 `complete`, 860
  `incomplete`, 419 `cancelled`. Kein Datenrennen, keine Abweichung vom ungestörten Lauf, genau eine Freigabe je
  Quelle. Jede direkte Übergabe wurde ohne Verbrauch abgelehnt, vor dem Ende mit SPEC-011, danach mit SPEC-086.
- **P-2, Verstöße.** 16 Änderungen einzeln, 14 rot, zwei grün (N-2 und N-4). Rot sind etwa Abbruch ohne Anmeldung,
  Anmeldung erst mit der Sperre, Längengrenze als `failed`, vertauschte Reihenfolge bei der Übergabe, fehlende Kopie
  der Lückenmeldung, leerer Block und jede fehlende Zählung offener Ressourcen.
- **P-3, Vertragstest mit WAV-Leser.** Ein Leser für 16-Bit-WAV mit echten Dateien, der Ausfall kürzt die Datei.

  | Bauart | Befunde |
  |---|---|
  | Puffer 4 KiB, 64 KiB, 1 MiB | keine |
  | Puffer 4 MiB | „Lesefehler: Ende statt Fehler“, die Grenze steht im Kommentar |
  | schließt die Datei nie | „Lesefehler“ und „Freigabe“ |
  | Datei bleibt nach abgelehntem Öffnen offen | „Ablehnung“ |
  | vertauscht Kanalbezeichnungen je Block | „Inhalt“ und „Unabhängigkeit“, eine Zeile je Block |
  | SPEC-011 bei beschädigter Datei | keine (N-3) |
  | SPEC-012 bei neun Kanälen | keine (N-3) |

  Alle neun Durchgänge zusammen dauern 0,4 s. Für `slice-pegel-wav` ist der Vertragstest brauchbar.
- **P-4, Gate für Datenrennen.** `make race-check` ist auf dem Stand grün, der Webzugang braucht dabei 10 s. Die Liste
  ist rot bei einem neuen Paket mit `sync`, auch nur hinter `!cgo`, `!race` oder für arm64, und bei Testdateien ohne
  Test. Ein Test, der sich überspringt, bleibt grün, das nennt die Sensor-Seite. Übrige Fälle stehen in N-5 und N-6.
- **P-5, Zeitverhalten der Tests, gelesen.** `TestAbbruchBeimLesen` setzt voraus, dass der Abbruch binnen 300 ms
  verlangt ist. Steht der Rechner länger, wird richtiger Code rot. In den Läufen kam das nicht vor.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/services/steuerung` | geprüft, ohne weiteren Befund als N-1 und N-2: Abbruch, Rückstau, Ende der Quelle und direkte Übergabe wirken sonst richtig zusammen |
| `src/hexagon/model/audio` | geprüft, ohne Befund: Längengrenze mit Code SPEC-014, leerer Block abgelehnt |
| `src/hexagon/ports/driven` | geprüft, ohne Befund |
| `src/hexagon/ports/driven/vertrag` | geprüft, ohne weiteren Befund als N-3 und N-4 |
| `src/hexagon/ports/driving` | geprüft, ohne Befund: Reihenfolge und Art der Fehler stimmen mit dem Code |
| `src/bootstrap/full` | geprüft, ohne Befund: nur an die neue Form der Probe angepasst |
| `tools/harness`, `harness/sensors` | geprüft, ohne weiteren Befund als N-5 und N-6 |
| `spec/specification.md` | geprüft, ohne weiteren Befund als N-1, N-2 und N-5: Exitcode-Tabelle und Fehler-Codes passen zur Längengrenze, keine `ARC-*`-Kennung in der Änderung |
| `docs/plan/planning` | geprüft, ohne Befund: §3 nennt die zusätzlichen Pfade |
| Kommentare nach `AGENTS.md` §3.7 | geprüft, ohne weiteren Befund als N-1: keine verworfene Alternative, kein abwesender Text |

**Nicht geprüft:** `make gates` (laut Auftrag auf `67a9091` grün, nicht wiederholt), arm64, Formate mit 24 und 32 Bit
am Vertragstest, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 4 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Zusage zur Nebenläufigkeit nicht gehalten · Modulfehler ohne Meldung · Prüfung deckt
weniger ab, als sie zusagt · Test hält neue Zusage nur zum Teil · Gate sperrt zulässigen Code

„Zusage zur Nebenläufigkeit nicht gehalten“, „Prüfung deckt weniger ab, als sie zusagt“ und „Test hält neue Zusage nur
zum Teil“ traten schon im ersten Review zu diesem Slice auf, die letzte auch in denen zu `slice-pegel-lauf`.

## Verdikt

**Merge-blockierend:** ja, wegen N-1. Von den früheren Befunden ist nur F-1 nicht ganz behoben. Ein falsches
Messergebnis oder eine nicht freigegebene Quelle fand sich nicht.

**Übergabe:** Findings gehen an den Implementer, N-2 und N-5 zusätzlich als offene Fragen zur Spezifikation an den
Planner. Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ersetzt keine Verifikation gegen die DoD.
