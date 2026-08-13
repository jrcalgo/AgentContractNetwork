package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/kvstore"
)

func init() {
	c := &cobra.Command{
		Use:   "status",
		Short: "Show network head, claims, and epoch",
		RunE:  runStatus,
	}
	c.Flags().String("url", "nats://127.0.0.1:4222", "NATS URL")
	c.Flags().String("network", "network.yaml", "network.yaml path")
	rootCmd.AddCommand(c)
}

func runStatus(cmd *cobra.Command, args []string) error {
	url, _ := cmd.Flags().GetString("url")
	netPath, _ := cmd.Flags().GetString("network")
	if flagNetwork != "" {
		netPath = flagNetwork
	}

	result := map[string]any{"connected": false}
	if _, err := acnconfig.LoadNetwork(netPath); err == nil {
		cfg, _ := acnconfig.LoadNetwork(netPath)
		result["network_id"] = cfg.Network.ID
		result["name"] = cfg.Network.Name
	}

	c, err := bus.Connect(bus.Config{URL: url, Name: "acn-status"})
	if err != nil {
		if flagJSON {
			return emitJSON("status", true, result, nil)
		}
		fmt.Println("mesh: unavailable")
		return nil
	}
	defer c.Close()
	result["connected"] = true

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	store := &kvstore.Store{JS: c.JS}
	_ = store.EnsureAll(ctx, time.Minute, 90*time.Second, time.Minute)
	if h, rev, err := store.GetHead(ctx); err == nil && h != nil {
		result["head"] = h
		result["head_revision"] = rev
	}
	if claims, err := store.ListClaims(ctx); err == nil {
		result["claims"] = claims
	}

	if flagJSON {
		return emitJSON("status", true, result, nil)
	}
	fmt.Printf("connected: %v\n", result["connected"])
	if h, ok := result["head"]; ok {
		fmt.Printf("head: %+v\n", h)
	} else {
		fmt.Println("head: (none)")
	}
	return nil
}
