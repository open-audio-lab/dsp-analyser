# Review-Report: projektdatei-c73e19a — 2026-12-29

**Review-Art:** Design — Nachprüfung der Befunde Y-1 bis Y-8.

**Gegenstand:** `c6fd0f8..c73e19a` unter `spec/` auf `projektdatei-entwurf`, ohne Slice

**Skill:** `.harness/skills/reviewer.md` @ `c73e19a` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-29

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

- Nutzerauftrag statt Slice-Plan: Y-1 bis Y-8 beheben
- Entscheidungen, nicht geprüft: Priorität Muss, „Pfad fehlt“ statt eines Pfads außerhalb des Projektordners, keine
  eigene Größen- oder Mengengrenze, `POST /jobs` nimmt die Ressourcen des Profils als weitere Teile an
- Report `2026-12-29-projektdatei-c6fd0f8` mit den Befunden Y-1 bis Y-8
- `spec/lastenheft.md` — LH-FA-54, LH-FA-72, LH-FA-158, LH-QA-77
- `spec/specification.md` — LH-FA-158.a, SPEC-004, SPEC-044, SPEC-067 bis SPEC-069, SPEC-110
- `spec/architecture.md` — Port- und Zustandstabelle, Abläufe zu LH-FA-156 und LH-FA-158
- `AGENTS.md` (Hard Rules)
- keine ADR und kein offener Slice vorhanden

---

## Status der Befunde Y-1 bis Y-8

Zeilen gelten für `c73e19a`, ohne Dateiangabe in `spec/specification.md`.

| Nummer | Status | Grundlage |
|---|---|---|
| Y-1 | behoben | Zeilen 11837 bis 11841 bilden Größe und Prüfsumme über die ganze Datei. Die Gegenprobe nennt den Fall |
| Y-2 | teilweise | Zeilen 10981, 11014 bis 11016, 11397 und 11916 passen zusammen. Verschachtelte Ressourcen fehlen, siehe Z-1 |
| Y-3 | behoben | Zeilen 11833, 11900 und 11935 nehmen Links aus und nennen die Grenze des Browsers |
| Y-4 | behoben | Zeilen 11902 bis 11905 und 11914 regeln Anlegen, Ändern und fehlende Einträge |
| Y-5 | behoben | Zeile 9596 nennt den Ausgangsstand |
| Y-6 | behoben | Zeile 11866 lehnt die Hypothese mit SPEC-012 ab |
| Y-7 | behoben | Zeilen 11871 bis 11873 legen Felder, Text und Reihenfolge fest |
| Y-8 | behoben | Die Sicht nennt nur die CLI, SPEC-044 nennt Größe und Prüfsumme verwiesener Dateien |

## Findings

Das Schema ist das **§Output-Schema des Reviewer-Skills**.

### Z-1 — Ressourcen einer Ressource lassen sich nicht senden

- `kategorie`: MEDIUM
- `quelle`: LH-FA-158, LH-FA-54, LH-FA-72, SPEC-004
- `pfad`: `spec/specification.md` · „oder ist eine nicht genannte beigefügt, lehnt die Planung mit 422 ab“, Zeile 11016
- `befund`: Patches und Annahmenprofile dürfen selbst lokale Dateien mit Prüfsumme nennen, etwa ein Patch eine
  Sampledatei. `resource_ids` enthält nur, was `config` nennt. Der Browser sendet das Sample deshalb nicht, und als
  weiterer Teil würde es mit 422 abgelehnt. Ein solcher CLI-Lauf ist im Browser nicht wiederholbar.
- `verifizierbar`: nein
- `klasse`: Pflichtzusage im Browser nicht erfüllbar

### Z-2 — Zwei Stellen nennen noch den alten Umfang von `POST /jobs`

- `kategorie`: LOW
- `quelle`: SPEC-067
- `pfad`: `spec/specification.md` · „denn SPEC-067 bindet weiterhin eine Datei je Auftrag“, Zeile 11349
- `befund`: SPEC-067 bindet jetzt eine Mediendatei und die Ressourcen. Das Ablaufdiagramm zu LH-FA-156 in
  `spec/architecture.md`, Zeile 466, nennt ebenfalls nur Datei, Profil und Anforderungskennung.
- `verifizierbar`: nein
- `klasse`: Folgestelle nicht nachgezogen

### Z-3 — Zwei Sätze zur Browserbedienung sind zu weit gefasst

- `kategorie`: LOW
- `quelle`: LH-FA-158 Boundary, SPEC-110
- `pfad`: `spec/specification.md` · „Steht ein Verweis nicht auf `unchanged`, bleibt der Start gesperrt“, Zeile 11917
- `befund`: Wörtlich sperrt schon eine unbeteiligte fehlende Aufnahme jeden Start. Das Lastenheft hält die übrigen
  Einträge nutzbar. Fehlt bei der Übernahme nur das Profil, trägt die Seite nach Zeile 11914 „beide“ ein und legt die
  vorhandene Aufnahme doppelt an.
- `verifizierbar`: nein
- `klasse`: Bedingung zu weit gefasst

### Z-4 — Ordner am eingetragenen Pfad

- `kategorie`: LOW
- `quelle`: LH-QA-77, LH-FA-158.a
- `pfad`: `spec/specification.md` · „er bei der Ordnerauswahl erhält, sonst meldet er `missing`“, Zeile 11834
- `befund`: Liegt am Pfad ein Ordner statt einer Datei, meldet die CLI `unreadable`. Die Ordnerauswahl liefert nur
  Dateien, der Browser meldet `missing`. Ausgenommen von der Gleichheit sind nur Links und `unchecked`.
- `verifizierbar`: nein
- `klasse`: Pflichtzusage im Browser nicht erfüllbar

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `spec/specification.md` · SPEC-067, SPEC-069 und SPEC-110 zu `POST /jobs` | geprüft, nur Z-1 und Z-2 |
| `spec/specification.md` · Bindung beim Start, `check`, Kontrollfall 158 | gelesen, ohne Befund |
| `spec/architecture.md` · geänderte Zeilen | geprüft, ohne Befund. Unveränderte Zeile 466 in Z-2 |
| `spec/lastenheft.md` | im Commit nicht geändert |
| Verhalten echter Browser | nicht geprüft |
| Unveränderte Abschnitte außerhalb des Eingangs-Kontexts | nicht geprüft |
| `make gates` | nicht ausgeführt, nur `make docs-check` |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 3 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Pflichtzusage im Browser nicht erfüllbar (Z-1, Z-4, zuvor X-1, Y-2, Y-3),
Folgestelle nicht nachgezogen, Bedingung zu weit gefasst

## Verdikt

**Merge-blockierend:** nein. Sieben Befunde sind behoben, Y-2 teilweise. Z-1 betrifft nur Profile, deren Ressourcen
selbst auf Dateien verweisen, und nur den Browser. Der Lauf von `make gates` steht vor dem Merge noch aus.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
