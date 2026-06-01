package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/dcm/heimdall/feature-calc/internal/algo"
	"github.com/dcm/heimdall/feature-calc/internal/calculate"
	_ "github.com/dcm/heimdall/feature-calc/internal/indicator/builtin"
)

var (
	calcInput       string
	calcAlgos       string
	calcOutput      string
	calcCompression string
)

var calculateCmd = &cobra.Command{
	Use:   "calculate",
	Short: "Compute indicator features over an ExtendedBar parquet file.",
	Long: `Calculate reads a Parquet file with the ExtendedBar schema produced
by parquet-proc's extend command, applies each indicator named in --algo
to the per-ticker close series, and writes the original columns plus the
indicator output columns to --output.

The output schema is alphabetically ordered (a side-effect of parquet-go's
Group encoding) — consumers must project columns by name, not position.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		algos := algo.Parse(calcAlgos)
		if len(algos) == 0 {
			return fmt.Errorf("--algo must contain at least one name")
		}
		output := calcOutput
		if output == "" {
			output = strings.TrimSuffix(calcInput, filepath.Ext(calcInput)) + "_features.parquet"
		}
		res, err := calculate.Run(calcInput, output, algos, calculate.Options{
			Compression: calcCompression,
			OnProgress: func(rowsRead, rowsWritten int64) {
				fmt.Fprintf(os.Stderr, "progress: read=%d written=%d\n", rowsRead, rowsWritten)
			},
			OnFlush: func(rg, rows int) {
				fmt.Fprintf(os.Stderr, "flushed row group #%d — %d rows\n", rg, rows)
			},
		})
		if err != nil {
			return err
		}
		fmt.Printf("calculate %d rows → %d rows across %d ticker(s), %d row group(s), algos=%v to %s in %s\n",
			res.InputRows, res.OutputRows, res.Tickers, res.RowGroups, res.Algos, output,
			res.Elapsed.Round(time.Millisecond))
		return nil
	},
}

func init() {
	calculateCmd.Flags().StringVar(&calcInput, "input", "",
		"input parquet path (ExtendedBar schema)")
	calculateCmd.Flags().StringVar(&calcAlgos, "algo", "",
		"comma-separated list of indicator names (e.g. macd,rsi,bollinger)")
	calculateCmd.Flags().StringVarP(&calcOutput, "output", "o", "",
		"output parquet path (default: <input-without-ext>_features.parquet)")
	calculateCmd.Flags().StringVar(&calcCompression, "compression", "zstd",
		"compression codec: zstd|snappy|gzip|none")
	_ = calculateCmd.MarkFlagRequired("input")
	_ = calculateCmd.MarkFlagRequired("algo")
	rootCmd.AddCommand(calculateCmd)
}
