# Welle wave-fundament — Geprüfter Go-Code und geschützter Web-Zugang — Closure-Notiz

> **Zitier-Form.** Dieses Artefakt friert ein; was es zitiert, bewegt sich weiter. Deshalb: **Kennung,
> nicht Adresse** — `slice-<Kennung>` statt seines Lifecycle-Pfads, `make <target>`
> statt eines Links auf die Sensor-Datei, eine Baseline-Stelle als
> `v7.2.0` · `regelwerk/<datei>.md` §<Abschnitt> statt als Link
> (Baseline-Regelwerk `grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — beim Ausfüllen mit dem adoptierten Tag schreiben).

**Welle:** wave-fundament
**Abschluss:** 2026-12-31
**Verantwortlich:** Dietmar Burkard

## Was wurde geliefert?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — *was gelernt wurde*: geliefert · was
funktionierte · was anders lief. Mit ID-Bezug, wo es einen gibt.

- Go-Gerüst, in dem `make gates` Umgebung, Importregeln, Lint-Profil, Bau, Tests und Web-Oberfläche prüft
  ([`LH-RB-02`](../../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
  [`LH-QA-06`](../../../../spec/lastenheft.md#lh-qa-06--wartbarkeit)).
- Core und Full als getrennte Programme, der Umfang von Core steht in einer Erlaubnisliste
  ([`LH-RB-04`](../../../../spec/lastenheft.md#lh-rb-04--build-varianten)).
- Lokaler Web-Zugang mit einmaligem Startcode und eine Oberfläche, die sich damit entsperren lässt
  ([`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), nur Start und Zugang,
  [`LH-QA-13`](../../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)).
- Eine Audioanalyse ist nicht enthalten.

## Was hat funktioniert?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3.

- Reviews in getrenntem Kontext fanden in sechs von sieben Slices Umwege, die die eigenen Gegenproben nicht zeigten.
- Prüfungen als kleine Skripte mit eigenen Tests lassen sich nach jeder Behebung vollständig wiederholen.
- Ein Bau an zwei Orten ergibt dasselbe Bündel, der Abgleich ist deshalb als Gate brauchbar.

## Was ging anders als geplant?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — jede Zeile moeglichst mit der Konsequenz,
die daraus schon gezogen wurde (Folge-Slice, Spec-Version).

- golangci-lint wird nicht geholt, sondern am Host vorausgesetzt
  ([ADR-0007](../../adr/0007-installierter-linter.md)).
- pnpm ersetzt npm, dazu TypeScript 7 ([ADR-0008](../../adr/0008-pnpm-als-paketmanager.md)).
- Jeder Slice brauchte mehr als ein Review. Die Konsequenz ist der Steering-Loop-Eintrag unten.
- Bei der Closure färbte zunächst eine andere als die gemeinte Prüfung den Lauf für Core und für das Bündel rot.
  Belegt sind unten die Wiederholungen, in denen die gemeinte Prüfung anschlägt.

## Steering-Loop-Einträge

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 (hier stehen **nur** Beobachtungen, die im
Register 3× erreicht haben; jeder Eintrag nennt seine `BEO-<KUERZEL>/<slug>`) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (Feld
und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der Backticks; die
**Spec-Lücke** trägt statt `liegt in` ihre `LH-*`-ID — das ist kein Versehen).

- **Guide** ergänzt: Eine Prüfung nennt das Erlaubte, setzt am verwendeten Einstieg an und ist auch gegen einen Umweg
  erprobt — liegt in `AGENTS.md §3.8`.
  Auslöser: `BEO-GES/pruefung-laesst-umwege-offen` (slice-fundament-importregeln, slice-fundament-linter,
  slice-fundament-core, slice-fundament-web-sitzung, slice-fundament-web-werkzeuge, slice-fundament-startseite — 6×).

Kein anderer Eintrag liegt über der Schwelle.

## Beobachtungs-Register (Zeiger)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register — der Zähler wird **nicht** hier gepflegt; diese
Sektion ist ein Zeiger und trägt keine Daten.

Der Zähler steht in [`../observations/`](../observations/).
Was in dieser Welle **3×** erreicht hat, steht oben unter
*Steering-Loop-Einträge*.

## Folge-Slices

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — **derivativ**: Diese Liste zeigt nur,
das Original ist die Slice-Datei. Jeder genannte Folge-Slice muss als Datei im
Planning-Lifecycle existieren; genannt ohne angelegt ist dieselbe Klasse wie
ein halluziniertes Gate.

Keine. Vor der nächsten Welle ist der automatische Browsertest nach
[ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) in einer eigenen ADR zu entscheiden, so steht es im Trigger
von `wave-pegel-im-browser`.

## Verifikation

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 1 — keine Behauptung ohne nachprüfbaren
Anker (Hash, Lauf, Zahl).

Alle Läufe stammen aus einem frischen Klon des Stands `db22a32`, Werkzeuge und Pakete kamen über
`make dcheck-fetch acheck-fetch web-install`. Go, Node, pnpm und golangci-lint waren in der gepinnten Version
installiert.

| Bedingung | Beleg |
|---|---|
| Slices | alle sieben in `done/` |
| `make gates` im Klon | Exitcode 0 |
| Verstoß gegen Importregel | `src/hexagon/model` importiert einen Adapter: `make arch-check` meldet `core-impurity` |
| Verstoß gegen Lint-Profil | globale Variable: `make lint` meldet `gochecknoglobals` |
| Verstoß gegen Erlaubnisliste | Core bindet den Web-Adapter ein: `TestCoreUmfang` meldet ihn |
| Verstoß gegen Abgleich des Bündels | geänderter Stil ohne neuen Bau: `make web-bundle-check` meldet abweichende Dateien |
| Rücknahme | Baum sauber, `make gates` Exitcode 0 |
| Oberfläche ohne externes Netz | Programm des Klons in einem Netzraum nur mit Loopback, Chromium 159.0.8154.107 und Firefox 162.0.1 bestehen je 43 von 43 Prüfungen |
| Nicht über die Netzwerkadresse | Listener nur auf 127.0.0.1, alle neun IPv4-Adressen des Rechners lehnen die Verbindung ab |

**Archivierung:** `make archive-welle` hat 7 Slices, den Welle-Plan und 29 Review-Reports in
`done/wave-fundament/archive.zip` abgelegt. Alle 37 Dateien sind dort byte-gleich mit dem Stand davor. Die Links in vier
Stubs sind von Hand berichtigt (`BEO-GES/archivwerkzeug-bricht-links`).

**Trigger-Audit**

- Carveouts: 0 offen, `docs/plan/carveouts/` führt keinen.
- Gates mit Reifestufe: 0 vorhanden.
- ADRs: Kein Re-Evaluierungs-Trigger der angenommenen ADRs 0001, 0002 und 0004 bis 0008 ist eingetreten. Ob arm64
  dasselbe Bündel ergibt, ist nicht geprüft (`BEO-GES/arm64-nur-gebaut`).
  [ADR-0003](../../adr/0003-wiederholbare-berechnung.md) ist `Proposed`, die Roadmap verlangt die Entscheidung vor dem
  Abschluss des Pegelmoduls.
- Hard Rules: 0 mit Auflösungs-Trigger.

**Paarungen**, auch für die sieben Slices der Welle:

- Anker: `AGENTS.md` §3.8 trägt `seit wave-fundament`.
- Folge-Slices: keine genannt, die nicht als Datei bestehen.
- Register: jede zitierte Kennung besteht als Verzeichnis mit Beleg.
