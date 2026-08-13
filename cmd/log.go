package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	c := &cobra.Command{
		Use:   "log",
		Short: "Read recent ACN stream messages",
		RunE:  runLog,
	}
	c.Flags().String("subject", "acn.>", "subject filter")
	c.Flags().Int("n", 50, "max messages")
	c.Flags().String("url", "nats://127.0.0.1:4222", "NATS URL")
	rootCmd.AddCommand(c)
}

func runLog(cmd *cobra.Command, args []string) error {
	subject, _ := cmd.Flags().GetString("subject")
	n, _ := cmd.Flags().GetInt("n")
	url, _ := cmd.Flags().GetString("url")

	c, err := bus.Connect(bus.Config{URL: url, Name: "acn-log"})
	if err != nil {
		return err
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = c.EnsureStream(ctx, 0, 0, 1)

	envs, err := c.ReadRecent(ctx, subject, n)
	if err != nil {
		return err
	}
	if flagJSON {
		return emitJSON("log", true, map[string]any{"messages": envs}, nil)
	}
	for _, e := range envs {
		fmt.Fprintf(os.Stdout, "%s %s kind=%s actor=%s\n", e.TS, e.ID[:8], e.Kind, e.Actor.Pub)
	}
	if len(envs) == 0 {
		fmt.Fprintln(os.Stderr, "no messages")
	}
	_ = wire.EnvelopeVersion
	return nil
}
