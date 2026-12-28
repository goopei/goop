// Package vscode installs and runs openvscode-server, VS Code for the browser.
package vscode

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/qualanwoodard/goop/sandboxd/internal/tarball"
)

// Install puts release version, whose linux-x64 tarball has SHA-256 sum, in dir/<version> unless
// it is already there, and returns that directory.
func Install(ctx context.Context, dir, version, sum string) (string, error) {
	url := "https://github.com/gitpod-io/openvscode-server/releases/download/openvscode-server-v" + version +
		"/openvscode-server-v" + version + "-linux-x64.tar.gz"
	return tarball.Install(ctx, dir, version, url, sum)
}

// Command runs the server installed in dir on all interfaces at port. It admits anyone who reaches
// it: Goop's proxy in front of the sandbox decides who that is. folder, if set, is the folder it
// opens by default.
func Command(ctx context.Context, dir string, port int, folder string) *exec.Cmd {
	// node directly, not bin/openvscode-server, which is a sh script: the image may have no sh.
	args := []string{
		filepath.Join(dir, "out", "server-main.js"),
		"--host", "0.0.0.0",
		"--port", fmt.Sprint(port),
		"--without-connection-token",
		"--telemetry-level", "off",
	}
	if folder != "" {
		args = append(args, "--default-folder", folder)
	}
	return exec.CommandContext(ctx, filepath.Join(dir, "node"), args...)
}
