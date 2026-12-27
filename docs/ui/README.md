# Lokale Web-GUI für die Dateianalyse

Drei statische Wireframes zeigen denselben Auftrag mit Beispieldaten.

- [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui)
  legt die Bedienregeln und Zustandswechsel fest.
- Der [Auftragsablauf](../../spec/architecture.md#lh-fa-156--lokale-dateianalyse-aus-dem-browser)
  zeigt die Kommunikation zwischen Browser, HTTP-Adapter und Analysekern.
- [LH-QA-75](../../spec/lastenheft.md#lh-qa-75--gleichwertigkeit-und-isolation-der-lokalen-web-gui)
  legt die Gegenprobe mit der CLI und die Isolationsprüfung fest.

[Einrichten](#einrichten) · [Analyse](#analyse) · [Ergebnisse](#ergebnisse)

## Einrichten

Die Datei umfasst 96 000 Frames. Links sind drei Module ausgewählt. Das geöffnete Modul zeigt seine
Parameter. Die rechte Spalte fasst die Auswahl vor dem Start zusammen.

![Einrichten mit Dateiauswahl, Modulparametern und Startfreigabe](einrichten.svg)

## Analyse

Die Eingabe von Auftrag 42 ist zu einem Viertel verarbeitet. Der Nutzer kann die laufende Analyse
abbrechen oder die Seite neu laden und die Verarbeitung unter derselben Kennung weiterverfolgen.

![Analyse mit 24 000 von 96 000 bestätigten Frames und Abbruchaktion](lauf.svg)

## Ergebnisse

Das Beispiel zeigt Frame 24 000 bei 0,500 Sekunden. Die gemessene Verzögerung beträgt 20 ms.
Die Simulation liegt mit 16 ms um 4 ms darunter. Bei 1,500 Sekunden endet die gültige Messspur.
Die gestrichelte Modellkurve setzt sich bis zum Ende fort.

![Ergebnisse mit Pegel, Spektrum, Tonhöhen, Effekten und Chorus-Vergleich](ergebnisse.svg)
