package tarball

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type entry struct {
	name string
	typ  byte
	mode int64
	body string
}

func tarball(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		hdr := &tar.Header{Name: e.name, Typeflag: e.typ, Mode: e.mode, Size: int64(len(e.body))}
		if e.typ == tar.TypeSymlink {
			hdr.Linkname, hdr.Size = e.body, 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if e.typ == tar.TypeReg {
			tw.Write([]byte(e.body))
		}
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

var release = []entry{
	{name: "openvscode-server-vX/", typ: tar.TypeDir, mode: 0o755},
	{name: "openvscode-server-vX/node", typ: tar.TypeReg, mode: 0o755, body: "node"},
	{name: "openvscode-server-vX/out/server-main.js", typ: tar.TypeReg, mode: 0o644, body: "main"},
}

func serve(t *testing.T, body []byte) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestInstall(t *testing.T) {
	body := tarball(t, release...)
	sum := sha256.Sum256(body)
	dir := t.TempDir()

	got, err := Install(context.Background(), dir, "v1", serve(t, body), hex.EncodeToString(sum[:]))
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(dir, "v1") {
		t.Errorf("dir = %s", got)
	}
	fi, err := os.Stat(filepath.Join(got, "node"))
	if err != nil || fi.Mode().Perm() != 0o755 {
		t.Errorf("node: %v, %v", fi, err)
	}
	if b, _ := os.ReadFile(filepath.Join(got, "out", "server-main.js")); string(b) != "main" {
		t.Errorf("server-main.js = %q", b)
	}

	// Installed already: no download.
	if _, err := Install(context.Background(), dir, "v1", "http://127.0.0.1:0", "unused"); err != nil {
		t.Errorf("second install: %v", err)
	}
}

func TestInstallRejectsWrongChecksum(t *testing.T) {
	dir := t.TempDir()
	_, err := Install(context.Background(), dir, "v1", serve(t, tarball(t, release...)), strings.Repeat("0", 64))
	if err == nil || !strings.Contains(err.Error(), "sha256") {
		t.Fatalf("err = %v, want a sha256 mismatch", err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("left behind %v", left)
	}
}

func TestUntarLinks(t *testing.T) {
	dir := t.TempDir()
	body := tarball(t,
		entry{name: "top/lib/npm-cli.js", typ: tar.TypeReg, mode: 0o755, body: "npm"},
		entry{name: "top/bin/npm", typ: tar.TypeSymlink, body: "../lib/npm-cli.js"},
	)
	if err := untar(bytes.NewReader(body), dir); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "bin", "npm")); err != nil || string(b) != "npm" {
		t.Errorf("bin/npm = %q, %v", b, err)
	}

	// A link judged from where it sits must not sit under another link: here d is the tree itself,
	// so d/l -> ../evil would leave it.
	body = tarball(t,
		entry{name: "top/d", typ: tar.TypeSymlink, body: "."},
		entry{name: "top/d/l", typ: tar.TypeSymlink, body: "../evil"},
	)
	if err := untar(bytes.NewReader(body), t.TempDir()); err == nil {
		t.Error("unpacked a link under a link; want an error")
	}
}

func TestUntarRejects(t *testing.T) {
	for name, e := range map[string]entry{
		"traversal":     {name: "top/../../evil", typ: tar.TypeReg, mode: 0o644, body: "x"},
		"absolute link": {name: "top/link", typ: tar.TypeSymlink, body: "/etc/passwd"},
		"escaping link": {name: "top/bin/link", typ: tar.TypeSymlink, body: "../../evil"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := untar(bytes.NewReader(tarball(t, e)), t.TempDir()); err == nil {
				t.Error("unpacked; want an error")
			}
		})
	}
}
