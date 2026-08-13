package roles

import (
	"fmt"
	"strings"
)

var domains = map[string]bool{
	"ciac": true, "handler": true, "worker": true, "migration": true,
	"ui": true, "sdk": true, "test": true, "scenario": true, "docs": true,
	"review": true, "rollout": true, "triage": true, "memory": true, "runtime": true,
}

// ParseScope validates and splits a scope string.
func ParseScope(scope string) (domain, selector string, err error) {
	i := strings.IndexByte(scope, ':')
	if i <= 0 {
		return "", "", fmt.Errorf("invalid scope %q", scope)
	}
	domain, selector = scope[:i], scope[i+1:]
	if !domains[domain] {
		return "", "", fmt.Errorf("unknown domain %q", domain)
	}
	if selector == "" {
		return "", "", fmt.Errorf("empty selector in %q", scope)
	}
	return domain, selector, nil
}

// Overlaps reports whether two scopes conflict.
func Overlaps(a, b string) bool {
	da, sa, err := ParseScope(a)
	if err != nil {
		return false
	}
	db, sb, err := ParseScope(b)
	if err != nil {
		return false
	}
	if da != db {
		return false
	}
	as := strings.Split(sa, ".")
	bs := strings.Split(sb, ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		var av, bv string
		if i < len(as) {
			av = as[i]
		}
		if i < len(bs) {
			bv = bs[i]
		}
		if av == "**" || bv == "**" {
			return true
		}
		if av == "" || bv == "" {
			return true // prefix containment
		}
		if av == "*" || bv == "*" {
			continue
		}
		if av != bv {
			return false
		}
	}
	return true
}

// AnyOverlap reports if scope overlaps any in live.
func AnyOverlap(scope string, live []string) string {
	for _, l := range live {
		if Overlaps(scope, l) {
			return l
		}
	}
	return ""
}
