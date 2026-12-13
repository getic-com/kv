package kv

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/getic-com/kv/snapshot"
)

type clientSnapshotStub struct{}

func (*clientSnapshotStub) Read(context.Context, string) (json.RawMessage, bool, error) {
	return nil, false, io.ErrUnexpectedEOF
}

func (*clientSnapshotStub) Write(
	context.Context,
	string,
	json.RawMessage,
) error {
	return io.ErrUnexpectedEOF
}

type clientTransportStub struct {
	closes int
}

func (s *clientTransportStub) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, io.ErrUnexpectedEOF
}

func (s *clientTransportStub) CloseIdleConnections() {
	s.closes++
}

func TestNewClient(t *testing.T) {
	for _, scenario := range []string{"live", "snapshot only", "prepare", "snapshot", "HTTP"} {
		t.Run(scenario, func(t *testing.T) {
			cfg := Config{IsSynthetic: scenario == "snapshot only", KVStore: "team/store", Token: "synthetic", Snapshot: Snapshot{Type: snapshot.TypeFile, Target: "snapshot.json"}}
			origin := &url.URL{Scheme: "https", Host: "vault.example"}
			store := &clientSnapshotStub{}
			httpClient := &http.Client{}
			var calls []string

			prepare := func(settings *Config) (*url.URL, error) {
				calls = append(calls, "prepare")
				if !reflect.DeepEqual(*settings, cfg) {
					t.Fatal("configuration preparation input changed")
				}
				if scenario == "prepare" {
					return nil, io.ErrUnexpectedEOF
				}
				settings.APIVersion = "v2"

				return origin, nil
			}
			newSnapshot := func(settings snapshot.Config, isSynthetic bool) (snapshot.Store, error) {
				calls = append(calls, "snapshot")
				if !reflect.DeepEqual(settings, cfg.Snapshot) || isSynthetic != cfg.IsSynthetic {
					t.Fatal("snapshot factory arguments changed")
				}
				if scenario == "snapshot" {
					return nil, io.ErrUnexpectedEOF
				}

				return store, nil
			}
			newHTTP := func(settings Config) (*http.Client, error) {
				calls = append(calls, "HTTP")
				if settings.APIVersion != "v2" || settings.Token != cfg.Token || settings.KVStore != cfg.KVStore {
					t.Fatal("HTTP client did not receive prepared configuration")
				}
				if scenario == "HTTP" {
					return nil, io.ErrUnexpectedEOF
				}

				return httpClient, nil
			}

			got, err := newClient(cfg, clientDependencies{
				prepare:     prepare,
				newSnapshot: newSnapshot,
				newHTTP:     newHTTP,
			})
			wantCalls := []string{"prepare", "snapshot", "HTTP"}
			if scenario == "prepare" {
				wantCalls = wantCalls[:1]
			} else if scenario == "snapshot" {
				wantCalls = wantCalls[:2]
			}
			if !reflect.DeepEqual(calls, wantCalls) || cfg.APIVersion != "" {
				t.Fatalf("initialization order or caller configuration changed: %v", calls)
			}
			if scenario == "prepare" || scenario == "snapshot" || scenario == "HTTP" {
				if err != io.ErrUnexpectedEOF || got != nil {
					t.Fatalf("initialization failure: %v", err)
				}

				return
			}
			if err != nil || got == nil || got.base != origin || got.dataPath != "/v2/team/store/data/" || got.apiVersion != "v2" || got.token != cfg.Token || got.http != httpClient || got.snapshot != store || got.isSynthetic != cfg.IsSynthetic {
				t.Fatalf(
					"initialized client: %+v error=%v",
					got,
					err,
				)
			}
		})
	}
}

func TestClientClose(t *testing.T) {
	transport := &clientTransportStub{}
	client := Client{http: &http.Client{Transport: transport}}
	client.Close()
	if transport.closes != 1 {
		t.Fatalf("HTTP transport close calls: %d", transport.closes)
	}
}
