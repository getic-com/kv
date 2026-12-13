package snapshot

import (
	"context"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type fileCipherStub struct {
	open func(
		[]byte,
		[]byte,
		[]byte,
		[]byte,
	) ([]byte, error)
	seal func(
		[]byte,
		[]byte,
		[]byte,
		[]byte,
	) []byte
}

func (*fileCipherStub) NonceSize() int {
	return 0
}

func (*fileCipherStub) Overhead() int {
	return 0
}

func (s *fileCipherStub) Open(
	dst []byte,
	nonce []byte,
	value []byte,
	data []byte,
) ([]byte, error) {
	return s.open(
		dst,
		nonce,
		value,
		data,
	)
}

func (s *fileCipherStub) Seal(
	dst []byte,
	nonce []byte,
	value []byte,
	data []byte,
) []byte {
	return s.seal(
		dst,
		nonce,
		value,
		data,
	)
}

func TestNewFile(t *testing.T) {
	for _, stage := range []string{"success", "target", "cipher"} {
		t.Run(stage, func(t *testing.T) {
			cfg := Config{Target: "selected", EncryptionKey: []byte("key")}
			if stage == "target" {
				cfg.Target = " \t"
			}

			encryption := &fileCipherStub{}

			calls := 0

			got, err := newFileWith(
				cfg,
				true,
				cipherDependencies{createCipher: func(key []byte, isSynthetic bool) (cipher.AEAD, error) {
					calls++
					if string(key) != "key" || !isSynthetic {
						t.Fatal("arguments changed")
					}

					if stage == "cipher" {
						return nil, io.ErrUnexpectedEOF
					}

					return encryption, nil
				}},
			)

			var want error

			wantCalls := 1
			if stage == "target" {
				want = ErrMissingTarget
				wantCalls = 0
			}

			if stage == "cipher" {
				want = io.ErrUnexpectedEOF
			}

			if calls != wantCalls || !errors.Is(err, want) {
				t.Fatalf(
					"calls=%d error=%v",
					calls,
					err,
				)
			}

			if want != nil {
				if got != nil {
					t.Fatal("store returned on failure")
				}
			} else if got == nil || got.target != "selected" || got.cipher != encryption {
				t.Fatalf("store=%+v", got)
			}
		})
	}
}

func TestFileRead(t *testing.T) {
	for _, stage := range []string{"success", "missing file", "missing key", "null value", "empty file", "unsafe", "directory", "read error", "invalid", "null records", "canceled", "encrypted", "decrypt", "canceled after load"} {
		t.Run(stage, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "snapshot.json")

			contents := []byte(`{"key":{"value":1}}`)

			mode := os.FileMode(0600)
			switch stage {
			case "missing key":
				contents = []byte(`{"other":{"value":1}}`)
			case "null value":
				contents = []byte(`{"key":null}`)
			case "empty file":
				contents = nil
			case "unsafe":
				mode = 0644
			case "invalid":
				contents = []byte("invalid")
			case "null records":
				contents = []byte("null")
			case "encrypted", "decrypt", "canceled after load":
				contents = []byte("sealed")
			}

			switch stage {
			case "missing file":
			case "directory":
				if err := os.Mkdir(target, 0700); err != nil {
					t.Fatal(err)
				}
			case "read error":
				target = filepath.Join(target, "child")
			default:
				if err := os.WriteFile(
					target,
					contents,
					mode,
				); err != nil {
					t.Fatal(err)
				}
			}

			if stage == "read error" {
				if err := os.WriteFile(
					filepath.Dir(target),
					nil,
					0600,
				); err != nil {
					t.Fatal(err)
				}
			}

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if stage == "canceled" {
				cancel()
			}

			store := &fileStore{target: target}

			opens := 0
			if stage == "encrypted" || stage == "decrypt" || stage == "canceled after load" {
				store.cipher = &fileCipherStub{open: func(
					dst []byte,
					nonce []byte,
					value []byte,
					data []byte,
				) ([]byte, error) {
					opens++
					if store.mu.TryLock() {
						store.mu.Unlock()
						t.Fatal("read lock not held")
					}

					if len(dst) != 0 || nonce != nil || data != nil || string(value) != "sealed" {
						t.Fatal("cipher arguments changed")
					}

					if stage == "decrypt" {
						return []byte(`{"key":{"ignored":1}}`), io.ErrUnexpectedEOF
					}

					if stage == "canceled after load" {
						cancel()
					}

					return []byte(`{"key":{"value":1}}`), nil
				}}
			}

			got, found, err := store.Read(ctx, "key")
			switch stage {
			case "success", "encrypted":
				if err != nil || !found || string(got) != `{"value":1}` {
					t.Fatalf(
						"result=%s %v %v",
						got,
						found,
						err,
					)
				}
			case "missing file", "missing key", "null value", "empty file":
				if err != nil || found || got != nil {
					t.Fatalf(
						"result=%s %v %v",
						got,
						found,
						err,
					)
				}
			default:
				want := ErrDecode
				switch stage {
				case "unsafe", "directory":
					want = ErrUnsafeFile
				case "read error":
					want = ErrReadFile
				case "canceled", "canceled after load":
					want = context.Canceled
				case "decrypt":
					want = ErrDecrypt
				}

				if got != nil || found || !errors.Is(err, want) {
					t.Fatalf(
						"result=%s %v %v want=%v",
						got,
						found,
						err,
						want,
					)
				}

				if stage == "decrypt" && !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatal("cause lost")
				}
			}

			wantOpens := 0
			if stage == "encrypted" || stage == "decrypt" || stage == "canceled after load" {
				wantOpens = 1
			}

			if opens != wantOpens {
				t.Fatalf("opens=%d", opens)
			}
		})
	}
}

