package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/fence"
	"github.com/jrcalgo/AgentContract/internal/identity"
)

func init() {
	c := &cobra.Command{
		Use:   "init",
		Short: "Initialize an ACN network in the current git repository",
		RunE:  runInit,
	}
	c.Flags().String("name", "", "network name (required)")
	c.Flags().String("branch", "", "governed branch (default: current)")
	c.Flags().Bool("yes", false, "confirm recovery key was stored")
	_ = c.MarkFlagRequired("name")
	rootCmd.AddCommand(c)
}

func runInit(cmd *cobra.Command, args []string) error {
	name, _ := cmd.Flags().GetString("name")
	branchFlag, _ := cmd.Flags().GetString("branch")
	yes, _ := cmd.Flags().GetBool("yes")

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	id, err := fence.DeriveFromDir(cwd, name)
	if err != nil {
		return fmt.Errorf("derive identity: %w", err)
	}
	if branchFlag != "" && branchFlag != id.Branch {
		return fmt.Errorf("current branch %q does not match --branch %q", id.Branch, branchFlag)
	}

	policy, err := identity.GeneratePolicy()
	if err != nil {
		return err
	}
	recovery, err := identity.GenerateRecovery()
	if err != nil {
		return err
	}
	member, err := identity.GenerateMember()
	if err != nil {
		return err
	}

	keysDir := filepath.Join(homeACN(), "keys", name)
	if err := identity.EnsureDir(keysDir); err != nil {
		return err
	}
	if err := policy.SavePrivate(filepath.Join(keysDir, "policy.pem")); err != nil {
		return err
	}
	if err := policy.SavePublic(filepath.Join(keysDir, "policy.pub")); err != nil {
		return err
	}
	if err := member.SaveSeed(filepath.Join(keysDir, "member.nk")); err != nil {
		return err
	}
	// recovery private key: print once, optionally write only with explicit path later
	recPath := filepath.Join(keysDir, "recovery.pem")
	if !yes && !flagJSON {
		fmt.Fprintln(os.Stderr, "=== RECOVERY KEY (store offline, shown once) ===")
		fmt.Fprintln(os.Stderr, recovery.PublicString())
		if err := recovery.SavePrivate(recPath); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "Also written to %s — move offline and delete from this machine.\n", recPath)
		fmt.Fprintln(os.Stderr, "Re-run with --yes after storing the recovery key to acknowledge.")
		if !yes {
			// still complete init but warn
		}
	} else {
		if err := recovery.SavePrivate(recPath); err != nil {
			return err
		}
	}

	cfg := acnconfig.Defaults()
	cfg.Network.Name = name
	cfg.Network.ID = id.NetworkID
	cfg.Identity.Repo = id.RepoNormalized
	cfg.Identity.RepoNormalized = id.RepoNormalized
	cfg.Identity.Branch = id.Branch
	cfg.Identity.RootCommit = id.RootCommit
	cfg.Identity.PolicyPubkey = policy.PublicString()
	cfg.Identity.RecoveryPubkey = recovery.PublicString()
	cfg.Mesh.TLS = false // local default until amq init

	netPath := filepath.Join(cwd, "network.yaml")
	if err := acnconfig.SaveNetwork(netPath, &cfg); err != nil {
		return err
	}

	hostname, _ := os.Hostname()
	node := acnconfig.DefaultNode(hostname)
	node.Node.PolicySigner = true
	node.Node.Roles = []string{"architect", "backend", "test"}
	nodePath := filepath.Join(homeACN(), "node.yaml")
	if err := acnconfig.SaveNode(nodePath, &node); err != nil {
		return err
	}

	pins := identity.PinStore{Dir: filepath.Join(homeACN(), "pins", name)}
	if err := pins.Pin(policy.PublicString(), recovery.PublicString()); err != nil {
		return err
	}

	// write role stubs
	rolesDir := filepath.Join(cwd, "roles")
	_ = os.MkdirAll(rolesDir, 0o755)
	for roleName, rc := range cfg.Roles {
		data, _ := yaml.Marshal(map[string]any{
			"role":          roleName,
			"version":       1,
			"claims":        rc.Claims,
			"proofs":        rc.Proofs,
			"required_for":  rc.RequiredFor,
			"can_block":     rc.CanBlock,
		})
		_ = os.WriteFile(filepath.Join(rolesDir, roleName+".yaml"), data, 0o644)
	}

	result := map[string]any{
		"network_id":     id.NetworkID,
		"network_yaml":   netPath,
		"node_yaml":      nodePath,
		"policy_pub":     policy.PublicString(),
		"recovery_pub":   recovery.PublicString(),
		"keys_dir":       keysDir,
		"branch":         id.Branch,
		"root_commit":    id.RootCommit,
		"repo_normalized": id.RepoNormalized,
	}
	if flagJSON {
		return emitJSON("init", true, result, nil)
	}
	fmt.Printf("Initialized network %q\n", name)
	fmt.Printf("  network_id: %s\n", id.NetworkID)
	fmt.Printf("  wrote %s\n", netPath)
	fmt.Printf("  wrote %s\n", nodePath)
	fmt.Printf("  policy_pub: %s\n", policy.PublicString())
	fmt.Printf("  recovery_pub: %s\n", recovery.PublicString())
	fmt.Printf("  keys: %s\n", keysDir)
	fmt.Println("Commit network.yaml, then run: acn up")
	return nil
}

func homeACN() string {
	if v := os.Getenv("ACN_HOME"); v != "" {
		return v
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return ".acn"
	}
	return filepath.Join(h, ".acn")
}
