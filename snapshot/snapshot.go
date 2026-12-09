package snapshot

import (
	"context"
	"encoding/json"
)

type Config struct {
	Type          Type
	Target        string
	EncryptionKey []byte
	RedisPool     RedisPool
}

type Store interface {
	Read(context.Context, string) (json.RawMessage, bool, error)
	Write(context.Context, string, json.RawMessage) error
}

func New(cfg Config, isSynthetic bool) (Store, error) {
	return newWith(cfg, isSynthetic, newStorage)
}

func newWith(cfg Config, isSynthetic bool, create func(Config, bool) (Store, error)) (Store, error) {
	storage, err := create(cfg, isSynthetic)
	if err != nil {
		return nil, err
	}

	return &stateStore{
		storage: storage,
		state:   make(map[string]json.RawMessage),
	}, nil
}

func newStorage(cfg Config, isSynthetic bool) (Store, error) {
	return newStorageWith(cfg, isSynthetic, func(cfg Config, isSynthetic bool) (Store, error) {
		return newFile(cfg, isSynthetic)
	}, func(cfg Config, isSynthetic bool) (Store, error) {
		return newRedis(cfg, isSynthetic)
	})
}

func newStorageWith(cfg Config, isSynthetic bool, file func(Config, bool) (Store, error), redis func(Config, bool) (Store, error)) (Store, error) {
	switch cfg.Type {
	case TypeFile:
		return file(cfg, isSynthetic)
	case TypeRedis:
		return redis(cfg, isSynthetic)
	default:
		return nil, ErrUnsupportedType
	}
}
