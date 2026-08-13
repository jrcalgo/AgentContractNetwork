package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/jrcalgo/AgentContract/internal/identity"
	"github.com/jrcalgo/AgentContract/internal/updater"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func init() {
	rt := &cobra.Command{Use: "runtime", Short: "Runtime release and updater controls"}
	release := &cobra.Command{
		Use:   "release",
		Short: "Sign and publish a runtime release (policy key)",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			if rc.Policy == nil {
				return fmt.Errorf("policy key required")
			}
			ver, _ := cmd.Flags().GetString("version")
			art, _ := cmd.Flags().GetString("artifact")
			data, err := os.ReadFile(art)
			if err != nil {
				return err
			}
			sum := updater.DigestBytes(data)
			rel := wire.RuntimeRelease{
				Version: ver, Channel: rc.Network.Runtime.Channel, GitTag: "runtime-v" + ver,
				ArtifactDigest: map[string]string{"linux/amd64": sum},
				MinSupported:   rc.Network.Runtime.MinSupported,
				Signer:         rc.Policy.PublicString(),
				Schema:         map[string]int{"envelope": 1},
				Rollout:        map[string]any{"strategy": "canary", "rings": rc.Network.Runtime.CanaryRings},
			}
			env, err := wire.NewEnvelope(rc.Network.Network.ID, 0, wire.KindRuntimeRelease, wire.Actor{}, rel)
			if err != nil {
				return err
			}
			if err := wire.SignEnvelope(env, wire.PolicySigner{Key: rc.Policy}); err != nil {
				return err
			}
			if err := rc.Bus.Publish(context.Background(), env); err != nil {
				return err
			}
			if flagJSON {
				return emitJSON("runtime.release", true, rel, nil)
			}
			fmt.Printf("published runtime release %s digest=%s\n", ver, sum)
			return nil
		},
	}
	release.Flags().String("version", "", "semver")
	release.Flags().String("artifact", "", "path to acn binary artifact")
	_ = release.MarkFlagRequired("version")
	_ = release.MarkFlagRequired("artifact")

	install := &cobra.Command{
		Use:   "install",
		Short: "Verify latest runtime.release and install locally",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			art, _ := cmd.Flags().GetString("artifact")
			data, err := os.ReadFile(art)
			if err != nil {
				return err
			}
			pub, err := identity.ParsePolicyPublic(rc.Network.Identity.PolicyPubkey)
			if err != nil {
				return err
			}
			k := &updater.Kernel{InstallDir: filepath.Join(homeACN(), "runtime"), PolicyPub: pub}
			envs, err := rc.Bus.ReadRecent(context.Background(), "acn.runtime.release", 10)
			if err != nil || len(envs) == 0 {
				return fmt.Errorf("no runtime.release found")
			}
			rel, err := k.VerifyRelease(envs[len(envs)-1])
			if err != nil {
				return err
			}
			dig := rel.ArtifactDigest["linux/amd64"]
			if err := k.Install(rel.Version, data, dig); err != nil {
				return err
			}
			if flagJSON {
				return emitJSON("runtime.install", true, rel, nil)
			}
			fmt.Printf("installed runtime %s\n", rel.Version)
			return nil
		},
	}
	install.Flags().String("artifact", "", "local artifact bytes matching signed digest")
	_ = install.MarkFlagRequired("artifact")

	rollback := &cobra.Command{
		Use:   "rollback",
		Short: "Offline rollback to previous installed runtime",
		RunE: func(cmd *cobra.Command, args []string) error {
			k := &updater.Kernel{InstallDir: filepath.Join(homeACN(), "runtime")}
			if err := k.Rollback(); err != nil {
				return err
			}
			if flagJSON {
				return emitJSON("runtime.rollback", true, map[string]string{"status": "ok"}, nil)
			}
			fmt.Println("rolled back")
			return nil
		},
	}
	rt.AddCommand(release, install, rollback)
	rootCmd.AddCommand(rt)
}
