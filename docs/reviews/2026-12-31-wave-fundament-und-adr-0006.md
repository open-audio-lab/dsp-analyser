# Review-Report: wave-fundament-und-adr-0006 — 2026-12-31

**Review-Art:** Plan und Design — Welle `wave-fundament` mit fünf Slice-Plänen, Roadmap und
[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md).

**Gegenstand:** nicht committeter Arbeitsbaum auf `main` über `f42ce29`: `wave-fundament`,
`slice-fundament-audioblock`, `slice-fundament-importregeln`, `slice-fundament-linter`,
`slice-fundament-startprogramme`, `slice-fundament-web-zugang`, Roadmap,
[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) und ADR-Index.

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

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

- LH-FA-27, LH-FA-156 bis LH-FA-158, LH-QA-06, LH-QA-13, LH-QA-75, LH-RB-01 bis LH-RB-04
- SPEC-002, SPEC-022, SPEC-023, SPEC-033, SPEC-052, SPEC-067, SPEC-068, SPEC-112, LH-FA-24.a, LH-FA-27.a,
  LH-FA-71.a, LH-FA-156.a, LH-FA-157.a, `spec/architecture.md` §1, §2 und die Stellen zu ARC-019
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
  (angenommen), [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (Proposed)
- `AGENTS.md` (Hard Rules), `harness/README.md`, `harness/conventions.md`, `MR-001`, `MR-002`
- `v7.2.0` · `regelwerk/modul-04-adrs.md`, `regelwerk/modul-05-planning-harness.md`,
  `regelwerk/modul-06-roadmap.md`, `regelwerk/grundlagen-referenz-richtung.md`
- Vorgaben des Auftraggebers: Prüfung am Host ohne Docker, früher Beginn der Web-Oberfläche, a-check v0.27.0
  mit dem ersten Produktcode

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| X-1 | HIGH | Der Audioblock ist Produktcode und liegt als erster Slice auf `main`, bevor a-check, Importformtest, Lint-Profil, Suche nach `//nolint` und Core-Prüfung bestehen. Die angenommenen ADRs verlangen, dass „der erste Produktcode“ diese mitbringt. Die Welle verteilt die Pflicht in eigener Auslegung auf vier Slices. Bleibt die Welle nach dem ersten Slice stehen, sind Pflichten ohne Gate fällig, und keine ADR und kein Carveout nennt die Ausnahme | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) | `docs/plan/planning/wave-fundament.md` · „Diese Pflicht erfüllt die Welle als“ | nein | Plan legt angenommene ADR um |
| X-2 | MEDIUM | Der Slice legt `src/bootstrap/full` an, obwohl Full nach der ADR erst mit dem ersten Adapter seines Umfangs entsteht. Bis zum Web-Adapter baut `make` ein Programm, das sich Full nennt und nichts aus dessen Umfang enthält. Der Plan benennt das selbst als Risiko, nicht als Abweichung | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) §Konsequenzen | `docs/plan/planning/open/slice-fundament-startprogramme.md` · „Full unterscheidet sich vor dem ersten eigenen Adapter nur durch seinen Ort von Core“ | nein | Plan legt angenommene ADR um |
| X-3 | MEDIUM | Drei Liefer-Punkte bündeln Listener und Befehl, Sitzungsprotokoll, Oberfläche, Offline-Lauf in zwei Browsern und über „nach ADR“ drei statische Prüfungen samt Content Security Policy. Betroffen sind Adapter, Verdrahtung und Browseroberfläche, also mehr als zwei Schichten. Die drei Prüfungen stehen nur in §3, der Slice kann ohne sie als erfüllt gelten | `v7.2.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice | `docs/plan/planning/open/slice-fundament-web-zugang.md` · „dazu die statischen Prüfungen aus“ | nein | Slice zu groß, Liefer-Punkt gebündelt |
| X-4 | MEDIUM | Die Liste „Geprüft sind“ lässt Regeln der Vertrauensgrenze ARC-019 aus: `POST /session` ohne Origin, Host mit falschem Port, Hostprüfung auf statischen Routen, gleichzeitiger Codeaustausch, fehlende CORS-Freigabe und `Cache-Control: no-store`. Ein Adapter, der einen fehlenden Origin durchlässt, besteht die Liste. Offen bleibt auch, wohin der Startcode geht, wenn die Ausgabe in eine Datei umgeleitet ist, SPEC-067 nennt nur das interaktive Terminal | SPEC-067, LH-QA-13 | `docs/plan/planning/open/slice-fundament-web-zugang.md` · „Geprüft sind falscher und wiederholter Code (401)“ | nein | Negativtest zu neuem Vertrag fehlt |
| X-5 | MEDIUM | a-check v0.27.0 meldet ein Paket ohne Schicht in der Voreinstellung nur als Hinweis und endet mit 0. Rot wird es erst mit `coverage: fail` in der Regeldatei. Der Plan nennt weder die Einstellung noch eine Gegenprobe dazu, seine Gegenproben gelten nur verbotenen Kanten. Ein neuer Dienst außerhalb der Regeldatei bliebe ungeprüft bei grünem Gate | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) §Fitness Function, „Jedes Paket unter `src/` gehört zu genau einer Schicht“ | `docs/plan/planning/in-progress/slice-fundament-importregeln.md` · „Gegenprobe außerhalb des Arbeitsbaums, dass eine verbotene Kante gemeldet wird“ | nein; Gegenproben 6 und 7 | Zusage zur Prüfabdeckung zu weit |
| X-6 | MEDIUM | Der Fachtyp soll nur 8 bis 192 kHz annehmen. SPEC-002 verlangt für den Block eine positive Abtastrate, die Grenze prüft nach LH-FA-27.a der Empfänger. LH-FA-71.a erlaubt interne Raten bis zum Achtfachen, bei 48 kHz sind das 384 kHz. Einen Block mit dieser Rate wiese das Modell ab | SPEC-002, LH-FA-27.a, LH-FA-71.a | `docs/plan/planning/open/slice-fundament-audioblock.md` · „Rate 8 bis 192 kHz, 1 bis 8 benannte Kanäle“ | nein | Eingangsgrenze im Fachtyp |
| X-7 | MEDIUM | Strom- und Abschnittskennung, Startframe, Framezahl, Zeitursprung und Abbildung auf die Quellzeit gehören zum Block. Die DoD nennt sie nicht, und die Abgrenzung schließt nur die Zeitabbildung über Abschnitte hinweg aus. Der Slice kann ohne Sampleposition und Zeitreferenz als erfüllt gelten, die Folgewelle baut darauf | SPEC-002, LH-FA-27 | `docs/plan/planning/open/slice-fundament-audioblock.md` · „für den Blocktyp“ | nein | Pflichtfeld weder geliefert noch ausgeschlossen |
| X-8 | MEDIUM | Die ADR nennt nur Werkstatt und Projektprüfung als Rechenwege im Browser und lässt JavaScript sonst Messwerte umrechnen. Die Chorus-Simulation ist Teil von LH-FA-156 (Muss), hat eigene Regler, und die Browseransicht zeichnet sie, SPEC-067 führt dafür keinen Endpunkt. Für die erste Ergebnisansicht mit Simulation sagt die ADR weder, wer die Kurve rechnet, noch greift ihr Trigger eindeutig | LH-FA-156, LH-FA-156.a, SPEC-068, `spec/architecture.md` „zeichnet die Chorus-Simulation“ | `docs/plan/adr/0006-technik-der-web-oberflaeche.md` · „Für die Rechenwege“ und „Die erste Ansicht soll Signale im Browser berechnen“ | nein | Kontext der ADR unvollständig |
| X-9 | MEDIUM | Die Folgewelle liefert mit dem Pegelmodul den ersten Rechencode. Zahlenformat, Rundungsort und zugehörige Typprüfungen regelt eine ADR, die Proposed ist. Der Trigger nennt sie nicht, die Typprüfung steht erst in der übernächsten Welle. `wave-fundament` sagt „nach dem ersten Analysemodul“, die ADR „mit dem ersten Produktcode“ | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), `v7.2.0` · `regelwerk/modul-06-roadmap.md` §Roadmap-Struktur | `docs/plan/planning/in-progress/roadmap.md` · „der automatische Browsertest ist in einer ADR entschieden“ | nein | Vorbedingung fehlt im Trigger |
| X-10 | MEDIUM | Der Slice verlangt Auswertung und Diagnose unbekannter Befehle, sein Plan enthält aber nur Verdrahtung und Startprogramme. Kommandozeilenargumente übersetzt nach der Architektur ARC-002 unter `src/adapters/driving`. Ohne diesen Adapter landet die Befehlsauswertung in `src/bootstrap`, wo a-check sie nicht beanstandet, und `web` baut darauf auf | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) „rufen nur Konstruktor und Driving Adapter auf“, ARC-002 | `docs/plan/planning/open/slice-fundament-startprogramme.md` · „Startprogramme ohne Fachlogik“ | nein | Komponente fehlt im Plan |
| X-11 | MEDIUM | Kein Slice führt die Tests von Core mit `CGO_ENABLED=0` aus. Der eine verlangt nur den Bau, der andere nennt Tests ohne diese Einstellung. Ein Test, der CGO voraussetzt, bliebe unbemerkt | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) §Fitness Function, LH-RB-01 | `docs/plan/planning/open/slice-fundament-startprogramme.md` · „bauen mit `CGO_ENABLED=0`“ | nein | Fitness Function ohne Träger |
| X-12 | LOW | Der Plan liefert die Ansicht „Sitzung öffnen“, nennt SPEC-068 aber nicht. Dort stehen Feldfokus und Korrekturmeldung bei falschem Code. Die leere Sitzung führt laut SPEC-068 zur Einrichtung, die es in diesem Slice nicht gibt, eine Aussage dazu fehlt | SPEC-068, `v7.2.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice | `docs/plan/planning/open/slice-fundament-web-zugang.md` · „Berührte Spec-Stellen“ | nein | Spec-Stelle nicht genannt |
| X-13 | LOW | Für ungültige Argumente legt SPEC-052 Exitcode 2 fest, der Plan verlangt nur einen Wert ungleich null | SPEC-052 | `docs/plan/planning/open/slice-fundament-startprogramme.md` · „Exitcode ungleich“ | nein | DoD schwächer als Spezifikation |
| X-14 | LOW | Die umgesetzte ADR schärft SPEC-023 und ARC-012, der Plan nennt beide nicht. Das Doku-Update führt weder die Werkzeugtabelle der Spezifikation noch eine Sensor-Seite, obwohl das neue Gate selbst festlegt, was es prüft | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), Konventionen im ADR-Index | `docs/plan/planning/open/slice-fundament-startprogramme.md` · „Doku-Update: `README.md`, `README.de.md`“ | nein | Spec-Stelle nicht genannt |
| X-15 | LOW | Mit dem Go-Pin werden Aussagen falsch, die das Doku-Update nicht nennt: „Das Inventar führt beides nicht“ und „Die Liste führt beides nicht“ in den beiden Sensor-Dateien, „Eine Implementierung liegt nicht vor“ in `harness/README.md` §Safety und der Ist-Stand der beiden README | `harness/README.md` §Minimal agent workflow, Schritt 7 | `docs/plan/planning/open/slice-fundament-audioblock.md` · „Doku-Update: `AGENTS.md` §3.1“ | nein | Folgedokument nicht genannt |
| X-16 | LOW | Der Closure-Trigger bindet die Zahl fünf, während zwei Slices eine Teilung ausdrücklich vorsehen. „Über ihre Targets geholt“ trifft auf Go nicht zu, dafür ist kein Bezugs-Target vorgesehen. Wird die ADR zur Oberfläche nicht angenommen, ist die Closure ohne Umplanung unerreichbar | `v7.2.0` · `regelwerk/modul-06-roadmap.md` §Roadmap-Regeln | `docs/plan/planning/wave-fundament.md` · „Alle fünf Slices liegen in `done/`“ | nein | Trigger ungenau |
| X-17 | LOW | Die ADR verlangt eine Erprobung, dass Go bei abweichender `go.mod` nicht umschaltet. Der Plan spricht nur von einer abweichenden Go-Version. Ein geänderter Inventarwert erfüllt den Wortlaut, ohne das Umschalten zu berühren | [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) §Konsequenzen | `docs/plan/planning/open/slice-fundament-audioblock.md` · „der Versuch ist dokumentiert“ | nein | DoD schwächer als ADR |
| X-18 | LOW | Die einzige Option mit voller Typprüfung koppelt sie an Framework und Bundler, deren Pakete dann das Gegenargument liefern. Nicht verglichen ist JavaScript ohne Build-Schritt mit reiner Typprüfung als Gate. Gerade die fehlende Typprüfung führt die ADR als Nachteil der gewählten Option | `v7.2.0` · `regelwerk/modul-04-adrs.md` §Ziel-Form: ADR (MADR) | `docs/plan/adr/0006-technik-der-web-oberflaeche.md` · „TypeScript mit Framework und Bundler“ | nein | Alternative fehlt |
| X-19 | LOW | „Keine Werkzeuge über die des Go-Codes hinaus“ steht neben der Folgepflicht, einen Browsertest mit Werkzeug und Pin einzuführen. Bringt er Node mit, entfällt das Hauptargument gegen TypeScript, ein Trigger dafür fehlt | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) | `docs/plan/adr/0006-technik-der-web-oberflaeche.md` · „Die Oberfläche braucht keine Werkzeuge über die des Go-Codes hinaus“ | nein | Konsequenz zu günstig dargestellt |
| X-20 | LOW | Die Verbotsliste nennt mehrere Wege nicht, die ebenso Markup aus Text erzeugen: `setHTMLUnsafe`, `createContextualFragment`, `DOMParser` und `srcdoc`. Die Textsuche ließe sie durch. Fremde Skripte sperrt weiterhin die Content Security Policy | LH-QA-13, SPEC-067 „behandeln Nutztexte als Text“ | `docs/plan/adr/0006-technik-der-web-oberflaeche.md` · „`innerHTML`, `outerHTML`, `insertAdjacentHTML`“ | nein | Verbotsliste lückenhaft |
| X-21 | LOW | Die dritte Welle vergleicht Exporte mit der CLI, aber keine Welle nennt die Dateianalyse der CLI. Beim ersten Dateiadapter fehlt der Vertragstest des Ports, genannt ist nur der des Moduls | LH-QA-75, [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) §Konsequenzen | `docs/plan/planning/in-progress/roadmap.md` · „Export mit CLI-Vergleich“ | nein | Vorleistung nicht eingeplant |
| X-22 | INFO | Die Erprobung der Importform lief mit a-check v0.26.0, gepinnt wird v0.27.0. Eine Stichprobe mit v0.27.0 bestätigt je fünf Schreibweisen, die Reihe mit 301 zulässigen Formen ist nicht wiederholt | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) §Fitness Function | `docs/plan/planning/in-progress/slice-fundament-importregeln.md` · „`a-check` v0.27.0 ist nach“ | nein; Gegenproben 2 bis 5 | Erprobung an anderer Version |
| X-23 | INFO | Browser bieten mit Trusted Types eine Sperre für `innerHTML` zur Laufzeit. Sie könnte die benannte Lücke der Textsuche verkleinern. Die Unterstützung in den Zielbrowsern ist hier nicht geprüft | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) | `docs/plan/adr/0006-technik-der-web-oberflaeche.md` · „Die Suche nach ausgeschlossenen Funktionen ist eine Textsuche“ | nein | Hinweis |

