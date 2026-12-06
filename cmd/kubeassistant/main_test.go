package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	"github.com/taumatix/kubeassistant/internal/config"
	"github.com/taumatix/kubeassistant/internal/controller"
)

func TestTheBrokerConnectionCarriesTheOperatorsLastWill(t *testing.T) {
	// Without it a killed leader would leave every device looking available.
	opts := dialOptions(config.Defaults(), nil)
	require.NotNil(t, opts.Will)
	assert.Equal(t, controller.OperatorWill(), opts.Will)
}

func TestTheHomeAssistantConnectionRunsOnTheLeaderOnly(t *testing.T) {
	// A standby must not hold a second WebSocket connection to Home
	// Assistant or act on what it reports.
	var connection manager.Runnable = leaderOnly(func(context.Context) error { return nil })
	elected, ok := connection.(manager.LeaderElectionRunnable)
	require.True(t, ok, "the connection does not say whether it needs leader election")
	assert.True(t, elected.NeedLeaderElection())
}

func TestLogsAreProductionJSONByDefault(t *testing.T) {
	// Development mode logs human-readable text at debug level with stack
	// traces on warnings; a cluster's log pipeline wants JSON. --zap-devel
	// turns it back on.
	assert.False(t, loggerOptions().Development)
}

func TestAnAnonymousConfigurationSendsNoCredentials(t *testing.T) {
	assert.Nil(t, brokerCredentials(config.Defaults()))
}

func TestThePasswordComesFromTheFileItNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "password")
	require.NoError(t, os.WriteFile(path, []byte("from-file\n"), 0o600))
	cfg := config.Defaults()
	cfg.BrokerUsername, cfg.BrokerPasswordFile = "ka", path

	auth, err := brokerCredentials(cfg).GetAuthentication(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "ka", auth.Username)
	assert.Equal(t, "from-file", auth.Password)
}

func TestThePasswordComesFromTheEnvironment(t *testing.T) {
	t.Setenv(config.PasswordEnv, "from-env")
	cfg := config.Defaults()
	cfg.BrokerUsername, cfg.BrokerPasswordInEnv = "ka", true

	auth, err := brokerCredentials(cfg).GetAuthentication(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "from-env", auth.Password)
}
