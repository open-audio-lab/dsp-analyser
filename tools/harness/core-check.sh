#!/usr/bin/env bash
# core-check — baut Core ohne CGO je Zielplattform und startet seine Tests ohne CGO.
#
# ZUSAGE: Getestet werden alle Pakete des eigenen Moduls, die das Startprogramm von Core
# erreicht. Die Programme liegen danach unter bin/core/linux-<architektur>/dsp-analyser.
#
# ABGRENZUNG: Welche Pakete Core erreichen darf, prueft src/bootstrap/coreumfang_test.go in
# make test.
#
# GRENZE: Tests laufen nur fuer die Plattform des Hosts.
set -euo pipefail

# KOPPLUNG: Dieselben Werte setzt goUmgebung in src/bootstrap/coreumfang_test.go.
export CGO_ENABLED=0 GOENV=off GOFLAGS=-buildvcs=false GOWORK=off GOEXPERIMENT= GOAMD64=v1 GOARM64=v8.0
start=./src/bootstrap/core/cmd/dsp-analyser

for arch in amd64 arm64; do
	GOOS=linux GOARCH="$arch" go build -trimpath -o "bin/core/linux-$arch/dsp-analyser" "$start"
done
bash tools/harness/programm-check.sh bin/core

liste="$(go list -deps -f '{{if and .Module .Module.Main}}{{.ImportPath}}{{end}}' "$start")"
mapfile -t pakete <<<"$liste"
go test -count=1 "${pakete[@]}"
