package identity

import (
	"fmt"
	"os"

	"github.com/nats-io/nkeys"
)

// MemberKey is an NKey used for mesh auth and body signatures.
type MemberKey struct {
	kp nkeys.KeyPair
}

// GenerateMember creates a new user NKey pair.
func GenerateMember() (*MemberKey, error) {
	kp, err := nkeys.CreateUser()
	if err != nil {
		return nil, err
	}
	return &MemberKey{kp: kp}, nil
}

// LoadMemberSeed loads a member key from a seed file.
func LoadMemberSeed(path string) (*MemberKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	kp, err := nkeys.FromSeed(trimSpaceBytes(data))
	if err != nil {
		return nil, fmt.Errorf("parse member seed: %w", err)
	}
	return &MemberKey{kp: kp}, nil
}

func (m *MemberKey) PublicKey() (string, error) {
	return m.kp.PublicKey()
}

func (m *MemberKey) Seed() ([]byte, error) {
	return m.kp.Seed()
}

func (m *MemberKey) Sign(data []byte) ([]byte, error) {
	return m.kp.Sign(data)
}

func (m *MemberKey) SaveSeed(path string) error {
	seed, err := m.Seed()
	if err != nil {
		return err
	}
	return writePrivate(path, seed)
}

// VerifyMemberSig verifies an NKey signature over data.
func VerifyMemberSig(pub string, data, sig []byte) error {
	kp, err := nkeys.FromPublicKey(pub)
	if err != nil {
		return err
	}
	return kp.Verify(data, sig)
}

func trimSpaceBytes(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r' || b[len(b)-1] == ' ') {
		b = b[:len(b)-1]
	}
	return b
}
