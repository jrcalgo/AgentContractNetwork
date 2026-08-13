package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/testkit"
)

func init() {
	c := &cobra.Command{
		Use:   "sim",
		Short: "Run an in-process simulated network scenario",
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _ := cmd.Flags().GetString("scenario")
			res, err := testkit.RunScenario(name)
			if err != nil {
				return err
			}
			if flagJSON {
				return emitJSON("sim", true, res, nil)
			}
			fmt.Printf("scenario=%s ok=%v height=%d\n", res.Name, res.OK, res.Height)
			return nil
		},
	}
	c.Flags().String("scenario", "additive_two_agents", "scenario name")
	rootCmd.AddCommand(c)
}
