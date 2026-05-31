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
	convertOutput      string
	convertCompression string
	convertFlushFiles  int
)

var convertFolderCmd = &cobra.Command{
	Use:   "convert-folder <input-folder>",
	Short: "Convert all CSV files in a folder into a single Parquet file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		inputDir := args[0]
		output := convertOutput
		if output == "" {
			clean := strings.TrimRight(filepath.Clean(inputDir), string(filepath.Separator))
			output = clean + ".parquet"
		}

		res, err := convert.ConvertFolder(inputDir, output, convert.Options{
			Compression:      convertCompression,
			FlushEveryNFiles: convertFlushFiles,
			OnFileStart: func(idx, total int, name string) {
				fmt.Fprintf(os.Stderr, "[%d/%d] %s ...\n", idx, total, name)
			},
			OnFileDone: func(idx, total int, name string, rows int64, elapsed time.Duration) {
				fmt.Fprintf(os.Stderr, "[%d/%d] %s done — %d rows in %s\n",
					idx, total, name, rows, elapsed.Round(time.Millisecond))
			},
			OnRowGroupFlushed: func(rg, filesIn int) {
				fmt.Fprintf(os.Stderr, "  flushed row group #%d (%d files)\n", rg, filesIn)
			},
		})
		if err != nil {
			return err
		}
		fmt.Printf("wrote %d rows from %d file(s) in %d row group(s) to %s in %s\n",
			res.Rows, res.Files, res.RowGroups, output, res.Elapsed.Round(time.Millisecond))
		return nil
	},
}

func init() {
	convertFolderCmd.Flags().StringVarP(&convertOutput, "output", "o", "",
		"output parquet path (default: <input-folder>.parquet)")
	convertFolderCmd.Flags().StringVar(&convertCompression, "compression", "zstd",
		"compression codec: zstd|snappy|gzip|none")
	convertFolderCmd.Flags().IntVar(&convertFlushFiles, "flush-every-files", 5,
		"close a row group every N input files (bounds memory & shapes row groups)")
	rootCmd.AddCommand(convertFolderCmd)
}
