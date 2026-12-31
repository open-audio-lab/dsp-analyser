# Welle wave-fundament: Geprüfter Go-Code und geschützter Web-Zugang

**Lifecycle:** Diese Datei entsteht bei der **Eröffnung** der Welle und liegt
flach unter `docs/plan/planning/`; bei Closure wandert sie per `git mv` nach
`done/` (neben ihre `wave-<Kennung>-results.md`). Der Zustand ist die
Verzeichnis-Position — kein Status-Feld. **Geplante Wellen bekommen noch keine
Datei:** Sie stehen in der Roadmap unter *Nächste Wellen* und nirgends sonst —
zwei Positionen, nicht drei.

**Zielmeilenstein:** kein Meilenstein-Bezug.

**Verantwortlich:** Dietmar Burkard. **Datum:** 2026-12-31.

---

## 1. Welle-Ziel

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht.

Die vereinbarten Regeln prüfen echten Go-Code, und die Oberfläche aus
[`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) lässt sich lokal starten
und entsperren. Messwerte zeigt sie noch nicht.

Der erste Go-Produktcode entsteht in `slice-fundament-core`. Die Prüfungen, die die ADRs mit ihm verlangen,
laufen dann schon oder kommen im selben Slice. Vorher entsteht nur Testcode.

## 2. Trigger (Welle startet)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Regeln — ein Trigger ist **beobachtbar** dann, wenn ein *anderer*
Mensch ohne Rückfrage sagen kann, ob er eingetreten ist; ein Datum darf erwähnt
werden, aber nie Trigger sein. Und der **Start**-Trigger ist **kein Ergebnis
dieser Welle**: Steht er in der Slice-Liste unten, ist er falsch platziert.

- [ADR-0001](../adr/0001-schichten-und-go-pakete.md), [ADR-0002](../adr/0002-trennung-von-core-und-full.md),
  [ADR-0004](../adr/0004-pruefung-der-sollwerte.md), [ADR-0005](../adr/0005-solid-nahes-lint-profil.md) und
  [ADR-0006](../adr/0006-technik-der-web-oberflaeche.md) sind `Accepted`.

## 3. Closure-Trigger (Welle schließt)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht — der Trigger muss das *Mehr* gegenüber den
einzelnen Slice-DoDs benennen; kann er das nicht, liegt keine Welle vor.

- Alle Slices aus §4 liegen in `done/`.
- In einem frischen Klon läuft `make gates` grün. Go, Node und pnpm sind in der gepinnten Version installiert,
  die übrigen gepinnten Werkzeuge und die Pakete der Oberfläche sind über ihre Targets geholt.
- In diesem Klon färbt je ein absichtlicher Verstoß gegen Importregel, Lint-Profil, Erlaubnisliste von Core und
  Abgleich des Bündels den Lauf rot. Nach der Rücknahme ist er grün.
- Das in diesem Klon gebaute Programm liefert die Oberfläche ohne externes Netz aus. Über die Netzwerkadresse
  des Rechners ist sie nicht erreichbar.
- Die Closure-Notiz liegt in `wave-fundament-results.md`.

## 4. Slices in dieser Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Lifecycle als State Machine — der Zustand eines Slice ist sein
Lifecycle-Verzeichnis und wird hier **nicht** gespiegelt.

| Slice | Titel | Bezug |
|---|---|---|
| [slice-fundament-geruest](done/slice-fundament-geruest.md) | Go-Gerüst mit gepinntem Go | [`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build), [ADR-0004](../adr/0004-pruefung-der-sollwerte.md) |
| [slice-fundament-importregeln](done/slice-fundament-importregeln.md) | Importregeln als Gate | [`LH-QA-06`](../../../spec/lastenheft.md#lh-qa-06--wartbarkeit), [ADR-0001](../adr/0001-schichten-und-go-pakete.md) |
| [slice-fundament-linter](done/slice-fundament-linter.md) | Lint-Profil als Gate | [`LH-QA-06`](../../../spec/lastenheft.md#lh-qa-06--wartbarkeit), [ADR-0005](../adr/0005-solid-nahes-lint-profil.md) |
| [slice-fundament-core](done/slice-fundament-core.md) | Startprogramm von Core mit geprüftem Umfang | [`LH-RB-04`](../../../spec/lastenheft.md#lh-rb-04--build-varianten), [ADR-0002](../adr/0002-trennung-von-core-und-full.md) |
| [slice-fundament-web-sitzung](done/slice-fundament-web-sitzung.md) | Geschützter lokaler Web-Server | [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), [`LH-QA-13`](../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) |
| [slice-fundament-web-werkzeuge](in-progress/slice-fundament-web-werkzeuge.md) | Svelte-Werkzeuge mit geprüftem Bündel | [`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build), [ADR-0006](../adr/0006-technik-der-web-oberflaeche.md) |
| [slice-fundament-startseite](open/slice-fundament-startseite.md) | Startseite im Browser | [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), [ADR-0006](../adr/0006-technik-der-web-oberflaeche.md) |

## 5. Abhängigkeiten

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

- Blockiert: Welle `wave-pegel-im-browser`, weil sie Prüfungen, Startprogramme und Oberfläche verwendet.
- Wird blockiert von: keiner Welle.

## 6. Out-of-Scope für diese Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Eröffnung Schritt 1 — Out-of-Scope gehört zur
Zielsetzung: Was nicht ausdrücklich ausgeschlossen ist, dehnt die Welle, bis
der Closure-Trigger unerreichbar wird.

- Audioblock, Analyse, Dateieingang und Ergebnisanzeige: Sie bilden die nächste Welle. Die Oberfläche braucht
  sie für Start und Zugang nicht.
- [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) als Ganzes: Die Welle
  liefert Start und Zugang, die übrigen Akzeptanzkriterien bleiben offen.
- Typprüfung zum Rechnen in Float32: Sie braucht Rechencode und kommt mit dem ersten Analysemodul in der
  nächsten Welle.
- Eine CI: Der Nachweis bleibt der lokale Lauf von `make gates`.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-traceability.md`
§Herkunfts-Anker für Steering-Loop-Regeln — dort die **Ruheort-Regel**: Die
beiden Zeiger unten sind so zu schreiben, wie sie vom Ruheort `done/` auflösen,
nicht vom Schreibort.

Wird bei der Closure gefüllt.

- Ergebnis: `wave-fundament-results.md`, Geschwister im Ruheort
- Zähler: Beobachtungs-Register `observations/`, eine Ebene über dem Ruheort
