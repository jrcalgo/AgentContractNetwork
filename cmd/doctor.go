package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/doctor"
	"github.com/jrcalgo/AgentContract/internal/exitcode"
)

func init() {
	rootCmd.AddCommand(doctorCmd())
}

func doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Inspect git identity, toolchains, and coding agents",
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			r := doctor.Run(cwd)
			if flagJSON {
				data, err := doctor.FormatJSON(r)
				if err != nil {
					return err
				}
				fmt.Println(string(data))
			} else {
				fmt.Print(doctor.FormatHuman(r))
			}
			if !r.Success {
				os.Exit(exitcode.ConfigInvalid)
			}
			return nil
		},
	}
}
