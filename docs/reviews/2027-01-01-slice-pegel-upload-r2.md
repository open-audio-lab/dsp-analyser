# Review-Report: slice-pegel-upload, zweiter Lauf — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** Korrekturen in `6305db4`, Diff `ed04c7c..6305db4` für `src`, `spec` und `docs/plan`. Vorgänger sind der
[erste Review](2027-01-01-slice-pegel-upload.md) (F-1 bis F-7) und die
[Verifikation](2027-01-01-slice-pegel-upload-verifikation.md) (V-1 bis V-3)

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

- Slice-Plan `slice-pegel-upload`, §6 von `slice-pegel-auftrag` und die beiden oben genannten Reports
- Angaben aus dem Auftrag: Der Besitzer des Laufverzeichnisses ist ungetestet, Reste ohne fertige Marke bleiben liegen
- [SPEC-024](../../spec/specification.md#spec-024--lokale-datenhaltung),
  [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) (Exitcodes),
  [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) und
  SPEC-117
- `AGENTS.md` §3, vor allem §3.7 und §3.8

---

## Stand der früheren Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1 | behoben, auf NFS nicht erprobt | Das Aufräumen öffnet die Marke zum Lesen und Schreiben, sie ist vor dem Entfernen geschlossen. Siehe N-1 und N-2 |
| F-2 | behoben | SPEC-067 und SPEC-117 nennen den Fall mit Exitcode 1, `TestEndeScheitert` hält den Fehler des Zugangs |
| F-3 | behoben bis auf (c) | (a), (b), (d), (e) und (f) färben `make test` jetzt rot (P-2). (c) Besitzer bewusst offen |
| F-4 | behoben | Kommentar im Indikativ |
| F-5 | bewusst offen | Risiko in `slice-pegel-auftrag` §6, Grenze und Frist sind dort richtig beschrieben |
| F-6 | bewusst offen | Reste ohne fertige Marke enthalten keine Aufnahme. Nicht davon erfasst ist die leere Marke nach einem Stromausfall, dort kann eine liegen. SPEC-024 sagt das Aufräumen nur für den Prozessabsturz zu |
| F-7 | geregelt | SPEC-024 nennt den relativen Pfad ungültig. Der Code lehnt ihn ab, ein Test dafür fehlt |
| V-1 | behoben bis auf den Besitzer | Marke vor Sperre und SIGTERM sind rot (P-2), Besitzer bewusst offen |
| V-2 | bewusst offen | Risiko in `slice-pegel-auftrag` §6, mit 400 statt 408 |
| V-3 | angenommen | wie F-6, erster Satz |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | LOW | Beide Korrekturen für NFS hält kein Test. Wird die Marke wieder nur lesend geöffnet oder beim Entfernen offen gehalten, bleibt `make test` grün. Dass NFS nicht erprobt ist, steht nur in den Reports, weder im Plan noch in der Spezifikation. | `AGENTS.md` §3.8 | `src/adapters/driving/web/bereich.go` · „os.O_RDWR, 0)“, „errors.Join(schliesseMarke(marke), entferneDatei(wurzel, markenname))“ | ja — Probe P-2 | Test hält neue Zusage nur zum Teil |
| N-2 | INFO | Auf NFS bleibt ein schmaler Rest von F-1 (b). Hält beim Ende ein gleichzeitig startendes Programm die Marke offen oder schreibt noch eine Übertragung, liegt kurz eine `.nfs…`-Datei im Verzeichnis. Das Ende meldet dann SPEC-117 mit Exitcode 1, und ein Verzeichnis ohne Marke bleibt. Eine Aufnahme bleibt nicht, NFS entfernt die Datei beim Schließen. | SPEC-024, SPEC-067 | `src/adapters/driving/web/bereich.go` · „return entferneDatei(ablage, name)“ | nein — hergeleitet, kein NFS vorhanden | Aufräumen hängt an Eigenschaft des Dateisystems |
| N-3 | INFO | Nach SPEC-024 hält der Lauf die Sperre „bis zu seinem Ende“. Jetzt gibt er sie kurz vorher frei, sobald alle Dateien entfernt sind. Folgen hat das keine, siehe unten. | SPEC-024 | `spec/specification.md` · „seinem Ende eine exklusive Sperre hält“ | nein — gelesen | Zwei Stellen uneinig über Zeitpunkt |

