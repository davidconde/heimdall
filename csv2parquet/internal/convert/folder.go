package convert

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/parquet-go/parquet-go"
	"github.com/parquet-go/parquet-go/compress"
	"github.com/parquet-go/parquet-go/compress/gzip"
	"github.com/parquet-go/parquet-go/compress/snappy"
	"github.com/parquet-go/parquet-go/compress/uncompressed"
	"github.com/parquet-go/parquet-go/compress/zstd"
)

const flushEvery = 50_000

type Options struct {
	Compression       string
	FlushEveryNFiles  int
	OnFileStart       func(idx, total int, name string)
	OnFileDone        func(idx, total int, name string, rows int64, elapsed time.Duration)
	OnRowGroupFlushed func(rowGroup int, filesIn int)
}

type Result struct {
	Rows      int64
	Files     int
	RowGroups int
	Elapsed   time.Duration
}

func CodecFor(name string) (compress.Codec, error) {
	switch strings.ToLower(name) {
	case "zstd", "":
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

func ConvertFolder(inputDir, outputPath string, opts Options) (Result, error) {
	start := time.Now()

	files, err := listCSVs(inputDir)
	if err != nil {
		return Result{}, err
	}
	if len(files) == 0 {
		return Result{}, fmt.Errorf("no .csv files found in %s", inputDir)
	}

	codec, err := CodecFor(opts.Compression)
	if err != nil {
		return Result{}, err
	}

	out, err := os.Create(outputPath)
	if err != nil {
		return Result{}, fmt.Errorf("create output: %w", err)
	}
	defer out.Close()

	writer := parquet.NewGenericWriter[Bar](out, parquet.Compression(codec))

	var total int64
	buf := make([]Bar, 0, flushEvery)

	flush := func() error {
		if len(buf) == 0 {
			return nil
		}
		n, err := writer.Write(buf)
		if err != nil {
			return err
		}
		total += int64(n)
		buf = buf[:0]
		return nil
	}

	flushEveryFiles := opts.FlushEveryNFiles
	if flushEveryFiles <= 0 {
		flushEveryFiles = 5
	}

	var rowGroups, filesSinceFlush int
	for i, path := range files {
		name := filepath.Base(path)
		if opts.OnFileStart != nil {
			opts.OnFileStart(i+1, len(files), name)
		}
		fileStart := time.Now()
		n, err := streamCSV(path, &buf, flush)
		if err != nil {
			return Result{}, fmt.Errorf("%s: %w", name, err)
		}
		if opts.OnFileDone != nil {
			opts.OnFileDone(i+1, len(files), name, n, time.Since(fileStart))
		}
		filesSinceFlush++
		if filesSinceFlush >= flushEveryFiles {
			if err := flush(); err != nil {
				return Result{}, fmt.Errorf("flush rows: %w", err)
			}
			if err := writer.Flush(); err != nil {
				return Result{}, fmt.Errorf("flush row group: %w", err)
			}
			rowGroups++
			if opts.OnRowGroupFlushed != nil {
				opts.OnRowGroupFlushed(rowGroups, filesSinceFlush)
			}
			filesSinceFlush = 0
		}
	}
	if err := flush(); err != nil {
		return Result{}, fmt.Errorf("final flush: %w", err)
	}
	if filesSinceFlush > 0 {
		if err := writer.Flush(); err != nil {
			return Result{}, fmt.Errorf("flush final row group: %w", err)
		}
		rowGroups++
		if opts.OnRowGroupFlushed != nil {
			opts.OnRowGroupFlushed(rowGroups, filesSinceFlush)
		}
	}
	if err := writer.Close(); err != nil {
		return Result{}, fmt.Errorf("close parquet writer: %w", err)
	}

	return Result{Rows: total, Files: len(files), RowGroups: rowGroups, Elapsed: time.Since(start)}, nil
}

func listCSVs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read dir: %w", err)
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.EqualFold(filepath.Ext(e.Name()), ".csv") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files)
	return files, nil
}

func streamCSV(path string, buf *[]Bar, flush func() error) (int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	reader := csv.NewReader(bufio.NewReaderSize(f, 1<<20))
	reader.FieldsPerRecord = len(ExpectedHeader)
	reader.ReuseRecord = true

	header, err := reader.Read()
	if err != nil {
		return 0, fmt.Errorf("read header: %w", err)
	}
	for i, want := range ExpectedHeader {
		if i >= len(header) || header[i] != want {
			return 0, fmt.Errorf("unexpected header: got %v, want %v", header, ExpectedHeader)
		}
	}

	var rows int64
	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return rows, fmt.Errorf("row %d: %w", rows+1, err)
		}
		bar, err := parseRow(rec)
		if err != nil {
			return rows, fmt.Errorf("row %d: %w", rows+1, err)
		}
		*buf = append(*buf, bar)
		rows++
		if len(*buf) >= flushEvery {
			if err := flush(); err != nil {
				return rows, err
			}
		}
	}
	return rows, nil
}

func parseRow(rec []string) (Bar, error) {
	volume, err := strconv.ParseInt(rec[1], 10, 64)
	if err != nil {
		return Bar{}, fmt.Errorf("volume: %w", err)
	}
	open, err := strconv.ParseFloat(rec[2], 64)
	if err != nil {
		return Bar{}, fmt.Errorf("open: %w", err)
	}
	closePrice, err := strconv.ParseFloat(rec[3], 64)
	if err != nil {
		return Bar{}, fmt.Errorf("close: %w", err)
	}
	high, err := strconv.ParseFloat(rec[4], 64)
	if err != nil {
		return Bar{}, fmt.Errorf("high: %w", err)
	}
	low, err := strconv.ParseFloat(rec[5], 64)
	if err != nil {
		return Bar{}, fmt.Errorf("low: %w", err)
	}
	windowStart, err := strconv.ParseInt(rec[6], 10, 64)
	if err != nil {
		return Bar{}, fmt.Errorf("window_start: %w", err)
	}
	transactions, err := strconv.ParseInt(rec[7], 10, 64)
	if err != nil {
		return Bar{}, fmt.Errorf("transactions: %w", err)
	}
	return Bar{
		Ticker:       rec[0],
		Volume:       volume,
		Open:         open,
		Close:        closePrice,
		High:         high,
		Low:          low,
		WindowStart:  windowStart,
		Transactions: transactions,
	}, nil
}
