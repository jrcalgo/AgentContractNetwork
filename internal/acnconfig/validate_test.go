package acnconfig

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDefaultsValidate(t *testing.T) {
	cfg := Defaults()
	cfg.Network.Name = "test-net"
	require.NoError(t, ValidateNetwork(&cfg))
}

func TestRejectUnknownFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "network.yaml")
	require.NoError(t, os.WriteFile(path, []byte(`
version: 1
network:
  name: x
  epoch_length: 24h
  not_a_real_field: true
`), 0o644))
	_, err := LoadNetwork(path)
	require.Error(t, err)
}

func TestLeaseRenewConstraint(t *testing.T) {
	cfg := Defaults()
	cfg.Network.Name = "x"
	cfg.Work.LeaseTTL = Duration(10 * time.Minute)
	cfg.Work.LeaseRenewInterval = Duration(5 * time.Minute)
	err := ValidateNetwork(&cfg)
	require.Error(t, err)
	require.Contains(t, err.Error(), "lease_renew_interval")
}

func TestLeadershipModeRatioRequiresRatio(t *testing.T) {
	cfg := Defaults()
	cfg.Network.Name = "x"
	cfg.Leadership.Mode = "ratio"
	cfg.Leadership.Ratio = 0
	require.Error(t, ValidateNetwork(&cfg))
}

func TestProdAutoRequiresRollback(t *testing.T) {
	cfg := Defaults()
	cfg.Network.Name = "x"
	cfg.Deploy.Enabled = true
	cfg.Deploy.Rollback.Automatic = false
	cfg.Deploy.Targets["prod"] = DeployTarget{Mode: "k8s", Auto: "majority_and_health"}
	err := ValidateNetwork(&cfg)
	require.Error(t, err)
	require.Contains(t, err.Error(), "rollback.automatic")
}

func TestRoundTrip(t *testing.T) {
	cfg := Defaults()
	cfg.Network.Name = "notes-factory"
	cfg.Identity.Branch = "main"
	cfg.Identity.Repo = "git@github.com:org/notes.git"
	dir := t.TempDir()
	path := filepath.Join(dir, "network.yaml")
	require.NoError(t, SaveNetwork(path, &cfg))
	loaded, err := LoadNetwork(path)
	require.NoError(t, err)
	require.Equal(t, "notes-factory", loaded.Network.Name)
	require.Equal(t, Duration(24*time.Hour), loaded.Network.EpochLength)
}

func TestNodeValidate(t *testing.T) {
	n := DefaultNode("host-1")
	require.NoError(t, ValidateNode(&n))
	n.Node.MeshMode = "weird"
	require.Error(t, ValidateNode(&n))
}
