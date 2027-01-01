#!/usr/bin/env bash
# race-check — startet die Tests der Pakete mit gleichzeitigen Zugriffen unter dem Race Detector von Go.
#
# ZUSAGE: Jedes Paket des eigenen Moduls, dessen Code sync oder sync/atomic importiert, steht in genau
# einer der beiden Listen. Ein Paket ohne Zeile, eine Zeile ohne solches Paket und eine Datei, die der
# Lauf uebergeht, sind Befunde.
#
# GRENZE: harness/sensors/race-check.md.
set -euo pipefail

# Der Race Detector braucht CGO. Ein Wert des Aufrufers in GORACE koennte Meldungen abschalten.
export CGO_ENABLED=1 CC=gcc GOENV=off GOFLAGS=-buildvcs=false GOWORK=off GOEXPERIMENT= GOAMD64=v1 GOARM64=v8.0
export GORACE=halt_on_error=0

# Pfade relativ zu src/.
geprueft=(
	adapters/driven/speicher
	hexagon/services/steuerung
)
# Why: Die Sitzung schuetzt mit einem Mutex nur Startcode und Sitzungstoken, kein Messergebnis.
ausgenommen=(
	adapters/driving/web
)

modul="$(go list -m)"
form='{{.ImportPath}}|{{range .Imports}}{{.}} {{end}}|{{range .IgnoredGoFiles}}{{.}} {{end}}|{{len .TestGoFiles}}{{len .XTestGoFiles}}'
liste="$(go list -race -f "$form" ./...)"

befunde=0
befund() {
	echo "race-check: $1" >&2
	befunde=$((befunde + 1))
}

enthaelt() {
	local gesucht="$1" eintrag
	shift
	for eintrag in "$@"; do
		[ "$eintrag" != "$gesucht" ] || return 0
	done
	return 1
}

gefunden=()
while IFS='|' read -r paket importe uebergangen tests; do
	kurz="${paket#"$modul"/src/}"
	case " $importe" in
	*" sync "* | *" sync/atomic "*) gefunden+=("$kurz") ;;
	*) continue ;;
	esac

	if enthaelt "$kurz" "${geprueft[@]}"; then
		[ -z "$uebergangen" ] || befund "$kurz: der Lauf uebergeht ${uebergangen% }"
		[ "$tests" != 00 ] || befund "$kurz: keine Tests"
	elif ! enthaelt "$kurz" "${ausgenommen[@]}"; then
		befund "$kurz verwendet sync und steht in keiner Liste von tools/harness/race-check.sh"
	fi
done <<<"$liste"

for eintrag in "${geprueft[@]}" "${ausgenommen[@]}"; do
	enthaelt "$eintrag" "${gefunden[@]}" || befund "$eintrag steht in einer Liste, verwendet aber kein sync"
done
[ "$befunde" -eq 0 ] || exit 1

go test -race -count=1 "${geprueft[@]/#/./src/}"
