package policy

import "strings"

// NormalizeClass lowercases semantic class names.
func NormalizeClass(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "breaking":
		return "breaking"
	case "additive":
		return "additive"
	case "internal":
		return "internal"
	default:
		return "breaking"
	}
}
