package memory

import (
	"context"
	"sort"

	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// Replay loads recent envelopes for cold-start context.
func Replay(ctx context.Context, b *bus.Conn, n int) ([]*wire.Envelope, error) {
	envs, err := b.ReadRecent(ctx, "acn.>", n)
	if err != nil {
		return nil, err
	}
	sort.Slice(envs, func(i, j int) bool {
		return envs[i].TS < envs[j].TS
	})
	return envs, nil
}

// Checkpoint marks a stream position label for operators.
type Checkpoint struct {
	Label  string `json:"label"`
	LastID string `json:"last_id"`
	Count  int    `json:"count"`
}

// SummarizeKinds returns counts by kind.
func SummarizeKinds(envs []*wire.Envelope) map[string]int {
	m := map[string]int{}
	for _, e := range envs {
		m[e.Kind]++
	}
	return m
}
