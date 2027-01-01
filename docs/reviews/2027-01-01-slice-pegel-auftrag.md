# Review-Report: slice-pegel-auftrag — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** Diff `d2da9b4..022c088` mit Spezifikation (`bc37d00`), Plan (`bed4fe7`) und Umsetzung (`022c088`)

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

- Slice-Plan `slice-pegel-auftrag`, dazu `slice-pegel-abruf` als Nachfolger
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
  [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)
- [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-024](../../spec/specification.md#spec-024--lokale-datenhaltung),
  [SPEC-011](../../spec/specification.md#4-fehler-codes-und-logging-felder), SPEC-124 und SPEC-125
- `AGENTS.md` §3
- Report zu `slice-pegel-upload` vom selben Tag

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Nach dem Beginn des Serverendes startet noch ein Lauf. Die Sperre greift nur beim Reservieren. Eine schon reservierte Übertragung läuft bis zu 2 s weiter (`endfrist`). Kommt sie in dieser Zeit an, startet der Kern, der neue Lauf ersetzt den letzten Stand, und der Browser erhält 202. Die Spezifikation verlangt 503 ohne Start und den Abbruch aktiver Arbeit. Der Lauf wird danach sofort abgebrochen, Dateien bleiben nicht liegen (P-1). | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Zeile „Serverende hat begonnen“ und Abschnitt „Abbruch und Aufräumen“ | `src/adapters/driving/web/auftraege.go` · „kennung, _, err := a.betrieb.StarteQuelle(a.dateien.pfad(eingang.datei), wunsch)“ (Z. 181) | ja, mit einem Test, der die Übertragung nach dem Ende abschließt. Die vorhandenen Tests decken den Fall nicht ab | Sperre prüft nur am Eingang |
| F-2 | LOW | Scheitert das Löschen nach einer abgebrochenen oder abgelehnten Übertragung, bleibt die Aufnahme bis zum Programmende liegen, ohne dass jemand es erfährt. Der Löschfehler gelangt in die Fehlerkette, `uebertragungsfehler` verwirft ihn. Nach Messung und gescheitertem Start meldet `entferne` denselben Fehler dagegen (P-2). Der Kommentar „Nach einem Fehler ist die Datei entfernt“ sagt mehr zu. | [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz), `AGENTS.md` §3.7 | `src/adapters/driving/web/formular.go` · „err = errors.Join(err, entferneDatei(b.wurzel, e.datei))“ (Z. 90), ebenso `upload.go` · „return "", errors.Join(err, entferneDatei(b.wurzel, kennung))“ | ja, mit einem Test ohne Schreibrecht im Laufverzeichnis | Störung beim Aufräumen bleibt ohne Meldung |
| F-3 | LOW | Steht ein Ressourcenteil vor dem Profil, nennt die Ablehnung eine falsche Ursache: „Auftragsprofil nennt keine Ressource zu diesem Formularteil“. Das Profil ist dann noch nicht gelesen und kann die Ressource nennen. Die Reihenfolge der Teile ist laut Spezifikation frei. Status 422 und Code stimmen. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Abschnitt „Auftragsformular“ | `src/adapters/driving/web/formular.go` · „Message: "Auftragsprofil nennt keine Ressource zu diesem Formularteil",“ (Z. 134) | ja, mit einem Testfall in dieser Reihenfolge | Diagnose nennt ungeprüfte Ursache |
| F-4 | LOW | Zwei neue Zusagen hält kein Test: dass der Server den Rest nur bis zur Dateigrenze liest und dass er eine nicht entfernte Datei nach der Messung meldet. Beide Änderungen blieben grün (P-3). | `AGENTS.md` §3.8 | `src/adapters/driving/web/auftraege.go` · „io.Copy(io.Discard, io.LimitReader(rest, grenze))“ (Z. 91) und „a.meldungen.Printf("hochgeladene Datei nicht entfernt: %v", err)“ | ja, durch Gegenprobe in `make test` | Test hält neue Zusage nur zum Teil |
| F-5 | INFO | Für `slice-pegel-abruf`: Der alte Ergebnisstand entfällt in `Eroeffne`, die alte Kennung in der Steuerung und in `last_job` erst danach. Kurz nennt `GET /api/jobs` also einen Lauf, dessen Ergebnis schon fehlt. Außerdem bleibt der Platz nach dem Ende der Messung belegt, bis die Datei entfernt ist. Ein Start gleich nach gemeldetem Ende kann 409 erhalten, seine Nummer bleibt frei. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) | `src/hexagon/services/steuerung/steuerung.go` · „delete(s.laeufe, plan.Ersetzt)“, `src/adapters/driving/web/auftraege.go` · „_, _ = a.betrieb.Lies(kennung)“ | nein — die Routen für Status und Ergebnis fehlen noch | Zwischenstand beim Ersetzen beobachtbar |
| F-6 | INFO | `teilZu` ordnet nur Rate und Kanäle der Datei zu. Die Dateigröße meldet der WAV-Leser mit dem Schlüssel `bytes`, das ergäbe `part` = `profile`. Heute ist der Fall nicht erreichbar, weil die Annahme mit derselben Grenze vorher 413 liefert. | Maintainability | `src/adapters/driving/web/ablehnung.go` · „if schluessel == modul.SchluesselRate“ (Z. 105), `src/adapters/driven/medien/container.go` · „return ueberGrenze("bytes",“ | nein — im Programm nicht auslösbar | Zuordnung nennt nur einen Teil der Fälle |

## Geprüfte Abläufe ohne Befund

- **Gleichzeitige Starts:** Prüfen und Belegen der Nummer liegen unter einer Sperre. 8 Klienten mit je 40 Starts, unter
  dem Race Detector: 88-mal 202, 154-mal 200, 78-mal 409. Jede Nummer wurde höchstens einmal angenommen, der Kern
  startete genau 88-mal.
- **Programmende:** Während Start und Messung bricht der Lauf ab. Der Zugang wartet auf das Ende des Lesens, bevor er
  den Bereich räumt. Nach `beende` kommt keine Belegung hinzu, die Wartegruppe ist damit richtig benutzt.
- **Formulargrenze:** 800 Formulare genau an der Grenze und ein Byte darüber, mit Dateiinhalten ähnlich der Trennzeile
  und wechselnder Stückelung: stets 202 oder 413 wie erwartet. Der Kommentar zur Zählweise trifft zu. Ein Nachspann
  hält den Platz nicht auf.
- **Ersetzen im Kern:** Nur ein beendeter Lauf weicht. Prüfung und Austausch in der Ablage liegen unter einer Sperre,
  jede Ablehnung lässt alle Stände stehen. Der Vertragstest erkennt acht verschiedene Verstöße.
- **Datenschutz:** Antworten und Meldungen nennen weder Pfad noch Dateinamen. Der WAV-Leser entfernt den Pfad aus
  Systemfehlern. Auftragskennungen in Meldungen zu Status 500 kennt die Sitzung bereits.

## Belege

Die Proben liefen in einer Kopie von `022c088` über `make` mit eigenem Cache-Verzeichnis, bei hoher Last des Rechners.
Die Kopie ist gelöscht.

- **P-1, Ende während der Übertragung.** 20 000 Bytes gesendet, Ende ausgelöst, Listener geschlossen, nach weiteren
  100 ms den Rest gesendet: Antwort 202 mit `lauf-1`, ein Kernstart.
- **P-2, Löschen ohne Recht.** Laufverzeichnis während der Übertragung ohne Schreibrecht, Verbindung getrennt: Der Platz
  wird frei, die Datei liegt weiter neben der Marke, die Ausgabe des Zugangs bleibt leer.
- **P-3, Verstöße im Code.** 11 Änderungen einzeln, geprüft mit den Auftragstests des Pakets `web`.

  | Ergebnis | Änderung |
  |---|---|
  | rot | kein Abbruch nach später Annahme, kein Abbruch beim Ende, kein Warten auf die Messung, Lesefehler im Teilkopf vergessen, Dateibytes mitgezählt, Datei vor der Messung entfernt, kein Ersetzen, Antwort nicht sofort gesendet |
  | grün | Rest ohne Grenze (F-4), Löschfehler ohne Meldung (F-4), Platz frei vor dem Löschen (ohne Folge, keine Zusage) |

- **P-4, Formen der Anfrage.** Chunked, `Expect: 100-continue` und HTTP/1.0 ergeben 202. Ein Vorspann aus einer Zeile
  mit 80 000 Bytes ergibt 400.
- **P-5, Sensoren in der Kopie.** `make race-check`, `make lint` und `make arch-check` grün. Die vier Tests des
  Full-Programms zu Auftrag und Ende bestanden in vier Durchgängen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web` | geprüft, ohne weiteren Befund als F-1 bis F-6 |
| `src/adapters/driving/web/ui` | gelesen, ohne Befund: Form von `last_job` stimmt mit Server und Spezifikation überein, jede fehlende Angabe wird abgelehnt |
| `src/hexagon` | geprüft, ohne weiteren Befund als F-5 |
| `src/adapters/driven/speicher` | geprüft, ohne Befund |
| `src/bootstrap` | geprüft, ohne Befund: Ablage und Auftrag verwenden dieselbe Grenze, Steuerung und Lesebetrieb dieselben Läufe |
| `spec/specification.md` | geprüft, ohne Befund: keine `ARC-*`-Kennung, Historie ergänzt, neue Statuszeilen ohne Widerspruch zum Bestand |
| `README.md`, `README.de.md`, `harness/README.md` | geprüft, ohne Befund: Der beschriebene Stand trifft zu |
| `docs/plan/planning` | geprüft, ohne Befund: Verschiebungen als eigene Commits, Zustandsfelder ohne Chronik |

**Nicht geprüft:** `make gates` als Ganzes, `make web-check`, `make web-bundle-check` und `make browser-check`, also
auch nicht, ob das Bündel zu den Quellen passt. Ferner arm64, Dateien nahe 4 GiB, ein wirklich voller Datenträger, die
Frist von 30 s in voller Länge und die Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 3 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Sperre prüft nur am Eingang · Störung beim Aufräumen bleibt ohne Meldung · Diagnose
nennt ungeprüfte Ursache · Test hält neue Zusage nur zum Teil · Zwischenstand beim Ersetzen beobachtbar · Zuordnung
nennt nur einen Teil der Fälle

„Test hält neue Zusage nur zum Teil“ trat schon im Review zu `slice-pegel-upload` auf und gehört zu
`BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** ja, wegen F-1. Der Schaden ist klein, weil das Programm ohnehin endet und alles entfernt. Das
Verhalten widerspricht aber einer Zeile, die derselbe Diff in die Spezifikation aufnimmt.

**Übergabe:** F-1 bis F-4 und F-6 gehen an den Implementer, F-5 an `slice-pegel-abruf`. Die Finding-Klassen gehen in die
Slice-Closure §7. Der Report ersetzt keine Verifikation gegen die DoD.
