package query

import (
	"errors"
	"net/http"
	"testing"
)

func TestHTTPError(t *testing.T) {
	value := &HTTPError{StatusCode: http.StatusForbidden}
	if value.Error() != ErrHTTPStatus.Error()+" 403" || value.Unwrap() != ErrHTTPStatus || !errors.Is(value, ErrHTTPStatus) {
		t.Fatalf(
			"error=%v unwrap=%v",
			value,
			value.Unwrap(),
		)
	}
}
