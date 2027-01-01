# Review-Report: slice-pegel-planung — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-planung`, Diff `0f86255..c3df765` (Spezifikation `08e110c`, Plan `efabe6f`,
Code `c3df765`)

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

- Slice-Plan `slice-pegel-planung`, dazu `slice-pegel-lauf`, `slice-pegel-lesebetrieb`, `slice-pegel-auftrag`,
  `slice-pegel-abruf` und `slice-pegel-ansicht` in `open/`
- Entscheidung des Auftraggebers: Eine zu lange Aufnahme startet mit Hinweis und liefert ein Teilergebnis
- Auslegung des Implementers, hier mitgeprüft: Der bei der Annahme ersetzte Stand zählt als frei
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
  [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)
- [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag),
  [SPEC-011](../../spec/specification.md#4-fehler-codes-und-logging-felder),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
  [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-070](../../spec/specification.md#3-defaults-und-konstanten)
- Architektur §1 und §2 mit ARC-003
- `AGENTS.md` §3
- Beobachtungen `BEO-GES/pruefung-laesst-umwege-offen`, `BEO-GES/pruefung-sperrt-zulaessigen-code` und
  `BEO-GES/zaehlung-unter-speicherbedarf`
- Report zu `slice-pegel-ergebnisziel`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Der Vertragstest vergleicht `Umfang` nur mit Läufen bis zum größeren Wert aus 4096 und 3 · Latenz + 64 Frames und nur mit einem Signal. Ohne Befund blieben eine Angabe, die ab 5000 Frames nicht mehr wächst, eine mit mehr Frames zeitweise kleinere und eine zu kleine Obergrenze bei einem signalabhängigen Modul. Ein solches Modul kann für eine lange Aufnahme keinen Hinweis erhalten, der Lauf endet dann unangekündigt mit SPEC-014. Die „GRENZE“ des Pakets nennt nur den zu großen Umfang. Das Pegelmodul ist nicht betroffen. | `AGENTS.md` §3.8, Plan §3 und §6 | `src/hexagon/model/modul/vertrag/operationen.go` · „for _, a := range p.frisch(0, frames, signalA)“ (Zeile 264) | ja — Proben P-1 und P-2, der Vertragstest bleibt mit dem Verstoß ohne Befund | Vertragstest hält neue Zusage nur zum Teil |
| F-2 | LOW | Der Bedarf gilt nur, wenn kein Text länger als 64 Byte ist. Das steht allein an `GroesseUmfang`. Der Modulvertrag nennt die Bedingung nicht, und der Vertragstest meldet ein Modul mit Texten von 200 Byte nicht. Hat jeder der drei Werte einen solchen Text, zählt die Ablage 1000 statt 592 Byte, der Hinweis nennt dann eine zu große Länge oder fehlt. Kein Modul im Repo ist betroffen. | `AGENTS.md` §3.8, [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) | `src/hexagon/model/ergebnis/groesse.go` · „wenn kein Text länger als“ (Zeile 28) | ja — Probe P-1, der Vertragstest bleibt ohne Befund | Voraussetzung eines Vertrags nur an der Hilfsfunktion |
| F-3 | LOW | Der neue Absatz sagt den Hinweis im Auftragsstatus zu. Die Tabellenzeile zu `GET /jobs/{id}` im selben Abschnitt zählt die Angaben ab der Annahme auf und nennt ihn nicht, Feldname und Form fehlen. `slice-pegel-abruf` soll ihn ausgeben, ohne dass die Spezifikation die Form festlegt. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) | `spec/specification.md` · „Der Auftragsstatus nennt den Hinweis ab der Annahme“ | nein — gelesen | Zwei Stellen der Spezifikation uneinig über Inhalt |
| F-4 | INFO | `Umfang` ist eine Obergrenze. Bei einem signalabhängigen Modul ist `Reicht` deshalb nur eine sichere Länge, und der Hinweis kann erscheinen, obwohl alles passt. Kommentar und Spezifikation sprechen von der größten passenden Länge und davon, dass die Ergebnisse nicht passen. Beim Pegelmodul stimmt beides überein. Das gehört zum zweiten Risiko in Plan §6. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) | `src/hexagon/model/auftrag/auftrag.go` · „Platzhinweis heißt, dass die Ergebnisse der ganzen Quelle“ | nein — gelesen | Obergrenze als genauer Wert beschrieben |
| F-5 | INFO | Bei weniger als 4096 Byte Platz liefert die Planung einen Plan mit `Reicht` 0. Zugesagt ist, dass der Auftrag startet und mit Teilstand endet, die Ablage lehnt aber schon das Eröffnen ab. Ein negativer Platz außer −1 wirkt ebenso, −1 bedeutet „ohne Grenze“. Eine negative Länge lehnt die Planung dagegen ab. Mit 64 MiB je Sitzung und entferntem altem Stand tritt das nicht ein. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) | `src/hexagon/model/auftrag/auftrag.go` · „trotzdem starten und endet an der Grenze mit einem Teilstand“ | nein — Probe P-3, Ablage gelesen | Randwert des Platzes ohne eigene Regel |
| F-6 | INFO | Der Kommentar sagt ohne Einschränkung zu, dass der Bedarf nicht überläuft. Mit dem größten `int64` als Platz und 2⁶⁰ Frames läuft er über, der Hinweis fehlt dann. Erreichbar ist das nur, wenn ein Aufrufer statt `OhneGrenze` einen sehr großen Platz nennt. | Maintainability | `src/hexagon/services/planung/planung.go` · „Auch bei der größten angegebenen Länge läuft er so nicht“ | nein — Probe P-3 | Zusage im Kommentar ohne ihre Voraussetzung |
| F-7 | INFO | Ein Modul mit Abhängigkeit endet mit „nicht verfügbare Vorleistung: a“, auch wenn `a` registriert und im selben Auftrag gewählt ist. Die Ablehnung selbst entspricht Plan §1, der genannte Grund stimmt in diesem Fall nicht. | Maintainability | `src/hexagon/services/planung/planung.go` · „nicht verfügbare Vorleistung: %s“ | nein — Probe P-3 | Meldung nennt falschen Grund |
| F-8 | INFO | Die Spezifikation bindet beim Planen je Eingabespur eine Betriebsart und im Auftrag die Ausgabeziele. Beides fehlt im Plan, und die „GRENZE“ des Pakets nennt nur Seeds, Ressourcen und Budgets. Die Betriebsart führt `slice-pegel-lesebetrieb`. | [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering), [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag) | `src/hexagon/model/auftrag/auftrag.go` · „GRENZE: Seeds, Ressourcen und Budgets für Zeit“ | nein — gelesen | Grenze unvollständig genannt |

