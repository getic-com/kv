package kv

import (
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/getic-com/kv/snapshot"
)

func TestConfigPrepare(t *testing.T) {
	for _, version := range []string{"", "v2"} {
		cfg := Config{IsSynthetic: true, Address: "https://vault.example/", Token: "synthetic", KVStore: "store", Timeout: time.Second, APIVersion: version, Snapshot: Snapshot{Target: "snapshot.json"}}
		origin, err := cfg.prepareWithPath(pathValidation{pathValid: func(string) bool {
			return true
		}})
		wantVersion := version
		if wantVersion == "" {
			wantVersion = "v1"
		}
		if err != nil || origin == nil || origin.String() != cfg.Address || cfg.APIVersion != wantVersion {
			t.Fatalf(
				"prepared configuration: version=%s origin=%v error=%v",
				cfg.APIVersion,
				origin,
				err,
			)
		}
	}
}

func TestConfigValidation(t *testing.T) {
	for _, scenario := range []string{"success", "URL", "origin", "empty token", "space", "tab", "newline", "unicode space", "store", "timeout", "API path", "API slash", "snapshot"} {
		t.Run(scenario, func(t *testing.T) {
			cfg := Config{IsSynthetic: true, Address: "https://vault.example", Token: "synthetic", KVStore: "store", APIVersion: "v1", Timeout: time.Second, Snapshot: Snapshot{Target: "snapshot.json"}}
			want := error(nil)
			switch scenario {
			case "URL":
				cfg.Address, want = "https://vault%", ErrInvalidAddress
			case "origin":
				cfg.Address, want = "http://vault.example", ErrInvalidAddress
			case "empty token":
				cfg.Token, want = "", ErrInvalidToken
			case "space":
				cfg.Token, want = "syn thetic", ErrInvalidToken
			case "tab":
				cfg.Token, want = "synthetic\t", ErrInvalidToken
			case "newline":
				cfg.Token, want = "synthetic\n", ErrInvalidToken
			case "unicode space":
				cfg.Token, want = "synthetic\u00a0", ErrInvalidToken
			case "store":
				cfg.KVStore, want = "invalid-store", ErrInvalidConfig
			case "timeout":
				cfg.Timeout, want = 0, ErrInvalidConfig
			case "API path":
				cfg.APIVersion, want = "invalid-api", ErrInvalidAPIVersion
			case "API slash":
				cfg.APIVersion, want = "api/v1", ErrInvalidAPIVersion
			case "snapshot":
				cfg.Snapshot.Target, want = "", ErrMissingSnapshotTarget
			}

			origin, err := cfg.validateWithPath(pathValidation{pathValid: func(path string) bool {
				return path != "invalid-store" && path != "invalid-api"
			}})
			if !errors.Is(err, want) || err != nil && origin != nil || err == nil && (origin == nil || origin.String() != cfg.Address) {
				t.Fatalf(
					"configuration validation: origin=%v error=%v",
					origin,
					err,
				)
			}
		})
	}
}

func TestValidateOrigin(t *testing.T) {
	for _, tc := range []struct {
		value string
		valid bool
	}{
		{"https://vault.example", true}, {"https://vault.example/", true}, {"https://vault.example:8200", true},
		{"http://vault.example", false}, {"https:///", false}, {"https://user:pass@vault.example", false},
		{"https://vault.example/path", false}, {"https://vault.example?x=1", false}, {"https://vault.example?", false},
		{"https://vault.example#fragment", false}, {"https:opaque", false},
	} {
		origin, err := url.Parse(tc.value)
		if err != nil {
			t.Fatal(err)
		}

		err = validateOrigin(origin)
		if tc.valid && err != nil || !tc.valid && err != ErrInvalidAddress {
			t.Fatalf(
				"origin %q: %v",
				tc.value,
				err,
			)
		}
	}
}

func TestValidateSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  Config
		want error
	}{
		{name: "synthetic", cfg: Config{IsSynthetic: true, Snapshot: snapshot.Config{Target: "snapshot"}}},
		{name: "production", cfg: Config{IsSynthetic: false, Snapshot: snapshot.Config{Target: "snapshot", EncryptionKey: []byte("synthetic")}}},
		{name: "empty target", want: ErrMissingSnapshotTarget},
		{name: "blank target", cfg: Config{Snapshot: snapshot.Config{Target: " \t\n"}}, want: ErrMissingSnapshotTarget},
		{name: "production without key", cfg: Config{IsSynthetic: false, Snapshot: snapshot.Config{Target: "snapshot"}}, want: ErrMissingSnapshotEncryptionKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.cfg.validateSnapshot(); err != tc.want {
				t.Fatalf("snapshot configuration: %v", err)
			}
		})
	}
}
