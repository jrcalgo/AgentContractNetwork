package memory

import (
	"fmt"
	"strings"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

// Summary is a historian-style digest of recent governance activity.
type Summary struct {
	Counts   map[string]int `json:"counts"`
	LastHead string         `json:"last_head,omitempty"`
	Goals    []string       `json:"goals,omitempty"`
	Text     string         `json:"text"`
}

// Summarize builds a human-readable summary from envelopes.
func Summarize(envs []*wire.Envelope) Summary {
	s := Summary{Counts: SummarizeKinds(envs)}
	var goals []string
	for _, e := range envs {
		switch e.Kind {
		case wire.KindHead:
			s.LastHead = e.ID
		case wire.KindIntentGoal:
			goals = append(goals, string(e.Body))
		}
	}
	s.Goals = goals
	var b strings.Builder
	fmt.Fprintf(&b, "events=%d kinds=%v last_head_msg=%s goals=%d",
		len(envs), s.Counts, s.LastHead, len(goals))
	s.Text = b.String()
	return s
}
