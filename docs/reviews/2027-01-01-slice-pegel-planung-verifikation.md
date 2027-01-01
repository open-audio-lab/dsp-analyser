# Verifikation: slice-pegel-planung — 2027-01-01

**Gegenstand:** `slice-pegel-planung`, Commit `c3df765` auf `main`, Diff `0f86255..c3df765`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
[LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
[SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag),
[SPEC-011](../../spec/specification.md#4-fehler-codes-und-logging-felder),
[SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[SPEC-070](../../spec/specification.md#3-defaults-und-konstanten)

**Umgebung:** linux/amd64, Klone außerhalb des Arbeitsbaums mit 1 GB Speichergrenze, alle Läufe über `make`. Der
Review-Report zum selben Stand wurde nicht gelesen. Die Verifikation war unterbrochen. Protokolle von davor zählen nur,
wenn sie vollständig sind, der abgebrochene Lauf wurde wiederholt.

## Ergebnis

Die drei Liefer-Punkte und das Doku-Update sind erfüllt. Die Länge im Hinweis stimmt auf den Frame: Ein ganzer Lauf mit
Pegelmodul und 64-MiB-Ablage passt samt Abschluss hinein, ein Frame mehr nicht. Alle 20 Änderungen an der Zusage
fallen in den Tests auf. Offen bleibt eine Lücke im Vertragstest, die spätere Module betrifft (V-1).

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Port „Auftrag planen“, Bindung, Ablehnung nach SPEC-011 | erfüllt | Der Plan nennt Kennung, Version und wirksame Werte, unabhängig von der Reihenfolge der Auswahl. Unbekannte und doppelte Module, Module mit Abhängigkeiten und ungültige Parameter werden mit Modul und Schlüssel abgelehnt (M-4, M-5, M-10, M-12, M-14) |
| 2: Quellprofil vom Aufrufer | erfüllt | Der Dienst importiert nur Modell und Driving Ports, `make arch-check` ist grün. Sechs eigene Profile mit unzulässiger Rate oder Kanalzahl lehnt er mit dem echten Pegelmodul ab, ebenso eine negative Länge (M-17) |
| 3: Erwartete Messungen und Hinweis | erfüllt | Nachgerechnet und gemessen, siehe unten. Bei unbekannter Länge entsteht kein Hinweis (M-6), die Ablage setzt ihre Grenze selbst durch |
| `make gates` | grün | Der Nachweis im Repo nennt `c3df765`. Im Klon einzeln grün: `build`, `test`, `lint`, `arch-check`, `core-check`, `full-check` |
| Doku-Update | erfüllt | Absatz „Lange Aufnahmen“ in SPEC-067, dazu SPEC-011, SPEC-044, SPEC-052 und die Historie |
| Review, Closure-Notiz, Register, Risiken, Paarungen | offen | Stehen nach Auftrag noch aus, kein Mangel |

Die Entscheidung des Auftraggebers ist in der Planung umgesetzt: Eine zu lange Aufnahme ergibt einen Plan mit Hinweis
und keine Ablehnung. Start, Ende mit Teilstand und Anzeige folgen in `slice-pegel-lauf`, `slice-pegel-abruf` und
`slice-pegel-ansicht`.

## Hinweis nachgerechnet

Eigene Formel: Platz minus 4096 Byte Reserve, geteilt durch 592 Byte je Messung, abgerundet. Geteilt durch die Kanäle,
abgerundet und mal Hop ergibt das die Länge.

| Schritt | Rechnung | Ergebnis |
|---|---|---|
| Messungen | (67 108 864 − 4096) / 592 | 113 352 |
| Fenster in Stereo | 113 352 / 2 | 56 676 |
| Länge bei Hop 1024 | 56 676 · 1024 | 58 036 224 Frames |
| Dauer bei 48 kHz | 58 036 224 / 48 000 | 1209,1 s, das sind 20,15 Minuten |

Die Angabe „gut 20 Minuten“ in SPEC-067 stimmt. Ganze Läufe mit dem Pegelmodul in eine leere Ablage mit 64 MiB, zwei
Kanäle, 48 kHz:

| Fenster, Hop | Länge im Hinweis | Lauf über diese Länge | Ein Frame mehr |
|---|---|---|---|
| 1024, 1024 | 58 036 224 (20,15 min) | 113 352 Messungen und Abschluss bestätigt | Grenzfehler nach 113 352 Messungen |
| 1024, 1000 | 56 676 000 (19,68 min) | 113 352 Messungen und Abschluss bestätigt | Grenzfehler nach 113 352 Messungen |
| 512, 1500 | 85 014 000 (29,52 min) | 113 352 Messungen und Abschluss bestätigt | Grenzfehler nach 113 352 Messungen |

Dazu stimmen 240 Kombinationen aus sechs Kanalzahlen, fünf Hops und acht Größen des Platzes mit der Formel überein.

## Mutationen

Je Änderung ein Klon, danach `make test`.

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-1 | Reserve für den Abschluss nicht gezählt | rot |
| M-2 | `<` statt `<=` an der Grenze | rot |
| M-3 | Hinweis nennt einen Frame zu viel | rot |
| M-4 | Doppelte Module angenommen | rot |
| M-5 | Modul mit Abhängigkeit angenommen | rot |
| M-6 | Unbekannte Länge wie eine bekannte behandelt | rot |
| M-7 | Restfenster nicht gezählt | rot |
| M-8 | Zwei statt drei Werte je Messung | rot |
| M-9 | Immer zwei Kanäle angenommen | rot |
| M-10 | Version fehlt im Plan | rot |
| M-11 | Suche beginnt bei der ganzen Länge, Zähler läuft über | rot |
| M-12 | Module nicht geordnet | rot |
| M-13 | Messwert zählt 111 Byte | rot |
| M-14 | Werte des Auftrags nicht an das Modul gegeben | rot |
| M-15 | `OhneGrenze` nicht beachtet | rot |
| M-16 | Ein Fenster zu viel gezählt | rot |
| M-17 | Negative Länge angenommen | rot |
| M-18 | Quellprofil fehlt im Plan | rot |
| M-19 | Sitzungsgrenze 63 MiB | rot |
| M-20 | Auswahl des Aufrufers umgeordnet | rot |
| M-21 | Umfang des Pegelmoduls wächst ab 2 000 000 Frames nicht mehr | rot nur in `TestLangeAufnahme`, **Vertragstest grün** (V-1) |

## Plan gegen Code

| Zeile aus §3 | Urteil |
|---|---|
| `src/hexagon/model` | umgesetzt. Auftrag, Quellprofil und Plan im Paket `auftrag`, `Umfang` im Modulplan, Prüfung im Vertragstest |
| `src/hexagon/services/analyse/pegel` | umgesetzt. `TestUmfang` verlangt genau die gelieferte Zahl |
| `spec/specification.md` | umgesetzt |
| `src/hexagon/ports/driving` | umgesetzt, Schnittstelle `Auftragsplanung` |
| `src/hexagon/services/planung` | umgesetzt, `Angebot` erfüllt den Port |
| Testdateien | umgesetzt. Grenze auf das Byte genau in `planung_test.go`, mit Modul und Ablage unter `src/bootstrap/full` |

- **Nicht im Plan, begründet:** `GroesseUmfang` im Paket `ergebnis` hält die Zählweise an einer Stelle. Die offenen
  Slices Abruf, Ansicht und Auftrag nennen jetzt den Hinweis und den ersetzten Stand.
- **Ausschlüsse aus §1:** eingehalten. Kein Lauf, kein Öffnen der Quelle, keine Anzeige. Seeds und Ressourcen nennt der
  Paketkommentar als Grenze.
- **SPEC-001:** Module, Eingang und wirksame Werte sind gebunden. Seeds und Budgets sind als Grenze genannt.
- **SPEC-011:** Jede Ablehnung trägt den Code, den Schlüssel und einen Grund. Ein Plan entsteht dabei nicht.
- **SPEC-044:** Die Zeile „Auftrag planen“ entspricht dem Port. Zur Betriebsart siehe V-3.
- **SPEC-067 und SPEC-070:** eingehalten. Der Aufrufer nennt den Platz, ein ersetzter Stand zählt als frei.
- **[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md):** eingehalten, `make arch-check` ohne Befund. Das neue
  Paket trägt den Hinweis zur API.
- **[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md):** eingehalten, `make lint` ohne Befund, Profil
  unverändert.

## Befunde

HIGH: keine. MEDIUM: keine.

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| V-1 | LOW | Der Vertragstest vergleicht den Umfang nur bis zur Probenlänge mit Läufen. Darüber verlangt er nur, dass er nicht kleiner wird. Ein Modul, das für lange Aufnahmen zu wenig angibt, besteht ihn (M-21), und der Hinweis fehlt dann gerade dort, wo er gebraucht wird. Die Grenze im Paketkommentar nennt nur einen zu großen Umfang. Das Pegelmodul ist nicht betroffen | `src/hexagon/model/modul/vertrag/vertrag.go:8` | Die Grenze im Paketkommentar ergänzen und dort verlangen, dass jedes Modul seinen Umfang bei großer Länge selbst prüft |
| V-2 | INFO | `Ergebnisplatz` ist ungeprüft. Werte unter −1 ergeben einen Hinweis mit Länge null statt einer Ablehnung, −1 schaltet die Grenze ab. Nahe 2^63 läuft der Bedarf über, der Hinweis fehlt dann trotz zu großer Länge. Mit der Sitzungsgrenze tritt beides nicht auf | `src/hexagon/services/planung/planung.go:49` | Werte unter −1 ablehnen wie negative Längen oder den zulässigen Bereich am Feld nennen |
| V-3 | INFO | SPEC-044 verlangt, dass der Dienst beim Planen je Eingabespur eine Betriebsart bindet. Der Plan enthält keine, und weder §1 noch der Paketkommentar nennen das. Der Liefer-Punkt steht in `slice-pegel-lesebetrieb` | `src/hexagon/model/auftrag/auftrag.go:4` | In der Grenze am Paket ergänzen |
| V-4 | INFO | Eine Kommentarzeile ist 147 Zeichen lang, die übrigen geänderten Go-Dateien bleiben bei höchstens 120. `make lint` meldet sie nicht | `src/hexagon/model/modul/vertrag/vertrag.go:8` | Zusammen mit V-1 umbrechen |

## Nicht geprüft

- Ausführung auf arm64
- `make gates` als ganzer Lauf, `web-check`, `web-bundle-check` und `browser-check`. Der Slice ändert keine Web-Datei,
  der Nachweis im Repo nennt `c3df765`
- Gleichzeitige Aufrufe. `make test` mit `GOFLAGS=-race` lief zweimal in das Zeitlimit von 170 s, ohne Ergebnis
- Annahme, Lauf und Anzeige einer langen Aufnahme, die Slices dazu stehen noch aus
- Aufnahmen mit Lücken. Die Spezifikation nimmt sie von der erwarteten Zahl aus
- Closure-Punkte

## Vor dem Schließen zu tun

1. V-1 beheben oder mit Grund annehmen, spätestens vor dem nächsten Modul.
2. V-2 bis V-4 beheben oder annehmen.
3. Review-Report auswerten, Ausgänge der zwei Risiken setzen, Register fortschreiben, §7 füllen, DoD abhaken,
   `make gates`.
