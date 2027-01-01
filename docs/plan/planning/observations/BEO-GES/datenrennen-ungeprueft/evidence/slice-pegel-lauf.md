**Vorgang:** slice-pegel-lauf
**Fund:** Die Steuerung sperrt je Lauf und für die Liste der Läufe. Zwei entfernte Sperren blieben in `make test` grün,
bis eigene Tests dazukamen. Die Prüfung auf Datenrennen lief nur von Hand in einer Kopie, sie fand nichts.
