"""Read the convert-folder output and compare a few window_start values
against the raw CSV input to see if values are preserved."""
import csv
import pyarrow.parquet as pq

CSV  = "/Users/dcm/source/heimdall/sample/2021-01-04.csv"
PARQ = "/Users/dcm/source/heimdall/sample.parquet"

# CSV side
with open(CSV) as f:
    rdr = csv.reader(f)
    header = next(rdr)
    ws_col = header.index("window_start")
    csv_first = []
    for i, row in enumerate(rdr):
        csv_first.append((row[0], row[ws_col]))
        if i >= 4:
            break
print("CSV first 5 (ticker, window_start):")
for tk, ws in csv_first:
    print(f"  {tk}  {ws}")

# Parquet side — show schema + first 5 values for window_start
pf = pq.ParquetFile(PARQ)
print(f"\nparquet rows: {pf.metadata.num_rows}")
print("schema:")
for i, f in enumerate(pf.schema_arrow):
    print(f"  {i:>2}  {f.name:<18s} {f.type}")

df = pf.read(columns=["ticker", "window_start"]).to_pandas()
print("\nparquet first 5 (ticker, window_start):")
for _, r in df.head(5).iterrows():
    print(f"  {r['ticker']!r}  {r['window_start']!r}")

# Compare as raw int64 ns to make the unit question explicit
print("\nparquet first 5 window_start as int64 ns:")
ts = df.window_start.astype("int64").head(5).tolist()
for x in ts:
    print(f"  {x}")
