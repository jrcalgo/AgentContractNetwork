package kvstore

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"
)

const (
	BucketHead    = "acn_head"
	BucketClaims  = "acn_claims"
	BucketEpoch   = "acn_epoch"
	BucketCaps    = "acn_caps"
	BucketRuntime = "acn_runtime"
	BucketDeploy  = "acn_deploy"
	BucketLocks   = "acn_locks"
)

// Store wraps JetStream KV buckets.
type Store struct {
	JS jetstream.JetStream
}

func (s *Store) EnsureAll(ctx context.Context, claimTTL, capsTTL, lockTTL time.Duration) error {
	specs := []struct {
		name string
		ttl  time.Duration
		hist int
	}{
		{BucketHead, 0, 5},
		{BucketClaims, claimTTL, 1},
		{BucketEpoch, 0, 5},
		{BucketCaps, capsTTL, 1},
		{BucketRuntime, 0, 5},
		{BucketDeploy, 0, 5},
		{BucketLocks, lockTTL, 1},
	}
	for _, sp := range specs {
		cfg := jetstream.KeyValueConfig{
			Bucket:  sp.name,
			History: uint8(sp.hist),
			TTL:     sp.ttl,
			Storage: jetstream.FileStorage,
		}
		if _, err := s.JS.CreateOrUpdateKeyValue(ctx, cfg); err != nil {
			return fmt.Errorf("kv %s: %w", sp.name, err)
		}
	}
	return nil
}

func (s *Store) kv(ctx context.Context, name string) (jetstream.KeyValue, error) {
	return s.JS.KeyValue(ctx, name)
}
