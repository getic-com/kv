package snapshot

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
)

type stateStorageStub struct {
	read  func(context.Context, string) (json.RawMessage, bool, error)
	write func(
		context.Context,
		string,
		json.RawMessage,
	) error
}

func (s *stateStorageStub) Read(ctx context.Context, key string) (json.RawMessage, bool, error) {
	return s.read(ctx, key)
}

func (s *stateStorageStub) Write(
	ctx context.Context,
	key string,
	value json.RawMessage,
) error {
	return s.write(
		ctx,
		key,
		value,
	)
}

func TestStateRead(t *testing.T) {
	for _, stage := range []string{"storage", "cached", "missing", "error", "canceled"} {
		t.Run(stage, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if stage == "canceled" {
				cancel()
			}

			reads := 0

			original := json.RawMessage(`{"value":1}`)

			storage := &stateStorageStub{read: func(c context.Context, key string) (json.RawMessage, bool, error) {
				reads++
				if c != ctx || key != "key" {
					t.Fatal("arguments changed")
				}

				if stage == "error" {
					return nil, false, io.ErrUnexpectedEOF
				}

				if stage == "missing" {
					return nil, false, nil
				}

				return original, true, nil
			}}

			store := &stateStore{storage: storage, state: make(map[string]json.RawMessage)}
			if stage == "cached" {
				store.state["key"] = original
			}

			got, found, err := store.Read(ctx, "key")
			switch stage {
			case "storage", "cached":
				if err != nil || !found || string(got) != string(original) {
					t.Fatalf(
						"result=%s %v %v",
						got,
						found,
						err,
					)
				}

				got[0] = 'x'
				if string(store.state["key"]) != `{"value":1}` {
					t.Fatal("returned value aliases cache")
				}

				next, nextFound, nextErr := store.Read(ctx, "key")
				if nextErr != nil || !nextFound || string(next) != `{"value":1}` {
					t.Fatalf(
						"cached result=%s %v %v",
						next,
						nextFound,
						nextErr,
					)
				}

				next[0] = 'y'
				if string(store.state["key"]) != `{"value":1}` {
					t.Fatal("cached value not cloned")
				}
			case "missing":
				if err != nil || found || got != nil || len(store.state) != 0 {
					t.Fatalf(
						"result=%s %v %v",
						got,
						found,
						err,
					)
				}
			default:
				want := io.ErrUnexpectedEOF
				if stage == "canceled" {
					want = context.Canceled
				}

				if !errors.Is(err, want) || got != nil || found || len(store.state) != 0 {
					t.Fatalf(
						"result=%s %v %v",
						got,
						found,
						err,
					)
				}
			}

			wantReads := 1
			if stage == "cached" || stage == "canceled" {
				wantReads = 0
			}

			if reads != wantReads {
				t.Fatalf("reads=%d", reads)
			}
		})
	}
}

func TestStateWrite(t *testing.T) {
	for _, stage := range []string{"success", "error", "canceled"} {
		t.Run(stage, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if stage == "canceled" {
				cancel()
			}

			writes := 0

			value := json.RawMessage(`{"new":1}`)

			old := json.RawMessage(`{"old":1}`)

			store := &stateStore{state: map[string]json.RawMessage{"key": old}, storage: &stateStorageStub{write: func(
				c context.Context,
				key string,
				v json.RawMessage,
			) error {
				writes++
				if c != ctx || key != "key" || string(v) != string(value) {
					t.Fatal("arguments changed")
				}

				if stage == "error" {
					return io.ErrUnexpectedEOF
				}

				return nil
			}}}

			err := store.Write(
				ctx,
				"key",
				value,
			)

			wantWrites := 1
			if stage == "canceled" {
				wantWrites = 0
			}

			if writes != wantWrites {
				t.Fatalf("writes=%d", writes)
			}

			if stage == "success" {
				if err != nil || string(store.state["key"]) != string(value) {
					t.Fatalf(
						"state=%s error=%v",
						store.state["key"],
						err,
					)
				}

				value[0] = 'x'
				if string(store.state["key"]) != `{"new":1}` {
					t.Fatal("input aliases cache")
				}
			} else {
				want := io.ErrUnexpectedEOF
				if stage == "canceled" {
					want = context.Canceled
				}

				if !errors.Is(err, want) || string(store.state["key"]) != string(old) {
					t.Fatalf(
						"state=%s error=%v",
						store.state["key"],
						err,
					)
				}
			}
		})
	}
}
