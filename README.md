# Modular DSP Analyser

**English** · [Deutsch](README.de.md)

**Role:** Rank 7 of the source precedence. This file points to the canonical
sources and does not duplicate them. Those sources are written in German.
Rules: baseline rulebook `modul-02-harness-bootstrap.md`, section
"Ziel-Form: Projekt-README".

## What is the Modular DSP Analyser?

The Modular DSP Analyser is specified as a Go library, a command-line program
and a local web GUI for Linux. It examines audio signals for notes, sound
characteristics and effects, and reconstructs sounds with its own synthesis
models. It is intended for developers of audio applications and for users who
want to examine audio signals automatically.

## What can I do today?

Rule for this section: it describes what works **now**, not what is planned.
No claim of success without runnable evidence.

The repository contains the specification, the harness, an interactive prototype
and the frame of the command line program `dsp-analyser` in the variants Core and Full.
Core only shows its help so far. Full also starts the protected local web server. Its
page can be unlocked with the start code, then measures the level of a selected WAV file
and shows RMS and peak per time window as a table. Further analysis modules, curves,
cancelling and export are still missing. A library does not exist yet.

- [Read the specification](spec/specification.md) (German): calculation
  methods, data formats and a verifiable worked example for each function.
- Download the [prototype](docs/ui/README.md) (German) and open it offline in a
  browser. It calculates levels, filtering and spectra locally. The chorus
  findings are sample data.
- `make gates` checks the environment, the baseline, document references,
  import rules and the lint profile and runs the build and the tests. It requires Go in the
  version named in [`go.mod`](go.mod), golangci-lint as described for
  [`make lint`](harness/sensors/lint.md) (German), and Node and pnpm in the versions named
  in [`web.mk`](web.mk). The check for [data races](harness/sensors/race-check.md) (German)
  requires `gcc`. The [browser test](harness/sensors/browser-check.md) (German) only
  runs on Linux amd64. A fresh clone first needs a single `make dcheck-fetch acheck-fetch`
  and then `make web-install browser-fetch`, both with network access. The browsers are a
  download of about 340 MB. For `make build`, `make test`,
  `make core-check`, `make full-check` and `make lint` on their own the first call is
  enough. Both Node and pnpm may be missing there. A different version, or pnpm without
  Node, is still a finding.
- `make web-bundle` rebuilds the [web interface](harness/sensors/web-check.md) (German). Full
  embeds the result, building Full does not need Node.
- `make core-check` builds Core without CGO for Linux amd64 and arm64, for example
  `bin/core/linux-amd64/dsp-analyser`. An unknown command ends with a diagnosis and
  exit code 2.
- `make full-check` builds Full, for example `bin/full/linux-amd64/dsp-analyser`. Its
  command `web` prints a local address and a one-time start code and runs until Ctrl+C.
  Open the address in a browser on the same computer, enter the start code, select a WAV
  file and press “Analyse starten” (start analysis). The page is in German. The file stays
  on your computer. With `web --ohne-startcode` no start code is needed.
  Every program and user on the same computer then has access. WAV files to try, with their
  expected results, are in [`src/bootstrap/full/testdata/`](src/bootstrap/full/testdata/README.md).
- `make help` lists all available targets.

## Why the Modular DSP Analyser?

Analysis, synthesis and effect reconstruction should share the same time axis,
the same data records and the same verification rules. Every result should be
traceable to a point in time and state its uncertainty. Processing should run
locally without a cloud service, so that recordings stay on your own computer.

## Core idea

The input signal remains the unchanged reference. Every statement about it is
measurable, tied to a position and independently verifiable. Where the evidence
is missing, the result is "undetermined".

## What makes it trustworthy?

- **Process:** [`AGENTS.md`](AGENTS.md) (hard rules),
  [`harness/README.md`](harness/README.md) (source precedence, gates).
- **Contracts:** [`spec/lastenheft.md`](spec/lastenheft.md) (requirements with
  `LH-*` IDs and acceptance criteria).
- **Gates:** `make gates` comprises `make environment-check`, `make pin-check`,
  `make baseline-verify`, `make docs-check-host`, `make arch-check`, `make build`,
  `make test`, `make race-check`, `make core-check`, `make full-check`, `make lint`,
  `make web-check`, `make web-bundle-check` and `make browser-check`.
- **Auditability:** decisions in `docs/plan/adr/`, planning in
  `docs/plan/planning/`, reviews in `docs/reviews/`.

## License

This project is available under the [MIT License](LICENSE). The vendored
baseline in `.harness/baseline/` keeps its own license: texts under CC BY 4.0,
code under MIT
([details](https://github.com/pt9912/ai-harness-course/blob/v7.2.0/LICENSE.md)).
