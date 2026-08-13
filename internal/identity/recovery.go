package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
)

// RecoveryKey is the offline key that may authorize policy rotation.
type RecoveryKey struct {
	Private ed25519.PrivateKey
	Public  ed25519.PublicKey
}

func GenerateRecovery() (*RecoveryKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &RecoveryKey{Private: priv, Public: pub}, nil
}

func (k *RecoveryKey) PublicString() string {
	return "R" + base64.RawURLEncoding.EncodeToString(k.Public)
}

func (k *RecoveryKey) Sign(data []byte) []byte {
	return ed25519.Sign(k.Private, data)
}

func (k *RecoveryKey) SavePrivate(path string) error {
	block := &pem.Block{Type: recoveryPEMType, Bytes: k.Private}
	return writePrivate(path, pem.EncodeToMemory(block))
}

func LoadRecoveryPrivate(path string) (*RecoveryKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block == nil || block.Type != recoveryPEMType {
		return nil, fmt.Errorf("invalid recovery key PEM in %s", path)
	}
	if len(block.Bytes) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid recovery private key size")
	}
	priv := ed25519.PrivateKey(block.Bytes)
	return &RecoveryKey{Private: priv, Public: priv.Public().(ed25519.PublicKey)}, nil
}

func ParseRecoveryPublic(s string) (ed25519.PublicKey, error) {
	if len(s) < 2 || s[0] != 'R' {
		return nil, fmt.Errorf("recovery public key must start with R")
	}
	raw, err := base64.RawURLEncoding.DecodeString(s[1:])
	if err != nil {
		return nil, err
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid recovery public key size")
	}
	return ed25519.PublicKey(raw), nil
}

func VerifyRecoverySig(pub ed25519.PublicKey, data, sig []byte) bool {
	return ed25519.Verify(pub, data, sig)
}
