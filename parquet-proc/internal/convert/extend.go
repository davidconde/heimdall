package convert

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/parquet-go/parquet-go"
)

type ExtendOptions struct {
	Compression string
	OnProgress  func(rowsRead, rowsKept, rowsDropped int64)
	OnFlush     func(rowGroup int, rows int)
}

type ExtendResult struct {
	InputRows   int64
	OutputRows  int64
	DroppedRows int64
	RowGroups   int
	Tickers     int
	Elapsed     time.Duration
}

func Extend(inputPath, outputPath, stocksPath string, opts ExtendOptions) (ExtendResult, error) {
	start := time.Now()

	codec, err := CodecFor(opts.Compression)
	if err != nil {
		return ExtendResult{}, err
	}

	stocks, err := LoadStocks(stocksPath)
	if err != nil {
		return ExtendResult{}, fmt.Errorf("load stocks: %w", err)
	}

	in, err := os.Open(inputPath)
	if err != nil {
		return ExtendResult{}, fmt.Errorf("open input: %w", err)
	}
	defer in.Close()
	reader := parquet.NewGenericReader[Bar](in)
	defer reader.Close()

	out, err := os.Create(outputPath)
	if err != nil {
		return ExtendResult{}, fmt.Errorf("create output: %w", err)
	}
	defer out.Close()
	writer := parquet.NewGenericWriter[ExtendedBar](out, parquet.Compression(codec))

	var (
		inputRows      int64
		outputRows     int64
		droppedRows    int64
		rowGroups      int
		nextProgressAt int64 = progressInterval
	)
	keptTickers := make(map[string]struct{})

	writeBuf := make([]ExtendedBar, 0, flushEvery)

	flushBuf := func() error {
		if len(writeBuf) == 0 {
			return nil
		}
		n, err := writer.Write(writeBuf)
		if err != nil {
			return err
		}
		outputRows += int64(n)
		written := len(writeBuf)
		writeBuf = writeBuf[:0]
		if err := writer.Flush(); err != nil {
			return err
		}
		rowGroups++
		if opts.OnFlush != nil {
			opts.OnFlush(rowGroups, written)
		}
		return nil
	}

	readBuf := make([]Bar, readBatchSize)
	for {
		n, readErr := reader.Read(readBuf)
		for i := 0; i < n; i++ {
			b := readBuf[i]
			s, ok := stocks[b.Ticker]
			if !ok {
				droppedRows++
				continue
			}
			keptTickers[b.Ticker] = struct{}{}
			writeBuf = append(writeBuf, ExtendedBar{
				WindowStart:    b.WindowStart,
				Ticker:         b.Ticker,
				Name:           s.Name,
				Volume:         b.Volume,
				Open:           b.Open,
				Close:          b.Close,
				High:           b.High,
				Low:            b.Low,
				Transactions:   b.Transactions,
				CIK:            s.CIK,
				CompositeFIGI:  s.CompositeFIGI,
				ShareClassFIGI: s.ShareClassFIGI,
				MarketCap:      s.MarketCap,
				FFCat:          s.FFCat,
				FFSubcat:       s.FFSubcat,
			})
			if len(writeBuf) >= flushEvery {
				if err := flushBuf(); err != nil {
					return ExtendResult{}, fmt.Errorf("flush: %w", err)
				}
			}
		}
		inputRows += int64(n)

		if opts.OnProgress != nil && inputRows >= nextProgressAt {
			opts.OnProgress(inputRows, outputRows+int64(len(writeBuf)), droppedRows)
			nextProgressAt = inputRows + progressInterval
		}

		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return ExtendResult{}, fmt.Errorf("read: %w", readErr)
		}
	}

	if err := flushBuf(); err != nil {
		return ExtendResult{}, fmt.Errorf("final flush: %w", err)
	}
	if err := writer.Close(); err != nil {
		return ExtendResult{}, fmt.Errorf("close writer: %w", err)
	}

	return ExtendResult{
		InputRows:   inputRows,
		OutputRows:  outputRows,
		DroppedRows: droppedRows,
		RowGroups:   rowGroups,
		Tickers:     len(keptTickers),
		Elapsed:     time.Since(start),
	}, nil
}
