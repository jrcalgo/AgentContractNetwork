package fence

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/jrcalgo/AgentContract/internal/exitcode"
)

// HaltEvent is published as acn.node.halted (and logged locally).
type HaltEvent struct {
	Kind           string    `json:"kind"`
	Expected       Identity  `json:"expected"`
	Observed       *Identity `json:"observed,omitempty"`
	Reason         string    `json:"reason"`
	ReleasedClaims []string  `json:"released_claims"`
	LastHead       string    `json:"last_head,omitempty"`
	TS             time.Time `json:"ts"`
}

// BuildHaltEvent constructs a halt event payload.
func BuildHaltEvent(g *Gate, claims []string, lastHead string) HaltEvent {
	return HaltEvent{
		Kind:           "node.halted",
		Expected:       g.Expected(),
		Observed:       g.Observed(),
		Reason:         g.Reason(),
		ReleasedClaims: claims,
		LastHead:       lastHead,
		TS:             time.Now().UTC(),
	}
}

// ExitHalt writes the event to stderr as JSON and exits with FenceHalt.
func ExitHalt(ev HaltEvent) {
	enc := json.NewEncoder(os.Stderr)
	enc.SetIndent("", "  ")
	_ = enc.Encode(ev)
	os.Exit(exitcode.FenceHalt)
}

// FormatHaltHuman returns a human-readable halt message.
func FormatHaltHuman(ev HaltEvent) string {
	return fmt.Sprintf("FENCE HALT: reason=%s expected_id=%s", ev.Reason, ev.Expected.NetworkID)
}
