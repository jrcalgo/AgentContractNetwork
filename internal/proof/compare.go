package proof

import "github.com/jrcalgo/AgentContract/internal/wire"

// Agree reports whether proposer and attestor proofs agree under kind rules.
func Agree(proposer, attestor []wire.ProofResult) (ok bool, mismatches []string) {
	byKind := map[string]wire.ProofResult{}
	for _, p := range proposer {
		byKind[p.Kind] = p
	}
	ok = true
	for _, a := range attestor {
		p, found := byKind[a.Kind]
		if !found {
			continue
		}
		rule := Registry[a.Kind]
		if rule.Deterministic {
			if p.Digest != "" && a.Digest != "" && p.Digest != a.Digest {
				ok = false
				mismatches = append(mismatches, a.Kind+": digest mismatch")
			}
		}
		if p.Status == "pass" && a.Status != "pass" {
			ok = false
			mismatches = append(mismatches, a.Kind+": status mismatch")
		}
	}
	return ok, mismatches
}
