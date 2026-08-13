package roles

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOverlaps(t *testing.T) {
	require.True(t, Overlaps("ciac:api", "ciac:api.InviteUser"))
	require.True(t, Overlaps("ciac:**", "ciac:record.X"))
	require.False(t, Overlaps("ciac:api.A", "ciac:api.B"))
	require.False(t, Overlaps("handler:A", "ciac:A"))
	require.True(t, Overlaps("ciac:api.*", "ciac:api.Invite"))
}
