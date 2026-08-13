package bus

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

// Handler processes a validated envelope.
type Handler func(ctx context.Context, env *wire.Envelope) error

// SubscribeDurable creates a durable pull consumer and processes messages.
func (c *Conn) SubscribeDurable(ctx context.Context, name, filter string, ic InboundContext, h Handler) error {
	cons, err := c.JS.CreateOrUpdateConsumer(ctx, c.Stream, jetstream.ConsumerConfig{
		Durable:       name,
		FilterSubject: filter,
		AckPolicy:     jetstream.AckExplicitPolicy,
		DeliverPolicy: jetstream.DeliverAllPolicy,
		MaxAckPending: 64,
	})
	if err != nil {
		return fmt.Errorf("consumer %s: %w", name, err)
	}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}
			msgs, err := cons.Fetch(8, jetstream.FetchMaxWait(2*time.Second))
			if err != nil {
				continue
			}
			for msg := range msgs.Messages() {
				env, err := ValidateInbound(msg.Data(), ic)
				if err != nil {
					_ = msg.Ack() // drop bad messages
					continue
				}
				if err := h(ctx, env); err != nil {
					_ = msg.Nak()
					continue
				}
				_ = msg.Ack()
			}
		}
	}()
	return nil
}

// ReadRecent reads up to n messages matching filter using an ephemeral consumer.
func (c *Conn) ReadRecent(ctx context.Context, filter string, n int) ([]*wire.Envelope, error) {
	cons, err := c.JS.CreateOrUpdateConsumer(ctx, c.Stream, jetstream.ConsumerConfig{
		FilterSubject: filter,
		AckPolicy:     jetstream.AckExplicitPolicy,
		DeliverPolicy: jetstream.DeliverAllPolicy,
		MemoryStorage: true,
	})
	if err != nil {
		return nil, err
	}
	defer func() { _ = c.JS.DeleteConsumer(ctx, c.Stream, cons.CachedInfo().Name) }()

	var out []*wire.Envelope
	msgs, err := cons.Fetch(n, jetstream.FetchMaxWait(2*time.Second))
	if err != nil {
		return out, nil
	}
	for msg := range msgs.Messages() {
		env, err := wire.UnmarshalEnvelope(msg.Data())
		_ = msg.Ack()
		if err != nil {
			continue
		}
		out = append(out, env)
		if len(out) >= n {
			break
		}
	}
	return out, nil
}
