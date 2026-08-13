package policy

import (
	"fmt"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// EvaluateConstitution applies constitution-class rules including recovery co-signature.
func EvaluateConstitution(in EvalInput, recoveryCosigned bool) Decision {
	q := classQuorum(in.Config, "constitution")
	if q.RecoveryKeyRequired && !recoveryCosigned {
		return Decision{
			Code:    "E_RECOVERY_REQUIRED",
			Explain: "constitution class requires recovery key co-signature",
			Remedy:  "Obtain offline recovery signature on the proposal digest.",
		}
	}
	base := EvaluateQuorum(in)
	if !base.Accept && base.Code == "E_QUORUM_ATTESTATIONS" && q.Attestations == 0 {
		// constitution may be vote-only
		yes, no, elig := tally(in.Votes, in.EligibleVoters)
		need := (elig*q.Supermajority + 9999) / 10000
		if yes >= need && (q.MaxRejectFraction == 0 || elig == 0 || no*10000/elig <= q.MaxRejectFraction) {
			return Decision{Accept: true, Explain: "constitution supermajority met"}
		}
		return Decision{Code: "E_QUORUM_VOTE", Explain: fmt.Sprintf("yes=%d need=%d", yes, need)}
	}
	return base
}

// VoteWindowOpen reports whether voting is still allowed.
func VoteWindowOpen(openedAtUnix, nowUnix int64, cfg *acnconfig.NetworkConfig, class string) bool {
	q := classQuorum(cfg, class)
	w := q.VoteWindow.Duration()
	if w <= 0 {
		return true
	}
	return nowUnix-openedAtUnix <= int64(w.Seconds())
}

// BlockingRoleFailed reports whether a blocking role issued a fail verdict.
func BlockingRoleFailed(verdicts []wire.ReviewVerdict) bool {
	for _, v := range verdicts {
		if v.Blocking && v.Verdict == "fail" {
			return true
		}
	}
	return false
}
