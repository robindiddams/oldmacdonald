package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "oldmacdonald",
	Short: "Get legacy Macs back on the internet",
	Long: `oldmacdonald is a MITM HTTPS proxy that restores internet access
for vintage macOS machines: legacy-compatible TLS on the client side,
modern TLS upstream, plus a truthful DNS forwarder and a small web
control panel.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
