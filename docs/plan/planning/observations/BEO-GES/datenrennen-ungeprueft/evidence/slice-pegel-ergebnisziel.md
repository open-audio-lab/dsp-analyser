**Vorgang:** slice-pegel-ergebnisziel
**Fund:** Der erste Test zum gleichzeitigen Zugriff blieb ohne jede Sperre grün. Der ergänzte Test meldet fehlende
Sperren, zwei zu schwache blieben in den meisten Läufen grün. Mit `GOFLAGS=-race` waren beide rot.
