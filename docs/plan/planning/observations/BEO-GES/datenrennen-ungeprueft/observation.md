# Kein Gate prüft auf Datenrennen

**Sub-Area:** `*` (gesamtes Repo)

`make test` läuft ohne die Prüfung von Go auf Datenrennen. Eine fehlende oder zu schwache Sperre fällt nur auf, wenn
sich Zugriffe im Testlauf sichtbar stören.
