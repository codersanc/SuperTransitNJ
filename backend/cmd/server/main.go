// Command server runs the SuperTransitNJ backend: it polls NJ Transit, reconciles
// departures into a "best estimate + confidence" view, caches them, and serves a
// rider-facing JSON API to the iOS app.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/codersanc/SuperTransitNJ/backend/internal/api"
	"github.com/codersanc/SuperTransitNJ/backend/internal/config"
	"github.com/codersanc/SuperTransitNJ/backend/internal/njt"
	"github.com/codersanc/SuperTransitNJ/backend/internal/poller"
	"github.com/codersanc/SuperTransitNJ/backend/internal/store"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()

	endpoints := njt.Production()
	if cfg.UseTestEndpoint {
		endpoints = njt.Test()
	}

	st := store.NewMemoryStore(nil)
	srv := api.NewServer(st)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Only start polling NJ Transit when credentials are configured. Without them
	// the API still serves /healthz and returns 404s for departures — useful for
	// running the scaffold before portal registration (docs/OPEN-QUESTIONS.md Q2).
	if cfg.HasCredentials() {
		guard := njt.NewQuotaGuard(njt.DefaultLimits(), time.Local, nil)
		creds := njt.Credentials{Username: cfg.NJTUsername, Password: cfg.NJTPassword}
		rail := njt.NewRailClient(http.DefaultClient, endpoints, creds, nil, guard)
		p := poller.New(rail, st, cfg.Stations, cfg.PollInterval, log, nil)
		go p.Run(ctx)
		log.Info("poller started", "stations", cfg.Stations, "interval", cfg.PollInterval.String(), "test_endpoint", cfg.UseTestEndpoint)
	} else {
		log.Warn("no NJ Transit credentials configured; serving API without live data (set STNJ_NJT_USERNAME/STNJ_NJT_PASSWORD)")
	}

	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("http server listening", "addr", cfg.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http server error", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
}
