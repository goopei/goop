package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/qualanwoodard/goop/sandboxd/client"
	"github.com/qualanwoodard/goop/sandboxd/internal/connections"
)

func connectionsCommand() *cobra.Command {
	var c client.Connections
	cmd := &cobra.Command{
		Use:   "connections",
		Short: "Print how many connections are open to the sandbox's ways in",
		Long: `Print the number of open connections to every way into the sandbox (the editor, ACP and the terminal).
The worker runs this to keep the sandbox alive while anyone is using it.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n, err := connections.Count(c.Ports())
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), n)
			return nil
		},
	}
	bindFlags(cmd, &c)
	return cmd
}
