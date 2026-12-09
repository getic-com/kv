package token_renew

type TokenRenewal struct {
	// LeaseDuration is the TTL in seconds returned by Vault.
	LeaseDuration int64 `json:"lease_duration"`
	Renewable     bool  `json:"renewable"`
}
