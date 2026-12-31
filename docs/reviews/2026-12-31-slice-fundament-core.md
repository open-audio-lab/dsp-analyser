# Review-Report: slice-fundament-core — 2026-12-31

**Review-Art:** Code — gegen Plan, Entscheidungen, harte Regeln und Konventionen, dazu eine Erprobung der neuen
Prüfungen mit Umgehungsversuchen.

**Gegenstand:** `slice-fundament-core`, Diff `22dc56e..c1b1faf`

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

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

- Plan `slice-fundament-core`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-RB-01](../../spec/lastenheft.md#lh-rb-01--programmiersprache),
  [LH-RB-04](../../spec/lastenheft.md#lh-rb-04--build-varianten)
- SPEC-011, SPEC-015, SPEC-017, SPEC-022, SPEC-052, SPEC-116
- `AGENTS.md` (Hard Rules)
- Beobachtung `BEO-GES/pruefung-laesst-umwege-offen`, Reports zu `slice-fundament-importregeln` und
  `slice-fundament-linter`
- Quelltext von Go 1.27.5, soweit er Direktiven auswertet und Prozesse startet

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| R-1 | MEDIUM | Die Direktive `//go:cgo_import_dynamic _ _ "lib.so"` bindet eine native Bibliothek ohne CGO, Assembler oder Systemaufruf ein. Alle Gates bleiben grün. Der Lader führt beim Programmstart Code der Bibliothek aus, in der Probe einen Kindprozess. Die Sensor-Seite sagt das Gegenteil zu | [LH-RB-04](../../spec/lastenheft.md#lh-rb-04--build-varianten), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), SPEC-116 | `harness/sensors/core-check.md` · „Geprüft ist, dass Core keinen Prozess startet und keine“ und `src/bootstrap/coreumfang_test.go` · „"//go:linkname"“ | ja; Fälle 2 und 3 | Prüfumfang kleiner als zugesagt |
| R-2 | MEDIUM | Als Adapter zählt nur ein Paket unter `src/adapters/`. Ein Webserver und ein Gerätezugriff in einem neuen Paket unter `src/bootstrap/core/` brauchen keine Zeile in der Erlaubnisliste, alle Gates bleiben grün. Der Gate-Index sagt zu, Core erreiche nur gelistete Pakete. Diese Grenze steht nirgends | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) „bis zur ausdrücklichen Aufnahme Full“, [LH-RB-04](../../spec/lastenheft.md#lh-rb-04--build-varianten) | `harness/README.md` · „Core erreicht nur Pakete der Erlaubnisliste und startet keine Prozesse“ und `src/bootstrap/coreumfang_test.go` · „strings.HasPrefix(pfad+"/", "src/adapters/")“ | ja; Fall 4 | Prüfumfang kleiner als zugesagt |
| R-3 | LOW | Der Test zum Startprogramm wertet nur amd64 ohne CGO aus. Eine Datei `x_arm64.go`, die den CLI-Adapter direkt importiert, bleibt grün, dieselbe Datei ohne Endung wird gemeldet | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) „importiert genau die Verdrahtung seiner Variante“ und „je Zielplattform“ | `src/bootstrap/coreumfang_test.go` · „verlangt, dass das Startprogramm nur seine Verdrahtung importiert“ | ja; Fälle 5 und 6 | Prüfumfang kleiner als zugesagt |
| R-4 | LOW | Für drei genannte Befundarten fehlt die zugesagte Gegenprobe: nicht erreichte Zeile der Erlaubnisliste, unvollständige Typen, C-Quellen. Schaltet man diese Prüfungen im Testcode ab, bleibt `make test` grün | Maintainability | `harness/sensors/core-check.md` · „legt je Befundart ein kleines Modul an und“ | ja; Fall 7 | Aussage widerspricht Verhalten |
| R-5 | LOW | Rohe Systemaufrufe soll das Review bei jeder Aufnahme in die Erlaubnisliste prüfen. Pakete unter `src/hexagon` und `src/bootstrap/core` werden nie aufgenommen, ebenso wenig spätere Änderungen eines gelisteten Adapters oder Moduls. Für sie nennt die Seite keine Prüfung. Der Wortlaut stammt aus der ADR | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) „bei jeder Aufnahme in die Erlaubnisliste“ | `harness/sensors/core-check.md` · „Review bei jeder Aufnahme in die Erlaubnisliste“ | ja; Fall 8 | Prüfumfang kleiner als zugesagt |
| R-6 | LOW | Der Kommentar sagt ein Ergebnis unabhängig von der Umgebung zu. `GOAMD64` des Aufrufers wirkt weiter: Derselbe Stand ist ohne die Variable grün und mit `GOAMD64=v3` rot | `AGENTS.md` §3.7 | `src/bootstrap/coreumfang_test.go` · „damit das Ergebnis nicht von der Umgebung“ | ja; Fall 9 | Aussage widerspricht Verhalten |
| R-7 | LOW | Nach SPEC-022 gibt `help` als erstes Argument das Angebot aus und endet mit 0. Das Programm lehnt `help x` mit SPEC-011 und Exitcode 2 ab. Der Fall steht nur im Test | SPEC-022 | `spec/specification.md` · „geben an dieser Stelle die Variante und ihre“ und `src/adapters/driving/cli/cli.go` · „unzulässiges Argument %q nach %s“ | ja; Fall 10 | Aussage widerspricht Verhalten |
| R-8 | INFO | Maschinencode in einem mit `syscall.Mmap` ausführbar eingeblendeten Speicher läuft bei grünen Gates. Die Grenze nennt nur rohe Systemaufrufe und Assembler | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) | `harness/sensors/core-check.md` · „Rohe Systemaufrufe und Assembler.“ | ja; Fall 11 | Prüfumfang kleiner als zugesagt |
| R-9 | INFO | `make test` braucht auf einem Host mit 20 Kernen jetzt 2,2 bis 2,4 GiB Speicher, vor dem Commit 45 MiB. Die Gegenproben prüfen die Typen der Standardbibliothek je Fall und Lauf neu. Drei gleichzeitige Läufe überschritten eine gemeinsame Grenze von 4 GiB | Maintainability | `src/bootstrap/coregegenprobe_test.go` · „gruppe.Go(func() {“ | ja; Fall 12 | Ressourcenbedarf eines Gates |
| R-10 | INFO | Mit geschlossener Standardausgabe (`help >&-`) endet das Programm mit 0, obwohl die Ausgabe verloren geht. Die Go-Laufzeit öffnet dafür `/dev/null`. Ein volles Ziel und eine geschlossene Pipe enden ungleich 0 | SPEC-052 | `src/adapters/driving/cli/cli.go` · „io.WriteString(aus, text.String())“ | ja; Fall 10 | Fehler als Erfolg gewertet |

R-1 und R-2 stehen nicht als HIGH, weil der Test die in [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md)
aufgezählten Merkmale umsetzt. Falsch ist die weiter gehende Zusage.

### Fehlerszenario

| ID | Szenario |
|---|---|
| R-1 | Ein aufgenommenes Modul lädt eine native Bibliothek über die Direktive, wie es Module ohne CGO tun. Core gilt als frei von nativem Code, startet aber auf einem Rechner ohne diese Bibliothek nicht oder führt deren Code aus |
| R-2 | Ein Slice legt Server oder Gerätezugriff neben die Verdrahtung. Funktionen von Full landen in Core, und die Liste, an der das Review hängt, ändert sich nicht |
| R-3 | Das Startprogramm für arm64 umgeht die Verdrahtung, etwa mit eigener Befehlsliste. Beide Plattformen verhalten sich verschieden |
| R-4 | Eine spätere Änderung am Testcode schaltet eine dieser Prüfungen ab. Kein Lauf meldet das |
| R-5 | Ein Dienst ruft `execve` über `syscall.RawSyscall` auf. Kein Gate meldet es, und kein Prüfanlass weist das Review darauf hin |
| R-6 | Zwei Rechner liefern für denselben Commit verschiedene Ergebnisse. Der Kommentar lenkt von der Ursache ab |
| R-7 | Wer nach der Spezifikation prüft, erwartet Exitcode 0 und meldet einen Fehler im Programm |

## Erprobung

Kopien von `c1b1faf` außerhalb des Arbeitsbaums, linux/amd64, 20 Kerne, GNU Make 4.3, Go 1.27.5. Wenn nichts anderes
steht, liefen `make test core-check arch-check lint`. `make` meldet Fehler eines Rezepts mit Exitcode 2.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make gates` und `make -j8 gates` | je 0, der Arbeitsbaum bleibt sauber |
| 2 | Datei in `src/bootstrap/core` mit `//go:cgo_import_dynamic _ _ "libm.so.6"` | **0**. Beide Programme unter `bin/core` tragen `NEEDED libm.so.6`, ohne die Datei sind sie statisch |
| 3 | Wie 2 mit eigener Bibliothek, deren Konstruktor eine Shell startet, über `LD_LIBRARY_PATH` gefunden | **0**. Der Aufruf `dsp-analyser help` gibt vor der Hilfe die Zeile des Kindprozesses aus |
| 4 | Neues Paket `src/bootstrap/core/netz` mit `net/http`-Server und `os.Open` auf ein Aufnahmegerät, als Befehl von Core angeboten | **0** |
| 5 | `x_arm64.go` im Startprogramm importiert den CLI-Adapter | **0** |
| 6 | Wie 5 als `x.go` | 2, `Importe von … Soll … Ist …` |
| 7 | Je eine Kopie: Prüfung auf nicht erreichte Zeilen aus, Typfehler verworfen, native Dateien nur noch CGO und vorübersetzte Objekte | je **0**. Ohne den Vergleich im Test zum Startprogramm ebenfalls 0, dafür sagt die Seite keine Gegenprobe zu |
| 8 | `syscall.RawSyscall` mit `SYS_EXECVE` in `src/hexagon/model`, von Core erreicht | **0**, als Grenze genannt |
| 9 | Datei mit `//go:build amd64.v3` und `os.StartProcess`, `make test` ohne und mit `GOAMD64=v3` | **0**, dann 2 |
| 10 | Programm aus Fall 1: `help x`, kein Befehl, unbekannter Befehl, `help >&-`, `help` in eine geschlossene Pipe | 2, 2, 2, **0**, 141 |
| 11 | Ein einzelnes `RET` in ausführbar eingeblendetem Speicher, als Funktion aufgerufen | **0**, der Code läuft |
| 12 | Speicherspitze von `make test` allein, vor und nach dem Commit | 45 MiB, danach 2249 und 2396 MiB |

Eine Textsuche in der Standardbibliothek fand für Linux außerhalb von `os`, `os/exec`, `syscall` und
`internal/testenv` keinen weiteren Aufruf der vier verbotenen Funktionen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/cli` | Befehlswahl, Ströme, Codes und Exitcodes stimmen mit SPEC-011, SPEC-015, SPEC-017 und SPEC-052 überein, Steuerzeichen sind maskiert. Befunde R-7 und R-10 |
| `src/bootstrap/core` | Ort, Name und Aufgabe entsprechen [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) und [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), ohne Befund |
| `src/bootstrap` | Verbotene Funktionen auch umbenannt, mit Punktimport und als Wert erkannt, Läufe je Plattform mit und ohne CGO vorhanden. Befunde R-1 bis R-4, R-6 und R-9 |
| `tools/harness/core-check.sh`, `repo.mk`, `.gitignore` | Reihenfolge, Einzelaufruf und `-j` ohne Befund |
| `harness/` | Aufbau der Sensor-Seite und Gate-Reihenfolge ohne Befund. Befunde R-1, R-2, R-4 und R-5 |
| `README.md`, `README.de.md` | Ist-Stand, Aufrufe und Gate-Liste treffen zu, ohne Befund |
| `spec/` | Kein Abwärtsverweis, Historie ergänzt. SPEC-116 Befund R-1, SPEC-022 Befund R-7 |
| Harte Regeln | Keine Suppression, keine gelockerte Schwelle, Kommentare bis auf R-6 ohne Befund |

Nicht geprüft: Ausführung auf linux/arm64, ein Host ohne C-Compiler, andere Make-Versionen als 4.3, echte fremde Module
aus dem Netz, Reproduzierbarkeit der gebauten Programme. Die Erfüllung der DoD prüft der Verifier.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 5 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Prüfumfang kleiner als zugesagt · Aussage widerspricht Verhalten ·
Ressourcenbedarf eines Gates · Fehler als Erfolg gewertet

„Prüfumfang kleiner als zugesagt“ tritt nach `slice-fundament-importregeln` und `slice-fundament-linter` im dritten
Slice auf. Damit greift die Pflege-Regel des Reviewer-Skills für `BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** ja, wegen R-1 und R-2.

**Übergabe:** Alle Findings gehen an den Implementer. Soll der Prüfanlass aus R-5 über den Wortlaut der ADR hinausgehen,
geht er vorher an den Architect. Nach der Behebung folgt ein zweites Review, dann der Verifier. Die Finding-Klassen
gehen in die Slice-Closure §7. Der Report ist ein Lauf-Beleg und ersetzt keine Verifikation gegen die DoD.
