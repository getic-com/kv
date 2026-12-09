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

	return c.renewTokenWith(ctx, token_renew.Renew)
}

func (c *Client) renewTokenWith(ctx context.Context, renew func(context.Context, *url.URL, string, *http.Client, string) (token_renew.TokenRenewal, error)) (token_renew.TokenRenewal, error) {
	return renew(ctx, c.base, c.apiVersion, c.http, c.token)
}
