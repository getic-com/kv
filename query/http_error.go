package query

import "fmt"

type HTTPError struct {
	StatusCode int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf(
		"%s %d",
		ErrHTTPStatus.Error(),
		e.StatusCode,
	)
}

func (e *HTTPError) Unwrap() error {
	return ErrHTTPStatus
}
