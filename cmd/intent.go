package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/leader"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	intent := &cobra.Command{Use: "intent", Short: "Publish leader intent goals"}
	goal := &cobra.Command{
		Use:   "goal",
		Short: "Publish an intent.goal",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			title, _ := cmd.Flags().GetString("title")
			obj, _ := cmd.Flags().GetString("objective")
			domain, _ := cmd.Flags().GetString("domain")
			accept, _ := cmd.Flags().GetStringSlice("accept")
			if title == "" || obj == "" {
				return fmt.Errorf("--title and --objective required")
			}
			if len(accept) == 0 {
				accept = []string{"tests pass"}
			}
			ctx := context.Background()
			head, _, _ := rc.Store.GetHead(ctx)
			base := ""
			if head != nil {
				base = head.Head
			}
			g := leader.NewGoal(domain, title, obj, accept, base, 24*time.Hour)
			if err := leader.ValidateGoal(g); err != nil {
				return err
			}
			pub, _ := rc.Member.PublicKey()
			env, err := wire.NewEnvelope(rc.Network.Network.ID, 0, wire.KindIntentGoal, wire.Actor{
				Pub: pub, Name: rc.Node.Node.Name, Role: "leader",
			}, g)
			if err != nil {
				return err
			}
			if err := wire.SignEnvelope(env, wire.MemberSigner{Key: rc.Member}); err != nil {
				return err
			}
			if err := rc.Bus.Publish(ctx, env); err != nil {
				return err
			}
			if flagJSON {
				return emitJSON("intent.goal", true, g, nil)
			}
			fmt.Printf("published goal %s: %s\n", g.GoalID, strings.TrimSpace(title))
			return nil
		},
	}
	goal.Flags().String("title", "", "goal title")
	goal.Flags().String("objective", "", "goal objective")
	goal.Flags().String("domain", "product", "leadership domain")
	goal.Flags().StringSlice("accept", nil, "acceptance criteria")
	intent.AddCommand(goal)
	rootCmd.AddCommand(intent)
}
