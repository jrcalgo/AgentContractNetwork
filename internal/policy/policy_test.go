package policy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func TestEvaluateQuorumAdditive(t *testing.T) {
	cfg := acnconfig.Defaults()
	in := EvalInput{
		Proposal: &wire.Proposal{
			ProposalID: "p1", GoalID: "g1", Class: "additive", BaseHead: "h1", Revision: 1,
		},
		CurrentHead: "h1",
		ProposerPub: "U1",
		Config:      &cfg,
		Attestations: []wire.Attestation{
			{ProposalID: "p1", Revision: 1, Attestor: "U2", Verdict: "pass"},
			{ProposalID: "p1", Revision: 1, Attestor: "U3", Verdict: "pass"},
		},
	}
	d := EvaluateQuorum(in)
	require.True(t, d.Accept, d.Explain)
}

func TestEvaluateStale(t *testing.T) {
	cfg := acnconfig.Defaults()
	d := EvaluateQuorum(EvalInput{
		Proposal:    &wire.Proposal{GoalID: "g", Class: "additive", BaseHead: "old"},
		CurrentHead: "new",
		Config:      &cfg,
	})
	require.False(t, d.Accept)
	require.Equal(t, "E_STALE", d.Code)
}

func TestClassifyGoverned(t *testing.T) {
	require.Equal(t, "constitution", ClassifyFiles([]string{"network.yaml"}, "code", ""))
	require.Equal(t, "breaking", ClassifyFiles([]string{"db/migration/001.sql"}, "code", ""))
	require.Equal(t, "additive", ClassifyFiles([]string{"app/logic/x.py"}, "code", ""))
}
