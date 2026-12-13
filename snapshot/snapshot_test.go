package snapshot

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"testing"
)

type snapshotStorageStub struct{}

func (*snapshotStorageStub) Read(context.Context, string) (json.RawMessage, bool, error) {
	return nil, false, nil
}

func (*snapshotStorageStub) Write(
	context.Context,
	string,
	json.RawMessage,
) error {
	return nil
}

func TestNew(t *testing.T) {
	for _, fail := range []bool{false, true} {
		cfg := Config{Target: "selected"}

		storage := &snapshotStorageStub{}

		calls := 0

		got, err := newWith(
			cfg,
			true,
			snapshotDependencies{create: func(v Config, isSynthetic bool) (Store, error) {
				calls++
				if !reflect.DeepEqual(v, cfg) || !isSynthetic {
					t.Fatal("arguments changed")
				}

				if fail {
					return nil, io.ErrUnexpectedEOF
				}

				return storage, nil
			}},
		)
		if calls != 1 {
			t.Fatalf("calls=%d", calls)
		}

		if fail {
			if got != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf(
					"result=%v %v",
					got,
					err,
				)
			}
		} else {
			state, ok := got.(*stateStore)
			if err != nil || !ok || state.storage != storage || state.state == nil || len(state.state) != 0 {
				t.Fatalf(
					"result=%+v %v",
					got,
					err,
				)
			}
		}
	}
}

func TestNewStorage(t *testing.T) {
	for _, kind := range []Type{TypeFile, TypeRedis, Type("unknown")} {
		for _, fail := range []bool{false, true} {
			cfg := Config{Type: kind, Target: "selected"}

			storage := &snapshotStorageStub{}

			files := 0

			redis := 0

			create := func(v Config, isSynthetic bool) (Store, error) {
				if !reflect.DeepEqual(v, cfg) || !isSynthetic {
					t.Fatal("arguments changed")
				}

				if fail {
					return nil, io.ErrUnexpectedEOF
				}

				return storage, nil
			}

			got, err := newStorageWith(
				cfg,
				true,
				storageDependencies{file: func(v Config, p bool) (Store, error) {
					files++

					return create(v, p)
				}, redis: func(v Config, p bool) (Store, error) {
					redis++

					return create(v, p)
				}},
			)

			wantFiles := 0

			wantRedis := 0
			if kind == TypeFile {
				wantFiles = 1
			}

			if kind == TypeRedis {
				wantRedis = 1
			}

			if files != wantFiles || redis != wantRedis {
				t.Fatalf(
					"files=%d redis=%d",
					files,
					redis,
				)
			}

			if kind == Type("unknown") {
				if got != nil || err != ErrUnsupportedType {
					t.Fatalf(
						"result=%v %v",
						got,
						err,
					)
				}
			} else if fail {
				if got != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatalf(
						"result=%v %v",
						got,
						err,
					)
				}
			} else if err != nil || got != storage {
				t.Fatalf(
					"result=%v %v",
					got,
					err,
				)
			}
		}
	}
}
