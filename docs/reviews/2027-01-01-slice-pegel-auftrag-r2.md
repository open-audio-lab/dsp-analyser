# Review-Report: slice-pegel-auftrag, zweiter Lauf — 2027-01-01

**Review-Art:** Code — Nachprüfung der Korrekturen, geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen
die DoD.

**Gegenstand:** Diff `122d896..c291662`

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

- Erster Report zu `slice-pegel-auftrag` vom selben Tag, aus der Verifikation nur der Befund V-1
- Slice-Pläne `slice-pegel-auftrag` und `slice-pegel-abruf`
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)
- [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)
- `AGENTS.md` §3

---

## Stand der früheren Befunde

| Befund | Ergebnis | Beleg |
|---|---|---|
| F-1, V-1 | behoben | `starte` prüft das Ende nach der Übertragung, antwortet 503 und startet nicht. Ohne die Prüfung ist der neue Testfall rot |
| F-2 | behoben | Abbruch, Ablehnung und gescheitertes Löschen nach dem Lauf ergeben je eine Meldung, ohne Ort und Dateinamen. Rest in N-1 |
| F-3 | behoben | Der Text „Formularteil ist unbekannt, Ressourcen werden nicht unterstützt“ trifft in jeder Reihenfolge zu |
| F-4 | behoben | `TestRestBegrenzt` und `TestLoeschfehler` werden ohne die jeweilige Zusage rot |
| F-5 | übergeben | Beide Punkte stehen als Risiken im Plan von `slice-pegel-abruf` und beschreiben das Verhalten richtig |
| F-6 | behoben | Der Schlüssel `bytes` ergibt `part` = `file`, die Kopplung ist genannt, der Test hält es |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | LOW | Der Kommentar an `starte` sagt weiter uneingeschränkt zu, dass die Datei nach einem Fehler entfernt ist. Scheitert das Löschen, bleibt sie liegen, und dieselbe Funktion meldet genau das. An `nimmFormular` und `empfange` ist die Zusage berichtigt. | `AGENTS.md` §3.7 | `src/adapters/driving/web/auftraege.go` · „Nach einem Fehler ist sie entfernt.“ | nein | Kommentar sagt mehr zu als der Code |
| N-2 | INFO | Beginnt das Ende erst, während der Kern startet, antwortet der Server weiter mit 202 und bricht den Lauf sofort ab. Der Start lag dann vor dem Ende, das widerspricht der Spezifikation nicht. Das Fenster umfasst nur noch Kopfprüfung und Planung. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) | `src/adapters/driving/web/auftraege.go` · „Das Ende des Programms kann während des Starts begonnen haben.“ | ja, Testfall „Start“ besteht | Sperre prüft nur am Eingang |

## Belege

Die Proben liefen in einer Kopie von `c291662` über `make`, die Kopie ist gelöscht.

- **P-1, Verstöße im Code.** Acht Änderungen einzeln.

  | Ergebnis | Änderung |
  |---|---|
  | rot | Ende nach der Übertragung nicht geprüft, Rest ohne Grenze, Löschfehler der Annahme ohne Meldung, Löschfehler nach dem Lauf ohne Meldung, Art des Löschfehlers verloren in `formular.go` und in `upload.go`, Größe dem Profil zugeordnet |
  | grün | 503 ohne eigenes Löschen. Ohne Folge, weil das Programmende den ganzen Bereich räumt |

- **P-2, Wiederholung.** Die neuen und geänderten Tests bestanden 15-mal unter dem Race Detector bei hoher Last.
- **P-3, Sensoren.** `make race-check`, `make lint` und `make arch-check` grün. Die Tests des Full-Programms zu Auftrag
  und Ende bestanden zweimal.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web` | geprüft, ohne weiteren Befund als N-1 und N-2: Der Löschfehler ändert keinen Status, jede Störung ergibt genau eine Meldung, Reservierung und Wartegruppe bleiben ausgeglichen |
| `docs/plan/planning` | geprüft, ohne Befund |

**Nicht geprüft:** `make gates` als Ganzes, `make web-check`, `make web-bundle-check` und `make browser-check`,
arm64, Dateien nahe 4 GiB und die Erfüllung der DoD. `TestLoeschfehler` braucht einen Nutzer ohne Root-Rechte, als Root
lief er nicht.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 1 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Kommentar sagt mehr zu als der Code · Sperre prüft nur am Eingang

## Verdikt

**Merge-blockierend:** nein. Alle sechs früheren Befunde sind behoben oder an den Folge-Slice übergeben.

**Übergabe:** N-1 geht an den Implementer, N-2 verlangt nichts. Die Finding-Klassen gehen in die Slice-Closure §7. Der
Report ersetzt keine Verifikation gegen die DoD.
