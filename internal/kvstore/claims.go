package kvstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"
)

// ClaimLease is stored in acn_claims.
type ClaimLease struct {
	Scope   string `json:"scope"`
	Holder  string `json:"holder"`
	GoalID  string `json:"goal_id"`
	Until   string `json:"until"`
}

// CreateClaim atomically creates a claim; fails if key exists.
func (s *Store) CreateClaim(ctx context.Context, scope string, lease ClaimLease) (uint64, error) {
	kv, err := s.kv(ctx, BucketClaims)
	if err != nil {
		return 0, err
	}
	data, err := json.Marshal(lease)
	if err != nil {
		return 0, err
	}
	rev, err := kv.Create(ctx, scopeKey(scope), data)
	if err != nil {
		return 0, fmt.Errorf("claim conflict: %w", err)
	}
	return rev, nil
}

// UpdateClaim renews a claim with CAS.
func (s *Store) UpdateClaim(ctx context.Context, scope string, lease ClaimLease, rev uint64) (uint64, error) {
	kv, err := s.kv(ctx, BucketClaims)
	if err != nil {
		return 0, err
	}
	data, _ := json.Marshal(lease)
	return kv.Update(ctx, scopeKey(scope), data, rev)
}

// DeleteClaim releases a claim.
func (s *Store) DeleteClaim(ctx context.Context, scope string) error {
	kv, err := s.kv(ctx, BucketClaims)
	if err != nil {
		return err
	}
	return kv.Delete(ctx, scopeKey(scope))
}

// ListClaims returns all live claims.
func (s *Store) ListClaims(ctx context.Context) ([]ClaimLease, error) {
	kv, err := s.kv(ctx, BucketClaims)
	if err != nil {
		return nil, err
	}
	keys, err := kv.Keys(ctx)
	if err != nil {
		if errors.Is(err, jetstream.ErrNoKeysFound) {
			return nil, nil
		}
		return nil, err
	}
	var out []ClaimLease
	for _, k := range keys {
		e, err := kv.Get(ctx, k)
		if err != nil {
			continue
		}
		var c ClaimLease
		if json.Unmarshal(e.Value(), &c) == nil {
			out = append(out, c)
		}
	}
	return out, nil
}

func scopeKey(scope string) string {
	// KV keys cannot contain '.' in some setups; replace with '_'
	b := make([]byte, len(scope))
	for i := 0; i < len(scope); i++ {
		c := scope[i]
		if c == '.' || c == ':' || c == '*' {
			b[i] = '_'
		} else {
			b[i] = c
		}
	}
	return string(b)
}

// LeaseUntil formats a lease end time.
func LeaseUntil(ttl time.Duration) string {
	return time.Now().UTC().Add(ttl).Format(time.RFC3339Nano)
}
