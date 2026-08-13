package testkit

import (
	"context"
	"fmt"
	"time"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

// ScenarioResult is the outcome of a simulated scenario.
type ScenarioResult struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Height int64  `json:"height"`
	Error  string `json:"error,omitempty"`
}

// RunScenario runs a named scenario without a *testing.T (CLI).
func RunScenario(name string) (*ScenarioResult, error) {
	n, err := BootStandalone()
	if err != nil {
		return nil, fmt.Errorf("boot failed: %w", err)
	}
	defer n.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	n.StartPolicyd(ctx)

	switch name {
	case "additive_two_agents", "":
		return runAdditiveTwoAgents(ctx, n)
	default:
		return nil, fmt.Errorf("unknown scenario %q", name)
	}
}

func runAdditiveTwoAgents(ctx context.Context, n *Network) (*ScenarioResult, error) {
	proposer, err := n.NewMember()
	if err != nil {
		return nil, err
	}
	attestor, err := n.NewMember()
	if err != nil {
		return nil, err
	}
	goal := wire.IntentGoal{
		GoalID: "g_sim1", Title: "add note", Objective: "create handler",
		Acceptance: []string{"file exists"}, Domain: "product",
		Expires: time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano),
	}
	prop, err := n.ProposeOnce(ctx, proposer, map[string]string{
		"handler/notes.go": "package handler\nfunc Notes() string { return \"ok\" }\n",
	}, goal, "handler:notes")
	if err != nil {
		return &ScenarioResult{Name: "additive_two_agents", Error: err.Error()}, err
	}
	if err := n.PublishAttest(ctx, attestor, prop); err != nil {
		return &ScenarioResult{Name: "additive_two_agents", Error: err.Error()}, err
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		h, _, err := n.Store.GetHead(ctx)
		if err == nil && h != nil && h.Height >= 1 {
			return &ScenarioResult{Name: "additive_two_agents", OK: true, Height: h.Height}, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return &ScenarioResult{Name: "additive_two_agents", Error: "timeout waiting for head"}, fmt.Errorf("timeout waiting for head")
}
