package query

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
)

func ReadResponse(
	ctx context.Context,
	client *http.Client,
	token string,
	endpoint *url.URL,
) (contents []byte, resultErr error) {
	return readResponseWith(
		ctx,
		client,
		token,
		endpoint,
		readResponseDependencies{
			send:      Send,
			closeBody: CloseResponseBody,
		},
	)
}

type readResponseDependencies struct {
	send func(
		context.Context,
		*http.Client,
		string,
		string,
		*url.URL,
	) (*http.Response, error)
	closeBody func(*http.Response) error
}

func readResponseWith(
	ctx context.Context,
	client *http.Client,
	token string,
	endpoint *url.URL,
	deps readResponseDependencies,
) (contents []byte, resultErr error) {
	response, err := deps.send(
		ctx,
		client,
		token,
		http.MethodGet,
		endpoint,
	)
	if err != nil {
		return nil, err
	}
	defer func() {
		resultErr = errors.Join(resultErr, deps.closeBody(response))
	}()

	if response.StatusCode != http.StatusOK {
		return nil, &HTTPError{StatusCode: response.StatusCode}
	}

	contents, err = io.ReadAll(response.Body)
	if err != nil {
		return nil, &operationError{operation: ErrReadResponse, cause: err}
	}

	return contents, nil
}
