package leader

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

// NewGoal builds an intent goal with a fresh id.
func NewGoal(domain, title, objective string, acceptance []string, baseHead string, ttl time.Duration) wire.IntentGoal {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return wire.IntentGoal{
		GoalID:     "g_" + randomID(),
		Domain:     domain,
		Title:      title,
		Objective:  objective,
		Acceptance: acceptance,
		Priority:   100,
		Expires:    time.Now().UTC().Add(ttl).Format(time.RFC3339Nano),
		BaseHead:   baseHead,
	}
}

// ValidateGoal enforces no-empty-goal invariants.
func ValidateGoal(g wire.IntentGoal) error {
	if g.GoalID == "" || g.Title == "" || g.Objective == "" {
		return fmt.Errorf("E_NO_GOAL: goal_id, title, and objective are required")
	}
	if len(g.Acceptance) == 0 {
		return fmt.Errorf("E_NO_GOAL: acceptance criteria required")
	}
	return nil
}

func randomID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
