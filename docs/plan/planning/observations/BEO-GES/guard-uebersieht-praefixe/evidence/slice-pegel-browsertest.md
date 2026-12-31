**Vorgang:** slice-pegel-browsertest
**Fund:** `timeout 90 systemd-run --user --scope -q npm ci` und `timeout 90 go test ./...` passieren den Guard, gemessen
nur mit Eingaben an den Hook. Ein Aufruf eines Paketmanagers oder von Go auf diesem Weg fand sich nicht.
