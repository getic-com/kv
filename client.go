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
	return newClient(cfg, clientDependencies{
		prepare:     (*Config).prepare,
		newSnapshot: snapshot.New,
		newHTTP:     newHTTPClient,
	})
}

type clientDependencies struct {
	prepare     func(*Config) (*url.URL, error)
	newSnapshot func(snapshot.Config, bool) (snapshot.Store, error)
	newHTTP     func(Config) (*http.Client, error)
}

func newClient(cfg Config, deps clientDependencies) (*Client, error) {
	origin, err := deps.prepare(&cfg)
	if err != nil {
		return nil, err
	}

	snapshotStore, err := deps.newSnapshot(cfg.Snapshot, cfg.IsSynthetic)
	if err != nil {
		return nil, err
	}

	client, err := deps.newHTTP(cfg)
	if err != nil {
		return nil, err
	}

	return &Client{
		base: origin,
		dataPath: path.Join(
			"/",
			cfg.APIVersion,
			cfg.KVStore,
			"data",
		) + "/",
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
