# Nachverifikation: slice-fundament-core — 2026-12-31

**Gegenstand:** `slice-fundament-core`, Commit `28728b4` auf `main`, Diff `c1b1faf..28728b4`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [erster Bericht](2026-12-31-slice-fundament-core-verifikation.md),
[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
[LH-RB-04](../../spec/lastenheft.md#lh-rb-04--build-varianten), SPEC-022, SPEC-052 und SPEC-116

**Umgebung:** wie im ersten Bericht, neue Kopien von `28728b4`. Die früheren Codeproben und Abschaltungen liefen erneut,
dazu neue Fälle zu den Korrekturen. Ströme und Exitcodes sind wieder am gebauten Programm in der Shell gemessen.

## Ergebnis

F-1 und F-2 sind behoben, von F-3 die abgebrochene Pipe. Die drei Liefer-Punkte und das Doku-Update sind weiter erfüllt.
Neu ist nur ein Hinweis ohne Handlungszwang (F-5). Offen bleibt das beim Start geschlossene stdout. Sein Eintrag im
Beobachtungs-Register fehlt noch und gehört zur Closure.

## Befunde des ersten Berichts

| ID | Status | Beleg |
|---|---|---|
| F-1 | behoben | Ein direkter Import des CLI-Adapters im Startprogramm ist in allen vier Fällen rot: überall, nur arm64, nur mit CGO, nur arm64 mit CGO. Gemeldet werden genau die betroffenen Läufe. `make gates` ist mit `x_arm64.go` rot und schreibt keinen Nachweis. Beschränkt man den Test wieder auf amd64 ohne CGO, bleibt dieselbe Datei grün |
| F-2 | behoben, Hinweis in F-5 | Je Regel einzeln abgeschaltet: unerreichte Zeile, C-Quellen und Typfehler färben `make test` jetzt rot, jeweils im neuen Test. Vorher blieb alles grün |
| F-3, abgebrochene Pipe | behoben | `help`, `-h` und `--help` enden mit 1 und `SPEC-015 OUTPUT_FAILED` auf stderr, vorher 141 ohne Diagnose. Ohne `signal.Ignore` wird der neue Test rot. Bei abgebrochenem stderr endet ein unbekannter Befehl mit 2 |
| F-3, geschlossenes stdout | offen, wie vereinbart | `help` endet weiter mit 0 ohne Ausgabe. Im Beobachtungs-Register steht dazu noch nichts |
| F-4 | unverändert, keine Änderung nötig | Gate-Index verweist bei `make test` jetzt auf die Sensor-Seite |

## Liefer-Punkte und Doku

| Punkt | Urteil | Beleg |
|---|---|---|
| Startprogramm, Bau und Tests mit `CGO_ENABLED=0`, Diagnose und Exitcode 2 | erfüllt | Unbekannter, leerer und fehlender Befehl sowie `help x`: je 2, SPEC-011 auf stderr, bei den gemessenen Aufrufen stdout leer. Volles Ziel: 1 mit SPEC-015. Beide Programme statisch gelinkt und in zwei Verzeichnissen bytegleich. Code mit CGO-Bedarf, Fehler nur für arm64 und ein Test, der nur ohne CGO scheitert, färben `make core-check` rot |
| Erlaubnisliste, je Zielplattform mit und ohne CGO | erfüllt | Adapter und Fremdmodul ohne Zeile, CGO-Datei, Import von Full und unerreichte Zeile rot. Adapter mit Zeile, Full neben Core und `net/http` im Adapter grün. Ohne die Läufe mit CGO oder für arm64 werden Gegenproben rot |
| Typprüfung, je verbotener Verwendung eine Gegenprobe | erfüllt | Alle sechs Verwendungen im echten Adapter rot, auch als Funktionswert, nur für arm64 und nur mit CGO. Ohne die jeweilige Regel wird ihre Gegenprobe rot |
| Doku-Update | erfüllt | README-Dateien weiter zutreffend. SPEC-022 nennt jetzt das Argument hinter `help`. Die Sensor-Seite stimmt mit den Messungen überein, zu einem Satz siehe F-5 |

`make gates` ist in der Kopie von `28728b4` grün, mit Gate-Nachweis, auch ohne Netz mit `-j8`. Der Lauf dauert mit
gefülltem Zwischenspeicher 10 bis 11 s, die Aussage zu Risiko 2 aus §6 gilt weiter.

**Weitere Änderungen des Commits**, geprüft, weil sie die Liefer-Punkte berühren:

| Änderung | Ergebnis |
|---|---|
| `go:cgo_…` als Befund | `//go:cgo_import_dynamic` im Adapter ist zweifach rot: in der Typprüfung und am gebauten Programm für beide Architekturen. Ohne die Regel wird die Gegenprobe rot |
| Nur `src/bootstrap/core` und das Startprogramm gelten als Verdrahtung | Ein importiertes Paket `src/bootstrap/core/netz` ist rot. Strenger als vorher, von [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) gedeckt |
| Feste Werte für `GOEXPERIMENT`, `GOAMD64`, `GOARM64` | `make test core-check` ist mit fremden Werten, ungültigem `CC` und Tag in `GOFLAGS` grün |

## Neues Finding

| ID | Kategorie | Befund | Vorschlag |
|---|---|---|---|
| F-5 | INFO | Für die unerreichte Zeile prüft `TestUnerreicht` nur die Hilfsfunktion, kein kleines Modul, wie es die Sensor-Seite „je Befundart“ sagt. Übergibt `TestCoreUmfang` ihr eine leere Liste, bleibt `make test` grün. Ebenso grün bleibt das Abschalten von C++-, Objective-C-, Fortran- und SWIG-Quellen, die Sensor-Seite nennt nur C-Quellen | Hinnehmen oder den Satz auf der Sensor-Seite anpassen |

## Nicht geprüft

- Die Punkte des ersten Berichts gelten weiter, außer der Wirkung der Korrekturen.
- Den Report des Reviewers habe ich gelesen, aber nicht Befund für Befund nachgeprüft. Sein Speicherbefund ist nicht
  nachgemessen.
- `make gates` lief nicht im Repo selbst. Der Nachweis dort nennt `28728b4`.

## Vor dem Schließen zu tun

1. Beobachtung zum geschlossenen stdout ins Register eintragen, zu F-5 Stellung nehmen.
2. Diesen Bericht committen, danach die offenen Closure-Punkte aus dem ersten Bericht.
