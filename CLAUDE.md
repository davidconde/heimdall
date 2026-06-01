# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Important rules

1. You must never commit without explicitly being told to do so.
2. Where possible, ensure you can reuse entities. Do not make similar classes that have the same semantic meaning. 
3. You must **always** ensure to keep track of decisions you make that alter the architecture. To do so, document it on the adrs folder for review. 
4. For all projects in this monorepo, you must ensure good test covcerage at all times (that is > 80% coverage). Test logic, not frameworks being used. 
5. When developing new features, follow red, green, refactor for your tests. Start with the test of what you want to achieve, make it green by implementing it and then go over the implementation to refactor it and ensure it's well done.
6. You must **never** skip the refactor part of TDD.

## Repository layout

This repo is a single-purpose toolchain for converting and reshaping OHLCV stock bar data.

- `parquet-proc/` — Go module (`github.com/dcm/heimdall/parquet-proc`, Go 1.26). Contains a Cobra CLI plus an `internal/convert` package that does all the real work.
- `sample/` — sample input data (one day of bar CSVs).
- `adrs/` — Folder used for adding any architiecturally significant decisions 

## Parquet-proc

Toolchain for converting and reshaping OHLCV stock bar data (CSV → Parquet, re-bucketing, joining against stock metadata). See `parquet-proc/CLAUDE.md` for commands, CLI surface, and architecture notes.

