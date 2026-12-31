# Verifikation: slice-pegel-modulauswahl — 2026-12-31

**Gegenstand:** `slice-pegel-modulauswahl`, Commit `cc37af6` auf `main`, Diff `2fdf429..cc37af6`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
[LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md),
[ADR-0009](../plan/adr/0009-automatischer-browsertest.md),
[SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag),
[SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui)

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums mit 2 GB Speichergrenze, alle Läufe über `make`. Ein
Review-Report zum selben Stand wurde nicht gelesen.

## Ergebnis

Port und Route sind erfüllt. Die Ansicht zeigt die richtigen Werte, der dritte Punkt ist aber nur zum Teil belegt: Der
Browserfall zum beendeten Programm besteht auch dann, wenn „Erneut verbinden“ nichts tut (V-1). Das Programm selbst
verhält sich richtig. Die Sensor-Seite des Browsertests blieb entgegen der DoD unverändert (V-2).

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Port „Profile abfragen“ | erfüllt | `Profilabfrage` und `planung.Angebot` liefern Module mit Parametern, Einheiten, Vorgaben und Grenzen, geordnet nach Kennung. Ohne Sortierung wird `TestFesteReihenfolge` rot |
| 2: `GET /api/modules` | erfüllt | Am gebauten Programm abgefragt, siehe unten. Alle Felder der Tabelle in SPEC-067 vorhanden, 401 ohne und mit falschem Token |
| 3: Ansicht „Einrichten“ | zum Teil | Ansicht und verlorene Sitzung in allen vier Kombinationen belegt. Beendetes Programm: Verhalten richtig, Test in dieser Ansicht ohne Aussage (V-1) |
| `make gates` | grün | In der Kopie am unveränderten Stand, Exit 0 nach 48 s, 32 Browserfälle. Der Nachweis im Repo nennt ebenfalls `cc37af6` |
| Doku-Update | zum Teil | `README.md`, `README.de.md` und `harness/README.md` stimmen mit dem Stand überein. Sensor-Seite nicht geändert (V-2) |
| Review, Closure-Notiz, Register, Risiken, Paarungen, Ansicht durch den Auftraggeber | offen | Stehen nach Auftrag noch aus, kein Mangel |

## Am gebauten Programm

`bin/full/linux-amd64/dsp-analyser web` aus dem Repo, bytegleich mit dem Bau in der Kopie, gestartet an einem
Pseudoterminal und mit curl abgefragt.

| Anfrage an `/api/modules` | Ergebnis |
|---|---|
| ohne Token, falsches Token, Token in der Adresse, kodierter Pfad ohne Token, PUT ohne Token | 401 |
| GET mit Token | 200, `application/json`, `no-store`, fünf Abrufe bytegleich |
| HEAD mit Token | 200 |
| POST mit Token und Origin | 405 |
| POST ohne Origin, fremder Origin, fremder Host | 403 |
| Pfad mit Schrägstrich am Ende | 404 |
| nach zweitem Versuch mit demselben Startcode | 401 für den Austausch, die Sitzung liefert weiter 200 |
| nach Strg+C | Exitcode 0, keine Verbindung mehr |

| Angabe | Soll | Antwort und Ansicht |
|---|---|---|
| Fenster und Hop, Vorgabe | 1024 Frames (SPEC-121) | 1024, „1.024 Frames“ |
| Fenster und Hop, Grenzen | 1 bis 192 000 Frames (SPEC-121) | 1 und 192000, „1 bis 192.000 Frames“ |
| Verhältnis | höchstens das 64-Fache des Hops (SPEC-121) | „Fensterlänge höchstens das 64-Fache der Schrittweite“ |
| Kanäle, Rate | Grenzen aus `src/hexagon/model/audio/ort.go` | 1 bis 8, 8000 bis 192000 Hz |
| Kennung, Version | `level`, vorhanden | `level`, `1.0.0` |

Bildschirmfotos aus dem Browsertest wurden für Chromium bei 1280 und Firefox bei 360 CSS-Pixeln angesehen. Schritte,
Unterstreichung und Fokus stimmen, bei 360 brechen Wörter in der Tabelle um (V-3).

## Mutationen

Änderungen in der Kopie, danach das genannte Target. Mehrere Änderungen je Lauf nur bei getrennten Tests.

