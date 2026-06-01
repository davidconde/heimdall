# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working in the `feature-calc` Go module.

## Commands

All commands run from `feature-calc/`. The project uses [`just`](https://github.com/casey/just); see `justfile`.

- `just build` — `go build -o bin/feature-calc .`
- `just build-windows` — cross-compile to `bin/feature-calc.exe`
- `just run -- <args>` — build then run; e.g. `just run validate-algo --algo macd,rsi,wma`
- `just test` — `go test ./...`
- Single test: `go test ./internal/algo -run TestName -v`
- `just fmt` / `just vet` / `just tidy` / `just install` / `just clean`

## CLI surface (`feature-calc`)

Subcommands live under `feature-calc/cmd/`, each a thin Cobra wrapper around logic in an `internal/` package.

1. `validate-algo --algo <csv>` — validate a comma-separated list of algo names (e.g. `--algo macd,rsi,wma`). Prints `true` if every entry is supported, `false` otherwise. `--algo` is required. Implementation is currently a placeholder that always reports `true`; real per-algo validation will land later.

## Architecture notes worth knowing up front

- **Logic lives in `internal/`, Cobra wiring lives in `cmd/`.** Per repo rule, unit tests cover the logic packages (`internal/algo` is at 100% coverage); the Cobra layer is not tested directly.
- **`internal/algo`** owns parsing and validation of the algo list. `Parse(string) []string` splits on `,`, trims whitespace, drops empty entries, and returns `nil` when nothing usable remains. `Validate([]string) bool` is the placeholder that today returns `true` unconditionally — replace it (and its tests) when adding real algo-name checks.
- **Adding a new subcommand:** create `cmd/<name>.go` with an `init()` that calls `rootCmd.AddCommand(...)` (mirrors `parquet-proc`). Keep the file thin — push any non-trivial logic into a new `internal/<name>` package and unit-test it there.
