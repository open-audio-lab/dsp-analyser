# Verifikation: slice-pegel-auftrag — 2027-01-01

**Gegenstand:** `slice-pegel-auftrag`, Commit `022c088` auf `main`, Diff `d2da9b4..022c088`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
[SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums mit 1500 MB Speichergrenze, eigenes Cache-Verzeichnis, Go
nur über `make test`. Die Proben starten das gebaute Full-Programm an einem Pseudoterminal und sprechen HTTP über eigene
Verbindungen. In der Kopie schreibt das Programm zusätzlich ein Protokoll: Öffnen der Quelle, Kernstart, die ersten drei
Datensätze, Abschluss und Laufende. Am Verhalten ändert das nichts. Der Review-Report zum selben Stand wurde nicht
gelesen.

## Ergebnis

Die drei Liefer-Punkte sind bestätigt. Eine Zusage aus SPEC-067 außerhalb des DoD-Wortlauts ist verletzt: Nach Strg+C
kann noch ein Lauf beginnen (V-1).

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: `GET` und `POST /api/jobs`, Referenzauftrag, Startnummer | bestätigt | 24 gleichzeitige Anfragen mit Nummer 1: einmal 202, 23-mal 200, ein Kernstart. Messwerte und Abschluss nach SPEC-050 |
| 2: Ablehnungen ohne Kernstart | bestätigt | 401, 403, 400, 422, 413 und 409 gesehen, je null Kernstarts und keine Datei, auch bei 4 GiB und einem Byte |
| 3: Strg+C und Entfernen der Datei | bestätigt, mit Abweichung V-1 | 18 Abbrüche, immer Exitcode 0 und kein Verzeichnis. Datei nach Erfolg, Grenze und Lesefehler im laufenden Programm entfernt |
| `make gates` | grün nach Nachweis | Der Nachweis nennt `022c088`, sein Inhaltshash ist nachgerechnet und gleich |
| Doku-Update | erfüllt | Lücken in SPEC-067 und SPEC-044 geklärt, README und `harness/README.md` nennen den neuen Stand |
| Review, Closure-Notiz, Register, Risiken, Paarungen | offen | Stehen noch aus, kein Mangel |

## Selbst beobachtet

**Auftrag und Startnummer**

| Probe | Beobachtung |
|---|---|
| `GET` vor dem ersten Start | `reserved_start` und `last_job` JSON-null, `next_start` 1 |
| `referenz.wav` mit den Vorgaben des Moduls | 202 mit `id`, `start` und `status_url`. Danach [0,1024) mit RMS 0,35355339, Peak 0,5 und −9,030899869919436 dBFS, [1024,1025) mit Stille, Abschluss [0,1025) `complete` |
| Nummer 1 nach dem Ende wiederholt | 200 mit demselben Lauf, kein Kernstart |
| Nummer 2, danach wieder Nummer 1 | 202 mit neuer Kennung, der alte Lauf ist ersetzt. Danach 409 |
| Während einer Übertragung: Nummer 1, 2 und 3 | 200 mit `reserved_start` 1, 409 belegt, 409 übersprungen. Der Kern ist noch nicht aufgerufen |
| Während einer Messung von 200 MB: Nummer 1, 2 und 3 | 200, 409 belegt, 409 übersprungen. Es bleibt bei einem Kernstart |
| Drei Aufträge nacheinander, jeder füllt die Ablage | Jeder kommt auf 113 352 Messungen, der alte Stand nimmt dem neuen keinen Platz |

**Ablehnung, je null Kernstarts und keine Datei danach**

| Status | Auslöser |
|---|---|
| 401 | Ohne Token, falsches Token, auch bei `GET`. Antwort ohne ein einziges Byte des Inhalts |
| 403 | Fremder Origin, Origin `null`, ohne Origin, fremder Host. Ebenfalls ohne Inhalt |
| 400 | Startnummer fehlt, doppelt, `0`, `x` oder `1, 1`. Datei fehlt, Profil fehlt, leeres Formular, Datei doppelt, Schlussgrenze fehlt |
| 422 im Profil | Kein JSON, BOM, defektes UTF-8, fehlendes Feld, kein, unbekanntes und doppeltes Modul, Fenster 0 und 1,5, unbekannter Parameter, Ressource genannt oder beigefügt, RAW. Code SPEC-011 mit Teil, Modul und Angabe |
| 422 in der Datei | Leer, kein WAV, abgeschnitten, 0 Kanäle, 1 Hz. Code SPEC-012 mit Teil `file` |
| 413 | Datei mit 4 294 967 297 Bytes nach 15,7 s, der Client hatte weitergesendet und las die Antwort. Formular mit 70 KB Leerraum |
| 409 | Übersprungene, veraltete und belegte Nummer |
| 408 | Stillstand im Kopf eines Formularteils und in der Datei, je nach 30,0 s |

Bei 422 aus Datei oder Planung öffnet der Kern die Datei und plant, ein Lauf entsteht nicht. Abgelehnte Formulare
verbrauchen ihre Nummer, der letzte Stand bleibt. Falsche Startnummern verbrauchen keine.

**Ende und Aufräumen**

| Probe | Beobachtung |
|---|---|
| Achtmal Strg+C während der Messung von 80 MB | Exitcode 0 nach 16 bis 39 ms, Lauf bei Frame 236 544 bis 2 199 552 beendet, Ablage leer |
| Strg+C bei stehender Übertragung | Exitcode 0 nach 2,0 s, kein Kernstart, Ablage leer |
| Achtmal Strg+C bei laufender Übertragung von 80 MB | Exitcode 0 nach 0,15 bis 0,57 s, Ablage leer. Alle acht endeten mit 202 und einem Kernstart (V-1) |
| Strg+C bei halber Datei, Rest erst 0,7 s danach gesendet | Vorher null Kernstarts, danach 202 und ein Kernstart. Der Lauf endet bei Frame 0 mit `cancelled` (V-1) |
| Neue Anfrage auf einer vorher geöffneten Verbindung nach Strg+C | Verbindung ohne Antwort getrennt, kein Kernstart |
| Laufende `complete`, `incomplete` mit voller Ablage, `failed` durch einen nicht endlichen Wert | Datei jeweils im laufenden Programm entfernt, der nächste Auftrag startet |
| Standardausgabe und Terminal am Ende der Proben | Weder Startcode, Token, Dateiname, Ablagepfad noch eine SPEC-Meldung |

Die letzte Zeile gilt für alle Proben außer den beiden mit halber Datei, dort wurden die Ausgaben nicht gelesen.

**Mutationen.** Je eine Änderung in der Kopie, danach `make test` ohne die eigenen Proben und ohne Tests zu Core und
Absturz. Ohne Änderung ist der Lauf grün.

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-1 | Datei bleibt nach dem Lauf | rot |
| M-2 | Kein Abbruch, wenn das Ende vor der Annahme begann | rot |
| M-3 | Alter Stand wird nicht ersetzt | rot |
| M-4 | Platz während der Messung frei | rot |
| M-5 | Platz während der Übertragung frei | rot |
| M-6 | Reservierte Nummer gilt nicht als Wiederholung | rot |
| M-7 | Ende bricht die Messung nicht ab | rot |
| M-8 | Ende wartet nicht auf die Messung | rot |
| M-9 | Ende sperrt neue Starts nicht | rot |
| M-10 | Route ohne Prüfung der Sitzung | rot |
| M-11 | Datei bleibt nach Ablehnung durch den Kern | rot |
| M-12 | Formulargrenze ein Byte größer | rot |
| M-13 | Rest der Übertragung nicht gelesen | rot |

## Nur gelesen: Plan gegen Code

| Zeile aus §3 | Urteil |
|---|---|
| `src/adapters/driving/web` | umgesetzt in `auftraege.go`, `formular.go`, `profil.go` und `ablehnung.go` |
| `src/hexagon` | umgesetzt. `Ersetzt` im Auftrag, `Eroeffne` ersetzt den Stand im selben Schritt, der Vertragstest hält beides |
| `src/bootstrap/full` | umgesetzt. Full verbindet Lesebetrieb, WAV-Leser und Ergebnisablage |
| `src/adapters/driving/web/ui` | umgesetzt. Form von `last_job` geprüft, Browserfall für eine Ablehnung während 64 MB Übertragung |
| Testdateien | umgesetzt. Einschränkung in V-2 |

- **Nicht in §3:** `src/adapters/driven/speicher` ist geändert, weil die Ablage den Port für das Ersetzen erfüllt. Dazu
  README, `harness/README.md` und die Spezifikation.
- **Abgrenzung aus §1:** eingehalten. Es gibt keine Route unter `/api/jobs/{id}`, RAW und Ressourcen ergeben 422 (selbst
  beobachtet). Diese Ablehnung kommt schon aus dem Webzugang, §1 nennt die Planung. Status und Diagnose stimmen.
- **[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md):** eingehalten. Der Webadapter importiert nur Modell und
  Driving Ports.
- **[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md):** eingehalten. Nur `src/bootstrap/full` bindet
  Webzugang, WAV-Leser und Ablage zusammen, die Verdrahtung von Core ist unverändert.

## Befunde

HIGH: keine. MEDIUM: 1. LOW: keine. INFO: 2.

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| V-1 | MEDIUM | Trifft Strg+C eine laufende Übertragung, nimmt der Server sie bis zu 2 s weiter an. Kommt sie in dieser Zeit an, antwortet er mit 202 und beginnt einen Lauf, den er sofort abbricht. SPEC-067 verlangt ab Beginn des Serverendes 503 und keinen Start. Gesehen in neun von neun Proben mit fortgesetzter Übertragung. Dateien und Exitcode sind richtig, falsch ist die Zusage an den Browser. Der vorhandene Test prüft nur eine stehende Übertragung | `src/adapters/driving/web/auftraege.go:212`, Annahme in `starte` | Vor dem Aufruf des Kerns `endet` prüfen und mit 503 ablehnen, dazu ein Test mit spät gesendetem Rest. Soll das Verhalten bleiben, SPEC-067 anpassen |
| V-2 | INFO | `TestFullAuftrag` prüft Status, Kennung und Dateien, nicht das Ergebnis der Messung. Die Sollpegel prüfen nur die Tests in `src/bootstrap/full` ohne Webzugang. Die eigene Probe zeigt richtige Werte über den ganzen Weg | `src/bootstrap/fullauftrag_test.go` | In `slice-pegel-abruf` über die Ergebnisroute prüfen |
| V-3 | INFO | Eine Startnummer mit Pluszeichen, etwa `+26`, gilt als 26. Die Spezifikation verlangt nur eine ganze Zahl ab eins | `src/adapters/driving/web/auftraege.go`, `startnummer` | Annehmen |

## Zu den Risiken aus §6

- **Zwei gleichzeitige Starts:** nicht eingetreten, 24 gleichzeitige Anfragen ergaben einen Kernstart.
- **Messung vor vollständiger Datei:** nicht eingetreten. Der Kern wird erst nach dem Formularende aufgerufen.
- **Formular ohne Grenze, Stillstand im Kopf:** behoben, 413 bei 70 KB und 408 statt 400. Ein Formular, das innerhalb
  seiner 64 KiB je ein Byte vor Ablauf der Frist sendet, hält den Platz weiter lange. Eine Gesamtdauer begrenzt die
  Spezifikation ausdrücklich nicht.
- **Antwort bei großer Datei:** Ein Client, der 4 GiB ohne Pause sendet, las 413. Mit einem Browser wurde das hier nicht
  geprüft.
- **Alter Stand belegt Platz:** nicht eingetreten, drei volle Läufe nacheinander erreichen dieselbe Länge.

## Nicht geprüft

- `make gates` als eigener Lauf, darunter Lint, Importregeln, Datenrennen und Browsertest. Gestützt auf den Nachweis
- 507, 500 und 503 am gebauten Programm, sie gehören nicht zur DoD. Tests dazu sind vorhanden
- SIGTERM und geschlossenes Terminal bei laufender Übertragung oder Messung
- Ausführung auf arm64, Verhalten in einem Browser
- Closure-Punkte

## Vor dem Schließen zu tun

1. V-1 beheben oder die Spezifikation anpassen.
2. Review-Report auswerten, Ausgang der Risiken setzen, Register fortschreiben, §7 füllen, DoD abhaken, `make gates`.
