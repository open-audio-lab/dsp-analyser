# Review-Report: slice-pegel-ergebnisziel — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-ergebnisziel`, Commit `734a3ca` (Diff `d9aab80..734a3ca`)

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

- Slice-Plan `slice-pegel-ergebnisziel`, dazu `slice-pegel-lauf` in `open/` mit ARC-011
- Entscheidungen des Auftraggebers: feste Bytezahl je Messwert, Grenze bleibt bei 64 MiB
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-FA-08](../../spec/lastenheft.md#lh-fa-08--ergebnisse-bereitstellen),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)
- [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz),
  [SPEC-022](../../spec/specification.md#spec-022--bibliothek-und-cli),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
  [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-070](../../spec/specification.md#3-defaults-und-konstanten)
- Architektur §1 bis §3 mit ARC-011
- `AGENTS.md` §3
- Beobachtungen `BEO-GES/pruefung-laesst-umwege-offen` und `BEO-GES/pruefung-sperrt-zulaessigen-code`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Ablage sagt gleichzeitiges Schreiben und Lesen zu, `TestGleichzeitig` hält das nicht. Ohne jede Sperre in der Ablage blieb `make test` in zwei Läufen grün. Der Test vergleicht die gemeinsame Belegung nicht, ruft Eröffnen und Entfernen nicht gleichzeitig auf, und kein Target prüft auf Datenrennen. Entfällt eine Sperre, zählt die Ablage falsch oder das Programm bricht ab, ohne dass ein Gate es vorher meldet. Der Code selbst ist nach dem Lesen richtig gesperrt. | `AGENTS.md` §3.8 | `src/adapters/driven/speicher/ablage_test.go` · „func TestGleichzeitig(t *testing.T)“ (Zeile 217) | ja — Probe P-1, `make test` bleibt mit dem Verstoß grün | Test zur Nebenläufigkeit erkennt fehlende Sperre nicht |
| F-2 | MEDIUM | Der Vertragstest verlangt, dass nach einem Ausfall ein zweiter Auftrag auf demselben Ziel weiterläuft. Ein Ziel, das alles in einen Strom schreibt, fällt mit ihm ganz aus und wird gemeldet. [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering) beendet die Ausgabe „auf diesem Ziel“ und verlangt keine Trennung nach Auftrag. Eine Ausnahme dafür hat die Probe nicht, das geplante JSONL-Ziel der CLI ist betroffen. | [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering), Plan §1 und §8 | `src/hexagon/ports/driven/vertrag/ergebnis.go` · „l.uebernimm(messung(auftragB, 2, 0))“ (Zeile 213) | ja — Probe P-2, `make test` | Vertragstest lehnt zulässige Bauart ab |
| F-3 | MEDIUM | Der Vertragstest vergleicht die Werte eines Datensatzes als Liste mit fester Reihenfolge. In [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz) ist `values` ein JSON-Objekt, dessen Einträge keine Reihenfolge tragen. Ein JSONL-Ziel, das die Namen sortiert schreibt, entspricht dem Schema und fällt durch. Weder Port noch Modell nennen die Reihenfolge als Zusage. | [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz), Plan §1 und §8 | `src/hexagon/ports/driven/vertrag/ergebnis.go` · „return reflect.DeepEqual(a, b)“ (Zeile 336) | ja — Probe P-2, `make test` | Vertragstest lehnt zulässige Bauart ab |
| F-4 | MEDIUM | Der Vertragstest bietet nur Messungen mit Kanal und `executed` sowie Abschlüsse ohne Werte an. Ohne Befund blieben Ziele, die Lücken still verwerfen, sie als Messung ablegen, aus „ohne Kanal“ Kanal 0 machen, jede Ausführung als `executed` ablegen oder Werte des Abschlusses weglassen. Das Pegelmodul liefert Lücken ohne Kanal. Die „GRENZE“ des Pakets nennt diese Auslassungen nicht. | [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz), `AGENTS.md` §3.8 | `src/hexagon/ports/driven/vertrag/ergebnis.go` · „Art: modul.ArtMessung, Abschnitt:“ (Zeile 78) | ja — Probe P-3, `make test` bleibt mit dem Verstoß grün | Vertragstest hält neue Zusage nur zum Teil |
| F-5 | LOW | Die Ausnahme `OhneStandNachAusfall` bleibt ohne Befund, wenn das Ziel seinen Stand gar nicht verliert. Bei `OhneRueckstau` meldet die Probe den Widerspruch. Ein Ziel kann die Ausnahme damit unbemerkt zu Unrecht führen, und ein später verlorener Teilstand fällt nicht auf. | `AGENTS.md` §3.8 | `src/hexagon/ports/driven/vertrag/ergebnis.go` · „OhneStandNachAusfall bool“ (Zeile 43) | ja — Probe P-3 | Unnötige Ausnahme wird nicht gemeldet |
| F-6 | LOW | Zwei Kommentare beschreiben im Konjunktiv das verworfene Verhalten statt der geltenden Zusage, dass nach der ersten Ablehnung nur noch der Abschluss passt. Der zweite steht im Test: „passte noch, hinterließe aber eine Lücke“. Die Zusage steht am Port. Einstufung wie bei den früheren Befunden dieser Klasse. | `AGENTS.md` §3.7 | `src/adapters/driven/speicher/ablage.go` · „bliebe vor einem kleineren Datensatz eine Lücke“ (Zeile 87) | nein — gelesen | Kommentar beschreibt verworfene Alternative |
| F-7 | INFO | Nach einem Lauf bis zur Grenze nimmt die Ablage den Folgeauftrag an, hat dann aber nur 128 Byte frei und weist schon dessen erste Messung ab. Wann der alte Stand weicht, entscheidet der Aufrufer, die Ablage ersetzt ihn nicht. Das betrifft `slice-pegel-auftrag`. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) | `src/adapters/driven/speicher/ablage.go` · „func (a *Ablage) Eroeffne(auftrag string) error“ | nein — Probe P-4 | Reihenfolge beim Ersetzen offen |
| F-8 | INFO | Mit eigenen Texten von je 64 Byte zählt ein Datensatz mit drei Werten weiter 592 Byte, eine volle Ablage belegt dann rund 128 MiB. `TestSpeicherbedarf` misst nur kurze, überwiegend geteilte Texte. Die Spezifikation lässt die Abweichung zu, das gehört zum Risiko in Plan §6. | [SPEC-070](../../spec/specification.md#3-defaults-und-konstanten), [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) | `src/adapters/driven/speicher/ablage_test.go` · „hält den belegten Arbeitsspeicher einer vollen Ablage“ (Zeile 269) | nein — Probe P-4 | Zählung unter dem belegten Speicher |
| F-9 | INFO | Beim abgelehnten Abschluss nennt `Bedarf` nur den Teil über der Reserve: 80 Byte bei einem Datensatz, der 4176 Byte zählt. Kommentar und Meldung sprechen von der Größe, die nicht passt. | Maintainability | `src/hexagon/model/ergebnis/fehler.go` · „Bedarf ist die Größe, die nicht mehr passt“ (Zeile 13) | nein — gelesen, der Wert steht in `TestAbschlussMitWerten` | Meldung nennt Teilgröße |
| F-10 | INFO | Ein Datensatz zu einem beendeten und danach entfernten Auftrag endet mit SPEC-015. Der neue Satz in der Spezifikation sagt für jedes Ziel nach dem Abschluss SPEC-086 zu, ohne das Entfernen zu nennen. | [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering) | `spec/specification.md` · „Nach dem Abschluss weist jedes Ziel weitere“ | nein — gelesen | Fehlercode nach Entfernen ungenannt |

## Belege

Alle Proben liefen über `make` in zwei Kopien von `734a3ca`, die danach gelöscht wurden. Ohne Änderung waren dort grün:
`make test`, `make lint`, `make arch-check`, `make core-check` und `make full-check`.

- **P-1, Sperren.** `make test` endet jeweils mit 0: ohne Sperre in Lesen, Eröffnen und Entfernen, ohne Sperre in
  „Veröffentlichen“ und zweimal ohne jede Sperre.
- **P-2, Ziele anderer Bauart.** Ein Testziel schreibt JSON-Zeilen und liest sie für den Stand zurück. Mit Werten als
  Liste und Ausfall je Auftrag: kein Befund. Mit Ausfall des ganzen Stroms: zwei Befunde unter „Schreibfehler“,
  „measurement 2, Revision 0 abgelehnt“. Mit Werten als Objekt und sortierten Namen: Befunde unter anderem
  unter „Schreibfehler“ und „Sicht“, nur wegen der Reihenfolge.
- **P-3, Umwege am Vertragstest.** Fünf Hüllen um die Attrappe verfälschen je eine Angabe aus F-4, der Vertragstest
  liefert für jede eine leere Befundliste. Dasselbe gilt für die fehlerfreie Attrappe mit `OhneStandNachAusfall`.
- **P-4, Grenze.** Volle Ablage mit Abschluss, danach ein Folgeauftrag: Eröffnen gelingt, die erste Messung endet mit
  „592 Bytes nötig, 128 von 67108864 frei“. Volle Ablage mit 64 Byte langen eigenen Texten: 113 352 Datensätze,
  128 MiB belegt.
- **P-5, weitere Verstöße in der Ablage.** Ohne Kopien: `TestVertrag` rot. Kleinerer Datensatz nach der Ablehnung
  angenommen: `TestGrenze` rot. Rest der Reserve nicht freigegeben: `TestGemeinsameGrenze` und
  `TestAbschlussMitWerten` rot.

Nachgerechnet: (67 108 864 − 4096) / 592 ergibt 113 352 Messungen. Bei zwei Kanälen und 1024 Frames Schrittweite
entstehen 93,75 Messungen je Sekunde, das sind 20,2 Minuten. Die Angaben der Spezifikation stimmen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/ergebnis` | geprüft, ohne weiteren Befund als F-9: Schreibweisen nach [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz), fehlende Felder als „GRENZE“ genannt, Zählweise entspricht der Spezifikation |
| `src/hexagon/ports/driven` | geprüft, ohne Befund: importiert nur das Modell, Hinweis zur API nach [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) vorhanden |
| `src/hexagon/ports/driven/vertrag` | geprüft, ohne weiteren Befund als F-2 bis F-5: nur Testdateien importieren es, Abbruch eines Ziels wird ein Befund |
| `src/adapters/driven/speicher` | geprüft, ohne weiteren Befund als F-1, F-6 und F-7: Sichten lesen nur Stellen, die vor der Freigabe der Sperre geschrieben wurden, die Belegung geht nach dem Entfernen auf null zurück |
| `src/adapters/driving/web`, Go | geprüft, ohne Befund: neues Feld hinter derselben Sitzungsprüfung, die Oberfläche liest nur `modules` |
| `src/bootstrap` | geprüft, ohne Befund: die Grenze kommt aus der Ablage, das gebaute Full-Programm nennt 64 MiB, Core bindet die Ablage nicht ein |
| `.golangci.yml`, `.a-check.yml` | geprüft, ohne Befund: unverändert, beide Prüfungen grün, keine Direktive im Code |
| `spec/specification.md` | geprüft, ohne weiteren Befund als F-10: Zahlen stimmen, keine `ARC-*`-Kennung in der Änderung |

**Nicht geprüft:** `make gates` als Ganzes, `make web-check`, `make web-bundle-check` und `make browser-check` (die
Kopien lagen ohne installierte Pakete vor), ein Lauf mit Prüfung auf Datenrennen (kein Target), Ausführung auf arm64,
Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 4 |
| LOW | 2 |
| INFO | 4 |

**Finding-Klassen dieses Laufs:** Test zur Nebenläufigkeit erkennt fehlende Sperre nicht · Vertragstest lehnt zulässige
Bauart ab (zweimal) · Vertragstest hält neue Zusage nur zum Teil · Unnötige Ausnahme wird nicht gemeldet · Kommentar
beschreibt verworfene Alternative · Reihenfolge beim Ersetzen offen · Zählung unter dem belegten Speicher · Meldung
nennt Teilgröße · Fehlercode nach Entfernen ungenannt

## Verdikt

**Merge-blockierend:** ja, wegen F-1 bis F-4.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
