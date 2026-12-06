package hagobroker

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

// certFileEnv is the variable Go's crypto/x509 reads the system trust bundle
// from, on Linux and, since Go 1.27, on macOS.
const certFileEnv = "SSL_CERT_FILE"

// TrustCAFile makes both broker connections trust the certificate authorities
// in the PEM file at path. Call it before anything in the process verifies a
// certificate.
//
// homeassistant-go v1.0.0 builds its own tls.Config, with no way to pass root
// CAs or a client certificate, so a private CA reaches the publishing
// connection only through the system trust store. Go reads that store once,
// from SSL_CERT_FILE when it is set, which is what this sets. The read
// connection uses the system store too, so both trust the same authorities.
//
// On Linux the file replaces the system bundle while the system certificate
// directories are still read, so public CAs stay trusted. On macOS it replaces
// the platform verifier. The Kubernetes client is unaffected: it is given the
// API server's CA explicitly.
//
// It fails if the store was loaded before the variable was set, since the CA
// would then be silently ignored.
func TrustCAFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading the broker CA file: %w", err)
	}
	authorities := parseCertificates(content)
	if len(authorities) == 0 {
		return fmt.Errorf("the broker CA file %s holds no PEM certificate", path)
	}
	if err := os.Setenv(certFileEnv, path); err != nil {
		return fmt.Errorf("setting %s: %w", certFileEnv, err)
	}

	pool, err := x509.SystemCertPool()
	if err != nil {
		return fmt.Errorf("loading the system trust store: %w", err)
	}
	for _, authority := range authorities {
		if _, err := authority.Verify(x509.VerifyOptions{
			Roots:     pool,
			KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
		}); err == nil {
			return nil
		}
	}
	return fmt.Errorf("the broker CA file %s did not reach the system trust store: "+
		"it was loaded before the CA file was set", path)
}

func parseCertificates(content []byte) []*x509.Certificate {
	var certificates []*x509.Certificate
	for {
		var block *pem.Block
		block, content = pem.Decode(content)
		if block == nil {
			return certificates
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		if certificate, err := x509.ParseCertificate(block.Bytes); err == nil {
			certificates = append(certificates, certificate)
		}
	}
}
