package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/jrcalgo/AgentContract/internal/telemetry"
	"github.com/jrcalgo/AgentContract/internal/version"
)

var (
	flagConfig   string
	flagNetwork  string
	flagLogLevel string
	flagJSON     bool
	flagNoFence  bool
	flagTimeout  string

	rootLogger *zap.Logger
)

var rootCmd = &cobra.Command{
	Use:           "acn",
	Short:         "Autonomous Programming Network — governance for git + CIaC + amq",
	Long:          "acn turns one git repository, one CIaC contract, and one NATS/JetStream mesh into a self-governing autonomous programming network.",
	SilenceErrors: true,
	SilenceUsage:  true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if flagNoFence && os.Getenv("ACN_DEV") != "1" {
			return fmt.Errorf("--no-fence refused unless ACN_DEV=1")
		}
		var err error
		if flagJSON {
			rootLogger, err = telemetry.NewLogger(flagLogLevel)
		} else {
			rootLogger, err = telemetry.NewDevLogger(flagLogLevel)
		}
		return err
	},
}

// Execute runs the root command.
func Execute() error {
	err := rootCmd.Execute()
	if err != nil {
		if flagJSON {
			_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
				"json_version": 1,
				"command":      "acn",
				"success":      false,
				"error":        map[string]string{"message": err.Error()},
			})
		} else {
			fmt.Fprintln(os.Stderr, "error:", err)
		}
		return err
	}
	return nil
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagConfig, "config", "", "path to node.yaml")
	rootCmd.PersistentFlags().StringVar(&flagNetwork, "network", "", "path to network.yaml")
	rootCmd.PersistentFlags().StringVar(&flagLogLevel, "log-level", "info", "debug|info|warn|error")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "emit one JSON document on stdout")
	rootCmd.PersistentFlags().BoolVar(&flagNoFence, "no-fence", false, "disable fence (requires ACN_DEV=1)")
	rootCmd.PersistentFlags().StringVar(&flagTimeout, "timeout", "", "global timeout override")

	rootCmd.AddCommand(versionCmd())
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print acn version",
		RunE: func(cmd *cobra.Command, args []string) error {
			if flagJSON {
				return json.NewEncoder(os.Stdout).Encode(map[string]any{
					"json_version": 1,
					"command":      "version",
					"success":      true,
					"result":       map[string]string{"version": version.Version},
				})
			}
			fmt.Println(version.Version)
			return nil
		},
	}
}

func emitJSON(command string, success bool, result any, errObj any) error {
	doc := map[string]any{
		"json_version": 1,
		"command":      command,
		"success":      success,
	}
	if result != nil {
		doc["result"] = result
	}
	if errObj != nil {
		doc["error"] = errObj
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}
