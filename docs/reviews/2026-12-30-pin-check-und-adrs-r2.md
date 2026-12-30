# Review-Report: pin-check-und-adrs, zweiter Lauf — 2026-12-30

**Review-Art:** Code und Design — Nachprüfung von T-1 bis T-11 und Erstprüfung des vorgeschlagenen Lint-Profils.
Ein Slice-Plan besteht nicht, geprüft wurde gegen den Auftrag, die Spezifikation und die Konventionen.

**Gegenstand:** Commits `f1a8e32` und `f59d465` auf dem Zweig `pruef-weg-und-adrs`.
Vorlauf: `docs/reviews/2026-12-30-pin-check-und-adrs.md`.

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

- LH-FA-03, LH-QA-06, LH-RB-02
- SPEC-033, SPEC-044, SPEC-059, SPEC-112, `spec/architecture.md` §1 und §2
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
  [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md),
  [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- `AGENTS.md` (Hard Rules), `harness/conventions.md`, `MR-001`, `MR-002`
- `v7.2.0` · `regelwerk/modul-04-adrs.md`
- `v7.2.0` · `regelwerk/modul-14-docker-harness.md` §Der zweite Träger bis §Wo der Check läuft
- Die sechs `.golangci.yml` aus dem Auftrag, dazu Quelltext von golangci-lint 2.15.0 und ireturn 0.4.1, nur gelesen

Go und golangci-lint liefen nicht.

---

## Status der Befunde aus dem Vorlauf

| ID | Status | Beleg |
|---|---|---|
| T-1 | behoben | `tools/harness/pin-check.sh` · `if [ "$ist" = "fehlt" ] && [ "$grad" = "optional" ]`. Ein optionales Werkzeug mit unlesbarer Version endet mit 1, ein fehlendes mit 0 (Gegenproben 4 und 5) |
| T-2 | behoben | `GOTOOLCHAIN=local` steht im Aufruf, in SPEC-112 und in [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md). Ein Probewerkzeug, das ohne die Variable auf den Pin wechselt, wird rot (Gegenprobe 6). An echtem Go nicht erprobt, das nennt die ADR als Folgepflicht. Für `make environment-check` siehe U-7 |
| T-3 | behoben | Die Tabelle in [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) enthält jetzt Bash 3.2 und 4.0, den Pflichtgrad `optional` und ungültige Felder. Die Läufe mit den alten Bash-Fassungen sind hier nicht wiederholt, der Zweig ist nur mit geänderter Bedingung geprüft (Gegenprobe 24) |
| T-4 | behoben | Alle Fälle aus T-4 enden mit 2 (Gegenproben 7 bis 10) |
| T-5 | behoben | `</dev/null` am Aufruf. Der Befund hinter einem Werkzeug, das die Standardeingabe liest, erscheint (Gegenprobe 16) |
| T-6 | behoben | `harness/sensors/pin-check.md` · „**Überschriebener Pin.**“ nennt die Grenze und den vorgesehenen Ort der Änderung |
| T-7 | behoben | `MR-002` deklariert die Abweichung mit Begründung und Auflösungs-Trigger und steht im Index |
| T-8 | behoben | Zeilen ohne Pin-Stelle tragen `Urteil: environment-check`, `fehlt` und `unlesbar` sind unterschieden |
| T-9 | behoben | `harness/README.md` · Der Link liegt auf der Target-Zelle, das Doku-Gate bleibt ohne Befund |
| T-10 | behoben | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) · „Gegenversuche sind ein Filterzustand“ beginnt jetzt einen vollständigen Satz |
| T-11 | behoben | Ein angehängtes Komma stört nicht mehr. Version ohne Punkt und Vorabversion sind als Grenze benannt. Andere angehängte Zeichen wie `.` oder `)` werden weiter laut rot (Gegenprobe 19) |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| U-1 | MEDIUM | Der Vertragstest für austauschbare Implementierungen gilt nur für Adapter eines Driven Ports. Die Analysemodule, die nach LH-FA-03 erweiterbar sind und denselben Vertrag aus SPEC-033 erfüllen, erfasst er nicht, obwohl die ADR SPEC-033 schärft und zusagt, jedes Prinzip mit Prüfung oder Review abzudecken. Ein neuer Detektor, der bei null Fortschritt keinen Grund nennt oder nach einer Lücke die alte Historie weiterführt, kann seine fachlichen Tests und alle genannten Prüfungen bestehen und erst im Verbund brechen. Das Zählmodul prüft die Registrierung, nicht den Vertrag der übrigen Module | [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md), SPEC-033, SPEC-059 | `docs/plan/adr/0005-solid-nahes-lint-profil.md` · „Alle Adapter eines Driven Ports bestehen denselben Vertragstest“ | nein, kein Gate | Fitness Function prüft Entscheidung nur teilweise |
| U-2 | LOW | Die ADR stellt fest, dass `nolintlint` eine begründete Direktive durchlässt und das Verbot eine eigene Suche braucht. Diese Suche steht weder in der Tabelle der Fitness Function noch in der Folgepflicht | AGENTS.md §3.2 | `docs/plan/adr/0005-solid-nahes-lint-profil.md` · „Das Verbot braucht dafür eine eigene Suche nach“ | nein | Fitness Function prüft Entscheidung nur teilweise |
| U-3 | LOW | Eine Testfunktion, die Adapter in mehreren Paketen aufrufen, kann nicht in einer `_test.go` liegen. Die Ausnahmen für Testdateien greifen dort nicht, und die ADR nennt weder Ort noch Schicht, obwohl jedes Paket unter `src/` zu genau einer Schicht gehört. Das Vorbild m-trace führt für diesen Fall eine eigene Ausnahme | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), Maintainability | `docs/plan/adr/0005-solid-nahes-lint-profil.md` · „Er liegt als gemeinsame Testfunktion vor“ | nein; an der Datei `contract.go` des Vorbilds gelesen | Entscheidung lässt Ort offen |
| U-4 | LOW | `ireturn` erlaubt laut ADR die Schnittstellen der Portpakete. Der Modulvertrag aus SPEC-033 ist in Architektur §2 keinem Portpaket zugeordnet. Liegt er im Modell, wird jede benannte Zustandsfabrik gemeldet, die ihn zurückgibt, auch die des Testmoduls. Die ADR nennt den Fall nicht | SPEC-033, Architektur §2 | `docs/plan/adr/0005-solid-nahes-lint-profil.md` · „`ireturn` erlaubt die Schnittstellen der Portpakete“ | nein; am Quelltext von ireturn gelesen | Regel trifft vorgesehenes Muster |
| U-5 | LOW | Für golangci-lint verlangt die ADR eine Pin-Zeile, nennt aber keine Datei, die den Pin trägt, und keinen Bezugsweg. Für Go ist die Pin-Stelle mit `go.mod` festgelegt, für `a-check` der Bezug als Folgepflicht benannt. Eine Installation über Go oder einen Paketmanager am Host schließt AGENTS.md aus | AGENTS.md §3.1, LH-RB-02 | `docs/plan/adr/0005-solid-nahes-lint-profil.md` · „**Ausführung.** golangci-lint läuft am Host“ | nein | Bezugsweg des Werkzeugs offen |
| U-6 | LOW | Die ADR legt Linter und Schwellen fest, nicht die Regelliste von `revive` und nicht die Muster von `forbidigo`. Die Vorbilder unterscheiden sich darin: Vier führen dieselbe `revive`-Liste mit `unused-receiver`, k-deskflight und m-trace keine. k-deskflight verbietet zusätzlich `panic`. Welche Regeln gelten, bleibt damit offen, und das spätere Weglassen einer Regel ist nicht als Lockerung erkennbar | AGENTS.md §3.6 | `docs/plan/adr/0005-solid-nahes-lint-profil.md` · „dieselben 27 Linter und dieselben Schwellen“ | nein | Festlegung unvollständig |
| U-7 | LOW | `make environment-check` ruft Go weiter ohne `GOTOOLCHAIN=local` auf. Ist am Host 1.26 installiert und 1.27.3 gepinnt, wechselt Go dort auf die nachgeladene Fassung, und der Check meldet grün. `make pin-check` macht den Lauf trotzdem rot. Die ADR nennt diese Lücke des ersten Checks nicht, die Folgepflicht umfasst nur Build und Tests | [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), LH-RB-02 | `docs/plan/adr/0004-pruefung-der-sollwerte.md` · „Build und Tests setzen ebenfalls `GOTOOLCHAIN=local`“ | nein; Gegenprobe 6, env 0 | Grenze des Sensors nicht benannt |
| U-8 | LOW | Der Kommentar sagt dieselben Mengen wie `environment-check` zu. Das Skript ist strenger: Es verlangt bei Wert-Soll eine führende Ziffer und lehnt doppelte Werkzeuge ab. Beides endet hier mit 2, dort mit 1 oder 0 | AGENTS.md §3.7 | `tools/harness/pin-check.sh` · „geschlossenen Mengen wie environment-check“ | nein; Gegenproben 11 und 12 | Kommentar sagt mehr zu als der Code |
| U-9 | INFO | Ein Werkzeug mit Prüfform `Mindestversion` und Pin-Stelle wird rot, sobald die installierte Version neuer ist. Das folgt dem Wortlaut von SPEC-112 und betrifft heute keine Zeile, die Sensor-Datei nennt es nicht | SPEC-112 | `tools/harness/pin-check.sh` · `befund "$w" "Soll $pin, Ist $ist"` | nein; Gegenprobe 22 | Grenze des Sensors nicht benannt |

