# Review-Report: slice-pegel-modulauswahl, Nachprüfung — 2026-12-31

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-modulauswahl`, Commit `d528e5f` (Diff `cc37af6..d528e5f`), der F-1 bis F-8 aus
`2026-12-31-slice-pegel-modulauswahl.md` und V-1 bis V-7 aus `2026-12-31-slice-pegel-modulauswahl-verifikation.md`
beheben soll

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

- Slice-Plan `slice-pegel-modulauswahl` und die beiden oben genannten Reports
- [ADR-0009](../plan/adr/0009-automatischer-browsertest.md),
  [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag),
  [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui),
  [SPEC-121](../../spec/specification.md#3-defaults-und-konstanten)
- `AGENTS.md` §3.7 und §3.8

---

## Stand der früheren Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1, V-3 | behoben | Bei 360 Pixeln passt die Tabelle ohne zerteilte Wörter und ohne Rollen. Mit der alten CSS-Regel ist der Browsertest bei 360 Pixeln in beiden Browsern rot, „zerteilte Wörter“ |
| F-2, V-1 | behoben | Knopf ohne Wirkung: Fall in allen vier Kombinationen rot, „waiting for event requestfailed“ |
| F-3, V-6 | behoben | Bedingungen und Abhängigkeiten ohne Trennzeichen: Komponententest rot. Fehlendes Feld `dependencies` hat einen eigenen Fall |
| F-4 | behoben für doppelte Namen und Schlüssel im Text | Gegenproben im Vertragstest vorhanden. Rest siehe N-1 |
| V-4 | behoben | Anzeigenamen vertauscht und Ganzzahligkeit entfernt: `TestAnzeige` rot |
| F-5 | behoben | Der Kommentar nennt Vorrang und Reihenfolge der Antworten |
| F-6, V-5 | behoben | Leerzeichen ergänzt. Ein Gate für die Form besteht weiterhin nicht |
| F-7, V-7 | behoben | Die Spezifikation nennt die Angaben, die nicht zur Antwort gehören |
| F-8 | übertragen | Die Pläne `slice-pegel-upload` und `slice-pegel-ergebnisziel` nennen das Feld und die Tabelle |
| V-2 | behoben | Die Sensor-Seite nennt `page.route` und `beende`. Ein neuer Satz dort siehe N-3 |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | LOW | `anzeige` vergleicht Namen als Teiltext mit Groß- und Kleinschreibung. Abgewiesen wird dadurch ein Modul mit „Untere Grenze“ und „Obere Grenze“ und dem Text „Die untere Grenze liegt unter der oberen Grenze“, ebenso eine Mehrzahl wie „Abstände“. Durchgelassen wird „Fensterlänge höchstens hop_frames“, wenn die Parameter „Fenster“ und „Fensterlänge“ heißen. Der Paketkommentar unter „GRENZE“ nennt beides nicht. | [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag), `AGENTS.md` §3.8 | `src/hexagon/model/modul/vertrag/operationen.go` · „strings.Contains(bedingung, name)“ (Zeile 124) | ja — Probe P-2, `make test` | Textvergleich mit Fehlalarm und Lücke |
| N-2 | LOW | `erwartePassendeBreite` trennt Wörter nur an Leerraum und Bindestrich. Bricht eine Zeile am Gedankenstrich, am weichen Trennzeichen oder in Firefox am Schrägstrich um, meldet sie ein zerteiltes Wort, obwohl der Umbruch dort zulässig ist. Der Kommentar nennt nur den Bindestrich. Heute enthält die Seite keinen solchen Umbruch. | `AGENTS.md` §3.8 | `src/adapters/driving/web/ui/browsertest/umgebung.ts` · „matchAll(/[^\s-]+/g)“ (Zeile 132) | ja — Probe P-3, `make browser-check` | Prüfung sperrt zulässige Darstellung |
| N-3 | LOW | Die Sensor-Seite sagt, jeder Fall rufe `erwartePassendeBreite` selbst auf. Drei der acht Fälle in `start.pw.ts` und `einrichten.pw.ts` tun es nicht: verbrauchter Code, beendetes Programm auf der Startseite und fremdes Skript. Ein fehlender Aufruf fällt keiner Prüfung auf, unter „Grenze“ steht das nicht. | `AGENTS.md` §3.8 | `harness/sensors/browser-check.md` · „Jeder Fall ruft es selbst auf.“ (Zeile 60) | nein — gelesen | Doku sagt mehr zu als der Code |
| N-4 | INFO | Eine Bedingung wie „Grenzfrequenz höchstens die halbe Abtastrate“ weist der Vertragstest ab, weil sie nur einen Parameter nennt. Das folgt dem Wortlaut „Regeln zwischen mehreren Parametern“. Für Grenzen, die von der Abtastrate abhängen, führt das Profil damit kein Feld. Das berührt das Risiko aus Plan §6 zum nächsten Modul. | [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag) | `src/hexagon/model/modul/vertrag/operationen.go` · „if genannt < 2 {“ | ja — Probe P-2 | Profil ohne Feld für ratenabhängige Grenzen |
| N-5 | INFO | Ist die Tabelle breiter als ihr Bereich, erreicht die Tabulatortaste den Rollbereich in beiden Browsern. Er trägt keine Rolle und keinen Namen, ein Screenreader kann ihn daher nicht benennen. Mit dem Pegelmodul tritt das bei 360 Pixeln nicht auf. | [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) | `src/adapters/driving/web/ui/src/Einrichten.svelte` · „div class="tabelle"“ (Zeile 21) | nein — Probe P-3 | Rollbereich ohne Namen |

## Belege

Alle Proben liefen über `make` in einer Kopie von `d528e5f`, die danach gelöscht wurde. Ohne Änderung waren dort grün:
`make test`, `make lint`, `make arch-check`, `make docs-check-host`, `make web-check`, `make web-bundle-check` und
`make browser-check` mit 32 Läufen.

- **P-1, alte Verstöße.** Knopf ohne Wirkung und `overflow-wrap: anywhere` in einem Lauf: 8 von 32 Läufen rot, je mit
  der erwarteten Meldung. Trennzeichen entfernt in `make web-check` und vertauschte Namen in `make test`, beide rot.
- **P-2, Vertragstest.** Fünf Profile mit je zwei Parametern und einer Bedingung. Ohne Befund: „Die Schrittweite
  unterschreitet die Fensterlänge“ und der Text mit `hop_frames` aus N-1. Abgewiesen: die beiden Texte mit abweichender
  Form aus N-1 und der Text aus N-4.
- **P-3, Breite.** Zusätzlicher Browserfall mit eingesetzten Texten in allen vier Kombinationen. Gedankenstrich und
  weiches Trennzeichen: überall rot mit „zerteilte Wörter“. Schrägstrich: in Firefox ebenso, Chromium bricht dort nicht
  um und meldet zu breiten Inhalt. Langer Parametername: Tabelle 475 statt 294 Pixel breit, Prüfung grün, wie es
  [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) mit dem eigenen
  Scrollbereich vorsieht.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/modul/vertrag` | geprüft, ohne weiteren Befund als N-1 und N-4: leere und doppelte Namen werden gemeldet |
| `src/hexagon/services/analyse/pegel` | nur Testdatei geändert, geprüft, ohne Befund: Werte entsprechen [SPEC-121](../../spec/specification.md#3-defaults-und-konstanten) |
| `src/adapters/driving/web`, Go | geprüft, ohne Befund |
| `src/adapters/driving/web/ui` | geprüft, ohne weiteren Befund als N-2 und N-5 |
| `src/adapters/driving/web/dist` | geprüft, ohne Befund: ein neuer Bau ergibt dasselbe Bündel |
| `spec/specification.md`, `docs/plan/planning`, `harness/sensors` | geprüft, ohne weiteren Befund als N-3 |

**Nicht geprüft:** `make gates` als Ganzes, `make core-check`, Screenreader, arm64, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 3 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Textvergleich mit Fehlalarm und Lücke · Prüfung sperrt zulässige Darstellung · Doku
sagt mehr zu als der Code · Profil ohne Feld für ratenabhängige Grenzen · Rollbereich ohne Namen

## Verdikt

**Merge-blockierend:** nein. F-1 bis F-7 sind behoben, F-8 ist auf die beiden Folge-Slices übertragen.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
