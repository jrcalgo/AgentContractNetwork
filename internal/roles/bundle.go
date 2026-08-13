package roles

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Bundle is a role definition.
type Bundle struct {
	Role        string   `yaml:"role" json:"role"`
	Version     int      `yaml:"version" json:"version"`
	Subscribes  []string `yaml:"subscribes" json:"subscribes"`
	Claims      []string `yaml:"claims" json:"claims"`
	RequiredFor []string `yaml:"required_for" json:"required_for"`
	CanBlock    bool     `yaml:"can_block" json:"can_block"`
	Proofs      []string `yaml:"proofs" json:"proofs"`
	Prompt      string   `yaml:"prompt" json:"prompt"`
}

func LoadBundle(path string) (*Bundle, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var b Bundle
	if err := yaml.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	if b.Role == "" {
		return nil, fmt.Errorf("role required")
	}
	return &b, nil
}

// MatchesRequired reports whether any changed scope matches required_for globs.
func (b *Bundle) MatchesRequired(scopes []string) bool {
	for _, s := range scopes {
		for _, g := range b.RequiredFor {
			if Overlaps(s, g) || globMatch(g, s) {
				return true
			}
		}
	}
	return false
}

func globMatch(pattern, scope string) bool {
	// treat pattern as scope-like with wildcards
	return Overlaps(pattern, scope)
}
