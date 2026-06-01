package extbar

import (
	"reflect"
	"testing"

	"github.com/parquet-go/parquet-go"
)

// TestSchemaPin guards against silent drift between this duplicate and the
// canonical ExtendedBar in parquet-proc. If this test fails, mirror the
// upstream change here (and update the expectations below).
func TestSchemaPin(t *testing.T) {
	schema := parquet.SchemaOf(ExtendedBar{})

	wantCols := [][]string{
		{"window_start"},
		{"ticker"},
		{"name"},
		{"volume"},
		{"open"},
		{"close"},
		{"high"},
		{"low"},
		{"transactions"},
		{"cik"},
		{"composite_figi"},
		{"share_class_figi"},
		{"market_cap"},
		{"ff_cat"},
		{"ff_subcat"},
	}
	if got := schema.Columns(); !reflect.DeepEqual(got, wantCols) {
		t.Fatalf("ExtendedBar column paths drifted:\n got=%v\nwant=%v", got, wantCols)
	}

	wantKinds := map[string]parquet.Kind{
		"window_start":     parquet.Int64,
		"ticker":           parquet.ByteArray,
		"name":             parquet.ByteArray,
		"volume":           parquet.Int64,
		"open":             parquet.Double,
		"close":            parquet.Double,
		"high":             parquet.Double,
		"low":              parquet.Double,
		"transactions":     parquet.Int64,
		"cik":              parquet.ByteArray,
		"composite_figi":   parquet.ByteArray,
		"share_class_figi": parquet.ByteArray,
		"market_cap":       parquet.Double,
		"ff_cat":           parquet.ByteArray,
		"ff_subcat":        parquet.ByteArray,
	}
	for _, f := range schema.Fields() {
		want, ok := wantKinds[f.Name()]
		if !ok {
			t.Errorf("unexpected field %q", f.Name())
			continue
		}
		if got := f.Type().Kind(); got != want {
			t.Errorf("field %q kind = %v, want %v", f.Name(), got, want)
		}
	}
}
