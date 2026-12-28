package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/qualanwoodard/goop/sandboxd/client"
)

// The editor is installed already (vscode install) and Node is baked in, so this only covers them starting up.
const startTimeout = 2 * time.Minute

func startCommand() *cobra.Command {
	var c client.Start
	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start the agent in the background and return once the sandbox is ready to use",
		Long: `Start the agent (sandboxd run) in the background and return once every way into the
sandbox (the editor, ACP and the terminal) answers. Run vscode install first. Safe to repeat.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return start(cmd.Context(), c)
		},
	}
	bindFlags(cmd, &c)
	return cmd
}

// ready reports whether every way into the sandbox answers.
func ready(ctx context.Context, c client.Start) bool {
	for _, p := range c.Connections().Ports() {
		if !answers(ctx, p) {
			return false
		}
	}
	return true
}

func start(ctx context.Context, c client.Start) error {
	if ready(ctx, c) {
		return nil // an earlier start already brought it up
	}
	dir, err := stateDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	logPath := filepath.Join(dir, "sandboxd.log")
	logFile, err := os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer logFile.Close()

	self, err := os.Executable()
	if err != nil {
		return err
	}
	agent := exec.Command(self, c.RunArgs()...)
	agent.Stdout, agent.Stderr = logFile, logFile
	// Its own session, so it outlives this command and whatever ran it.
	agent.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := agent.Start(); err != nil {
		return err
	}
	exited := make(chan error, 1)
	go func() { exited <- agent.Wait() }()

	deadline := time.After(startTimeout)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case err := <-exited:
			if err != nil {
				return fmt.Errorf("agent exited while starting (%v); see %s", err, logPath)
			}
			// Exit 0 means another agent holds the lock and is starting; keep waiting on it.
			exited = nil
		case <-deadline:
			return fmt.Errorf("sandbox not ready after %s; see %s", startTimeout, logPath)
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
			if ready(ctx, c) {
				return nil
			}
		}
	}
}
