package roles

import "strings"

// ConcreteScope turns a claim pattern into a concrete scope for a role.
func ConcreteScope(pattern, role string) string {
	s := strings.ReplaceAll(pattern, "**", role)
	s = strings.ReplaceAll(s, "*", role)
	return s
}
