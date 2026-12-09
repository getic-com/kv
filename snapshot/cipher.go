package snapshot

import (
	"crypto/aes"
	"crypto/cipher"
)

const aes256KeyBytes = 32

func newSnapshotCipher(key []byte, isSynthetic bool) (cipher.AEAD, error) {
	if isSynthetic {
		return nil, nil
	}

	if len(key) != aes256KeyBytes {
		return nil, ErrInvalidKey
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, &operationError{operation: ErrCreateCipher, cause: err}
	}

	encryption, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, &operationError{operation: ErrCreateCipher, cause: err}
	}

	return encryption, nil
}
