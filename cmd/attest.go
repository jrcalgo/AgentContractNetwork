package cmd

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/agent"
	"github.com/jrcalgo/AgentContract/internal/gitx"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	c := &cobra.Command{
		Use:   "attest",
		Short: "Independently attest the latest proposal",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			ctx := context.Background()
			envs, err := rc.Bus.ReadRecent(ctx, "acn.prop.>", 50)
			if err != nil {
				return err
			}
			var prop *wire.Envelope
			for i := len(envs) - 1; i >= 0; i-- {
				if envs[i].Kind == wire.KindPropCode || envs[i].Kind == wire.KindPropContract || envs[i].Kind == wire.KindPropUI {
					prop = envs[i]
					break
				}
			}
			if prop == nil {
				return fmt.Errorf("no proposal found")
			}
			wt := filepath.Join(homeACN(), "worktrees")
			att, err := agent.Attest(ctx, rc.Bus, rc.Gate, rc.Member, gitx.Repo{Dir: rc.RepoDir},
				rc.Network.Network.ID, rc.Node.Node.Name, "dev", wt, prop, []string{"unit", "lint"})
			if err != nil {
				return err
			}
			if flagJSON {
				return emitJSON("attest", true, att, nil)
			}
			fmt.Printf("attested %s verdict=%s\n", att.ProposalID, att.Verdict)
			return nil
		},
	}
	rootCmd.AddCommand(c)
}
