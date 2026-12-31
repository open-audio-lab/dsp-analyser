# Das Archivwerkzeug bricht lange Links in Stubs um

**Sub-Area:** `*` (gesamtes Repo)

`make archive-welle` umbricht die Zeile `Hervorgegangen:` nach 120 Zeichen auch innerhalb eines Linkziels. Das Ziel
löst dann nicht auf, `make docs-check` meldet es.