## Freigabe der Sperre vor dem Entfernen

Auf einem lokalen Dateisystem löscht die neue Reihenfolge nichts Falsches, und kein Lauf endet dadurch mit Fehler.

- Beim Freigeben sind alle Aufnahmen des Laufs entfernt, und `neueDatei` ist durch das Schloss gesperrt. Ein anderer
  Start findet höchstens Marke und leeres Verzeichnis.
- Entfernt er beides zuerst, trifft der endende Lauf auf fehlende Einträge. Umgekehrt ebenso. Beides ist kein Fehler.
- Der Name ist zufällig und wird nicht neu vergeben. Ein neues Verzeichnis kann er nicht treffen.
- Liegt Fremdes im Verzeichnis, bleibt die Sperre bis zum Schließen des Bereichs bestehen.

## Ergänzungen der Spezifikation

Die geänderten Sätze in SPEC-024, SPEC-067 und SPEC-117 passen zueinander und zur Tabelle der Exitcodes in SPEC-052, die
SPEC-117 dem Exitcode 1 zuordnet. Ein Widerspruch zu einer anderen Stelle in `spec/` fand sich nicht, nur die
Ungenauigkeit N-3.

## Belege

Die Proben liefen in einer Kopie von `6305db4` über `make test`, auf das Paket begrenzt, und `make race-check`, mit
eigenem `XDG_CACHE_HOME`. Die Kopie ist gelöscht.

- **P-1, Wettläufe.** 25 Runden mit je 24 gleichzeitigen Läufen, davon ein Viertel abgestürzt, neben vier dauernd
  aufräumenden Schleifen: keine Datei verloren, kein Fehler, kein Rest. Ebenso mit je 3 ms Pause nach der Freigabe der
  Sperre und nach dem Entfernen der Marke. `make race-check` samt dieser Probe grün.
- **P-2, Verstöße.** Neun Änderungen einzeln.

  | Ergebnis | Änderung |
  |---|---|
  | rot | Marke vor der Sperre unter ihrem Namen, halb eingerichtetes Verzeichnis bleibt, Fehlertext in 400, Fehlertext in 408, alles speichern und danach vergleichen, SIGTERM nicht behandelt |
  | grün | Marke nur lesend geöffnet, Marke beim Entfernen offen (beide N-1), Sperre schon vor den Aufnahmen frei (ohne Folgen, der andere Start löscht dieselben Dateien) |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web` | geprüft, ohne weiteren Befund als N-1 und N-2: doppeltes Schließen der Marke ist kein Fehler, gescheiterte Einrichtung schließt sie |
| `src/bootstrap` | geprüft, ohne Befund: SIGTERM und geschlossenes Terminal getrennt gehalten |
| `spec/specification.md` | geprüft, ohne weiteren Befund als N-3: keine `ARC-*`-Kennung in der Änderung |
| `docs/plan/planning` | geprüft, ohne Befund: Risiko ohne Chronik, mit offenem Ausgang |

**Nicht geprüft:** `make gates`, `make lint`, NFS und SMB, arm64, Stromausfall, Verzeichnisse eines zweiten Nutzers, ein
relativer Pfad in `XDG_CACHE_HOME` am laufenden Programm, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 1 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Test hält neue Zusage nur zum Teil · Aufräumen hängt an Eigenschaft des Dateisystems ·
Zwei Stellen uneinig über Zeitpunkt

N-1 gehört wie F-3 zu `BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** nein. F-1 bis F-7 und V-1 bis V-3 sind behoben, geregelt oder bewusst offen.

**Übergabe:** N-1 geht an den Implementer, für die Closure genügt dort ein Satz zur fehlenden Erprobung auf NFS. Die
Finding-Klassen gehen in die Slice-Closure §7. Der Report ersetzt keine Verifikation gegen die DoD.
