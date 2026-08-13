package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/agent"
	"github.com/jrcalgo/AgentContract/internal/gitx"
	"github.com/jrcalgo/AgentContract/internal/roles"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	c := &cobra.Command{
		Use:   "propose",
		Short: "Run one agent work cycle to produce a proposal",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			goalID, _ := cmd.Flags().GetString("goal")
			title, _ := cmd.Flags().GetString("title")
			obj, _ := cmd.Flags().GetString("objective")
			scope, _ := cmd.Flags().GetString("scope")
			roleName, _ := cmd.Flags().GetString("role")
			modelFlag, _ := cmd.Flags().GetString("model")
			attach := attachEnabled(cmd, rc.Node)
			if scope == "" {
				scope = "handler:notes"
			}
			if roleName == "" {
				roleName = "backend"
			}
			if goalID == "" {
				goalID = "g_manual"
			}
			if title == "" {
				title = "manual proposal"
			}
			if obj == "" {
				obj = "implement scoped change"
			}
			bundlePath := filepath.Join(rc.RepoDir, "roles", roleName+".yaml")
			bundle, err := roles.LoadBundle(bundlePath)
			if err != nil {
				bundle = &roles.Bundle{Role: roleName, Claims: []string{scope}, Proofs: []string{"unit"}}
			}
			ad, err := requireAdapter(rc.Network, rc.Node, modelFlag)
			if err != nil {
				return err
			}
			wt := rc.Node.Paths.Worktrees
			if wt == "" || wt[0] == '~' {
				wt = filepath.Join(homeACN(), "worktrees")
			}
			var agentOut io.Writer
			if attach {
				agentOut = os.Stdout
			}
			ui := newAttachUI(os.Stdout, attach, rc.Network.Network.Name, rc.Network.Network.ID,
				roleName, wt, ad.Resolution())
			loop := &agent.Loop{Cfg: agent.Config{
				Log: rootLogger, Bus: rc.Bus, Store: rc.Store, Gate: rc.Gate,
				Member: rc.Member, Adapter: ad, Bundle: bundle,
				Repo: gitx.Repo{Dir: rc.RepoDir}, NetworkID: rc.Network.Network.ID,
				Name: rc.Node.Node.Name, Runtime: "dev", Worktrees: wt,
				AgentOutput: agentOut,
			}}
			goal := wire.IntentGoal{
				GoalID: goalID, Title: title, Objective: obj,
				Acceptance: []string{"builds"}, Domain: "product",
				Expires: time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339Nano),
			}
			ui.SessionStart(goal.GoalID, scope)
			start := time.Now()
			prop, err := loop.RunOnce(context.Background(), goal, scope)
			files := 0
			if prop != nil {
				files = 1
			}
			ui.SessionEnd(0, files, time.Since(start), err)
			if err != nil {
				return err
			}
			if flagJSON {
				return emitJSON("propose", true, prop, nil)
			}
			fmt.Printf("proposed %s commit=%s\n", prop.ProposalID, prop.Git.Commit)
			return nil
		},
	}
	c.Flags().String("goal", "", "goal id")
	c.Flags().String("title", "", "goal title")
	c.Flags().String("objective", "", "goal objective")
	c.Flags().String("scope", "", "claim scope")
	c.Flags().String("role", "backend", "role bundle")
	c.Flags().Bool("attach", false, "stream coding agent session to this terminal (display-only)")
	c.Flags().String("model", "", "override coding agent model")
	rootCmd.AddCommand(c)
}
