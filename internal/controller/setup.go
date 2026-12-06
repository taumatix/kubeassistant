package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	"github.com/taumatix/kubeassistant/internal/fieldschema"
	"github.com/taumatix/kubeassistant/internal/hadevice"
	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// Options are what the binding controller needs beyond the manager.
type Options struct {
	Publisher *hadevice.Publisher
	// Broker delivers commands from Home Assistant.
	Broker mqttbroker.Broker
	// Published is shared with the orphan sweep.
	Published *DeviceSet
	// Resync, if set, requeues every binding when triggered.
	Resync *Resync
}

// Setup registers the binding controller and the command subscription with
// the manager. It is the whole of the operator's wiring between the API
// server and MQTT, shared by cmd/kubeassistant and the end-to-end tests so
// that what is tested is what runs.
func Setup(mgr ctrl.Manager, opts Options) error {
	_, err := setup(mgr, opts)
	return err
}

// setup is Setup, returning the binding reconciler for tests to observe.
func setup(mgr ctrl.Manager, opts Options) (*BindingReconciler, error) {
	schemas, err := fieldschema.NewResolverForConfig(mgr.GetConfig())
	if err != nil {
		return nil, err
	}
	router := NewCommandRouter(mgr.GetClient(), mgr.GetEventRecorder("kubeassistant"), schemas)
	reconciler := &BindingReconciler{
		Client:     mgr.GetClient(),
		RESTMapper: mgr.GetRESTMapper(),
		Access:     &SelfAccessReviewer{Client: mgr.GetClient()},
		Schemas:    schemas,
		Publisher:  opts.Publisher,
		Router:     router,
		Published:  opts.Published,
		Recorder:   mgr.GetEventRecorder("kubeassistant"),
	}
	if err := reconciler.SetupWithManager(mgr, opts.Resync); err != nil {
		return nil, fmt.Errorf("registering the binding controller: %w", err)
	}

	// Commands write to the cluster, so exactly one replica may take them.
	commandLog := mgr.GetLogger().WithName("commands")
	commands := leaderOnly(func(ctx context.Context) error {
		unsubscribe, err := subscribeCommands(ctx, router, opts.Broker, firstSubscribeRetry, commandLog)
		if err != nil {
			// Only the context ends the retries: this is shutdown.
			return nil
		}
		<-ctx.Done()
		// The session may already have closed the connection under us, which
		// drops the subscription anyway.
		if err := unsubscribe(context.WithoutCancel(ctx)); err != nil {
			commandLog.V(1).Info("unsubscribing from commands on shutdown", "error", err.Error())
		}
		return nil
	})
	if err := mgr.Add(commands); err != nil {
		return nil, fmt.Errorf("registering the command subscription: %w", err)
	}
	return reconciler, nil
}

// Retry delays of a refused command subscription.
const (
	firstSubscribeRetry = time.Second
	maxSubscribeRetry   = 30 * time.Second
)

// subscribeCommands subscribes the router, retrying a refusal until it works
// or ctx ends.
//
// Returning the refusal would stop the manager, and a restarted process asks
// the same broker the same question; with leader election it also hands the
// lease over for nothing. Every refusal is logged, since a leader that is not
// listening serves switches that do nothing.
func subscribeCommands(
	ctx context.Context,
	router *CommandRouter,
	broker mqttbroker.Broker,
	firstDelay time.Duration,
	log logr.Logger,
) (mqttbroker.Unsubscribe, error) {
	for delay := firstDelay; ; delay = min(delay*2, maxSubscribeRetry) {
		unsubscribe, err := router.Subscribe(ctx, broker)
		if err == nil {
			return unsubscribe, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		log.Error(err, "subscribing to commands failed; Home Assistant's commands are not being received",
			"retryIn", delay)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
}

// OperatorOptions configure SetupOperator.
type OperatorOptions struct {
	// Dial connects to the broker with the operator's Last Will set, and has
	// the client call onConnectionUp on every (re)connection. It runs on the
	// elected leader only.
	Dial func(ctx context.Context, onConnectionUp func()) (ConnectedBroker, error)
	// DiscoveryPrefix is where Home Assistant reads discovery configs.
	DiscoveryPrefix string
	// Sweep configures the orphan sweep; its DiscoveryPrefix is ignored in
	// favour of the one above.
	Sweep SweepOptions
	Log   logr.Logger
}

// SetupOperator registers everything the operator runs: the leader's broker
// session, the binding controller, the command subscription and the orphan
// sweep. It is what cmd/kubeassistant runs, and what the leader election tests
// run twice.
//
// Every part that touches MQTT is a leader-election Runnable and reaches the
// broker through one Deferred that only the leader's session connects, so a
// standby replica holds no connection at all.
func SetupOperator(mgr ctrl.Manager, opts OperatorOptions) error {
	broker := mqttbroker.NewDeferred()
	publisher := hadevice.NewPublisher(broker, opts.DiscoveryPrefix)
	published := NewDeviceSet()
	// The session triggers it on a reconnect; the binding controller, which
	// runs on the leader only too, requeues every binding.
	resync := NewResync()

	if err := mgr.Add(&Session{
		Dial:            opts.Dial,
		Broker:          broker,
		DiscoveryPrefix: opts.DiscoveryPrefix,
		Resync:          resync,
		Log:             opts.Log.WithName("session"),
	}); err != nil {
		return fmt.Errorf("registering the broker session: %w", err)
	}
	if err := Setup(mgr, Options{Publisher: publisher, Broker: broker, Published: published, Resync: resync}); err != nil {
		return err
	}

	sweepOptions := opts.Sweep
	sweepOptions.DiscoveryPrefix = opts.DiscoveryPrefix
	inventory := &BindingInventory{Reader: mgr.GetCache(), Published: published}
	sweepLog := opts.Log.WithName("sweep")
	sweep := leaderOnly(func(ctx context.Context) error {
		sweepOrphans(ctx, mgr, inventory, broker, publisher, sweepOptions, sweepLog)
		return nil
	})
	if err := mgr.Add(sweep); err != nil {
		return fmt.Errorf("registering the orphan sweep: %w", err)
	}
	return nil
}

// sweepOrphans clears retained discovery configs that no binding accounts
// for.
//
// It runs only after the informer cache has synced. Sweeping against an
// unsynced cache would read "no bindings exist" and clear every entity we
// serve, which is why the sweep also refuses that state by default. Nothing
// here is fatal: a refused sweep leaves stale entities in Home Assistant, which
// is recoverable, and crash-looping the operator is not an improvement.
func sweepOrphans(
	ctx context.Context,
	mgr ctrl.Manager,
	inventory Inventory,
	broker mqttbroker.Broker,
	publisher *hadevice.Publisher,
	opts SweepOptions,
	log logr.Logger,
) {
	if !mgr.GetCache().WaitForCacheSync(ctx) {
		log.Info("cache did not sync; skipping the orphan sweep")
		return
	}
	deleted, err := Sweep(ctx, inventory, broker, publisher, opts)
	if err != nil {
		log.Error(err, "orphan sweep did not run")
		return
	}
	if len(deleted) > 0 {
		log.Info("cleared orphaned discovery configs", "devices", deleted)
	}
}

// leaderOnly is a Runnable for the elected leader alone. controller-runtime
// already treats a Runnable that does not say as leader-only; saying it keeps
// that from resting on a default.
type leaderOnly func(ctx context.Context) error

func (f leaderOnly) Start(ctx context.Context) error { return f(ctx) }

func (leaderOnly) NeedLeaderElection() bool { return true }

var _ manager.LeaderElectionRunnable = leaderOnly(nil)