func TestFileWrite(t *testing.T) {
	for _, stage := range []string{"success", "same", "invalid record", "invalid file", "canceled", "encrypted", "canceled after load"} {
		t.Run(stage, func(t *testing.T) {
			directory := t.TempDir()

			target := filepath.Join(directory, "snapshot.json")

			original := []byte(`{"other":{"keep":1},"key":{"old":1}}`)

			value := json.RawMessage(`{"new":1}`)
			if stage == "same" {
				value = json.RawMessage(`{"old":1}`)
			}

			if stage == "invalid record" {
				value = json.RawMessage("invalid")
			}

			if stage == "invalid file" {
				original = []byte("bad")
			}

			if stage == "encrypted" || stage == "canceled after load" {
				original = []byte("sealed")
			}

			if err := os.WriteFile(
				target,
				original,
				0600,
			); err != nil {
				t.Fatal(err)
			}

			before, err := os.Stat(target)
			if err != nil {
				t.Fatal(err)
			}

			store := &fileStore{target: target}

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if stage == "canceled" {
				cancel()
			}

			seals := 0
			if stage == "encrypted" || stage == "canceled after load" {
				store.cipher = &fileCipherStub{open: func(
					dst []byte,
					nonce []byte,
					contents []byte,
					data []byte,
				) ([]byte, error) {
					if store.mu.TryRLock() {
						store.mu.RUnlock()
						t.Fatal("write lock not held")
					}

					if string(contents) != "sealed" {
						t.Fatal("unexpected ciphertext")
					}

					if stage == "canceled after load" {
						cancel()
					}

					return []byte(`{"other":{"keep":1},"key":{"old":1}}`), nil
				}, seal: func(
					dst []byte,
					nonce []byte,
					contents []byte,
					data []byte,
				) []byte {
					seals++

					var records map[string]map[string]int

					if err := json.Unmarshal(contents, &records); err != nil {
						t.Fatal(err)
					}

					if records["key"]["new"] != 1 || records["other"]["keep"] != 1 {
						t.Fatalf("records=%s", contents)
					}

					if nonce != nil || data != nil {
						t.Fatal("cipher arguments changed")
					}

					return []byte("new-sealed")
				}}
			}

			err = store.Write(
				ctx,
				"key",
				value,
			)

			var want error
			switch stage {
			case "invalid record":
				want = ErrEncode
			case "invalid file":
				want = ErrDecode
			case "canceled", "canceled after load":
				want = context.Canceled
			}

			if !errors.Is(err, want) {
				t.Fatalf(
					"error=%v want=%v",
					err,
					want,
				)
			}

			contents, err := os.ReadFile(target)
			if err != nil {
				t.Fatal(err)
			}

			switch stage {
			case "success":
				var records map[string]map[string]int

				if err := json.Unmarshal(contents, &records); err != nil {
					t.Fatal(err)
				}

				if records["key"]["new"] != 1 || records["other"]["keep"] != 1 {
					t.Fatalf("records=%s", contents)
				}
			case "encrypted":
				if string(contents) != "new-sealed" || seals != 1 {
					t.Fatalf(
						"contents=%s seals=%d",
						contents,
						seals,
					)
				}
			default:
				if string(contents) != string(original) {
					t.Fatalf("file changed: %s", contents)
				}
			}

			after, err := os.Stat(target)
			if err != nil {
				t.Fatal(err)
			}

			if after.Mode().Perm() != 0600 {
				t.Fatalf("permissions=%v", after.Mode())
			}

			if stage == "same" && !os.SameFile(before, after) {
				t.Fatal("unchanged record rewrote file")
			}

			paths, err := filepath.Glob(filepath.Join(directory, temporaryFilePattern))
			if err != nil {
				t.Fatal(err)
			}

			if len(paths) != 0 {
				t.Fatalf("temporary files=%v", paths)
			}
		})
	}
}

func TestFileSave(t *testing.T) {
	for _, stage := range []string{"success", "create", "replace"} {
		t.Run(stage, func(t *testing.T) {
			directory := t.TempDir()

			target := filepath.Join(directory, "snapshot.json")
			if stage == "create" {
				parent := filepath.Join(directory, "blocked")

				if err := os.WriteFile(
					parent,
					nil,
					0600,
				); err != nil {
					t.Fatal(err)
				}

				target = filepath.Join(parent, "snapshot.json")
			}

			if stage == "replace" {
				if err := os.Mkdir(target, 0700); err != nil {
					t.Fatal(err)
				}
			}

			store := &fileStore{target: target}

			err := store.save([]byte("selected"))

			var want error
			switch stage {
			case "create":
				want = ErrCreateDirectory
			case "replace":
				want = ErrReplaceFile
			}

			if !errors.Is(err, want) {
				t.Fatalf(
					"error=%v want=%v",
					err,
					want,
				)
			}

			if stage == "success" {
				contents, err := os.ReadFile(target)
				if err != nil {
					t.Fatal(err)
				}

				if string(contents) != "selected" {
					t.Fatalf("contents=%s", contents)
				}
			}

			paths, err := filepath.Glob(filepath.Join(directory, temporaryFilePattern))
			if err != nil {
				t.Fatal(err)
			}

			if len(paths) != 0 {
				t.Fatalf("temporary files=%v", paths)
			}
		})
	}
}
