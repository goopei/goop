package secrets

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// contract.gen.go must be what contract.json generates: CI fails a contract change without it.
func TestGeneratedIsCurrent(t *testing.T) {
	in, err := os.ReadFile("contract.json")
	if err != nil {
		t.Fatal(err)
	}
	want, err := Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile("contract.gen.go"); !bytes.Equal(got, want) {
		t.Error("contract.gen.go is stale: run `go generate` in secrets/")
	}
}

func TestOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "local.json")
	if _, err := Open(path, Database); err == nil {
		t.Error("Open on a missing file = nil error, want an error")
	}
	os.WriteFile(path, []byte(`{"E2B_API_KEY": "e"}`), 0o600)
	if _, err := Open(path, Database); err == nil || !strings.Contains(err.Error(), PostgresURL) {
		t.Errorf("Open without a secret the reader needs = %v, want an error naming it", err)
	}
	os.WriteFile(path, []byte(`{"E2B_API_KEY": "e", "POSTGRES_URL": "p"}`), 0o600)

	var s Store
	s, err := Open(path, Database)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := s.Get(PostgresURL); err != nil || v != "p" {
		t.Errorf("Get(POSTGRES_URL) = %q, %v; want p", v, err)
	}
	// In the file, but not the database's to read.
	if _, err := s.Get(E2BAPIKey); err == nil {
		t.Error("Get of another reader's secret = nil error, want an error")
	}
	if _, err := s.(*Set).File(GitHubAppPrivateKeyPEM); err == nil {
		t.Error("File of another reader's file = nil error, want an error")
	}
	if v, err := Fake(Worker).Get(GHCRToken); err != nil || v != "x" {
		t.Errorf("Fake(Worker).Get(GHCR_TOKEN) = %q, %v; want x", v, err)
	}
}
