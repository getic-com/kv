package snapshot

import (
	"context"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"io"
	"testing"
)

type redisPoolStub struct {
	get func(
		context.Context,
		string,
		string,
	) ([]byte, bool, error)
	set func(
		context.Context,
		string,
		string,
		[]byte,
	) error
}

func (s *redisPoolStub) HGet(
	ctx context.Context,
	key string,
	field string,
) ([]byte, bool, error) {
	return s.get(
		ctx,
		key,
		field,
	)
}

func (s *redisPoolStub) HSet(
	ctx context.Context,
	key string,
	field string,
	value []byte,
) error {
	return s.set(
		ctx,
		key,
		field,
		value,
	)
}

type redisCipherStub struct {
	open func(
		[]byte,
		[]byte,
		[]byte,
		[]byte,
	) ([]byte, error)
	seal func(
		[]byte,
		[]byte,
		[]byte,
		[]byte,
	) []byte
}

func (*redisCipherStub) NonceSize() int {
	return 0
}

func (*redisCipherStub) Overhead() int {
	return 0
}

func (s *redisCipherStub) Open(
	dst []byte,
	nonce []byte,
	value []byte,
	data []byte,
) ([]byte, error) {
	return s.open(
		dst,
		nonce,
		value,
		data,
	)
}

func (s *redisCipherStub) Seal(
	dst []byte,
	nonce []byte,
	value []byte,
	data []byte,
) []byte {
	return s.seal(
		dst,
		nonce,
		value,
		data,
	)
}

func TestNewRedis(t *testing.T) {
	for _, stage := range []string{"success", "target", "pool", "cipher"} {
		t.Run(stage, func(t *testing.T) {
			pool := &redisPoolStub{}

			encryption := &redisCipherStub{}

			cfg := Config{Target: "selected", RedisPool: pool, EncryptionKey: []byte("key")}

			calls := 0
			if stage == "target" {
				cfg.Target = " \t"
			}

			if stage == "pool" {
				cfg.RedisPool = nil
			}

			got, err := newRedisWith(
				cfg,
				true,
				cipherDependencies{createCipher: func(key []byte, isSynthetic bool) (cipher.AEAD, error) {
					calls++
					if string(key) != "key" || !isSynthetic {
						t.Fatal("arguments changed")
					}

					if stage == "cipher" {
						return nil, io.ErrUnexpectedEOF
					}

					return encryption, nil
				}},
			)

			wantCalls := 1

			var want error
			switch stage {
			case "target":
				wantCalls = 0
				want = ErrMissingTarget
			case "pool":
				wantCalls = 0
				want = ErrMissingRedisPool
			case "cipher":
				want = io.ErrUnexpectedEOF
			}

			if calls != wantCalls || !errors.Is(err, want) {
				t.Fatalf(
					"calls=%d error=%v",
					calls,
					err,
				)
			}

			if want != nil {
				if got != nil {
					t.Fatal("store returned on failure")
				}
			} else if got == nil || got.pool != pool || got.cipher != encryption || got.target != "selected" {
				t.Fatalf("store=%+v", got)
			}
		})
	}
}

