// Package extbar holds a duplicate of parquet-proc's ExtendedBar schema.
//
// Sync rule: any change to ExtendedBar in
// parquet-proc/internal/convert/extended_bar.go MUST be mirrored here.
// extbar_test.go pins the column names and physical types so an upstream
// schema drift breaks the build.
package extbar

type ExtendedBar struct {
	WindowStart    int64   `parquet:"window_start,timestamp(nanosecond:utc)"`
	Ticker         string  `parquet:"ticker"`
	Name           string  `parquet:"name"`
	Volume         int64   `parquet:"volume"`
	Open           float64 `parquet:"open"`
	Close          float64 `parquet:"close"`
	High           float64 `parquet:"high"`
	Low            float64 `parquet:"low"`
	Transactions   int64   `parquet:"transactions"`
	CIK            string  `parquet:"cik"`
	CompositeFIGI  string  `parquet:"composite_figi"`
	ShareClassFIGI string  `parquet:"share_class_figi"`
	MarketCap      float64 `parquet:"market_cap"`
	FFCat          string  `parquet:"ff_cat"`
	FFSubcat       string  `parquet:"ff_subcat"`
}