| Nr. | Änderung | Target | Ergebnis |
|---|---|---|---|
| M-1 | Sortierung entfernt | `make test` | rot |
| M-2 | Doppelte Kennung zugelassen | `make test` | rot |
| M-3 | Leere Kennung zugelassen | `make test` | rot |
| M-4 | Profile einmal erzeugt und geteilt | `make test` | rot |
| M-5 | Route vor die Sitzungsprüfung gezogen | `make test` | rot, 200 statt 401 |
| M-6 | Schreibende Methoden zugelassen | `make test` | rot |
| M-7 | Fehlende Liste als null | `make test` | rot |
| M-8 | Pegelmodul im Programm nicht registriert | `make test` | rot |
| M-9 | Vorgabe 2048, größtes Fenster 48 000, Rate bis 96 000 Hz, leerer Anzeigename | `make test` | je rot |
| M-10 | Falsche Zahl in der Bedingung | `make browser-check` | rot |
| M-11 | `integer` falsch gemeldet, zugleich Anzeigenamen von `window_frames` und `hop_frames` vertauscht | `make test` und `make browser-check` | **grün** |
| M-12 | Zeile „Kanäle“ zeigt die Rate | `make web-check` | rot |
| M-13 | Zeile „Benötigt“ entfernt | `make web-check` | **grün** |
| M-14 | Unterstreichung des Schritts entfernt | `make browser-check` | rot in vier Kombinationen |
| M-15 | Verlorene Sitzung ohne Hinweis auf den Neustart | `make web-check` und `make browser-check` | rot in vier Kombinationen |
| M-16 | „Erneut verbinden“ ohne Wirkung | `make browser-check` | **grün** in vier Kombinationen |
| M-17 | Tabelle mit Mindestbreite 30rem | `make browser-check` | rot bei 360 |

Drei weitere Änderungen an `App.svelte` scheiterten schon an der Typprüfung und sagen nichts über die Tests.
Zu M-16 bestand eine Gegenprobe: Wartet der Fall nach Enter auf eine gescheiterte Anfrage an `/api/modules`, ist er am
unveränderten Stand grün und mit M-16 in allen vier Kombinationen rot. Das belegt auch, dass der Knopf am
ausgelieferten Stand wirkt.

## Plan gegen Code

| Zeile aus §3 | Urteil |
|---|---|
| `spec/specification.md` | umgesetzt, Feldnamen in SPEC-067, Anzeigenamen in SPEC-001, Eintrag in der Historie |
| `src/hexagon/model/modul` | umgesetzt, der Vertragstest meldet fehlende Namen von Modul und Parameter |
| `src/hexagon/ports/driving` | umgesetzt |
| `src/hexagon/services/planung` | umgesetzt |
| `src/adapters/driving/web` | umgesetzt |
| `src/adapters/driving/web/ui/src` | umgesetzt |
| `src/adapters/driving/web/dist` | umgesetzt, `make web-bundle-check` grün |
| `src/bootstrap/full` | umgesetzt |
| Browsertest | umgesetzt mit drei Fällen, Mangel in V-1 |

- **Nicht im Plan, begründet:** `src/hexagon/services/analyse/pegel/pegel.go` trägt die Anzeigenamen.
  `web.Betreiben` ist jetzt eine Methode von `Zugang`, weil der Port hinzukommt.
- **Ausschlüsse aus §1:** eingehalten. Keine Dateiwahl, kein Start, keine Suche, kein Formular, kein Bedienelement.
  Der Port plant keine Aufträge, die Antwort nennt keine Grenzen für Dateigröße oder Ergebnisablage.
- **[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md):** eingehalten, `make arch-check` grün. Beide neuen
  Pakete tragen den Hinweis zur API.
- **[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md):** eingehalten, `make core-check` grün. Nur Full
  verwendet Angebot und Webzugang.
- **[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md):** eingehalten, `make lint` grün, Profil unverändert.
- **[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md):** eingehalten. Keine neue Bibliothek, Texte nur über
  Ausdrücke, ein Name mit `<b>` erscheint als Text.
- **[ADR-0009](../plan/adr/0009-automatischer-browsertest.md):** eingehalten. Der Lauf startet das gebaute Programm.
  Ein Fall bricht Anfragen an die API im Browser ab, bildet aber keine Antwort nach.

