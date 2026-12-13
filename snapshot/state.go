package snapshot

import (
	"bytes"
	"context"
	"encoding/json"
	"sync"
)

type stateStore struct {
	storage Store
	state   map[string]json.RawMessage
	mu      sync.Mutex
}

func (s *stateStore) Read(ctx context.Context, key string) (json.RawMessage, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, false, err
	}

	if value, found := s.state[key]; found {
		return bytes.Clone(value), true, nil
	}

	value, found, err := s.storage.Read(ctx, key)
	if err != nil {
		return nil, false, err
	}

	if !found {
		return nil, false, nil
	}

	s.state[key] = bytes.Clone(value)

	return value, true, nil
}

func (s *stateStore) Write(
	ctx context.Context,
	key string,
	value json.RawMessage,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := s.storage.Write(
		ctx,
		key,
		value,
	); err != nil {
		return err
	}

	s.state[key] = bytes.Clone(value)

	return nil
}
