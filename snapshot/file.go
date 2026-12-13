package snapshot

import (
	"bytes"
	"context"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	otherUsersFileAccess = 0077
	temporaryFilePattern = ".vault-snapshot-*"
)

type fileStore struct {
	target string
	cipher cipher.AEAD
	mu     sync.RWMutex
}

func newFile(cfg Config, isSynthetic bool) (*fileStore, error) {
	return newFileWith(
		cfg,
		isSynthetic,
		cipherDependencies{createCipher: newSnapshotCipher},
	)
}

type cipherDependencies struct {
	createCipher func([]byte, bool) (cipher.AEAD, error)
}

func newFileWith(
	cfg Config,
	isSynthetic bool,
	deps cipherDependencies,
) (*fileStore, error) {
	if strings.TrimSpace(cfg.Target) == "" {
		return nil, ErrMissingTarget
	}

	encryption, err := deps.createCipher(cfg.EncryptionKey, isSynthetic)
	if err != nil {
		return nil, err
	}

	return &fileStore{target: cfg.Target, cipher: encryption}, nil
}

func (s *fileStore) Read(ctx context.Context, key string) (json.RawMessage, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if err := ctx.Err(); err != nil {
		return nil, false, err
	}

	records, err := s.load()
	if err != nil {
		return nil, false, err
	}

	if err := ctx.Err(); err != nil {
		return nil, false, err
	}

	value := records[key]
	if len(value) == 0 || bytes.Equal(value, []byte("null")) {
		return nil, false, nil
	}

	return value, true, nil
}

func (s *fileStore) Write(
	ctx context.Context,
	key string,
	value json.RawMessage,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	records, err := s.load()
	if err != nil {
		return err
	}

	if current, exists := records[key]; exists && bytes.Equal(current, value) {
		return ctx.Err()
	}

	records[key] = value

	contents, err := json.MarshalIndent(
		records,
		"",
		"  ",
	)
	if err != nil {
		return &operationError{operation: ErrEncode, cause: err}
	}

	if s.cipher != nil {
		contents = s.cipher.Seal(
			contents[:0],
			nil,
			contents,
			nil,
		)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return s.save(contents)
}

func (s *fileStore) load() (map[string]json.RawMessage, error) {
	contents, err := s.readFile()
	if err != nil {
		return nil, err
	}

	if len(contents) == 0 {
		return make(map[string]json.RawMessage), nil
	}

	if s.cipher != nil {
		contents, err = s.cipher.Open(
			contents[:0],
			nil,
			contents,
			nil,
		)
		if err != nil {
			return nil, &operationError{operation: ErrDecrypt, cause: err}
		}
	}

	var records map[string]json.RawMessage

	if err := json.Unmarshal(contents, &records); err != nil {
		return nil, &operationError{operation: ErrDecode, cause: err}
	}

	if records == nil {
		return nil, ErrDecode
	}

	return records, nil
}

func (s *fileStore) readFile() (contents []byte, resultErr error) {
	file, err := os.Open(s.target)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, &operationError{operation: ErrReadFile, cause: err}
	}
	defer func() {
		if err := file.Close(); err != nil {
			resultErr = errors.Join(resultErr, &operationError{operation: ErrCloseFile, cause: err})
		}
	}()

	info, err := file.Stat()
	if err != nil {
		return nil, &operationError{operation: ErrReadFile, cause: err}
	}

	if !info.Mode().IsRegular() || info.Mode().Perm()&otherUsersFileAccess != 0 {
		return nil, ErrUnsafeFile
	}

	contents, err = io.ReadAll(file)
	if err != nil {
		return nil, &operationError{operation: ErrReadFile, cause: err}
	}

	return contents, nil
}

func (s *fileStore) save(contents []byte) (resultErr error) {
	if err := os.MkdirAll(filepath.Dir(s.target), 0700); err != nil {
		return &operationError{operation: ErrCreateDirectory, cause: err}
	}

	file, err := os.CreateTemp(filepath.Dir(s.target), temporaryFilePattern)
	if err != nil {
		return &operationError{operation: ErrCreateFile, cause: err}
	}

	temporaryPath := file.Name()
	closed := false
	defer func() {
		if !closed {
			if err := file.Close(); err != nil {
				resultErr = errors.Join(resultErr, &operationError{operation: ErrCloseFile, cause: err})
			}
		}

		if err := os.Remove(temporaryPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			resultErr = errors.Join(resultErr, &operationError{operation: ErrRemoveFile, cause: err})
		}
	}()

	if _, err := file.Write(contents); err != nil {
		return &operationError{operation: ErrWriteFile, cause: err}
	}

	if err := file.Sync(); err != nil {
		return &operationError{operation: ErrSyncFile, cause: err}
	}

	closed = true
	if err := file.Close(); err != nil {
		return &operationError{operation: ErrCloseFile, cause: err}
	}

	if err := os.Rename(temporaryPath, s.target); err != nil {
		return &operationError{operation: ErrReplaceFile, cause: err}
	}

	return nil
}
