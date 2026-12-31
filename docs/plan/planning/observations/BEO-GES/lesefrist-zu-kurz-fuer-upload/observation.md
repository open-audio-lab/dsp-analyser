# Die Lesefrist des Webzugangs ist für Uploads zu kurz

**Sub-Area:** `*` (gesamtes Repo)

Der Webzugang liest Kopf und Inhalt einer Anfrage höchstens fünf Sekunden lang. Der Slice mit `POST /api/jobs` braucht
für die Mediendatei eine eigene Frist, die eine stockende Übertragung weiter beendet.
