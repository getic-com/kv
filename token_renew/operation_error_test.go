package token_renew

import (
	"errors"
	"io"
	"testing"
)

func TestOperationError(t *testing.T) {
	value := &operationError{operation: io.EOF, cause: io.ErrClosedPipe}
	if value.Error() != io.EOF.Error() {
		t.Fatalf("Error()=%q", value.Error())
	}

	if !errors.Is(value, io.EOF) || !errors.Is(value, io.ErrClosedPipe) {
		t.Fatal("error chain lost")
	}

	unwrapped := value.Unwrap()
	if len(unwrapped) != 2 || unwrapped[0] != io.EOF || unwrapped[1] != io.ErrClosedPipe {
		t.Fatalf("Unwrap()=%v", unwrapped)
	}
}
