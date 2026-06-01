package convert

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTSVFile(t *testing.T, dir, name string, lines []string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func goodHeader() string {
	return strings.Join(StockHeader, "\t")
}

func goodRow(ticker string) string {
	return strings.Join([]string{
		ticker,
		ticker + " Corp",
		"Description for " + ticker,
		"stocks",
		"XNAS",
		"123456",
		"BBG000AAA000",
		"BBG001BBB111",
		"1000000.5",
		"6311",
		"LIFE INSURANCE",
		"100",
		"50000",
		"50000",
		"Insurance",
		"Life insurance",
	}, "\t")
}

func TestLoadStocks_HappyPath(t *testing.T) {
	dir := t.TempDir()
	path := writeTSVFile(t, dir, "stocks.tsv", []string{
		goodHeader(),
		goodRow("AAPL"),
		goodRow("MSFT"),
	})

	stocks, err := LoadStocks(path)
	if err != nil {
		t.Fatalf("LoadStocks: %v", err)
	}
	if len(stocks) != 2 {
		t.Fatalf("want 2 stocks, got %d", len(stocks))
	}
	aapl, ok := stocks["AAPL"]
	if !ok {
		t.Fatal("AAPL not loaded")
	}
	if aapl.Name != "AAPL Corp" {
		t.Errorf("AAPL.Name = %q, want %q", aapl.Name, "AAPL Corp")
	}
	if aapl.CIK != "123456" {
		t.Errorf("AAPL.CIK = %q, want %q", aapl.CIK, "123456")
	}
	if aapl.CompositeFIGI != "BBG000AAA000" {
		t.Errorf("AAPL.CompositeFIGI = %q, want %q", aapl.CompositeFIGI, "BBG000AAA000")
	}
	if aapl.ShareClassFIGI != "BBG001BBB111" {
		t.Errorf("AAPL.ShareClassFIGI = %q, want %q", aapl.ShareClassFIGI, "BBG001BBB111")
	}
	if aapl.MarketCap != 1000000.5 {
		t.Errorf("AAPL.MarketCap = %v, want 1000000.5", aapl.MarketCap)
	}
	if aapl.FFCat != "Insurance" {
		t.Errorf("AAPL.FFCat = %q, want %q", aapl.FFCat, "Insurance")
	}
	if aapl.FFSubcat != "Life insurance" {
		t.Errorf("AAPL.FFSubcat = %q, want %q", aapl.FFSubcat, "Life insurance")
	}
	if _, ok := stocks["MSFT"]; !ok {
		t.Fatal("MSFT not loaded")
	}
}

func TestLoadStocks_HeaderMismatch(t *testing.T) {
	dir := t.TempDir()
	bad := append([]string{"WRONG"}, StockHeader[1:]...)
	path := writeTSVFile(t, dir, "stocks.tsv", []string{
		strings.Join(bad, "\t"),
		goodRow("AAPL"),
	})

	_, err := LoadStocks(path)
	if err == nil {
		t.Fatal("want header mismatch error, got nil")
	}
	if !strings.Contains(err.Error(), "unexpected header") {
		t.Errorf("err = %v, want it to mention unexpected header", err)
	}
}

func TestLoadStocks_BadMarketCap(t *testing.T) {
	dir := t.TempDir()
	bad := strings.Split(goodRow("AAPL"), "\t")
	bad[8] = "not-a-number"
	path := writeTSVFile(t, dir, "stocks.tsv", []string{
		goodHeader(),
		strings.Join(bad, "\t"),
	})

	_, err := LoadStocks(path)
	if err == nil {
		t.Fatal("want parse error, got nil")
	}
	if !strings.Contains(err.Error(), "market_cap") {
		t.Errorf("err = %v, want it to mention market_cap", err)
	}
	if !strings.Contains(err.Error(), "row 1") {
		t.Errorf("err = %v, want it to mention row 1", err)
	}
}

func TestLoadStocks_MissingFile(t *testing.T) {
	_, err := LoadStocks(filepath.Join(t.TempDir(), "nope.tsv"))
	if err == nil {
		t.Fatal("want error, got nil")
	}
}

func TestLoadStocks_QuotedDescription(t *testing.T) {
	dir := t.TempDir()
	row := strings.Split(goodRow("AAPL"), "\t")
	row[2] = `Description with, commas and "embedded" quotes`
	path := writeTSVFile(t, dir, "stocks.tsv", []string{
		goodHeader(),
		strings.Join(row, "\t"),
	})

	stocks, err := LoadStocks(path)
	if err != nil {
		t.Fatalf("LoadStocks: %v", err)
	}
	if _, ok := stocks["AAPL"]; !ok {
		t.Fatal("AAPL not loaded")
	}
}

func TestLoadStocks_DuplicateTicker(t *testing.T) {
	dir := t.TempDir()
	first := strings.Split(goodRow("AAPL"), "\t")
	first[1] = "First Name"
	second := strings.Split(goodRow("AAPL"), "\t")
	second[1] = "Second Name"
	path := writeTSVFile(t, dir, "stocks.tsv", []string{
		goodHeader(),
		strings.Join(first, "\t"),
		strings.Join(second, "\t"),
	})

	stocks, err := LoadStocks(path)
	if err != nil {
		t.Fatalf("LoadStocks: %v", err)
	}
	if len(stocks) != 1 {
		t.Fatalf("want 1 stock, got %d", len(stocks))
	}
	if stocks["AAPL"].Name != "Second Name" {
		t.Errorf("want last-write-wins (Second Name), got %q", stocks["AAPL"].Name)
	}
}
