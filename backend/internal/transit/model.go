// Package transit holds SuperTransitNJ's mode-agnostic domain model and the
// reconciliation logic that turns NJ Transit's imperfect feeds into a single
// "best estimate + confidence" view for riders.
//
// Design principle (see docs/PLAN.md §5): NJ Transit data is incomplete and not
// always accurate, so we never present a bare number. Every Departure carries a
// freshness timestamp and a confidence level derived from how recently the
// underlying data was updated.
package transit

import "time"

// Mode is the kind of NJ Transit service a departure belongs to.
type Mode string

const (
	ModeRail Mode = "rail"
	ModeBus  Mode = "bus"
)

// Confidence expresses how much we trust a departure's real-time fields.
type Confidence string

const (
	// ConfidenceHigh: backed by recent (≤60s) real-time data.
	ConfidenceHigh Confidence = "high"
	// ConfidenceMedium: real-time data is present but aging (≤5m).
	ConfidenceMedium Confidence = "medium"
	// ConfidenceLow: only schedule data, or real-time data is stale (>5m).
	ConfidenceLow Confidence = "low"
)

// Status is a normalized departure status across rail and bus feeds.
type Status string

const (
	StatusScheduled Status = "scheduled"
	StatusOnTime    Status = "on_time"
	StatusDelayed   Status = "delayed"
	StatusBoarding  Status = "boarding"
	StatusDeparted  Status = "departed"
	StatusCancelled Status = "cancelled"
)

// Station is a stop in either network.
type Station struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Mode Mode   `json:"mode"`
}

// Departure is the reconciled, rider-facing view of one upcoming train or bus.
//
// Track, DelayMinutes and VehicleID are pointers because NJ Transit's feeds mark
// these fields optional — they are frequently absent and we must not invent them.
type Departure struct {
	Mode          Mode       `json:"mode"`
	TripID        string     `json:"tripId"`
	Line          string     `json:"line"`
	Destination   string     `json:"destination"`
	ScheduledTime time.Time  `json:"scheduledTime"`
	Track         *string    `json:"track,omitempty"`
	Status        Status     `json:"status"`
	DelayMinutes  *int       `json:"delayMinutes,omitempty"`
	VehicleID     *string    `json:"vehicleId,omitempty"`
	Confidence    Confidence `json:"confidence"`
	LastUpdated   time.Time  `json:"lastUpdated"`
}

// RawDeparture is the normalized-but-not-yet-reconciled input to Reconcile. Both
// the rail (DepartureVision / RailData) and bus (BUSDV2) adapters produce these.
type RawDeparture struct {
	Mode          Mode
	TripID        string
	Line          string
	Destination   string
	ScheduledTime time.Time
	Track         *string
	RawStatus     string // feed-specific status text, normalized in Reconcile
	DelayMinutes  *int
	VehicleID     *string
	// UpdatedAt is when the source feed last touched this record. Zero means the
	// record came from static schedule data only (no real-time backing).
	UpdatedAt time.Time
}

// freshnessThresholds defines the age boundaries for confidence classification.
const (
	highConfidenceMaxAge   = 60 * time.Second
	mediumConfidenceMaxAge = 5 * time.Minute
)

// ClassifyConfidence maps the age of a record's real-time update to a confidence
// level. A zero updatedAt (schedule-only) is always low confidence.
func ClassifyConfidence(updatedAt, now time.Time) Confidence {
	if updatedAt.IsZero() {
		return ConfidenceLow
	}
	age := now.Sub(updatedAt)
	switch {
	case age < 0:
		// Clock skew: treat a future timestamp as fresh rather than stale.
		return ConfidenceHigh
	case age <= highConfidenceMaxAge:
		return ConfidenceHigh
	case age <= mediumConfidenceMaxAge:
		return ConfidenceMedium
	default:
		return ConfidenceLow
	}
}

// normalizeStatus maps feed-specific status text to our Status enum. NJ Transit's
// rail feed uses strings like "ON TIME", "CANCELLED", "ALL ABOARD", "in X Min".
func normalizeStatus(raw string, delay *int) Status {
	switch normalizeText(raw) {
	case "cancelled", "canceled":
		return StatusCancelled
	case "all aboard", "boarding":
		return StatusBoarding
	case "departed":
		return StatusDeparted
	case "on time":
		return StatusOnTime
	case "":
		// No status text: infer from delay if we have it, else schedule-only.
		if delay != nil && *delay > 0 {
			return StatusDelayed
		}
		return StatusScheduled
	default:
		if delay != nil && *delay > 0 {
			return StatusDelayed
		}
		return StatusOnTime
	}
}

// Reconcile turns raw, per-feed departures into rider-facing Departures, assigning
// a normalized status and a confidence/freshness derived from the data's age.
func Reconcile(raws []RawDeparture, now time.Time) []Departure {
	out := make([]Departure, 0, len(raws))
	for _, r := range raws {
		d := Departure{
			Mode:          r.Mode,
			TripID:        r.TripID,
			Line:          r.Line,
			Destination:   r.Destination,
			ScheduledTime: r.ScheduledTime,
			Track:         r.Track,
			Status:        normalizeStatus(r.RawStatus, r.DelayMinutes),
			DelayMinutes:  r.DelayMinutes,
			VehicleID:     r.VehicleID,
			Confidence:    ClassifyConfidence(r.UpdatedAt, now),
			LastUpdated:   r.UpdatedAt,
		}
		// A confirmed cancellation is trustworthy regardless of feed age.
		if d.Status == StatusCancelled {
			d.Confidence = ConfidenceHigh
		}
		out = append(out, d)
	}
	return out
}
