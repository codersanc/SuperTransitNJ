package transit

import (
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

func TestClassifyConfidence(t *testing.T) {
	now := time.Date(2026, 6, 16, 8, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		updatedAt time.Time
		want      Confidence
	}{
		{"schedule only (zero time)", time.Time{}, ConfidenceLow},
		{"fresh", now.Add(-10 * time.Second), ConfidenceHigh},
		{"at high boundary", now.Add(-highConfidenceMaxAge), ConfidenceHigh},
		{"aging", now.Add(-2 * time.Minute), ConfidenceMedium},
		{"stale", now.Add(-10 * time.Minute), ConfidenceLow},
		{"future (clock skew)", now.Add(30 * time.Second), ConfidenceHigh},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyConfidence(tc.updatedAt, now); got != tc.want {
				t.Fatalf("ClassifyConfidence = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNormalizeStatus(t *testing.T) {
	tests := []struct {
		raw   string
		delay *int
		want  Status
	}{
		{"ON TIME", nil, StatusOnTime},
		{"CANCELLED", nil, StatusCancelled},
		{"Canceled", nil, StatusCancelled},
		{"ALL ABOARD", nil, StatusBoarding},
		{"DEPARTED", nil, StatusDeparted},
		{"", nil, StatusScheduled},
		{"", ptr(4), StatusDelayed},
		{"in 6 Min", ptr(6), StatusDelayed},
		{"weird text", nil, StatusOnTime},
	}
	for _, tc := range tests {
		if got := normalizeStatus(tc.raw, tc.delay); got != tc.want {
			t.Errorf("normalizeStatus(%q,%v) = %q, want %q", tc.raw, tc.delay, got, tc.want)
		}
	}
}

func TestReconcile(t *testing.T) {
	now := time.Date(2026, 6, 16, 8, 0, 0, 0, time.UTC)
	raws := []RawDeparture{
		{
			Mode:        ModeRail,
			TripID:      "3850",
			Line:        "Northeast Corridor",
			Destination: "New York Penn",
			Track:       ptr("5"),
			RawStatus:   "ON TIME",
			UpdatedAt:   now.Add(-5 * time.Second),
		},
		{
			Mode:         ModeRail,
			TripID:       "3852",
			Line:         "Northeast Corridor",
			Destination:  "New York Penn",
			RawStatus:    "",
			DelayMinutes: ptr(8),
			UpdatedAt:    now.Add(-9 * time.Minute), // stale
		},
		{
			Mode:        ModeRail,
			TripID:      "3854",
			Destination: "Trenton",
			RawStatus:   "CANCELLED",
			UpdatedAt:   now.Add(-20 * time.Minute), // stale, but cancellation is trustworthy
		},
	}

	got := Reconcile(raws, now)
	if len(got) != 3 {
		t.Fatalf("got %d departures, want 3", len(got))
	}

	// On-time, fresh, with track.
	if got[0].Status != StatusOnTime || got[0].Confidence != ConfidenceHigh {
		t.Errorf("dep0 = %+v, want on_time/high", got[0])
	}
	if got[0].Track == nil || *got[0].Track != "5" {
		t.Errorf("dep0 track = %v, want 5", got[0].Track)
	}

	// Delayed but stale -> delayed status, low confidence.
	if got[1].Status != StatusDelayed || got[1].Confidence != ConfidenceLow {
		t.Errorf("dep1 = %+v, want delayed/low", got[1])
	}

	// Cancellation overrides staleness to high confidence.
	if got[2].Status != StatusCancelled || got[2].Confidence != ConfidenceHigh {
		t.Errorf("dep2 = %+v, want cancelled/high", got[2])
	}
}
