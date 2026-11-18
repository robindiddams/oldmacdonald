package cmd

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

const (
	caCertFile = "rootCA.crt"
	caKeyFile  = "rootCA.key"
)

var caCmd = &cobra.Command{
	Use:   "ca",
	Short: "Manage the Old MacDonald root certificate authority",
}

var caInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Generate the root CA (if it doesn't already exist)",
	RunE: func(c *cobra.Command, args []string) error {
		dataDir, _ := c.Flags().GetString("data-dir")
		return caInit(dataDir)
	},
}

func caInit(dataDir string) error {
	certPath := filepath.Join(dataDir, "ca", caCertFile)
	keyPath := filepath.Join(dataDir, "ca", caKeyFile)

	if _, err := os.Stat(certPath); err == nil {
		fmt.Printf("CA already exists: %s\n", certPath)
		return nil
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("generate key: %w", err)
	}

	// Snow Leopard-safe: RSA/SHA-256, no EC, no fancy constraints.
	tmpl := x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Old MacDonald Root CA", Organization: []string{"Old MacDonald's Farm"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		return fmt.Errorf("create certificate: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(certPath), 0o700); err != nil {
		return err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	if err := os.WriteFile(certPath, certPEM, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return err
	}
	fmt.Printf("CA created:\n  cert: %s\n  key:  %s\n", certPath, keyPath)
	return nil
}
