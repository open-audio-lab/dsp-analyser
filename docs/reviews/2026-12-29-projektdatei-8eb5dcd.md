# Review-Report: projektdatei-8eb5dcd — 2026-12-29

**Review-Art:** Design — Spezifikation und Architektursicht gegen Lastenheft.

**Gegenstand:** `2d585a9..8eb5dcd` auf `projektdatei-entwurf`, ohne Slice

**Skill:** `.harness/skills/reviewer.md` @ `8eb5dcd` ·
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

- Nutzerauftrag statt Slice-Plan: lokale Projektdatei für CLI und Browser entwerfen
- Entscheidungen des Nutzers, nicht geprüft: Priorität Muss, kein Pfad für Dateien außerhalb des Projektordners mit
  Anzeige „Pfad fehlt“, keine eigene Größen- oder Mengengrenze
- `spec/lastenheft.md` — LH-FA-03, LH-FA-08, LH-FA-09, LH-FA-26, LH-FA-42, LH-FA-54, LH-FA-72, LH-FA-156 bis
  LH-FA-158, LH-QA-05, LH-QA-13, LH-QA-75, LH-QA-77, LH-RB-02 bis LH-RB-04
- `spec/specification.md` — die zugehörigen Feinregeln, SPEC-001 bis SPEC-004, SPEC-011 bis SPEC-017, SPEC-022 bis
  SPEC-028, SPEC-039, SPEC-044, SPEC-051, SPEC-052, SPEC-067, SPEC-072, SPEC-110, SPEC-111
- `spec/architecture.md` — §1 bis §4 und die Abläufe zu LH-FA-156 bis LH-FA-158
- `AGENTS.md` (Hard Rules)
- keine ADR und kein offener Slice vorhanden

---

## Findings

Das Schema ist das **§Output-Schema des Reviewer-Skills**. Zeilen gelten für `8eb5dcd`.

### X-1 — Zustand vor der Dateiauswahl im Browser fehlt

- `kategorie`: HIGH
- `quelle`: LH-FA-158 Happy Path und Boundary, LH-QA-77
- `pfad`: `spec/specification.md` · „Bis zur Auswahl zeigt sie den Dateinamen und „Datei auswählen““, Zeile 11826
- `befund`: Das Lastenheft verlangt beim Öffnen je Verweis „unverändert“, „verändert“ oder „fehlt“, auch in der Web-GUI.
  Der Browser kann eingetragene Pfade nicht lesen und zeigt bis zur Auswahl nur eine Aufforderung. Ein Projekt mit
  zwei unveränderten Aufnahmen erfüllt den Happy Path dort nicht, eine gelöschte oder veränderte Datei bleibt
  unerkannt. Die Zustandstabelle in LH-FA-158.a hat keinen Zustand „noch nicht geprüft“.
- `verifizierbar`: nein
- `klasse`: Pflichtzusage im Browser nicht erfüllbar

### X-2 — Veränderte Datei ohne Pfad wird nie als verändert ausgewiesen

- `kategorie`: HIGH
- `quelle`: LH-FA-158, LH-QA-77
- `pfad`: `spec/specification.md` · „Kein Pfad eingetragen und keine übereinstimmende Datei angegeben“, Zeile 9562
- `befund`: Das Lastenheft zeigt „Pfad fehlt“ nur, „bis der Nutzer die Datei angibt“. Gibt er die inzwischen geänderte
  Datei an, bleibt der Zustand nach der Tabelle `path_missing`. Die Nachrechnung mit `61 62 64` bestätigt das. Bei
  gelöschter Datei mit Pfad bleibt es ebenso bei `missing`. Der Nutzer erfährt nicht, dass der Inhalt abweicht.
- `verifizierbar`: nein
- `klasse`: Zustandstabelle deckt eine Eingabe falsch ab

### X-3 — Wiederholung bindet die Seeds des Laufs nicht

- `kategorie`: HIGH
- `quelle`: LH-QA-77, LH-QA-05
- `pfad`: `spec/specification.md` · „Der Start bindet Aufnahme und Profil des Eintrags an einen neuen Auftrag“,
  Zeile 9571
