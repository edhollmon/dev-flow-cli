package project

import (
	"fmt"

	"github.com/edhollmon/dev-flow-cli/store"
	"github.com/spf13/cobra"
)

func newRemoveProjectCmd(s **store.Store) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a project from a team.",
		Long:  `Remove a project from a team. Defaults to the default team if --team is not specified.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			teamName, _ := cmd.Flags().GetString("team")
			if teamName == "" {
				teamName = (*s).DefaultTeam()
			}
			if teamName == "" {
				return fmt.Errorf("no team specified and no default team set; use --team or 'flow team set-default'")
			}

			return (*s).RemoveProject(teamName, args[0])
		},
	}

	cmd.Flags().String("team", "", "Team to remove the project from (defaults to default team)")
	return cmd
}
