package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "oldmacdonald",
	Short: "Gatekeeper gateway for legacy machines",
	Long: `oldmacdonald runs a default-deny DNS + HTTP/HTTPS gateway
for a legacy machine: a truthful DNS forwarder, a MITM proxy with a
per-host allowlist, and a small web control panel.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