- `befund`: LH-QA-77 verlangt für den erneuten Lauf LH-QA-05, also gleiche Ergebnisse bei gleichen Seeds. SPEC-001
  führt Seeds getrennt von der Konfiguration, und `seeds` steht nur im Laufeintrag. Die Wiederholung übernimmt sie
  nicht, `project run` kennt nur `--recording` und `--profile`. Zwei Läufe mit verschiedenen Seeds zum selben Paar sind
  nicht unterscheidbar wiederholbar.
- `verifizierbar`: nein
- `klasse`: Verfahren verfehlt Abnahmegrenze

### X-4 — Profil trägt Pfade, Ressourcen und RAW-Angaben ungeregelt

- `kategorie`: MEDIUM
- `quelle`: LH-FA-158, LH-FA-54, LH-FA-26
- `pfad`: `spec/specification.md` · „und `config`, der vollständigen wirksamen Konfiguration nach SPEC-001“, Zeile 11773
- `befund`: Kein Feld verbindet ein Profil mit Einträgen in `resources`, obwohl der Start „vom Profil benötigte
  Ressourcen“ prüft. Nennt die YAML-Datei eine Ressource per Pfad, gelangt dieser ungeprüft in `config` und umgeht die
  Pfadregeln. Offen bleibt auch, wo Rate, Kanäle und Sampletyp einer RAW-Aufnahme stehen. Ohne sie ist der Lauf nicht
  wiederholbar.
- `verifizierbar`: nein
- `klasse`: Pflichtbezug im Schema fehlt

### X-5 — Browser erhält die Angaben für den Laufeintrag nicht

- `kategorie`: MEDIUM
- `quelle`: LH-FA-158, SPEC-067, SPEC-003
- `pfad`: `spec/specification.md` · „bindet den JSON-Export derselben“, Zeile 11827
- `befund`: `build_version`, `module_versions` und `seeds` sind Pflicht. Weder Auftragsstatus, Ergebnis noch Export
  führen Programmversion oder Seeds. Der Modulabruf nennt nur Profile. „Ins Projekt übernehmen“ kann den Eintrag nicht
  aus dokumentierten Antworten bilden.
- `verifizierbar`: nein
- `klasse`: Pflichtfeld ohne Quelle

### X-6 — Pfade gehen beim Weg über den Browser verloren

- `kategorie`: MEDIUM
- `quelle`: LH-FA-158, LH-QA-77
- `pfad`: `spec/specification.md` · „Fassung herunter, die geöffnete Datei bleibt unverändert“, Zeile 11824
- `befund`: Der Download liegt meist im Downloadordner. Öffnet die CLI ihn dort, zeigen alle relativen Pfade ins Leere
  und werden `missing`. Für neu im Browser aufgenommene Dateien und Ergebnisse ist `path` nicht geregelt. Das Lastenheft
  verlangt innerhalb des Projektordners den relativen Pfad. Kein CLI-Befehl trägt einen fehlenden Pfad nach.
- `verifizierbar`: nein
- `klasse`: Roundtrip ohne Ortsregel

### X-7 — Symbolische Links beim Eintragen und Lesen

- `kategorie`: MEDIUM
- `quelle`: LH-FA-158 Negative, LH-QA-13
- `pfad`: `spec/specification.md` · „symbolische Links aus diesem Ordner hinaus führen beim Öffnen zur Ablehnung“,
  Zeile 11797
- `befund`: `project add` auf einen Link im Projektordner mit Ziel außerhalb ist nicht geregelt. Wird der Linkpfad
  eingetragen, lehnt das nächste Öffnen das ganze Projekt ab. Die Prüfung gilt nur beim Öffnen. Ein danach
  ausgetauschter Link oder eine zwischen Prüfsumme und Dekodierung ersetzte Datei wird gelesen, obwohl der Verweis als
  `unchanged` galt.
- `verifizierbar`: nein
- `klasse`: Prüfung und Nutzung getrennt

### X-8 — CLI deckt das Ordnen des Projekts nicht ab

- `kategorie`: MEDIUM
- `quelle`: LH-FA-158, LH-QA-77
- `pfad`: `spec/specification.md` · „Aufnahme, YAML-Konfiguration als aufgelöstes Profil oder Ressource eintragen“,
  Zeile 11815
