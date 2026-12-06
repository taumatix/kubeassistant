package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultsAreValid(t *testing.T) {
	assert.NoError(t, Defaults().Validate())
}

func TestValidateRequiresTheEssentials(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Config)
	}{
		{name: "no broker", mutate: func(c *Config) { c.Broker = "" }},
		{name: "no discovery prefix", mutate: func(c *Config) { c.DiscoveryPrefix = "" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := Defaults()
			tc.mutate(&c)
			assert.Error(t, c.Validate())
		})
	}
}

func TestValidateRefusesAnUnusableBrokerURL(t *testing.T) {
	cases := map[string]string{
		"credentials in the URL":                                "tcp://user:secret@mosquitto:1883",
		"a scheme MQTT clients do not dial":                     "http://mosquitto:1883",
		"websockets, which homeassistant-go is not tested over": "wss://mosquitto:443",
		"no host": "tcp://",
	}
	for name, broker := range cases {
		t.Run(name, func(t *testing.T) {
			c := Defaults()
			c.Broker = broker
			assert.Error(t, c.Validate())
		})
	}
}

func TestValidateAcceptsPlainAndTLSSchemes(t *testing.T) {
	for _, broker := range []string{
		"tcp://mosquitto:1883", "mqtt://mosquitto:1883",
		"mqtts://mosquitto:8883", "ssl://mosquitto:8883", "tls://mosquitto:8883",
	} {
		c := Defaults()
		c.Broker = broker
		assert.NoError(t, c.Validate(), broker)
	}
}

func TestTheCredentialsErrorDoesNotEchoTheURL(t *testing.T) {
	// The URL is the one place a password could reach this error, and errors
	// are logged.
	c := Defaults()
	c.Broker = "tcp://user:hunter2@mosquitto:1883"
	err := c.Validate()
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "hunter2")
}

func TestValidateCredentials(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Config)
		valid  bool
	}{
		{name: "anonymous", mutate: func(*Config) {}, valid: true},
		{name: "a username alone", mutate: func(c *Config) { c.BrokerUsername = "ka" }, valid: true},
		{name: "a username and a password file", valid: true, mutate: func(c *Config) {
			c.BrokerUsername, c.BrokerPasswordFile = "ka", "/etc/broker/password"
		}},
		{name: "a username and a password in the environment", valid: true, mutate: func(c *Config) {
			c.BrokerUsername, c.BrokerPasswordInEnv = "ka", true
		}},
		{name: "a password file without a username", mutate: func(c *Config) {
			c.BrokerPasswordFile = "/etc/broker/password"
		}},
		{name: "a password in the environment without a username", mutate: func(c *Config) {
			c.BrokerPasswordInEnv = true
		}},
		{name: "two password sources", mutate: func(c *Config) {
			c.BrokerUsername, c.BrokerPasswordFile, c.BrokerPasswordInEnv = "ka", "/etc/broker/password", true
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := Defaults()
			tc.mutate(&c)
			if tc.valid {
				assert.NoError(t, c.Validate())
			} else {
				assert.Error(t, c.Validate())
			}
		})
	}
}

func TestACAFileNeedsATLSBroker(t *testing.T) {
	// A CA file for a plain TCP broker is a misconfiguration that would
	// otherwise look like it worked: the connection is simply unencrypted.
	c := Defaults()
	c.BrokerCAFile = "/etc/broker/ca.crt"
	c.Broker = "tcp://mosquitto:1883"
	assert.Error(t, c.Validate())

	c.Broker = "mqtts://mosquitto:8883"
	assert.NoError(t, c.Validate())
}

func TestSweepAllowEmptyDefaultsOff(t *testing.T) {
	// Defaulting this on would let an unsynced informer cache clear every
	// device we serve on startup.
	assert.False(t, Defaults().SweepAllowEmpty)
}

func TestMirroringIsOptionalAndControlIsOff(t *testing.T) {
	c := Defaults()
	assert.False(t, c.Mirroring())
	assert.False(t, c.HAControl, "operating devices from Kubernetes is opt-in")
	assert.NoError(t, c.Validate())
}

func TestValidateMirroring(t *testing.T) {
	with := func(change func(*Config)) Config {
		c := Defaults()
		c.HAURL, c.HATokenFile = "http://homeassistant:8123", "/var/run/secrets/ha/token"
		change(&c)
		return c
	}
	assert.NoError(t, with(func(*Config) {}).Validate())
	assert.NoError(t, with(func(c *Config) { c.HAControl = true }).Validate())

	for name, c := range map[string]Config{
		"a URL without a token": with(func(c *Config) { c.HATokenFile = "" }),
		"not an http URL":       with(func(c *Config) { c.HAURL = "homeassistant:8123" }),
		"a websocket URL":       with(func(c *Config) { c.HAURL = "ws://homeassistant:8123" }),
		"control without a URL": with(func(c *Config) { c.HAURL, c.HATokenFile, c.HAControl = "", "", true }),
		"a token without a URL": with(func(c *Config) { c.HAURL = "" }),
		"a zero sync interval":  with(func(c *Config) { c.HASyncInterval = 0 }),
	} {
		assert.Error(t, c.Validate(), name)
	}
}
