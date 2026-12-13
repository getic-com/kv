package kv

import (
	"context"
	"net/http"
	"net/url"

	"github.com/getic-com/kv/token_renew"
)

func (c *Client) RenewToken(ctx context.Context) (token_renew.TokenRenewal, error) {
	if c.isSynthetic {
		return token_renew.TokenRenewal{}, ErrSnapshotTokenRenewal
	}

	return c.renewTokenWith(ctx, tokenRenewalDependencies{renew: token_renew.Renew})
}

type tokenRenewalDependencies struct {
	renew func(
		context.Context,
		*url.URL,
		string,
		*http.Client,
		string,
	) (token_renew.TokenRenewal, error)
}

func (c *Client) renewTokenWith(ctx context.Context, deps tokenRenewalDependencies) (token_renew.TokenRenewal, error) {
	return deps.renew(
		ctx,
		c.base,
		c.apiVersion,
		c.http,
		c.token,
	)
}
