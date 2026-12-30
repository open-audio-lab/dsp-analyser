# Review-Report: ui-prototyp-klangbausteine, dritter Lauf — 2026-12-30

**Review-Art:** Code — Nachprüfung der Befunde L-1 bis L-7 und des offenen Teils von K-1 unter `docs/ui/`.

**Gegenstand:** Die **nicht committeten Änderungen** des Arbeitsbaums gegenüber Commit `11b58f2` an
`docs/ui/prototyp.html`, `docs/ui/README.md` und `docs/ui/funktionsabgleich.md`, ohne Slice. SHA-256 des Prototyps
beginnt mit `0f1c55cb3ffc8d19`, der README mit `82a0ff298412bb5a`, des Funktionsabgleichs mit `c312c100c5a01ef7`.
Gelesen ist der Unterschied zum Stand des zweiten Laufs. Zeilenangaben gelten für diesen Stand.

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

- `2026-12-30-ui-prototyp-klangbausteine-r2` mit den Befunden L-1 bis L-7
- `spec/specification.md` — SPEC-068 und SPEC-069
- `AGENTS.md` (Hard Rules, besonders §3.7)
- keine ADR und kein offener Slice vorhanden
- Laut Auftrag auf die Korrekturen begrenzt

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| M-1 | LOW | Rest von L-3 bei Feldern, die während der Rücknahme verborgen sind. Nach Übernahme von Rauschen „Rosa“ mit −20 dBFS, dann der Vorgaben, dann „Rosa“ mit −30 dBFS steht im Baustein weiter −20. Der Hinweis vor der letzten Übernahme nennt die Abweichung nicht, weil das Feld im Baustein noch verborgen ist. Erst danach erscheint „Im Klangbaustein bleiben: Rauschpegel (dBFS) -20“ | SPEC-069 (Übernahme), LH-FA-58 | `docs/ui/prototyp.html` · `const e=extraOf(currentTask.name),own=f.fields` (5265) | nein, kein Gate | Übernahme lässt bestätigten Wert aus |

Der Befund ist in Chromium 117 ausgeführt.

## Reproduktion

| ID | Schritte |
|---|---|
| M-1 | „Werkstatt“, „Oszillator einstellen“, Rauschen „Rosa“, Rauschpegel −20, bestätigen, übernehmen. Zurück, „Vorgaben“, bestätigen, übernehmen. Zurück, Rauschen „Rosa“, bestätigen, Hinweis lesen, übernehmen |

## Stand von K-1 und L-1 bis L-7

| ID | Stand | Prüfung | Beobachtung |
|---|---|---|---|
| K-1 | behoben | ausgeführt | Offener Teil war die Wahl per Klick, siehe L-1 |
| L-1 | behoben | ausgeführt | 15 Befunde einzeln angeklickt, bei drei Breiten und gezoomt. Rahmen, Liste, Beschreibung und „Befund anhören“ stimmen überein. Ausgeblendete Befunde lassen sich mit Filter „Treffer“ und „Unbestimmt“ nicht wählen |
| L-2 | behoben | ausgeführt | Rahmen folgt der Cursoreingabe und dem laufenden Cursor. Ohne Befund, außerhalb des Ausschnitts und bei ausgeblendeter Spur entfällt er |
| L-3 | behoben | ausgeführt | „Aus“ und 0 sowie „Peak“ und „Hart“ kommen an. Eigene Werte im Baustein bleiben und werden genannt. Rand siehe M-1 |
| L-4 | behoben | ausgeführt | FM ohne Operator übertragbar. „Mit“ legt Operator 3 an, „Ohne“ verbirgt ihn, „Mit“ zeigt ihn wieder |
| L-5 | behoben | ausgeführt | Bei Nummer 33, Operator 9 und leerer Nummer sind die Eintragsfelder gesperrt, der Fokus geht zur Nummer. Eine gültige Nummer oder „Zurücksetzen“ gibt sie frei |
| L-6 | behoben | ausgeführt | Meldung „Es gilt die Vorgabe.“, Zustand Beispielton. Mit neuer Datei gelten die Eingaben wieder |
| L-7 | behoben | ausgeführt | UTF-16-Text wird abgewiesen, vier MP3-Anfänge werden erkannt |

## Ausgeführte Prüfungen ohne Befund

| Gegenstand | Ergebnis |
|---|---|
| Übernahme nach dem Zurücksetzen | Der frühere Stand zählt nicht mehr, der Hinweis nennt die mitgehenden Werte |
| Wiederholte Übernahme mit Einträgen | Teilton 3 wechselt von 2,5 auf 3, Stufe 1 von 900 auf 250 ms |
| Zahlen und Feldlisten | 156 Aufgaben, 422 Felder, 83 Übergaben. Alle 156 Zeilen des Funktionsabgleichs stimmen mit den Feldern überein |
| Darstellung | Kein Querscrollen der Ergebnisse bei 1280 × 864, 768 × 1024 und 360 × 800 |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/ui/prototyp.html` | Unterschied zum zweiten Lauf ganz gelesen und ausgeführt, M-1 |
| Kommentare im geänderten Quelltext, AGENTS §3.7 | gelesen, ohne Befund |
| `docs/ui/README.md`, `docs/ui/funktionsabgleich.md` | Feldzahl und neue Feldliste geprüft, ohne Befund |

**Nicht geprüft:** alles außerhalb der Korrekturen, Firefox, Screenreader, Touchbedienung und hörbarer Ton. Der laufende
Cursor ist über gesetzte Positionen geprüft, nicht über die Audio-Uhr. Übernahmen, Nummern und Dateien liefen bei
1280 × 864 und 360 × 800.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 1 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:**
Übernahme lässt bestätigten Wert aus

## Verdikt

**Merge-blockierend:** nein.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
