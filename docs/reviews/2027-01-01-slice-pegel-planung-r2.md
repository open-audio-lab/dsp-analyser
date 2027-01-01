# Review-Report: slice-pegel-planung, Nachprüfung — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-planung`, Commit `fc74689` (Diff `ee411f3..fc74689`), der F-1 bis F-8 aus
`2027-01-01-slice-pegel-planung.md` und V-1 bis V-4 aus `2027-01-01-slice-pegel-planung-verifikation.md` beheben soll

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

- Slice-Plan `slice-pegel-planung`, dazu `slice-pegel-abruf` in `open/`, und die beiden oben genannten Reports
- Entscheidung des Auftraggebers: Eine zu lange Aufnahme startet mit Hinweis und liefert ein Teilergebnis
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [SPEC-011](../../spec/specification.md#4-fehler-codes-und-logging-felder),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)
- `AGENTS.md` §3, vor allem §3.7 und §3.8

---

## Stand der früheren Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1, V-1 | behoben | Der Vertragstest meldet jetzt den Umfang, der ab 5000 Frames nicht mehr wächst, den schwankenden und beim signalabhängigen Modul die Angabe von einer Ausgabe je 8 Frames. Je 3 oder 4 Frames und ein Stillstand erst ab 2 000 000 Frames bleiben ohne Befund. Die „GRENZE“ des Pakets nennt beides und verlangt dafür eine eigene Prüfung im Modul. Rest siehe N-1 |
| F-2 | behoben | `modul.Umfang` nennt die Grenze von 64 Byte und die Folge. Der Vertragstest meldet lange Texte weiter nicht, sein Paketkommentar sagt das |
| F-3 | behoben | Die Tabellenzeile zu `GET /jobs/{id}` in [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) legt `result_fit_frames` mit Einheit und JSON-null fest, die Historie nennt das Feld |
| F-4 | teilweise | `Reicht` nennt jetzt den Fall der Obergrenze. Der erste Satz zu `Platzhinweis` und der Absatz „Lange Aufnahmen“ sagen weiter ohne Einschränkung, dass die Ergebnisse nicht passen und die Länge die größte ist. Beim Pegelmodul stimmt das |
| F-5, V-2 zum Platz | teilweise | Ein negativer Platz wird mit [SPEC-011](../../spec/specification.md#4-fehler-codes-und-logging-felder) abgelehnt, der Test dazu wird ohne die Prüfung rot. Unter 4096 Byte nennt `Reicht` den fehlenden Platz für den Abschluss, `Platzhinweis` sagt aber weiter Start und Teilstand zu. Mit 64 MiB je Sitzung tritt das nicht ein |
| F-6, V-2 zum Überlauf | behoben | Der Platz ist bis 2⁶⁰ Byte ohne Überlauf zugesagt, `TestPlatzhinweis` prüft genau diesen Wert mit der größten Länge |
| F-7 | behoben | Die Meldung lautet „Vorleistung wird nicht unterstützt: a“ und stimmt auch, wenn `a` gewählt ist |
| F-8, V-3 | behoben | Die „GRENZE“ des Pakets `auftrag` nennt Betriebsart und Ausgabeziele |
| V-4 | behoben | Keine geänderte Go-Zeile ist länger als 120 Zeichen |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | INFO | Über der Probenlänge prüft der Test nur um jede Verdopplung, ob der Umfang wächst. Die „GRENZE“ des Pakets nennt für lange Aufnahmen nur, ob er reicht, nicht ob er dazwischen kleiner wird. Die Suche der Planung setzt das Wachsen voraus. Zu den Nachbarn der Verdopplung gibt es kein fehlerhaftes Testmodul: Ohne beide Zeilen bleibt `make test` grün. | `AGENTS.md` §3.8 | `src/hexagon/model/modul/vertrag/operationen.go` · „wachsend(frames - 1)“ (Zeile 268) | ja — Probe P-2, `make test` bleibt ohne die Zeilen grün | Vertragstest hält neue Zusage nur zum Teil |

## Belege

Alle Proben liefen über `make` in zwei Kopien von `fc74689`, die danach gelöscht wurden. Ohne Änderung waren dort grün:
`make test`, `make arch-check`, `make lint`, `make core-check` und `make full-check`.

- **P-1, frühere Proben zu F-1 und F-2 wiederholt.** Mit Fenster 1024 und Schrittweite 1024 oder 256:

  | Falsche Angabe | Vorher | Jetzt |
  |---|---|---|
  | Umfang wächst ab 5000 Frames nicht mehr | kein Befund | gemeldet bei 12 288 Frames |
  | Umfang schwankt | bei Schrittweite 256 kein Befund | gemeldet bei 7 Frames |
  | Signalabhängiges Modul, Schwelle 0, eine Ausgabe je 8 Frames | kein Befund | gemeldet bei 4096 Frames |
  | Dasselbe Modul, eine Ausgabe je 3 oder 4 Frames | kein Befund | kein Befund, als Grenze genannt |
  | Umfang wächst ab 2 000 000 Frames nicht mehr (M-21) | kein Befund | kein Befund, als Grenze genannt |
  | Texte mit 200 Byte | kein Befund | kein Befund, als Grenze genannt |

  Das unveränderte Pegelmodul und das Modul mit Obergrenze bleiben ohne Befund. Mit Fenster 192 000 und Schrittweite
  3000 besteht das Pegelmodul ebenfalls, der Vertragstest braucht dafür 17,7 Sekunden.
- **P-2, Verstöße in der Änderung.** Rot: ohne zweites Signal, ohne dreifache Probenlänge, ohne Prüfung an jedem Frame,
  ohne Ablehnung des negativen Platzes. Grün: ohne die Nachbarn der Verdopplung (N-1).

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/auftrag` | geprüft, ohne neuen Befund, Rest aus F-4 und F-5 |
| `src/hexagon/model/modul` | geprüft, ohne Befund: nur Kommentar geändert, er entspricht der Zählweise der Ablage |
| `src/hexagon/model/modul/vertrag` | geprüft, ohne weiteren Befund als N-1 |
| `src/hexagon/services/planung` | geprüft, ohne Befund: neue Ablehnung vor der Bindung, −1 bleibt „ohne Grenze“ |
| `spec/specification.md` | geprüft, ohne neuen Befund: Feldname nur einmal vergeben, keine `ARC-*`-Kennung in der Änderung |
| `docs/plan/planning` | nicht geändert, `slice-pegel-abruf` führt den Hinweis im Status schon |

**Nicht geprüft:** `make gates` als Ganzes, `make web-check`, `make web-bundle-check` und `make browser-check` (die
Kopien lagen ohne installierte Pakete vor, der Commit ändert keine Web-Datei), gleichzeitige Aufrufe der Planung,
arm64, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Vertragstest hält neue Zusage nur zum Teil

## Verdikt

**Merge-blockierend:** nein. F-1 bis F-3, F-6 bis F-8 sowie V-1, V-3 und V-4 sind behoben. F-4, F-5 und V-2 sind bis auf
Reste in Kommentar und Spezifikation behoben, alle drei sind INFO.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
