package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/identity"
)

func init() {
	root := &cobra.Command{Use: "bundle", Short: "Join bundle export/import"}
	exp := &cobra.Command{
		Use:   "export",
		Short: "Export a signed join bundle for a new member",
		RunE:  runBundleExport,
	}
	exp.Flags().String("member", "", "member name (required)")
	exp.Flags().String("out", "", "output path (required)")
	exp.Flags().String("network", "network.yaml", "path to network.yaml")
	_ = exp.MarkFlagRequired("member")
	_ = exp.MarkFlagRequired("out")
	root.AddCommand(exp)

	imp := &cobra.Command{
		Use:   "import",
		Short: "Verify a join bundle file",
		RunE:  runBundleImport,
	}
	imp.Flags().String("file", "", "bundle path (required)")
	_ = imp.MarkFlagRequired("file")
	root.AddCommand(imp)
	rootCmd.AddCommand(root)
}

func runBundleExport(cmd *cobra.Command, args []string) error {
	memberName, _ := cmd.Flags().GetString("member")
	outPath, _ := cmd.Flags().GetString("out")
	netPath, _ := cmd.Flags().GetString("network")
	if flagNetwork != "" {
		netPath = flagNetwork
	}

	cfg, err := acnconfig.LoadNetwork(netPath)
	if err != nil {
		return err
	}
	keysDir := filepath.Join(homeACN(), "keys", cfg.Network.Name)
	policy, err := identity.LoadPolicyPrivate(filepath.Join(keysDir, "policy.pem"))
	if err != nil {
		return fmt.Errorf("load policy key: %w", err)
	}
	newMember, err := identity.GenerateMember()
	if err != nil {
		return err
	}
	seed, err := newMember.Seed()
	if err != nil {
		return err
	}
	netYAML, err := os.ReadFile(netPath)
	if err != nil {
		return err
	}
	mesh, _ := json.Marshal(map[string]any{
		"host": cfg.Mesh.Host, "client_port": cfg.Mesh.ClientPort, "stream": cfg.Mesh.Stream,
	})
	ca, _ := os.ReadFile(filepath.Join(keysDir, "ca.crt"))
	b := &identity.Bundle{
		NetworkID:   cfg.Network.ID,
		NetworkYAML: netYAML,
		CACert:      ca,
		MemberSeed:  seed,
		PolicyPub:   cfg.Identity.PolicyPubkey,
		RecoveryPub: cfg.Identity.RecoveryPubkey,
		MeshJSON:    mesh,
	}
	raw, err := identity.CreateBundle(b, policy, memberName)
	if err != nil {
		return err
	}
	if err := identity.WriteBundleFile(outPath, raw); err != nil {
		return err
	}
	// also save the seed under members/ for operator records
	_ = os.MkdirAll(filepath.Join(keysDir, "members"), 0o700)
	_ = os.WriteFile(filepath.Join(keysDir, "members", memberName+".nk"), seed, 0o400)

	if flagJSON {
		return emitJSON("bundle.export", true, map[string]any{"out": outPath, "member": memberName}, nil)
	}
	fmt.Printf("Wrote join bundle for %s to %s\n", memberName, outPath)
	return nil
}

func runBundleImport(cmd *cobra.Command, args []string) error {
	file, _ := cmd.Flags().GetString("file")
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	b, err := identity.ParseBundle(raw, "")
	if err != nil {
		return err
	}
	if flagJSON {
		return emitJSON("bundle.import", true, map[string]any{
			"network_id": b.NetworkID, "policy_pub": b.PolicyPub, "member": b.Manifest.MemberName,
		}, nil)
	}
	fmt.Printf("Bundle OK network_id=%s member=%s\n", b.NetworkID, b.Manifest.MemberName)
	return nil
}
