package kv

import (
	"crypto/tls"
	"net/http"
)

func newHTTPClient(cfg Config) (*http.Client, error) {
	return newHTTPClientWithTransport(cfg, http.DefaultTransport)
}

func newHTTPClientWithTransport(cfg Config, source http.RoundTripper) (*http.Client, error) {
	defaultTransport, ok := source.(*http.Transport)
	if !ok {
		return nil, ErrTransportUnavailable
	}

	return &http.Client{
		Transport: cloneTLSTransport(defaultTransport),
		Timeout:   cfg.Timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

func cloneTLSTransport(source *http.Transport) *http.Transport {
	transport := source.Clone()

	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	} else if transport.TLSClientConfig.MinVersion < tls.VersionTLS12 {
		transport.TLSClientConfig.MinVersion = tls.VersionTLS12
	}

	return transport
}
