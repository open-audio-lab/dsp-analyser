**Vorgang:** slice-pegel-upload
**Fund:** Die Marke wird für NFS zum Schreiben geöffnet und vor dem Entfernen geschlossen. Ohne diese beiden Schritte
bleibt `make test` grün. Hält dort ein anderer Start die Marke offen, kann das Ende weiter mit Exitcode 1 scheitern.
