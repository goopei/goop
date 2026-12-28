package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBakedNode(t *testing.T) {
	loader := filepath.Join(t.TempDir(), "ld-musl-x86_64.so.1")
	if got := bakedNode(loader); got != "/opt/goop/acp/glibc/bin/node" {
		t.Errorf("without the musl loader: %s", got)
	}
	if err := os.WriteFile(loader, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := bakedNode(loader); got != "/opt/goop/acp/musl/bin/node" {
		t.Errorf("with the musl loader: %s", got)
	}
}
