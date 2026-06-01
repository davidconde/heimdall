package calculate

import (
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/parquet-go/parquet-go"

	"github.com/dcm/heimdall/feature-calc/internal/extbar"
	_ "github.com/dcm/heimdall/feature-calc/internal/indicator/builtin"
)

func writeBarsParquet(t *testing.T, path string, bars []extbar.ExtendedBar) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	defer f.Close()
	w := parquet.NewGenericWriter[extbar.ExtendedBar](f)
	if _, err := w.Write(bars); err != nil {
		t.Fatalf("write parquet: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
}

type readBack struct {
	cols    []string
	tickers []string
	bbMid   []float64
}

func readBack_(t *testing.T, path string) readBack {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open output: %v", err)
	}
	defer f.Close()

	r := parquet.NewReader(f)
	defer r.Close()

	cols := r.Schema().Columns()
	colNames := make([]string, len(cols))
	for i, c := range cols {
		colNames[i] = c[0]
	}
	tickerIdx := -1
	bbMidIdx := -1
	for i, n := range colNames {
		switch n {
		case "ticker":
			tickerIdx = i
		case "bb_middle":
			bbMidIdx = i
		}
	}

	n := r.NumRows()
	rows := make([]parquet.Row, n)
	for i := range rows {
		rows[i] = make(parquet.Row, len(colNames))
	}
	read, err := r.ReadRows(rows)
	if err != nil && err.Error() != "EOF" {
		t.Fatalf("read rows: %v", err)
	}
	rows = rows[:read]

	rb := readBack{cols: colNames}
	for _, row := range rows {
		if tickerIdx >= 0 {
			rb.tickers = append(rb.tickers, string(row[tickerIdx].ByteArray()))
		}
		if bbMidIdx >= 0 {
			rb.bbMid = append(rb.bbMid, row[bbMidIdx].Double())
		}
	}
	return rb
}

func TestRun_RejectsEmptyAlgos(t *testing.T) {
	_, err := Run("/x", "/y", nil, Options{})
	if err == nil || !strings.Contains(err.Error(), "algo") {
		t.Fatalf("want empty-algo error, got %v", err)
	}
}

func TestRun_RejectsUnknownAlgo(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.parquet")
	writeBarsParquet(t, in, []extbar.ExtendedBar{{Ticker: "X", Close: 1}})

	_, err := Run(in, filepath.Join(dir, "out.parquet"), []string{"not-a-real-algo"}, Options{})
	if err == nil || !strings.Contains(err.Error(), "unknown algo") {
		t.Fatalf("want unknown-algo error, got %v", err)
	}
}

func TestRun_RejectsBadCompression(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.parquet")
	writeBarsParquet(t, in, []extbar.ExtendedBar{{Ticker: "X", Close: 1}})

	_, err := Run(in, filepath.Join(dir, "out.parquet"), []string{"rsi"}, Options{Compression: "lz5"})
	if err == nil || !strings.Contains(err.Error(), "unknown compression") {
		t.Fatalf("want compression error, got %v", err)
	}
}

