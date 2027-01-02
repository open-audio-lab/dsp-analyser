# Review-Report: slice-pegel-start-ohne-code — 2027-01-02

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** Commits `027c5da` und `1abd3df` (Diff `70ad51b..1abd3df`), `dist/` nur als erzeugtes Bündel

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-02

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

- Slice-Plan `slice-pegel-start-ohne-code`, Freigabe des Auftraggebers vom 2027-01-02
- [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md),
  [ADR-0009](../plan/adr/0009-automatischer-browsertest.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)
- [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui)
- Architektur, Ablauf der lokalen Browseranalyse und Vertrauensgrenze der lokalen Web-GUI
- `AGENTS.md` §3
- Report zu `slice-pegel-ansicht` vom 2027-01-02

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Vier Zusagen hält kein Test, die Verstöße blieben grün (P-3). (a) Die Seite merkt sich das Token nach dem Austausch nicht mehr für „Erneut verbinden“. Fällt danach die Verbindung kurz aus, fragt sie nach dem schon verbrauchten Startcode, der Nutzer ist ausgesperrt. Das betrifft den Normalbetrieb. (b) Ohne Startcode nimmt die API jedes nicht leere Token an. (c) Ohne Startcode ist das Token fest statt zufällig. (d) Lehnt das Programm das Öffnen ohne Code mit 401 ab, fehlt der Hinweis auf den Neustart. Der Code selbst ist an diesen Stellen richtig. | `AGENTS.md` §3.8, [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) („Die Prüfung von Host, Origin und Token bleibt unverändert“) | `src/adapters/driving/web/ui/src/App.svelte` · „token = neu;“ (Z. 72) und „else if (antwort.art === 'verweigert') sperre();“ (Z. 61), `src/adapters/driving/web/web_test.go` · „func TestOhneStartcode(t *testing.T) {“ (Z. 831) | ja, durch Gegenprobe in `make web-check` und `make test` | Test hält neue Zusage nur zum Teil |
| F-2 | LOW | Der Kopf des Lastenhefts nennt weiter Version 0.6.0 vom 2026-12-31, die Historie führt 0.7.0 vom 2027-01-02. Jede frühere Version hat beide Stellen geändert. | Maintainability, Historie in `spec/lastenheft.md` §7 | `spec/lastenheft.md` · „**Version:** 0.6.0“ (Z. 3) und „0.7.0“ (Z. 4574) | nein — kein Gate vergleicht beide Stellen | Zwei Angaben desselben Stands weichen ab |
| F-3 | LOW | Liegt im Tab ein ungültiges Token, zeigt die Seite auch ohne verlangten Startcode das Codeformular. Sie verweist auf einen Code im Terminal, den es nicht gibt, und rät zum Neustart. Auslöser: Ein Tab eines früheren Programmlaufs lädt neu, und der neue Lauf hat zufällig denselben Port. Erneutes Laden oder ein beliebiger Text im Feld öffnet die Sitzung (P-2). | [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) („Verlangt die Sitzung keinen Startcode, öffnet die Seite sie ohne dieses Formular“) | `src/adapters/driving/web/ui/src/App.svelte` · „if (stand.art === 'verweigert' \|\| angebot.art === 'verweigert') {“ (Z. 89) | ja, in `make web-check` | Meldung passt nicht zur Betriebsart |
| F-4 | INFO | Zwei Sätze der Spezifikation treffen ohne Startcode nicht zu. „Bei verlorenem Token startet der Nutzer den Server neu“ gilt dort nicht, Neuladen genügt. „Erzeugt der Server keinen Startcode“ weicht vom Code ab, er erzeugt einen und verwirft ihn ungenutzt. Nach außen ist das nicht sichtbar. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) | `src/adapters/driving/web/web.go` · „zugang, startcode := neueSitzung()“ (Z. 91) | nein | Spezifikation und Code weichen ohne Wirkung ab |
| F-5 | INFO | Der Start ohne Terminal ist neu möglich. Ein mit `nohup` gestartetes Programm endet trotzdem beim Schließen des Terminals, weil es SIGHUP selbst behandelt. Der Hinweis „Beenden mit Strg+C“ erscheint auch ohne Terminal. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) („Ein Terminal an stderr ist dann nicht nötig“) | `src/bootstrap/full/full.go` · „syscall.SIGHUP“ | ja, in `make test` | Neue Betriebsart trifft vorhandenes Verhalten |

## Geprüfte Abläufe ohne Befund

- **Fremde Webseite und andere Ports auf 127.0.0.1:** Jede Anfrage mit fremdem, leerem, doppeltem oder auf `null`
  gesetztem Origin erhält 403, schreibende Anfragen ohne Origin ebenso. Eine fremde Seite liest in beiden Browsern
  weder Auskunft noch Token (P-1).
- **DNS-Rebinding:** Nur der Host `127.0.0.1` mit gebundenem Port gilt. `localhost`, andere Schreibweisen der Adresse
  und fremde Namen erhalten 403.
