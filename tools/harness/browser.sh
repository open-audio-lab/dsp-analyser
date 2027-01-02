#!/usr/bin/env bash
# browser — holt die Browser des Browsertests und startet ihn ohne externes Netz.
#
# ZUSAGE: fetch entpackt nur ein Archiv mit der festgelegten Pruefsumme. check laedt nichts nach und
# startet erst, wenn die Pins zur installierten Fassung von Playwright passen und beide Browser
# vorliegen. Programm und Browser laufen in einem Netzraum, der nur Loopback enthaelt. Was check
# gestartet hat, endet mit ihm, auch nach Strg+C und SIGTERM. Umgebungsvariablen des Aufrufers
# gelten bei check nicht, fetch beachtet dessen Einstellungen fuer curl, etwa einen Proxy.
#
# KOPPLUNG: Aufruf und Pins kommen aus web.mk, je Pin Version, Pruefsumme und Adresse. Die Pruefsumme
# ist Teil des Verzeichnisnamens, ein geaenderter Pin verlangt deshalb ein neues Holen.
#
# GRENZE: Linux amd64. Den Inhalt eines entpackten Archivs vergleicht check nicht erneut.
#
# AUSGAENGE: 0 ohne Befund · 1 Befund · 2 Aufruf, Werkzeug, Browser oder Host fehlt oder passt nicht ·
# sonst der Ausgang des gestarteten Werkzeugs.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../.."
wurzel="$PWD"
ui="$wurzel/src/adapters/driving/web/ui"
ablage="$wurzel/.harness/state/browser"
frist=120

ende() {
	printf 'browser: %s\n' "$2" >&2
	exit "$1"
}

brauche() {
	local w
	for w in "$@"; do
		command -v "$w" >/dev/null || ende 2 "$w fehlt am Host."
	done
}

# abbruch <ausgang> — beendet den laufenden Test und wartet auf sein Ende.
abbruch() {
	trap '' INT TERM HUP
	if [ -n "$lauf" ]; then
		kill -TERM "$lauf" 2>/dev/null || true
		wait "$lauf" || true
	fi
	exit "$1"
}

[ "$(uname -sm)" = "Linux x86_64" ] || ende 2 "Der Browsertest laeuft nur unter Linux amd64."
read -r cr_version cr_summe cr_archiv <<<"${CHROMIUM_PIN:-}"
read -r ff_version ff_summe ff_archiv <<<"${FIREFOX_PIN:-}"
for summe in "$cr_summe" "$ff_summe"; do
	[[ $summe =~ ^[0-9a-f]{64}$ ]] || ende 2 "Pin ohne Pruefsumme, Aufruf ueber make."
done
chromium="$ablage/chromium-$cr_summe"
firefox="$ablage/firefox-$ff_summe"
arbeit="$(mktemp -d)"
lauf=""
trap 'rm -rf -- "$arbeit"' EXIT
trap 'abbruch 129' HUP
trap 'abbruch 130' INT
trap 'abbruch 143' TERM
rein=(env -i PATH="$PATH" HOME="$arbeit" TMPDIR="$arbeit" LC_ALL=C.UTF-8 TZ=UTC CI=1)

# hole <ziel> <programm darin> <pruefsumme> <adresse> — ersetzt eine unvollstaendige Ablage.
hole() {
	local ist neu
	if [ -x "$1/$2" ]; then
		printf 'browser: %s liegt vor\n' "${1##*/}"
		return
	fi
	curl -fsSL --proto =https --max-time 900 -o "$arbeit/archiv.zip" "$4" || ende 2 "Abruf von $4 gescheitert."
	ist="$(sha256sum "$arbeit/archiv.zip")"
	[ "${ist%% *}" = "$3" ] || ende 1 "BEFUND Pruefsumme von $4 weicht ab: Soll $3, Ist ${ist%% *}. Nichts entpackt."
	neu="$(mktemp -d "$ablage/neu.XXXXXXXX")"
	unzip -q "$arbeit/archiv.zip" -d "$neu" && rm -rf -- "$1" && mv -T "$neu" "$1" || {
		rm -rf -- "$neu"
		ende 2 "$4 laesst sich nicht entpacken."
	}
	printf 'browser: %s abgelegt, geprueft gegen die Pruefsumme\n' "${1##*/}"
}

case "${1:-}" in
fetch)
	brauche curl sha256sum unzip
	mkdir -p "$ablage"
	hole "$chromium" chrome-linux64/chrome "$cr_summe" "$cr_archiv"
	hole "$firefox" firefox/firefox "$ff_summe" "$ff_archiv"
	;;
check)
	brauche node script unshare ip timeout
	"${rein[@]}" node "$wurzel/tools/harness/web-installation.mjs" "$ui" || exit 2
	"${rein[@]}" node --test --test-reporter=dot "$wurzel/tools/harness/browser-ergebnis.test.mjs"
	"${rein[@]}" CHROMIUM_PIN="$CHROMIUM_PIN" FIREFOX_PIN="$FIREFOX_PIN" \
		node "$wurzel/tools/harness/browser-ergebnis.mjs" pins "$ui"
	for datei in "$chromium/chrome-linux64/chrome" "$firefox/firefox/firefox"; do
		[ -x "$datei" ] || ende 2 "BEFUND Browser fehlt: ${datei#"$wurzel/"}, Abhilfe: make browser-fetch"
	done
	ausgabe="$ablage/ergebnis"
	rm -rf -- "$ausgabe"
	mkdir -p "$ausgabe"

	# Der aeussere Raum schaltet Loopback ein, der innere gibt die Rechte darin wieder ab. Mit dem
	# ersten Prozess des Prozessraums enden alle weiteren.
	innen='ip link set lo up && cd "$1" && exec unshare --user --map-user="$2" --map-group="$3" \
		node node_modules/@playwright/test/cli.js test --config browsertest/playwright.config.ts --forbid-only --retries=0'
	rc=0
	"${rein[@]}" AUSGABE="$ausgabe" ERGEBNIS="$arbeit/ergebnis.json" PROGRAMM="$wurzel/bin/full/linux-amd64/dsp-analyser" \
		TESTDATEN="$wurzel/src/bootstrap/full/testdata" \
		CHROMIUM_VERSION="$cr_version" CHROMIUM_PROGRAMM="$chromium/chrome-linux64/chrome" \
		FIREFOX_VERSION="$ff_version" FIREFOX_PROGRAMM="$firefox/firefox/firefox" \
		timeout --kill-after=2 "$frist" \
		unshare --map-root-user --net --pid --fork --kill-child --mount-proc \
		bash -c "$innen" browser "$ui" "$(id -u)" "$(id -g)" &
	lauf=$!
	wait "$lauf" || rc=$?
	lauf=""
	[ "$rc" -eq 0 ] || ende "$rc" "BEFUND Browsertest gescheitert (Ausgang $rc), Bilder unter ${ausgabe#"$wurzel/"}"
	"${rein[@]}" node "$wurzel/tools/harness/browser-ergebnis.mjs" ergebnis "$arbeit/ergebnis.json" "$ui/browsertest"
	;;
*)
	ende 2 "unbekannter Aufruf, erwartet fetch oder check"
	;;
esac
