"""Sanity-check window_start in both input and output parquet files."""
import sys
import pyarrow.parquet as pq

for label, path in [
    ("INPUT  (4h_candles_extended)", "/Users/dcm/source/heimdall/parquet-proc/data/4h_candles_extended.parquet"),
    ("OUTPUT (features)",            "/tmp/features.parquet"),
]:
    t = pq.read_table(path, columns=["ticker", "window_start"])
    df = t.to_pandas()
    print(f"\n=== {label} ===")
    print(f"  total rows:                  {len(df)}")
    print(f"  unique window_start globally: {df.window_start.nunique()}")
    print(f"  first 5 distinct window_start: {sorted(df.window_start.unique())[:5]}")
    aapl = df[df.ticker == "AAPL"]
    print(f"  AAPL rows:                   {len(aapl)}")
    print(f"  AAPL unique window_start:    {aapl.window_start.nunique()}")
    print(f"  AAPL first 3 window_start:   {aapl.window_start.head(3).tolist()}")
