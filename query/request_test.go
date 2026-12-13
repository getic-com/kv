package query

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"
)

type requestTransportStub func(*http.Request) (*http.Response, error)

func (s requestTransportStub) RoundTrip(req *http.Request) (*http.Response, error) {
	return s(req)
}

func TestSecretEndpoint(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "vault.example", Path: "/old", RawQuery: "other=value&version=9"}

	original := *base

	endpoint := SecretEndpoint(
		base,
		"/v1/email/data/",
		"stage/db",
		3,
	)
	if endpoint.String() != "https://vault.example/v1/email/data/stage/db?other=value&version=3" || *base != original || endpoint == base {
		t.Fatalf(
			"endpoint=%v base=%v",
			endpoint,
			base,
		)
	}
}

func TestSend(t *testing.T) {
	for _, stage := range []string{"success", "create", "transport"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()

			endpoint := &url.URL{Scheme: "https", Host: "vault.example", Path: "/selected"}

			response := &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}

			calls := 0

			client := &http.Client{Transport: requestTransportStub(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.Context() != ctx || req.Method != http.MethodPost || req.URL.String() != endpoint.String() || req.Header.Get("X-Vault-Token") != "synthetic" || req.Body != nil {
					t.Fatalf("request=%+v", req)
				}

				if stage == "transport" {
					return nil, io.ErrUnexpectedEOF
				}

				return response, nil
			})}

			method := http.MethodPost
			if stage == "create" {
				method = "bad method"
			}

			got, err := Send(
				ctx,
				client,
				"synthetic",
				method,
				endpoint,
			)

			wantCalls := 1
			if stage == "create" {
				wantCalls = 0
			}

			if calls != wantCalls {
				t.Fatalf("calls=%d", calls)
			}

			switch stage {
			case "success":
				if err != nil || got != response {
					t.Fatalf(
						"result=%v %v",
						got,
						err,
					)
				}

				if err := got.Body.Close(); err != nil {
					t.Fatal(err)
				}
			case "create":
				if got != nil || !errors.Is(err, ErrCreateRequest) {
					t.Fatalf(
						"result=%v %v",
						got,
						err,
					)
				}
			case "transport":
				if got != nil || !errors.Is(err, ErrRequest) || !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatalf(
						"result=%v %v",
						got,
						err,
					)
				}
			}
		})
	}
}
