package deployd

import "github.com/jrcalgo/AgentContract/internal/acnconfig"

// RingOrder is the default progression.
var RingOrder = []string{"dev", "staging", "prod"}

// NextRing returns the next environment after current, or "".
func NextRing(current string) string {
	for i, r := range RingOrder {
		if r == current && i+1 < len(RingOrder) {
			return RingOrder[i+1]
		}
	}
	return ""
}

// AutoAllows reports whether the target auto policy permits progression.
func AutoAllows(t acnconfig.DeployTarget, testsGreen, majorityOK, healthy bool) bool {
	switch t.Auto {
	case "always":
		return true
	case "tests_green":
		return testsGreen
	case "majority_and_health":
		return majorityOK && healthy
	case "never", "":
		return false
	default:
		return false
	}
}
