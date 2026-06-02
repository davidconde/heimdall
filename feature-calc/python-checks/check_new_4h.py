"""Sanity-check the freshly-regenerated 4h_candles.parquet."""
import pyarrow.parquet as pq

path = "/Users/dcm/source/heimdall/parquet-proc/data/4h_candles.parquet"
pf = pq.ParquetFile(path)

print(f"rows:   {pf.metadata.num_rows}")
print("schema:")
for i, f in enumerate(pf.schema_arrow):
    print(f"  {i:>2}  {f.name:<18s} {f.type}")

df = pf.read(columns=["ticker", "window_start"]).to_pandas()
print(f"\nunique window_start values globally: {df.window_start.nunique()}")
print(f"min: {df.window_start.min()}")
print(f"max: {df.window_start.max()}")

# Spot-check one ticker
top = df.groupby("ticker").size().idxmax()
t = df[df.ticker == top].sort_values("window_start", kind="stable")
print(f"\nbusiest ticker: {top} ({len(t)} bars)")
print(f"  unique window_start: {t.window_start.nunique()}")
print(f"  first 3: {t.window_start.head(3).tolist()}")
print(f"  step between bars[0] and bars[1]: {t.window_start.iloc[1] - t.window_start.iloc[0]}")
