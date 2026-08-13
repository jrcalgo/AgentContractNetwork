package fence

import (
	"context"
	"time"
)

// Watcher periodically re-derives identity and trips the gate on divergence.
type Watcher struct {
	Gate        *Gate
	Dir         string
	NetworkName string
	Interval    time.Duration
	OnHalt      func(reason string, observed *Identity)
}

// Run blocks until ctx is done or the gate halts.
func (w *Watcher) Run(ctx context.Context) {
	if w.Interval <= 0 {
		w.Interval = 15 * time.Second
	}
	t := time.NewTicker(w.Interval)
	defer t.Stop()
	w.tick()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if w.Gate.Halted() {
				return
			}
			w.tick()
		}
	}
}

func (w *Watcher) tick() {
	obs, err := DeriveFromDir(w.Dir, w.NetworkName)
	if err != nil {
		w.Gate.MarkDiverged("derive: "+err.Error(), nil)
		if w.OnHalt != nil {
			w.OnHalt(w.Gate.Reason(), nil)
		}
		return
	}
	expected := w.Gate.Expected()
	if reason := Compare(expected, *obs); reason != "" {
		w.Gate.MarkDiverged(reason, obs)
		if w.OnHalt != nil {
			w.OnHalt(reason, obs)
		}
	}
}
