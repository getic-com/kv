package kv

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

type readSnapshotStub struct {
	read  func(context.Context, string) (json.RawMessage, bool, error)
	write func(
		context.Context,
		string,
		json.RawMessage,
	) error
}

func (s readSnapshotStub) Read(ctx context.Context, key string) (json.RawMessage, bool, error) {
	return s.read(ctx, key)
}

func (s readSnapshotStub) Write(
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

func TestRead(t *testing.T) {
	for _, scenario := range []string{"cached", "network", "canceled", "prepare", "snapshot read", "cached decode", "snapshot only", "fetch", "network decode", "snapshot write"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			if scenario == "canceled" {
				cancel()
			}

			endpoint := &url.URL{Scheme: "https", Host: "vault.example", Path: "/selected", RawQuery: "version=3"}
			client := Client{base: &url.URL{Host: "base"}, dataPath: "/data/", http: &http.Client{}, token: "synthetic", isSynthetic: scenario == "snapshot only"}
			cached := scenario == "cached" || scenario == "cached decode"
			var destination string
			var calls []string

			client.snapshot = readSnapshotStub{
				read: func(got context.Context, key string) (json.RawMessage, bool, error) {
					calls = append(calls, "snapshot read")
					if got != ctx || key != endpoint.String() {
						t.Fatal("snapshot lookup arguments changed")
					}
					if scenario == "snapshot read" {
						return nil, false, io.ErrUnexpectedEOF
					}

					return json.RawMessage("cached response"), cached, nil
				},
				write: func(
					got context.Context,
					key string,
					contents json.RawMessage,
				) error {
					calls = append(calls, "snapshot write")
					if got != ctx || key != endpoint.String() || string(contents) != "network response" || destination != "decoded" {
						t.Fatal("snapshot was written before successful decoding or with different data")
					}
					if scenario == "snapshot write" {
						return io.ErrUnexpectedEOF
					}

					return nil
				},
			}

			secret := Secret{Path: "path"}
			err := client.readWith(
				ctx,
				secret,
				&destination,
				readOperations{
					prepare: func(got *Secret) error {
						calls = append(calls, "prepare")
						if *got != secret {
							t.Fatal("secret preparation input changed")
						}
						if scenario == "prepare" {
							return io.ErrUnexpectedEOF
						}
						got.Version = 3

						return nil
					},
					endpoint: func(
						base *url.URL,
						dataPath string,
						path string,
						version int,
					) *url.URL {
						calls = append(calls, "endpoint")
						if base != client.base || dataPath != client.dataPath || path != "path" || version != 3 {
							t.Fatal("endpoint factory did not receive the prepared secret")
						}

						return endpoint
					},
					decode: func(body io.Reader, target any) error {
						calls = append(calls, "decode")
						contents, err := io.ReadAll(body)
						if err != nil {
							t.Fatal(err)
						}

						want := "network response"
						if cached {
							want = "cached response"
						}
						if target != &destination || string(contents) != want {
							t.Fatal("response decoder arguments changed")
						}
						if scenario == "cached decode" || scenario == "network decode" {
							return io.ErrUnexpectedEOF
						}
						destination = "decoded"

						return nil
					},
					fetch: func(
						got context.Context,
						httpClient *http.Client,
						token string,
						selected *url.URL,
					) ([]byte, error) {
						calls = append(calls, "fetch")
						if got != ctx || httpClient != client.http || token != client.token || selected != endpoint {
							t.Fatal("Vault request arguments changed")
						}
						if scenario == "fetch" {
							return nil, io.ErrUnexpectedEOF
						}

						return []byte("network response"), nil
					},
				},
			)
			wantCalls := []string{"prepare", "endpoint", "snapshot read", "fetch", "decode", "snapshot write"}
			wantErr := error(io.ErrUnexpectedEOF)
			switch scenario {
			case "cached", "cached decode":
				wantCalls = []string{"prepare", "endpoint", "snapshot read", "decode"}
				if scenario == "cached" {
					wantErr = nil
				}
			case "network":
				wantErr = nil
			case "canceled":
				wantCalls, wantErr = nil, context.Canceled
			case "prepare":
				wantCalls = wantCalls[:1]
			case "snapshot read":
				wantCalls = wantCalls[:3]
			case "snapshot only":
				wantCalls, wantErr = wantCalls[:3], ErrSnapshotRecordMissing
			case "fetch":
				wantCalls = wantCalls[:4]
			case "network decode":
				wantCalls = wantCalls[:5]
			}
			if !errors.Is(err, wantErr) || !reflect.DeepEqual(calls, wantCalls) || secret.Version != 0 {
				t.Fatalf(
					"read lifecycle: calls=%v error=%v",
					calls,
					err,
				)
			}
			if scenario == "snapshot only" && !strings.Contains(err.Error(), secret.Path) {
				t.Fatal("missing snapshot error omitted the selected path")
			}
		})
	}
}

func TestSnapshotKey(t *testing.T) {
	for _, prepareErr := range []error{nil, io.ErrUnexpectedEOF} {
		client := Client{base: &url.URL{Host: "base"}, dataPath: "/data/"}
		endpoint := &url.URL{Scheme: "https", Host: "vault.example", Path: "/key", RawQuery: "version=4"}
		calls := 0
		key, err := client.snapshotKeyWith(Secret{Path: "selected"}, snapshotKeyDependencies{prepare: func(secret *Secret) error {
			secret.Version = 4

			return prepareErr
		}, endpoint: func(
			base *url.URL,
			dataPath string,
			path string,
			version int,
		) *url.URL {
			calls++
			if base != client.base || dataPath != client.dataPath || path != "selected" || version != 4 {
				t.Fatal("snapshot key endpoint arguments changed")
			}

			return endpoint
		}})
		if prepareErr != nil {
			if err != prepareErr || key != "" || calls != 0 {
				t.Fatalf("snapshot key preparation failure: %v", err)
			}
		} else if err != nil || key != endpoint.String() || calls != 1 {
			t.Fatalf(
				"snapshot key: %q %v",
				key,
				err,
			)
		}
	}
}
