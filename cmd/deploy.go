package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	deploy := &cobra.Command{Use: "deploy", Short: "Deployment control plane helpers"}
	status := &cobra.Command{
		Use:   "status",
		Short: "Show recent deploy status events",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			envs, err := rc.Bus.ReadRecent(context.Background(), "acn.deploy.>", 50)
			if err != nil {
				return err
			}
			if flagJSON {
				return emitJSON("deploy.status", true, envs, nil)
			}
			for _, e := range envs {
				fmt.Printf("%s %s\n", e.Kind, e.ID)
			}
			return nil
		},
	}
	propose := &cobra.Command{
		Use:   "propose",
		Short: "Publish deploy.propose for current head",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			envName, _ := cmd.Flags().GetString("env")
			ctx := context.Background()
			h, _, err := rc.Store.GetHead(ctx)
			if err != nil || h == nil {
				return fmt.Errorf("no head")
			}
			body := map[string]any{"env": envName, "head": h.Head, "commit": h.Commit}
			pub, _ := rc.Member.PublicKey()
			env, err := wire.NewEnvelope(rc.Network.Network.ID, 0, wire.KindDeployPropose, wire.Actor{Pub: pub, Name: rc.Node.Node.Name}, body)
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
				return emitJSON("deploy.propose", true, body, nil)
			}
			fmt.Printf("proposed deploy of %s to %s\n", h.Head, envName)
			return nil
		},
	}
	propose.Flags().String("env", "dev", "target environment")
	deploy.AddCommand(status, propose)
	rootCmd.AddCommand(deploy)
}
