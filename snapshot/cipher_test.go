package snapshot

import (
	"bytes"
	"testing"
)

func TestNewSnapshotCipher(t *testing.T) {
	for _, size := range []int{0, 16, 24, 31, 32, 33} {
		for _, isSynthetic := range []bool{false, true} {
			key := bytes.Repeat([]byte{1}, size)

			encryption, err := newSnapshotCipher(key, isSynthetic)
			if isSynthetic {
				if err != nil || encryption != nil {
					t.Fatalf(
						"development cipher=%v error=%v",
						encryption,
						err,
					)
				}

				continue
			}

			if size != 32 {
				if err != ErrInvalidKey || encryption != nil {
					t.Fatalf(
						"size=%d cipher=%v error=%v",
						size,
						encryption,
						err,
					)
				}

				continue
			}

			if err != nil || encryption == nil {
				t.Fatalf(
					"cipher=%v error=%v",
					encryption,
					err,
				)
			}

			if encryption.NonceSize() != 0 {
				t.Fatalf("nonce size=%d", encryption.NonceSize())
			}

			plaintext := []byte("synthetic-record")

			encrypted := encryption.Seal(
				nil,
				nil,
				plaintext,
				nil,
			)

			restored, err := encryption.Open(
				nil,
				nil,
				encrypted,
				nil,
			)
			if err != nil || !bytes.Equal(restored, plaintext) || bytes.Equal(encrypted, plaintext) {
				t.Fatalf(
					"roundtrip=%q error=%v",
					restored,
					err,
				)
			}

			encrypted[len(encrypted)-1] ^= 1

			if _, err := encryption.Open(
				nil,
				nil,
				encrypted,
				nil,
			); err == nil {
				t.Fatal("modified ciphertext accepted")
			}
		}
	}
}
