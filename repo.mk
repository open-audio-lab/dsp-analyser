# repo.mk — die Make-Targets dieses Repos.
#
# Diese Datei gehoert dem Repo. Der Bootstrap legt sie an, wo sie fehlt, und
# schreibt sie danach nie wieder; harness/mk/ und das Root-Makefile dagegen
# schreibt jeder Lauf neu. Das Root-Makefile bindet sie nach den Fragmenten
# unter harness/mk/ ein (-include repo.mk); fehlt sie, laeuft make ohne sie.
#
# Ein eigenes Target steht hier wie in jedem Makefile. Ein eigenes Gate haengt
# sich an die Gate-Kette mit
#   GATE_CHECKS += <target>
# und laeuft dann in `make gates`, vor dem Gate-Nachweis. Jedes Target dieser
# Datei, Gate oder nicht, bekommt seine Zeile in harness/README.md, Abschnitt
# Sensors: das Doku-Gate (.d-check.yml, Modul targets) meldet ein Target ohne
# Zeile als gate-undocumented.
#
# Eine weitere Make-Datei, die diese Datei per include einbindet, liest das
# Doku-Gate nur im Wurzelverzeichnis (Glob "*.mk" in makefiles:). Grenze: liegt
# sie in einem Unterverzeichnis, laufen ihre Targets mit make, das Doku-Gate
# sieht sie nicht und meldet nichts.
#
# Eine Vorgabe fuer einen Marker der Fragmente (dort mit ?= belegt) steht hier
# mit einfachem = und gewinnt, weil diese Datei nach den Fragmenten gelesen wird.

# Go bleibt in jedem Target bei der installierten Fassung, auch wenn go.mod eine
# andere nennt (ADR-0004). Gilt fuer environment-check, pin-check und jedes Target,
# das go aufruft.
export GOTOOLCHAIN := local

# Die Ablage der geholten Werkzeuge steht vor gleichnamigen Programmen des Hosts (ADR-0005).
# Ein Rezept nennt ein geholtes Werkzeug mit seinem Pfad.
export PATH := $(CURDIR)/.harness/state/bin:$(PATH)

include a-check.mk
include golangci-lint.mk
include web.mk

.PHONY: pin-check
pin-check: ## Sollwerte der Umgebung gegen Pin-Stellen und Ist halten, Protokoll ausgeben — IN gates
	@DCHECK_CARRIER="$(DCHECK_CARRIER)" bash tools/harness/pin-check.sh

GATE_CHECKS += pin-check

.PHONY: build test
# Beide laufen erst nach gruener Umgebungspruefung, auch beim Einzelaufruf und mit -j.
build test: environment-check pin-check

build: ## Alle Go-Pakete uebersetzen — IN gates
	@go build ./...

# -count=1 startet die Tests in jedem Lauf, statt ein gespeichertes Ergebnis zu melden.
test: ## Alle Go-Tests ausfuehren — IN gates
	@go test -count=1 ./...

GATE_CHECKS += build test

# Ein gefundener Fall landet unter testdata/fuzz und laeuft danach in make test mit.
WAV_FUZZ_TIME ?= 30s
.PHONY: wav-fuzz
wav-fuzz: environment-check pin-check ## WAV-Leser mit zufaellig veraenderten Dateien pruefen — kein Gate
	@go test -run='^$$' -fuzz='^FuzzWAV$$' -fuzztime='$(WAV_FUZZ_TIME)' -parallel=2 ./src/adapters/driven/medien

.PHONY: core-check
core-check: environment-check pin-check ## Core ohne CGO bauen und testen, Programme unter bin/core — IN gates
	@bash tools/harness/core-check.sh

GATE_CHECKS += core-check

.PHONY: full-check
full-check: environment-check pin-check ## Full bauen und testen, Programme unter bin/full — IN gates
	@bash tools/harness/full-check.sh

GATE_CHECKS += full-check

.PHONY: race-check
race-check: environment-check pin-check ## Tests der Pakete mit gleichzeitigen Zugriffen auf Datenrennen pruefen — IN gates
	@bash tools/harness/race-check.sh

GATE_CHECKS += race-check

GATE_CHECKS += arch-check

GATE_CHECKS += lint

GATE_CHECKS += web-check web-bundle-check browser-check
