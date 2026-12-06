package hagobroker_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/taumatix/homeassistant-go/mqtt/mqtttest"

	"github.com/taumatix/kubeassistant/internal/hagobroker"
	"github.com/taumatix/kubeassistant/internal/testbroker"
)

const (
	brokerUser     = "kubeassistant"
	brokerPassword = "correct horse battery staple"
	// refusedWithin bounds a connection the broker refuses: both clients retry
	// a refused CONNECT, so the dial fails only when its context does.
	refusedWithin = 2 * time.Second
)

func dialOptions(url string, credentials *hagobroker.Credentials) hagobroker.DialOptions {
	return hagobroker.DialOptions{
		Options: hagobroker.Options{
			BrokerURL:   url,
			ClientID:    "auth-test",
			Logger:      slog.New(slog.DiscardHandler),
			Credentials: credentials,
		},
		DiscoveryPrefix: "homeassistant",
	}
}

func dial(t *testing.T, opts hagobroker.DialOptions, within time.Duration) (*hagobroker.Broker, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), within)
	defer cancel()
	broker, err := hagobroker.Dial(ctx, opts)
	if err == nil {
		t.Cleanup(func() {
			closing, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			assert.NoError(t, broker.Close(closing))
		})
	}
	return broker, err
}

func passwordFile(t *testing.T, password string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "password")
	// A trailing newline is what `echo` and most editors leave behind.
	require.NoError(t, os.WriteFile(path, []byte(password+"\n"), 0o600))
	return path
}

func TestABrokerRequiringCredentialsRefusesBothConnectionsWithoutThem(t *testing.T) {
	server := testbroker.New(t, testbroker.Options{Username: brokerUser, Password: brokerPassword})

	_, err := dial(t, dialOptions(server.URL(), nil), refusedWithin)
	require.Error(t, err, "the publishing connection connected anonymously")
	t.Logf("publishing connection: %v", err)

	_, err = hagobroker.DialReaderForTest(context.Background(), refusedWithin, dialOptions(server.URL(), nil).Options)
	require.Error(t, err, "the read connection connected anonymously")
	// Without the last attempt's error this would only say the deadline passed.
	// 0x86 is MQTT 5's "Bad User Name or Password".
	assert.ErrorContains(t, err, "0x86")
}

func TestABrokerRequiringCredentialsRefusesAWrongPassword(t *testing.T) {
	server := testbroker.New(t, testbroker.Options{Username: brokerUser, Password: brokerPassword})
	credentials := &hagobroker.Credentials{
		Username: brokerUser,
		Password: hagobroker.PasswordFromFile(passwordFile(t, "wrong")),
	}

	_, err := dial(t, dialOptions(server.URL(), credentials), refusedWithin)
	require.Error(t, err)
}

func TestBothConnectionsAuthenticateWithAPasswordFile(t *testing.T) {
	server := testbroker.New(t, testbroker.Options{Username: brokerUser, Password: brokerPassword})
	credentials := &hagobroker.Credentials{
		Username: brokerUser,
		Password: hagobroker.PasswordFromFile(passwordFile(t, brokerPassword)),
	}

	broker, err := dial(t, dialOptions(server.URL(), credentials), 10*time.Second)
	require.NoError(t, err)
	server.AssertBothWays(t, broker, "auth-test/file")
}

func TestBothConnectionsAuthenticateWithAPasswordFromTheEnvironment(t *testing.T) {
	server := testbroker.New(t, testbroker.Options{Username: brokerUser, Password: brokerPassword})
	t.Setenv("TEST_BROKER_PASSWORD", brokerPassword)
	credentials := &hagobroker.Credentials{
		Username: brokerUser,
		Password: hagobroker.PasswordFromEnv("TEST_BROKER_PASSWORD"),
	}

	broker, err := dial(t, dialOptions(server.URL(), credentials), 10*time.Second)
	require.NoError(t, err)
	server.AssertBothWays(t, broker, "auth-test/env")
}

func TestTheReadConnectionAuthenticatesOnItsOwn(t *testing.T) {
	// The publishing connection succeeding says nothing about the second one:
	// it is a different client, built by different code.
	server := testbroker.New(t, testbroker.Options{Username: brokerUser, Password: brokerPassword})
	credentials := &hagobroker.Credentials{
		Username: brokerUser,
		Password: hagobroker.PasswordFromFile(passwordFile(t, brokerPassword)),
	}

	closeReader, err := hagobroker.DialReaderForTest(context.Background(), 10*time.Second,
		dialOptions(server.URL(), credentials).Options)
	require.NoError(t, err)
	closeReader()
}

func TestThePublishingConnectionReportsEveryConnection(t *testing.T) {
	// The operator reports itself online on each one: the broker fires its
	// Last Will on any dropped connection.
	server := mqtttest.New(t)
	var connections atomic.Int32
	opts := dialOptions(server.URL(), nil)
	opts.OnConnectionUp = func() { connections.Add(1) }

	_, err := dial(t, opts, 10*time.Second)
	require.NoError(t, err)
	require.Eventually(t, func() bool { return connections.Load() == 1 }, 5*time.Second, 10*time.Millisecond)

	server.KillConnection(t, opts.ClientID)
	require.Eventually(t, func() bool { return connections.Load() == 2 }, 15*time.Second, 20*time.Millisecond,
		"no callback for the reconnect")
}

func TestAPasswordFileIsReadAgainOnEveryConnect(t *testing.T) {
	// A Secret mounted as a volume is updated in place, so a rotated password
	// takes effect at the next reconnect rather than the next restart.
	path := passwordFile(t, "first")
	password := hagobroker.PasswordFromFile(path)

	first, err := password()
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, []byte("second"), 0o600))
	second, err := password()
	require.NoError(t, err)

	assert.Equal(t, []string{"first", "second"}, []string{first, second})
}

func TestAMissingPasswordFileIsAnErrorNotAnEmptyPassword(t *testing.T) {
	_, err := hagobroker.PasswordFromFile(filepath.Join(t.TempDir(), "absent"))()
	require.Error(t, err)
}

func TestAnUnsetPasswordVariableIsAnErrorNotAnEmptyPassword(t *testing.T) {
	_, err := hagobroker.PasswordFromEnv("TEST_BROKER_PASSWORD_UNSET")()
	require.Error(t, err)
}
