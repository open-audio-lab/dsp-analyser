# `make browser-check` — hält die Web-Oberfläche im echten Browser

## Vertrag

Rot heißt: Ein Fall der Fallliste ist in Chromium oder Firefox gescheitert oder nicht gelaufen,
oder die Umgebung des Laufs entspricht nicht den Pins.

Festlegung: `SPEC-120` in [`spec/specification.md`](../../spec/specification.md) §7.
Gebundene Anforderung: `LH-FA-156` · `seit slice-pegel-browsertest`.

Vorher laufen [`make environment-check`](environment-check.md), [`make pin-check`](pin-check.md) und
`make full-check`. Der letzte baut das Programm, das der Test startet.

## Voraussetzung und Ablauf

| Schritt | Aufruf | Netz |
|---|---|---|
| Pakete und Browser nach einem Klon holen | `make web-install browser-fetch` | ja |
| Test ausführen | `make browser-check` | nein |
| Playwright anheben | `package.json` und die Browser-Pins in `web.mk` ändern, dann `make web-lock web-install browser-fetch` | ja |

- Der Host braucht Linux amd64, `script` und `unshare` aus util-linux, `ip` aus iproute2 und die
  Systembibliotheken der Browser. Er muss Netz- und Benutzerräume ohne Administratorrechte zulassen.
- Die Browser liegen unter `.harness/state/browser`, das Verzeichnis trägt die Prüfsumme im Namen.
  Nach einem Wechsel der Pins bleibt der alte Browser liegen und kann gelöscht werden.
- Die Prüfsummen hat das Repo beim Festlegen selbst gebildet. Sie belegen gleiche Archive in jedem
  Klon, nicht die Herkunft des ersten.
- Der Lauf dauert rund eine Minute und braucht bis zu 2 GB Arbeitsspeicher, drei Browser laufen zugleich. Playwright
  bricht nach 90 Sekunden ab, das Skript nach 120. Mit dem Lauf enden Programm und Browser, auch
  nach Strg+C.
- Bilder gescheiterter Fälle liegen unter `.harness/state/browser/ergebnis`.

## Was der Lauf prüft

Die Fälle stehen in `src/adapters/driving/web/ui/browsertest/*.pw.ts`. Jeder läuft in vier
Kombinationen: Chromium und Firefox, 1280 und 360 CSS-Pixel breit. `umgebung.ts` prüft um jeden Fall
herum:

- Die Seite hat die Breite, die der Name der Kombination nennt.
- Der gestartete Browser meldet die gepinnte Version, und eine Adresse außerhalb ist nicht
  erreichbar.
- Die Seite gibt keine Meldung in der Konsole aus und wirft keine Ausnahme. Auch ein Verstoß gegen
  die Content Security Policy erscheint dort. Erwartete Meldungen nennt der einzelne Fall.
- Das Programm endet nach Strg+C mit Exitcode 0.

Danach hält `tools/harness/browser-ergebnis.mjs` den Bericht gegen das Soll: Jede Testdatei hat
Fälle, und jeder Fall lief in allen vier Kombinationen genau einmal und bestand. Dasselbe Skript hält
Versionen und Adressen in `web.mk` gegen die Angaben der installierten Playwright-Fassung. Seine
Gegenproben laufen mit.

## Einen Fall ergänzen

- `test` und `expect` kommen aus `umgebung.ts` daneben. Die Einbindung von `@playwright/test` in einer
  Falldatei meldet `make web-check`, ebenso `skip`, `fixme`, `fail`, `only`, `test.use`,
  `test.extend` und einen selbst gestarteten Browser.
- Gewartet wird auf einen Zustand der Seite, nicht auf eine Zeit. Wiederholungen sind abgeschaltet.
- Steht der erwartete Text schon vor der Eingabe auf der Seite, belegt er ihre Wirkung nicht. Der Fall
  wartet dann auf etwas, das erst durch sie entsteht, etwa die Anfrage.
- `erwartePassendeBreite` meldet Inhalt über dem rechten Rand der Seite und Wörter, die mitten im Wort
  umbrechen. Es läuft nur, wo ein Fall es aufruft. Einen fehlenden Aufruf zeigt nur das Review.
- `messe` wählt eine Datei über den Dateidialog und startet die Messung. Der Fall prüft danach selbst, welche
  Ansicht erscheint. Die Dateien liegen in `src/bootstrap/full/testdata/`, die `README.md` dort nennt Inhalt, Ergebnis
  und Herstellung. Eine neue Datei kommt in diese Beschreibung, in `TestBestandDerTestdateien` und in den Typ
  `Testdatei`.
- Trägt ein Fall das Kennzeichen `@ohne-startcode`, startet `umgebung.ts` das Programm mit `--ohne-startcode`. Es
  prüft in jedem Fall, ob am Terminal der Startcode oder der Hinweis steht.
- Einen Ausfall der API stellt `page.route` nach. Das Ende des Programms prüft ein Fall mit `beende`.
- Eine erwartete Meldung trägt der Fall mit `meldungen.erwarte` ein, mit einem Ausdruck, der nur sie
  trifft.

## Grenze — was das Grün nicht abdeckt

1. **Unverändertes Firefox.** Playwright verwendet einen angepassten Bau. Den Lauf mit dem Firefox
   von Mozilla enthält erst die Abnahme nach `LH-QA-75`.
2. **Screenreader und sichtbares Fenster.** Geprüft werden Rollen, Beschriftungen und Fokus in
   Browsern ohne Fenster.
3. **arm64.** Dort endet der Aufruf mit einem Fehler.
4. **Entfernte und leere Fälle.** Eine Sollliste der Fälle gibt es nicht. Dass einer fehlt oder
   vorzeitig endet, zeigt nur das Review. Eine Meldung, die erst nach dem Ende des Falls entsteht,
   geht verloren. Öffnet ein Fall ein eigenes Browserprofil, prüft niemand dessen Breite.
5. **Gelockerte Einstellungen.** Ein Filter wie `grep` in `playwright.config.ts`, eine abgeschaltete
   Sandbox von Chromium und ein zu weiter Ausdruck in `meldungen.erwarte` fallen nur im Review auf.
6. **Geänderte Dateien eines Browsers.** Die Prüfsumme gilt dem Archiv beim Holen, danach vergleicht
   der Lauf nur die Version.
7. **Verbindungsversuche nach außen.** Der Netzraum verhindert sie. Gemeldet wird ein Versuch nur,
   wenn die Seite ihn in der Konsole zeigt.
8. **Verlauf einer langen Messung.** Die Testdateien sind in Millisekunden gemessen. Fortschritt, Hinweis bei
   langen Aufnahmen und Neuladen im Lauf prüft der Fall mit einem zurückversetzten Status. Eine Übertragung, die
   der Nutzer durch Neuladen abbricht, prüfen nur die Komponententests.

## Ausgänge

| Exit | Bedeutung |
|---|---|
| 0 | Kein Befund |
| ungleich 0 | Befund, fehlender Browser oder ungeeigneter Host, die Meldung nennt die Ursache |

## Bindung

[ADR-0009](../../docs/plan/adr/0009-automatischer-browsertest.md) · `SPEC-120` · `LH-FA-156`
