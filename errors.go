package kv

import "errors"

var (
	ErrEncodeSynthetic              = errors.New("cannot encode synthetic Vault record")
	ErrSnapshotTokenRenewal         = errors.New("token renewal is unavailable in snapshot-only mode")
	ErrGenerateLive                 = errors.New("snapshot generation is not allowed with live Vault")
	ErrEmptyProviders               = errors.New("snapshot generation requires at least one provider")
	ErrDuplicateProvider            = errors.New("multiple providers select the same snapshot record")
	ErrGenerateSnapshot             = errors.New("cannot generate snapshot")
	ErrSnapshotRecordMissing        = errors.New("record is missing from the development KV snapshot")
	ErrMissingSnapshotTarget        = errors.New("snapshot target is required")
	ErrMissingSnapshotEncryptionKey = errors.New("snapshot encryption key is required with live Vault")
	ErrInvalidAPIVersion            = errors.New("Vault API version must be a nonempty path segment")
	ErrInvalidAddress               = errors.New(
		"Vault address must be an HTTPS origin without credentials, path, query or fragment",
	)
	ErrInvalidConfig = errors.New(
		"Vault requires a valid KV store name and positive timeout",
	)
	ErrInvalidToken         = errors.New("Vault token must be nonempty without surrounding whitespace or line breaks")
	ErrTransportUnavailable = errors.New("default HTTP transport is unavailable")
	ErrInvalidSecretPath    = errors.New("invalid Vault secret path")
	ErrInvalidSecretVersion = errors.New("Vault secret version must not be negative")
)
