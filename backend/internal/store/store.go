// Package store caches reconciled departures and alerts so the rider-facing API
// is fast and resilient, and so we serve every device from cached data rather
// than hitting NJ Transit per request (respecting the daily caps). A Redis-backed
// implementation can replace MemoryStore later; the interface stays the same.
package store

import (
	"sync"
	"time"

	"github.com/codersanc/SuperTransitNJ/backend/internal/transit"
)

// DepartureSnapshot is a cached, timestamped set of departures for one station.
type DepartureSnapshot struct {
	Station    string              `json:"station"`
	Departures []transit.Departure `json:"departures"`
	FetchedAt  time.Time           `json:"fetchedAt"`
}

// Store is the caching contract used by the API and poller.
type Store interface {
	PutDepartures(station string, deps []transit.Departure)
	GetDepartures(station string) (DepartureSnapshot, bool)
	PutAlerts(alerts []transit.Alert)
	GetAlerts() []transit.Alert
}

// MemoryStore is a goroutine-safe in-memory Store.
type MemoryStore struct {
	mu         sync.RWMutex
	departures map[string]DepartureSnapshot
	alerts     []transit.Alert
	now        func() time.Time
}

// NewMemoryStore returns an empty store. now defaults to time.Now if nil.
func NewMemoryStore(now func() time.Time) *MemoryStore {
	if now == nil {
		now = time.Now
	}
	return &MemoryStore{
		departures: make(map[string]DepartureSnapshot),
		now:        now,
	}
}

func (m *MemoryStore) PutDepartures(station string, deps []transit.Departure) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.departures[station] = DepartureSnapshot{
		Station:    station,
		Departures: deps,
		FetchedAt:  m.now(),
	}
}

func (m *MemoryStore) GetDepartures(station string) (DepartureSnapshot, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	snap, ok := m.departures[station]
	return snap, ok
}

func (m *MemoryStore) PutAlerts(alerts []transit.Alert) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.alerts = alerts
}

func (m *MemoryStore) GetAlerts() []transit.Alert {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]transit.Alert, len(m.alerts))
	copy(out, m.alerts)
	return out
}