## Befunde

HIGH: keine.

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| V-1 | MEDIUM | Der Fall zum beendeten Programm prüft das erneute Verbinden nicht. Die erwartete Meldung und der Knopf stehen schon vor Enter auf der Seite, der Test besteht deshalb auch ohne neuen Versuch (M-16). Die DoD verlangt diese Prüfung im Browser. Der Komponententest prüft den Knopf nur in der nachgebildeten Seite, der ältere Fall in `start.pw.ts` nur das Startcode-Formular | `src/adapters/driving/web/ui/browsertest/einrichten.pw.ts:68` | Vor Enter `page.waitForEvent('requestfailed', …)` für `/api/modules` anlegen und danach abwarten. In beiden Browsern erprobt |
| V-2 | LOW | Die DoD nennt die Sensor-Seite des Browsertests im Doku-Update, der Commit ändert sie nicht. Ihr Inhalt ist weiterhin richtig. Es fehlt, dass ein Fall Anfragen im Browser abbrechen darf | `harness/sensors/browser-check.md:51` | Unter „Einen Fall ergänzen“ nennen, wofür `page.route` zulässig ist, oder in der Closure-Notiz begründen, warum nichts zu ändern war |
| V-3 | LOW | Bei 360 CSS-Pixeln brechen Wörter der Tabelle mitten im Wort: „Einstellu/ng“, „Fensterlä/nge“, „Schrittwe/ite“. SPEC-068 sieht für zusätzliche Tabellenbreite einen eigenen Scrollbereich vor | `src/adapters/driving/web/ui/src/Einrichten.svelte:88` | `overflow-wrap: anywhere` entfernen und die Tabelle in einen Scrollbereich setzen, vor der Ansicht durch den Auftraggeber |
| V-4 | LOW | Kein Test hält am echten Pegelprofil `integer` und die Zuordnung von Schlüssel zu Anzeigename (M-11). Beide Parameter haben gleiche Vorgaben und Grenzen, eine Vertauschung ist auch in der Ansicht unsichtbar. Mit dem Parameterformular würde sie falsche Werte binden | `src/hexagon/services/analyse/pegel/pegel.go:54` | Schlüssel, Name und Ganzzahligkeit in `pegel_test.go` festhalten |
| V-5 | LOW | Nach dem Komma in `log.New(z.Meldungen,"dsp-analyser…` fehlt das Leerzeichen, die Zeile entspricht nicht gofmt. Kein Gate meldet das, `.golangci.yml` schaltet keinen Formatierer ein | `src/adapters/driving/web/web.go:79` | Leerzeichen ergänzen. Ein Formatierer im Lint-Profil ist eine eigene Entscheidung |
| V-6 | INFO | Die Zeile „Benötigt“ für Abhängigkeiten prüft kein Test (M-13). Kein Modul hat bisher Abhängigkeiten | `src/adapters/driving/web/ui/src/Einrichten.svelte:44` | Im Komponententest eine Abhängigkeit ergänzen |
| V-7 | INFO | SPEC-001 zählt Samplefähigkeit, Beobachtungsbedarf und Latenz zum Profil. Der Port liefert davon nur die Samplefähigkeit, die Antwort nach SPEC-067 keine der drei. Die Ansicht braucht sie nicht | `src/hexagon/model/modul/profil.go:65` | Beim Risiko zur Form der Profilantwort in §6 berücksichtigen |

## Nicht geprüft

- Ausführung auf arm64, unverändertes Firefox und Screenreader
- Ende des Programms bei offener Ansicht ohne weitere Eingabe. Die Seite fragt nicht von selbst nach und zeigt weiter
  „Sitzung aktiv“
- Mehrere Module im gebauten Programm, es gibt nur eines
- `make gates` im Hauptrepo. Ausgeführt wurde der Lauf in der Kopie
- Aussagen der Commit-Nachrichten und die Closure-Punkte

## Vor dem Schließen zu tun

1. V-1 beheben und den Fall einmal mit einem Knopf ohne Wirkung rot sehen.
2. V-2 bis V-5 beheben oder annehmen, V-3 vor der Ansicht durch den Auftraggeber.
3. Review-Report auswerten, Ausgänge der zwei Risiken setzen, Register fortschreiben, §7 füllen, DoD abhaken,
   `make gates`.
