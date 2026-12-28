package cli

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/qualanwoodard/goop/sandboxd/client"
)

func runCommand() *cobra.Command {
	var c client.Start
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run the agent in the foreground; start runs this",
		Long: `Run the agent in the foreground: serve every way into the sandbox (the editor, ACP and the terminal),
restarting any that exits. start runs this in the background, with the same flags.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return run(cmd.Context(), c)
		},
	}
	bindFlags(cmd, &c)
	return cmd
}

func run(ctx context.Context, c client.Start) error {
	dir, err := stateDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(dir, "sandboxd.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			log.Print("another agent is running; exiting")
			return nil
		}
		return err
	}

	// Check everything is installed before starting anything, so a failed run leaves nothing running.
	editor, err := installedVSCode(c.VSCodeVersion)
	if err != nil {
		return err
	}
	node, acpd, err := installedACPD()
	if err != nil {
		return err
	}
	go serveVSCode(ctx, editor, c.VSCodePort, c.VSCodeFolder)
	go serveTerminal(ctx, c.TerminalPort, c.VSCodeFolder)
	serveACP(ctx, node, acpd, client.ACPD{Port: c.ACPPort})
	return nil
}
