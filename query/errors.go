package query

import "errors"

var (
	ErrCreateRequest  = errors.New("cannot create Vault request")
	ErrRequest        = errors.New("Vault request failed")
	ErrCloseResponse  = errors.New("cannot close Vault response")
	ErrHTTPStatus     = errors.New("Vault request returned HTTP")
	ErrReadResponse   = errors.New("cannot read Vault response")
	ErrDecodeResponse = errors.New("Vault response does not contain valid secret data")
	ErrInvalidRecord  = errors.New("Vault response must contain a nonempty secret object")
	ErrDecodeRecord   = errors.New("Vault secret data does not match the expected record structure")
)
