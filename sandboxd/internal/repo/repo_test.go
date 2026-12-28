package repo

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func TestClone(t *testing.T) {
	origin := t.TempDir()
	git(t, origin, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(origin, "README"), []byte("hello"), 0o644)
	git(t, origin, "add", ".")
	git(t, origin, "commit", "-q", "-m", "first")

	dir := filepath.Join(t.TempDir(), "repo")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "stale"), []byte("from a failed attempt"), 0o644)

	if err := Clone(context.Background(), "file://"+origin, "main", dir, "tok"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "README")); string(b) != "hello" {
		t.Errorf("README = %q", b)
	}
	if _, err := os.Stat(filepath.Join(dir, "stale")); !os.IsNotExist(err) {
		t.Error("a previous attempt's files survived")
	}
	err := Clone(context.Background(), "file://"+origin, "no-such-ref", dir, "")
	if err == nil || !strings.HasPrefix(err.Error(), "git fetch no-such-ref:") {
		t.Errorf("cloning a missing ref: %v, want a git fetch error", err)
	}
}
