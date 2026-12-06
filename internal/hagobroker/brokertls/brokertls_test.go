// Package brokertls_test connects both broker connections over TLS to a broker
// whose certificate a CA made for this run signed.
//
// It is a package of its own because trusting a CA is process-wide and happens
// once: Go loads the system trust store on first use, so TrustCAFile has to run
// before anything in the process verifies a certificate. TestMain does that,
// as cmd/kubeassistant does at startup.
package brokertls_test

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/taumatix/kubeassistant/internal/hagobroker"
	"github.com/taumatix/kubeassistant/internal/testbroker"
)

const (
	user     = "kubeassistant"
	password = "over TLS"
)

var trusted *testbroker.CA

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "brokertls")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()

	// NewCA wants a testing.TB, and there is none before m.Run.
	var setup setupTB
	trusted = testbroker.NewCA(&setup, "trusted")
	if err := hagobroker.TrustCAFile(trusted.WriteFile(&setup, dir)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}

func dial(t *testing.T, url string, credentials *hagobroker.Credentials, within time.Duration) (*hagobroker.Broker, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), within)
	defer cancel()
	broker, err := hagobroker.Dial(ctx, hagobroker.DialOptions{
		Options: hagobroker.Options{
			BrokerURL:   url,
			ClientID:    "tls-test",
			Logger:      slog.New(slog.DiscardHandler),
			Credentials: credentials,
		},
		DiscoveryPrefix: "homeassistant",
	})
	if err == nil {
		t.Cleanup(func() {
			closing, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			assert.NoError(t, broker.Close(closing))
		})
	}
	return broker, err
}

func credentials(t *testing.T, secret string) *hagobroker.Credentials {
	t.Helper()
	path := filepath.Join(t.TempDir(), "password")
	require.NoError(t, os.WriteFile(path, []byte(secret), 0o600))
	return &hagobroker.Credentials{Username: user, Password: hagobroker.PasswordFromFile(path)}
}

func TestBothConnectionsSpeakTLSToABrokerSignedByATrustedCA(t *testing.T) {
	server := testbroker.New(t, testbroker.Options{TLS: trusted.ServerTLS(t)})

	broker, err := dial(t, server.URL(), nil, 10*time.Second)
	require.NoError(t, err)
	server.AssertBothWays(t, broker, "tls-test/anonymous")
}

func TestBothConnectionsAuthenticateOverTLS(t *testing.T) {
	server := testbroker.New(t, testbroker.Options{
		Username: user, Password: password, TLS: trusted.ServerTLS(t),
	})

	_, err := dial(t, server.URL(), nil, 2*time.Second)
	require.Error(t, err, "connected over TLS without credentials")

	broker, err := dial(t, server.URL(), credentials(t, password), 10*time.Second)
	require.NoError(t, err)
	server.AssertBothWays(t, broker, "tls-test/authenticated")
}

func TestTrustingOneCADoesNotTrustAnother(t *testing.T) {
	server := testbroker.New(t, testbroker.Options{TLS: testbroker.NewCA(t, "other").ServerTLS(t)})

	_, err := dial(t, server.URL(), nil, 2*time.Second)
	require.Error(t, err)
}

// setupTB is enough of a testing.TB for set-up in TestMain: any failure ends
// the process.
type setupTB struct{ testing.TB }

func (*setupTB) Helper() {}

func (*setupTB) Errorf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

func (*setupTB) FailNow() { os.Exit(1) }
