package kvstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

const headKey = "current"

// ErrCASConflict is returned when a compare-and-swap loses the race.
var ErrCASConflict = errors.New("cas conflict")

// GetHead returns the current signed head and its KV revision.
func (s *Store) GetHead(ctx context.Context) (*wire.Head, uint64, error) {
	kv, err := s.kv(ctx, BucketHead)
	if err != nil {
		return nil, 0, err
	}
	entry, err := kv.Get(ctx, headKey)
	if err != nil {
		if errors.Is(err, jetstream.ErrKeyNotFound) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	var h wire.Head
	if err := json.Unmarshal(entry.Value(), &h); err != nil {
		return nil, 0, err
	}
	return &h, entry.Revision(), nil
}

// CASHead writes head only if the observed revision matches.
// Use revision 0 to create the first head.
func (s *Store) CASHead(ctx context.Context, h *wire.Head, observedRev uint64) (uint64, error) {
	kv, err := s.kv(ctx, BucketHead)
	if err != nil {
		return 0, err
	}
	data, err := json.Marshal(h)
	if err != nil {
		return 0, err
	}
	if observedRev == 0 {
		rev, err := kv.Create(ctx, headKey, data)
		if err != nil {
			return 0, fmt.Errorf("%w: %v", ErrCASConflict, err)
		}
		return rev, nil
	}
	rev, err := kv.Update(ctx, headKey, data, observedRev)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrCASConflict, err)
	}
	return rev, nil
}
