package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/exitcode"
	"github.com/jrcalgo/AgentContract/internal/fence"
	"github.com/jrcalgo/AgentContract/internal/identity"
)

func init() {
	c := &cobra.Command{
		Use:   "join",
		Short: "Join an existing network using a signed join bundle",
		RunE:  runJoin,
	}
	c.Flags().String("bundle", "", "path to join bundle (required)")
	c.Flags().StringSlice("roles", nil, "roles this node will fill")
	_ = c.MarkFlagRequired("bundle")
	rootCmd.AddCommand(c)
}

func runJoin(cmd *cobra.Command, args []string) error {
	bundlePath, _ := cmd.Flags().GetString("bundle")
	roles, _ := cmd.Flags().GetStringSlice("roles")

	raw, err := os.ReadFile(bundlePath)
	if err != nil {
		return err
	}
	b, err := identity.ParseBundle(raw, "")
	if err != nil {
		fmt.Fprintln(os.Stderr, "join refused:", err)
		os.Exit(exitcode.JoinRefused)
	}

	cfg, err := acnconfig.LoadNetworkBytes(b.NetworkYAML)
	if err != nil {
		fmt.Fprintln(os.Stderr, "join refused: invalid network.yaml in bundle:", err)
		os.Exit(exitcode.JoinRefused)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	id, err := fence.DeriveFromDir(cwd, cfg.Network.Name)
	if err != nil {
		fmt.Fprintln(os.Stderr, "join refused:", err)
		os.Exit(exitcode.JoinRefused)
	}
	if id.NetworkID != b.NetworkID {
		fmt.Fprintf(os.Stderr, "join refused: network_id mismatch local=%s bundle=%s\n", id.NetworkID, b.NetworkID)
		os.Exit(exitcode.JoinRefused)
	}

	pins := identity.PinStore{Dir: filepath.Join(homeACN(), "pins", cfg.Network.Name)}
	if err := pins.Pin(b.PolicyPub, b.RecoveryPub); err != nil {
		fmt.Fprintln(os.Stderr, "join refused:", err)
		os.Exit(exitcode.JoinRefused)
	}

	keysDir := filepath.Join(homeACN(), "keys", cfg.Network.Name)
	if err := identity.EnsureDir(keysDir); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(keysDir, "member.nk"), b.MemberSeed, 0o400); err != nil {
		return err
	}
	if len(b.CACert) > 0 {
		_ = os.WriteFile(filepath.Join(keysDir, "ca.crt"), b.CACert, 0o644)
	}

	hostname, _ := os.Hostname()
	node := acnconfig.DefaultNode(hostname)
	node.Node.Roles = roles
	node.Node.PolicySigner = false
	if err := acnconfig.SaveNode(filepath.Join(homeACN(), "node.yaml"), &node); err != nil {
		return err
	}

	result := map[string]any{
		"network_id": id.NetworkID,
		"name":       cfg.Network.Name,
		"roles":      roles,
		"policy_pub": b.PolicyPub,
	}
	if flagJSON {
		return emitJSON("join", true, result, nil)
	}
	fmt.Printf("Joined network %s (%s)\n", cfg.Network.Name, id.NetworkID)
	return nil
}
