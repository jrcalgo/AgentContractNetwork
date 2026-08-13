package leader

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func TestElectDeterministicAndDomains(t *testing.T) {
	cfg := acnconfig.Defaults().Leadership
	members := []wire.EpochMember{
		{Pub: "U1", Role: "backend"},
		{Pub: "U2", Role: "frontend"},
		{Pub: "U3", Role: "security"}, // excluded
		{Pub: "U4", Role: "architect"},
	}
	a := Elect("net", 1, "head", members, cfg)
	b := Elect("net", 1, "head", members, cfg)
	require.Equal(t, a, b)
	for _, l := range a {
		require.NotEqual(t, "U3", l.Pub)
		require.NotEmpty(t, l.Domain)
	}
}

func TestChallengeThreshold(t *testing.T) {
	require.True(t, ChallengeThresholdMet(3, 5, 5000))
	require.False(t, ChallengeThresholdMet(1, 5, 5000))
}
