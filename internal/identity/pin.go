package identity

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PinStore persists pinned policy/recovery public keys for a node.
type PinStore struct {
	Dir string
}

func (p PinStore) policyPath() string   { return filepath.Join(p.Dir, "policy.pub") }
func (p PinStore) recoveryPath() string { return filepath.Join(p.Dir, "recovery.pub") }

// Pin writes public keys if not already pinned; refuses conflicts.
func (p PinStore) Pin(policyPub, recoveryPub string) error {
	if err := EnsureDir(p.Dir); err != nil {
		return err
	}
	if err := pinOne(p.policyPath(), policyPub); err != nil {
		return fmt.Errorf("policy pin: %w", err)
	}
	if err := pinOne(p.recoveryPath(), recoveryPub); err != nil {
		return fmt.Errorf("recovery pin: %w", err)
	}
	return nil
}

func pinOne(path, value string) error {
	value = strings.TrimSpace(value)
	existing, err := os.ReadFile(path)
	if err == nil {
		if strings.TrimSpace(string(existing)) != value {
			return fmt.Errorf("pinned key conflict at %s", path)
		}
		return nil
	}
	if !os.IsNotExist(err) {
		return err
	}
	return os.WriteFile(path, []byte(value+"\n"), 0o644)
}

// LoadPolicyPin returns the pinned policy public key.
func (p PinStore) LoadPolicyPin() (string, error) {
	data, err := os.ReadFile(p.policyPath())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}
