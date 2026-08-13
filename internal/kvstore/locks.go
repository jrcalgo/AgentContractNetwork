package kvstore

import (
	"context"
	"fmt"
	"os"
	"time"
)

// AcquireLock tries to create a singleton lock key.
func (s *Store) AcquireLock(ctx context.Context, name string) error {
	kv, err := s.kv(ctx, BucketLocks)
	if err != nil {
		return err
	}
	host, _ := os.Hostname()
	val := fmt.Sprintf("%s %d %s", host, os.Getpid(), time.Now().UTC().Format(time.RFC3339Nano))
	_, err = kv.Create(ctx, name, []byte(val))
	if err != nil {
		return fmt.Errorf("lock held: %w", err)
	}
	return nil
}

// ReleaseLock deletes the lock key.
func (s *Store) ReleaseLock(ctx context.Context, name string) error {
	kv, err := s.kv(ctx, BucketLocks)
	if err != nil {
		return err
	}
	return kv.Delete(ctx, name)
}

// PutCaps stores a capability heartbeat.
func (s *Store) PutCaps(ctx context.Context, pub string, data []byte) error {
	kv, err := s.kv(ctx, BucketCaps)
	if err != nil {
		return err
	}
	_, err = kv.Put(ctx, pub, data)
	return err
}

// PutEpoch stores the current epoch registry bytes.
func (s *Store) PutEpoch(ctx context.Context, data []byte, rev uint64) (uint64, error) {
	kv, err := s.kv(ctx, BucketEpoch)
	if err != nil {
		return 0, err
	}
	if rev == 0 {
		return kv.Create(ctx, "current", data)
	}
	return kv.Update(ctx, "current", data, rev)
}

// GetEpoch returns epoch registry bytes and revision.
func (s *Store) GetEpoch(ctx context.Context) ([]byte, uint64, error) {
	kv, err := s.kv(ctx, BucketEpoch)
	if err != nil {
		return nil, 0, err
	}
	e, err := kv.Get(ctx, "current")
	if err != nil {
		return nil, 0, err
	}
	return e.Value(), e.Revision(), nil
}
