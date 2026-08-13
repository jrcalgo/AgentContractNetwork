package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
)

const (
	policyPEMType   = "ACN POLICY PRIVATE KEY"
	recoveryPEMType = "ACN RECOVERY PRIVATE KEY"
)

// PolicyKey is the Ed25519 key that alone may sign heads and runtime releases.
type PolicyKey struct {
	Private ed25519.PrivateKey
	Public  ed25519.PublicKey
}

// GeneratePolicy creates a new policy keypair.
func GeneratePolicy() (*PolicyKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &PolicyKey{Private: priv, Public: pub}, nil
}

func (k *PolicyKey) PublicString() string {
	return "P" + base64.RawURLEncoding.EncodeToString(k.Public)
}

func (k *PolicyKey) Sign(data []byte) []byte {
	return ed25519.Sign(k.Private, data)
}

func (k *PolicyKey) SavePrivate(path string) error {
	block := &pem.Block{Type: policyPEMType, Bytes: k.Private}
	return writePrivate(path, pem.EncodeToMemory(block))
}

func (k *PolicyKey) SavePublic(path string) error {
	return os.WriteFile(path, []byte(k.PublicString()+"\n"), 0o644)
}

// LoadPolicyPrivate loads a policy private key from PEM.
func LoadPolicyPrivate(path string) (*PolicyKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block == nil || block.Type != policyPEMType {
		return nil, fmt.Errorf("invalid policy key PEM in %s", path)
	}
	if len(block.Bytes) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid policy private key size")
	}
	priv := ed25519.PrivateKey(block.Bytes)
	return &PolicyKey{Private: priv, Public: priv.Public().(ed25519.PublicKey)}, nil
}

// ParsePolicyPublic parses a P-prefixed base64url public key.
func ParsePolicyPublic(s string) (ed25519.PublicKey, error) {
	if len(s) < 2 || s[0] != 'P' {
		return nil, fmt.Errorf("policy public key must start with P")
	}
	raw, err := base64.RawURLEncoding.DecodeString(s[1:])
	if err != nil {
		return nil, err
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid policy public key size")
	}
	return ed25519.PublicKey(raw), nil
}

// VerifyPolicySig verifies a policy signature.
func VerifyPolicySig(pub ed25519.PublicKey, data, sig []byte) bool {
	return ed25519.Verify(pub, data, sig)
}
