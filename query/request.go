package query

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

const (
	secretVersionQuery = "version"
	vaultTokenHeader   = "X-Vault-Token"
)

func SecretEndpoint(
	base *url.URL,
	dataPath string,
	path string,
	version int,
) *url.URL {
	endpoint := *base
	endpoint.Path = dataPath + path

	query := endpoint.Query()
	query.Set(secretVersionQuery, strconv.Itoa(version))
	endpoint.RawQuery = query.Encode()

	return &endpoint
}

func Send(
	ctx context.Context,
	client *http.Client,
	token string,
	method string,
	endpoint *url.URL,
) (*http.Response, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		method,
		endpoint.String(),
		nil,
	)
	if err != nil {
		return nil, &operationError{operation: ErrCreateRequest, cause: err}
	}

	req.Header.Set(vaultTokenHeader, token)

	response, err := client.Do(req)
	if err != nil {
		return nil, &operationError{operation: ErrRequest, cause: err}
	}

	return response, nil
}
