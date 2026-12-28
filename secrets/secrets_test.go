package secrets

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "local.json")
	if _, err := OpenFile(path); err == nil {
		t.Error("OpenFile on a missing file = nil error, want an error")
	}
	os.WriteFile(path, []byte(`{"KEY": "value"}`), 0o600)

	var s Store
	s, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := s.Get("KEY"); err != nil || v != "value" {
		t.Errorf("Get(KEY) = %q, %v; want value", v, err)
	}
	if _, err := s.Get("NOPE"); err == nil {
		t.Error("Get of an unset secret = nil error, want an error")
	}
}
