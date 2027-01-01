#!/usr/bin/env bash
# race-check — startet die Tests der Pakete mit gleichzeitigen Zugriffen unter dem Race Detector von Go.
#
# ZUSAGE: Jedes Paket unter src/, dessen Code sync oder sync/atomic importiert, steht in der Liste. Ein Paket
# ohne Zeile, eine Zeile ohne solches Paket, eine Datei, die der Lauf uebergeht, und ein Paket ohne Test sind
# Befunde.
#
# GRENZE: harness/sensors/race-check.md.
set -euo pipefail

# Der Race Detector braucht CGO. Ein Wert des Aufrufers in GORACE koennte Meldungen abschalten.
export CGO_ENABLED=1 CC=gcc GOENV=off GOFLAGS=-buildvcs=false GOWORK=off GOEXPERIMENT= GOAMD64=v1 GOARM64=v8.0
export GORACE=halt_on_error=0

# Pfade relativ zu src/.
geprueft=(
	adapters/driven/speicher
	adapters/driving/web
	hexagon/services/steuerung
)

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

modul="$(go list -m)"
form='{{$p := .ImportPath}}{{range .GoFiles}}{{$p}}/{{.}} {{end}}{{range .CgoFiles}}{{$p}}/{{.}} {{end}}|{{range .Imports}}{{.}} {{end}}|{{$p}}'
liste="$(go list -race -f "$form" ./...)"

# Pakete, deren gebaute Dateien sync importieren.
gefunden=()
gebaut=()
while IFS='|' read -r dateien importe paket; do
	for datei in $dateien; do
		gebaut+=("${datei#"$modul"/src/}")
	done
	case " $importe" in
	*" sync "* | *" sync/atomic "*) gefunden+=("${paket#"$modul"/src/}") ;;
	esac
done <<<"$liste"

# Dateien, die der Lauf uebergeht, liest nur die Textsuche. Ein Paket aus lauter solchen Dateien nennt go list nicht.
texte="$(grep -rlE --include='*.go' --exclude='*_test.go' --exclude-dir=node_modules "[\"\`]sync(/atomic)?[\"\`]" src || [ $? -eq 1 ])"
for datei in $texte; do
	kurz="${datei#src/}"
	enthaelt "$kurz" "${gebaut[@]}" || {
		befund "$kurz verwendet sync und entfaellt im Lauf"
		gefunden+=("$(dirname "$kurz")")
	}
done

for paket in "${gefunden[@]}"; do
	enthaelt "$paket" "${geprueft[@]}" || befund "$paket verwendet sync und fehlt in der Liste von tools/harness/race-check.sh"
done

for paket in "${geprueft[@]}"; do
	enthaelt "$paket" "${gefunden[@]}" || {
		befund "$paket steht in der Liste, verwendet aber kein sync"
		continue
	}
	uebergangen="$(go list -race -f '{{range .IgnoredGoFiles}}{{.}} {{end}}' "./src/$paket")"
	[ -z "$uebergangen" ] || befund "$paket: der Lauf uebergeht ${uebergangen% }"
	tests="$(go test -race -list '^Test' "./src/$paket")"
	grep -q '^Test' <<<"$tests" || befund "$paket: kein Test"
done
[ "$befunde" -eq 0 ] || exit 1

go test -race -count=1 "${geprueft[@]/#/./src/}"
