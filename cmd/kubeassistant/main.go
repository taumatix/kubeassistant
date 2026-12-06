// Command kubeassistant publishes Kubernetes objects to Home Assistant through
// device bindings.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/config"
	"github.com/taumatix/kubeassistant/internal/controller"
	"github.com/taumatix/kubeassistant/internal/hagobroker"
)

var scheme = runtime.NewScheme()

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(kubeassistantv1.AddToScheme(scheme))
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Defaults()
	var (
		metricsAddr             string
		probeAddr               string
		leaderElect             bool
		leaderElectionNamespace string
	)

	flag.StringVar(&cfg.Broker, "broker", cfg.Broker, "MQTT broker URL: tcp:// or mqtt://, or mqtts://, ssl:// or tls:// for TLS")
	flag.StringVar(&cfg.ClientID, "client-id", cfg.ClientID, "MQTT client id")
	flag.StringVar(&cfg.DiscoveryPrefix, "discovery-prefix", cfg.DiscoveryPrefix,
		"MQTT discovery prefix Home Assistant reads")
	flag.DurationVar(&cfg.SweepSettle, "sweep-settle", cfg.SweepSettle,
		"how long to wait for retained discovery configs to go quiet before sweeping orphans")
	flag.BoolVar(&cfg.SweepAllowEmpty, "sweep-allow-empty", cfg.SweepAllowEmpty,
		"allow the orphan sweep to run when no bindings exist; leave off unless the cluster is genuinely empty")
	flag.StringVar(&cfg.BrokerUsername, "broker-username", os.Getenv(config.UsernameEnv),
		"MQTT username for both broker connections (default $"+config.UsernameEnv+")")
	flag.StringVar(&cfg.BrokerPasswordFile, "broker-password-file", "",
		"file holding the MQTT password, read on every connect; or set $"+config.PasswordEnv)
	_, cfg.BrokerPasswordInEnv = os.LookupEnv(config.PasswordEnv)
	flag.StringVar(&cfg.BrokerCAFile, "broker-ca-file", "",
		"PEM file of certificate authorities to trust for an mqtts:// broker, besides the system's")
	flag.BoolVar(&leaderElect, "leader-elect", false,
		"elect one leader among replicas; only the leader connects to the broker")
	flag.StringVar(&leaderElectionNamespace, "leader-election-namespace", "",
		"namespace of the leader election Lease; empty is the pod's own, which needs an in-cluster run")
	flag.StringVar(&cfg.HAURL, "ha-url", cfg.HAURL,
		"Home Assistant base URL, such as http://homeassistant:8123; mirroring runs only when set")
	flag.StringVar(&cfg.HATokenFile, "ha-token-file", cfg.HATokenFile,
		"file holding a Home Assistant long-lived access token, mounted from a Secret")
	flag.BoolVar(&cfg.HAControl, "ha-control", cfg.HAControl,
		"let HomeAssistantDevice spec.entities operate devices, for mirrors that set control")
	flag.DurationVar(&cfg.HASyncInterval, "ha-sync-interval", cfg.HASyncInterval,
		"how often Home Assistant state changes are written to Kubernetes, at most")
	flag.StringVar(&metricsAddr, "metrics-bind-address", ":8080", "metrics endpoint address")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081", "health probe address")

	zapOptions := loggerOptions()
	zapOptions.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&zapOptions)))
	log := ctrl.Log.WithName("setup")

	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	// First, before anything verifies a certificate: Go loads the trust store
	// once.
	if cfg.BrokerCAFile != "" {
		if err := hagobroker.TrustCAFile(cfg.BrokerCAFile); err != nil {
			return err
		}
	}

	options := ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsserver.Options{BindAddress: metricsAddr},
		HealthProbeBindAddress: probeAddr,
	}
	if leaderElect {
		options = controller.WithLeaderElection(options, leaderElectionNamespace)
	}
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), options)
	if err != nil {
		return fmt.Errorf("building manager: %w", err)
	}

	// Without a logger homeassistant-go discards its diagnostics, including a
	// lost connection and a refused resubscribe.
	mqttLog := slog.New(logr.ToSlogHandler(ctrl.Log.WithName("mqtt")))
	if err := controller.SetupOperator(mgr, controller.OperatorOptions{
		Dial: func(ctx context.Context, onConnectionUp func()) (controller.ConnectedBroker, error) {
			opts := dialOptions(cfg, mqttLog)
			opts.OnConnectionUp = onConnectionUp
			broker, err := hagobroker.Dial(ctx, opts)
			if err != nil {
				return nil, fmt.Errorf("connecting to %s: %w", cfg.Broker, err)
			}
			return broker, nil
		},
		DiscoveryPrefix: cfg.DiscoveryPrefix,
		Sweep:           controller.SweepOptions{Settle: cfg.SweepSettle, AllowEmpty: cfg.SweepAllowEmpty},
		Log:             ctrl.Log.WithName("operator"),
	}); err != nil {
		return err
	}

	if cfg.Mirroring() {
		if err := setupMirroring(mgr, cfg, log); err != nil {
			return err
		}
	}

	// Liveness and readiness say the process is serving its probes, which a
	// standby is: it is ready to take over, and restarting it would not help.
	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		return fmt.Errorf("adding health check: %w", err)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		return fmt.Errorf("adding readiness check: %w", err)
	}

	log.Info("starting kubeassistant",
		"broker", cfg.Broker, "discoveryPrefix", cfg.DiscoveryPrefix, "leaderElect", leaderElect)

	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		return fmt.Errorf("running manager: %w", err)
	}
	return nil
}

// loggerOptions are the logging defaults: production JSON at info level, as a
// cluster's log pipeline wants. --zap-devel switches to readable text.
func loggerOptions() zap.Options {
	return zap.Options{Development: false}
}

// dialOptions are both broker connections as the configuration describes them.
func dialOptions(cfg config.Config, log *slog.Logger) hagobroker.DialOptions {
	return hagobroker.DialOptions{
		Options: hagobroker.Options{
			BrokerURL:   cfg.Broker,
			ClientID:    cfg.ClientID,
			Logger:      log,
			Credentials: brokerCredentials(cfg),
		},
		DiscoveryPrefix: cfg.DiscoveryPrefix,
		Will:            controller.OperatorWill(),
	}
}

// brokerCredentials says how both connections authenticate. Nil is anonymous.
func brokerCredentials(cfg config.Config) *hagobroker.Credentials {
	if cfg.BrokerUsername == "" {
		return nil
	}
	credentials := &hagobroker.Credentials{Username: cfg.BrokerUsername}
	switch {
	case cfg.BrokerPasswordFile != "":
		credentials.Password = hagobroker.PasswordFromFile(cfg.BrokerPasswordFile)
	case cfg.BrokerPasswordInEnv:
		credentials.Password = hagobroker.PasswordFromEnv(config.PasswordEnv)
	}
	return credentials
}
