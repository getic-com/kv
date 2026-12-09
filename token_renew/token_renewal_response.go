package token_renew

import (
	"encoding/json"
	"io"
)

type tokenRenewalResponse struct {
	Auth *TokenRenewal `json:"auth"`
}

func decodeTokenRenewal(body io.Reader) (TokenRenewal, error) {
	var response tokenRenewalResponse

	if err := json.NewDecoder(body).Decode(&response); err != nil {
		return TokenRenewal{}, &operationError{operation: ErrDecodeTokenRenewal, cause: err}
	}

	if response.Auth == nil || response.Auth.LeaseDuration < 0 {
		return TokenRenewal{}, ErrInvalidTokenRenewal
	}

	return *response.Auth, nil
}
