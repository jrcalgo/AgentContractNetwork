package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/leader"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	epoch := &cobra.Command{Use: "epoch", Short: "Epoch registry operations"}
	show := &cobra.Command{
		Use:   "show",
		Short: "Show current epoch from KV",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			data, rev, err := rc.Store.GetEpoch(context.Background())
			if err != nil {
				return fmt.Errorf("no epoch yet: %w", err)
			}
			var reg wire.EpochRegistry
			_ = json.Unmarshal(data, &reg)
			if flagJSON {
				return emitJSON("epoch.show", true, map[string]any{"epoch": reg, "rev": rev}, nil)
			}
			fmt.Printf("epoch=%d leaders=%d members=%d\n", reg.Epoch, len(reg.Leaders), len(reg.Members))
			return nil
		},
	}
	open := &cobra.Command{
		Use:   "open",
		Short: "Open a new epoch from capability heartbeats (policy signer)",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			if rc.Policy == nil {
				return fmt.Errorf("policy key required")
			}
			ctx := context.Background()
			envs, err := rc.Bus.ReadRecent(ctx, "acn.node.heartbeat", 200)
			if err != nil {
				return err
			}
			seen := map[string]wire.EpochMember{}
			for _, e := range envs {
				var hb wire.NodeHeartbeat
				if json.Unmarshal(e.Body, &hb) != nil || hb.Pub == "" {
					continue
				}
				role := ""
				if len(hb.Roles) > 0 {
					role = hb.Roles[0]
				}
				seen[hb.Pub] = wire.EpochMember{Pub: hb.Pub, Role: role, Runtime: hb.Runtime, Name: hb.Name}
			}
			var members []wire.EpochMember
			for _, m := range seen {
				members = append(members, m)
			}
			head, _, _ := rc.Store.GetHead(ctx)
			parent := ""
			if head != nil {
				parent = head.Head
			}
			prev := int64(0)
			if data, _, err := rc.Store.GetEpoch(ctx); err == nil {
				var old wire.EpochRegistry
				_ = json.Unmarshal(data, &old)
				prev = old.Epoch
			}
			reg := wire.EpochRegistry{
				Epoch: prev + 1, ParentHead: parent, Members: members,
				Leaders:  leader.Elect(rc.Network.Network.ID, prev+1, parent, members, rc.Network.Leadership),
				OpenedAt: time.Now().UTC().Format(time.RFC3339Nano),
				Quorum:   map[string]any{"active": len(members)},
			}
			raw, _ := json.Marshal(reg)
			if _, err := rc.Store.PutEpoch(ctx, raw, 0); err != nil {
				// try update
				_, rev, gerr := rc.Store.GetEpoch(ctx)
				if gerr == nil {
					_, err = rc.Store.PutEpoch(ctx, raw, rev)
				}
				if err != nil {
					return err
				}
			}
			env, err := wire.NewEnvelope(rc.Network.Network.ID, reg.Epoch, wire.KindEpoch, wire.Actor{}, reg)
			if err != nil {
				return err
			}
			if err := wire.SignEnvelope(env, wire.PolicySigner{Key: rc.Policy}); err != nil {
				return err
			}
			if err := rc.Bus.Publish(ctx, env); err != nil {
				return err
			}
			if flagJSON {
				return emitJSON("epoch.open", true, reg, nil)
			}
			fmt.Printf("opened epoch %d with %d leaders\n", reg.Epoch, len(reg.Leaders))
			return nil
		},
	}
	epoch.AddCommand(show, open)
	rootCmd.AddCommand(epoch)
}
