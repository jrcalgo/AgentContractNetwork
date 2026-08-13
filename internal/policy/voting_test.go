package policy

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func TestBreakingVoteAndMaxReject(t *testing.T) {
	cfg := acnconfig.Defaults()
	elig := map[string]bool{"a": true, "b": true, "c": true}
	in := EvalInput{
		Proposal: &wire.Proposal{GoalID: "g", Class: "breaking", BaseHead: "h", Migration: "plan"},
		Attestations: []wire.Attestation{
			{Attestor: "x", Verdict: "pass"},
			{Attestor: "y", Verdict: "pass"},
		},
		Votes: []wire.Vote{
			{Voter: "a", Ballot: "yes"},
			{Voter: "b", Ballot: "yes"},
			{Voter: "c", Ballot: "no"},
		},
		CurrentHead: "h", ProposerPub: "p", EligibleVoters: elig, Config: &cfg, ComputedClass: "breaking",
	}
	d := EvaluateQuorum(in)
	require.True(t, d.Accept, d.Explain)
}

func TestConstitutionRequiresRecovery(t *testing.T) {
	cfg := acnconfig.Defaults()
	in := EvalInput{
		Proposal: &wire.Proposal{GoalID: "g", Class: "constitution", BaseHead: ""},
		Config:   &cfg, ComputedClass: "constitution",
	}
	d := EvaluateConstitution(in, false)
	require.False(t, d.Accept)
	require.Equal(t, "E_RECOVERY_REQUIRED", d.Code)
	d = EvaluateConstitution(in, true)
	// may still fail quorum, but not recovery
	require.NotEqual(t, "E_RECOVERY_REQUIRED", d.Code)
}

func TestBlockingReview(t *testing.T) {
	cfg := acnconfig.Defaults()
	in := EvalInput{
		Proposal: &wire.Proposal{GoalID: "g", Class: "additive", BaseHead: ""},
		Attestations: []wire.Attestation{
			{Attestor: "x", Verdict: "pass"},
			{Attestor: "y", Verdict: "pass"},
		},
		Verdicts: []wire.ReviewVerdict{{Role: "security", Blocking: true, Verdict: "fail"}},
		Config:   &cfg, ComputedClass: "additive",
	}
	d := EvaluateQuorum(in)
	require.Equal(t, "E_REVIEW_BLOCKED", d.Code)
}

func TestVoteWindow(t *testing.T) {
	cfg := acnconfig.Defaults()
	cfg.Quorum.Breaking.VoteWindow = acnconfig.Duration(time.Hour)
	now := time.Now().Unix()
	require.True(t, VoteWindowOpen(now-10, now, &cfg, "breaking"))
	require.False(t, VoteWindowOpen(now-7200, now, &cfg, "breaking"))
}