## Auslegung und Spezifikation

**Ersetzter Stand zählt als frei:** Die Auslegung ist haltbar.
[LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) hält das Ergebnis bis zur Annahme des
Folgeauftrags abrufbar, und nach
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) ersetzt ein
angenommener Lauf den alten Stand. Die Sitzung hat einen Ausführungsplatz, der ersetzte Stand ist also immer beendet.
Die gemeinsame Grenze aus [SPEC-070](../../spec/specification.md#3-defaults-und-konstanten) bleibt gültig, sofern der
alte Stand vor dem Eröffnen des neuen entfernt ist. Diese Reihenfolge führt `slice-pegel-auftrag` §6 als Risiko.

**Hinweis statt Ablehnung:** Die Entscheidung steht gleichlautend in
[SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) und
[SPEC-011](../../spec/specification.md#4-fehler-codes-und-logging-felder). Für andere Grenzen vor dem Start gilt die
Ablehnung weiter. Ein Widerspruch zum Lastenheft besteht nicht: Die „zu große Datei“ aus
[LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) betrifft die Dateigröße und bleibt ein
Fehler, der Teilstand ist als unvollständig gekennzeichnet. Uneinig ist die Spezifikation nur in F-3.

## Belege

Alle Proben liefen über `make` in zwei Kopien von `c3df765`, die danach gelöscht wurden. Ohne Änderung waren dort grün:
`make test`, `make arch-check`, `make lint`, `make core-check` und `make full-check`. Nach einer Unterbrechung der
Sitzung stimmten beide Kopien bis auf Bauergebnisse und geholte Werkzeuge mit `c3df765` überein, diese fünf Läufe
wurden danach wiederholt. Die Proben P-1 bis P-5 waren vor der Unterbrechung vollständig beendet.

- **P-1, falsche Angaben beim Pegelmodul.** Hüllen um das Modul, geprüft mit dem Vertragstest. Kein Befund: Umfang
  wächst ab 5000 Frames nicht mehr, Umfang schwankt (bei Fenster 1024 und Schrittweite 256), Texte mit 200 Byte.
  Gemeldet: Restfenster fehlen, nur volle Fenster gezählt, Überdeckung nicht berücksichtigt.
- **P-2, signalabhängiges Modul.** Das Modul für Durchgänge aus dem Vertragstest kann bei jedem zweiten Frame eine
  Ausgabe liefern. Mit einer Angabe von einer Ausgabe je 3, 4 oder 8 Frames bleibt die Befundliste leer, erst je 50
  Frames entsteht ein Befund.
- **P-3, Randwerte der Planung.** Platz 100, −2 und −4096: `Reicht` 0. Platz −1: kein Hinweis. Platz 2⁶³ − 1 bei 2⁶⁰
  und 2⁶³ − 1 Frames: kein Hinweis. Module `c` und `a` zusammen: „nicht verfügbare Vorleistung: a“.
- **P-4, Nachrechnung des Hinweises.** 20 000 zufällige Aufträge aus Pegelmodul und einem zweiten Modul, verglichen mit
  einer Suche Frame für Frame: alle gleich, 9411 davon mit Hinweis.
- **P-5, Verstöße in Planung und Zählung.** Jeweils rot: ohne Reserve für den Abschluss, falsche Version,
  Abhängigkeit angenommen, Auswahl des Aufrufers umsortiert, Messwerte nicht gezählt, Restfenster nicht gezählt, vier
  statt drei Werte je Messung.

Nachgerechnet: (67 108 864 − 4096) / 592 ergibt 113 352 Messungen, bei zwei Kanälen 56 676 Fenster und 58 036 224
Frames. Die Planung nennt genau diesen Wert.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/auftrag` | geprüft, ohne weiteren Befund als F-4, F-5 und F-8: importiert nur das Modell, Hinweis zur API nach [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) vorhanden |
| `src/hexagon/model/ergebnis` | geprüft, ohne weiteren Befund als F-2: dieselben Konstanten wie in der Ablage |
| `src/hexagon/model/modul` | geprüft, ohne Befund: Fehler ohne Modul nennt nur Schlüssel und Grund |
| `src/hexagon/model/modul/vertrag` | geprüft, ohne weiteren Befund als F-1: Ein zulässiges Modul mit Obergrenze besteht |
| `src/hexagon/ports/driving` | geprüft, ohne Befund: eine Operation, nur das Modell importiert |
| `src/hexagon/services/planung` | geprüft, ohne weiteren Befund als F-6 und F-7: Kanten nach Architektur §2, kein Medienport, keine Unterscheidung nach Modulkennungen, Reihenfolge der Auswahl ohne Einfluss |
| `src/hexagon/services/analyse/pegel` | geprüft, ohne Befund: Umfang gleicht dem Lauf, auch mit Überdeckung, Pausen und Restfenstern |
| `src/bootstrap/full` | geprüft, ohne Befund: nur ein Test, er misst mit Pegelmodul und Ablage bis zur genannten Länge und einen Frame weiter |
| `.golangci.yml`, `.a-check.yml` | geprüft, ohne Befund: unverändert, beide Prüfungen grün, keine Direktive im Code |
| `spec/specification.md` | geprüft, ohne weiteren Befund als F-3: Zahlen stimmen, keine `ARC-*`-Kennung in der Änderung |
| `docs/plan/planning` | geprüft, ohne Befund: Verschiebungen als eigene Commits, Zustandsfeld der Roadmap ohne Chronik, Folge-Slices nennen den Hinweis |

**Nicht geprüft:** `make gates` als Ganzes, `make web-check`, `make web-bundle-check` und `make browser-check` (die
Kopien lagen ohne installierte Pakete vor, der Diff berührt die Web-Oberfläche nicht), gleichzeitige Aufrufe der
Planung, Ausführung auf arm64, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 2 |
| INFO | 5 |

**Finding-Klassen dieses Laufs:** Vertragstest hält neue Zusage nur zum Teil · Voraussetzung eines Vertrags nur an der
Hilfsfunktion · Zwei Stellen der Spezifikation uneinig über Inhalt · Obergrenze als genauer Wert beschrieben · Randwert
des Platzes ohne eigene Regel · Zusage im Kommentar ohne ihre Voraussetzung · Meldung nennt falschen Grund · Grenze
unvollständig genannt

Die Klasse von F-1 trat schon im Review zu `slice-pegel-ergebnisziel` auf, dort als F-4.

## Verdikt

**Merge-blockierend:** ja, wegen F-1.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
