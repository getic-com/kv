package token_renew

import "errors"

var (
	ErrDecodeTokenRenewal  = errors.New("Vault returned malformed token renewal data")
	ErrInvalidTokenRenewal = errors.New("Vault token renewal requires auth data and a nonnegative lease duration")
)
