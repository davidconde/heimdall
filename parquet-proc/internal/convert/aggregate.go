package convert

import (
	"fmt"
	"io"
	"os"
	"sort"
	"time"

	"github.com/parquet-go/parquet-go"
)

var BucketDurations = map[string]time.Duration{
	"1m":  time.Minute,
	"5m":  5 * time.Minute,
	"15m": 15 * time.Minute,
	"1h":  time.Hour,
	"4h":  4 * time.Hour,
	"1d":  24 * time.Hour,
}

const (
	readBatchSize     = 8192
	defaultFlushWin   = 7 * 24 * time.Hour
	progressInterval  = 1_000_000
)

type AggregateOptions struct {
	Compression string
	FlushWindow time.Duration
	OnProgress  func(rowsRead int64, bucketsHeld int)
	OnFlush     func(rowGroup int, bucketsEmitted int, watermark time.Time)
}

type AggregateResult struct {
	InputRows  int64
	OutputRows int64
	RowGroups  int
	Tickers    int
	Elapsed    time.Duration
}

type bucketKey struct {
	Ticker string
	Bucket int64
}

type accumulator struct {
	Open, High, Low, Close float64
	Volume, Transactions   int64
	OpenTime, CloseTime    int64
}

func newAccumulator(b Bar) *accumulator {
	return &accumulator{
		Open:         b.Open,
		High:         b.High,
		Low:          b.Low,
		Close:        b.Close,
		Volume:       b.Volume,
		Transactions: b.Transactions,
		OpenTime:     b.WindowStart,
		CloseTime:    b.WindowStart,
	}
}

func (a *accumulator) merge(b Bar) {
	if b.WindowStart < a.OpenTime {
		a.Open = b.Open
		a.OpenTime = b.WindowStart
	}
	if b.WindowStart > a.CloseTime {
		a.Close = b.Close
		a.CloseTime = b.WindowStart
	}
	if b.High > a.High {
		a.High = b.High
	}
	if b.Low < a.Low {
		a.Low = b.Low
	}
	a.Volume += b.Volume
	a.Transactions += b.Transactions
}

func Aggregate(inputPath, outputPath, timespan string, opts AggregateOptions) (AggregateResult, error) {
	start := time.Now()

	bucket, ok := BucketDurations[timespan]
	if !ok {
		return AggregateResult{}, fmt.Errorf("unknown timespan %q (want 1m|5m|15m|1h|4h|1d)", timespan)
	}
	bucketNs := bucket.Nanoseconds()

	flushWindow := opts.FlushWindow
	if flushWindow <= 0 {
		flushWindow = defaultFlushWin
	}
	flushWindowNs := flushWindow.Nanoseconds()

	safetyMarginNs := bucketNs
	if dayNs := (24 * time.Hour).Nanoseconds(); dayNs > safetyMarginNs {
		safetyMarginNs = dayNs
	}

	codec, err := CodecFor(opts.Compression)
	if err != nil {
		return AggregateResult{}, err
	}

	in, err := os.Open(inputPath)
	if err != nil {
		return AggregateResult{}, fmt.Errorf("open input: %w", err)
	}
	defer in.Close()
	reader := parquet.NewGenericReader[Bar](in)
	defer reader.Close()

	out, err := os.Create(outputPath)
	if err != nil {
		return AggregateResult{}, fmt.Errorf("create output: %w", err)
	}
	defer out.Close()
	writer := parquet.NewGenericWriter[Bar](out, parquet.Compression(codec))

	agg := make(map[bucketKey]*accumulator)
	tickers := make(map[string]struct{})

	var (
		latestSeenNs   int64
		lastFlushNs    int64
		inputRows      int64
		outputRows     int64
		rowGroups      int
		nextProgressAt int64 = progressInterval
	)

	flushBefore := func(watermarkNs int64, final bool) error {
		keys := make([]bucketKey, 0, len(agg))
		for k := range agg {
			if final || k.Bucket+bucketNs <= watermarkNs {
				keys = append(keys, k)
			}
		}
		if len(keys) == 0 {
			return nil
		}
		sort.Slice(keys, func(i, j int) bool {
			if keys[i].Bucket != keys[j].Bucket {
				return keys[i].Bucket < keys[j].Bucket
			}
			return keys[i].Ticker < keys[j].Ticker
		})
		buf := make([]Bar, 0, flushEvery)
		for _, k := range keys {
			a := agg[k]
			buf = append(buf, Bar{
				Ticker:       k.Ticker,
				Volume:       a.Volume,
				Open:         a.Open,
				Close:        a.Close,
				High:         a.High,
				Low:          a.Low,
				WindowStart:  k.Bucket,
				Transactions: a.Transactions,
			})
			delete(agg, k)
			if len(buf) >= flushEvery {
				if _, err := writer.Write(buf); err != nil {
					return err
				}
				buf = buf[:0]
			}
		}
		if len(buf) > 0 {
			if _, err := writer.Write(buf); err != nil {
				return err
			}
		}
		if err := writer.Flush(); err != nil {
			return err
		}
		rowGroups++
		outputRows += int64(len(keys))
		if opts.OnFlush != nil {
			opts.OnFlush(rowGroups, len(keys), time.Unix(0, watermarkNs).UTC())
		}
		return nil
	}

	buf := make([]Bar, readBatchSize)
	for {
		n, readErr := reader.Read(buf)
		for i := 0; i < n; i++ {
			b := buf[i]
			if b.WindowStart > latestSeenNs {
				latestSeenNs = b.WindowStart
			}
			tickers[b.Ticker] = struct{}{}
			k := bucketKey{Ticker: b.Ticker, Bucket: (b.WindowStart / bucketNs) * bucketNs}
			if a, exists := agg[k]; exists {
				a.merge(b)
			} else {
				agg[k] = newAccumulator(b)
			}
		}
		inputRows += int64(n)

		if opts.OnProgress != nil && inputRows >= nextProgressAt {
			opts.OnProgress(inputRows, len(agg))
			nextProgressAt = inputRows + progressInterval
		}

		if latestSeenNs-lastFlushNs >= flushWindowNs {
			if err := flushBefore(latestSeenNs-safetyMarginNs, false); err != nil {
				return AggregateResult{}, fmt.Errorf("flush: %w", err)
			}
			lastFlushNs = latestSeenNs
		}

		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return AggregateResult{}, fmt.Errorf("read: %w", readErr)
		}
	}

	if err := flushBefore(latestSeenNs, true); err != nil {
		return AggregateResult{}, fmt.Errorf("final flush: %w", err)
	}
	if err := writer.Close(); err != nil {
		return AggregateResult{}, fmt.Errorf("close writer: %w", err)
	}

	return AggregateResult{
		InputRows:  inputRows,
		OutputRows: outputRows,
		RowGroups:  rowGroups,
		Tickers:    len(tickers),
		Elapsed:    time.Since(start),
	}, nil
}
