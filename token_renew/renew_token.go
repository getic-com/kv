package token_renew

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/getic-com/kv/query"
)

const (
	pathSeparator      = "/"
	tokenRenewSelfPath = "/auth/token/renew-self"
)

// Renew extends the current token's lease using Vault's default TTL.
func Renew(
	ctx context.Context,
	base *url.URL,
	apiVersion string,
	client *http.Client,
	token string,
) (renewal TokenRenewal, resultErr error) {
	return renewWith(
		ctx,
		base,
		apiVersion,
		client,
		token,
		resnapshotDependencies{send: query.Send, closeBody: query.CloseResponseBody, decode: decodeTokenRenewal},
	)
}

type resnapshotDependencies struct {
	send func(
		context.Context,
		*http.Client,
		string,
		string,
		*url.URL,
	) (*http.Response, error)
	closeBody func(*http.Response) error
	decode    func(io.Reader) (TokenRenewal, error)
}

func renewWith(
	ctx context.Context,
	base *url.URL,
	apiVersion string,
	client *http.Client,
	token string,
	deps resnapshotDependencies,
) (renewal TokenRenewal, resultErr error) {
	endpoint := *base
	endpoint.Path = pathSeparator + apiVersion + tokenRenewSelfPath

	response, err := deps.send(
		ctx,
		client,
		token,
		http.MethodPost,
		&endpoint,
	)
	if err != nil {
		return TokenRenewal{}, err
	}
	defer func() {
		resultErr = errors.Join(resultErr, deps.closeBody(response))
	}()

	if response.StatusCode != http.StatusOK {
		return TokenRenewal{}, &query.HTTPError{StatusCode: response.StatusCode}
	}

	return deps.decode(response.Body)
}
