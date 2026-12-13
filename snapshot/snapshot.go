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
	Write(
		context.Context,
		string,
		json.RawMessage,
	) error
}

func New(cfg Config, isSynthetic bool) (Store, error) {
	return newWith(
		cfg,
		isSynthetic,
		snapshotDependencies{create: newStorage},
	)
}

type snapshotDependencies struct {
	create func(Config, bool) (Store, error)
}

func newWith(
	cfg Config,
	isSynthetic bool,
	deps snapshotDependencies,
) (Store, error) {
	storage, err := deps.create(cfg, isSynthetic)
	if err != nil {
		return nil, err
	}

	return &stateStore{
		storage: storage,
		state:   make(map[string]json.RawMessage),
	}, nil
}

func newStorage(cfg Config, isSynthetic bool) (Store, error) {
	return newStorageWith(
		cfg,
		isSynthetic,
		storageDependencies{file: func(cfg Config, isSynthetic bool) (Store, error) {
			return newFile(cfg, isSynthetic)
		}, redis: func(cfg Config, isSynthetic bool) (Store, error) {
			return newRedis(cfg, isSynthetic)
		}},
	)
}

type storageDependencies struct {
	file  func(Config, bool) (Store, error)
	redis func(Config, bool) (Store, error)
}

func newStorageWith(
	cfg Config,
	isSynthetic bool,
	deps storageDependencies,
) (Store, error) {
	switch cfg.Type {
	case TypeFile:
		return deps.file(cfg, isSynthetic)
	case TypeRedis:
		return deps.redis(cfg, isSynthetic)
	default:
		return nil, ErrUnsupportedType
	}
}