- `befund`: Es fehlen Befehle für Notizen, Umbenennen und Entfernen. Wie `add` Aufnahme, Profil und Ressource erkennt
  und Kennungen vergibt, ist offen. `--source` nimmt eine Datei, ein Lauf mit externer Aufnahme und externer Ressource
  ist damit nicht startbar. Speicherort und Verhalten bei vorhandener Exportdatei von `--adopt` sowie die Ausgabe ohne
  `--adopt` sind nicht festgelegt.
- `verifizierbar`: nein
- `klasse`: Bedienweg unvollständig

### X-9 — Fehlerausgänge ohne Code

- `kategorie`: MEDIUM
- `quelle`: LH-FA-158 Boundary, SPEC-052
- `pfad`: `spec/specification.md` · „Leeres Projekt anlegen, eine vorhandene Datei bleibt unberührt“, Zeile 11814
- `befund`: Kein Code ist genannt für `init` auf eine vorhandene Datei, einen gesperrten Start wegen `changed`,
  `missing` oder `path_missing`, eine unbekannte Kennung bei `run` und eine vorhandene, aber nicht lesbare Datei. Für
  Letztere fehlt auch der Verweiszustand. Ein Skript kann „gesperrt“ nicht von anderen Fehlern unterscheiden, und zwei
  Umsetzungen liefern Exitcode 1 oder 2.
- `verifizierbar`: nein
- `klasse`: Fehlerbehandlung am Rand unklar

### X-10 — Seeds und Versionen ohne Typ

- `kategorie`: MEDIUM
- `quelle`: LH-QA-77, SPEC-110
- `pfad`: `spec/specification.md` · „`build_version`, `module_versions`, `seeds`, `result`“, Zeile 11774
- `befund`: Für `seeds`, `module_versions` und die Kennungen fehlen Typ und Wertebereich. Ein ganzzahliger Seed über
  2⁵³ ändert sich im Browser beim Lesen. Nachgerechnet wird aus 9007199254740993 der Wert 9007199254740992. Der
  Roundtrip aus LH-QA-77 verliert damit ein fachliches Feld.
- `verifizierbar`: nein
- `klasse`: Zahlentyp im Austauschformat offen

### X-11 — Neuladen trennt Lauf und Projekt

- `kategorie`: MEDIUM
- `quelle`: LH-FA-156 Boundary, LH-FA-158
- `pfad`: `spec/specification.md` · „bleibt im Tab. Der Dienst erhält davon nur Aufnahme und Auftragsprofil“,
  Zeile 11829
- `befund`: Nach dem Neuladen bleibt der Auftrag erreichbar. Ob das nur im Tab gehaltene Projekt das Neuladen
  übersteht und wie ein fertiger Lauf danach seiner Aufnahme und seinem Profil zugeordnet wird, ist nicht geregelt. Der
  Nutzer kann einen langen Lauf dann nicht mehr übernehmen.
- `verifizierbar`: nein
- `klasse`: Zustand beim Neuladen ungeregelt

### X-12 — Architektursicht führt Projektport und Übernahme nicht

- `kategorie`: MEDIUM
- `quelle`: SPEC-044, ARC-003, ARC-019
- `pfad`: `spec/architecture.md` · „ARC-003 prüft Aufbau, Kennungen und“, Zeile 523
- `befund`: Die Tabelle „Port und Adapter je Anwendungsfall“ und die Tabelle der Zustandsbesitzer nennen das Projekt
  nicht. Die Dienstabhängigkeiten geben ARC-003 nur Profilbeschreibungen über den Ressourcenport. Wer nach dem Lauf den
  Export bindet und speichert, ist nicht benannt. ARC-003 darf ARC-004 nach der Tabelle nicht aufrufen. Im Browser liegt
  das Projekt in ARC-019, die Prüfregeln liegen in ARC-003. Zwei Umsetzungen derselben Regeln können auseinanderlaufen.
- `verifizierbar`: nein
- `klasse`: Zuständigkeit ohne Träger

### X-13 — Kopf und Prioritätsbereich im Lastenheft nicht nachgezogen

