// Package config holds the operator's configuration and its validation.
package config

import (
	"fmt"
	"net/url"
	"time"
)

// Config is everything the operator needs to connect the two sides.
type Config struct {
	// Broker is the MQTT broker URL, for example tcp://mosquitto:1883.
	Broker string
	// ClientID identifies this operator on the broker.
	ClientID string
	// DiscoveryPrefix is where Home Assistant reads MQTT discovery configs.
	DiscoveryPrefix string
	// SweepSettle is how long to wait for the retained-config burst to go
	// quiet before deciding which configs are orphaned.
	SweepSettle time.Duration
	// SweepAllowEmpty permits the orphan sweep to run when no bindings exist.
	// Off by default, because that state usually means an unsynced cache
	// rather than an empty cluster.
	SweepAllowEmpty bool

	// BrokerUsername authenticates both broker connections. Empty connects
	// anonymously.
	BrokerUsername string
	// BrokerPasswordFile holds the password, read on every connection attempt.
	BrokerPasswordFile string
	// BrokerPasswordInEnv says the password is in the PasswordEnv variable.
	// The password itself is never held here, so no log of a Config can carry
	// it.
	BrokerPasswordInEnv bool
	// BrokerCAFile holds PEM certificate authorities both connections trust,
	// for a broker whose certificate a private CA signed.
	BrokerCAFile string

	// HAURL is Home Assistant's base URL. Mirroring runs only when it is
	// set.
	HAURL string
	// HATokenFile holds a long-lived access token, mounted from a Secret.
	HATokenFile string
	// HAControl lets mirrored devices that ask for it be operated from
	// Kubernetes.
	HAControl bool
	// HASyncInterval batches entity changes into reconciles.
	HASyncInterval time.Duration
}

// PasswordEnv is the environment variable a broker password may be given in.
// There is no flag for the password itself: a flag's value is visible to
// anyone who can list processes or read the pod spec.
const PasswordEnv = "KUBEASSISTANT_BROKER_PASSWORD"

// UsernameEnv is the environment variable --broker-username defaults to, so a
// Secret can supply both halves the same way.
const UsernameEnv = "KUBEASSISTANT_BROKER_USERNAME"

// brokerSchemes are the URL schemes both broker connections dial: plain TCP,
// and TLS. Websockets would reach the read connection's client and are not
// tested through homeassistant-go's, so they are refused rather than
// half-supported.
var brokerSchemes = map[string]bool{"tcp": true, "mqtt": true, "mqtts": true, "ssl": true, "tls": true}

// tlsSchemes are the brokerSchemes that dial TLS.
var tlsSchemes = map[string]bool{"mqtts": true, "ssl": true, "tls": true}

// Mirroring reports whether Home Assistant devices are mirrored into the
// cluster.
func (c Config) Mirroring() bool { return c.HAURL != "" }

// Defaults returns a configuration with the conservative defaults.
func Defaults() Config {
	return Config{
		Broker:          "tcp://localhost:1883",
		ClientID:        "kubeassistant",
		DiscoveryPrefix: "homeassistant",
		SweepSettle:     3 * time.Second,
		HASyncInterval:  5 * time.Second,
	}
}

// Validate reports why the configuration cannot be used, if it cannot.
func (c Config) Validate() error {
	if err := validateBroker(c.Broker); err != nil {
		return err
	}
	if c.DiscoveryPrefix == "" {
		return fmt.Errorf("discovery prefix is required")
	}
	if c.BrokerCAFile != "" {
		// validateBroker has checked the URL parses.
		if u, _ := url.Parse(c.Broker); !tlsSchemes[u.Scheme] {
			return fmt.Errorf("--broker-ca-file needs a TLS broker URL (mqtts, ssl or tls), not %s", u.Scheme)
		}
	}
	if err := c.validateCredentials(); err != nil {
		return err
	}
	return c.validateMirroring()
}

// validateBroker never quotes the URL back: it may hold a password.
func validateBroker(broker string) error {
	if broker == "" {
		return fmt.Errorf("broker URL is required")
	}
	u, err := url.Parse(broker)
	if err != nil {
		return fmt.Errorf("broker URL does not parse")
	}
	if u.User != nil {
		return fmt.Errorf("broker URL carries credentials: use --broker-username and %s or --broker-password-file",
			PasswordEnv)
	}
	if !brokerSchemes[u.Scheme] {
		return fmt.Errorf("broker URL scheme %q is not one of tcp, mqtt, mqtts, ssl or tls", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("broker URL names no host")
	}
	return nil
}

func (c Config) validateCredentials() error {
	hasPassword := c.BrokerPasswordFile != "" || c.BrokerPasswordInEnv
	if c.BrokerPasswordFile != "" && c.BrokerPasswordInEnv {
		return fmt.Errorf("the broker password is given twice, in --broker-password-file and in %s", PasswordEnv)
	}
	if hasPassword && c.BrokerUsername == "" {
		return fmt.Errorf("a broker password is given without --broker-username")
	}
	return nil
}

// validateMirroring checks the Home Assistant connection mirroring uses.
func (c Config) validateMirroring() error {
	if c.HAURL == "" {
		if c.HATokenFile != "" || c.HAControl {
			return fmt.Errorf("--ha-token-file and --ha-control need --ha-url")
		}
		return nil
	}
	if u, err := url.Parse(c.HAURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("--ha-url %q is not an http(s) URL", c.HAURL)
	}
	if c.HATokenFile == "" {
		return fmt.Errorf("--ha-url needs --ha-token-file, a long-lived access token")
	}
	if c.HASyncInterval <= 0 {
		return fmt.Errorf("--ha-sync-interval must be positive")
	}
	return nil
}
