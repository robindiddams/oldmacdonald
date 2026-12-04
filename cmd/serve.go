package cmd

import (
	"log"
	"strings"

	"github.com/spf13/cobra"
)

const (
	farmIP   = "10.0.0.1"
	clientIP = "10.0.0.2"
)

// farmHTTPAddr is where the farmhouse HTTP server listens; used by the proxy
// to route farm subpaths (panel actions) to it. Set from --http-addr at serve.
var farmHTTPAddr = farmIP + ":80"

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Run the gateway: DNS resolver + control panel + proxy",
	RunE: func(c *cobra.Command, args []string) error {
		dnsAddr, _ := c.Flags().GetString("dns-addr")
		httpAddr, _ := c.Flags().GetString("http-addr")
		proxyAddr, _ := c.Flags().GetString("proxy-addr")
		dataDir, _ := c.Flags().GetString("data-dir")
		upstreamFlag, _ := c.Flags().GetString("upstream")

		if err := ensureCA(dataDir); err != nil {
			return err
		}
		ca, err := loadRootCA(dataDir)
		if err != nil {
			return err
		}
		pol := loadPolicy(dataDir)
		log.Printf("[policy] loaded allow list: %d entries", len(pol.Allowed))
		farmHTTPAddr = httpAddr

		upstreams := upstreamsFromResolvConf()
		if upstreamFlag != "" {
			upstreams = strings.Split(upstreamFlag, ",")
		}

		errc := make(chan error, 2)
		go func() {
			log.Printf("[dns] listening on %s (upstream: %v)", dnsAddr, upstreams)
			errc <- serveDNS(dnsAddr, upstreams)
		}()
		go func() {
			errc <- serveHTTP(httpAddr, dataDir, pol)
		}()
		go func() {
			errC := serveProxy(proxyAddr, ca, pol)
			log.Printf("[proxy] exited: %v", errC)
		}()
		return <-errc
	},
}

func init() {
	serveCmd.Flags().String("dns-addr", farmIP+":53", "DNS listen address")
	serveCmd.Flags().String("http-addr", farmIP+":80", "HTTP listen address")
	serveCmd.Flags().String("proxy-addr", farmIP+":3128", "MITM proxy listen address")
	serveCmd.Flags().String("data-dir", "data", "data directory (CA, configs, logs)")
	serveCmd.Flags().String("upstream", "", "comma-separated upstream DNS servers (default: resolv.conf)")

	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(caCmd)
	caCmd.AddCommand(caInitCmd)
	caInitCmd.Flags().String("data-dir", "data", "data directory")
}
