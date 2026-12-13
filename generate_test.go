package kv

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"

	"github.com/getic-com/kv/snapshot"
)

type generationClientStub struct {
	key     func(Secret) (string, error)
	cleanup func()
	read    func(context.Context, string) (json.RawMessage, bool, error)
	write   func(
		context.Context,
		string,
		json.RawMessage,
	) error
}

func (s generationClientStub) SnapshotKey(secret Secret) (string, error) {
	return s.key(secret)
}

func (s generationClientStub) Close() {
	s.cleanup()
}

func (s generationClientStub) readSnapshot(ctx context.Context, key string) (json.RawMessage, bool, error) {
	return s.read(ctx, key)
}

func (s generationClientStub) writeSnapshot(
	ctx context.Context,
	key string,
	contents json.RawMessage,
) error {
	return s.write(
		ctx,
		key,
		contents,
	)
}

func TestGenerate(t *testing.T) {
	for _, scenario := range []string{"file", "redis", "cached", "canceled", "production", "empty", "client", "key", "duplicate", "encode", "decode", "canceled after encoding", "directory", "read", "existing decode", "write"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			cfg := Config{IsSynthetic: true, Snapshot: Snapshot{Type: snapshot.TypeFile, Target: "directory/snapshot.json"}}
			providers := []Provider{{Secret: Secret{Path: "record", Version: 2}, Record: map[string]string{"field": "value"}}}
			switch scenario {
			case "redis":
				cfg.Snapshot.Type = snapshot.TypeRedis
			case "canceled":
				cancel()
			case "production":
				cfg.IsSynthetic = false
			case "empty":
				providers = nil
			case "duplicate":
				providers = append(providers, providers[0])
			case "encode":
				providers[0].Record = make(chan int)
			}

			clients, closes, keys, decodes, directories, reads, writes := 0, 0, 0, 0, 0, 0, 0
			validateContents := func(contents []byte) {
				t.Helper()

				var envelope struct {
					Data struct {
						Data map[string]string `json:"data"`
					} `json:"data"`
				}

				if err := json.Unmarshal(contents, &envelope); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(envelope.Data.Data, map[string]string{"field": "value"}) {
					t.Fatal("generated Vault response envelope changed")
				}
			}

			err := generateWith(
				ctx,
				cfg,
				providers,
				generationServices{
					client: func(settings Config) (generationClient, error) {
						clients++
						if !reflect.DeepEqual(settings, cfg) {
							t.Fatal("generation client configuration changed")
						}
						if scenario == "client" {
							return nil, io.ErrUnexpectedEOF
						}

						return generationClientStub{
							key: func(secret Secret) (string, error) {
								keys++
								if secret != (Secret{Path: "record", Version: 2}) {
									t.Fatal("provider selector changed")
								}
								if scenario == "key" {
									return "", io.ErrUnexpectedEOF
								}

								return "selected-key", nil
							},
							cleanup: func() {
								closes++
							},
							read: func(got context.Context, key string) (json.RawMessage, bool, error) {
								reads++
								if got != ctx || key != "selected-key" || decodes != 1 || cfg.Snapshot.Type == snapshot.TypeFile && directories != 1 {
									t.Fatal("snapshot lookup ran before generation validation or directory setup")
								}
								if scenario == "read" {
									return nil, false, io.ErrUnexpectedEOF
								}
								if scenario == "cached" || scenario == "existing decode" {
									return json.RawMessage("existing"), true, nil
								}

								return nil, false, nil
							},
							write: func(
								got context.Context,
								key string,
								contents json.RawMessage,
							) error {
								writes++
								if got != ctx || key != "selected-key" || reads != 1 {
									t.Fatal("snapshot write arguments or order changed")
								}
								validateContents(contents)
								if scenario == "write" {
									return io.ErrUnexpectedEOF
								}

								return nil
							},
						}, nil
					},
					decode: func(body io.Reader, destination any) error {
						decodes++
						if _, ok := destination.(*json.RawMessage); !ok {
							t.Fatal("generation validator destination changed")
						}

						contents, err := io.ReadAll(body)
						if err != nil {
							t.Fatal(err)
						}
						if string(contents) == "existing" {
							if scenario == "existing decode" {
								return io.ErrClosedPipe
							}

							return nil
						}
						validateContents(contents)
						if scenario == "decode" {
							return io.ErrUnexpectedEOF
						}
						if scenario == "canceled after encoding" {
							cancel()
						}

						return nil
					},
					mkdir: func(path string, mode os.FileMode) error {
						directories++
						if path != "directory" || mode != 0700 {
							t.Fatal("snapshot directory or permissions changed")
						}
						if scenario == "directory" {
							return io.ErrUnexpectedEOF
						}

						return nil
					},
				},
			)
			wantErr := error(nil)
			wantClients, wantCloses, wantKeys, wantDecodes, wantDirectories, wantReads, wantWrites := 1, 1, 1, 1, 1, 1, 1
			switch scenario {
			case "canceled", "production", "empty":
				wantClients, wantCloses, wantKeys, wantDecodes, wantDirectories, wantReads, wantWrites = 0, 0, 0, 0, 0, 0, 0
				wantErr = map[string]error{"canceled": context.Canceled, "production": ErrGenerateLive, "empty": ErrEmptyProviders}[scenario]
			case "client":
				wantCloses, wantKeys, wantDecodes, wantDirectories, wantReads, wantWrites = 0, 0, 0, 0, 0, 0
				wantErr = io.ErrUnexpectedEOF
			case "key":
				wantDecodes, wantDirectories, wantReads, wantWrites = 0, 0, 0, 0
				wantErr = io.ErrUnexpectedEOF
			case "duplicate":
				wantKeys, wantDirectories, wantReads, wantWrites = 2, 0, 0, 0
				wantErr = ErrDuplicateProvider
			case "encode":
				wantDecodes, wantDirectories, wantReads, wantWrites = 0, 0, 0, 0
				wantErr = ErrGenerateSnapshot
			case "decode":
				wantDirectories, wantReads, wantWrites = 0, 0, 0
				wantErr = ErrGenerateSnapshot
			case "canceled after encoding":
				wantDirectories, wantReads, wantWrites = 0, 0, 0
				wantErr = context.Canceled
			case "directory":
				wantReads, wantWrites = 0, 0
				wantErr = ErrGenerateSnapshot
			case "read":
				wantWrites, wantErr = 0, io.ErrUnexpectedEOF
			case "cached":
				wantDecodes, wantWrites = 2, 0
			case "existing decode":
				wantDecodes, wantWrites, wantErr = 2, 0, io.ErrClosedPipe
			case "write":
				wantErr = io.ErrUnexpectedEOF
			case "redis":
				wantDirectories = 0
			}
			if !errors.Is(err, wantErr) || clients != wantClients || closes != wantCloses || keys != wantKeys || decodes != wantDecodes || directories != wantDirectories || reads != wantReads || writes != wantWrites {
				t.Fatalf(
					"generation lifecycle: clients=%d closes=%d keys=%d decodes=%d mkdir=%d reads=%d writes=%d error=%v",
					clients,
					closes,
					keys,
					decodes,
					directories,
					reads,
					writes,
					err,
				)
			}
			if (scenario == "decode" || scenario == "directory") && !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatal("generation failure cause lost")
			}
			if scenario == "encode" {
				var encodingError *json.UnsupportedTypeError

				if !errors.As(err, &encodingError) {
					t.Fatal("encoding failure cause lost")
				}
			}
		})
	}
}

