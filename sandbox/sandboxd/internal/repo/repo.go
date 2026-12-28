// Package repo puts a sandbox's repository in the sandbox.
package repo

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Clone fetches ref of the repository at url into dir and checks it out, detached, replacing
// whatever dir held so a retry starts clean. A non-empty token is sent as GitHub's HTTPS auth.
func Clone(ctx context.Context, url, ref, dir, token string) error {
	git, err := exec.LookPath("git")
	if err != nil {
		return fmt.Errorf("git is not installed in this sandbox's image: %w", err)
	}
	// Through the environment, not -c, so the token is not in any process's command line.
	env := append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if token != "" {
		auth := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + token))
		env = append(env, "GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=http.extraHeader", "GIT_CONFIG_VALUE_0=Authorization: Basic "+auth)
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	for _, step := range []struct {
		name string
		args []string
	}{
		{"init", []string{"init", "-q", dir}},
		{"fetch " + ref, []string{"-C", dir, "fetch", "-q", "--depth", "1", url, ref}},
		{"checkout", []string{"-C", dir, "checkout", "-q", "FETCH_HEAD"}},
	} {
		cmd := exec.CommandContext(ctx, git, step.args...)
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %w: %s", step.name, err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}
