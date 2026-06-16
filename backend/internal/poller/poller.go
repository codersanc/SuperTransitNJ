// Package poller periodically pulls departures from NJ Transit, reconciles them,
// and writes them to the cache. Centralizing polling here is what lets thousands
// of devices share one credential without breaching NJ Transit's daily caps.
package poller

import (
	"context"
	"log/slog"
	"time"

	"github.com/codersanc/SuperTransitNJ/backend/internal/store"
	"github.com/codersanc/SuperTransitNJ/backend/internal/transit"
)

// DepartureSource is satisfied by njt.RailClient and njt.BusClient.
type DepartureSource interface {
	StationDepartures(ctx context.Context, station string) ([]transit.RawDeparture, error)
}

// Poller refreshes a fixed set of stations on an interval.
type Poller struct {
	source   DepartureSource
	store    store.Store
	stations []string
	interval time.Duration
	log      *slog.Logger
	now      func() time.Time
}

// New builds a poller. now defaults to time.Now if nil.
func New(source DepartureSource, st store.Store, stations []string, interval time.Duration, log *slog.Logger, now func() time.Time) *Poller {
	if now == nil {
		now = time.Now
	}
	if log == nil {
		log = slog.Default()
	}
	return &Poller{source: source, store: st, stations: stations, interval: interval, log: log, now: now}
}

// Run polls once immediately, then on each tick until ctx is cancelled.
func (p *Poller) Run(ctx context.Context) {
	p.pollAll(ctx)
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.pollAll(ctx)
		}
	}
}

// pollAll refreshes every configured station; a failure on one does not stop the
// others (the cache keeps the last good snapshot).
func (p *Poller) pollAll(ctx context.Context) {
	for _, station := range p.stations {
		p.pollStation(ctx, station)
	}
}

func (p *Poller) pollStation(ctx context.Context, station string) {
	raws, err := p.source.StationDepartures(ctx, station)
	if err != nil {
		p.log.Warn("poll station failed", "station", station, "err", err)
		return
	}
	deps := transit.Reconcile(raws, p.now())
	p.store.PutDepartures(station, deps)
	p.log.Debug("polled station", "station", station, "departures", len(deps))
}
