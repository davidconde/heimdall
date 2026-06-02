"""Dump the real schema of the upstream parquet so we can decide the fix."""
import pyarrow.parquet as pq

for label, path in [
    ("4h_candles (upstream)",       "/Users/dcm/source/heimdall/parquet-proc/data/4h_candles.parquet"),
    ("4h_candles_extended (extend)", "/Users/dcm/source/heimdall/parquet-proc/data/4h_candles_extended.parquet"),
]:
    pf = pq.ParquetFile(path)
    print(f"\n=== {label} ===")
    print(f"  rows:   {pf.metadata.num_rows}")
    print(f"  schema:")
    for i, f in enumerate(pf.schema_arrow):
        print(f"    {i:>2}  {f.name:<18s} {f.type}")
    # Read first 2 rows of the timestamp/window_start column if present
    cols = [f.name for f in pf.schema_arrow]
    tcol = "window_start" if "window_start" in cols else "timestamp"
    if tcol in cols:
        df = pf.read(columns=["ticker", tcol]).to_pandas()
        print(f"  first 3 rows of (ticker, {tcol}):")
        for _, r in df.head(3).iterrows():
            print(f"    {r['ticker']!r}  {r[tcol]!r}")
