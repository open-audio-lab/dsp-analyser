# Modularer DSP-Analyser

[English](README.md) · **Deutsch**

**Rolle:** Rang 7 der Source Precedence — verweist auf die kanonischen
Quellen, dupliziert sie nicht. Regeln: Baseline-Regelwerk
`modul-02-harness-bootstrap.md` §Ziel-Form: Projekt-README.

## Was ist der Modulare DSP-Analyser?

Der Modulare DSP-Analyser ist als Go-Bibliothek, Kommandozeilenprogramm und
lokale Web-GUI für Linux spezifiziert. Er untersucht Audiosignale auf Töne,
Klangeigenschaften und Effekte und rekonstruiert Klänge mit eigenen
Synthesemodellen. Er richtet sich an Entwickler von Audioanwendungen und an
Anwender, die Audiosignale automatisiert untersuchen.

## Was kann ich heute tun?

Regeln dieser Sektion: ehrlicher Ist-Stand — was **jetzt** läuft, nicht was
geplant ist. Keine Erfolgsmeldung ohne lauffähigen Beleg.

Das Repository enthält Spezifikation, Harness, einen Bedienprototyp und den Rahmen des
Kommandozeilenprogramms `dsp-analyser` in den Varianten Core und Full. Core zeigt bisher
nur seine Hilfe. Full startet auch den geschützten lokalen Webserver. Seine Seite
lässt sich mit dem Startcode entsperren, misst dann den Pegel einer ausgewählten
WAV-Datei und zeigt Effektivwert (RMS) und Spitzenwert je Zeitfenster als Tabelle. Weitere
Analysemodule, Kurven, Abbruch und Export fehlen noch. Eine Bibliothek liegt nicht vor.

- [Spezifikation lesen](spec/specification.md): Rechenwege, Datenformate und
  je Fachaufgabe ein nachrechenbarer Kontrollfall.
- [Bedienprototyp](docs/ui/README.md) herunterladen und offline im Browser
  öffnen. Er berechnet Pegel, Filterung und Spektren lokal, die Chorus-Befunde
  sind Beispieldaten.
- `make gates` prüft Umgebung, Baseline, Dokumentverweise, Importregeln und
  Lint-Profil und führt Build und Tests aus. Voraussetzung sind Go in der Version aus
  [`go.mod`](go.mod), golangci-lint nach [`make lint`](harness/sensors/lint.md) sowie
  Node und pnpm in den Versionen aus [`web.mk`](web.mk). Die Prüfung auf
  [Datenrennen](harness/sensors/race-check.md) braucht `gcc`. Der
  [Browsertest](harness/sensors/browser-check.md) läuft nur unter Linux amd64. Ein frischer
  Klon braucht vorher einmal `make dcheck-fetch acheck-fetch` und danach
  `make web-install browser-fetch`, beides mit Netzzugang. Die Browser umfassen rund 340 MB
  Download. Für `make build`, `make test`, `make core-check`, `make full-check` und
  `make lint` allein genügt der erste Aufruf. Node und pnpm dürfen dafür beide
  fehlen. Eine andere Version oder pnpm ohne Node ist auch dort ein Befund.
- `make web-bundle` baut die [Web-Oberfläche](harness/sensors/web-check.md) neu. Full
  nimmt das Ergebnis auf und lässt sich ohne Node bauen.
- `make core-check` baut Core ohne CGO für Linux amd64 und arm64, etwa
  `bin/core/linux-amd64/dsp-analyser`. Ein unbekannter Befehl endet mit Diagnose und
  Exitcode 2.
- `make full-check` baut Full, etwa `bin/full/linux-amd64/dsp-analyser`. Der Befehl
  `web` gibt eine lokale Adresse und einen einmaligen Startcode aus und läuft bis Strg+C.
  Die Adresse im Browser desselben Rechners öffnen, den Startcode eingeben, eine WAV-Datei
  auswählen und „Analyse starten“ drücken. Die Datei bleibt auf dem Rechner.
  Mit `web --ohne-startcode` entfällt die Eingabe. Dann hat jedes Programm und jeder Nutzer
  desselben Rechners Zugriff. WAV-Dateien zum Ausprobieren mit erwartetem Ergebnis liegen in
  [`src/bootstrap/full/testdata/`](src/bootstrap/full/testdata/README.md).
- `make help` listet alle vorhandenen Targets.

## Warum der Modulare DSP-Analyser?

Analyse, Synthese und Effektrekonstruktion sollen dieselbe Zeitachse, dieselben
Datensätze und dieselben Prüfregeln verwenden. Jedes Ergebnis soll zeitlich
zuordenbar sein und seine Unsicherheit ausweisen. Die Verarbeitung soll lokal
ohne Cloud-Dienst laufen, damit Aufnahmen auf dem eigenen Rechner bleiben.

## Kerngedanke

Das Eingangssignal bleibt unverändert die Referenz. Jede Aussage darüber ist
messbar, einer Position zugeordnet und unabhängig nachrechenbar. Fehlt die
Grundlage, lautet das Ergebnis „unbestimmt“.

## Was macht es vertrauenswürdig?

- **Prozess:** [`AGENTS.md`](AGENTS.md) (Hard Rules),
  [`harness/README.md`](harness/README.md) (Source Precedence, Gates).
- **Verträge:** [`spec/lastenheft.md`](spec/lastenheft.md) (`LH-*`-IDs mit
  Akzeptanzkriterien).
- **Gates:** `make gates` umfasst `make environment-check`, `make pin-check`,
  `make baseline-verify`, `make docs-check-host`, `make arch-check`, `make build`,
  `make test`, `make race-check`, `make core-check`, `make full-check`, `make lint`,
  `make web-check`, `make web-bundle-check` und `make browser-check`.
- **Auditierbarkeit:** Entscheidungen in `docs/plan/adr/`, Planung in
  `docs/plan/planning/`, Reviews in `docs/reviews/`.

## Lizenz

Dieses Projekt steht unter der [MIT-Lizenz](LICENSE). Die mitgelieferte Baseline
unter `.harness/baseline/` behält ihre eigene Lizenz: Texte unter CC BY 4.0,
Code unter MIT
([Einzelheiten](https://github.com/pt9912/ai-harness-course/blob/v7.2.0/LICENSE.md)).
