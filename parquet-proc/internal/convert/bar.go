package convert

type Bar struct {
	Ticker       string  `parquet:"ticker"`
	Volume       int64   `parquet:"volume"`
	Open         float64 `parquet:"open"`
	Close        float64 `parquet:"close"`
	High         float64 `parquet:"high"`
	Low          float64 `parquet:"low"`
	WindowStart  int64   `parquet:"window_start,timestamp(nanosecond:utc)"`
	Transactions int64   `parquet:"transactions"`
}

var ExpectedHeader = []string{
	"ticker", "volume", "open", "close", "high", "low", "window_start", "transactions",
}
