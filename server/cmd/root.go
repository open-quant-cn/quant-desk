package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:          "quant-desk",
	Short:        "Local financial data tools",
	SilenceUsage: true,
}

// Execute runs the CLI and exits with a nonzero status on failure.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
