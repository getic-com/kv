package query

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type responseBodyStub struct {
	io.Reader
	closeError error
	closes     int
}

func (s *responseBodyStub) Close() error {
	s.closes++

	return s.closeError
}

func TestCloseResponseBody(t *testing.T) {
	for _, cause := range []error{nil, io.ErrClosedPipe} {
		body := &responseBodyStub{closeError: cause}

		err := CloseResponseBody(&http.Response{Body: body})
		if body.closes != 1 {
			t.Fatalf("closes=%d", body.closes)
		}

		if cause == nil {
			if err != nil {
				t.Fatal(err)
			}
		} else if !errors.Is(err, ErrCloseResponse) || !errors.Is(err, cause) {
			t.Fatal(err)
		}
	}
}

func TestDecodeResponse(t *testing.T) {
	for _, tc := range []struct {
		body string
		want error
	}{
		{body: `{"data":{"data":{"value":"selected"}}}`},
		{body: `{`, want: ErrDecodeResponse},
		{body: `{}`, want: ErrInvalidRecord},
		{body: `{"data":{"data":null}}`, want: ErrInvalidRecord},
		{body: `{"data":{"data":{}}}`, want: ErrInvalidRecord},
		{body: `{"data":{"data":{  }}}`, want: ErrInvalidRecord},
		{body: `{"data":{"data":[]}}`, want: ErrInvalidRecord},
		{body: `{"data":{"data":{"value":1}}}`, want: ErrDecodeRecord},
	} {
		t.Run(tc.body, func(t *testing.T) {
			var destination struct {
				Value string `json:"value"`
			}

			err := DecodeResponse(strings.NewReader(tc.body), &destination)
			if !errors.Is(err, tc.want) {
				t.Fatalf(
					"error=%v want=%v",
					err,
					tc.want,
				)
			}

			if tc.want == nil && destination.Value != "selected" {
				t.Fatalf("destination=%+v", destination)
			}

			if tc.want == ErrDecodeResponse {
				var cause *json.SyntaxError
				if !errors.Is(err, io.ErrUnexpectedEOF) && !errors.As(err, &cause) {
					t.Fatalf("missing cause: %v", err)
				}
			}

			if tc.want == ErrDecodeRecord {
				var cause *json.UnmarshalTypeError
				if !errors.As(err, &cause) {
					t.Fatalf("missing cause: %v", err)
				}
			}
		})
	}
}

func TestDecodeRecord(t *testing.T) {
	for _, contents := range []string{"", "null", "[]", "{}", "{ \n }"} {
		var destination any

		if err := decodeRecord(json.RawMessage(contents), &destination); err != ErrInvalidRecord {
			t.Fatalf(
				"decodeRecord(%q)=%v",
				contents,
				err,
			)
		}
	}

	var destination any

	err := decodeRecord(json.RawMessage(`{"value":}`), &destination)

	var cause *json.SyntaxError
	if !errors.Is(err, ErrDecodeRecord) || !errors.As(err, &cause) {
		t.Fatalf("error=%v", err)
	}
}
