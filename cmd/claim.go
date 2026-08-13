package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/kvstore"
	"github.com/jrcalgo/AgentContract/internal/roles"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	claim := &cobra.Command{Use: "claim", Short: "Work claim leases"}
	create := &cobra.Command{
		Use:   "create",
		Short: "Create a scope claim",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			scope, _ := cmd.Flags().GetString("scope")
			goal, _ := cmd.Flags().GetString("goal")
			if scope == "" || goal == "" {
				return fmt.Errorf("--scope and --goal required")
			}
			ctx := context.Background()
			claims, _ := rc.Store.ListClaims(ctx)
			var live []string
			for _, c := range claims {
				live = append(live, c.Scope)
			}
			if hit := roles.AnyOverlap(scope, live); hit != "" {
				return fmt.Errorf("E_CLAIM_CONFLICT with %s", hit)
			}
			pub, _ := rc.Member.PublicKey()
			lease := kvstore.ClaimLease{Scope: scope, Holder: pub, GoalID: goal, Until: kvstore.LeaseUntil(rc.Network.Work.LeaseTTL.Duration())}
			rev, err := rc.Store.CreateClaim(ctx, scope, lease)
			if err != nil {
				return err
			}
			body := wire.WorkClaim{
				Scope: scope, GoalID: goal, Holder: pub,
				LeaseTTLS: int64(rc.Network.Work.LeaseTTL.Duration() / time.Second),
				Acquired: time.Now().UTC().Format(time.RFC3339Nano), KVRevision: rev,
			}
			env, err := wire.NewEnvelope(rc.Network.Network.ID, 0, wire.KindWorkClaim, wire.Actor{Name: rc.Node.Node.Name}, body)
			if err != nil {
				return err
			}
			if err := wire.SignEnvelope(env, wire.MemberSigner{Key: rc.Member}); err != nil {
				return err
			}
			_ = rc.Bus.Publish(ctx, env)
			if flagJSON {
				return emitJSON("claim.create", true, body, nil)
			}
			fmt.Printf("claimed %s rev=%d\n", scope, rev)
			return nil
		},
	}
	create.Flags().String("scope", "", "claim scope")
	create.Flags().String("goal", "", "goal id")
	list := &cobra.Command{
		Use:   "list",
		Short: "List live claims",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			claims, err := rc.Store.ListClaims(context.Background())
			if err != nil {
				return err
			}
			if flagJSON {
				return emitJSON("claim.list", true, claims, nil)
			}
			for _, c := range claims {
				fmt.Printf("%s holder=%s goal=%s until=%s\n", c.Scope, c.Holder, c.GoalID, c.Until)
			}
			return nil
		},
	}
	release := &cobra.Command{
		Use:   "release",
		Short: "Release a claim",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			scope, _ := cmd.Flags().GetString("scope")
			if err := rc.Store.DeleteClaim(context.Background(), scope); err != nil {
				return err
			}
			if flagJSON {
				return emitJSON("claim.release", true, map[string]string{"scope": scope}, nil)
			}
			fmt.Println("released", scope)
			return nil
		},
	}
	release.Flags().String("scope", "", "claim scope")
	claim.AddCommand(create, list, release)
	rootCmd.AddCommand(claim)
}
