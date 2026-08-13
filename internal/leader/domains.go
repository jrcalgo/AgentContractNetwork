package leader

import (
	"fmt"
	"strings"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

// DomainOf returns the domain assigned to a leader pub, if any.
func DomainOf(leaders []wire.EpochLeader, pub string) (string, bool) {
	for _, l := range leaders {
		if l.Pub == pub {
			return l.Domain, true
		}
	}
	return "", false
}

// ResolveCollision applies the configured collision policy for overlapping goals.
func ResolveCollision(policy string, aDomain, bDomain string) (winner string, err error) {
	switch policy {
	case "first_wins":
		return aDomain, nil
	case "council_majority", "":
		if aDomain == bDomain {
			return aDomain, nil
		}
		return "", fmt.Errorf("domain collision between %s and %s", aDomain, bDomain)
	case "reject_both":
		return "", fmt.Errorf("reject_both: collision %s vs %s", aDomain, bDomain)
	default:
		return "", fmt.Errorf("unknown collision policy %q", policy)
	}
}

// GoalTouchesDomain is a lightweight heuristic for intent routing.
func GoalTouchesDomain(title, objective, domain string) bool {
	blob := strings.ToLower(title + " " + objective)
	return strings.Contains(blob, strings.ToLower(domain))
}
