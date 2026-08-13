package acnconfig

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// LoadNetwork loads and validates network.yaml from path.
// Unknown fields are rejected.
func LoadNetwork(path string) (*NetworkConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read network config: %w", err)
	}
	return LoadNetworkBytes(data)
}

// LoadNetworkBytes parses and validates network config from YAML bytes.
func LoadNetworkBytes(data []byte) (*NetworkConfig, error) {
	cfg := Defaults()
	if err := decodeStrict(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse network config: %w", err)
	}
	if err := ValidateNetwork(&cfg); err != nil {
		return nil, fmt.Errorf("validate network config: %w", err)
	}
	return &cfg, nil
}

// LoadNode loads and validates node.yaml from path.
func LoadNode(path string) (*NodeConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read node config: %w", err)
	}
	hostname, _ := os.Hostname()
	cfg := DefaultNode(hostname)
	if err := decodeStrict(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse node config: %w", err)
	}
	if cfg.Node.AgentOutput == "" {
		cfg.Node.AgentOutput = "quiet"
	}
	if err := ValidateNode(&cfg); err != nil {
		return nil, fmt.Errorf("validate node config: %w", err)
	}
	return &cfg, nil
}

// SaveNetwork writes cfg as YAML to path.
func SaveNetwork(path string, cfg *NetworkConfig) error {
	if err := ValidateNetwork(cfg); err != nil {
		return err
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// SaveNode writes cfg as YAML to path.
func SaveNode(path string, cfg *NodeConfig) error {
	if err := ValidateNode(cfg); err != nil {
		return err
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func decodeStrict(data []byte, out any) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		return err
	}
	return nil
}
