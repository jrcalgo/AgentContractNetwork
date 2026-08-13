package adapter

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
)

func TestDiscoverFailsWithoutCLI(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := Discover(Options{Preference: []string{"cursor", "claude", "codex"}})
	require.Error(t, err)
	require.Contains(t, err.Error(), "E_NO_ADAPTER")
}

func TestDiscoverFindsStubOnPATH(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "claude")
	require.NoError(t, os.WriteFile(stub, []byte("#!/bin/sh\necho stub\n"), 0o755))
	t.Setenv("PATH", dir)

	a, err := Discover(Options{Preference: []string{"claude"}})
	require.NoError(t, err)
	require.Equal(t, "claude", a.Name())
	require.True(t, a.Available())
}

func TestDiscoverHonorsOverrides(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "my-agent")
	require.NoError(t, os.WriteFile(stub, []byte("#!/bin/sh\necho ok\n"), 0o755))
	t.Setenv("PATH", dir)

	a, err := Discover(Options{
		Preference: []string{"cursor"},
		Overrides: map[string]acnconfig.AdapterBinCfg{
			"cursor": {Bin: "my-agent", Args: []string{"--run"}},
		},
	})
	require.NoError(t, err)
	require.Equal(t, "cursor", a.Name())
}

func TestOverridesFromConfigGeneric(t *testing.T) {
	o := OverridesFromConfig(nil, acnconfig.GenericAdapterCfg{Argv: []string{"mycli", "--flag"}})
	require.Equal(t, "mycli", o["generic"].Bin)
	require.Equal(t, []string{"--flag"}, o["generic"].Args)
}

func TestModelPrecedenceFlagOverNodeOverNetwork(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "claude")
	require.NoError(t, os.WriteFile(stub, []byte("#!/bin/sh\necho ok\n"), 0o755))
	t.Setenv("PATH", dir)

	a, err := Discover(Options{
		Preference:     []string{"claude"},
		GovernedModels: map[string]string{"claude": "net-model"},
	})
	require.NoError(t, err)
	require.Equal(t, "net-model", a.Resolution().Model)
	require.Equal(t, "network", a.Resolution().ModelSource)

	a, err = Discover(Options{
		Preference:     []string{"claude"},
		GovernedModels: map[string]string{"claude": "net-model"},
		Overrides:      map[string]acnconfig.AdapterBinCfg{"claude": {Bin: "claude", Model: "node-model"}},
	})
	require.NoError(t, err)
	require.Equal(t, "node-model", a.Resolution().Model)
	require.Equal(t, "node", a.Resolution().ModelSource)

	a, err = Discover(Options{
		Preference:     []string{"claude"},
		GovernedModels: map[string]string{"claude": "net-model"},
		Overrides:      map[string]acnconfig.AdapterBinCfg{"claude": {Bin: "claude", Model: "node-model"}},
		ModelOverride:  "flag-model",
	})
	require.NoError(t, err)
	require.Equal(t, "flag-model", a.Resolution().Model)
	require.Equal(t, "flag", a.Resolution().ModelSource)
}

func TestModelFlagInArgv(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "claude")
	require.NoError(t, os.WriteFile(stub, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0o755))
	t.Setenv("PATH", dir)

	a, err := Discover(Options{
		Preference:    []string{"claude"},
		ModelOverride: "gpt-x",
	})
	require.NoError(t, err)
	res, err := a.Run(context.Background(), RunRequest{Prompt: "do work", Dir: dir})
	require.NoError(t, err)
	require.Contains(t, res.Stdout, "--model")
	require.Contains(t, res.Stdout, "gpt-x")
	// model flag before prompt
	idxModel := strings.Index(res.Stdout, "--model")
	idxPrompt := strings.Index(res.Stdout, "do work")
	require.Greater(t, idxPrompt, idxModel)
}

func TestGenericModelWithoutFlagErrors(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "mycli")
	require.NoError(t, os.WriteFile(stub, []byte("#!/bin/sh\necho ok\n"), 0o755))
	t.Setenv("PATH", dir)

	_, err := Discover(Options{
		Preference: []string{"generic"},
		Overrides: map[string]acnconfig.AdapterBinCfg{
			"generic": {Bin: "mycli", Model: "local-7b"},
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "E_ADAPTER_MODEL_FLAG")
}

func TestNodeModelFlagOverride(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "mycli")
	require.NoError(t, os.WriteFile(stub, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0o755))
	t.Setenv("PATH", dir)

	a, err := Discover(Options{
		Preference: []string{"generic"},
		Overrides: map[string]acnconfig.AdapterBinCfg{
			"generic": {Bin: "mycli", Model: "local-7b", ModelFlag: "--model-name"},
		},
	})
	require.NoError(t, err)
	res, err := a.Run(context.Background(), RunRequest{Prompt: "p", Dir: dir})
	require.NoError(t, err)
	require.Contains(t, res.Stdout, "--model-name")
	require.Contains(t, res.Stdout, "local-7b")
}

func TestStreamedRunWritesToOutput(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "claude")
	require.NoError(t, os.WriteFile(stub, []byte("#!/bin/sh\necho hello-stream\n"), 0o755))
	t.Setenv("PATH", dir)

	a, err := Discover(Options{Preference: []string{"claude"}})
	require.NoError(t, err)
	var buf bytes.Buffer
	res, err := a.Run(context.Background(), RunRequest{Prompt: "p", Dir: dir, Output: &buf})
	require.NoError(t, err)
	require.Contains(t, buf.String(), "hello-stream")
	require.Contains(t, res.Stdout, "hello-stream")
}

func TestDefaultBinsMatchKnownAdapters(t *testing.T) {
	for name := range defaultBins {
		require.True(t, acnconfig.KnownAdapters[name], "defaultBins key %q not in KnownAdapters", name)
	}
	for name := range acnconfig.DefaultModelFlags {
		require.True(t, acnconfig.KnownAdapters[name], "DefaultModelFlags key %q not in KnownAdapters", name)
	}
}
