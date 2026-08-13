package policy

import (
	"github.com/jrcalgo/AgentContract/internal/updater"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// EligibleVoters returns the set of pubs allowed to vote on a proposal class.
func EligibleVoters(members []wire.EpochMember, class, minRuntime string) map[string]bool {
	out := map[string]bool{}
	for _, m := range members {
		if minRuntime != "" && m.Runtime != "" && !updater.Compatible(m.Runtime, minRuntime) {
			continue
		}
		// security/performance may vote on all; others always eligible if in epoch
		out[m.Pub] = true
	}
	_ = class
	return out
}

// RecoveryRequired reports whether constitution class needs the recovery key co-signature.
func RecoveryRequired(class string, recoveryRequired bool) bool {
	return class == "constitution" && recoveryRequired
}
