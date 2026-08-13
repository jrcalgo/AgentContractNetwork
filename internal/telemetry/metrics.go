package telemetry

import "sync/atomic"

// Counters are process-local metrics (Prometheus export can wrap these later).
type Counters struct {
	Published atomic.Int64
	Accepted  atomic.Int64
	Rejected  atomic.Int64
	Halted    atomic.Int64
}

// Global is the process default counter set.
var Global Counters

// Snapshot returns a plain map for status JSON.
func (c *Counters) Snapshot() map[string]int64 {
	return map[string]int64{
		"published": c.Published.Load(),
		"accepted":  c.Accepted.Load(),
		"rejected":  c.Rejected.Load(),
		"halted":    c.Halted.Load(),
	}
}