## Antworten auf die Prüffragen

**Gemeinsames Profil.** Die Aussage stimmt. Die Schnittmenge der sechs Vorbilder umfasst genau 27 Linter und ist mit
der Liste der ADR identisch. Alle neun Schwellenwerte sind in allen sechs gleich. `gomodguard_v2` führen fünf
Vorbilder, `nolintlint` drei, die ADR weist beide zutreffend als Zusatz aus. Eine Freigabeliste führt nur
odata-recorder. d-check und ai-harness-init sperren einzelne Module, k-deskflight und m-trace setzen nichts.
Testdateien nehmen vier Vorbilder von `funlen` aus, k-deskflight und m-trace nicht. Weitere Unterschiede: U-6.

**Zuordnung zu SOLID.** Sie trägt für S, O, I und D als Sammlung von Anzeichen, so formuliert es auch die ADR. Für L
fehlt der Modulvertrag (U-1). Die sieben Operationen aus SPEC-033 sind richtig gezählt.

**Widersprüche.** Einen direkten Widerspruch zu den übrigen ADRs, zur Architektur oder zur Spezifikation enthält
die ADR nicht. Reibung besteht in U-3 und U-4. `depguard` fehlt zu Recht, weil
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) die Kanten mit `a-check` prüft.

**Form nach Modul 4.** Vier Alternativen mit Abwägung und beobachtbare Trigger liegen vor. Die Schema-Prüfung ist
nach dem Quelltext von 2.15.0 ohne Netz möglich. Die Fitness Function ist wegen U-1 und U-2 unvollständig.

