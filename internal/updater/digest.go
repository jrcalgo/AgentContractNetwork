package updater

import (
	"crypto/sha256"
	"encoding/hex"
)

// DigestBytes returns sha256:hex of b.
func DigestBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}
