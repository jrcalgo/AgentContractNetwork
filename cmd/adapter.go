package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/adapter"
)

func requireAdapter(net *acnconfig.NetworkConfig, node *acnconfig.NodeConfig, modelOverride string) (adapter.Adapter, error) {
	return adapter.Discover(adapter.Options{
		Preference:     net.Adapters.Preference,
		Overrides:      adapter.OverridesFromConfig(node.Adapters, net.Adapters.Generic),
		GovernedModels: net.Adapters.Models,
		ModelOverride:  modelOverride,
	})
}

// attachEnabled: explicit flag wins, otherwise node.agent_output.
func attachEnabled(cmd *cobra.Command, node *acnconfig.NodeConfig) bool {
	if cmd.Flags().Changed("attach") {
		v, _ := cmd.Flags().GetBool("attach")
		return v
	}
	return node.Node.AgentOutput == "attached"
}

func init() {
	ad := &cobra.Command{Use: "adapter", Short: "Inspect coding agent adapter resolution"}
	show := &cobra.Command{
		Use:   "show",
		Short: "Show selected adapter, model, and attach mode",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(false)
			if err != nil {
				return err
			}
			defer rc.Close()
			model, _ := cmd.Flags().GetString("model")
			a, err := requireAdapter(rc.Network, rc.Node, model)
			if err != nil {
				return err
			}
			res := a.Resolution()
			ver, _ := a.Version()
			attach := "quiet"
			if rc.Node.Node.AgentOutput == "attached" {
				attach = "attached"
			}
			argv := []string{res.Bin}
			argv = append(argv, res.Args...)
			if res.Model != "" {
				argv = append(argv, res.ModelFlag, res.Model)
			}
			argv = append(argv, "<prompt>")
			out := map[string]any{
				"name":         res.Name,
				"bin":          res.Bin,
				"args":         res.Args,
				"argv":         argv,
				"model":        res.Model,
				"model_flag":   res.ModelFlag,
				"model_source": res.ModelSource,
				"version":      ver,
				"attach":       attach,
			}
			if flagJSON {
				return emitJSON("adapter.show", true, out, nil)
			}
			fmt.Printf("adapter: %s\n", res.Name)
			fmt.Printf("bin: %s\n", res.Bin)
			fmt.Printf("argv: %v\n", argv)
			if res.Model != "" {
				fmt.Printf("model: %s (%s)\n", res.Model, res.ModelSource)
			} else {
				fmt.Printf("model: (cli default)\n")
			}
			fmt.Printf("version: %s\n", ver)
			fmt.Printf("attach: %s\n", attach)
			return nil
		},
	}
	show.Flags().String("model", "", "preview model override")
	ad.AddCommand(show)
	rootCmd.AddCommand(ad)
}
