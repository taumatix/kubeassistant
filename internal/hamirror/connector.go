package hamirror

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/taumatix/homeassistant-go/api"
)

// ErrDisconnected is returned for a service call while no connection is up.
var ErrDisconnected = errors.New("not connected to Home Assistant")

// registryEvents trigger a re-read of the registries. Their bodies are not
// parsed: re-reading is simpler than applying each kind of change, and these
// events are rare. The names are Home Assistant 2026.11.3's
// (homeassistant/helpers/*_registry.py), all on its subscribe allowlist
// (auth/permissions/events.py).
var registryEvents = []string{
	"device_registry_updated",
	"entity_registry_updated",
	"area_registry_updated",
	"label_registry_updated",
}

// Connector keeps a WebSocket connection to Home Assistant, feeds a Store, and
// makes service calls.
type Connector struct {
	Client *api.Client
	Store  *Store
	Log    *slog.Logger
	// MinBackoff and MaxBackoff bound the wait between reconnects.
	MinBackoff, MaxBackoff time.Duration
	// RegistrySettle coalesces a burst of registry events into one re-read.
	RegistrySettle time.Duration

	mu   sync.RWMutex
	conn *api.WSConn
}

// NewConnector connects to the Home Assistant at baseURL with token.
func NewConnector(baseURL, token string, store *Store, log *slog.Logger) *Connector {
	return &Connector{
		Client:         api.NewClient(api.WithBaseURL(baseURL), api.WithAuthToken(token)),
		Store:          store,
		Log:            log,
		MinBackoff:     time.Second,
		MaxBackoff:     time.Minute,
		RegistrySettle: 500 * time.Millisecond,
	}
}

// Run connects and keeps the store current until ctx ends, reconnecting with
// backoff. It returns only when ctx is done.
func (c *Connector) Run(ctx context.Context) error {
	backoff := c.MinBackoff
	for {
		started := time.Now()
		err := c.session(ctx)
		c.Store.SetDisconnected()
		if ctx.Err() != nil {
			return nil
		}
		if time.Since(started) > c.MaxBackoff {
			backoff = c.MinBackoff
		}
		c.Log.Error("Home Assistant connection lost; reconnecting", "error", err, "in", backoff)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, c.MaxBackoff)
	}
}

func (c *Connector) session(ctx context.Context) error {
	conn, err := c.Client.ConnectWebSocket(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	// Subscribe before reading, so nothing changes unseen in between.
	reload := make(chan struct{}, 1)
	if _, err := conn.SubscribeEvents(ctx, "state_changed", func(event api.WSEvent) {
		changed, err := event.StateChanged()
		if err != nil {
			return
		}
		c.Store.SetState(changed.EntityID, changed.NewState)
	}); err != nil {
		return fmt.Errorf("subscribing to state_changed: %w", err)
	}
	for _, eventType := range registryEvents {
		if _, err := conn.SubscribeEvents(ctx, eventType, func(api.WSEvent) {
			select {
			case reload <- struct{}{}:
			default:
			}
		}); err != nil {
			return fmt.Errorf("subscribing to %s: %w", eventType, err)
		}
	}

	registry, err := readRegistry(ctx, conn)
	if err != nil {
		return err
	}
	states, err := conn.GetStates(ctx)
	if err != nil {
		return fmt.Errorf("reading states: %w", err)
	}
	c.setConn(conn)
	defer c.setConn(nil)
	c.Store.Replace(registry, states)
	c.Log.Info("connected to Home Assistant", "version", conn.HAVersion(),
		"devices", len(registry.Devices), "entities", len(registry.Entities))

	for {
		select {
		case <-conn.Done():
			return fmt.Errorf("connection closed")
		case <-ctx.Done():
			return ctx.Err()
		case <-reload:
			select {
			case <-time.After(c.RegistrySettle):
			case <-ctx.Done():
				return ctx.Err()
			}
			registry, err := readRegistry(ctx, conn)
			if err != nil {
				return err
			}
			c.Store.SetRegistry(registry)
		}
	}
}

func (c *Connector) setConn(conn *api.WSConn) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.conn = conn
}

func readRegistry(ctx context.Context, conn *api.WSConn) (*Registry, error) {
	answers := map[string]json.RawMessage{}
	for _, message := range []string{
		"config/device_registry/list",
		"config/entity_registry/list",
		"config/area_registry/list",
		"config_entries/get",
	} {
		raw, err := conn.Call(ctx, message, nil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", message, err)
		}
		answers[message] = raw
	}
	return DecodeRegistry(
		answers["config/device_registry/list"],
		answers["config/entity_registry/list"],
		answers["config/area_registry/list"],
		answers["config_entries/get"],
	)
}

// Call makes a service call on the live connection.
func (c *Connector) Call(ctx context.Context, call Call) error {
	c.mu.RLock()
	conn := c.conn
	c.mu.RUnlock()
	if conn == nil {
		return ErrDisconnected
	}
	_, err := conn.CallService(ctx, call.Domain, call.Service, call.Data, &api.WSTarget{
		EntityID: []string{call.EntityID},
	})
	if err != nil {
		var wsErr *api.WSError
		if errors.As(err, &wsErr) {
			return &ServiceError{Code: wsErr.Code, Message: wsErr.Message}
		}
		return fmt.Errorf("%w: %v", ErrDisconnected, err)
	}
	return nil
}

// ServiceError is Home Assistant refusing a service call. Unlike a transport
// error it will not go away by retrying the same call.
type ServiceError struct {
	Code, Message string
}

func (e *ServiceError) Error() string { return e.Code + ": " + e.Message }
