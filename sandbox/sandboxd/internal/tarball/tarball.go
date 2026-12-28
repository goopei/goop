// Package tarball installs a release published as a gzipped tarball, checked against a pinned sha256.
package tarball

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Install downloads the gzipped tarball at url into dir/<version> unless that is already there, and
// returns that directory. It checks the download against sum (sha256, hex) before keeping it, and a
// failed install leaves nothing behind, so it is safe to retry.
func Install(ctx context.Context, dir, version, url, sum string) (string, error) {
	dest := filepath.Join(dir, version)
	if _, err := os.Stat(dest); err == nil {
		return dest, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(dir, ".install-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: %s", url, resp.Status)
	}

	h := sha256.New()
	body := io.TeeReader(resp.Body, h)
	if err := untar(body, tmp); err != nil {
		return "", fmt.Errorf("unpack %s: %w", url, err)
	}
	// Hash the whole download, not just what tar read, before trusting what was unpacked.
	if _, err := io.Copy(io.Discard, body); err != nil {
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != sum {
		return "", fmt.Errorf("download %s: sha256 %s, want %s", url, got, sum)
	}
	if err := os.Rename(tmp, dest); err != nil {
		return "", err
	}
	return dest, nil
}

// untar unpacks a gzipped tarball into dest, dropping its top-level directory. Nothing it writes
// can land outside dest: entries go through an os.Root, and links must point inside the tree.
func untar(r io.Reader, dest string) error {
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		_, name, _ := strings.Cut(hdr.Name, "/")
		name = strings.TrimSuffix(name, "/")
		if name == "" {
			continue // the top-level directory itself
		}
		if !filepath.IsLocal(name) {
			return fmt.Errorf("%s: path leaves the archive", hdr.Name)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := root.MkdirAll(name, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
				return err
			}
			if err := writeFile(root, name, tr, hdr.FileInfo().Mode().Perm()); err != nil {
				return err
			}
		case tar.TypeSymlink:
			// Node's release links bin/npm and friends into lib/. A link may point only inside the
			// tree, judged from where it sits, so it must not sit under another link.
			if filepath.IsAbs(hdr.Linkname) || !filepath.IsLocal(filepath.Join(filepath.Dir(name), hdr.Linkname)) {
				return fmt.Errorf("%s: link to %s leaves the archive", hdr.Name, hdr.Linkname)
			}
			if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
				return err
			}
			for d := filepath.Dir(name); d != "."; d = filepath.Dir(d) {
				if fi, err := root.Lstat(d); err != nil || fi.Mode()&os.ModeSymlink != 0 {
					return fmt.Errorf("%s: link sits under another link", hdr.Name)
				}
			}
			if err := root.Symlink(hdr.Linkname, name); err != nil {
				return err
			}
		default:
			// The pinned releases have only directories, regular files and links; a new one may need more.
			return fmt.Errorf("%s: unsupported entry type %q", hdr.Name, hdr.Typeflag)
		}
	}
}

func writeFile(root *os.Root, name string, r io.Reader, mode os.FileMode) error {
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	return errors.Join(err, f.Close())
}
