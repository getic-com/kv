package kv

import (
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/getic-com/kv/snapshot"
)

const DefaultAPIVersion = "v1"

type Config struct {
	IsSynthetic bool
	Snapshot    Snapshot
	Address     string
	APIVersion  string
	KVStore     string
	Token       string
	Timeout     time.Duration
}

type Snapshot = snapshot.Config

func (cfg *Config) prepare() (*url.URL, error) {
	return cfg.prepareWithPath(validPath)
}

func (cfg *Config) prepareWithPath(pathValid func(string) bool) (*url.URL, error) {
	if cfg.APIVersion == "" {
		cfg.APIVersion = DefaultAPIVersion
	}

	return cfg.validateWithPath(pathValid)
}

func (cfg Config) validate() (*url.URL, error) {
	return cfg.validateWithPath(validPath)
}

func (cfg Config) validateWithPath(pathValid func(string) bool) (*url.URL, error) {
	origin, err := url.Parse(cfg.Address)
	if err != nil {
		return nil, &operationError{operation: ErrInvalidAddress, cause: err}
	}

	if err := validateOrigin(origin); err != nil {
		return nil, err
	}

	if cfg.Token == "" || strings.IndexFunc(cfg.Token, unicode.IsSpace) >= 0 {
		return nil, ErrInvalidToken
	}

	if !pathValid(cfg.KVStore) || cfg.Timeout <= 0 {
		return nil, ErrInvalidConfig
	}

	if !pathValid(cfg.APIVersion) || strings.Contains(cfg.APIVersion, "/") {
		return nil, ErrInvalidAPIVersion
	}

	if err := cfg.validateSnapshot(); err != nil {
		return nil, err
	}

	return origin, nil
}

func (cfg Config) validateSnapshot() error {
	if strings.TrimSpace(cfg.Snapshot.Target) == "" {
		return ErrMissingSnapshotTarget
	}

	if !cfg.IsSynthetic && len(cfg.Snapshot.EncryptionKey) == 0 {
		return ErrMissingSnapshotEncryptionKey
	}

	return nil
}

func validateOrigin(origin *url.URL) error {
	base := url.URL{
		Scheme: "https",
		Host:   origin.Host,
	}

	withSlash := base
	withSlash.Path = "/"

	if origin.Hostname() == "" || (*origin != base && *origin != withSlash) {
		return ErrInvalidAddress
	}

	return nil
}