## Antworten auf die Prüffragen

### 1. Zuschnitt

| Slice | Größe | Einzeln lieferbar |
|---|---|---|
| `slice-fundament-audioblock` | hält die Regeln, bündelt aber Go-Gerüst und Fachtyp | ja |
| `slice-fundament-importregeln` | hält die Regeln, a-check und Importformtest gehören nach der ADR in dieselbe Änderung | ja |
| `slice-fundament-linter` | hält die Regeln | ja, unabhängig von den Importregeln |
| `slice-fundament-startprogramme` | an der Grenze. Abhängigkeitsprüfung und Typprüfung sind zwei eigene Prüfprogramme, die Teilung ist als Rückführung benannt | ja |
| `slice-fundament-web-zugang` | zu groß, siehe X-3 | ja |

Die Start-Trigger sind beobachtbar und widerspruchsfrei. Die Reihenfolge ist der Kern von X-1. Fachlich braucht der
Web-Zugang den Audioblock nicht, die Kette stellt ihn trotzdem davor.

### 2. Folgepflichten

| Pflicht oder Fitness Function | Träger |
|---|---|
| [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md): a-check mit Pin, Bezug, Regeln, Target | `slice-fundament-importregeln`, Lücke X-5 |
| [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md): Go-Test zur Importform in derselben Änderung | `slice-fundament-importregeln` |
| [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md): Verdrahtung von Core, Erlaubnisliste, Typprüfung | `slice-fundament-startprogramme` |
| [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md): Tests von Core mit `CGO_ENABLED=0` | keiner, X-11 |
| [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md): Full mit dem ersten Adapter | zu früh, X-2 |
| [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md): Go in der Pin-Liste, Erprobung ohne Umschalten | `slice-fundament-audioblock`, ungenau, X-17 |
| [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md): Profil, Pin, Bezug, Targets, Suche, Spezifikation | `slice-fundament-linter` |
| [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md): Vertragstests und unabhängiges Testmodul | erst mit Adapter und Modul fällig, Folgewelle, X-21 |

