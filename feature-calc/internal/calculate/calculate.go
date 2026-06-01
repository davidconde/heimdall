// Package calculate orchestrates indicator computation over an
// ExtendedBar Parquet file and writes the original columns plus the
// per-indicator output columns to a new Parquet file.
package calculate

import (
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/parquet-go/parquet-go"
	"github.com/parquet-go/parquet-go/compress"
	"github.com/parquet-go/parquet-go/compress/gzip"
	"github.com/parquet-go/parquet-go/compress/snappy"
	"github.com/parquet-go/parquet-go/compress/uncompressed"
	"github.com/parquet-go/parquet-go/compress/zstd"

	"github.com/dcm/heimdall/feature-calc/internal/extbar"
	"github.com/dcm/heimdall/feature-calc/internal/indicator"
)

// Tuning constants mirror parquet-proc/internal/convert/folder.go.
const (
	readBatchSize = 8192
	flushEvery    = 50_000
)

// Options control output formatting and progress reporting.
type Options struct {
	Compression string                            // zstd|snappy|gzip|none (default zstd)
	OnProgress  func(rowsRead, rowsWritten int64) // optional, after each flush
	OnFlush     func(rowGroup, rows int)          // optional, per row group
}

// Result summarises a single Run.
type Result struct {
	InputRows  int64
	OutputRows int64
	RowGroups  int
	Tickers    int
	Algos      []string
	Elapsed    time.Duration
}

// Run reads an ExtendedBar parquet file, applies each requested
// indicator per ticker, and writes the result to outputPath.
func Run(inputPath, outputPath string, algos []string, opts Options) (Result, error) {
	start := time.Now()

	if len(algos) == 0 {
		return Result{}, fmt.Errorf("at least one algo required")
	}
	indicators, err := resolveIndicators(algos)
	if err != nil {
		return Result{}, err
	}

	bars, err := readBars(inputPath)
	if err != nil {
		return Result{}, fmt.Errorf("read input: %w", err)
	}

	buckets := bucketByTicker(bars)
	featureCols, err := computeFeatures(bars, buckets, indicators)
	if err != nil {
		return Result{}, err
	}

	codec, err := codecFor(opts.Compression)
	if err != nil {
		return Result{}, err
	}

	colNames := sortedKeys(featureCols)
	schema, err := buildSchema(colNames)
	if err != nil {
		return Result{}, err
	}

	rowGroups, outputRows, err := writeOutput(outputPath, schema, codec, bars, featureCols, opts)
	if err != nil {
		return Result{}, err
	}

	return Result{
		InputRows:  int64(len(bars)),
		OutputRows: outputRows,
		RowGroups:  rowGroups,
		Tickers:    len(buckets),
		Algos:      algos,
		Elapsed:    time.Since(start),
	}, nil
}

type algoEntry struct {
	name string
	ind  indicator.Indicator
}

func resolveIndicators(algos []string) ([]algoEntry, error) {
	out := make([]algoEntry, 0, len(algos))
	for _, name := range algos {
		f, ok := indicator.Get(name)
		if !ok {
			return nil, fmt.Errorf("unknown algo %q (registered: %v)", name, indicator.Names())
		}
		ind, err := f()
		if err != nil {
			return nil, fmt.Errorf("instantiate %q: %w", name, err)
		}
		out = append(out, algoEntry{name: name, ind: ind})
	}
	return out, nil
}

