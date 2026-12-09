package snapshot

import "errors"

var (
	ErrCreateDirectory  = errors.New("cannot create snapshot directory")
	ErrUnsupportedType  = errors.New("unsupported snapshot type")
	ErrMissingRedisPool = errors.New("Redis snapshot requires an application-provided Redis pool")
	ErrReadRedis        = errors.New("cannot read Redis snapshot")
	ErrWriteRedis       = errors.New("cannot write Redis snapshot")
	ErrMissingTarget    = errors.New("snapshot target is required")
	ErrInvalidKey       = errors.New("encrypted snapshot requires a 32-byte AES-256 key")
	ErrCreateCipher     = errors.New("cannot initialize snapshot encryption")
	ErrReadFile         = errors.New("cannot read snapshot file")
	ErrCloseFile        = errors.New("cannot close snapshot file")
	ErrUnsafeFile       = errors.New("snapshot must be a regular owner-only file")
	ErrDecrypt          = errors.New("cannot decrypt snapshot")
	ErrDecode           = errors.New("cannot decode snapshot")
	ErrEncode           = errors.New("cannot encode snapshot")
	ErrCreateFile       = errors.New("cannot create snapshot file")
	ErrWriteFile        = errors.New("cannot write snapshot file")
	ErrSyncFile         = errors.New("cannot sync snapshot file")
	ErrReplaceFile      = errors.New("cannot replace snapshot file")
	ErrRemoveFile       = errors.New("cannot remove temporary snapshot file")
)
