package query

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type responseReadFailure struct{}

func (responseReadFailure) Read([]byte) (int, error) {
	return 0, io.ErrUnexpectedEOF
}

func TestReadResponse(t *testing.T) {
	for _, stage := range []string{"success", "send", "status", "read", "close", "status and close", "read and close"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()

			client := &http.Client{}

			endpoint := &url.URL{Scheme: "https", Host: "vault.example"}

			response := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("selected"))}

			closes := 0

			sends := 0
			if strings.Contains(stage, "status") {
				response.StatusCode = http.StatusForbidden
			}

			if strings.Contains(stage, "read") {
				response.Body = io.NopCloser(responseReadFailure{})
			}

			got, err := readResponseWith(
				ctx,
				client,
				"synthetic",
				endpoint,
				readResponseDependencies{send: func(
					c context.Context,
					h *http.Client,
					token string,
					method string,
					u *url.URL,
				) (*http.Response, error) {
					sends++
					if c != ctx || h != client || token != "synthetic" || method != http.MethodGet || u != endpoint {
						t.Fatal("arguments changed")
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
				}},
			)

			wantClose := 1
			if stage == "send" {
				wantClose = 0
			}

			if sends != 1 || closes != wantClose {
				t.Fatalf(
					"sends=%d closes=%d",
					sends,
					closes,
				)
			}

			if stage == "success" {
				if err != nil || string(got) != "selected" {
					t.Fatalf(
						"result=%q %v",
						got,
						err,
					)
				}
			}

			if stage == "send" && (!errors.Is(err, io.EOF) || got != nil) {
				t.Fatalf(
					"result=%q %v",
					got,
					err,
				)
			}

			if strings.Contains(stage, "status") {
				var status *HTTPError
				if !errors.As(err, &status) || status.StatusCode != http.StatusForbidden || got != nil {
					t.Fatalf(
						"result=%q %v",
						got,
						err,
					)
				}
			}

			if strings.Contains(stage, "read") && (!errors.Is(err, ErrReadResponse) || !errors.Is(err, io.ErrUnexpectedEOF) || got != nil) {
				t.Fatalf(
					"result=%q %v",
					got,
					err,
				)
			}

			if strings.Contains(stage, "close") && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}

			if stage == "close" && string(got) != "selected" {
				t.Fatalf("contents=%q", got)
			}
		})
	}
}
