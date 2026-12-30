# Review-Report: pin-check-und-adrs — 2026-12-30

**Review-Art:** Code und Design — Gate `make pin-check` mit seinen Festlegungen, dazu Nachprüfung von S-1 und S-2.
Ein Slice-Plan besteht nicht, geprüft wurde gegen den Auftrag, die Spezifikation und die Konventionen.

**Gegenstand:** Commits `d59116d` und `b4a0c02` auf dem Zweig `pruef-weg-und-adrs`.
Vorlauf: `docs/reviews/2026-12-30-pruef-weg-und-adrs-r3.md`.

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-30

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

- LH-RB-02, LH-QA-11
- SPEC-002, SPEC-099, SPEC-112, `spec/architecture.md` §1 und §2, Abläufe zu ARC-004 und ARC-005
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
  [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md),
  [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), Konventionen im ADR-Index
- `AGENTS.md` (Hard Rules), `harness/conventions.md`, `MR-001`
- `v7.2.0` · `regelwerk/modul-14-docker-harness.md` §Der zweite Träger bis §Wo der Check läuft
- `v7.2.0` · `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als Einstiegspunkt
- Quelltext von Go 1.27.5 (`cmd/go/internal/toolchain/select.go`, `go.env`), nur gelesen

Eine Go-Toolchain lief nicht.

---

## Status der Befunde aus dem Vorlauf

| ID | Status | Beleg |
|---|---|---|
| S-1 | behoben | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) · „Verzögerungsspeicher und Verläufe halten float64“ (Umbruch im Original). Die neue Typprüfung meldet ein Feld oder eine Variable vom Typ `[]float32` in den Diensten, damit auch das Echo aus S-1. Die Restlücke der lokalen Blockvariablen ist benannt und dem Review zugewiesen |
| S-2 | behoben | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) · Das Feld `Schärft` nennt SPEC-001, SPEC-110 und Architektur §2. Die Seedkennung verweist auf `seeds` in SPEC-110 |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| T-1 | MEDIUM | Ein vorhandenes Werkzeug mit Pin und Pflichtgrad `optional`, dessen Version nicht lesbar ist, endet grün mit „Ist: unlesbar“. SPEC-112 nimmt nur das fehlende Werkzeug aus. Meldet ein optionales Werkzeug nach einem Update seine Version anders, fällt der Vergleich dauerhaft still weg. Das Inventar führt derzeit keinen optionalen Eintrag | SPEC-112 | `tools/harness/pin-check.sh` · `if [ -z "$ist" ] && [ "$grad" = "optional" ]; then` | nein, kein Gate; Gegenprobe 9 | Skript weicht von Spezifikation ab |
| T-2 | MEDIUM | Mit `go.mod` im Wurzelverzeichnis und der Voreinstellung `GOTOOLCHAIN=auto` wählt `go version` die Toolchain nach `go.mod`. Ist am Host 1.26 installiert und 1.27.3 gepinnt, lädt das Gate 1.27.3 aus dem Netz und meldet Übereinstimmung, statt die Abweichung abzulehnen. Die ADR sagt den Vergleich mit dem installierten Werkzeug zu und nennt die Umschaltung nicht | LH-RB-02, [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) | `docs/plan/adr/0004-pruefung-der-sollwerte.md` · „und mit der Version des installierten Werkzeugs“ und „trägt Go mit der Pin-Stelle `go.mod` in die Liste ein“ | nein; am Quelltext von Go gelesen, nicht ausgeführt | Prüfling passt sich dem Soll an |
| T-3 | MEDIUM | Die Gegenproben enthalten keinen Lauf mit einer Bash unter 4.0, den die Baseline als Pflicht führt, keinen Fall zum Pflichtgrad `optional` und kein Inventar mit ungültigem Feld. Zwei dieser Lücken verdecken T-1 und T-4 | `v7.2.0` · `regelwerk/modul-14-docker-harness.md` §Wo der Check läuft, Punkt 5 | `docs/plan/adr/0004-pruefung-der-sollwerte.md` · „**Gegenproben** vom 2026-12-30“ | nein | Negativtest zu neuem Vertrag fehlt |
| T-4 | LOW | Unbekannte Prüfform, unbekannter Pflichtgrad und unbekannter Soll-Präfix enden mit 0, auch `abgeleitete:1.27.3` ohne Pin-Zeile. Ein leerer Werkzeugname endet mit einem Bash-Fehler und 1. SPEC-112 verlangt für fehlerhafte Eingaben 2. In `make gates` meldet `make environment-check` diese Fälle, der Einzellauf bleibt bei den ersten drei grün | SPEC-112 | `tools/harness/pin-check.sh` · `statt 6 Spalten` als einzige Formprüfung des Inventars | nein, nur im Verbund; Gegenproben 11 bis 14 | Skript weicht von Spezifikation ab |
| T-5 | LOW | Das aufgerufene Werkzeug erbt das Inventar als Standardeingabe. Liest es davon, entfallen alle folgenden Zeilen: Ein abgeleitetes Pflicht-Soll ohne Pin-Zeile blieb in der Gegenprobe unerwähnt, der Lauf war grün. Das heutige Inventar ist nicht betroffen, alle fünf Zeilen erscheinen im Protokoll | SPEC-112 | `tools/harness/pin-check.sh` · `out="$("$ruf" "$arg" 2>/dev/null` | nein; Gegenprobe 15 | Schleifeneingabe an Kindprozess vererbt |
| T-6 | LOW | `repo.mk` ist der dokumentierte Ort, um eine Vorgabe der Fragmente zu überschreiben. Setzt sie dort `DCHECK_IMAGE` auf 0.99.0, übergibt `make dcheck-fetch` diesen Wert, das Gate vergleicht weiter mit 0.94.0 aus `d-check.mk` und bleibt grün. Diese Grenze nennt die Sensor-Datei nicht | Maintainability, `repo.mk` · „und gewinnt, weil diese Datei nach den Fragmenten gelesen wird“ | `harness/sensors/pin-check.md` · „Sie nennt d-check mit `d-check.mk`“ | nein; Gegenprobe 24 | Grenze des Sensors nicht benannt |
| T-7 | LOW | Beim Ableiten nennt das Inventar laut Baseline die Pin-Stelle statt ihres Werts. Dieses Repo behält die Abschrift und gleicht sie ab. MR-001 stellt das als offene Wahl der Baseline dar und nennt die Abweichung von dieser Regel nicht | `v7.2.0` · `regelwerk/modul-14-docker-harness.md` §Inventar, Stufen, Kontext | `harness/conventions/MR-001-soll-herkunft-und-ausfuehrungsort.md` · „Die Baseline lässt die Wahl offen“ | nein | Adaption unvollständig deklariert |
| T-8 | LOW | Bei Fähigkeitsproben stehen im Protokoll eine Probenkennung als Soll und eine Versionsnummer als Ist, etwa `probe:sha256-abc` und `9.4`. Ob das Soll erfüllt ist, lässt sich aus der Zeile nicht ablesen. Fehlendes Werkzeug und unlesbare Version erscheinen beide als `unlesbar` | LH-RB-02 | `tools/harness/pin-check.sh` · `"$form" "${soll#*:}" "${ist:-unlesbar}"` | nein; Ausgabe von `make pin-check` | Protokoll nicht aussagekräftig |
| T-9 | LOW | Die Zelle mit dem Target ist kein Link auf die Sensor-Datei, der Link steht in der Vertragsspalte. Die Baseline legt den Link auf die Target-Zelle | `v7.2.0` · `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als Einstiegspunkt | `harness/README.md` · „Protokoll mit Soll und Ist:“ | nein | Index-Form weicht ab |
| T-10 | LOW | Die Änderung hinterlässt den Satzanfang „Der Gegenversuche sind“ | Reviewer-Skill, LOW-Liste | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „Gegenversuche sind ein Filterzustand“ | nein | Tippfehler |
| T-11 | INFO | Drei Versionsformen werden trotz passender Installation rot: eine Vorabversion wie `1.28rc1` durch `make environment-check`, das nur `1.28` liest, sowie eine Version ohne Punkt und eine mit angehängtem Komma durch `make pin-check`. Alle fallen laut auf | Maintainability | `tools/harness/pin-check.sh` · `[0-9]+(\.[0-9]+)+[^[:space:]]*` | nein; Gegenproben 8, 18 und 19 | Versionsform nicht abgedeckt |

## Antworten auf die Prüffragen

- **Übereinstimmung der Dokumente:** Skript, SPEC-112,
  [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), Sensor-Datei und MR-001 beschreiben denselben Ablauf.
  Abweichungen bestehen in T-1, T-4, T-6 und T-7.
- **Go ohne Skriptänderung:** Lesen und Vergleichen tragen. Eine Probe mit der Ausgabeform von Go und einer
  `go.mod` wurde bei Gleichheit grün und bei 1.27.30 gegen 1.27.3 rot. Die Aussage, das installierte Go werde
  geprüft, trägt wegen T-2 nicht.
- **Neue Widersprüche durch S-1 und S-2:** keine gefunden. ARC-004 besitzt nach Architektur §1 die Puffer. SPEC-002
  verlangt für Daten über die Blockübergabe hinaus eigenen Speicher, das erlaubt float64.

## Gegenproben

Alle Läufe fanden an Kopien unterhalb von `mktemp -d` statt, wo nötig mit einem Probewerkzeug. „pin“ steht für
`pin-check.sh`, „env“ für `environment-check.sh`, angegeben sind die Exitcodes der Skripte.

| Nr. | Fall | pin | env |
|---|---|---|---|
| 1 | unveränderter Stand | 0 | 0 |
| 2 | d-check meldet 0.93.0 | 1 | 0 |
| 3 | Tag in `d-check.mk` auf 0.95.0 | 1 | 0 |
| 4 | d-check fehlt | 1 | 1 |
| 5 | Ausgabeform von Go, `go.mod` und Ist gleich | 0 | 0 |
| 6 | Ist 1.27.30 bei Pin 1.27.3 | 1 | 1 |
| 7 | Kommentar hinter der Version in `go.mod` | 1 | 0 |
| 8 | Vorabversion 1.28rc1 überall gleich | 0 | 1 |
| 9 | `optional`, vorhanden, Version unlesbar | 0 | 0 mit Warnung |
| 10 | `optional`, fehlt | 0 | 0 mit Warnung |
| 11 | unbekannter Pflichtgrad | 0 | 2 |
| 12 | unbekannte Prüfform und Soll ohne Quelle | 0 | 2 |
| 13 | Tippfehler `abgeleitete:` ohne Pin-Zeile | 0 | 2 |
| 14 | leerer Werkzeugname | 1 | 2 |
| 15 | Werkzeug liest die Standardeingabe, danach Pflichtzeile ohne Pin | 0 | 0 |
| 16 | `manifest:v9.9.9` gegen Pin 1.2.3 | 0 | 1 |
| 17 | Werkzeug doppelt im Inventar | 0 | 1 |
| 18 | Version ohne Punkt | 1 | 0 |
| 19 | Version mit angehängtem Komma | 1 | 0 |
| 20 | Werkzeug meldet die Version und endet mit 7 | 0 | 0 |
| 21 | leeres Inventar | 2 | 2 |
| 22 | Pin-Liste mit CRLF, in einem zweiten Lauf `=` statt `?=` in `d-check.mk` | 1 | 0 |
| 23 | Pin-Stelle ist ein Verzeichnis | 1 | nicht gefahren |
| 24 | `DCHECK_IMAGE` in `repo.mk` auf 0.99.0 überschrieben | 0 | nicht gefahren |
| 25 | Zweig für alte Bash durch geänderte Bedingung erzwungen | 2 | 0 |

Fall 25 belegt nur Meldung und Exitcode. Eine Bash unter 4.0 stand nicht zur Verfügung.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `tools/harness/` | Befunde T-1, T-4, T-5, T-8 und T-11. Kommentare in Skript und Liste ohne Befund |
| `repo.mk` | Einbindung in die Gate-Kette und Übergabe der Ablage geprüft, ohne Befund |
| `docs/plan/adr/` | Befunde T-2, T-3 und T-10. Index, `Schärft` und Status ohne Befund |
| `spec/` | SPEC-112 mit SPEC-099 und LH-RB-02 verträglich, Kennung fortlaufend, ohne Befund |
| `harness/` | Befunde T-6, T-7 und T-9. Übrige geänderte Stellen ohne Befund |
| `AGENTS.md` | Geänderte Zeilen geprüft, ohne Befund |

`make gates` lief vor dem Anlegen dieses Reports auf `d59116d` ohne Befund.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 7 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Skript weicht von Spezifikation ab · Prüfling passt sich dem Soll an ·
Negativtest zu neuem Vertrag fehlt · Schleifeneingabe an Kindprozess vererbt · Grenze des Sensors nicht benannt ·
Adaption unvollständig deklariert · Protokoll nicht aussagekräftig · Index-Form weicht ab · Tippfehler ·
Versionsform nicht abgedeckt

## Verdikt

**Merge-blockierend:** ja — T-1, T-2 und T-3. Der heutige Bestand mit d-check als einziger Pin-Stelle wird richtig
geprüft. T-2 und T-3 betreffen [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), die nach `Accepted` nur noch
per Folge-ADR änderbar ist.

**Übergabe:** Findings gehen an den Implementer. Der Report ist ein Lauf-Beleg und ersetzt keine
Verifikation gegen die Anforderungen.
