package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/qualanwoodard/goop/sandboxd/client"
)

// acpdFile is acpd (../acpd), bundled into one file, which the worker uploads beside sandboxd.
const acpdFile = "acpd.mjs"

// acpPrefix holds the Node.js acpd runs on and the ACP adapters it starts, baked into every
// sandbox template from the acp-adapters image (../acp-adapters): a Node for glibc images and one
// for musl images.
const acpPrefix = "/opt/goop/acp"

// muslLoader exists only in musl images, such as Alpine.
const muslLoader = "/lib/ld-musl-x86_64.so.1"

// installedACPD is acpd's path beside sandboxd and the baked node to run it on, or an error saying
// what is missing.
func installedACPD() (node, script string, err error) {
	self, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	script = filepath.Join(filepath.Dir(self), acpdFile)
	if _, err := os.Stat(script); err != nil {
		return "", "", fmt.Errorf("acpd is not installed beside sandboxd (%w)", err)
	}
	node = bakedNode(muslLoader)
	if _, err := os.Stat(node); err != nil {
		return "", "", fmt.Errorf("node is not in this sandbox's template (%w); build it with the acp-adapters layer", err)
	}
	return node, script, nil
}

// bakedNode is the baked node matching this image's C library, told apart by whether loader exists.
func bakedNode(loader string) string {
	libc := "glibc"
	if _, err := os.Stat(loader); err == nil {
		libc = "musl"
	}
	return filepath.Join(acpPrefix, libc, "bin", "node")
}

// serveACP runs acpd (script) on node until ctx ends, restarting it whenever it exits.
func serveACP(ctx context.Context, node, script string, acpd client.ACPD) {
	supervise(ctx, "acpd", func() *exec.Cmd {
		return exec.CommandContext(ctx, node, append([]string{script}, acpd.Args()...)...)
	})
}
