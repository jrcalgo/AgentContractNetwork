package agent

import (
	"context"
	"time"

	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/identity"
	"github.com/jrcalgo/AgentContract/internal/kvstore"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// HeartbeatLoop publishes capability heartbeats until ctx is done.
func HeartbeatLoop(ctx context.Context, b *bus.Conn, store *kvstore.Store, member *identity.MemberKey, networkID, name, runtime string, roles []string, every time.Duration) error {
	if every <= 0 {
		every = 30 * time.Second
	}
	pub, err := member.PublicKey()
	if err != nil {
		return err
	}
	tick := func() error {
		body := wire.NodeHeartbeat{
			Pub: pub, Name: name, Roles: roles, Runtime: runtime,
			Supports: []string{"prop.code", "attest.result", "review.verdict", "vote.cast"},
			Schema:   map[string]int{"envelope": 1},
		}
		env, err := wire.NewEnvelope(networkID, 0, wire.KindNodeHeartbeat, wire.Actor{Name: name, Runtime: runtime}, body)
		if err != nil {
			return err
		}
		if err := wire.SignEnvelope(env, wire.MemberSigner{Key: member}); err != nil {
			return err
		}
		if err := b.Publish(ctx, env); err != nil {
			return err
		}
		data, _ := wire.MarshalEnvelope(env)
		return store.PutCaps(ctx, pub, data)
	}
	if err := tick(); err != nil {
		return err
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			_ = tick()
		}
	}
}
