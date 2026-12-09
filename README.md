# KV

`github.com/getic-com/kv` is a Go client for reading versioned HashiCorp Vault
KV secrets into application-defined Go structs. It supports file and Redis
snapshots, encrypted caching for live Vault, and synthetic data for local
execution without Vault.

The module uses Go 1.27.3 and depends only on the standard library. Applications
own configuration, provider structs, validation and Redis connections.

## Installation

From the consuming application's directory:

```sh
docker run --rm -v "$PWD:/app" -w /app golang:1.27.3-alpine \
  go get github.com/getic-com/kv@v0.1.0
```

Import the client and the snapshot configuration:

```go
import (
    "github.com/getic-com/kv"
    "github.com/getic-com/kv/snapshot"
)
```

## Reading secrets

`client.Read(ctx, selector, destination)` reads the snapshot first. If the record
is missing, the next step depends on `Config.IsSynthetic`:

| Mode | Missing record | Snapshot encryption |
| --- | --- | --- |
| `IsSynthetic: false` | Read from Vault, decode and save the response | Required: AES-256-GCM with a 32-byte key |
| `IsSynthetic: true` | Call the destination's `Synthetic() any` method, decode and save the result | Disabled |

Existing snapshot records are preserved. A failed Vault request never falls
back to synthetic data. Snapshot read, decoding and write failures are returned
to the caller. If a missing synthetic record has no `Synthetic()` implementation,
`Read` returns `kv.ErrSnapshotRecordMissing`.

Snapshots are also cached in memory. There is no automatic expiration or refresh;
create a new client after changing saved records. Applications validate the decoded
business values themselves.

## Local example without Vault

This complete example creates a synthetic record and saves it in a local file.
The HTTPS address and token are placeholders required by configuration validation;
no Vault request is made in synthetic mode.

```go
package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/getic-com/kv"
	"github.com/getic-com/kv/snapshot"
)

type AppSecrets struct {
	Token string `json:"token"`
}

func (*AppSecrets) Synthetic() any {
	return &AppSecrets{
		Token: "synthetic-local-token",
	}
}

func run(ctx context.Context) error {
	client, err := kv.New(kv.Config{
		IsSynthetic: true,
		Address:     "https://vault.local.invalid",
		KVStore:     "secret",
		Token:       "synthetic-local-token",
		Timeout:     5 * time.Second,
		Snapshot: snapshot.Config{
			Type:   snapshot.TypeFile,
			Target: ".local/kv.json",
		},
	})
	if err != nil {
		return err
	}
	defer client.Close()

	var secrets AppSecrets

	if err := client.Read(ctx, kv.Secret{Path: "dev/api"}, &secrets); err != nil {
		return err
	}

	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := run(ctx); err != nil {
		log.Print(err)
		os.Exit(1)
	}

	log.Print("Configuration loaded")
}
```

## Configuration

| Field | Meaning |
| --- | --- |
| `IsSynthetic` | Enables synthetic records and disables Vault requests and encryption; defaults to `false` |
| `Address` | HTTPS Vault origin, without credentials, query parameters or an application path |
| `KVStore` | Vault KV mount, for example `secret` |
| `Token` | Nonempty Vault token; use a synthetic placeholder in synthetic mode |
| `Timeout` | Required positive HTTP client timeout |
| `APIVersion` | HTTP API prefix; defaults to `v1` |
| `Snapshot.Type` | Required `snapshot.TypeFile` or `snapshot.TypeRedis` |
| `Snapshot.Target` | Required file path or Redis hash name, according to the snapshot type |
| `Snapshot.EncryptionKey` | Raw 32-byte key required in live mode; ignored in synthetic mode |
| `Snapshot.RedisPool` | Application-owned Redis adapter required for Redis snapshots |

`kv.Secret` selects a path inside the mount and a record version. An omitted or
zero version selects version `1`; negative versions are rejected. With mount
`secret`, path `dev/api` and the defaults, the record identifier is:

```text
https://vault.local.invalid/v1/secret/data/dev/api?version=1
```

The client uses KV v2-style `/data/` paths and `data.data` response envelopes.
`APIVersion` is the HTTP API prefix, not the KV engine version. The module does
not read environment variables; the application supplies `kv.Config`.

## Snapshot storage

File snapshots store records in a single file and create missing parent
directories. Files are created with permissions `0600`; existing files accessible
to the group or other users are rejected. In live mode, the file contents are
encrypted before saving.

Redis snapshots store records as fields in the hash named by `Snapshot.Target`.
Each live-mode field value is encrypted separately; field names remain record
identifiers. Supply an adapter implementing `snapshot.RedisPool`:

```go
type RedisPool interface {
    HGet(ctx context.Context, key, field string) (value []byte, found bool, err error)
    HSet(ctx context.Context, key, field string, value []byte) error
}
```

`HGet` must return `found=false` only when the hash or field is missing and must
return operational failures as errors. The adapter must support concurrent calls.
The application opens and closes the Redis connection; `client.Close()` only
releases idle HTTP connections.

## Generating snapshots

`kv.Generate(ctx, cfg, providers)` creates missing records from a list of
`kv.Provider` values. Each value pairs a `kv.Secret` selector with a record.
If the record implements `Synthetic() any`, its returned value is used;
otherwise, the supplied record is encoded directly.

Generation requires `IsSynthetic: true`, rejects duplicate record identifiers,
and preserves existing records. It supports both file and Redis snapshots and
does not contact Vault.

## Token renewal

`client.RenewToken(ctx)` explicitly renews the current Vault token using Vault's
default TTL. It returns the lease duration and whether the token is renewable.
Renewal is rejected in synthetic mode; there is no automatic renewal loop.

## Development

Run these commands from the module directory:

```sh
docker run --rm -v "$PWD:/module" -w /module golang:1.27.3-alpine \
  go vet ./...

docker run --rm -v "$PWD:/module" -w /module golang:1.27.3-alpine \
  sh -ec 'apk add --no-cache gcc musl-dev; go test -race -count=1 ./...'
```

## License

MIT. See [LICENSE](LICENSE).
