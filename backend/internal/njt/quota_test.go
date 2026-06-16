package njt

import (
	"testing"
	"time"
)

func TestQuotaGuard_RailTokenCap(t *testing.T) {
	clock := time.Date(2026, 6, 16, 9, 0, 0, 0, time.UTC)
	g := NewQuotaGuard(DefaultLimits(), time.UTC, func() time.Time { return clock })

	// Rail allows 5 token generations/day.
	for i := 0; i < 5; i++ {
		if !g.Allow(ResourceRailToken) {
			t.Fatalf("token %d should be allowed", i+1)
		}
	}
	if g.Allow(ResourceRailToken) {
		t.Fatal("6th token should be blocked")
	}
	if rem := g.Remaining(ResourceRailToken); rem != 0 {
		t.Fatalf("remaining = %d, want 0", rem)
	}
}

func TestQuotaGuard_MidnightRollover(t *testing.T) {
	clock := time.Date(2026, 6, 16, 23, 59, 0, 0, time.UTC)
	g := NewQuotaGuard(DefaultLimits(), time.UTC, func() time.Time { return clock })

	for i := 0; i < 5; i++ {
		g.Allow(ResourceRailToken)
	}
	if g.Allow(ResourceRailToken) {
		t.Fatal("should be exhausted before midnight")
	}

	// Advance past midnight: counts reset.
	clock = time.Date(2026, 6, 17, 0, 1, 0, 0, time.UTC)
	if !g.Allow(ResourceRailToken) {
		t.Fatal("should be allowed after midnight rollover")
	}
	if rem := g.Remaining(ResourceRailToken); rem != 4 {
		t.Fatalf("remaining after rollover = %d, want 4", rem)
	}
}

func TestQuotaGuard_UntrackedUnlimited(t *testing.T) {
	g := NewQuotaGuard(DefaultLimits(), time.UTC, nil)
	for i := 0; i < 1000; i++ {
		if !g.Allow("something_untracked") {
			t.Fatal("untracked resource should always be allowed")
		}
	}
	if rem := g.Remaining("something_untracked"); rem != -1 {
		t.Fatalf("untracked remaining = %d, want -1", rem)
	}
}
