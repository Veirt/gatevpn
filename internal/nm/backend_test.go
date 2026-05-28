package nm

import (
	"context"
	"encoding/base64"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/veirt/gatevpn/internal/vpngate"
)

func TestBackendConnectWritesProfileImportsAndConnects(t *testing.T) {
	runner := &fakeRunner{outputs: []string{"Connection 'x' (11111111-2222-3333-4444-555555555555) successfully added.\n", "", ""}}
	backend := NewBackend(NewManager(runner, Options{}), filepath.Join(t.TempDir(), "runtime"))
	server := vpngate.Server{HostName: "host", CountryShort: "JP", OpenVPNConfigBase64: base64.StdEncoding.EncodeToString([]byte("client\ncipher AES-128-CBC\n"))}
	conn, err := backend.Connect(context.Background(), server)
	if err != nil {
		t.Fatalf("Connect returned error: %v", err)
	}

	if conn.UUID == "" || conn.Name == "" {
		t.Fatalf("connection missing identity: %+v", conn)
	}

	if len(runner.calls) != 4 {
		t.Fatalf("expected import, modify, fallback, up calls; got %+v", runner.calls)
	}
}

func TestBackendConnectRetriesWithoutFallbackCipherWhenActivationRejectsIt(t *testing.T) {
	runner := &fakeRunner{
		outputs: []string{"Connection 'x' (11111111-2222-3333-4444-555555555555) successfully added.\n", "", "", "", ""},
		errs:    []error{nil, nil, nil, errors.New("fallback unsupported"), nil},
	}

	backend := NewBackend(NewManager(runner, Options{}), filepath.Join(t.TempDir(), "runtime"))
	server := vpngate.Server{HostName: "host", CountryShort: "JP", OpenVPNConfigBase64: base64.StdEncoding.EncodeToString([]byte("client\ncipher AES-128-CBC\n"))}
	if _, err := backend.Connect(context.Background(), server); err != nil {
		t.Fatalf("Connect returned error: %v", err)
	}

	wantRemove := []string{"connection", "modify", "uuid", "11111111-2222-3333-4444-555555555555", "-vpn.data", "data-ciphers-fallback"}
	if !reflect.DeepEqual(runner.calls[4].args, wantRemove) {
		t.Fatalf("remove fallback args = %#v", runner.calls[4].args)
	}
}
