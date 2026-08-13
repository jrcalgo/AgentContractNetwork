package leader

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func TestLeaderCountRatio(t *testing.T) {
	cfg := acnconfig.LeadershipSection{Mode: "ratio", Ratio: 5, MinLeaders: 1, MaxLeaders: 3}
	require.Equal(t, 3, LeaderCount(cfg, 11))
	require.Equal(t, 2, LeaderCount(cfg, 7))
	require.Equal(t, 1, LeaderCount(cfg, 3))
	require.Equal(t, 3, LeaderCount(cfg, 20))
}

func TestElectDeterministic(t *testing.T) {
	cfg := acnconfig.LeadershipSection{
		Mode: "ratio", Ratio: 5, MinLeaders: 1, MaxLeaders: 3,
		Domains: []string{"product", "platform", "ux"},
		ExcludedRoles: []string{"security"},
	}
	members := []wire.EpochMember{
		{Pub: "U1", Role: "backend"},
		{Pub: "U2", Role: "frontend"},
		{Pub: "U3", Role: "security"},
		{Pub: "U4", Role: "architect"},
		{Pub: "U5", Role: "backend"},
		{Pub: "U6", Role: "test"},
		{Pub: "U7", Role: "docs"},
		{Pub: "U8", Role: "backend"},
		{Pub: "U9", Role: "frontend"},
		{Pub: "UA", Role: "incident"},
		{Pub: "UB", Role: "historian"},
	}
	a := Elect("net", 12, "head", members, cfg)
	b := Elect("net", 12, "head", members, cfg)
	require.Equal(t, a, b)
	require.Len(t, a, 3)
	for _, l := range a {
		require.NotEqual(t, "U3", l.Pub) // security excluded
	}
}