**Annahme der ADRs aus fachlicher Sicht.** Die Entscheidung trifft der Auftraggeber.

| ADR | Einschätzung |
|---|---|
| [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | annehmbar. Der Bezug von `a-check` ist offen, dafür bestehen Folgepflicht, Ersatz und Trigger |
| [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) | annehmbar, kein offener Befund |
| [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) | annehmbar, S-1, S-2 und T-10 sind behoben |
| [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) | annehmbar. U-7 sollte vorher entschieden sein, weil der Text danach fest ist |
| [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) | noch nicht. U-1 steht dagegen, U-2 bis U-6 lassen sich nach `Accepted` im Text nur per Folge-ADR klären |

Die ersten drei ADRs sind hier auf Verträglichkeit mit den beiden Commits geprüft, nicht erneut vollständig. Ihre
Einzelprüfung steht in den Vorläufen.

## Gegenproben

Alle Läufe fanden an Kopien unterhalb von `mktemp -d` statt, wo nötig mit einem Probewerkzeug. „pin“ steht für
`pin-check.sh`, „env“ für `environment-check.sh`, angegeben sind die Exitcodes der Skripte.

| Nr. | Fall | pin | env |
|---|---|---|---|
| 1 | unveränderter Stand | 0 | 0 |
| 2 | d-check meldet 0.93.0 | 1 | 0 |
| 3 | d-check fehlt | 1 | 1 |
| 4 | `optional`, Version unlesbar | 1 | 0 |
| 5 | `optional`, fehlt | 0 | 0 |
| 6 | Werkzeug wechselt ohne `GOTOOLCHAIN=local` auf den Pin | 1 | 0 |
| 7 | unbekannter Pflichtgrad | 2 | 2 |
| 8 | unbekannte Prüfform | 2 | 2 |
| 9 | Tippfehler `abgeleitete:` | 2 | 2 |
| 10 | leerer Werkzeugname | 2 | 2 |
| 11 | Soll mit vorangestelltem `v` | 2 | 1 |
| 12 | Werkzeug doppelt | 2 | 0 |
| 13 | `Anwesenheit` mit Wert-Soll | 2 | 2 |
| 14 | Fähigkeit ohne Probenkennung | 2 | 2 |
| 15 | letzte Spalte leer | 2 | 2 |
| 16 | Werkzeug liest die Standardeingabe, danach Pflichtzeile ohne Pin | 1 | 0 |
| 17 | Version mit angehängtem Komma | 0 | 0 |
| 18 | Ist 1.27.30 bei Pin 1.27.3 | 1 | 1 |
| 19 | Version mit angehängtem `.`, `)` oder `+build` | je 1 | je 0 |
| 20 | Ausgabeform von golangci-lint, mit und ohne `v` | je 0 | je 0 |
| 21 | Version nur auf der Fehlerausgabe | 1 | 1 |
| 22 | `Mindestversion` mit Pin, Ist neuer | 1 | 0 |
| 23 | Tag in `d-check.mk` auf 0.95.0 | 1 | 0 |
| 24 | Zweig für alte Bash durch geänderte Bedingung erzwungen | 2 | 0 |
| 25 | leeres Inventar | 2 | 2 |
| 26 | Inventar mit CRLF | 0 | 0 |

Falsches Grün trat in `pin-check.sh` in keinem Fall auf. Dazu kam ein Auszählen der Linter und Schwellen aus den
sechs Vorbildern. Die Fälle zu fehlender Pin-Datei, doppeltem Treffer und ungültigem Ausdruck liefen nicht erneut,
dieser Teil des Skripts ist unverändert.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `tools/harness/` | Befunde U-8 und U-9. Lesen, Vergleich und Ausgänge ohne Befund |
| `docs/plan/adr/` | Befunde U-1 bis U-7. Index, Status und die Felder `Bezug` und `Schärft` ohne Befund |
| `spec/` | SPEC-112 stimmt mit dem Skript überein, ohne Befund |
| `harness/` | `MR-002`, Index und Sensor-Datei geprüft, ohne Befund außer dem Hinweis in U-9 |

`make gates` lief vor dem Anlegen dieses Reports auf `f59d465` ohne Befund.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 7 |
| INFO | 1 |

T-1 bis T-11 sind behoben.

**Finding-Klassen dieses Laufs:** Fitness Function prüft Entscheidung nur teilweise · Entscheidung lässt Ort offen ·
Regel trifft vorgesehenes Muster · Bezugsweg des Werkzeugs offen · Festlegung unvollständig ·
Grenze des Sensors nicht benannt · Kommentar sagt mehr zu als der Code

## Verdikt

**Merge-blockierend:** ja — U-1. Der Befund betrifft nur
[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) aus `f59d465`. Commit `f1a8e32` ist für sich nicht blockiert.

**Übergabe:** Findings gehen an den Implementer. Der Report ist ein Lauf-Beleg und ersetzt keine
Verifikation gegen die Anforderungen.
