package cmd

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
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
		return ensureCA(dataDir)
	},
}

// rootCA holds the loaded signing material for on-the-fly leaf generation.
type rootCA struct {
	tlsCert tls.Certificate // cert chain + CA private key
	parent  *x509.Certificate
}

// ensureCA creates the root CA if missing and loads it.
func ensureCA(dataDir string) error {
	_, err := loadRootCA(dataDir)
	if err == nil {
		return nil
	}
	if err := generateCA(dataDir); err != nil {
		return err
	}
	_, err = loadRootCA(dataDir)
	return err
}

func caPaths(dataDir string) (string, string) {
	return filepath.Join(dataDir, "ca", caCertFile), filepath.Join(dataDir, "ca", caKeyFile)
}

func generateCA(dataDir string) error {
	certPath, keyPath := caPaths(dataDir)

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

func loadRootCA(dataDir string) (*rootCA, error) {
	certPath, keyPath := caPaths(dataDir)
	kp, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return nil, err
	}
	parent, err := x509.ParseCertificate(kp.Certificate[0])
	if err != nil {
		return nil, err
	}
	return &rootCA{tlsCert: kp, parent: parent}, nil
}
