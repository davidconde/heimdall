# ADR 0001 — feature-calc indicator architecture

- **Status:** Accepted
- **Date:** 2026-06-01
- **Scope:** `feature-calc/`

## Context

`feature-calc` needs to take a Parquet file in `ExtendedBar` shape (produced by
`parquet-proc`'s `extend` command) and emit a new Parquet file that contains the
original columns plus an arbitrary, user-selected set of technical indicators
(`--algo macd,rsi,bollinger,…`). The set of output columns is therefore *not*
known at compile time, and new indicators have to be addable without touching
the orchestrator.

## Decisions

### 1. Indicator interface

```go
type Indicator interface {
    Description() string
    Run(params []IndicatorParameter) (IndicatorResult, error)
}

type IndicatorParameter interface{ Name() string }
type IndicatorResult interface{ Columns() []ResultColumn }

type ResultColumn struct {
    Name   string
    Values []float64 // NaN where insufficient history
}
```

Parameters and results are name-keyed interfaces so each indicator can declare
its own inputs (`closes`, `period`, …) and outputs (`rsi_14`, `macd_line`,
`macd_signal`, `macd_hist`, `bb_upper`, `bb_middle`, `bb_lower`). Warm-up rows
emit `math.NaN()` rather than dropping rows so the output row count equals the
input row count and downstream joins stay trivial.

Indicators are registered in a process-wide registry (`indicator.Register`).
Built-ins (`rsi`, `macd`, `bollinger`) live in `internal/indicator/builtin` and
register themselves from `init()`; the CLI blank-imports that package.

### 2. Runtime Parquet schema

Output columns are not known at compile time, so the writer cannot use
`parquet.NewGenericWriter[T]` over a Go struct. Instead, the orchestrator
constructs the schema at runtime:

```go
g := parquet.Group{}
for _, f := range parquet.SchemaOf(extbar.ExtendedBar{}).Fields() {
    g[f.Name()] = f
}
for _, c := range indicatorColumns {
    g[c] = parquet.Leaf(parquet.DoubleType)
}
schema := parquet.NewSchema("FeatureBar", g)
writer := parquet.NewWriter(out, schema, parquet.Compression(codec))
writer.WriteRows([]parquet.Row{ … })
```

`parquet.Group` is `map[string]Node`, and `Group.Fields()` sorts the fields
alphabetically — so the on-disk column order is alphabetical, not the order in
which the indicators were requested. Downstream readers must project by
column name, not by position. (This is the standard pattern for Parquet
consumers, but it's worth flagging because every other Parquet writer in this
repo derives its column order from a Go-struct declaration.)

### 3. `ExtendedBar` duplication

`feature-calc/internal/extbar/ExtendedBar` is a verbatim copy of
`parquet-proc/internal/convert/extended_bar.go`. The two Go modules are kept
independent (no `replace` directive between them). `extbar_test.go` calls
`parquet.SchemaOf(ExtendedBar{}).Columns()` and asserts the exact column
names and physical types, so an upstream schema change in `parquet-proc`
breaks `feature-calc`'s build immediately.

**Sync rule.** Any change to `ExtendedBar` in `parquet-proc` MUST be mirrored
in `feature-calc/internal/extbar/extbar.go` in the same change set. The pin
test enforces the contract; this ADR is the human-facing reminder.

## Consequences

- New indicators only need a new file in `internal/indicator/builtin` plus a
  one-line `Register` call in `builtin.go`. No orchestrator change.
- Adding new parameter shapes (e.g. a `StringParameter`) requires a new type
  in `internal/indicator/params.go` plus a lookup helper. Existing indicators
  are unaffected.
- The runtime-schema approach is heavier than `NewGenericWriter[T]` (manual
  `parquet.Row` construction in `extbarOrFeatureValue`), but it is the only
  practical way to support an indicator-driven dynamic output schema with
  parquet-go v0.30.1.
- ExtendedBar duplication trades a single source of truth for module
  independence; the pin test makes drift loud rather than silent.

## Alternatives considered

- **`replace github.com/dcm/heimdall/parquet-proc => ../parquet-proc`.** Lets
  `feature-calc` import `convert.ExtendedBar` directly. Rejected to keep
  modules independent and to avoid coupling the two binaries' release
  cadences.
- **Struct codegen per indicator combination.** Generating a Go struct
  containing the full column set would let us keep `NewGenericWriter[T]`.
  Rejected as needless complexity given parquet-go already supports runtime
  schemas via `parquet.Group`.
