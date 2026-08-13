package updater

import (
	"fmt"
	"strconv"
	"strings"
)

// SemVer is a simple major.minor.patch parser.
type SemVer struct {
	Major, Minor, Patch int
}

func ParseSemVer(s string) (SemVer, error) {
	s = strings.TrimPrefix(s, "v")
	parts := strings.Split(s, ".")
	if len(parts) < 2 {
		return SemVer{}, fmt.Errorf("invalid semver %q", s)
	}
	var v SemVer
	var err error
	v.Major, err = strconv.Atoi(parts[0])
	if err != nil {
		return v, err
	}
	v.Minor, err = strconv.Atoi(parts[1])
	if err != nil {
		return v, err
	}
	if len(parts) > 2 {
		p := parts[2]
		if i := strings.IndexAny(p, "-+"); i >= 0 {
			p = p[:i]
		}
		v.Patch, err = strconv.Atoi(p)
		if err != nil {
			return v, err
		}
	}
	return v, nil
}

func (v SemVer) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// ClassifyBump returns runtime_patch|runtime_minor|runtime_major.
func ClassifyBump(from, to string) (string, error) {
	a, err := ParseSemVer(from)
	if err != nil {
		return "", err
	}
	b, err := ParseSemVer(to)
	if err != nil {
		return "", err
	}
	if b.Major != a.Major {
		return "runtime_major", nil
	}
	if b.Minor != a.Minor {
		return "runtime_minor", nil
	}
	return "runtime_patch", nil
}

// Compatible reports whether runtime >= minSupported.
func Compatible(runtime, minSupported string) bool {
	a, err1 := ParseSemVer(runtime)
	b, err2 := ParseSemVer(minSupported)
	if err1 != nil || err2 != nil {
		return false
	}
	if a.Major != b.Major {
		return a.Major > b.Major
	}
	if a.Minor != b.Minor {
		return a.Minor > b.Minor
	}
	return a.Patch >= b.Patch
}
