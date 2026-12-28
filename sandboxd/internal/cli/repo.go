package cli

import (
	"cmp"
	"os"

	"github.com/spf13/cobra"

	"github.com/qualanwoodard/goop/sandboxd/client"
	"github.com/qualanwoodard/goop/sandboxd/internal/repo"
)

func repoCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "repo",
		Short: "The sandbox's repository",
	}
	cmd.AddCommand(repoCloneCommand())
	return cmd
}

func repoCloneCommand() *cobra.Command {
	var c client.RepoClone
	cmd := &cobra.Command{
		Use:   "clone",
		Short: "Fetch a GitHub repository at --ref (empty: its default branch) and check it out",
		Long: `Fetch a GitHub repository at --ref (empty: its default branch) and check it out, detached,
replacing whatever --dir held. Reads GITHUB_TOKEN, if set, to fetch private repositories.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ref := cmp.Or(c.Ref, "HEAD") // git fetches the remote's HEAD: its default branch
			url := "https://github.com/" + c.Repo + ".git"
			return repo.Clone(cmd.Context(), url, ref, c.Dir, os.Getenv("GITHUB_TOKEN"))
		},
	}
	bindFlags(cmd, &c)
	return cmd
}