func TestRedisRead(t *testing.T) {
	for _, stage := range []string{"success", "missing", "empty", "null", "invalid", "get", "canceled", "canceled after get", "encrypted", "decrypt"} {
		t.Run(stage, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if stage == "canceled" {
				cancel()
			}

			gets := 0

			opens := 0

			store := &redisStore{target: "target", pool: &redisPoolStub{get: func(
				c context.Context,
				key string,
				field string,
			) ([]byte, bool, error) {
				gets++
				if c != ctx || key != "target" || field != "key" {
					t.Fatal("arguments changed")
				}

				switch stage {
				case "missing":
					return []byte(`{"ignored":1}`), false, nil
				case "empty":
					return nil, true, nil
				case "null":
					return []byte(" \nnull\t"), true, nil
				case "invalid":
					return []byte("bad"), true, nil
				case "get":
					return nil, false, io.ErrUnexpectedEOF
				case "canceled after get":
					cancel()
				case "encrypted", "decrypt":
					return []byte("sealed"), true, nil
				}

				return []byte(`{"value":1}`), true, nil
			}}}
			if stage == "encrypted" || stage == "decrypt" {
				store.cipher = &redisCipherStub{open: func(
					dst []byte,
					nonce []byte,
					value []byte,
					data []byte,
				) ([]byte, error) {
					opens++
					if dst != nil || nonce != nil || data != nil || string(value) != "sealed" {
						t.Fatal("cipher arguments changed")
					}

					if stage == "decrypt" {
						return []byte(`{"invalid":1}`), io.ErrClosedPipe
					}

					return []byte(`{"value":1}`), nil
				}}
			}

			got, found, err := store.Read(ctx, "key")

			wantGets := 1
			if stage == "canceled" {
				wantGets = 0
			}

			wantOpens := 0
			if stage == "encrypted" || stage == "decrypt" {
				wantOpens = 1
			}

			if gets != wantGets || opens != wantOpens {
				t.Fatalf(
					"gets=%d opens=%d",
					gets,
					opens,
				)
			}

			switch stage {
			case "success", "encrypted":
				if err != nil || !found || string(got) != `{"value":1}` {
					t.Fatalf(
						"result=%s %v %v",
						got,
						found,
						err,
					)
				}
			case "missing", "empty", "null":
				if err != nil || found || got != nil {
					t.Fatalf(
						"result=%s %v %v",
						got,
						found,
						err,
					)
				}
			default:
				want := ErrDecode
				switch stage {
				case "get":
					want = ErrReadRedis
				case "decrypt":
					want = ErrDecrypt
				case "canceled", "canceled after get":
					want = context.Canceled
				}

				if got != nil || found || !errors.Is(err, want) {
					t.Fatalf(
						"result=%s %v %v",
						got,
						found,
						err,
					)
				}

				if stage == "get" && !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatal("get cause lost")
				}

				if stage == "decrypt" && !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal("decrypt cause lost")
				}
			}
		})
	}
}

func TestRedisWrite(t *testing.T) {
	for _, stage := range []string{"success", "encrypted", "invalid", "canceled", "set"} {
		t.Run(stage, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if stage == "canceled" {
				cancel()
			}

			sets := 0

			seals := 0

			value := json.RawMessage(`{"value":1}`)
			if stage == "invalid" {
				value = json.RawMessage("bad")
			}

			store := &redisStore{target: "target", pool: &redisPoolStub{set: func(
				c context.Context,
				key string,
				field string,
				contents []byte,
			) error {
				sets++

				expected := string(value)
				if stage == "encrypted" {
					expected = "sealed"
				}

				if c != ctx || key != "target" || field != "key" || string(contents) != expected {
					t.Fatal("arguments changed")
				}

				if stage == "set" {
					return io.ErrClosedPipe
				}

				return nil
			}}}
			if stage == "encrypted" {
				store.cipher = &redisCipherStub{seal: func(
					dst []byte,
					nonce []byte,
					contents []byte,
					data []byte,
				) []byte {
					seals++
					if dst != nil || nonce != nil || data != nil || string(contents) != string(value) {
						t.Fatal("cipher arguments changed")
					}

					return []byte("sealed")
				}}
			}

			err := store.Write(
				ctx,
				"key",
				value,
			)

			wantSets := 1
			if stage == "invalid" || stage == "canceled" {
				wantSets = 0
			}

			wantSeals := 0
			if stage == "encrypted" {
				wantSeals = 1
			}

			if sets != wantSets || seals != wantSeals {
				t.Fatalf(
					"sets=%d seals=%d",
					sets,
					seals,
				)
			}

			var want error
			switch stage {
			case "invalid":
				want = ErrEncode
			case "canceled":
				want = context.Canceled
			case "set":
				want = ErrWriteRedis
			}

			if !errors.Is(err, want) {
				t.Fatalf(
					"error=%v want=%v",
					err,
					want,
				)
			}

			if stage == "set" && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("cause lost")
			}
		})
	}
}
