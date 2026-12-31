# Review-Report: slice-fundament-startseite — 2026-12-31

**Review-Art:** Code — gegen Plan, Entscheidungen, harte Regeln und Konventionen, dazu rohe Anfragen an das gebaute
Programm, Proben der Ansicht und Gegenproben zu den Tests.

**Gegenstand:** `slice-fundament-startseite`, Diff `81a827b..d6fdcba`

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

- Plan `slice-fundament-startseite`
- [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md), [ADR-0008](../plan/adr/0008-pnpm-als-paketmanager.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)
- SPEC-067, SPEC-068 („Sitzung öffnen“, „Bedienung mit Tastatur und schmalem Fenster“), SPEC-117
- `AGENTS.md` (Hard Rules, besonders §3.7)
- Beobachtung `BEO-GES/pruefung-laesst-umwege-offen`, Reports zu `slice-fundament-web-sitzung` und
  `slice-fundament-web-werkzeuge`

Angenommen und nicht gemeldet: Der automatische Browsertest fehlt, das Skript des Browserlaufs liegt außerhalb des
Repos, und nach dem Entsperren folgt noch keine Einrichtung.

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| T-1 | HIGH | Der Kommentar beschreibt im Konjunktiv, was ohne die Sperre geschähe. Der Skill führt diese Form als HIGH, ebenso eingestuft war W-1 in `slice-fundament-web-werkzeuge`. Auf das Verhalten wirkt sie sich nicht aus | `AGENTS.md` §3.7 | `src/adapters/driving/web/ui/src/SitzungOeffnen.svelte` · „Ein zweites Absenden träfe auf den verbrauchten Code.“ | nein | Kommentar beschreibt verworfene Alternative |
| T-2 | MEDIUM | Kein Test belegt, dass der Zugang mit unvollständigem Bündel nicht startet. `TestPflichtdateien` ruft nur das Laden über `PruefeSeite` auf, nicht `Betreiben`. Verwirft `Betreiben` den Fehler, bleibt `make test` grün. Testkommentar und Sensor-Seite sagen den Nachweis für den Start zu | SPEC-067 „Der Start ohne lokale Pflichtressourcen scheitert vor Freigabe“ | `src/adapters/driving/web/seite_test.go` · „dass der Zugang mit unvollständigem Bündel nicht startet“ und `harness/sensors/web-check.md` · „der Zugang trotz fehlender Pflichtdatei startet“ | ja; Fall 4, kein Gate | Prüfumfang kleiner als zugesagt |
| T-3 | LOW | Zwei Teile der Bedienung lassen sich entfernen, ohne dass `make web-check` rot wird: das Formular, an dem das Absenden mit Enter hängt, und alle Kennzeichnungen für assistive Technik (`role="alert"`, `role="status"`, `aria-disabled`). Die Tests klicken den Knopf und lesen nur den Text | SPEC-068, Maintainability | `src/adapters/driving/web/ui/src/App.test.ts` · „button[type=submit]“ | ja; Fälle 5 und 6 | Verhalten ohne Test |
| T-4 | LOW | Jede Meldung kennzeichnet das Feld als ungültig, auch „Keine Verbindung zum Programm“ und eine unerwartete Antwort. Der Code ist in diesen Fällen nicht beanstandet | SPEC-068 (Fehlerzuordnung) | `src/adapters/driving/web/ui/src/SitzungOeffnen.svelte` · „aria-invalid={meldung !== ''}“ | ja; Fall 7 | Meldung am falschen Ort |
| T-5 | LOW | Antwortet das Programm nicht, ohne die Verbindung zu trennen, wartet die Seite ohne Frist und ohne Meldung. Nach dem Neuladen ist der Hauptbereich leer, nur die Kopfzeile nennt „Sitzung wird geprüft“. Beim Absenden wird nur der Knopf blasser, weitere Versuche bleiben ohne Reaktion | SPEC-067 (Hinweis bei Verbindungsverlust), Maintainability | `src/adapters/driving/web/ui/src/api.ts` · „antwort = await fetch(pfad, anfrage);“ | ja; Fälle 3 und 8 | Fehlende Frist |
| T-6 | LOW | Der Hinweis auf den Neustart wird zusammen mit seinem Statusbereich eingefügt, danach geht der Fokus ins Feld, dessen Beschreibung den Hinweis nicht nennt. Ob ein Screenreader ihn vorliest, ist damit nicht gesichert. Ebenso ändert ein zweites leeres Absenden nichts an der Meldung und löst keine neue Ansage aus | SPEC-068 (Statusmeldung für assistive Technik) | `src/adapters/driving/web/ui/src/SitzungOeffnen.svelte` · „class="hinweis" role="status"“ | teilweise; Fälle 9 und 10, die Ansage selbst nicht | Meldung für assistive Technik unsicher |
| T-7 | LOW | Prüfungen der Sitzung können sich überholen, die zuletzt eintreffende Antwort gewinnt. Nach zwei Klicks auf „Erneut verbinden“ wechselt die Ansicht von „Sitzung geöffnet“ zurück auf „Verbindung gestört“. Nach dem Austausch bleibt das leere Codefeld bis zur Antwort auf den Auftragsstand bedienbar, Enter meldet dort „Bitte den Startcode eingeben“, obwohl der Code angenommen ist | SPEC-068, Maintainability | `src/adapters/driving/web/ui/src/App.svelte` · „const antwort = await ladeAuftragsstand(token);“ | ja; Fälle 11 und 12 | Überlappende Anfragen |
| T-8 | LOW | Nach dem Öffnen und bei gestörter Verbindung liegt der Fokus auf der Überschrift, deren Umrandung abgeschaltet ist. SPEC-068 verlangt ohne Ausnahme, dass der Fokus sichtbar bleibt | SPEC-068 „Der Fokus bleibt sichtbar“ | `src/adapters/driving/web/ui/src/App.svelte` · „h1[tabindex='-1']:focus“ | nein | Umsetzung weicht von Spezifikation ab |
| T-9 | LOW | Zwei Kommentare treffen nicht in jedem Fall zu. Die Content Security Policy fehlt auf Antworten, die `net/http` selbst erzeugt, etwa 400 ohne Host. Scheitert „Erneut verbinden“ wieder, besteht der fokussierte Knopf weiter, der Fokus springt trotzdem auf die Überschrift | `AGENTS.md` §3.7 | `src/adapters/driving/web/seite.go` · „Content Security Policy jeder Antwort“ und `src/adapters/driving/web/ui/src/App.svelte` · „Das zuvor fokussierte Element besteht nicht mehr.“ | ja; Fälle 2 und 13 | Aussage widerspricht Verhalten |
| T-10 | LOW | Die Zeile zu `make test` nennt jetzt die eingebetteten Web-Dateien, ihre Bindung aber weder [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) noch `LH-FA-156` | `AGENTS.md` §4 (Bindung je Target) | `harness/README.md` · „eingebettete Web-Dateien“ | nein | Bindung unvollständig |
| T-11 | INFO | Fehlt eine Pflichtdatei, meldet das Programm SPEC-117 `LISTEN_FAILED`. Die Spezifikation beschreibt diesen Code nur für Bindung, Betriebsstörung und Abbruch und ordnet dem Fall keinen zu | SPEC-067, SPEC-117 | `src/adapters/driving/web/seite.go` · „eingebettete Oberfläche unvollständig, es fehlt“ | nein | Fehlerfall ohne Zuordnung |
| T-12 | INFO | Die Prüfung der CSS-Dateien sucht nach bekannten Einbindungen. `image("https:…")` und `cross-fade("…")` meldet sie nicht, die Content Security Policy sperrt fremde Quellen weiterhin. Dass Adressen im JavaScript ungeprüft sind, sagt [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md), der Abschnitt „Grenze“ der Sensor-Seite nicht | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) (Fitness Function) | `harness/sensors/web-check.md` · „oder CSS eine Datei oder Adresse einbindet“ | ja; Fall 14 | Grenze der Prüfung nicht genannt |
| T-13 | INFO | Die Ansicht „Verbindung gestört“ mit „Erneut verbinden“ und der gesperrte Tabspeicher kommen im Browserlauf nicht vor. Die Liste „Nicht geprüft“ nennt beides nicht | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) (Folgepflicht zum Browserlauf) | `docs/reviews/2026-12-31-slice-fundament-startseite-browserlauf.md` · „## Nicht geprüft“ | nein | Grenze der Prüfung nicht genannt |

