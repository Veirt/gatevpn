package vpngate

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const DefaultEndpoint = "https://www.vpngate.net/api/iphone/"

type ClientOptions struct {
	Endpoint   string
	CachePath  string
	HTTPClient *http.Client
	Now        func() time.Time
}

type Client struct {
	endpoint, cachePath string
	httpClient          *http.Client
	now                 func() time.Time
}

func NewClient(options ClientOptions) *Client {
	endpoint := options.Endpoint
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}

	hc := options.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}

	now := options.Now
	if now == nil {
		now = time.Now
	}

	return &Client{endpoint: endpoint, cachePath: options.CachePath, httpClient: hc, now: now}
}

func (c *Client) List(ctx context.Context, forceRefresh bool) (ServerList, error) {
	data, err := c.fetch(ctx)
	if err == nil {
		servers, parseErr := ParseCSV(data)
		if parseErr != nil {
			return ServerList{}, parseErr
		}
		_ = c.writeCache(data)
		return ServerList{Servers: servers, Source: SourceNetwork, FetchedAt: c.now()}, nil
	}

	cached, cacheErr := c.readCache()
	if cacheErr != nil {
		return ServerList{}, fmt.Errorf("fetch VPN Gate CSV: %w; read cache: %v", err, cacheErr)
	}

	servers, parseErr := ParseCSV(cached.data)
	if parseErr != nil {
		return ServerList{}, parseErr
	}

	return ServerList{
		Servers:   servers,
		Source:    SourceCache,
		FetchedAt: cached.modTime,
		Warning:   fmt.Sprintf("using cached server list; refresh failed: %v", err),
	}, nil
}

func (c *Client) fetch(ctx context.Context) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "gatevpn/0")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected HTTP status %s", resp.Status)
	}

	return io.ReadAll(resp.Body)
}

type cachedCSV struct {
	data    []byte
	modTime time.Time
}

func (c *Client) readCache() (cachedCSV, error) {
	if c.cachePath == "" {
		return cachedCSV{}, fmt.Errorf("cache path is not configured")
	}

	info, err := os.Stat(c.cachePath)
	if err != nil {
		return cachedCSV{}, err
	}

	data, err := os.ReadFile(c.cachePath)
	if err != nil {
		return cachedCSV{}, err
	}

	return cachedCSV{data: data, modTime: info.ModTime()}, nil
}

func (c *Client) writeCache(data []byte) error {
	if c.cachePath == "" {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(c.cachePath), 0o700); err != nil {
		return err
	}

	return os.WriteFile(c.cachePath, data, 0o600)
}