func readBars(path string) ([]extbar.ExtendedBar, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := parquet.NewGenericReader[extbar.ExtendedBar](f)
	defer reader.Close()

	var all []extbar.ExtendedBar
	buf := make([]extbar.ExtendedBar, readBatchSize)
	for {
		n, err := reader.Read(buf)
		all = append(all, buf[:n]...)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return all, nil
}

type rowRef struct {
	bar extbar.ExtendedBar
	idx int // index in the flat input slice (preserved across bucketing)
}

func bucketByTicker(bars []extbar.ExtendedBar) map[string][]rowRef {
	buckets := map[string][]rowRef{}
	for i, b := range bars {
		buckets[b.Ticker] = append(buckets[b.Ticker], rowRef{bar: b, idx: i})
	}
	// Defensive time-order: extend output is already ordered per ticker,
	// but the indicator math correctness boundary is here.
	for t, rows := range buckets {
		sort.SliceStable(rows, func(i, j int) bool {
			return rows[i].bar.WindowStart < rows[j].bar.WindowStart
		})
		buckets[t] = rows
	}
	return buckets
}

// computeFeatures returns a map from output-column-name to a length-N
// slice (N = len(bars)) of values aligned to the original input order.
func computeFeatures(bars []extbar.ExtendedBar, buckets map[string][]rowRef, indicators []algoEntry) (map[string][]float64, error) {
	n := len(bars)
	out := map[string][]float64{}
	for ticker, rows := range buckets {
		closes := make([]float64, len(rows))
		for i, r := range rows {
			closes[i] = r.bar.Close
		}
		params := []indicator.IndicatorParameter{
			indicator.FloatSeriesParameter{ParamName: "closes", Series: closes},
		}
		for _, e := range indicators {
			res, err := e.ind.Run(params)
			if err != nil {
				return nil, fmt.Errorf("algo %q on ticker %q: %w", e.name, ticker, err)
			}
			for _, col := range res.Columns() {
				if len(col.Values) != len(rows) {
					return nil, fmt.Errorf("algo %q column %q: returned %d values for %d-row ticker %q",
						e.name, col.Name, len(col.Values), len(rows), ticker)
				}
				dst, ok := out[col.Name]
				if !ok {
					dst = make([]float64, n)
					for i := range dst {
						dst[i] = math.NaN()
					}
					out[col.Name] = dst
				}
				for i, v := range col.Values {
					dst[rows[i].idx] = v
				}
			}
		}
	}
	return out, nil
}

func sortedKeys(m map[string][]float64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func codecFor(name string) (compress.Codec, error) {
	switch strings.ToLower(name) {
	case "", "zstd":
		return &zstd.Codec{}, nil
	case "snappy":
		return &snappy.Codec{}, nil
	case "gzip":
		return &gzip.Codec{}, nil
	case "none", "uncompressed":
		return &uncompressed.Codec{}, nil
	default:
		return nil, fmt.Errorf("unknown compression %q (want zstd|snappy|gzip|none)", name)
	}
}

func writeOutput(path string, schema *parquet.Schema, codec compress.Codec, bars []extbar.ExtendedBar, featureCols map[string][]float64, opts Options) (rowGroups int, outputRows int64, err error) {
	out, err := os.Create(path)
	if err != nil {
		return 0, 0, fmt.Errorf("create output: %w", err)
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()

	writer := parquet.NewWriter(out, schema, parquet.Compression(codec))

	cols := schema.Columns()
	columnOrder := make([]string, len(cols))
	for i, c := range cols {
		columnOrder[i] = c[0]
	}

	rowBuf := make([]parquet.Row, 0, flushEvery)
	flush := func(force bool) error {
		if len(rowBuf) == 0 {
			return nil
		}
		if !force && len(rowBuf) < flushEvery {
			return nil
		}
		if _, werr := writer.WriteRows(rowBuf); werr != nil {
			return fmt.Errorf("write rows: %w", werr)
		}
		outputRows += int64(len(rowBuf))
		flushed := len(rowBuf)
		rowBuf = rowBuf[:0]
		if ferr := writer.Flush(); ferr != nil {
			return fmt.Errorf("flush: %w", ferr)
		}
		rowGroups++
		if opts.OnFlush != nil {
			opts.OnFlush(rowGroups, flushed)
		}
		if opts.OnProgress != nil {
			opts.OnProgress(int64(len(bars)), outputRows)
		}
		return nil
	}

	for i, bar := range bars {
		rowBuf = append(rowBuf, buildRow(bar, columnOrder, featureCols, i))
		if err := flush(false); err != nil {
			return 0, 0, err
		}
	}
	if err := flush(true); err != nil {
		return 0, 0, err
	}
	if cerr := writer.Close(); cerr != nil {
		return 0, 0, fmt.Errorf("close writer: %w", cerr)
	}
	return rowGroups, outputRows, nil
}

func buildRow(bar extbar.ExtendedBar, columnOrder []string, features map[string][]float64, rowIdx int) parquet.Row {
	row := make(parquet.Row, len(columnOrder))
	for i, col := range columnOrder {
		row[i] = extbarOrFeatureValue(bar, col, features, rowIdx).Level(0, 0, i)
	}
	return row
}

func extbarOrFeatureValue(bar extbar.ExtendedBar, col string, features map[string][]float64, rowIdx int) parquet.Value {
	switch col {
	case "window_start":
		return parquet.Int64Value(bar.WindowStart)
	case "ticker":
		return parquet.ByteArrayValue([]byte(bar.Ticker))
	case "name":
		return parquet.ByteArrayValue([]byte(bar.Name))
	case "volume":
		return parquet.Int64Value(bar.Volume)
	case "open":
		return parquet.DoubleValue(bar.Open)
	case "close":
		return parquet.DoubleValue(bar.Close)
	case "high":
		return parquet.DoubleValue(bar.High)
	case "low":
		return parquet.DoubleValue(bar.Low)
	case "transactions":
		return parquet.Int64Value(bar.Transactions)
	case "cik":
		return parquet.ByteArrayValue([]byte(bar.CIK))
	case "composite_figi":
		return parquet.ByteArrayValue([]byte(bar.CompositeFIGI))
	case "share_class_figi":
		return parquet.ByteArrayValue([]byte(bar.ShareClassFIGI))
	case "market_cap":
		return parquet.DoubleValue(bar.MarketCap)
	case "ff_cat":
		return parquet.ByteArrayValue([]byte(bar.FFCat))
	case "ff_subcat":
		return parquet.ByteArrayValue([]byte(bar.FFSubcat))
	}
	v := math.NaN()
	if vals, ok := features[col]; ok {
		v = vals[rowIdx]
	}
	return parquet.DoubleValue(v)
}
