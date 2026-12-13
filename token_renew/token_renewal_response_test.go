package token_renew

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestDecodeTokenRenewal(t *testing.T) {
	for _, tc := range []struct {
		body string
		want TokenRenewal
		err  error
	}{
		{body: `{"auth":{"lease_duration":3600,"renewable":true}}`, want: TokenRenewal{LeaseDuration: 3600, Renewable: true}},
		{body: `{"auth":{"lease_duration":0,"renewable":false}}`},
		{body: `{}`, err: ErrInvalidTokenRenewal},
		{body: `{"auth":null}`, err: ErrInvalidTokenRenewal},
		{body: `{"auth":{"lease_duration":-1}}`, err: ErrInvalidTokenRenewal},
		{body: `{`, err: ErrDecodeTokenRenewal},
		{body: `{"auth":{"lease_duration":"bad"}}`, err: ErrDecodeTokenRenewal},
	} {
		t.Run(tc.body, func(t *testing.T) {
			got, err := decodeTokenRenewal(strings.NewReader(tc.body))
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf(
					"result=%+v %v want=%+v %v",
					got,
					err,
					tc.want,
					tc.err,
				)
			}

			if tc.body == "{" && !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("cause lost: %v", err)
			}
		})
	}
}
