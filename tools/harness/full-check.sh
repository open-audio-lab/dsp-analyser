#!/usr/bin/env bash
# full-check — baut Full je Zielplattform und startet seine Tests.
#
# ZUSAGE: Getestet werden alle Pakete des eigenen Moduls, die das Startprogramm von Full
# erreicht. Die Programme liegen danach unter bin/full/linux-<architektur>/dsp-analyser und nennen den
# Commit, aus dem sie gebaut sind.
#
# KOPPLUNG: Full verwendet keine native Bibliothek und baut deshalb ohne CGO. Der erste Adapter
# mit nativer Bibliothek aendert den Wert hier.
#
# GRENZE: Tests laufen nur fuer die Plattform des Hosts.
set -euo pipefail

# KOPPLUNG: Dieselben Werte setzt goUmgebung in src/bootstrap/coreumfang_test.go.
export CGO_ENABLED=0 GOENV=off GOFLAGS=-buildvcs=false GOWORK=off GOEXPERIMENT= GOAMD64=v1 GOARM64=v8.0
start=./src/bootstrap/full/cmd/dsp-analyser

for arch in amd64 arm64; do
	GOOS=linux GOARCH="$arch" go build -trimpath -buildvcs=auto -o "bin/full/linux-$arch/dsp-analyser" "$start"
done
bash tools/harness/programm-check.sh bin/full

# Ohne Repo, etwa in einer Kopie der Dateien, traegt Go keinen Quellstand ein.
if stand="$(git rev-parse --verify -q HEAD 2>/dev/null)"; then
	for arch in amd64 arm64; do
		angaben="$(go version -m "bin/full/linux-$arch/dsp-analyser")"
		if ! grep -qxF -- $'\tbuild\tvcs.revision='"$stand" <<<"$angaben"; then
			echo "BEFUND bin/full/linux-$arch/dsp-analyser nennt nicht den Commit $stand" >&2
			exit 1
		fi
	done
fi

liste="$(go list -deps -f '{{if and .Module .Module.Main}}{{.ImportPath}}{{end}}' "$start")"
mapfile -t pakete <<<"$liste"
go test -count=1 "${pakete[@]}"
