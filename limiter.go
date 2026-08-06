package main

import (
	"sort"
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

type Limiter struct {
	mu       sync.Mutex
	rate     float64
	burst    float64
	now      func() time.Time
	buckets  map[string]*bucket
	allowed  map[string]int
	rejected map[string]int
}

type KeyCounts struct {
	Key      string `json:"key"`
	Allowed  int    `json:"allowed"`
	Rejected int    `json:"rejected"`
}

func NewLimiter(rate, burst float64) *Limiter {
	if rate <= 0 {
		rate = 1
	}
	if burst < 1 {
		burst = 1
	}
	return &Limiter{
		rate:     rate,
		burst:    burst,
		now:      time.Now,
		buckets:  make(map[string]*bucket),
		allowed:  make(map[string]int),
		rejected: make(map[string]int),
	}
}

func (l *Limiter) Allow(key string, cost float64) bool {
	return l.AllowAt(key, cost, l.now())
}

func (l *Limiter) AllowAt(key string, cost float64, at time.Time) bool {
	if cost <= 0 {
		cost = 1
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: at}
		l.buckets[key] = b
	}
	if elapsed := at.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens += elapsed * l.rate
		if b.tokens > l.burst {
			b.tokens = l.burst
		}
		b.last = at
	} else if elapsed < 0 {
		b.last = at
	}

	if b.tokens >= cost {
		b.tokens -= cost
		l.allowed[key]++
		return true
	}
	l.rejected[key]++
	return false
}

func (l *Limiter) Counts() []KeyCounts {
	l.mu.Lock()
	defer l.mu.Unlock()
	keys := make([]string, 0, len(l.buckets))
	for key := range l.buckets {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]KeyCounts, 0, len(keys))
	for _, key := range keys {
		out = append(out, KeyCounts{Key: key, Allowed: l.allowed[key], Rejected: l.rejected[key]})
	}
	return out
}

func (l *Limiter) RejectedTotal() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	total := 0
	for _, count := range l.rejected {
		total += count
	}
	return total
}
