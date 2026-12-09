package kv

import (
	"errors"
	"io"
	"testing"
)

func TestOperationError(t *testing.T) {
	err := &operationError{operation: ErrInvalidAddress, cause: io.ErrUnexpectedEOF}
	if err.Error() != ErrInvalidAddress.Error() || !errors.Is(err, ErrInvalidAddress) || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal("safe operation message or cause chain changed")
	}

	causes := err.Unwrap()
	if len(causes) != 2 || causes[0] != ErrInvalidAddress || causes[1] != io.ErrUnexpectedEOF {
		t.Fatalf("unwrapped errors: %v", causes)
	}
}
