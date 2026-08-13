package proof

import "github.com/jrcalgo/AgentContract/internal/wire"

// Kind describes a proof type.
type Kind struct {
	Name          string
	Deterministic bool
}

var Registry = map[string]Kind{
	"ciac.check":    {Name: "ciac.check", Deterministic: true},
	"ciac.semantic": {Name: "ciac.semantic", Deterministic: true},
	"ciac.sim":      {Name: "ciac.sim", Deterministic: true},
	"ciac.build":    {Name: "ciac.build", Deterministic: true},
	"unit":          {Name: "unit", Deterministic: false},
	"integration":   {Name: "integration", Deterministic: false},
	"lint":          {Name: "lint", Deterministic: false},
	"typecheck":     {Name: "typecheck", Deterministic: false},
	"playwright":    {Name: "playwright", Deterministic: false},
	"visual":        {Name: "visual", Deterministic: false},
	"bench":         {Name: "bench", Deterministic: false},
	"audit":         {Name: "audit", Deterministic: false},
	"compat":        {Name: "compat", Deterministic: false},
	"health":        {Name: "health", Deterministic: false},
}

// Compare checks proposer vs attestor proof agreement.
func Compare(proposer, attestor wire.ProofResult) (ok bool, mismatch string) {
	k := Registry[proposer.Kind]
	if proposer.Status != attestor.Status {
		return false, "status"
	}
	if k.Deterministic || proposer.Deterministic {
		if proposer.Digest != attestor.Digest {
			return false, "digest"
		}
	} else {
		if !countsEqual(proposer.Counts, attestor.Counts) {
			return false, "counts"
		}
	}
	if major(proposer.ToolVersion) != major(attestor.ToolVersion) && proposer.ToolVersion != "" && attestor.ToolVersion != "" {
		return false, "tool_version"
	}
	return true, ""
}

func countsEqual(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func major(v string) string {
	for i := 0; i < len(v); i++ {
		if v[i] == '.' {
			return v[:i]
		}
	}
	return v
}
