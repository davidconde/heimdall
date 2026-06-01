# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working in the `parquet-proc` Go module.

## Commands

All commands run from `parquet-proc/`. The project uses [`just`](https://github.com/casey/just); see `justfile`.

- `just build` — `go build -o bin/parquet-proc .`
- `just build-windows` — cross-compile to `bin/parquet-proc.exe`
- `just run -- <args>` — build then run; e.g. `just run convert-folder ../sample`
- `just test` — `go test ./...`
- Single test: `go test ./internal/convert -run TestName -v`
- `just fmt` / `just vet` / `just tidy` / `just install` / `just clean`

## CLI surface (`parquet-proc`)

Three subcommands defined under `parquet-proc/cmd/`, each a thin Cobra wrapper around an `internal/convert` entry point:

1. `convert-folder <input-folder>` — concatenate all `.csv` bar files in a folder into one Parquet file. Default output: `<folder>.parquet`. Row groups are flushed every N input files (`--flush-every-files`, default 5) to bound memory.
2. `aggregate <input.parquet> <timespan>` — re-bucket bars to a coarser timespan. Valid timespans live in `convert.BucketDurations` (`1m|5m|15m|1h|4h|1d`). Output: `<input-dir>/<timespan>_data.parquet`.
3. `extend <input.parquet>` — left-join bars against a stock-metadata TSV (`--stock-db`, default `/store/final_stock_db.tsv`) on `ticker`, producing the wider `ExtendedBar` schema. Output defaults to `<input>_extended.parquet`. **Bars whose ticker is not in the TSV are silently dropped.**

Default compression for every command is `zstd`; override with `--compression zstd|snappy|gzip|none` (`convert.CodecFor`).

## Architecture notes worth knowing up front

- **Schemas live in `internal/convert/`.** `Bar` (bar.go) is the canonical bar row used for both reading the CSV input and reading/writing intermediate Parquet. `ExtendedBar` (extended_bar.go) is the post-join schema. `Stock` (stock.go) is the TSV row. Field tags drive the parquet-go schema — `WindowStart` is `timestamp(nanosecond:utc)`, so all times in the pipeline are int64 nanoseconds since the Unix epoch.
- **Input CSV header is strict.** `streamCSV` in folder.go validates the header equals `ExpectedHeader` exactly; same for `StockHeader` in stock.go. If the input format changes, update both the slice and `parseRow` / `parseStockRow` together.
- **Aggregation is a streaming, watermark-driven hash-map.** `Aggregate` (aggregate.go) keeps a `map[bucketKey]*accumulator` of open buckets and flushes any bucket whose `Bucket + bucketNs <= watermark`, where the watermark is `latestSeenNs - safetyMargin` and safety margin is `max(bucketNs, 24h)`. A flush is triggered when `latestSeenNs - lastFlushNs >= flushWindow` (`--flush-window`, default 7 days). **This assumes the input is time-ordered at the row-group level** (which is what `convert-folder` produces). Arbitrarily-shuffled input can silently drop bars that arrive after their bucket's watermark has already been emitted. Each flush closes one Parquet row group.
- **Row-group boundaries are deliberate.** `convert-folder` flushes a row group every N files; `aggregate` and `extend` flush per logical batch. Row groups are the unit of downstream parallelism, so don't replace `writer.Flush()` calls with a single end-of-stream flush without thinking about reader-side impact.
- **`extend` loads the entire stock TSV into a `map[string]Stock` in memory.** Fine for the current stock universe; revisit if the TSV grows.
- **Progress and flush callbacks are part of the API.** All three `convert.*Options` structs expose `OnProgress` / `OnFlush` / `OnFileStart` / `OnFileDone`; the CLI uses them for stderr logging. Library callers can ignore them.
