package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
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
			// Best-effort selected adapter when configs are present.
			netPath := flagNetwork
			if netPath == "" {
				netPath = filepath.Join(cwd, "network.yaml")
			}
			nodePath := flagConfig
			if nodePath == "" {
				nodePath = filepath.Join(homeACN(), "node.yaml")
			}
			if net, nerr := acnconfig.LoadNetwork(netPath); nerr == nil {
				if node, oerr := acnconfig.LoadNode(nodePath); oerr == nil {
					if a, aerr := requireAdapter(net, node, ""); aerr == nil {
						res := a.Resolution()
						attach := node.Node.AgentOutput
						if attach == "" {
							attach = "quiet"
						}
						r.Selected = &doctor.SelectedAdapter{
							Name: res.Name, Bin: res.Bin,
							Model: res.Model, ModelSource: res.ModelSource,
							Attach: attach,
						}
					}
				}
			}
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
