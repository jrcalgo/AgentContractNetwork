package bus

import (
	"context"
	"testing"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
	"github.com/stretchr/testify/require"

	"github.com/jrcalgo/AgentContract/internal/identity"
	"github.com/jrcalgo/AgentContract/internal/kvstore"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

func startServer(t *testing.T) (url string, cleanup func()) {
	t.Helper()
	opts := &natsserver.Options{
		Host:      "127.0.0.1",
		Port:      -1,
		JetStream: true,
		StoreDir:  t.TempDir(),
		NoLog:     true,
		NoSigs:    true,
	}
	ns, err := natsserver.NewServer(opts)
	require.NoError(t, err)
	go ns.Start()
	if !ns.ReadyForConnections(5 * time.Second) {
		t.Fatal("nats server not ready")
	}
	return ns.ClientURL(), func() { ns.Shutdown() }
}

func TestPublishAndKV(t *testing.T) {
	url, cleanup := startServer(t)
	defer cleanup()

	c, err := Connect(Config{URL: url, Name: "test"})
	require.NoError(t, err)
	defer c.Close()

	ctx := context.Background()
	require.NoError(t, c.EnsureStream(ctx, time.Hour, 1<<20, 1))

	store := &kvstore.Store{JS: c.JS}
	require.NoError(t, store.EnsureAll(ctx, time.Minute, 90*time.Second, time.Minute))

	m, err := identity.GenerateMember()
	require.NoError(t, err)
	env, err := wire.NewEnvelope("sha256:test", 0, wire.KindNodeHello, wire.Actor{Name: "n"}, map[string]string{"hi": "there"})
	require.NoError(t, err)
	require.NoError(t, wire.SignEnvelope(env, wire.MemberSigner{Key: m}))
	require.NoError(t, c.Publish(ctx, env))

	h := &wire.Head{Height: 1, Head: "sha256:h", Commit: "c", TreeDigest: "t", IRDigest: "i", Class: "additive", Signer: "P"}
	rev, err := store.CASHead(ctx, h, 0)
	require.NoError(t, err)
	require.NotZero(t, rev)

	got, gotRev, err := store.GetHead(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(1), got.Height)
	require.Equal(t, rev, gotRev)

	_, err = store.CASHead(ctx, h, 0)
	require.Error(t, err)

	lease := kvstore.ClaimLease{Scope: "ciac:x", Holder: "U", GoalID: "g", Until: kvstore.LeaseUntil(time.Minute)}
	crev, err := store.CreateClaim(ctx, "ciac:x", lease)
	require.NoError(t, err)
	require.NotZero(t, crev)
	_, err = store.CreateClaim(ctx, "ciac:x", lease)
	require.Error(t, err)
}

func TestValidateInbound(t *testing.T) {
	m, err := identity.GenerateMember()
	require.NoError(t, err)
	pub, _ := m.PublicKey()
	env, err := wire.NewEnvelope("sha256:net", 1, wire.KindNodeHeartbeat, wire.Actor{Name: "a"}, wire.NodeHeartbeat{Pub: pub, Name: "a", Runtime: "1.0.0"})
	require.NoError(t, err)
	require.NoError(t, wire.SignEnvelope(env, wire.MemberSigner{Key: m}))
	data, err := wire.MarshalEnvelope(env)
	require.NoError(t, err)

	ic := InboundContext{NetworkID: "sha256:net", EpochMembers: map[string]bool{pub: true}}
	got, err := ValidateInbound(data, ic)
	require.NoError(t, err)
	require.Equal(t, env.ID, got.ID)

	ic.NetworkID = "sha256:other"
	_, err = ValidateInbound(data, ic)
	require.Error(t, err)
}
