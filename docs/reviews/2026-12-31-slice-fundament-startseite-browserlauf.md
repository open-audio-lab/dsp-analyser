# Browserlauf: Sitzung öffnen in Chromium und Firefox

**Gegenstand:** `slice-fundament-startseite`, Liefer-Punkt 3, Stand `229f19c`.
**Datum:** 2026-12-31. **Durchgeführt von:** Implementer (Claude), mit einem Skript außerhalb des Repos.
**Bezug:** [`LH-FA-156`](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[`LH-RB-03`](../../spec/lastenheft.md#lh-rb-03--lokale-verarbeitung),
[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md)

## Umgebung

| Angabe | Wert |
|---|---|
| Programm | `bin/full/linux-amd64/dsp-analyser`, gebaut mit `make full-check` |
| Browser | Chromium 159.0.8154.107 und Firefox 162.0.1, beide aus den installierten Snaps, ohne sichtbares Fenster |
| Steuerung | chromedriver und geckodriver aus denselben Snaps, Eingaben in die Seite nur als Tastenereignisse |
| Netz | eigener Netzraum nur mit Loopback, ein Verbindungsversuch nach außen endet mit „Network is unreachable“ |
| Breiten | 1280 und 360 CSS-Pixel, gemessen als `innerWidth` |

Die Browser liefen mit den Dateien ihrer Snaps, aber nicht über deren Startprogramm, weil Snap sie sonst außerhalb des
Netzraums startet. Chromium lief ohne eigene Prozess-Sandbox. Firefox lässt kein Fenster unter 500 Pixeln zu, dort war
die Seitenfläche im Fenster auf 360 Pixel begrenzt.

## Schritte und Ergebnis

Jeder Schritt lief in beiden Browsern und beiden Breiten. Alle vier Durchgänge bestanden alle Schritte.

| Nr. | Schritt | Beobachtetes Ergebnis |
|---|---|---|
| 1 | `dsp-analyser web` am Terminal starten, Adresse öffnen | Ansicht „Sitzung öffnen“, Feld „Startcode“ beschriftet und fokussiert, Stile geladen, kein waagerechter Überlauf |
| 2 | Tab | Fokus auf „Sitzung öffnen“, Umrandung sichtbar |
| 3 | Umschalt+Tab, falschen Code tippen, Enter | Meldung „Startcode ungültig oder verbraucht“, Fokus im Feld |
| 4 | Startcode mit Strg+V einfügen, Enter | „Sitzung geöffnet“, Kopfzeile „Sitzung aktiv“, sichtbarer Fokus auf der Überschrift |
| 5 | Adresse und Seiteninhalt lesen | Startcode in keinem von beiden enthalten |
| 6 | Neu laden | Sitzung bleibt aktiv, kein Codefeld |
| 7 | Neuer Tab, denselben Code senden | abgelehnt, der erste Tab bleibt nach Neuladen entsperrt |
| 8 | Token im Tabspeicher durch ein ungültiges ersetzen, neu laden | Hinweis auf Neustart und neue Adresse, Codefeld erscheint |
| 9 | Programm mit Strg+C beenden, Code senden | Exitcode 0, Meldung „Keine Antwort vom Programm“ |

## Konsole

- Beim Laden, Öffnen und Neuladen steht in keinem der vier Durchgänge eine Meldung zur Seite in der Konsole.
- Einen abgelehnten Code vermerkt Chromium dort als Antwort mit Status 401. Nach dem
  Programmende steht dort auch die abgelehnte Verbindung. Beides ist erwartet.
- Gegenprobe: Ein eingefügtes Skript im Seitentext und ein Abruf von `https://example.org/` werden in beiden Browsern
  von der Content Security Policy gesperrt und erscheinen in der Konsole. Die Auswertung erkennt solche Meldungen also.

## Nicht geprüft

- Bedienung mit sichtbarem Fenster und mit Screenreader
- „Erneut verbinden“, gesperrter Tabspeicher und ausbleibende Antwort, dafür bestehen nur Komponententests
- Breiten unter 360 Pixeln und Vergrößerung
- linux/arm64
- Token nach einem Neustart des Programms auf demselben Port, Schritt 8 stellt den Fall über den Tabspeicher nach

Die Ansichten „Einrichten“, „Analyse“ und „Ergebnisse“ bestehen nicht. Der Lauf ist kein vollständiger Nachweis nach
[`LH-QA-75`](../../spec/lastenheft.md#lh-qa-75--gleichwertigkeit-und-isolation-der-lokalen-web-gui).
