#!/usr/bin/env bash
# pin-check — haelt das Soll des Umgebungs-Inventars gegen die Pin-Stellen und
# gibt das Pruefprotokoll mit Werkzeug, Soll und Ist aus.
#
# VERTRAG: Spezifikation SPEC-112. Eingaben: das Inventar von environment-check
# (tools/harness/environment-inventory.txt, sechs Spalten) und die Liste der
# Pin-Stellen (tools/harness/pin-sources.txt, drei Spalten
# werkzeug|datei|ausdruck). Dateien der Liste loesen an der Repo-Wurzel auf.
#
# ABGRENZUNG: Ob ein Werkzeug ohne Pin-Stelle sein Soll traegt, entscheidet
# environment-check. Hier erscheint es nur im Protokoll.
#
# KOPPLUNG: Der Versionsaufruf folgt environment-check — `version` bei der
# Pruefform exakt, sonst `--version`. d-check wird an der Ablage gelesen, die
# docs-check-host faehrt (DCHECK_CARRIER).
#
# AUSGAENGE: 0 ohne Befund · 1 Befund, je Fall eine Zeile · 2 Eingabe
# unlesbar, leer oder fehlerhaft, oder bash unter 4.0.
#
# GEGENPROBEN: Protokoll in ADR-0004.
if ((BASH_VERSINFO[0] < 4)); then
    printf '%s\n' "pin-check: bash ${BASH_VERSINFO[0]}.${BASH_VERSINFO[1]} liegt unter 4.0 — neueres bash in den PATH stellen" >&2
    exit 2
fi
set -euo pipefail

