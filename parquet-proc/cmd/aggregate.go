package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/dcm/heimdall/parquet-proc/internal/convert"
)

var (
	aggregateCompression string
	aggregateFlushWindow time.Duration
)

func validTimespans() string {
	names := make([]string, 0, len(convert.BucketDurations))
	for k := range convert.BucketDurations {
		names = append(names, k)
	}
	sort.Slice(names, func(i, j int) bool {
		return convert.BucketDurations[names[i]] < convert.BucketDurations[names[j]]
	})
	return strings.Join(names, "|")
}

var aggregateCmd = &cobra.Command{
	Use:   "aggregate <input.parquet> <timespan>",
	Short: "Aggregate a Parquet bar file into a coarser timespan",
	Long: `Aggregate reads an OHLCV Parquet file (with the schema produced by
convert-folder) and writes a coarser-grained version using standard
bar-aggregation rules: open = first, close = last, high = max, low = min,
volume/transactions = sum, grouped by (ticker, floor(window_start, timespan)).

Output is written to <input-folder>/<timespan>_data.parquet.

Assumption: the input is time-ordered at the row-group level (which is
what convert-folder produces). Bars that arrive past the watermark
(flush-window behind the latest seen timestamp) are assumed not to
exist; passing an arbitrarily-shuffled file may silently drop data.`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		input := args[0]
		timespan := args[1]
		if _, ok := convert.BucketDurations[timespan]; !ok {
			return fmt.Errorf("unknown timespan %q (want %s)", timespan, validTimespans())
		}

		output := filepath.Join(filepath.Dir(input), timespan+"_data.parquet")

		res, err := convert.Aggregate(input, output, timespan, convert.AggregateOptions{
			Compression: aggregateCompression,
			FlushWindow: aggregateFlushWindow,
			OnProgress: func(rowsRead int64, bucketsHeld int) {
				fmt.Fprintf(os.Stderr, "read %d rows, holding %d buckets\n", rowsRead, bucketsHeld)
			},
			OnFlush: func(rg, bars int, watermark time.Time) {
				fmt.Fprintf(os.Stderr, "flushed row group #%d — %d bars (watermark %s)\n",
					rg, bars, watermark.Format(time.RFC3339))
			},
		})
		if err != nil {
			return err
		}
		fmt.Printf("aggregated %d rows → %d %s bars in %d row group(s) (%d tickers) to %s in %s\n",
			res.InputRows, res.OutputRows, timespan, res.RowGroups, res.Tickers, output,
			res.Elapsed.Round(time.Millisecond))
		return nil
	},
}

func init() {
	aggregateCmd.Flags().StringVar(&aggregateCompression, "compression", "zstd",
		"compression codec: zstd|snappy|gzip|none")
	aggregateCmd.Flags().DurationVar(&aggregateFlushWindow, "flush-window", 7*24*time.Hour,
		"emit a row group every N of input time elapsed (lower for fine buckets on high-frequency input)")
	rootCmd.AddCommand(aggregateCmd)
}
