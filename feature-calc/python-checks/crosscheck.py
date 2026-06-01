"""
Cross-check feature-calc's Go output against a pandas reference.

Usage:
    pip install pyarrow pandas numpy
    python3 crosscheck.py [/path/to/features.parquet]

Default input is /tmp/features.parquet (produced by:
    ./bin/feature-calc calculate \\
        --input ../parquet-proc/data/4h_candles_extended.parquet \\
        --algo rsi,macd,bollinger \\
        --output /tmp/features.parquet
)

The reference here intentionally re-implements the same conventions
the Go code uses (Wilder RSI with SMA seed, population stdev for
Bollinger, SMA-seeded EMA for MACD) so any large delta is a Go bug,
not a library-convention difference.
"""

import sys
import numpy as np
import pandas as pd
import pyarrow.parquet as pq


def main(path: str) -> None:
    df = pq.read_table(path).to_pandas()
    ticker = df.groupby("ticker").size().idxmax()
    # IMPORTANT: stable sort. The Go orchestrator uses sort.SliceStable,
    # so within rows of identical window_start we need to preserve input
    # order to match.
    t = (
        df[df.ticker == ticker]
        .sort_values("window_start", kind="stable")
        .reset_index(drop=True)
    )
    print(f"cross-checking {ticker} ({len(t)} bars)")

    # Sanity: are there any duplicate window_start values for this ticker?
    n_unique = int(t.window_start.nunique())
    print(f"unique window_start values: {n_unique} / {len(t)}")
    print(f"first 5 window_start: {t.window_start.head(5).tolist()}")
    print(f"first 5 closes: {t.close.head(5).tolist()}")

    c = t.close

    # --- RSI(14), Wilder, SMA-seeded ---------------------------------
    period = 14
    delta = c.diff()
    gain = delta.clip(lower=0)
    loss = -delta.clip(upper=0)
    ag = pd.Series(np.nan, index=c.index)
    al = pd.Series(np.nan, index=c.index)
    ag.iloc[period] = gain.iloc[1 : period + 1].mean()
    al.iloc[period] = loss.iloc[1 : period + 1].mean()
    for i in range(period + 1, len(c)):
        ag.iloc[i] = (ag.iloc[i - 1] * (period - 1) + gain.iloc[i]) / period
        al.iloc[i] = (al.iloc[i - 1] * (period - 1) + loss.iloc[i]) / period
    ref_rsi = 100 - 100 / (1 + ag / al)
    ref_rsi[al == 0] = 100

    # --- Bollinger(20, 2), population stdev --------------------------
    ref_mid = c.rolling(20).mean()
    ref_sd = c.rolling(20).std(ddof=0)
    ref_upper = ref_mid + 2 * ref_sd
    ref_lower = ref_mid - 2 * ref_sd

    # --- MACD(12, 26, 9), SMA-seeded EMA -----------------------------
    def ema_sma_seed(s: pd.Series, n: int) -> pd.Series:
        a = 2 / (n + 1)
        out = np.full(len(s), np.nan)
        if len(s) >= n:
            out[n - 1] = s.iloc[:n].mean()
            for i in range(n, len(s)):
                out[i] = a * s.iloc[i] + (1 - a) * out[i - 1]
        return pd.Series(out, index=s.index)

    fast = ema_sma_seed(c, 12)
    slow = ema_sma_seed(c, 26)
    ref_line = fast - slow
    ref_signal = ema_sma_seed(ref_line.dropna(), 9).reindex(c.index)
    ref_hist = ref_line - ref_signal

    def cmp(name: str, ours: pd.Series, ref: pd.Series) -> None:
        both = ours.notna() & ref.notna()
        diff = (ours[both] - ref[both]).abs()
        max_d = diff.max() if both.any() else float("nan")
        print(f"  {name:12s} n={int(both.sum()):>5d}  max|Δ|={max_d:.2e}")
        if both.any() and max_d > 1e-6:
            # Find the first index where they diverge
            mask = both & (diff.reindex(both.index, fill_value=0) > 1e-6)
            first = int(mask.idxmax()) if mask.any() else -1
            if first >= 0:
                print(f"    first divergence at idx={first}: "
                      f"ours={ours.iloc[first]:.6f}  ref={ref.iloc[first]:.6f}")

    print("max absolute difference vs. pandas reference:")
    for name, ours, ref in [
        ("rsi_14", t.rsi_14, ref_rsi),
        ("bb_upper", t.bb_upper, ref_upper),
        ("bb_middle", t.bb_middle, ref_mid),
        ("bb_lower", t.bb_lower, ref_lower),
        ("macd_line", t.macd_line, ref_line),
        ("macd_signal", t.macd_signal, ref_signal),
        ("macd_hist", t.macd_hist, ref_hist),
    ]:
        cmp(name, ours, ref)


if __name__ == "__main__":
    path = sys.argv[1] if len(sys.argv) > 1 else "/tmp/features.parquet"
    main(path)
