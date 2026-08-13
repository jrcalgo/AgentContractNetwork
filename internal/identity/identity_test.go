package identity

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMemberSignVerify(t *testing.T) {
	m, err := GenerateMember()
	require.NoError(t, err)
	pub, err := m.PublicKey()
	require.NoError(t, err)
	msg := []byte("hello")
	sig, err := m.Sign(msg)
	require.NoError(t, err)
	require.NoError(t, VerifyMemberSig(pub, msg, sig))
	require.Error(t, VerifyMemberSig(pub, []byte("other"), sig))
}

func TestPolicySignVerify(t *testing.T) {
	k, err := GeneratePolicy()
	require.NoError(t, err)
	msg := SignPreimage("head", "sha256:abc", []byte(`{"h":1}`))
	sig := k.Sign(msg)
	require.True(t, VerifyPolicySig(k.Public, msg, sig))
	pub2, err := ParsePolicyPublic(k.PublicString())
	require.NoError(t, err)
	require.True(t, VerifyPolicySig(pub2, msg, sig))
}

func TestBundleRoundTrip(t *testing.T) {
	policy, err := GeneratePolicy()
	require.NoError(t, err)
	recovery, err := GenerateRecovery()
	require.NoError(t, err)
	member, err := GenerateMember()
	require.NoError(t, err)
	seed, err := member.Seed()
	require.NoError(t, err)

	b := &Bundle{
		NetworkID:   "sha256:deadbeef",
		NetworkYAML: []byte("version: 1\n"),
		CACert:      []byte("-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"),
		MemberSeed:  seed,
		PolicyPub:   policy.PublicString(),
		RecoveryPub: recovery.PublicString(),
		MeshJSON:    []byte(`{"host":"127.0.0.1"}`),
	}
	raw, err := CreateBundle(b, policy, "laptop-2")
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "x.bundle")
	require.NoError(t, WriteBundleFile(path, raw))

	parsed, err := ParseBundle(raw, policy.PublicString())
	require.NoError(t, err)
	require.Equal(t, b.NetworkID, parsed.NetworkID)
	require.Equal(t, b.PolicyPub, parsed.PolicyPub)
	require.Equal(t, seed, parsed.MemberSeed)
}

func TestBundleTamperRejected(t *testing.T) {
	policy, err := GeneratePolicy()
	require.NoError(t, err)
	recovery, err := GenerateRecovery()
	require.NoError(t, err)
	member, err := GenerateMember()
	require.NoError(t, err)
	seed, _ := member.Seed()
	b := &Bundle{
		NetworkID: "sha256:x", NetworkYAML: []byte("v:1\n"), CACert: []byte("c"),
		MemberSeed: seed, PolicyPub: policy.PublicString(), RecoveryPub: recovery.PublicString(),
		MeshJSON: []byte(`{}`),
	}
	raw, err := CreateBundle(b, policy, "m")
	require.NoError(t, err)
	raw[len(raw)/2] ^= 0xff
	_, err = ParseBundle(raw, policy.PublicString())
	require.Error(t, err)
}

func TestPinConflict(t *testing.T) {
	dir := t.TempDir()
	ps := PinStore{Dir: dir}
	require.NoError(t, ps.Pin("Pabc", "Rxyz"))
	require.NoError(t, ps.Pin("Pabc", "Rxyz"))
	require.Error(t, ps.Pin("Pother", "Rxyz"))
}
