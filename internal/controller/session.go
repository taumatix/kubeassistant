package controller

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	hamqtt "github.com/taumatix/homeassistant-go/mqtt"

	"github.com/taumatix/kubeassistant/internal/hadevice"
	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// OperatorWill is the Last Will the leader's publishing connection carries. It
// covers the terminations that never reach Session's shutdown: SIGKILL, an OOM
// kill, a lost node. Without it Home Assistant would keep showing every entity
// as available long after the process died.
func OperatorWill() *hamqtt.Will {
	return &hamqtt.Will{
		Topic:   hadevice.OperatorAvailabilityTopic,
		Payload: []byte(hadevice.PayloadOffline),
		QoS:     1,
		Retain:  true,
	}
}

// ConnectedBroker is a broker connection the session owns and closes.
type ConnectedBroker interface {
	mqttbroker.Broker
	// Close disconnects cleanly, so the broker does not publish the Last Will.
	Close(ctx context.Context) error
}

// Default timeouts of a Session.
const (
	defaultDialTimeout = 30 * time.Second
	shutdownTimeout    = 5 * time.Second
)

// Session is the elected leader's broker connection.
//
// Only the leader connects. A standby with a connection would hold a Last Will
// on the operator's availability topic, and its death would mark every device
// unavailable while the leader still serves them; it would also publish
// offline over the leader on a clean stop. Connecting in a leader-election
// Runnable makes both impossible rather than avoided.
type Session struct {
	// Dial opens the connection, with the Last Will set. The client calls
	// onConnectionUp on every connection, the first and each reconnect.
	Dial func(ctx context.Context, onConnectionUp func()) (ConnectedBroker, error)
	// Broker is handed the connection once online is published, and is what
	// every other part of the operator publishes and subscribes through.
	Broker *mqttbroker.Deferred
	// DiscoveryPrefix is where Home Assistant reads discovery configs.
	DiscoveryPrefix string
	// Resync, if set, is triggered on every reconnect, so every binding
	// republishes to a broker that may have restarted without its retained
	// messages.
	Resync interface{ Trigger() }
	// DialTimeout bounds connecting. Zero is 30 seconds.
	DialTimeout time.Duration
	Log         logr.Logger

	// mu orders a reconnect's online against shutdown's offline, so a late
	// reconnect can never leave online retained after offline.
	mu          sync.Mutex
	live        *hadevice.Publisher
	connections int
	stopping    bool
}

// NeedLeaderElection keeps the session off standby replicas.
func (s *Session) NeedLeaderElection() bool { return true }

// connectionUp handles every (re)connection of the leader's client.
//
// The broker publishes the operator's Last Will, a retained offline on the
// topic every device lists, whenever the connection drops without a
// DISCONNECT, not only when the process dies. The client reconnects by itself,
// so each connection reports online again, or one network blip would leave
// every entity unavailable. From the second connection on it also triggers a
// resync: the broker may have restarted and forgotten every retained config
// and state. The first connection needs neither, since Start reports online
// once the dial returns and every binding is about to reconcile.
func (s *Session) connectionUp(ctx context.Context) func() {
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.connections++
		if s.stopping {
			return
		}
		if s.live != nil {
			publishing, cancel := context.WithTimeout(ctx, shutdownTimeout)
			defer cancel()
			if err := s.live.ReportOperatorAvailability(publishing, true); err != nil {
				s.Log.Error(err, "reporting online after reconnecting")
			}
		}
		if s.connections > 1 && s.Resync != nil {
			s.Resync.Trigger()
		}
	}
}

// Start connects, reports the operator online, and on stop reports it offline
// and disconnects.
//
// A failure to connect is returned, which stops the manager: a leader that
// cannot reach the broker holds the lease and serves nothing, so it is better
// restarted.
func (s *Session) Start(ctx context.Context) error {
	timeout := s.DialTimeout
	if timeout == 0 {
		timeout = defaultDialTimeout
	}
	dialing, cancel := context.WithTimeout(ctx, timeout)
	broker, err := s.Dial(dialing, s.connectionUp(ctx))
	cancel()
	if err != nil {
		return fmt.Errorf("connecting to the broker: %w", err)
	}

	// Reported before the connection is shared, so no device can be announced
	// ahead of the availability it lists.
	publisher := hadevice.NewPublisher(broker, s.DiscoveryPrefix)
	s.mu.Lock()
	err = publisher.ReportOperatorAvailability(ctx, true)
	if err == nil {
		s.live = publisher
	}
	s.mu.Unlock()
	if err != nil {
		s.close(ctx, broker)
		return fmt.Errorf("reporting availability: %w", err)
	}
	s.Broker.Connect(broker)
	s.Log.Info("connected to the broker as leader")

	<-ctx.Done()

	// ctx is cancelled now; the last two messages need a context that is not.
	shutdown, cancelShutdown := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancelShutdown()
	s.mu.Lock()
	s.stopping = true
	if err := publisher.ReportOperatorAvailability(shutdown, false); err != nil {
		s.Log.Error(err, "reporting offline on shutdown")
	}
	s.mu.Unlock()
	s.close(ctx, broker)
	return nil
}

func (s *Session) close(ctx context.Context, broker ConnectedBroker) {
	closing, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := broker.Close(closing); err != nil {
		s.Log.Error(err, "disconnecting from the broker")
	}
}

var _ manager.LeaderElectionRunnable = (*Session)(nil)
