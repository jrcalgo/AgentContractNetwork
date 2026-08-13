package updater

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jrcalgo/AgentContract/internal/identity"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func bytesEqual(a, b ed25519.PublicKey) bool {
	if len(a) != len(b) {
		return false
	}
	var v byte
	for i := range a {
		v |= a[i] ^ b[i]
	}
	return v == 0
}

// Kernel is the guarded updater that only accepts policy-signed releases.
// This file is constitution-governed.
type Kernel struct {
	InstallDir string
	PolicyPub  ed25519.PublicKey
}

// VerifyRelease checks signature and returns nil if acceptable.
func (k *Kernel) VerifyRelease(env *wire.Envelope) (*wire.RuntimeRelease, error) {
	if env.Kind != wire.KindRuntimeRelease {
		return nil, fmt.Errorf("E_SIGNATURE")
	}
	if err := wire.VerifyEnvelope(env, "policy"); err != nil {
		return nil, err
	}
	var rel wire.RuntimeRelease
	if err := json.Unmarshal(env.Body, &rel); err != nil {
		return nil, err
	}
	pub, err := identity.ParsePolicyPublic(rel.Signer)
	if err != nil || !bytesEqual(pub, k.PolicyPub) {
		return nil, fmt.Errorf("E_SIGNATURE")
	}
	return &rel, nil
}

// Install places artifact bytes into a versioned directory and flips current symlink.
// Never fetches from a URL.
func (k *Kernel) Install(version string, artifact []byte, expectedDigest string) error {
	sum := sha256.Sum256(artifact)
	got := "sha256:" + hex.EncodeToString(sum[:])
	if expectedDigest != "" && got != expectedDigest {
		return fmt.Errorf("E_ARTIFACT_MISMATCH")
	}
	dir := filepath.Join(k.InstallDir, "versions", version)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	bin := filepath.Join(dir, "acn")
	if err := os.WriteFile(bin, artifact, 0o755); err != nil {
		return err
	}
	current := filepath.Join(k.InstallDir, "current")
	// keep previous
	prev := filepath.Join(k.InstallDir, "previous")
	if target, err := os.Readlink(current); err == nil {
		_ = os.Remove(prev)
		_ = os.Symlink(target, prev)
	}
	tmp := current + ".tmp"
	_ = os.Remove(tmp)
	if err := os.Symlink(dir, tmp); err != nil {
		return err
	}
	return os.Rename(tmp, current)
}

// Rollback flips current to previous without network access.
func (k *Kernel) Rollback() error {
	current := filepath.Join(k.InstallDir, "current")
	prev := filepath.Join(k.InstallDir, "previous")
	target, err := os.Readlink(prev)
	if err != nil {
		return fmt.Errorf("no previous version")
	}
	tmp := current + ".tmp"
	_ = os.Remove(tmp)
	if err := os.Symlink(target, tmp); err != nil {
		return err
	}
	return os.Rename(tmp, current)
}
