package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	leaderCmd := &cobra.Command{Use: "leader", Short: "Leader election status"}
	show := &cobra.Command{
		Use:   "show",
		Short: "Show leaders for the current epoch",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			data, _, err := rc.Store.GetEpoch(context.Background())
			if err != nil {
				return err
			}
			var reg wire.EpochRegistry
			_ = json.Unmarshal(data, &reg)
			if flagJSON {
				return emitJSON("leader.show", true, reg.Leaders, nil)
			}
			for _, l := range reg.Leaders {
				fmt.Printf("%s domain=%s\n", l.Pub, l.Domain)
			}
			return nil
		},
	}
	leaderCmd.AddCommand(show)
	rootCmd.AddCommand(leaderCmd)
}
