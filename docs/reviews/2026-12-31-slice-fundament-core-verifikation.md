# Verifikationsbericht: slice-fundament-core — 2026-12-31

**Gegenstand:** `slice-fundament-core`, Commit `c1b1faf` auf `main`, Diff `22dc56e..c1b1faf`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-RB-01](../../spec/lastenheft.md#lh-rb-01--programmiersprache),
[LH-RB-04](../../spec/lastenheft.md#lh-rb-04--build-varianten),
[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), SPEC-011, SPEC-015, SPEC-022, SPEC-052 und SPEC-116,
`v7.2.0` · `regelwerk/modul-11-verification.md`

**Umgebung:** Kopien von `c1b1faf` und `22dc56e` außerhalb des Arbeitsbaums, linux/amd64, Go 1.27.5. Go lief nur über
`make`. Ströme und Exitcodes sind am gebauten Programm in der Shell gemessen, nicht über die Tests des Slice.

## Ergebnis

Die drei Liefer-Punkte und das Doku-Update sind erfüllt, die drei Zeilen der Fitness-Function-Tabelle aus
[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) greifen am echten Code. Es bleiben vier Befunde, keiner
widerlegt einen Punkt der DoD. F-1 bis F-3 sind klein und vor dem Schließen zu beheben oder zu entscheiden.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| Startprogramm am Ort der ADR, nur Verdrahtung und CLI-Adapter, Bau und Tests mit `CGO_ENABLED=0`, unbekannter Befehl mit Diagnose und Exitcode 2 | erfüllt | V-1 bis V-7. `main.go` ruft nur die Verdrahtung auf, diese nur den CLI-Adapter. Zum Rand siehe F-1 und F-3 |
| `go list -deps` gegen die Erlaubnisliste, je Zielplattform mit und ohne CGO. Adapter, Fremdmodul und CGO-Datei werden gemeldet | erfüllt | V-8 bis V-13, V-20 |
| Typprüfung meldet Prozessstarts und Plugins, je verbotener Verwendung eine Gegenprobe | erfüllt | V-14 bis V-19. Alle sechs Verwendungen im echten Adapter gemeldet. Ohne die jeweilige Regel wird die zugehörige Gegenprobe rot |
| `make gates` grün | erfüllt | Exitcode 0 in der Kopie von `c1b1faf`, auch mit leerem Zwischenspeicher und ohne Netz. Nach Korrekturen zu wiederholen |
| Review durchgeführt, Report liegt vor | offen | Läuft gleichzeitig, der Report war nicht Eingabe dieses Berichts |
| Doku-Update | erfüllt | Beide README-Dateien, Gate-Index, Sensor-Seite zu `make core-check` und SPEC-116 in §7 vorhanden, Aussagen stimmen mit den Messungen überein. Ausnahme ist ein Satz der Sensor-Seite, siehe F-2 |
| Closure-Notiz mit Lerneintrag | offen, Closure | §7 ist leer |
| Beobachtungs-Register | offen, Closure | Kein Beleg für diesen Slice |
| Ausgang je Risiko | offen, Closure | Vorschlag unten |
| Drei Paarungen | offen, Welle-Closure | Nach dem Wortlaut der DoD |

## Findings

| ID | Kategorie | Befund | Vorschlag |
|---|---|---|---|
| F-1 | LOW | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) verlangt, dass jedes Startprogramm genau seine Verdrahtung importiert. `TestStartprogrammCore` prüft das nur für amd64 ohne CGO. Eine Datei `x_arm64.go` neben `main.go`, die den CLI-Adapter importiert, lässt `make test` und `make core-check` grün (V-7). Die Erlaubnisliste hilft nicht, weil der Adapter darin steht | Den Test über alle vier Läufe führen |
| F-2 | LOW | Die Sensor-Seite sagt, `coregegenprobe_test.go` lege „je Befundart“ ein Modul an. Für drei Befundarten der Liste fehlt es: Zeile, die Core nicht erreicht, C-Quellen und unvollständige Typen. Schaltet man eine dieser Regeln ab, bleibt `make test` grün (V-20). Die erste und die dritte Regel greifen heute (V-8, V-19) | Gegenproben ergänzen oder den Satz einschränken |
| F-3 | LOW | SPEC-052 sieht für einen Ausgabefehler Exitcode 1 mit SPEC-015 vor und Exitcode 0 nur bei bestätigtem Abschluss. Bei voller Ausgabe stimmt das. Schließt der Leser einer Pipe vorher, endet das Programm durch SIGPIPE mit 141 ohne Diagnose. Ist stdout beim Start geschlossen, endet `help` mit 0 ohne Ausgabe (V-4). Beides ist das Verhalten der Go-Laufzeit | Für `help` ohne Folgen. Vor dem ersten Befehl mit Ergebnissen entscheiden und als offenen Punkt festhalten |
| F-4 | INFO | Der Umfang von Core läuft in `make test`, der Plan ordnet „Prüfung von Core“ `repo.mk` zu. `make core-check` allein bleibt bei einem nicht gelisteten Adapter grün (V-8). Gate-Index und Sensor-Seite nennen die Aufteilung, `make gates` umfasst beide | Keine Änderung nötig |

## Plan gegen Code

| Prüfung | Ergebnis |
|---|---|
| Inhalt aus §3 | vollständig, jede Zeile hat ihre Entsprechung im Diff. Zur Zeile `repo.mk` siehe F-4 |
| Im Diff, aber weder in §3 noch in der DoD | `tools/harness/core-check.sh`, `.gitignore` für `/bin/` und der Absatz zur Befehlswahl in SPEC-022. Alle drei folgen aus dem Liefergegenstand |
| Über den Wortlaut hinaus | Die Prüfung meldet auch `go:linkname`, ersetzte Module, C-Quellen, `.syso`-Dateien, unerreichte Zeilen und jedes Paket unter `src/bootstrap` außerhalb von Core. Das ist strenger als die ADR, keine Lockerung |
| Ausschlüsse aus §1 | eingehalten: kein Startprogramm von Full, keine Dateianalyse, rohe Systemaufrufe als Grenze benannt |
| Trigger aus §4 | Start erfüllt, `slice-fundament-importregeln` und `slice-fundament-linter` liegen in `done/`. Keine Rückführung ausgelöst, die Typprüfung braucht kein Fremdmodul, `go.mod` ist unverändert |

## ADR und Spezifikation

| Vorgabe | Ergebnis |
|---|---|
| Fitness Function 1: Core baut mit `CGO_ENABLED=0`, seine Tests bestehen | eingehalten, `make core-check`. V-1, V-5 und V-6 |
| Fitness Function 2: Erlaubnisliste, keine CGO-Dateien außerhalb der Standardbibliothek | eingehalten, `make test`. V-8 bis V-12 |
| Fitness Function 3: kein `os/exec`, kein `plugin`, keine der vier Funktionen | eingehalten, `make test`. V-14 bis V-18 |
| Beide Auswertungen je Zielplattform mit und ohne CGO | eingehalten, vier Läufe. V-10, V-17 und V-20 zeigen, dass jeder Teil gebraucht wird |
| Verdrahtung als importierbares Paket, Startprogramm als `package main` am genannten Ort | eingehalten |
| Jedes Startprogramm importiert genau seine Verdrahtung | im Code eingehalten, geprüft nur für amd64 (F-1) |
| Core importiert Full nicht, ein neuer Adapter ist zunächst Full | eingehalten, V-8 und V-11 |
| Programm heißt `dsp-analyser` und weist die Variante aus | eingehalten, `help` nennt `dsp-analyser (Core)` |
| Build-Tags unterscheiden nicht die Varianten | eingehalten, im Produktcode steht keiner |
| Folgepflicht: erster Produktcode bringt Verdrahtung und Prüfung mit | erfüllt |
| [LH-RB-04](../../spec/lastenheft.md#lh-rb-04--build-varianten), Teil Core | Bau ohne CGO gezeigt, zwei Bauten in verschiedenen Verzeichnissen sind bytegleich (V-2). Der DSP-Kern ist nicht Gegenstand des Slice |
| SPEC-022 und SPEC-052 | eingehalten bis auf den Rand in F-3 |
| SPEC-116 | eingehalten |

## Gegenproben

„Rot“ heißt: Exitcode ungleich null mit der genannten Ursache. V-8 bis V-19 ändern den echten Code in je einer Kopie,
V-20 ändert die Prüfung.

| Nr. | Prüfung | Änderung oder Aufruf | Ergebnis |
|---|---|---|---|
| V-1 | Gebautes Programm | `file` und `ldd` | statisch gelinkt, je ein Programm für x86-64 und aarch64 |
| V-2 | Wiederholbarkeit | Bau in einem zweiten Verzeichnis | SHA-256 je Architektur gleich |
| V-3 | Befehle | `analyse`, `web`, `--version`, `analyse --help`, leeres Argument, kein Argument, `help x`, Steuerzeichen | je Exitcode 2, stdout leer, eine Zeile mit SPEC-011 auf stderr, Steuerzeichen maskiert |
| V-4 | Hilfe und Ausgabeziel | `help`, `-h`, `--help`, dann volles, geschlossenes und abgebrochenes stdout, dazu volles stderr | Hilfe 0 mit 109 Byte auf stdout. Voll: 1 mit SPEC-015. Geschlossen: 0. Pipe: 141. Unbekannter Befehl bei vollem stderr: 2 |
| V-5 | Bau ohne CGO | Code, der eine CGO-Funktion braucht. Dann Fehler nur für arm64 | `make build` grün, `make core-check` rot, `gates` rot ohne Nachweis |
| V-6 | Tests ohne CGO | Test, der nur mit `!cgo` läuft und scheitert | `make test` grün, `make core-check` rot |
| V-7 | Importe des Startprogramms | CLI-Adapter in `main.go`, dann nur in `x_arm64.go` | rot, danach **grün** (F-1) |
| V-8 | Adapter | `src/adapters/driven/x` importiert, ohne und mit Zeile. Dann Zeile ohne Adapter | `make test` rot, mit Zeile grün, unerreichte Zeile rot. `make core-check` je grün |
| V-9 | Fremdmodul | über `vendor/`, ohne Zeile. Mit Zeile und `syscall.Exec` darin | je rot |
| V-10 | CGO-Datei | `import "C"` im CLI-Adapter | rot in beiden Läufen mit CGO, ohne CGO unsichtbar |
| V-11 | Full | Core importiert `src/bootstrap/full`. Dann Full mit `os/exec` neben Core | rot, danach grün |
| V-12 | Fehlalarm | `net/http`, `crypto/tls` und `os/user` im Adapter | grün |
| V-13 | Umgebung | `CC` ungültig, `CGO_ENABLED=0` und `GOFLAGS` mit Tag gesetzt | grün |
| V-14 | Pakete | `os/exec`, `plugin` | je rot mit Importeur |
| V-15 | Funktionen | `os.StartProcess`, `syscall.StartProcess`, `syscall.ForkExec`, `syscall.Exec` | je rot mit Datei und Zeile |
| V-16 | Funktionswert | `syscall.Exec` über Alias in einem Feld vom Typ `any` | rot |
| V-17 | Nur ein Lauf betroffen | Verstoß nur für arm64, dann nur für arm64 mit CGO | je rot |
| V-18 | Benannte Grenzen | roher Systemaufruf, eigener Build-Tag | grün, wie auf der Sensor-Seite beschrieben |
| V-19 | Typfehler | falscher Typ nur für arm64 | rot, `Typen unvollständig` |
| V-20 | Regeln einzeln abgeschaltet | vier Funktionen, zwei Pakete, native Dateien, Adapter, Modul, Full, `replace`, `go:linkname`, Läufe mit CGO, Läufe für arm64 | alle 14 rot in der passenden Gegenprobe. Grün bleiben unerreichte Zeile, C-Quellen und Typfehler (F-2) |

Zusätzlich färben Exitcode 1 statt 2 und eine Diagnose auf stdout den Lauf rot.

## Risiken aus §6

| Nr. | Risiko | Vorschlag für den Ausgang | Beleg |
|---|---|---|---|
| 1 | Core ohne fachlichen Befehl, Prüfungen müssen an echten Paketen greifen | entfallen | V-8 bis V-19 ändern den echten Adapter und die echte Verdrahtung |
| 2 | Läufe verlängern `make gates` | eingetreten, tragbar | Vorher rund 2 s, jetzt 9 bis 13 s. Mit leerem Zwischenspeicher 10 s gegen 32 s. Der Aufwand liegt vor allem in `make test` |

## Nicht geprüft

- Start des Programms und Tests auf arm64, dafür ist nur der Bau gezeigt
- Bau auf einem zweiten Rechner, die Wiederholbarkeit ist auf demselben Rechner gezeigt
- ein echtes Fremdmodul aus dem Netz, die Proben verwenden ein kleines Modul unter `vendor/`
- C++-, Fortran-, Objective-C- und SWIG-Quellen sowie eigener Assembler
- Lint- und Importregeln für die Proben, sie liefen nur mit `make test`, `make build` und `make core-check`
- Wirkung von Korrekturen zu F-1 bis F-3

## Vor dem Schließen zu tun

1. F-1 und F-2 beheben, F-3 entscheiden. Danach V-7 und V-20 für die betroffenen Regeln wiederholen.
2. Befunde des Reviews abarbeiten, beide Reports committen.
3. Ausgänge der Risiken setzen und das Register fortschreiben.
4. §7 mit Lerneintrag füllen, DoD-Punkte abhaken, `make gates` auf `main`, dann der reine Move nach `done/`.
