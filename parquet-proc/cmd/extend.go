package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/dcm/heimdall/parquet-proc/internal/convert"
)

var (
	extendStockDB     string
	extendOutput      string
	extendCompression string
)

var extendCmd = &cobra.Command{
	Use:   "extend <input.parquet>",
	Short: "Join a Parquet bar file against the stock metadata TSV and emit an extended parquet",
	Long: `Extend reads an OHLCV Parquet bar file (with the schema produced by
convert-folder or aggregate) and joins each bar against the stock metadata
TSV (final_stock_db.tsv) on ticker. The output parquet contains:

  window_start, ticker, name, volume, open, close, high, low, transactions,
  cik, composite_figi, share_class_figi, market_cap, ff_cat, ff_subcat

Bars whose ticker is not present in the TSV are silently dropped. Output
defaults to <input-without-ext>_extended.parquet in the same directory.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		input := args[0]
		output := extendOutput
		if output == "" {
			output = strings.TrimSuffix(input, filepath.Ext(input)) + "_extended.parquet"
		}

		res, err := convert.Extend(input, output, extendStockDB, convert.ExtendOptions{
			Compression: extendCompression,
			OnProgress: func(rowsRead, rowsKept, rowsDropped int64) {
				fmt.Fprintf(os.Stderr, "read %d rows (%d kept, %d dropped)\n",
					rowsRead, rowsKept, rowsDropped)
			},
			OnFlush: func(rg, rows int) {
				fmt.Fprintf(os.Stderr, "flushed row group #%d — %d rows\n", rg, rows)
			},
		})
		if err != nil {
			return err
		}
		fmt.Printf("extended %d rows → %d kept (%d dropped) across %d ticker(s) in %d row group(s) to %s in %s\n",
			res.InputRows, res.OutputRows, res.DroppedRows, res.Tickers, res.RowGroups, output,
			res.Elapsed.Round(time.Millisecond))
		return nil
	},
}

func init() {
	extendCmd.Flags().StringVar(&extendStockDB, "stock-db", "/store/final_stock_db.tsv",
		"path to the stock metadata TSV")
	extendCmd.Flags().StringVarP(&extendOutput, "output", "o", "",
		"output parquet path (default: <input-without-ext>_extended.parquet)")
	extendCmd.Flags().StringVar(&extendCompression, "compression", "zstd",
		"compression codec: zstd|snappy|gzip|none")
	rootCmd.AddCommand(extendCmd)
}
