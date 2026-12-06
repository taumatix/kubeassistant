package hagobroker

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	hamqtt "github.com/taumatix/homeassistant-go/mqtt"
)

// Credentials authenticate both broker connections.
//
// The password is fetched on every connection attempt and held nowhere else,
// so it never sits in a configuration struct a log line could print, and a
// rotated Secret takes effect at the next reconnect.
type Credentials struct {
	Username string
	// Password returns the password. Nil sends a username alone.
	Password func() (string, error)
}

// PasswordFromFile reads the password from path on every call. One trailing
// newline is dropped, since most ways of writing a file leave one.
func PasswordFromFile(path string) func() (string, error) {
	return func() (string, error) {
		content, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("reading the broker password file: %w", err)
		}
		return strings.TrimSuffix(strings.TrimSuffix(string(content), "\n"), "\r"), nil
	}
}

// PasswordFromEnv reads the password from the environment variable name. An
// unset variable is an error: connecting with an empty password would turn a
// missing Secret into a confusing "not authorized".
func PasswordFromEnv(name string) func() (string, error) {
	return func() (string, error) {
		password, ok := os.LookupEnv(name)
		if !ok {
			return "", fmt.Errorf("the broker password variable %s is not set", name)
		}
		return password, nil
	}
}

func (c *Credentials) password() (string, error) {
	if c.Password == nil {
		return "", nil
	}
	return c.Password()
}

// GetAuthentication satisfies homeassistant-go's AuthenticatorInterface.
//
// homeassistant-go v1.0.0 turns ExpiresAt into the MQTT 5 session expiry
// interval of the CONNECT it sends, replacing the 60 seconds it uses for an
// anonymous connection. Static credentials do not expire, so ExpiresAt is set
// to keep about the same 60 seconds rather than to describe the credentials.
func (c *Credentials) GetAuthentication(context.Context) (*hamqtt.AuthenticationData, error) {
	password, err := c.password()
	if err != nil {
		return nil, err
	}
	return &hamqtt.AuthenticationData{
		Username:  c.Username,
		Password:  password,
		ExpiresAt: time.Now().Add(sessionExpirySeconds * time.Second),
	}, nil
}

var _ hamqtt.AuthenticatorInterface = (*Credentials)(nil)
