package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	c := &cobra.Command{
		Use:   "vote",
		Short: "Cast a vote on a proposal",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			pid, _ := cmd.Flags().GetString("proposal")
			ballot, _ := cmd.Flags().GetString("ballot")
			if ballot != "yes" && ballot != "no" && ballot != "abstain" {
				return fmt.Errorf("ballot must be yes|no|abstain")
			}
			ctx := context.Background()
			if pid == "" {
				envs, _ := rc.Bus.ReadRecent(ctx, "acn.prop.>", 20)
				for i := len(envs) - 1; i >= 0; i-- {
					var p wire.Proposal
					if json.Unmarshal(envs[i].Body, &p) == nil {
						pid = p.ProposalID
						break
					}
				}
			}
			if pid == "" {
				return fmt.Errorf("no proposal id")
			}
			pub, _ := rc.Member.PublicKey()
			v := wire.Vote{ProposalID: pid, Voter: pub, Ballot: ballot, Runtime: "dev"}
			env, err := wire.NewEnvelope(rc.Network.Network.ID, 0, wire.KindVoteCast, wire.Actor{Name: rc.Node.Node.Name}, v)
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
				return emitJSON("vote", true, v, nil)
			}
			fmt.Printf("voted %s on %s\n", ballot, pid)
			return nil
		},
	}
	c.Flags().String("proposal", "", "proposal id")
	c.Flags().String("ballot", "yes", "yes|no|abstain")
	rootCmd.AddCommand(c)
}
