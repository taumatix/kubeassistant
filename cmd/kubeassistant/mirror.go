package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/go-logr/logr"
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/taumatix/kubeassistant/internal/config"
	"github.com/taumatix/kubeassistant/internal/controller"
	"github.com/taumatix/kubeassistant/internal/hamirror"
)

// setupMirroring connects to Home Assistant's WebSocket API and registers the
// controllers that mirror its devices into the cluster.
func setupMirroring(mgr ctrl.Manager, cfg config.Config, log logr.Logger) error {
	token, err := readToken(cfg.HATokenFile)
	if err != nil {
		return err
	}
	store := hamirror.NewStore()
	connector := hamirror.NewConnector(cfg.HAURL, token, store,
		slog.New(logr.ToSlogHandler(ctrl.Log.WithName("homeassistant"))))
	if err := mgr.Add(leaderOnly(connector.Run)); err != nil {
		return fmt.Errorf("registering the Home Assistant connection: %w", err)
	}
	if err := controller.SetupMirror(mgr, controller.MirrorOptions{
		Store:        store,
		Caller:       connector,
		AllowControl: cfg.HAControl,
		SyncInterval: cfg.HASyncInterval,
	}); err != nil {
		return err
	}
	log.Info("mirroring Home Assistant devices", "url", cfg.HAURL, "control", cfg.HAControl)
	return nil
}

// leaderOnly is a Runnable for the elected leader alone. The Home Assistant
// connection is one: a standby holding a second WebSocket connection would
// feed a store no controller of its reads, and act on nothing it should.
// controller-runtime already treats a Runnable that does not say as
// leader-only; saying it keeps that from resting on a default.
type leaderOnly func(ctx context.Context) error

func (f leaderOnly) Start(ctx context.Context) error { return f(ctx) }

func (leaderOnly) NeedLeaderElection() bool { return true }

// readToken reads the access token. Its value never reaches a log or an
// error message.
func readToken(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading the Home Assistant token file: %w", err)
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return "", fmt.Errorf("the Home Assistant token file %s is empty", path)
	}
	return token, nil
}
