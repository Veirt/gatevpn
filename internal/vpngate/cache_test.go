package vpngate

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestClientUsesFreshNetworkDataAndWritesCache(t *testing.T) {
	cachePath := filepath.Join(t.TempDir(), "servers.csv")
	client := NewClient(ClientOptions{Endpoint: "https://example.test/api", CachePath: cachePath, HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(validCSV(t)))}, nil
	})}})
	list, err := client.List(context.Background(), false)
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}

	if list.Source != SourceNetwork || len(list.Servers) != 1 {
		t.Fatalf("unexpected list: %+v", list)
	}

	if _, err := os.Stat(cachePath); err != nil {
		t.Fatalf("expected cache written: %v", err)
	}
}

func TestClientFallsBackToCacheWhenNetworkFails(t *testing.T) {
	cachePath := filepath.Join(t.TempDir(), "servers.csv")
	if err := os.WriteFile(cachePath, []byte(validCSV(t)), 0o600); err != nil {
		t.Fatal(err)
	}

	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(cachePath, old, old); err != nil {
		t.Fatal(err)
	}

	client := NewClient(ClientOptions{Endpoint: "https://example.test/api", CachePath: cachePath, HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, context.DeadlineExceeded
	})}})
	list, err := client.List(context.Background(), false)
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}

	if list.Source != SourceCache || len(list.Servers) != 1 || list.Warning == "" {
		t.Fatalf("expected cached list with warning, got %+v", list)
	}
}

func validCSV(t *testing.T) string {
	t.Helper()
	return "host1,203.0.113.10,42,11,120000000,Japan,JP,3,1000,10,999,2weeks,operator,message,Y2xpZW50XG5kZXYgdHVuXG5wcm90byB0Y3BcbiByZW1vdGUgMjAzLjAuMTEzLjEwIDQ0M1xuY2lwaGVyIEFFUy0xMjgtQ0JDXG5hdXRoIFNIQTFcblxu\n"
}
