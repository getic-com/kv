package kv

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/getic-com/kv/query"
)

type Provider struct {
	Secret Secret
	Record any
}

type generationClient interface {
	SnapshotKey(Secret) (string, error)
	Close()
	readSnapshot(context.Context, string) (json.RawMessage, bool, error)
	writeSnapshot(
		context.Context,
		string,
		json.RawMessage,
	) error
}

type generationServices struct {
	client func(Config) (generationClient, error)
	decode func(io.Reader, any) error
	mkdir  func(string, os.FileMode) error
}

func Generate(
	ctx context.Context,
	cfg Config,
	providers []Provider,
) error {
	return generateWith(
		ctx,
		cfg,
		providers,
		generationServices{
			client: func(cfg Config) (generationClient, error) {
				return New(cfg)
			},
			decode: query.DecodeResponse,
			mkdir:  os.MkdirAll,
		},
	)
}

func generateWith(
	ctx context.Context,
	cfg Config,
	providers []Provider,
	services generationServices,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if !cfg.IsSynthetic {
		return ErrGenerateLive
	}

	if len(providers) == 0 {
		return ErrEmptyProviders
	}

	client, err := services.client(cfg)
	if err != nil {
		return err
	}
	defer client.Close()

	records, err := services.buildRecords(client, providers)
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if cfg.Snapshot.Type.IsFile() {
		if err := services.mkdir(filepath.Dir(cfg.Snapshot.Target), 0700); err != nil {
			return fmt.Errorf(
				"%w: %w",
				ErrGenerateSnapshot,
				err,
			)
		}
	}

	return services.saveMissingRecords(
		ctx,
		client,
		records,
	)
}

func (services generationServices) buildRecords(client generationClient, providers []Provider) (map[string]json.RawMessage, error) {
	records := make(map[string]json.RawMessage, len(providers))

	for _, provider := range providers {
		key, err := client.SnapshotKey(provider.Secret)
		if err != nil {
			return nil, err
		}

		if _, exists := records[key]; exists {
			return nil, ErrDuplicateProvider
		}

		contents, err := services.encodeRecord(provider.Record)
		if err != nil {
			return nil, err
		}

		records[key] = contents
	}

	return records, nil
}

func (services generationServices) encodeRecord(record any) (json.RawMessage, error) {
	response := struct {
		Data struct {
			Data any `json:"data"`
		} `json:"data"`
	}{}

	recordValue := record

	if source, ok := recordValue.(syntheticProvider); ok {
		recordValue = source.Synthetic()
	}

	response.Data.Data = recordValue

	contents, err := json.Marshal(response)
	if err != nil {
		return nil, fmt.Errorf(
			"%w: %w",
			ErrGenerateSnapshot,
			err,
		)
	}

	var decoded json.RawMessage

	if err := services.decode(bytes.NewReader(contents), &decoded); err != nil {
		return nil, fmt.Errorf(
			"%w: %w",
			ErrGenerateSnapshot,
			err,
		)
	}

	return contents, nil
}

func (services generationServices) saveMissingRecords(
	ctx context.Context,
	client generationClient,
	records map[string]json.RawMessage,
) error {
	for key, contents := range records {
		existing, found, err := client.readSnapshot(ctx, key)
		if err != nil {
			return err
		}

		if found {
			var record json.RawMessage

			if err := services.decode(bytes.NewReader(existing), &record); err != nil {
				return err
			}

			continue
		}

		if err := client.writeSnapshot(
			ctx,
			key,
			contents,
		); err != nil {
			return err
		}
	}

	return nil
}

func (c *Client) readSnapshot(ctx context.Context, key string) (json.RawMessage, bool, error) {
	return c.snapshot.Read(ctx, key)
}

func (c *Client) writeSnapshot(
	ctx context.Context,
	key string,
	contents json.RawMessage,
) error {
	return c.snapshot.Write(
		ctx,
		key,
		contents,
	)
}