- **Einbettung:** Die Content Security Policy sperrt den Rahmen. Öffnet eine fremde Seite die Adresse in einem neuen
  Fenster, entsteht dort eine Sitzung, der Zugriff darauf bleibt gesperrt.
- **Auskunft:** `GET /session` nennt nur, ob ein Startcode verlangt wird, nicht, ob er verbraucht ist.
- **Normalbetrieb:** Austausch, Verbrauch des Codes und Ablehnung sind unverändert. Die Option erreicht den Server nur
  über die Kommandozeile, eine falsche Verdrahtung meldet `make test`.
- **Argumente:** Doppelte Option, Option mit Wert, andere Schreibweise, leeres und weiteres Argument enden vor dem
  Binden mit Exitcode 2.
- **Mehrere Tabs:** Kein Tab sperrt den anderen aus. Startet ein Tab mit veralteter Nummer, nennt er die Messung des
  anderen Tabs und behält die eigene Datei.
- **Störung und Ende:** „Erneut verbinden“ setzt an der gescheiterten Stelle an. Nach dem Ende des Programms nennt die
  Seite die fehlende Antwort.
- **Hard Rules:** Keine Unterdrückung von Befunden, keine Chronik in Kommentaren, keine ADR-Bezüge in der Architektur.

## Belege

Die Proben liefen in einer Kopie von `1abd3df` über `make` mit eigenem Cache-Verzeichnis. Die Kopie ist gelöscht.

- **P-1, fremde Herkunft.** Gegen den Server 8 Formen des Origin mit je 5 Methoden und 6 fremde Hosts mit je 2
  Methoden: Nur GET und HEAD ohne Origin ergaben 200. Im Browser lag eine fremde Seite auf einem anderen Port von
  127.0.0.1. `fetch` mit und ohne CORS, Skript, Rahmen, Fenster und Formular lieferten ihr nichts, in Chromium und
  Firefox mit 1280 und 360 CSS-Pixeln.
- **P-2, ungültiges Token.** Das Token im Speicher des Tabs wurde von Hand ersetzt und die Seite neu geladen. Alle vier
  Kombinationen zeigten „Der bisherige Zugang gilt nicht mehr …“ und das Codeformular. Das nächste Neuladen öffnete die
  Sitzung. Denselben Port nach einem echten Neustart stellt die Probe nicht her.
- **P-3, Verstöße im Code.** Geprüft mit allen Fällen aus `App.test.ts` oder mit allen Go-Tests.

  | Ergebnis | Änderung |
  |---|---|
  | rot | Sperre gegen doppeltes Verbinden fehlt oder bleibt gesetzt, Token nicht im Tabspeicher, „Erneut verbinden“ beginnt trotz Token von vorn, Option immer an |
  | grün (F-1) | `token = neu;` entfernt · jedes nicht leere Token gilt ohne Startcode, zusammen mit festem Token · 401 beim Öffnen ohne Code ohne Hinweis |
  | grün, ohne Gewicht | `token = null` beim Sperren, Anzeige „Sitzung wird geprüft“ während der Auskunft, Löschen alter Startnummern vor dem Öffnen |

- **P-4, Sensoren in der Kopie.** `make web-check` mit 95 Komponententests, `make lint` und `make browser-check` mit 60
  Läufen in 46 s bestanden. In `make test` scheiterte nur die eigene Probe. `make web-bundle` ergibt genau das
  eingecheckte Bündel.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/cli`, `src/bootstrap` | geprüft, ohne weiteren Befund als F-5 |
| `src/adapters/driving/web` | geprüft, ohne weiteren Befund als F-1 und F-4 |
| `src/adapters/driving/web/ui/src` | geprüft, ohne weiteren Befund als F-1 und F-3 |
| `src/adapters/driving/web/ui/browsertest` | geprüft, ohne Befund |
| `src/adapters/driving/web/dist` | geprüft, ohne Befund: gleich einem neuen Bau |
| `spec` | geänderte Stellen geprüft, ohne weiteren Befund als F-2 und F-4 |
| `README.md`, `README.de.md`, `harness/sensors/browser-check.md` | geprüft, ohne Befund |

**Nicht geprüft:** `make gates` als Ganzes, arm64, unverändertes Firefox, ein echter Neustart auf demselben Port, ein
zweiter Nutzer am selben Rechner, Browsererweiterungen und die Erfüllung der DoD. Dass andere Nutzer und Programme des
Rechners ohne Code Zugriff haben, ist vom Auftraggeber freigegeben und kein Befund.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 2 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Test hält neue Zusage nur zum Teil · Zwei Angaben desselben Stands weichen ab ·
Meldung passt nicht zur Betriebsart · Spezifikation und Code weichen ohne Wirkung ab · Neue Betriebsart trifft
vorhandenes Verhalten

„Test hält neue Zusage nur zum Teil“ gehört zu `BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** ja, wegen F-1. Eine Sicherheitslücke fand sich in keiner Probe.

**Übergabe:** F-1 bis F-3 gehen an den Implementer, F-4 und F-5 zur Kenntnis ebenso. Die Finding-Klassen gehen in die
Slice-Closure §7. Der Report ersetzt keine Verifikation gegen die DoD.
