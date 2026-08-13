package testkit

import "github.com/jrcalgo/AgentContract/internal/adapter"

// ScriptedAdapter returns a FakeAdapter with predetermined edits.
func ScriptedAdapter(edits map[string]string) *adapter.FakeAdapter {
	return &adapter.FakeAdapter{Edits: edits}
}
