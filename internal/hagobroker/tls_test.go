package hagobroker_test

import (
	"context"
	"crypto/x509"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/taumatix/kubeassistant/internal/hagobroker"
	"github.com/taumatix/kubeassistant/internal/testbroker"
)

// This process never trusts the CA these brokers' certificates come from, so
// these tests need none of the trust store set-up brokertls does.

func TestThePublishingConnectionRefusesABrokerCertificateNobodyTrusts(t *testing.T) {
	unknown := testbroker.NewCA(t, "unknown")
	server := testbroker.New(t, testbroker.Options{TLS: unknown.ServerTLS(t)})

	_, err := dial(t, dialOptions(server.URL(), nil), refusedWithin)
	require.Error(t, err)
}

func TestTheReadConnectionRefusesABrokerCertificateNobodyTrusts(t *testing.T) {
	unknown := testbroker.NewCA(t, "unknown")
	server := testbroker.New(t, testbroker.Options{TLS: unknown.ServerTLS(t)})

	_, err := hagobroker.DialReaderForTest(context.Background(), refusedWithin, dialOptions(server.URL(), nil).Options)
	require.Error(t, err)
	require.ErrorContains(t, err, "certificate")
}

func TestTrustingACAAfterTheStoreHasLoadedIsAnErrorNotASilentNoOp(t *testing.T) {
	// Restores the variable TrustCAFile sets.
	t.Setenv("SSL_CERT_FILE", os.Getenv("SSL_CERT_FILE"))
	_, _ = x509.SystemCertPool()

	path := testbroker.NewCA(t, "late").WriteFile(t, t.TempDir())
	require.ErrorContains(t, hagobroker.TrustCAFile(path), "loaded before")
}

func TestTrustingAFileWithNoCertificateIsAnError(t *testing.T) {
	path := passwordFile(t, "not a certificate")
	require.Error(t, hagobroker.TrustCAFile(path))
}
