package wire

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jrcalgo/AgentContract/internal/identity"
)

func TestCanonicalStable(t *testing.T) {
	m := map[string]any{"b": 1, "a": "x", "nested": map[string]any{"z": true, "y": 2}}
	a, err := Canonical(m)
	require.NoError(t, err)
	b, err := Canonical(m)
	require.NoError(t, err)
	require.Equal(t, string(a), string(b))
	require.Equal(t, `{"a":"x","b":1,"nested":{"y":2,"z":true}}`, string(a))
}

func TestCanonicalRejectsFloat(t *testing.T) {
	_, err := Canonical(map[string]any{"x": 1.5})
	require.Error(t, err)
}

func TestCanonicalPreservesUnknownFields(t *testing.T) {
	raw := []byte(`{"known":1,"unknown_field":"keep"}`)
	can, err := CanonicalJSON(raw)
	require.NoError(t, err)
	require.Contains(t, string(can), "unknown_field")
	require.Contains(t, string(can), "keep")
}

func TestSignVerifyMember(t *testing.T) {
	m, err := identity.GenerateMember()
	require.NoError(t, err)
	env, err := NewEnvelope("sha256:net", 1, KindIntentGoal, Actor{Name: "a", Role: "backend"}, IntentGoal{
		GoalID: "g1", Domain: "product", Title: "t", Objective: "o", Acceptance: []string{"x"}, Priority: 1, Expires: "2026-01-01T00:00:00Z", BaseHead: "sha256:h",
	})
	require.NoError(t, err)
	require.NoError(t, SignEnvelope(env, MemberSigner{Key: m}))
	require.NoError(t, VerifyEnvelope(env, "member"))
	env.Body = json.RawMessage(`{"tampered":true}`)
	require.Error(t, VerifyEnvelope(env, "member"))
}

func TestSignVerifyPolicy(t *testing.T) {
	p, err := identity.GeneratePolicy()
	require.NoError(t, err)
	env, err := NewEnvelope("sha256:net", 1, KindHead, Actor{}, Head{
		Height: 1, Parent: "", Head: "sha256:h", Commit: "c", TreeDigest: "t", IRDigest: "i",
		ProposalID: "p", GoalID: "g", Class: "additive", Epoch: 1, AcceptedAt: "t", Quorum: map[string]any{}, Signer: p.PublicString(),
	})
	require.NoError(t, err)
	require.NoError(t, SignEnvelope(env, PolicySigner{Key: p}))
	require.NoError(t, VerifyEnvelope(env, "policy"))
}

func TestGoldenCanonical(t *testing.T) {
	dir := filepath.Join("testdata", "golden")
	_ = os.MkdirAll(dir, 0o755)
	m := map[string]any{"v": 1, "kind": "head", "body": map[string]any{"height": 1}}
	can, err := Canonical(m)
	require.NoError(t, err)
	path := filepath.Join(dir, "simple.canonical.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		require.NoError(t, os.WriteFile(path, can, 0o644))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, string(want), string(can))
}