case "$0" in
    */*) SKRIPT_DIR="${0%/*}" ;;
    *) SKRIPT_DIR="." ;;
esac
WURZEL="$(cd "${SKRIPT_DIR}/../.." && pwd)"
INVENTAR="$WURZEL/tools/harness/environment-inventory.txt"
PINS="$WURZEL/tools/harness/pin-sources.txt"
CARRIER="${DCHECK_CARRIER:-.harness/state/bin/d-check}"
case "$CARRIER" in
    /*) ;;
    *) CARRIER="$WURZEL/$CARRIER" ;;
esac

fehlform() {
    printf '%s\n' "pin-check: FEHLFORM — $1" >&2
    exit 2
}

BEFUND_ZAHL=0
befund() {
    printf 'pin-check: BEFUND %s — %s\n' "$1" "$2"
    BEFUND_ZAHL=$((BEFUND_ZAHL + 1))
}

[ -r "$INVENTAR" ] || fehlform "Inventar '$INVENTAR' unlesbar"
[ -r "$PINS" ] || fehlform "Pin-Liste '$PINS' unlesbar"

# Pin-Stellen: PIN[werkzeug] ist der gelesene Wert, leer bei einem Befund.
declare -A PIN=() PIN_DATEI=()
while IFS= read -r line || [ -n "$line" ]; do
    case "$line" in '' | \#*) continue ;; esac
    IFS='|' read -r w datei ausdruck <<<"$line"
    [ -n "$w" ] && [ -n "$datei" ] && [ -n "$ausdruck" ] || fehlform "Pin-Zeile ohne drei Spalten: $line"
    [ -z "${PIN_DATEI[$w]+x}" ] || fehlform "Pin-Stelle fuer '$w' doppelt"
    PIN_DATEI[$w]="$datei"
    PIN[$w]=""
    if [ ! -r "$WURZEL/$datei" ]; then
        befund "$w" "Pin-Stelle $datei fehlt oder ist unlesbar"
        continue
    fi
    treffer=0
    while IFS= read -r z || [ -n "$z" ]; do
        rc=0
        [[ $z =~ $ausdruck ]] || rc=$?
        [ "$rc" -ne 2 ] || fehlform "Ausdruck fuer '$w' ist ungueltig: $ausdruck"
        if [ "$rc" -eq 0 ]; then
            [ "${#BASH_REMATCH[@]}" -eq 2 ] || fehlform "Ausdruck fuer '$w' braucht genau eine Fanggruppe"
            treffer=$((treffer + 1))
            PIN[$w]="${BASH_REMATCH[1]}"
        fi
    done <"$WURZEL/$datei"
    if [ "$treffer" -ne 1 ] || [ -z "${PIN[$w]}" ]; then
        befund "$w" "Pin-Stelle $datei traegt $treffer Treffer, erwartet ist genau einer mit Wert"
        PIN[$w]=""
    fi
done <"$PINS"
[ "${#PIN_DATEI[@]}" -gt 0 ] || fehlform "Pin-Liste '$PINS' ohne Zeile"

# ist_version <werkzeug> <pruefform> — Version samt Zusatz (1.28rc1 bleibt
# 1.28rc1), leer bei fehlendem Werkzeug oder unlesbarer Ausgabe.
ist_version() {
    local w="$1" ruf="$1" arg="--version" out=""
    if [ "$w" = "bash" ]; then
        printf '%s' "$BASH_VERSION"
        return 0
    fi
    [ "$w" != "d-check" ] || ruf="$CARRIER"
    [ "$2" != "exakt" ] || arg="version"
    out="$("$ruf" "$arg" 2>/dev/null || true)"
    if [[ $out =~ [0-9]+(\.[0-9]+)+[^[:space:]]* ]]; then
        printf '%s' "${BASH_REMATCH[0]}"
    fi
}

ZEILEN=0
declare -A IM_INVENTAR=()
while IFS= read -r line || [ -n "$line" ]; do
    case "$line" in '' | \#*) continue ;; esac
    IFS='|' read -r -a f <<<"$line"
    [ "${#f[@]}" -eq 6 ] || fehlform "Inventar-Zeile traegt ${#f[@]} statt 6 Spalten: $line"
    w="${f[0]}" form="${f[1]}" grad="${f[2]}" soll="${f[3]}"
    ZEILEN=$((ZEILEN + 1))
    IM_INVENTAR[$w]=1
    ist="$(ist_version "$w" "$form")"
    if [ -n "${PIN_DATEI[$w]+x}" ]; then
        pin="${PIN[$w]}"
        printf 'pin-check: %s · Soll: %s (%s) · Ist: %s\n' "$w" "${pin:-unlesbar}" "${PIN_DATEI[$w]}" "${ist:-unlesbar}"
        [ -n "$pin" ] || continue
        case "$soll" in
            abgeleitet:* | manifest:[0-9]*)
                [ "${soll#*:}" = "$pin" ] || befund "$w" "Inventar nennt ${soll#*:}, die Pin-Stelle ${PIN_DATEI[$w]} nennt $pin"
                ;;
        esac
        if [ -z "$ist" ] && [ "$grad" = "optional" ]; then
            continue
        fi
        [ "$ist" = "$pin" ] || befund "$w" "Ist ${ist:-unlesbar} weicht vom Pin $pin ab"
    else
        printf 'pin-check: %s · Soll: %s %s · Ist: %s\n' "$w" "$form" "${soll#*:}" "${ist:-unlesbar}"
        case "$soll" in
            abgeleitet:*) befund "$w" "abgeleitetes Soll ohne Zeile in pin-sources.txt" ;;
        esac
    fi
done <"$INVENTAR"
[ "$ZEILEN" -gt 0 ] || fehlform "Inventar '$INVENTAR' ohne Zeile"

for w in "${!PIN_DATEI[@]}"; do
    [ -n "${IM_INVENTAR[$w]+x}" ] || befund "$w" "Pin-Stelle ohne Zeile im Inventar"
done

if [ "$BEFUND_ZAHL" -gt 0 ]; then
    printf 'pin-check: %s Befund(e)\n' "$BEFUND_ZAHL"
    exit 1
fi
printf 'pin-check: gruen — %s Werkzeug(e) im Protokoll, %s Pin-Stelle(n) verglichen\n' "$ZEILEN" "${#PIN_DATEI[@]}"