func TestGeneratePreservesExistingRecords(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	providers := []Provider{
		{Secret: Secret{Path: "existing"}, Record: map[string]string{"field": "default"}},
		{Secret: Secret{Path: "missing"}, Record: map[string]string{"field": "new"}},
	}
	reads := make(map[string]int)
	writes := make(map[string]json.RawMessage)
	closes := 0
	err := generateWith(
		ctx,
		Config{IsSynthetic: true, Snapshot: Snapshot{Type: snapshot.TypeRedis}},
		providers,
		generationServices{
			client: func(Config) (generationClient, error) {
				return generationClientStub{
					key: func(secret Secret) (string, error) {
						return secret.Path, nil
					},
					cleanup: func() {
						closes++
					},
					read: func(got context.Context, key string) (json.RawMessage, bool, error) {
						reads[key]++
						if got != ctx {
							t.Fatal("snapshot lookup context changed")
						}

						return json.RawMessage("existing data"), key == "existing", nil
					},
					write: func(
						got context.Context,
						key string,
						contents json.RawMessage,
					) error {
						if got != ctx {
							t.Fatal("snapshot write context changed")
						}
						writes[key] = contents

						return nil
					},
				}, nil
			},
			decode: func(io.Reader, any) error {
				return nil
			},
			mkdir: func(string, os.FileMode) error {
				t.Fatal("Redis generation attempted directory creation")

				return io.ErrUnexpectedEOF
			},
		},
	)
	if err != nil || closes != 1 || !reflect.DeepEqual(reads, map[string]int{"existing": 1, "missing": 1}) || len(writes) != 1 {
		t.Fatalf(
			"snapshot merge: reads=%v writes=%v closes=%d error=%v",
			reads,
			writes,
			closes,
			err,
		)
	}
	if _, overwritten := writes["existing"]; overwritten {
		t.Fatal("existing snapshot record was overwritten")
	}

	var envelope struct {
		Data struct {
			Data map[string]string `json:"data"`
		} `json:"data"`
	}

	if err := json.Unmarshal(writes["missing"], &envelope); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(envelope.Data.Data, map[string]string{"field": "new"}) {
		t.Fatal("missing provider record was not generated")
	}
}
