package convert

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/parquet-go/parquet-go"
)

func writeBarsParquet(t *testing.T, path string, bars []Bar) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	defer f.Close()
	w := parquet.NewGenericWriter[Bar](f)
	if len(bars) > 0 {
		if _, err := w.Write(bars); err != nil {
			t.Fatalf("write bars: %v", err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
}

func readExtendedBars(t *testing.T, path string) []ExtendedBar {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	r := parquet.NewGenericReader[ExtendedBar](f)
	defer r.Close()

	var all []ExtendedBar
	buf := make([]ExtendedBar, 64)
	for {
		n, err := r.Read(buf)
		all = append(all, buf[:n]...)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("read: %v", err)
		}
	}
	return all
}

func writeStocksTSV(t *testing.T, dir string, tickers []string) string {
	t.Helper()
	lines := []string{goodHeader()}
	for _, tk := range tickers {
		lines = append(lines, goodRow(tk))
	}
	return writeTSVFile(t, dir, "stocks.tsv", lines)
}

func TestExtend_HappyPath(t *testing.T) {
	dir := t.TempDir()
	stocksPath := writeStocksTSV(t, dir, []string{"AAPL", "MSFT"})

	inputPath := filepath.Join(dir, "input.parquet")
	bars := []Bar{
		{Ticker: "AAPL", WindowStart: 1000, Volume: 100, Open: 1, Close: 2, High: 3, Low: 0.5, Transactions: 10},
		{Ticker: "MSFT", WindowStart: 2000, Volume: 200, Open: 10, Close: 20, High: 30, Low: 5, Transactions: 20},
		{Ticker: "AAPL", WindowStart: 3000, Volume: 300, Open: 4, Close: 5, High: 6, Low: 3, Transactions: 30},
		{Ticker: "NOPE", WindowStart: 4000, Volume: 400, Open: 7, Close: 8, High: 9, Low: 6, Transactions: 40},
	}
	writeBarsParquet(t, inputPath, bars)

	outputPath := filepath.Join(dir, "out.parquet")
	res, err := Extend(inputPath, outputPath, stocksPath, ExtendOptions{})
	if err != nil {
		t.Fatalf("Extend: %v", err)
	}
	if res.InputRows != 4 {
		t.Errorf("InputRows = %d, want 4", res.InputRows)
	}
	if res.OutputRows != 3 {
		t.Errorf("OutputRows = %d, want 3", res.OutputRows)
	}
	if res.DroppedRows != 1 {
		t.Errorf("DroppedRows = %d, want 1", res.DroppedRows)
	}
	if res.Tickers != 2 {
		t.Errorf("Tickers = %d, want 2", res.Tickers)
	}
	if res.RowGroups != 1 {
		t.Errorf("RowGroups = %d, want 1", res.RowGroups)
	}

	got := readExtendedBars(t, outputPath)
	if len(got) != 3 {
		t.Fatalf("got %d output rows, want 3", len(got))
	}

	byKey := make(map[string]ExtendedBar)
	for _, b := range got {
		byKey[b.Ticker+":"+strconv.FormatInt(b.WindowStart, 10)] = b
	}

	aapl1, ok := byKey["AAPL:1000"]
	if !ok {
		t.Fatal("missing AAPL@1000")
	}
	if aapl1.Name != "AAPL Corp" {
		t.Errorf("AAPL@1000 Name = %q, want %q", aapl1.Name, "AAPL Corp")
	}
	if aapl1.CIK != "123456" {
		t.Errorf("AAPL@1000 CIK = %q, want %q", aapl1.CIK, "123456")
	}
	if aapl1.FFCat != "Insurance" {
		t.Errorf("AAPL@1000 FFCat = %q, want %q", aapl1.FFCat, "Insurance")
	}
	if aapl1.MarketCap != 1000000.5 {
		t.Errorf("AAPL@1000 MarketCap = %v, want 1000000.5", aapl1.MarketCap)
	}
	if aapl1.Volume != 100 || aapl1.Open != 1 || aapl1.Close != 2 || aapl1.High != 3 || aapl1.Low != 0.5 || aapl1.Transactions != 10 {
		t.Errorf("AAPL@1000 OHLC fields mismatch: %+v", aapl1)
	}
	if _, ok := byKey["MSFT:2000"]; !ok {
		t.Error("missing MSFT@2000")
	}
	if _, ok := byKey["AAPL:3000"]; !ok {
		t.Error("missing AAPL@3000")
	}
	for _, b := range got {
		if b.Ticker == "NOPE" {
			t.Error("NOPE should have been dropped")
		}
	}
}

func TestExtend_EmptyInput(t *testing.T) {
	dir := t.TempDir()
	stocksPath := writeStocksTSV(t, dir, []string{"AAPL"})
	inputPath := filepath.Join(dir, "input.parquet")
	writeBarsParquet(t, inputPath, nil)

	outputPath := filepath.Join(dir, "out.parquet")
	res, err := Extend(inputPath, outputPath, stocksPath, ExtendOptions{})
	if err != nil {
		t.Fatalf("Extend: %v", err)
	}
	if res.InputRows != 0 || res.OutputRows != 0 || res.DroppedRows != 0 {
		t.Errorf("want all zero counts, got %+v", res)
	}
	got := readExtendedBars(t, outputPath)
	if len(got) != 0 {
		t.Errorf("want 0 output rows, got %d", len(got))
	}
}

func TestExtend_AllDropped(t *testing.T) {
	dir := t.TempDir()
	stocksPath := writeStocksTSV(t, dir, []string{"AAPL"})
	inputPath := filepath.Join(dir, "input.parquet")
	bars := []Bar{
		{Ticker: "ZZZZ", WindowStart: 1, Volume: 1, Open: 1, Close: 1, High: 1, Low: 1, Transactions: 1},
		{Ticker: "YYYY", WindowStart: 2, Volume: 1, Open: 1, Close: 1, High: 1, Low: 1, Transactions: 1},
	}
	writeBarsParquet(t, inputPath, bars)

	outputPath := filepath.Join(dir, "out.parquet")
	res, err := Extend(inputPath, outputPath, stocksPath, ExtendOptions{})
	if err != nil {
		t.Fatalf("Extend: %v", err)
	}
	if res.InputRows != 2 || res.OutputRows != 0 || res.DroppedRows != 2 || res.Tickers != 0 {
		t.Errorf("want InputRows=2 OutputRows=0 DroppedRows=2 Tickers=0, got %+v", res)
	}
	got := readExtendedBars(t, outputPath)
	if len(got) != 0 {
		t.Errorf("want 0 output rows, got %d", len(got))
	}
}

func TestExtend_BadCompression(t *testing.T) {
	dir := t.TempDir()
	stocksPath := writeStocksTSV(t, dir, []string{"AAPL"})
	inputPath := filepath.Join(dir, "input.parquet")
	writeBarsParquet(t, inputPath, nil)

	_, err := Extend(inputPath, filepath.Join(dir, "out.parquet"), stocksPath, ExtendOptions{
		Compression: "lzma-xyz",
	})
	if err == nil {
		t.Fatal("want error for unknown compression, got nil")
	}
	if !strings.Contains(err.Error(), "unknown compression") {
		t.Errorf("err = %v, want it to mention unknown compression", err)
	}
}

func TestExtend_MissingStockDB(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.parquet")
	writeBarsParquet(t, inputPath, nil)

	_, err := Extend(inputPath, filepath.Join(dir, "out.parquet"),
		filepath.Join(dir, "missing.tsv"), ExtendOptions{})
	if err == nil {
		t.Fatal("want error for missing stock-db, got nil")
	}
	if !strings.Contains(err.Error(), "load stocks") {
		t.Errorf("err = %v, want it to wrap with 'load stocks'", err)
	}
}
