package kv

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/getic-com/kv/query"
)

type syntheticProvider interface {
	Synthetic() any
}

type readOperations struct {
	prepare  func(*Secret) error
	endpoint func(
		*url.URL,
		string,
		string,
		int,
	) *url.URL
	decode func(io.Reader, any) error
	fetch  func(
		context.Context,
		*http.Client,
		string,
		*url.URL,
	) ([]byte, error)
}

func (c *Client) Read(
	ctx context.Context,
	secret Secret,
	destination any,
) error {
	return c.readWith(
		ctx,
		secret,
		destination,
		readOperations{
			prepare:  (*Secret).prepare,
			endpoint: query.SecretEndpoint,
			decode:   query.DecodeResponse,
			fetch:    query.ReadResponse,
		},
	)
}

func (c *Client) readWith(
	ctx context.Context,
	secret Secret,
	destination any,
	operations readOperations,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := operations.prepare(&secret); err != nil {
		return err
	}

	endpoint := operations.endpoint(
		c.base,
		c.dataPath,
		secret.Path,
		secret.Version,
	)

	key := endpoint.String()
	contents, found, err := c.snapshot.Read(ctx, key)
	if err != nil {
		return err
	}

	if found {
		return operations.decode(bytes.NewReader(contents), destination)
	}

	if c.isSynthetic {
		contents, err = encodeSyntheticRecord(secret, destination)
	} else {
		contents, err = operations.fetch(
			ctx,
			c.http,
			c.token,
			endpoint,
		)
	}
	if err != nil {
		return err
	}

	if err := operations.decode(bytes.NewReader(contents), destination); err != nil {
		return err
	}

	return c.snapshot.Write(
		ctx,
		key,
		contents,
	)
}

func encodeSyntheticRecord(secret Secret, destination any) ([]byte, error) {
	source, ok := destination.(syntheticProvider)
	if !ok {
		return nil, fmt.Errorf(
			"%w: %s",
			ErrSnapshotRecordMissing,
			secret.Path,
		)
	}

	response := struct {
		Data struct {
			Data any `json:"data"`
		} `json:"data"`
	}{}

	response.Data.Data = source.Synthetic()

	contents, err := json.Marshal(response)
	if err != nil {
		return nil, fmt.Errorf(
			"%w: %w",
			ErrEncodeSynthetic,
			err,
		)
	}

	return contents, nil
}

func (c *Client) SnapshotKey(secret Secret) (string, error) {
	return c.snapshotKeyWith(secret, snapshotKeyDependencies{prepare: (*Secret).prepare, endpoint: query.SecretEndpoint})
}

type snapshotKeyDependencies struct {
	prepare  func(*Secret) error
	endpoint func(
		*url.URL,
		string,
		string,
		int,
	) *url.URL
}

func (c *Client) snapshotKeyWith(secret Secret, deps snapshotKeyDependencies) (string, error) {
	if err := deps.prepare(&secret); err != nil {
		return "", err
	}

	return deps.endpoint(
		c.base,
		c.dataPath,
		secret.Path,
		secret.Version,
	).String(), nil
}
