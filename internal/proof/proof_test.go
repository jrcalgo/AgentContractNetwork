package proof

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

func TestCompareDeterministic(t *testing.T) {
	a := wire.ProofResult{Kind: "ciac.check", Status: "pass", Deterministic: true, Digest: "sha256:abc", ToolVersion: "0.28.0"}
	b := a
	ok, _ := Compare(a, b)
	require.True(t, ok)
	b.Digest = "sha256:other"
	ok, m := Compare(a, b)
	require.False(t, ok)
	require.Equal(t, "digest", m)
}

func TestCompareNondeterministic(t *testing.T) {
	a := wire.ProofResult{Kind: "unit", Status: "pass", Counts: map[string]int{"passed": 3, "failed": 0}}
	b := wire.ProofResult{Kind: "unit", Status: "pass", Counts: map[string]int{"passed": 3, "failed": 0}, Digest: "different"}
	ok, _ := Compare(a, b)
	require.True(t, ok)
}
