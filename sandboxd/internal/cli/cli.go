// Package cli is the sandboxd command line. Each command lives in its own file; add one by
// writing its constructor there and listing it in New, or in its group's constructor. A command's
// flags are a struct in ../../client, the contract its callers build command lines from.
package cli

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/qualanwoodard/goop/sandboxd/client"
)

// New returns the root command.
func New() *cobra.Command {
	root := &cobra.Command{
		Use:          "sandboxd",
		Short:        "The agent inside every sandbox",
		SilenceUsage: true, // a failed command is not a usage mistake
	}
	root.AddCommand(startCommand(), runCommand(), vscodeCommand(), repoCommand(), connectionsCommand())
	return root
}

// bindFlags gives cmd a flag for every field of *v (a struct from client), each one required:
// whoever runs sandboxd sets every setting.
func bindFlags(cmd *cobra.Command, v any) {
	for _, name := range client.Bind(cmd.Flags(), v) {
		if err := cmd.MarkFlagRequired(name); err != nil {
			panic(err) // Bind just registered it
		}
	}
}

// stateDir holds every job's logs, locks and installs.
func stateDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".goop"), nil
}