- `kategorie`: LOW
- `quelle`: `spec/lastenheft.md` §Historie, LH-FA-03
- `pfad`: `spec/lastenheft.md` · „**Version:** 0.3.0“, Zeile 3
- `befund`: Die Historie nennt 0.4.0 vom 2026-12-29, der Kopf 0.3.0 vom 2026-12-27. LH-FA-03 nennt die Anforderungen mit
  eigener Priorität nur bis LH-FA-156. LH-FA-157 fehlte dort schon vorher.
- `verifizierbar`: nein
- `klasse`: Kopfdaten nicht nachgezogen

### X-14 — Kontrollfall und Pflichtfelder uneindeutig

- `kategorie`: LOW
- `quelle`: Kontrollfall 158, SPEC-110
- `pfad`: `spec/specification.md` · „Der zweite Verweis des Projekts behält in allen Schritten“, Zeile 9584
- `befund`: Ein zweiter Verweis ist weder im Kontrollfall noch im Beispiel aus SPEC-110 beschrieben. Zu `path` und
  `notes` steht „dürfen JSON-null sein. Alle anderen Felder sind Pflicht“. Offen bleibt, ob die beiden Felder fehlen
  dürfen.
- `verifizierbar`: nein
- `klasse`: Kontrollfall mit undefinierter Eingabe

### X-15 — Prüfsumme großer Dateien im Browser

- `kategorie`: INFO
- `quelle`: LH-QA-13, SPEC-026
- `pfad`: `spec/specification.md` · „Die Seite ordnet sie nach Größe und SHA-256-Wert zu und erhält“, Zeile 11825
- `befund`: Die eingebaute Hashfunktion des Browsers verlangt die ganze Datei im Speicher. Bis zur Dateigrenze von
  4 GiB braucht die Seite eine blockweise Berechnung. Das ist umsetzbar, aber nicht erwähnt.
- `verifizierbar`: nein
- `klasse`: Umsetzungshinweis

## Nachrechnung zu Kontrollfall 158

| Schritt | Ergebnis | Soll |
|---|---|---|
| `61 62 63`, Größe 3, SHA-256 wie im Text | `unchanged` | erfüllt |
| `61 62 64`, Größe 3 | `changed` | erfüllt |
| Datei gelöscht | `missing` | erfüllt |
| Ursprünglicher Inhalt unter anderem Namen angegeben | `unchanged` | erfüllt |
| Kein Pfad, keine Datei angegeben | `path_missing` | erfüllt |
| Kein Pfad, `61 62 64` angegeben | `path_missing` | nicht im Kontrollfall, siehe X-2 |

Das JSON-Beispiel ist gültig und trägt alle Felder der Tabelle auf oberster Ebene und bei `recordings`.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `spec/lastenheft.md` · LH-FA-08, LH-FA-09, LH-FA-42, LH-FA-72, LH-FA-157, LH-RB-03, LH-RB-04 | geprüft, kein Widerspruch |
| `spec/specification.md` · SPEC-002, SPEC-004, SPEC-022, SPEC-024, SPEC-027, SPEC-039, SPEC-072 | geprüft, kein Widerspruch |
| `spec/specification.md` · Sperre, Vergleich und Umbenennen beim Speichern, Exitcode zu SPEC-111 | gelesen, ohne Befund |
| `spec/specification.md` · Prüfreihenfolge beim Öffnen | gelesen, ohne Befund |
| `spec/` · Abwärtsverweise auf `ARC-*`, ADR oder Slice | geprüft, ohne Befund |
| `spec/` · AGENTS §3.2, §3.4 und §3.7 im Diff | geprüft, ohne Befund |
| `docs/`, `harness/`, `README.md` | im Commit nicht geändert |
| Verhalten echter Browser | nicht geprüft, nur aus bekannten Schnittstellen abgeleitet |
| Unveränderte Abschnitte außerhalb der genannten Kennungen | nicht geprüft |
| `make gates` | nicht ausgeführt, nur `make docs-check` |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 3 |
| MEDIUM | 9 |
| LOW | 2 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** je Finding im Feld `klasse`, keine doppelt

## Verdikt

**Merge-blockierend:** ja, wegen X-1 bis X-3. Der Aufbau aus Verweisen mit Prüfsumme trägt, und der Kontrollfall stimmt.
Die Lücken liegen beim Browser, bei der Wiederholung und bei den Randfällen der CLI.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
