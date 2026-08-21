package main

import (
	"testing"
	"time"
)

func TestBurstThenRefill(t *testing.T) {
	start := time.Unix(0, 0)
	l := NewLimiter(2, 3)
	if !l.AllowAt("a", 2, start) {
		t.Fatal("expected first request to pass")
	}
	if l.AllowAt("a", 2, start) {
		t.Fatal("expected second request to be rejected")
	}
	if !l.AllowAt("a", 2, start.Add(500*time.Millisecond)) {
		t.Fatal("expected refill to allow request")
	}
	counts := l.Counts()
	if len(counts) != 1 || counts[0].Allowed != 2 || counts[0].Rejected != 1 {
		t.Fatalf("unexpected counts: %+v", counts)
	}
}

func TestPerKeyIsolation(t *testing.T) {
	start := time.Unix(0, 0)
	l := NewLimiter(1, 1)
	if !l.AllowAt("a", 1, start) {
		t.Fatal("expected a to pass")
	}
	if l.AllowAt("a", 1, start) {
		t.Fatal("expected a to be rejected")
	}
	if !l.AllowAt("b", 1, start) {
		t.Fatal("expected b to have its own bucket")
	}
	if got := l.RejectedTotal(); got != 1 {
		t.Fatalf("unexpected rejected total: %d", got)
	}
}

func TestDefaultCost(t *testing.T) {
	start := time.Unix(0, 0)
	l := NewLimiter(1, 1)
	if !l.AllowAt("a", 0, start) {
		t.Fatal("expected zero cost to behave as one")
	}
	if l.AllowAt("a", -3, start) {
		t.Fatal("expected negative cost to be rejected when empty")
	}
}

func TestCountsAreSorted(t *testing.T) {
	start := time.Unix(0, 0)
	l := NewLimiter(1, 2)
	l.AllowAt("zeta", 1, start)
	l.AllowAt("alpha", 1, start)
	counts := l.Counts()
	if len(counts) != 2 || counts[0].Key != "alpha" || counts[1].Key != "zeta" {
		t.Fatalf("unexpected order: %+v", counts)
	}
}
