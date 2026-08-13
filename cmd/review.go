package cmd

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/agent"
	"github.com/jrcalgo/AgentContract/internal/roles"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	c := &cobra.Command{
		Use:   "review",
		Short: "Publish a review verdict for the latest proposal",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			roleName, _ := cmd.Flags().GetString("role")
			pass, _ := cmd.Flags().GetBool("pass")
			bundle, err := roles.LoadBundle(filepath.Join(rc.RepoDir, "roles", roleName+".yaml"))
			if err != nil {
				bundle = &roles.Bundle{Role: roleName, CanBlock: true}
			}
			ctx := context.Background()
			envs, err := rc.Bus.ReadRecent(ctx, "acn.prop.>", 50)
			if err != nil {
				return err
			}
			var prop *wire.Envelope
			for i := len(envs) - 1; i >= 0; i-- {
				prop = envs[i]
				break
			}
			if prop == nil {
				return fmt.Errorf("no proposal")
			}
			rv, err := agent.Review(ctx, rc.Bus, rc.Gate, rc.Member, bundle, rc.Network.Network.ID, rc.Node.Node.Name, prop, pass)
			if err != nil {
				return err
			}
			if rv == nil {
				fmt.Println("review not required for this role/scopes")
				return nil
			}
			if flagJSON {
				return emitJSON("review", true, rv, nil)
			}
			fmt.Printf("review %s %s blocking=%v\n", rv.Role, rv.Verdict, rv.Blocking)
			return nil
		},
	}
	c.Flags().String("role", "security", "reviewer role")
	c.Flags().Bool("pass", true, "pass verdict")
	rootCmd.AddCommand(c)
}
