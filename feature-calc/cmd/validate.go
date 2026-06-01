package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/dcm/heimdall/feature-calc/internal/algo"
)

var validateAlgos string

var validateAlgoCmd = &cobra.Command{
	Use:   "validate-algo",
	Short: "Validate a comma-separated list of algo names.",
	Long: `Validate accepts a comma-separated list of algo names via --algo
(e.g. --algo macd,rsi,wma) and reports whether every entry is a supported
algo. The implementation is a placeholder that always reports true; real
per-algo validation will land later.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		algos := algo.Parse(validateAlgos)
		fmt.Println(algo.Validate(algos))
		return nil
	},
}

func init() {
	validateAlgoCmd.Flags().StringVar(&validateAlgos, "algo", "",
		"comma-separated list of algo names (e.g. macd,rsi,wma)")
	_ = validateAlgoCmd.MarkFlagRequired("algo")
	rootCmd.AddCommand(validateAlgoCmd)
}
