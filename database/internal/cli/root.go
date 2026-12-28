// Package cli is the migrate command line. Each command lives in its own file; add one by
// writing its constructor there and listing it in New. Commands get what they need from New's
// arguments, which wire provides (see ../../wire).
package cli

import (
	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"
)

// New returns the root command.
func New(migrator *goose.Provider) *cobra.Command {
	root := &cobra.Command{
		Use:          "migrate",
		Short:        "Manage the database schema",
		SilenceUsage: true, // an error from a migration is not a usage mistake
	}
	root.AddCommand(upCommand(migrator), downCommand(migrator))
	return root
}
