package nm

import "testing"

func TestParseImportedUUID(t *testing.T) {
	out := "Connection 'foo' (11111111-2222-3333-4444-555555555555) successfully added.\n"
	uuid, ok := parseUUID(out)
	if !ok || uuid != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("uuid=%q ok=%v", uuid, ok)
	}
}