T-2 steht als MEDIUM, weil dasselbe Muster schon mehrfach gemeldet ist und die Dokumentation den Nachweis ausdrücklich
zusagt. T-3 steht als LOW, weil keine Dokumentation diese Prüfung zusagt und der Browserlauf Enter abdeckt. T-5 steht
als LOW, weil keine Daten und kein Zugang betroffen sind und die Anfrage nach dem Fortsetzen des Programms
weiterläuft.

### Fehlerszenario

| ID | Szenario |
|---|---|
| T-1 | Wer die Stelle ändert, liest eine Folge statt der geltenden Zusage. Ändert sich der Umgang mit verbrauchten Codes, bleibt der Satz stehen und beschreibt etwas, das es nicht mehr gibt |
| T-2 | Eine Änderung in `Betreiben` protokolliert den Fehler nur noch oder verwirft ihn. Alle Gates sind grün. Fehlt später eine Datei, gibt das Programm Adresse und Startcode aus, und der Browser zeigt 404 oder eine leere Seite |
| T-5 | Der Nutzer drückt im Terminal Strg+Z statt Strg+C. Das System nimmt Verbindungen weiter an, die Seite bleibt nach dem Neuladen leer und nennt keine Ursache |

## Erprobung

Kopie von `d6fdcba` außerhalb des Arbeitsbaums, linux/amd64. Das gebaute Programm lief an einem Pseudoterminal. Die
Proben der Ansicht liefen als zusätzliche Komponententests in der nachgebildeten Seite.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make test`, `make full-check`, `make lint`, `make arch-check`, `make web-check`, `make web-bundle-check`, `make docs-check-host` | je 0 |
| 2 | Gebautes Programm: 13 Pfadformen, fünf schreibende oder unbekannte Methoden mit und ohne Origin, fremder Origin, `Range`, Austausch, zweiter Austausch, Auftragsstand, Anfrage ohne Host | Dateien nur unter ihrem Pfad mit Typ, Content Security Policy und `no-store`, sonst 404. Methoden 405 mit `Allow`, ohne Origin 403, fremder Origin 403. Zweiter Austausch 401. Kein Startcode in einer Antwort auf GET. Ohne Host 400 **ohne** Content Security Policy |
| 3 | Programm mit SIGSTOP angehalten, Anfrage gesendet | Verbindung angenommen, **keine Antwort in 4 s**. Nach Fortsetzen und Strg+C Exitcode 0 |
| 4 | `Betreiben` verwirft den Fehler aus `ladeSeite`, `make test` | **0** |
| 5 | `role="alert"`, beide `role="status"`, `aria-disabled`, Auswahl des Feldinhalts und Leeren des Codes entfernt, `make web-check` | **0** |
| 6 | Formular durch ein `div` mit Klick am Knopf ersetzt, `make web-check` | **0** |
| 7 | Verbindung beim Senden getrennt | Meldung zur Verbindung, Feld mit `aria-invalid="true"` |
| 8 | Antwort bleibt aus, beim Senden und beim Laden | keine Meldung, beim Laden leerer Hauptbereich |
| 9 | Ungültiges Token im Tabspeicher | Hinweis auf Neustart, Token entfernt, Fokus im Feld |
| 10 | Zweimal leer absenden | beim zweiten Mal keine Änderung am Meldungsbereich |
| 11 | Zweimal „Erneut verbinden“, zweite Antwort gültig, danach erste mit 500 | erst „Sitzung aktiv“, dann **„Verbindung gestört“** |
| 12 | Austausch gelungen, Auftragsstand steht aus, erneut senden | leeres Feld, „Keine Sitzung“, Meldung „Bitte den Startcode eingeben.“ |
| 13 | „Erneut verbinden“ scheitert erneut | gleicher Text, Fokus vom Knopf auf die Überschrift |
| 14 | `pruefeInhalt` mit zwölf Zusätzen in HTML, SVG und CSS | HTML und SVG melden alle acht. In CSS ohne Befund: `image("https:…")`, `cross-fade("…")` und das unschädliche `local("…")` |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web` | Host und Origin werden vor jeder Datei geprüft, die API verlangt weiter die Sitzung. Ohne Sitzung sichtbar sind nur die Dateien des Bündels. Kein Weg zu anderen Dateien gefunden. Content Security Policy entspricht [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md). Befunde T-2, T-9, T-11 |
| `src/adapters/driving/web/ui` | Code nur im Inhalt der Anfrage, Token nur im Speicher des Tabs und im Bearer-Header, keine Ausgabe in Adresse oder Konsole. Falscher und leerer Code, doppeltes Senden, ungültiges Token und gesperrter Speicher verhalten sich wie verlangt. Keine ausgeschlossenen Namen. Befunde T-1, T-3 bis T-9 |
| `src/adapters/driving/web/dist` | Neuer Bau ergibt dieselben Dateien, fremder Code nur von Svelte mit Lizenzhinweis, ohne Befund |
| `README.md`, `README.de.md` | Ist-Stand und Aufrufe treffen zu, beide Sprachen gleich, ohne Befund |
| `harness/` | Befunde T-2, T-10, T-12 |
| `docs/reviews/`, Browserlauf | Versionen stimmen mit den installierten Snaps überein, Grenzen des Aufbaus sind offen genannt. Befund T-13 |
| Harte Regeln | Keine Suppression, keine gelockerte Schwelle, keine Änderung an einer ADR. Kommentare T-1 und T-9 |

Nicht geprüft: Verhalten in einem echten Browser, der Browserlauf ist nur gelesen und nicht wiederholt. Screenreader,
Ausführung auf linux/arm64, `make gates` als Gesamtlauf, `make core-check` und der Bau von Full auf einem Rechner ohne
Node. Die Erfüllung der DoD prüft der Verifier.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 1 |
| LOW | 8 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Kommentar beschreibt verworfene Alternative · Prüfumfang kleiner als zugesagt ·
Verhalten ohne Test · Meldung am falschen Ort · Fehlende Frist · Meldung für assistive Technik unsicher ·
Überlappende Anfragen · Umsetzung weicht von Spezifikation ab · Aussage widerspricht Verhalten · Bindung
unvollständig · Fehlerfall ohne Zuordnung · Grenze der Prüfung nicht genannt

„Prüfumfang kleiner als zugesagt“ tritt erneut auf und betrifft `BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** ja, wegen T-1 und T-2.

**Übergabe:** Alle Findings gehen an den Implementer. Nach der Behebung folgt ein zweites Review, dann der Verifier.
Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ist ein Lauf-Beleg und ersetzt keine Verifikation gegen
die DoD.