Die Verteilung auf die Welle ist mit dem Wortlaut nicht vereinbar. „Der erste Produktcode bringt“ bindet die Pflicht
an die Änderung, nicht an ein Bündel. Eine Reihenfolge, in der die Prüfungen vor dem Produktcode liegen, erfüllt
ihn dagegen.

### 3. Welle

Der Start-Trigger ist zulässig: beobachtbar, eingetreten und kein Ergebnis der Welle. Der Closure-Trigger beobachtet
mit dem frischen Klon und dem gemeinsamen Lauf mehr als die einzelnen DoDs. Alle Bedingungen sind beobachtbar,
erreichbar mit den Einschränkungen aus X-16. Die Vorschau ist in der Reihenfolge schlüssig und beginnt früh mit der
Oberfläche, es fehlen X-9 und X-21.

### 4. DoD-Punkte

Prüfbar sind sie überwiegend. `GET /api/jobs` im leeren Zustand ist im Adapter einlösbar, weil ARC-019 die
Reservierung besitzt. Abweichungen von der Spezifikation stehen in X-4, X-6, X-7, X-12 und X-13. Nicht einlösbar ist
im Web-Zugang nur der Übergang der leeren Sitzung zur Einrichtung.

### 5. ADR zur Oberfläche

Die Wahl trägt. Sachlich richtig sind die Aussagen zu `embed`, zu Typtabellen des Rechners, zur Lockerung der
Content Security Policy für WebAssembly, zu den Direktiven ohne Rückfall auf `default-src`, zur Sperre von `eval`
und zu Übersetzern, die Typen nur entfernen. Der Umfang des Prototyps stimmt (7288 Zeilen). Zu Chromium und Firefox
aus SPEC-068 passt die Wahl, die ADR nennt sie nicht. Die Fitness Function ist mit den benannten Grenzen prüfbar.
Offen sind X-8 und X-18 bis X-20.

