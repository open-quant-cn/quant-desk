package main

import (
	"os"
	"path/filepath"

	"github.com/open-quant-cn/quant-desk/server/cmd"
	"github.com/open-quant-cn/quant-desk/server/common/config"
	"github.com/spf13/cobra"
)

func main() {
	home, err := os.UserHomeDir()
	cobra.CheckErr(err)
	config.AddConfigPath(filepath.Join(home, ".quant-desk"))
	cmd.Execute()
}
