package kv

import (
	"net/http"
	"net/url"
	"path"

	"github.com/getic-com/kv/snapshot"
)

type Client struct {
	base        *url.URL
	dataPath    string
	apiVersion  string
	token       string
	http        *http.Client
	isSynthetic bool
	snapshot    snapshot.Store
}

func New(cfg Config) (*Client, error) {
	return newClient(cfg, (*Config).prepare, snapshot.New, newHTTPClient)
}

func newClient(cfg Config, prepare func(*Config) (*url.URL, error), newSnapshot func(snapshot.Config, bool) (snapshot.Store, error), newHTTP func(Config) (*http.Client, error)) (*Client, error) {
	origin, err := prepare(&cfg)
	if err != nil {
		return nil, err
	}

	snapshotStore, err := newSnapshot(cfg.Snapshot, cfg.IsSynthetic)
	if err != nil {
		return nil, err
	}

	client, err := newHTTP(cfg)
	if err != nil {
		return nil, err
	}

	return &Client{
		base:        origin,
		dataPath:    path.Join("/", cfg.APIVersion, cfg.KVStore, "data") + "/",
		apiVersion:  cfg.APIVersion,
		token:       cfg.Token,
		http:        client,
		snapshot:    snapshotStore,
		isSynthetic: cfg.IsSynthetic,
	}, nil
}

func (c *Client) Close() {
	c.http.CloseIdleConnections()
}