func TestRun_PreservesInputOrderAcrossTickers(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.parquet")
	// Interleave two tickers so the orchestrator must reassemble in the
	// original row order (not in ticker-bucket order).
	bars := []extbar.ExtendedBar{
		{WindowStart: 1, Ticker: "AAPL", Close: 100},
		{WindowStart: 1, Ticker: "MSFT", Close: 50},
		{WindowStart: 2, Ticker: "AAPL", Close: 101},
		{WindowStart: 2, Ticker: "MSFT", Close: 51},
		{WindowStart: 3, Ticker: "AAPL", Close: 102},
		{WindowStart: 3, Ticker: "MSFT", Close: 52},
	}
	writeBarsParquet(t, in, bars)

	out := filepath.Join(dir, "out.parquet")
	res, err := Run(in, out, []string{"rsi"}, Options{Compression: "snappy"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.InputRows != 6 || res.OutputRows != 6 {
		t.Errorf("rows: in=%d out=%d, want 6/6", res.InputRows, res.OutputRows)
	}
	if res.Tickers != 2 {
		t.Errorf("tickers = %d, want 2", res.Tickers)
	}

	rb := readBack_(t, out)
	wantTickers := []string{"AAPL", "MSFT", "AAPL", "MSFT", "AAPL", "MSFT"}
	if !sliceStrEq(rb.tickers, wantTickers) {
		t.Errorf("ticker order = %v, want %v", rb.tickers, wantTickers)
	}
}

func TestRun_SchemaIncludesIndicatorColumns(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.parquet")

	bars := make([]extbar.ExtendedBar, 25)
	for i := range bars {
		bars[i] = extbar.ExtendedBar{WindowStart: int64(i), Ticker: "FOO", Close: 100}
	}
	writeBarsParquet(t, in, bars)

	out := filepath.Join(dir, "out.parquet")
	if _, err := Run(in, out, []string{"rsi", "bollinger"}, Options{}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	rb := readBack_(t, out)
	wantAll := []string{
		"window_start", "ticker", "name", "volume", "open", "close",
		"high", "low", "transactions", "cik", "composite_figi",
		"share_class_figi", "market_cap", "ff_cat", "ff_subcat",
		"rsi_14", "bb_upper", "bb_middle", "bb_lower",
	}
	have := map[string]bool{}
	for _, n := range rb.cols {
		have[n] = true
	}
	for _, n := range wantAll {
		if !have[n] {
			t.Errorf("missing column %q (have=%v)", n, sorted(rb.cols))
		}
	}
}

func TestRun_BollingerOnConstantSeries(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.parquet")

	// 25 constant-close bars → bb_middle is NaN for the first 19 rows
	// (warm-up < period=20) and exactly 100 from row 19 onward.
	bars := make([]extbar.ExtendedBar, 25)
	for i := range bars {
		bars[i] = extbar.ExtendedBar{
			WindowStart: int64(i),
			Ticker:      "FOO",
			Close:       100,
		}
	}
	writeBarsParquet(t, in, bars)

	out := filepath.Join(dir, "out.parquet")
	if _, err := Run(in, out, []string{"bollinger"}, Options{Compression: "none"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	rb := readBack_(t, out)
	if len(rb.bbMid) != 25 {
		t.Fatalf("bb_middle length = %d, want 25", len(rb.bbMid))
	}
	for i := 0; i < 19; i++ {
		if !math.IsNaN(rb.bbMid[i]) {
			t.Errorf("bb_middle[%d] = %v, want NaN", i, rb.bbMid[i])
		}
	}
	for i := 19; i < 25; i++ {
		if rb.bbMid[i] != 100 {
			t.Errorf("bb_middle[%d] = %v, want 100", i, rb.bbMid[i])
		}
	}
}

func TestRun_OnFlushCallbackInvoked(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.parquet")
	bars := []extbar.ExtendedBar{
		{WindowStart: 1, Ticker: "FOO", Close: 1},
		{WindowStart: 2, Ticker: "FOO", Close: 2},
	}
	writeBarsParquet(t, in, bars)

	var flushCalls int
	res, err := Run(in, filepath.Join(dir, "out.parquet"), []string{"rsi"}, Options{
		OnFlush: func(rowGroup, rows int) { flushCalls++ },
	})
	if err != nil {
		t.Fatal(err)
	}
	if flushCalls != 1 {
		t.Errorf("OnFlush called %d times, want 1", flushCalls)
	}
	if res.RowGroups != 1 {
		t.Errorf("RowGroups = %d, want 1", res.RowGroups)
	}
}

func sliceStrEq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sorted(s []string) []string {
	c := make([]string, len(s))
	copy(c, s)
	sort.Strings(c)
	return c
}
