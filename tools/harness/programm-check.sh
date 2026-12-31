#!/usr/bin/env bash
# programm-check <verzeichnis> — haelt die Bauangaben der Programme unter
# <verzeichnis>/linux-<architektur>/dsp-analyser gegen die Festlegungen.
#
# ZUSAGE: Jedes Programm nennt selbst die Go-Version aus go.mod, seine Architektur und deren
# Grundstufe (ADR-0003). Gelesen wird die Datei, nicht die Umgebung des Baus.
set -euo pipefail

pin="$(awk '$1 == "go" && NF == 2 { print $2 }' go.mod)"
rot=0

for arch in amd64 arm64; do
	case $arch in
	amd64) stufe=GOAMD64=v1 ;;
	arm64) stufe=GOARM64=v8.0 ;;
	esac
	programm="$1/linux-$arch/dsp-analyser"
	angaben="$(go version -m "$programm")"
	for soll in "$programm: go$pin" $'\tbuild\tGOOS=linux' $'\tbuild\tGOARCH='"$arch" $'\tbuild\t'"$stufe"; do
		if ! grep -qxF -- "$soll" <<<"$angaben"; then
			echo "BEFUND $programm nennt nicht: ${soll//$'\t'/ }" >&2
			rot=1
		fi
	done
done
exit "$rot"
