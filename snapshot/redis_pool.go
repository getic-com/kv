package snapshot

import "context"

type RedisPool interface {
	HGet(
		ctx context.Context,
		key string,
		field string,
	) (value []byte, found bool, err error)
	HSet(
		ctx context.Context,
		key string,
		field string,
		value []byte,
	) error
}
