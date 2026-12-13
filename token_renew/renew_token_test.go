package token_renew

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/getic-com/kv/query"
)

func TestRenew(t *testing.T) {
	for _, stage := range []string{"success", "send", "status", "decode", "close", "status and close", "decode and close"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()

			base := &url.URL{Scheme: "https", Host: "vault.example", Path: "/original"}

			original := *base

			client := &http.Client{}

			response := &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}

			want := TokenRenewal{LeaseDuration: 123, Renewable: true}

			sends := 0

			closes := 0

			decodes := 0
			if strings.Contains(stage, "status") {
				response.StatusCode = http.StatusForbidden
			}

			got, err := renewWith(
				ctx,
				base,
				"v2",
				client,
				"synthetic",
				resnapshotDependencies{send: func(
					c context.Context,
					h *http.Client,
					token string,
					method string,
					u *url.URL,
				) (*http.Response, error) {
					sends++
					if c != ctx || h != client || token != "synthetic" || method != http.MethodPost || u == base || u.String() != "https://vault.example/v2/auth/token/renew-self" {
						t.Fatalf(
							"request arguments: %v %s %s",
							u,
							method,
							token,
						)
					}

					if stage == "send" {
						return nil, io.EOF
					}

					return response, nil
				}, closeBody: func(r *http.Response) error {
					closes++
					if r != response {
						t.Fatal("response changed")
					}

					if strings.Contains(stage, "close") {
						return io.ErrClosedPipe
					}

					return nil
				}, decode: func(body io.Reader) (TokenRenewal, error) {
					decodes++
					if body != response.Body {
						t.Fatal("body changed")
					}

					if strings.Contains(stage, "decode") {
						return TokenRenewal{}, io.ErrUnexpectedEOF
					}

					return want, nil
				}},
			)

			wantCloses := 1

			wantDecodes := 1
			if stage == "send" {
				wantCloses = 0
				wantDecodes = 0
			}

			if strings.Contains(stage, "status") {
				wantDecodes = 0
			}

			if sends != 1 || closes != wantCloses || decodes != wantDecodes || *base != original {
				t.Fatalf(
					"sends=%d closes=%d decodes=%d base=%v",
					sends,
					closes,
					decodes,
					base,
				)
			}

			if stage == "success" {
				if err != nil || got != want {
					t.Fatalf(
						"result=%+v %v",
						got,
						err,
					)
				}
			}

			if stage == "close" && got != want {
				t.Fatalf("renewal=%+v", got)
			}

			if stage == "send" && !errors.Is(err, io.EOF) {
				t.Fatal(err)
			}

			if strings.Contains(stage, "status") {
				var status *query.HTTPError
				if !errors.As(err, &status) || status.StatusCode != http.StatusForbidden {
					t.Fatal(err)
				}
			}

			if strings.Contains(stage, "decode") && !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatal(err)
			}

			if strings.Contains(stage, "close") && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}

			if stage != "success" && stage != "close" && got != (TokenRenewal{}) {
				t.Fatalf("renewal=%+v", got)
			}
		})
	}
}
