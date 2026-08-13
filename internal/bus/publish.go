package bus

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

// Publish signs (if needed) and publishes an envelope to JetStream with dedupe id.
func (c *Conn) Publish(ctx context.Context, env *wire.Envelope) error {
	if env.Sig == "" {
		return fmt.Errorf("refusing to publish unsigned envelope")
	}
	data, err := wire.MarshalEnvelope(env)
	if err != nil {
		return err
	}
	subject := env.Subject
	if subject == "" {
		subject = wire.KindToSubject(env.Kind)
	}
	_, err = c.JS.Publish(ctx, subject, data, jetstream.WithMsgID(env.ID))
	if err != nil {
		return fmt.Errorf("publish %s: %w", subject, err)
	}
	return nil
}
