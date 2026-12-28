package cli

import (
	"errors"
	"fmt"

	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"
)

func downCommand(migrator *goose.Provider) *cobra.Command {
	return &cobra.Command{
		Use:   "down",
		Short: "Roll back the latest migration",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			r, err := migrator.Down(cmd.Context())
			if errors.Is(err, goose.ErrNoNextVersion) {
				fmt.Fprintln(cmd.OutOrStdout(), "no migrations to roll back")
				return nil
			}
			if r != nil {
				fmt.Fprintln(cmd.OutOrStdout(), r)
			}
			return err
		},
	}
}
