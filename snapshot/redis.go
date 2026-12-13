package snapshot

import (
	"bytes"
	"context"
	"crypto/cipher"
	"encoding/json"
	"strings"
)

type redisStore struct {
	target string
	pool   RedisPool
	cipher cipher.AEAD
}

func newRedis(cfg Config, isSynthetic bool) (*redisStore, error) {
	return newRedisWith(
		cfg,
		isSynthetic,
		cipherDependencies{createCipher: newSnapshotCipher},
	)
}

func newRedisWith(
	cfg Config,
	isSynthetic bool,
	deps cipherDependencies,
) (*redisStore, error) {
	if strings.TrimSpace(cfg.Target) == "" {
		return nil, ErrMissingTarget
	}

	if cfg.RedisPool == nil {
		return nil, ErrMissingRedisPool
	}

	encryption, err := deps.createCipher(cfg.EncryptionKey, isSynthetic)
	if err != nil {
		return nil, err
	}

	return &redisStore{target: cfg.Target, pool: cfg.RedisPool, cipher: encryption}, nil
}

func (s *redisStore) Read(ctx context.Context, key string) (json.RawMessage, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}

	contents, found, err := s.pool.HGet(
		ctx,
		s.target,
		key,
	)
	if err != nil {
		return nil, false, &operationError{operation: ErrReadRedis, cause: err}
	}

	if err := ctx.Err(); err != nil {
		return nil, false, err
	}

	if !found || len(contents) == 0 {
		return nil, false, nil
	}

	if s.cipher != nil {
		contents, err = s.cipher.Open(
			nil,
			nil,
			contents,
			nil,
		)
		if err != nil {
			return nil, false, &operationError{operation: ErrDecrypt, cause: err}
		}
	}

	if bytes.Equal(bytes.TrimSpace(contents), []byte("null")) {
		return nil, false, nil
	}

	if !json.Valid(contents) {
		return nil, false, ErrDecode
	}

	return contents, true, nil
}

func (s *redisStore) Write(
	ctx context.Context,
	key string,
	value json.RawMessage,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if !json.Valid(value) {
		return ErrEncode
	}

	contents := []byte(value)

	if s.cipher != nil {
		contents = s.cipher.Seal(
			nil,
			nil,
			contents,
			nil,
		)
	}

	if err := s.pool.HSet(
		ctx,
		s.target,
		key,
		contents,
	); err != nil {
		return &operationError{operation: ErrWriteRedis, cause: err}
	}

	return nil
}
