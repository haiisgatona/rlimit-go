package main

import (
	"testing"
	"time"
)

func TestLongGapCapsAtBurst(t *testing.T) {
	start := time.Unix(0, 0)
	l := NewLimiter(100, 2)
	if !l.AllowAt("archive", 2, start) {
		t.Fatal("expected first request to pass")
	}
	if !l.AllowAt("archive", 1, start.Add(time.Hour)) {
		t.Fatal("expected refill to pass")
	}
	if l.AllowAt("archive", 2, start.Add(time.Hour)) {
		t.Fatal("expected burst cap to reject")
	}
}
