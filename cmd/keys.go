package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/identity"
)

func init() {
	keys := &cobra.Command{Use: "keys", Short: "Manage ACN key material"}
	gen := &cobra.Command{
		Use:   "generate",
		Short: "Generate member / policy / recovery keys",
		RunE: func(cmd *cobra.Command, args []string) error {
			kind, _ := cmd.Flags().GetString("kind")
			name, _ := cmd.Flags().GetString("name")
			dir := filepath.Join(homeACN(), "keys", name)
			if err := identity.EnsureDir(dir); err != nil {
				return err
			}
			switch kind {
			case "member":
				m, err := identity.GenerateMember()
				if err != nil {
					return err
				}
				path := filepath.Join(dir, "member.nk")
				if err := m.SaveSeed(path); err != nil {
					return err
				}
				pub, _ := m.PublicKey()
				return printKeys("member", pub, path)
			case "policy":
				p, err := identity.GeneratePolicy()
				if err != nil {
					return err
				}
				if err := p.SavePrivate(filepath.Join(dir, "policy.pem")); err != nil {
					return err
				}
				if err := p.SavePublic(filepath.Join(dir, "policy.pub")); err != nil {
					return err
				}
				return printKeys("policy", p.PublicString(), filepath.Join(dir, "policy.pem"))
			case "recovery":
				r, err := identity.GenerateRecovery()
				if err != nil {
					return err
				}
				path := filepath.Join(dir, "recovery.pem")
				if err := r.SavePrivate(path); err != nil {
					return err
				}
				return printKeys("recovery", r.PublicString(), path)
			default:
				return fmt.Errorf("unknown kind %q", kind)
			}
		},
	}
	gen.Flags().String("kind", "member", "member|policy|recovery")
	gen.Flags().String("name", "default", "network name for key directory")
	keys.AddCommand(gen)

	show := &cobra.Command{
		Use:   "show",
		Short: "Show public keys for a network",
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _ := cmd.Flags().GetString("name")
			dir := filepath.Join(homeACN(), "keys", name)
			m, err := identity.LoadMemberSeed(filepath.Join(dir, "member.nk"))
			if err != nil {
				return err
			}
			pub, _ := m.PublicKey()
			out := map[string]string{"member": pub}
			if p, err := identity.LoadPolicyPrivate(filepath.Join(dir, "policy.pem")); err == nil {
				out["policy"] = p.PublicString()
			}
			if flagJSON {
				return emitJSON("keys.show", true, out, nil)
			}
			for k, v := range out {
				fmt.Printf("%s: %s\n", k, v)
			}
			return nil
		},
	}
	show.Flags().String("name", "default", "network name")
	keys.AddCommand(show)
	rootCmd.AddCommand(keys)
}

func printKeys(kind, pub, path string) error {
	if flagJSON {
		return emitJSON("keys.generate", true, map[string]string{"kind": kind, "pub": pub, "path": path}, nil)
	}
	fmt.Printf("%s pub: %s\npath: %s\n", kind, pub, path)
	return nil
}
