package njt

import (
	"sync"
	"time"
)

// QuotaGuard enforces NJ Transit's per-credential daily limits, which the agency
// applies but does NOT surface in the API contract (see docs/OPEN-QUESTIONS.md Q3):
//
//   - Rail: only 5 token generations per day.
//   - Bus:  40,000 vehicle/current-data requests per day; 10 full-schedule per day.
//
// Exceeding a limit blocks the credential until midnight. Because all devices
// share one backend credential, this guard is the single chokepoint that keeps us
// under the cap. Counts reset at local midnight in the configured location.
type QuotaGuard struct {
	mu     sync.Mutex
	loc    *time.Location
	day    string           // current day key, e.g. "2026-06-16"
	counts map[string]int   // resource -> count used today
	limits map[string]int   // resource -> daily cap
	now    func() time.Time // injectable clock for tests
}

// Resource keys tracked by the guard.
const (
	ResourceRailToken   = "rail_token"
	ResourceBusVehicle  = "bus_vehicle"
	ResourceBusSchedule = "bus_schedule"
)

// DefaultLimits reflects the documented NJ Transit caps.
func DefaultLimits() map[string]int {
	return map[string]int{
		ResourceRailToken:   5,
		ResourceBusVehicle:  40000,
		ResourceBusSchedule: 10,
	}
}

// NewQuotaGuard builds a guard with the given limits and timezone. If loc is nil,
// time.Local is used. If now is nil, time.Now is used.
func NewQuotaGuard(limits map[string]int, loc *time.Location, now func() time.Time) *QuotaGuard {
	if loc == nil {
		loc = time.Local
	}
	if now == nil {
		now = time.Now
	}
	cp := make(map[string]int, len(limits))
	for k, v := range limits {
		cp[k] = v
	}
	return &QuotaGuard{
		loc:    loc,
		counts: make(map[string]int),
		limits: cp,
		now:    now,
	}
}

// rollover resets counts when the day changes. Caller must hold the lock.
func (g *QuotaGuard) rollover() {
	today := g.now().In(g.loc).Format("2006-01-02")
	if today != g.day {
		g.day = today
		g.counts = make(map[string]int)
	}
}

// Allow reports whether one more request against resource is within the daily
// cap, and if so reserves it. Unknown resources are always allowed (untracked).
func (g *QuotaGuard) Allow(resource string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.rollover()

	limit, tracked := g.limits[resource]
	if !tracked {
		return true
	}
	if g.counts[resource] >= limit {
		return false
	}
	g.counts[resource]++
	return true
}

// Remaining returns how many requests are left today for resource. Untracked
// resources report -1 (unlimited).
func (g *QuotaGuard) Remaining(resource string) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.rollover()

	limit, tracked := g.limits[resource]
	if !tracked {
		return -1
	}
	rem := limit - g.counts[resource]
	if rem < 0 {
		rem = 0
	}
	return rem
}
