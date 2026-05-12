package project

import (
	"fmt"

	"github.com/edhollmon/dev-flow-cli/store"
	"github.com/spf13/cobra"
)

func newAddProjectCmd(s **store.Store) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Add a project to a team.",
		Long:  `Add a new project to a team. Defaults to the default team if --team is not specified. Optionally associate a repository URL with --repo.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			teamName, _ := cmd.Flags().GetString("team")
			if teamName == "" {
				teamName = (*s).DefaultTeam()
			}
			if teamName == "" {
				return fmt.Errorf("no team specified and no default team set; use --team or 'flow team set-default'")
			}

			repo, _ := cmd.Flags().GetString("repo")
			return (*s).AddProject(teamName, args[0], repo)
		},
	}

	cmd.Flags().String("team", "", "Team to add the project to (defaults to default team)")
	cmd.Flags().String("repo", "", "Repository URL for the project")
	return cmd
}
