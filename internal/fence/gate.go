package fence

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// State of the fence.
type State int32

const (
	StateJoining State = iota
	StateActive
	StateDiverged
	StateHalted
	StateRefused
)

// Gate is the fail-closed fence used before every mutating action.
type Gate struct {
	mu       sync.RWMutex
	expected Identity
	state    atomic.Int32
	version  atomic.Uint64
	reason   string
	observed *Identity
}

// NewGate creates a gate bound to expected identity, initially Active.
func NewGate(expected Identity) *Gate {
	g := &Gate{expected: expected}
	g.state.Store(int32(StateActive))
	return g
}

// Expected returns the bound identity.
func (g *Gate) Expected() Identity {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.expected
}

// Check returns nil if the gate is active.
func (g *Gate) Check() error {
	st := State(g.state.Load())
	switch st {
	case StateActive:
		return nil
	case StateHalted, StateDiverged:
		g.mu.RLock()
		defer g.mu.RUnlock()
		return fmt.Errorf("fence halted: %s", g.reason)
	case StateRefused:
		return fmt.Errorf("fence refused")
	default:
		return fmt.Errorf("fence not active")
	}
}

// MarkDiverged transitions to Diverged then Halted.
func (g *Gate) MarkDiverged(reason string, observed *Identity) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if State(g.state.Load()) == StateHalted {
		return
	}
	g.reason = reason
	g.observed = observed
	g.state.Store(int32(StateDiverged))
	g.version.Add(1)
	g.state.Store(int32(StateHalted))
}

// Halted reports whether the gate has halted.
func (g *Gate) Halted() bool {
	return State(g.state.Load()) == StateHalted
}

// Reason returns the halt reason.
func (g *Gate) Reason() string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.reason
}

// Observed returns the diverged identity if any.
func (g *Gate) Observed() *Identity {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.observed
}

// Compare checks observed against expected and returns a mismatch reason or "".
func Compare(expected, observed Identity) string {
	if expected.RepoNormalized != observed.RepoNormalized {
		return "remote"
	}
	if expected.Branch != observed.Branch {
		return "branch"
	}
	if expected.RootCommit != observed.RootCommit {
		return "root_commit"
	}
	if expected.NetworkName != observed.NetworkName {
		return "network_name"
	}
	if expected.NetworkID != observed.NetworkID {
		return "network_id"
	}
	return ""
}
