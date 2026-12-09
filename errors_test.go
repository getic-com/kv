package kv

import "testing"

func TestKVErrors(t *testing.T) {
	seen := make(map[string]bool)

	for _, err := range []error{
		ErrGenerateLive, ErrEmptyProviders, ErrDuplicateProvider, ErrGenerateSnapshot,
		ErrSnapshotRecordMissing, ErrMissingSnapshotTarget, ErrMissingSnapshotEncryptionKey, ErrInvalidAPIVersion,
		ErrInvalidAddress, ErrInvalidConfig, ErrInvalidToken, ErrTransportUnavailable, ErrInvalidSecretPath, ErrInvalidSecretVersion,
	} {
		if err == nil || err.Error() == "" {
			t.Fatal("named KV error is missing its message")
		}
		if seen[err.Error()] {
			t.Fatalf("duplicate error message: %q", err.Error())
		}

		seen[err.Error()] = true
	}
}
