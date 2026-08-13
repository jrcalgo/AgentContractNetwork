package testkit

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

func TestM6AdditiveTwoAgentsNoHumanMerge(t *testing.T) {
	n := Boot(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	n.StartPolicyd(ctx)

	proposer, err := n.NewMember()
	require.NoError(t, err)
	attestor, err := n.NewMember()
	require.NoError(t, err)

	goal := wire.IntentGoal{
		GoalID: "g_m6", Title: "notes", Objective: "add NOTES.md",
		Acceptance: []string{"file exists"}, Domain: "product",
		Expires: time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano),
	}
	prop, err := n.ProposeOnce(ctx, proposer, map[string]string{
		"handler/notes.go": "package handler\n\nfunc Notes() string { return \"ok\" }\n",
	}, goal, "handler:notes")
	require.NoError(t, err)
	require.NotEmpty(t, prop.ProposalID)

	require.NoError(t, n.PublishAttest(ctx, attestor, prop))

	var head *wire.Head
	require.Eventually(t, func() bool {
		h, _, err := n.Store.GetHead(ctx)
		if err != nil || h == nil {
			return false
		}
		head = h
		return h.Height >= 1 && h.ProposalID == prop.ProposalID
	}, 10*time.Second, 100*time.Millisecond)

	require.Equal(t, "additive", head.Class)
	require.Equal(t, prop.Git.Commit, head.Commit)
}
