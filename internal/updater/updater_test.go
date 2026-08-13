package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jrcalgo/AgentContract/internal/identity"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func TestSemVerClassify(t *testing.T) {
	c, err := ClassifyBump("1.2.3", "1.2.4")
	require.NoError(t, err)
	require.Equal(t, "runtime_patch", c)
	c, err = ClassifyBump("1.2.3", "1.3.0")
	require.NoError(t, err)
	require.Equal(t, "runtime_minor", c)
	c, err = ClassifyBump("1.2.3", "2.0.0")
	require.NoError(t, err)
	require.Equal(t, "runtime_major", c)
}

func TestKernelInstallRollback(t *testing.T) {
	policy, err := identity.GeneratePolicy()
	require.NoError(t, err)
	dir := t.TempDir()
	k := &Kernel{InstallDir: dir, PolicyPub: policy.Public}

	art := []byte("#!/bin/sh\necho acn\n")
	sum := sha256.Sum256(art)
	dig := "sha256:" + hex.EncodeToString(sum[:])

	rel := wire.RuntimeRelease{
		Version: "1.0.1", Channel: "stable", GitTag: "runtime-v1.0.1",
		ArtifactDigest: map[string]string{"linux/amd64": dig},
		MinSupported:   "1.0.0", Signer: policy.PublicString(),
		Schema: map[string]int{"envelope": 1},
		Rollout: map[string]any{"strategy": "canary"},
	}
	env, err := wire.NewEnvelope("sha256:n", 1, wire.KindRuntimeRelease, wire.Actor{}, rel)
	require.NoError(t, err)
	require.NoError(t, wire.SignEnvelope(env, wire.PolicySigner{Key: policy}))
	got, err := k.VerifyRelease(env)
	require.NoError(t, err)
	require.Equal(t, "1.0.1", got.Version)

	require.NoError(t, k.Install("1.0.0", []byte("old"), ""))
	require.NoError(t, k.Install("1.0.1", art, dig))
	require.NoError(t, k.Rollback())
	target, err := filepath.EvalSymlinks(filepath.Join(dir, "current"))
	require.NoError(t, err)
	require.Contains(t, target, "1.0.0")
}
