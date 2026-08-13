package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/jrcalgo/AgentContract/internal/agent"
	"github.com/jrcalgo/AgentContract/internal/gitx"
	"github.com/jrcalgo/AgentContract/internal/roles"
	"github.com/jrcalgo/AgentContract/internal/version"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	role := &cobra.Command{Use: "role", Short: "Role agent operations"}
	run := &cobra.Command{
		Use:   "run",
		Short: "Run a role agent loop (heartbeat + work)",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			roleName, _ := cmd.Flags().GetString("role")
			once, _ := cmd.Flags().GetBool("once")
			modelFlag, _ := cmd.Flags().GetString("model")
			attach := attachEnabled(cmd, rc.Node)

			bundle, err := roles.LoadBundle(filepath.Join(rc.RepoDir, "roles", roleName+".yaml"))
			if err != nil {
				bundle = &roles.Bundle{Role: roleName, Claims: []string{"handler:**"}, Proofs: []string{"unit", "lint"}}
			}
			ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer cancel()
			if !once {
				go func() {
					_ = agent.HeartbeatLoop(ctx, rc.Bus, rc.Store, rc.Member, rc.Network.Network.ID,
						rc.Node.Node.Name, version.Version, []string{roleName}, 30*time.Second)
				}()
			}
			ad, err := requireAdapter(rc.Network, rc.Node, modelFlag)
			if err != nil {
				return err
			}
			wt := filepath.Join(homeACN(), "worktrees")
			var agentOut io.Writer
			if attach {
				agentOut = os.Stdout
			}
			loop := &agent.Loop{Cfg: agent.Config{
				Log: rootLogger, Bus: rc.Bus, Store: rc.Store, Gate: rc.Gate,
				Member: rc.Member, Adapter: ad, Bundle: bundle,
				Repo: gitx.Repo{Dir: rc.RepoDir}, NetworkID: rc.Network.Network.ID,
				Name: rc.Node.Node.Name + "-" + roleName, Runtime: version.Version, Worktrees: wt,
				AgentOutput: agentOut,
			}}
			ui := newAttachUI(os.Stdout, attach, rc.Network.Network.Name, rc.Network.Network.ID,
				roleName, wt, ad.Resolution())

			work := func() error {
				envs, err := rc.Bus.ReadRecent(ctx, "acn.intent.goal", 20)
				if err != nil {
					return err
				}
				var goal wire.IntentGoal
				found := false
				for i := len(envs) - 1; i >= 0; i-- {
					if json.Unmarshal(envs[i].Body, &goal) == nil {
						found = true
						break
					}
				}
				if !found {
					if once {
						return fmt.Errorf("no intent.goal")
					}
					return nil
				}
				scope := "handler:" + roleName
				if len(bundle.Claims) > 0 {
					scope = roles.ConcreteScope(bundle.Claims[0], roleName)
				}
				ui.SessionStart(goal.GoalID, scope)
				start := time.Now()
				prop, err := loop.RunOnce(ctx, goal, scope)
				files := 0
				if prop != nil {
					files = len(prop.Scopes)
				}
				ui.SessionEnd(0, files, time.Since(start), err)
				return err
			}

			if once {
				ui.Waiting(ctx, rc.Store)
				return work()
			}
			t := time.NewTicker(time.Minute)
			defer t.Stop()
			for {
				ui.Waiting(ctx, rc.Store)
				if err := work(); err != nil && rootLogger != nil {
					rootLogger.Warn("work cycle", zap.Error(err))
				}
				select {
				case <-ctx.Done():
					return nil
				case <-t.C:
				}
			}
		},
	}
	run.Flags().String("role", "backend", "role name")
	run.Flags().Bool("once", false, "run a single work cycle")
	run.Flags().Bool("attach", false, "stream coding agent session to this terminal (display-only)")
	run.Flags().String("model", "", "override coding agent model")
	list := &cobra.Command{
		Use:   "list",
		Short: "List role bundles in ./roles",
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := os.ReadDir("roles")
			if err != nil {
				return err
			}
			var names []string
			for _, e := range entries {
				if !e.IsDir() {
					names = append(names, e.Name())
				}
			}
			if flagJSON {
				return emitJSON("role.list", true, names, nil)
			}
			for _, n := range names {
				fmt.Println(n)
			}
			return nil
		},
	}
	role.AddCommand(run, list)
	rootCmd.AddCommand(role)
}
