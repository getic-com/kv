package kv

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/getic-com/kv/token_renew"
)

func TestRenewToken(t *testing.T) {
	for _, renewErr := range []error{nil, io.ErrUnexpectedEOF} {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		client := Client{base: &url.URL{Host: "vault.example"}, apiVersion: "v2", token: "synthetic", http: &http.Client{}}
		want := token_renew.TokenRenewal{LeaseDuration: 3600, Renewable: true}
		calls := 0
		got, err := client.renewTokenWith(ctx, tokenRenewalDependencies{renew: func(
			gotCtx context.Context,
			base *url.URL,
			apiVersion string,
			httpClient *http.Client,
			token string,
		) (token_renew.TokenRenewal, error) {
			calls++
			if gotCtx != ctx || base != client.base || apiVersion != client.apiVersion || httpClient != client.http || token != client.token {
				t.Fatal("token renewal arguments changed")
			}
			if renewErr != nil {
				return token_renew.TokenRenewal{}, renewErr
			}

			return want, nil
		}})
		if err != renewErr || calls != 1 || err == nil && got != want || err != nil && got != (token_renew.TokenRenewal{}) {
			t.Fatalf(
				"token renewal delegation: calls=%d error=%v",
				calls,
				err,
			)
		}
	}
}
