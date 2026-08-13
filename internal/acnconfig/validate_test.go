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

func TestUnknownAdapterInModelsRejected(t *testing.T) {
	cfg := Defaults()
	cfg.Network.Name = "x"
	cfg.Adapters.Models = map[string]string{"not-real": "m"}
	err := ValidateNetwork(&cfg)
	require.Error(t, err)
	require.Contains(t, err.Error(), "adapters.models")
}

func TestUnknownAdapterInPreferenceRejected(t *testing.T) {
	cfg := Defaults()
	cfg.Network.Name = "x"
	cfg.Adapters.Preference = []string{"not-real"}
	err := ValidateNetwork(&cfg)
	require.Error(t, err)
	require.Contains(t, err.Error(), "adapters.preference")
}

func TestEmptyModelValueRejected(t *testing.T) {
	cfg := Defaults()
	cfg.Network.Name = "x"
	cfg.Adapters.Models = map[string]string{"claude": "  "}
	err := ValidateNetwork(&cfg)
	require.Error(t, err)
	require.Contains(t, err.Error(), "non-empty")
}

func TestAgentOutputEnum(t *testing.T) {
	n := DefaultNode("h")
	for _, v := range []string{"", "quiet", "attached"} {
		n.Node.AgentOutput = v
		require.NoError(t, ValidateNode(&n), v)
	}
	n.Node.AgentOutput = "loud"
	require.Error(t, ValidateNode(&n))
}

func TestNodeGenericModelRequiresFlag(t *testing.T) {
	n := DefaultNode("h")
	n.Adapters["generic"] = AdapterBinCfg{Bin: "mycli", Model: "local"}
	err := ValidateNode(&n)
	require.Error(t, err)
	require.Contains(t, err.Error(), "model_flag")
}

func TestModelsRoundTrip(t *testing.T) {
	cfg := Defaults()
	cfg.Network.Name = "notes-factory"
	cfg.Adapters.Models = map[string]string{"claude": "claude-sonnet-4"}
	dir := t.TempDir()
	path := filepath.Join(dir, "network.yaml")
	require.NoError(t, SaveNetwork(path, &cfg))
	loaded, err := LoadNetwork(path)
	require.NoError(t, err)
	require.Equal(t, "claude-sonnet-4", loaded.Adapters.Models["claude"])
}
