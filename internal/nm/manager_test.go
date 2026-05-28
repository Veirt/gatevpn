package nm

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/veirt/gatevpn/internal/openvpn"
)

type call struct {
	name string
	args []string
}

type fakeRunner struct {
	calls   []call
	outputs []string
	errs    []error
}

func (f *fakeRunner) LookPath(file string) (string, error) { return "/usr/bin/" + file, nil }
func (f *fakeRunner) Run(ctx context.Context, name string, args ...string) (string, string, error) {
	f.calls = append(f.calls, call{name: name, args: append([]string(nil), args...)})
	idx := len(f.calls) - 1
	out := ""
	if idx < len(f.outputs) {
		out = f.outputs[idx]
	}

	var err error
	if idx < len(f.errs) {
		err = f.errs[idx]
	}

	return out, "", err
}

func TestImportOpenVPNUsesTemporaryProfileAndConfiguresCredentials(t *testing.T) {
	runner := &fakeRunner{outputs: []string{"Connection 'foo' (11111111-2222-3333-4444-555555555555) successfully added.\n"}}
	manager := NewManager(runner, Options{})
	profile := TemporaryProfile{Name: "gatevpn-foo", ConfigPath: "/tmp/foo.ovpn", Username: openvpn.DefaultUsername, Password: openvpn.DefaultPassword, DataCiphers: openvpn.PreferredDataCiphers, FallbackCipher: openvpn.LegacyVPNGateCipher}

	uuid, err := manager.ImportOpenVPN(context.Background(), profile)
	if err != nil {
		t.Fatalf("ImportOpenVPN returned error: %v", err)
	}

	if uuid != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("uuid = %q", uuid)
	}

	if len(runner.calls) != 3 {
		t.Fatalf("expected 3 nmcli calls, got %+v", runner.calls)
	}

	wantImport := []string{"connection", "import", "--temporary", "type", "openvpn", "file", "/tmp/foo.ovpn"}
	if !reflect.DeepEqual(runner.calls[0].args, wantImport) {
		t.Fatalf("import args = %#v", runner.calls[0].args)
	}

	modifyArgs := strings.Join(runner.calls[1].args, " ")
	for _, part := range []string{"connection modify uuid 11111111-2222-3333-4444-555555555555", "connection.id gatevpn-foo", "+vpn.data username=vpn", "+vpn.data password-flags=0", "+vpn.secrets password=vpn", "+vpn.data data-ciphers=" + openvpn.PreferredDataCiphers} {
		if !strings.Contains(modifyArgs, part) {
			t.Fatalf("modify args %q missing %q", modifyArgs, part)
		}
	}

	fallbackArgs := strings.Join(runner.calls[2].args, " ")
	if !strings.Contains(fallbackArgs, "+vpn.data data-ciphers-fallback="+openvpn.LegacyVPNGateCipher) {
		t.Fatalf("fallback args = %q", fallbackArgs)
	}
}

func TestConnectDownDeleteUseUUIDSelectors(t *testing.T) {
	runner := &fakeRunner{}
	manager := NewManager(runner, Options{})
	ctx := context.Background()
	if err := manager.Up(ctx, "abc"); err != nil {
		t.Fatal(err)
	}

	if err := manager.Down(ctx, "abc"); err != nil {
		t.Fatal(err)
	}

	if err := manager.Delete(ctx, "abc"); err != nil {
		t.Fatal(err)
	}

	got := [][]string{runner.calls[0].args, runner.calls[1].args, runner.calls[2].args}
	want := [][]string{{"connection", "up", "uuid", "abc"}, {"connection", "down", "uuid", "abc"}, {"connection", "delete", "uuid", "abc"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("calls = %#v, want %#v", got, want)
	}
}
