package bus

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"
)

// EnsureStream creates or updates the ACN JetStream stream.
func (c *Conn) EnsureStream(ctx context.Context, maxAge time.Duration, maxBytes int64, replicas int) error {
	if replicas < 1 {
		replicas = 1
	}
	if maxAge <= 0 {
		maxAge = 720 * time.Hour
	}
	if maxBytes <= 0 {
		maxBytes = 2 << 30
	}
	cfg := jetstream.StreamConfig{
		Name:       c.Stream,
		Subjects:   []string{c.Prefix + ".>"},
		Storage:    jetstream.FileStorage,
		Retention:  jetstream.LimitsPolicy,
		MaxAge:     maxAge,
		MaxBytes:   maxBytes,
		Replicas:   replicas,
		Duplicates: 2 * time.Minute,
	}
	_, err := c.JS.CreateOrUpdateStream(ctx, cfg)
	if err != nil {
		return fmt.Errorf("create stream %s: %w", c.Stream, err)
	}
	return nil
}
