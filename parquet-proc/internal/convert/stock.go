package convert

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
)

type Stock struct {
	Ticker         string
	Name           string
	CIK            string
	CompositeFIGI  string
	ShareClassFIGI string
	MarketCap      float64
	FFCat          string
	FFSubcat       string
}

var StockHeader = []string{
	"ticker", "name", "description", "market", "exchange", "cik",
	"composite_figi", "share_class_figi", "market_cap", "sic_code",
	"sic_description", "employees", "shares_outstanding",
	"weighted_shares_outstanding", "ff_cat", "ff_subcat",
}

func LoadStocks(path string) (map[string]Stock, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open stock db: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(bufio.NewReaderSize(f, 1<<20))
	reader.Comma = '\t'
	reader.FieldsPerRecord = len(StockHeader)
	reader.LazyQuotes = true
	reader.ReuseRecord = true

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	for i, want := range StockHeader {
		if i >= len(header) || header[i] != want {
			return nil, fmt.Errorf("unexpected header: got %v, want %v", header, StockHeader)
		}
	}

	stocks := make(map[string]Stock)
	var row int64
	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", row+1, err)
		}
		row++
		s, err := parseStockRow(rec)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", row, err)
		}
		stocks[s.Ticker] = s
	}
	return stocks, nil
}

func parseStockRow(rec []string) (Stock, error) {
	marketCap, err := strconv.ParseFloat(rec[8], 64)
	if err != nil {
		return Stock{}, fmt.Errorf("market_cap: %w", err)
	}
	return Stock{
		Ticker:         rec[0],
		Name:           rec[1],
		CIK:            rec[5],
		CompositeFIGI:  rec[6],
		ShareClassFIGI: rec[7],
		MarketCap:      marketCap,
		FFCat:          rec[14],
		FFSubcat:       rec[15],
	}, nil
}
