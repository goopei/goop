package cli

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/qualanwoodard/goop/sandboxd/client"
	"github.com/qualanwoodard/goop/sandboxd/internal/vscode"
)

func vscodeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vscode",
		Short: "VS Code for the browser (openvscode-server), one way into the sandbox",
	}
	var c client.VSCodeInstall
	install := &cobra.Command{
		Use:   "install",
		Short: "Download an openvscode-server release, unless it is already installed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, err := vscodeDir()
			if err != nil {
				return err
			}
			if _, err := vscode.Install(cmd.Context(), dir, c.Version, c.SHA256); err != nil {
				return fmt.Errorf("install openvscode-server %s: %w", c.Version, err)
			}
			return nil
		},
	}
	bindFlags(install, &c)
	cmd.AddCommand(install)
	return cmd
}

// answers reports whether something answers HTTP on port. Any response counts.
func answers(ctx context.Context, port int) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/", port), nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return true
}

// installedVSCode is the installed editor's directory, or an error saying to install it.
func installedVSCode(version string) (string, error) {
	base, err := vscodeDir()
	if err != nil {
		return "", err
	}
	install := filepath.Join(base, version)
	if _, err := os.Stat(install); err != nil {
		return "", fmt.Errorf("openvscode-server %s is not installed (%w); run sandboxd vscode install first", version, err)
	}
	return install, nil
}

// serveVSCode runs the editor installed in install until ctx ends, restarting it whenever it exits.
func serveVSCode(ctx context.Context, install string, port int, folder string) {
	supervise(ctx, "openvscode-server", func() *exec.Cmd {
		return vscode.Command(ctx, install, port, folder)
	})
}

// supervise runs the command newCmd makes until ctx ends, starting a new one whenever it exits.
func supervise(ctx context.Context, name string, newCmd func() *exec.Cmd) {
	for {
		cmd := newCmd()
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		err := cmd.Run()
		if ctx.Err() != nil {
			return
		}
		log.Printf("%s exited (%v); restarting", name, err)
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
			return
		}
	}
}

// vscodeDir holds each installed openvscode-server release, in a directory named for its version.
func vscodeDir() (string, error) {
	dir, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "openvscode-server"), nil
}
