package leader

import (
	"fmt"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

// ChallengeThresholdMet reports whether challenge votes reach the configured basis points of active members.
func ChallengeThresholdMet(challenges int, activeMembers int, thresholdBP int) bool {
	if activeMembers <= 0 || thresholdBP <= 0 {
		return false
	}
	return challenges*10000/activeMembers >= thresholdBP
}

// ShouldRevoke decides if a leader should be revoked given challenge count.
func ShouldRevoke(challenges int, active int, thresholdBP int, leaderPub string, leaders []wire.EpochLeader) (bool, error) {
	found := false
	for _, l := range leaders {
		if l.Pub == leaderPub {
			found = true
			break
		}
	}
	if !found {
		return false, fmt.Errorf("not a leader")
	}
	return ChallengeThresholdMet(challenges, active, thresholdBP), nil
}
