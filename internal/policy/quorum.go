package policy

import (
	"fmt"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// EvalInput is everything needed to decide accept/reject.
type EvalInput struct {
	Proposal       *wire.Proposal
	Attestations   []wire.Attestation
	Verdicts       []wire.ReviewVerdict
	Votes          []wire.Vote
	CurrentHead    string
	ProposerPub    string
	EligibleVoters map[string]bool
	Config         *acnconfig.NetworkConfig
	ComputedClass  string
}

// Decision is the result of quorum evaluation.
type Decision struct {
	Accept  bool
	Code    string
	Explain string
	Remedy  string
}

// EvaluateQuorum checks attestations, reviews, votes, and class.
func EvaluateQuorum(in EvalInput) Decision {
	if in.Proposal == nil {
		return Decision{Code: "E_PROOF_MISSING", Explain: "nil proposal"}
	}
	if in.Proposal.GoalID == "" {
		return Decision{Code: "E_NO_GOAL", Explain: "proposal references no live goal", Remedy: "Publish a leader-signed intent.goal first."}
	}
	if in.Proposal.BaseHead != in.CurrentHead {
		return Decision{Code: "E_STALE", Explain: "base_head is not the current head", Remedy: "Rebase onto current head and re-attest."}
	}
	if in.ComputedClass != "" && in.Proposal.Class != in.ComputedClass {
		return Decision{
			Code:    "E_CLASS_MISMATCH",
			Explain: fmt.Sprintf("declared class %q but computed %q", in.Proposal.Class, in.ComputedClass),
			Remedy:  fmt.Sprintf("Re-open as class %q.", in.ComputedClass),
		}
	}
	class := in.Proposal.Class
	if in.ComputedClass != "" {
		class = in.ComputedClass
	}
	q := classQuorum(in.Config, class)

	// blocking reviews
	for _, v := range in.Verdicts {
		if v.Blocking && v.Verdict == "fail" {
			return Decision{Code: "E_REVIEW_BLOCKED", Explain: fmt.Sprintf("blocking review from %s failed", v.Role)}
		}
	}
	for _, need := range in.Proposal.RequiresReview {
		found := false
		for _, v := range in.Verdicts {
			if v.Role == need && v.Verdict == "pass" {
				found = true
			}
		}
		if !found {
			return Decision{Code: "E_REVIEW_MISSING", Explain: "required review missing: " + need}
		}
	}

	// attestations
	keys := map[string]bool{}
	passCount := 0
	for _, a := range in.Attestations {
		if a.Revision != 0 && a.Revision != in.Proposal.Revision {
			continue
		}
		if a.Verdict != "pass" {
			continue
		}
		if q.ExcludeProposer && a.Attestor == in.ProposerPub {
			continue
		}
		if q.DistinctKeys {
			if keys[a.Attestor] {
				continue
			}
			keys[a.Attestor] = true
		}
		passCount++
	}
	if passCount < q.Attestations {
		return Decision{
			Code:    "E_QUORUM_ATTESTATIONS",
			Explain: fmt.Sprintf("need %d attestations, have %d", q.Attestations, passCount),
			Remedy:  "Wait for more independent attestations.",
		}
	}

	if q.Vote != "" {
		yes, no, eligible := tally(in.Votes, in.EligibleVoters)
		need := eligible/2 + 1
		if q.Vote == "supermajority" {
			need = (eligible*q.Supermajority + 9999) / 10000
		}
		if yes < need {
			return Decision{
				Code:    "E_QUORUM_VOTE",
				Explain: fmt.Sprintf("yes=%d no=%d need=%d eligible=%d", yes, no, need, eligible),
			}
		}
		if q.MaxRejectFraction > 0 && eligible > 0 {
			if no*10000/eligible > q.MaxRejectFraction {
				return Decision{Code: "E_QUORUM_VOTE", Explain: "max_reject_fraction exceeded"}
			}
		}
	}

	if class == "breaking" && q.MigrationRequired && in.Proposal.Migration == "" {
		return Decision{Code: "E_MIGRATION_REQUIRED", Explain: "Breaking change requires a migration plan", Remedy: "Attach ciac backfill plan output."}
	}

	return Decision{Accept: true, Explain: "quorum met"}
}

func classQuorum(cfg *acnconfig.NetworkConfig, class string) acnconfig.ClassQuorum {
	if cfg == nil {
		return acnconfig.ClassQuorum{Attestations: 1, DistinctKeys: true, ExcludeProposer: true}
	}
	switch class {
	case "internal":
		return cfg.Quorum.Internal
	case "breaking":
		return cfg.Quorum.Breaking
	case "constitution":
		return cfg.Quorum.Constitution
	case "runtime_patch":
		return cfg.Quorum.RuntimePatch
	case "runtime_minor":
		return cfg.Quorum.RuntimeMinor
	case "runtime_major":
		return cfg.Quorum.RuntimeMajor
	default:
		return cfg.Quorum.Additive
	}
}

func tally(votes []wire.Vote, eligible map[string]bool) (yes, no, elig int) {
	last := map[string]string{}
	for _, v := range votes {
		if eligible != nil && !eligible[v.Voter] {
			continue
		}
		last[v.Voter] = v.Ballot
	}
	if eligible != nil {
		elig = len(eligible)
	} else {
		elig = len(last)
	}
	for _, b := range last {
		switch b {
		case "yes":
			yes++
		case "no":
			no++
		}
	}
	return yes, no, elig
}
