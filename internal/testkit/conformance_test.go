//go:build conformance

package testkit

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/jrcalgo/AgentContract/internal/fence"
	"github.com/jrcalgo/AgentContract/internal/kvstore"
	"github.com/jrcalgo/AgentContract/internal/policy"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func TestInvariantFenceHaltsOnBranchChange(t *testing.T) {
	n := Boot(t)
	obs := n.Gate.Expected()
	obs.Branch = "other"
	reason := fence.Compare(n.Gate.Expected(), obs)
	require.Equal(t, "branch", reason)
}

func TestInvariantNoGoalReject(t *testing.T) {
	d := policy.EvaluateQuorum(policy.EvalInput{
		Proposal: &wire.Proposal{Class: "additive", BaseHead: ""},
	})
	require.Equal(t, "E_NO_GOAL", d.Code)
}

func TestInvariantPolicyOnlyHead(t *testing.T) {
	require.True(t, wire.PolicyOnlyKinds[wire.KindHead])
	require.True(t, wire.PolicyOnlyKinds[wire.KindReject])
}

func TestInvariantClaimConflict(t *testing.T) {
	n := Boot(t)
	ctx := context.Background()
	lease := kvstore.ClaimLease{Scope: "handler:a", Holder: "U1", GoalID: "g", Until: kvstore.LeaseUntil(time.Minute)}
	_, err := n.Store.CreateClaim(ctx, "handler:a", lease)
	require.NoError(t, err)
	_, err = n.Store.CreateClaim(ctx, "handler:a", lease)
	require.Error(t, err)
}
