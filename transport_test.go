package kv

import (
	"crypto/tls"
	"io"
	"net/http"
	"testing"
	"time"
)

type transportStub struct{}

func (transportStub) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, io.ErrUnexpectedEOF
}

func TestNewHTTPClient(t *testing.T) {
	source := &http.Transport{}
	client, err := newHTTPClientWithTransport(Config{Timeout: time.Minute}, source)
	if err != nil {
		t.Fatal(err)
	}
	if client.Timeout != time.Minute || client.Transport == source {
		t.Fatal("HTTP client timeout or transport ownership changed")
	}
	if err := client.CheckRedirect(nil, nil); err != http.ErrUseLastResponse {
		t.Fatalf("redirect policy: %v", err)
	}
	if client, err := newHTTPClientWithTransport(Config{}, transportStub{}); err != ErrTransportUnavailable || client != nil {
		t.Fatalf("unsupported transport: %v", err)
	}
}

func TestCloneTLSTransport(t *testing.T) {
	for _, version := range []uint16{0, tls.VersionTLS10, tls.VersionTLS12, tls.VersionTLS13} {
		source := &http.Transport{ResponseHeaderTimeout: time.Second}
		if version != 0 {
			source.TLSClientConfig = &tls.Config{MinVersion: version, ServerName: "vault.example"}
		}

		cloned := cloneTLSTransport(source)
		want := version
		if want < tls.VersionTLS12 {
			want = tls.VersionTLS12
		}
		if cloned == source || cloned.TLSClientConfig == nil || cloned.TLSClientConfig.MinVersion != want || cloned.ResponseHeaderTimeout != time.Second {
			t.Fatal("TLS transport cloning changed")
		}
		if version != 0 && (cloned.TLSClientConfig == source.TLSClientConfig || source.TLSClientConfig.MinVersion != version || cloned.TLSClientConfig.ServerName != "vault.example") {
			t.Fatal("source TLS configuration was modified or lost")
		}
	}
}