### 6. Form

Kopf, Abschnitte und DoD-Listen folgen den Vorlagen. Die ADR nennt keinen Slice und keine Welle, die Spec-Dateien
sind unverändert. Kommentarregeln und Zustandsfelder sind eingehalten, Roadmap, Welle und Slices nennen dieselben
Kennungen und Bezüge.

## Gegenproben

Alle Läufe außerhalb des Repos. a-check v0.27.0 wurde anonym nach dem Muster von `tools/harness/dcheck-fetch.sh`
bezogen, Digest `sha256:3e490399…0665`.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | `a-check --version` und `a-check version` | „a-check 0.27.0“ mit 0, der zweite Aufruf endet mit 2. Die Prüfform `Anwesenheit` im Plan passt |
| 2 | verbotener Import einzeln, mit Alias, mit Punkt, mit `_` | je gemeldet, Exitcode 1 |
| 3 | verbotener Import in mehrzeiliger Gruppe mit Kommentar und Alias | gemeldet, Exitcode 1 |
| 4 | Backticks, einzeilige Gruppe, hinter der Paketzeile | nicht gemeldet, wie in der ADR |
| 5 | Alias `größe`, fehlender Leerraum | nicht gemeldet, wie in der ADR |
| 6 | Paket ohne Schicht, Voreinstellung | nur Hinweis, Exitcode **0** |
| 7 | Paket ohne Schicht, `coverage: fail` | `layer-unassigned`, Exitcode 1 |
| 8 | `golangci-lint config verify` v2.15.0 ohne Netz, gültige und ungültige Datei | 0 und 3, die Schemaprüfung braucht kein Netz |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/plan/planning/` | Befunde X-1 bis X-7, X-9 bis X-17, X-21, X-22. `slice-fundament-linter` geprüft, ohne Befund |
| `docs/plan/adr/` | Befunde X-8, X-18 bis X-20, X-23. Der ADR-Index ist geprüft, ohne Befund |
| `spec/` | unverändert, nur als Maßstab gelesen |
| `repo.mk`, `d-check.mk`, `tools/harness/` | unverändert. Pin-Liste, Inventar und beide Prüfungen tragen die geplanten Zeilen für Go, a-check und golangci-lint ohne Skriptänderung, ohne Befund |
| `docs/ui/` | nur Stichproben zum Prototyp, ohne Befund |

Nicht geprüft: Verhalten von Go, weil keine Go-Befehle liefen, Browserverhalten, weil keine Seite besteht, und die
Unterstützung von Trusted Types.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 10 |
| LOW | 10 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Plan legt angenommene ADR um (2) · Spec-Stelle nicht genannt (2) · Negativtest zu
neuem Vertrag fehlt · Zusage zur Prüfabdeckung zu weit. Die letzten beiden traten schon in Vorläufen auf.

## Verdikt

**Welle startklar:** nein. X-1 betrifft den ersten Slice und damit den Start.

**[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) annehmbar:** noch nicht. Die Entscheidung selbst ist
nicht in Frage gestellt. X-8 sollte vorher geklärt sein, weil der Text nach der Annahme fest ist.

**Merge-blockierend:** ja — X-1.

**Übergabe:** Findings gehen an den Planner. Der Report ist ein Lauf-Beleg und ersetzt keine Verifikation gegen die
Anforderungen.
