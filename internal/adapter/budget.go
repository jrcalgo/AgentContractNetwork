package adapter

import (
	"sync"
	"time"
)

// Budget tracks per-adapter run limits.
type Budget struct {
	MaxRunsPerHour  int
	MaxTokensPerRun int

	mu    sync.Mutex
	runs  []time.Time
}

// Allow reports whether another run is permitted now.
func (b *Budget) Allow() bool {
	if b == nil || b.MaxRunsPerHour <= 0 {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	cutoff := time.Now().Add(-time.Hour)
	var kept []time.Time
	for _, t := range b.runs {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	b.runs = kept
	return len(b.runs) < b.MaxRunsPerHour
}

// Record notes a completed run.
func (b *Budget) Record() {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.runs = append(b.runs, time.Now())
}
