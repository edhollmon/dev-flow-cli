package team

import (
	"github.com/edhollmon/dev-flow-cli/store"
	"github.com/spf13/cobra"
)

func newAddTeamCmd(s **store.Store) *cobra.Command {
	return &cobra.Command{
		Use:   "add <name>",
		Short: "Add a new team.",
		Long:  `Create a new team and add it to your flow configuration. Once added, the team can be used to organize projects and repositories. If no default team is set, the first team added will automatically become the default.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := (*s).AddTeam(args[0]); err != nil {
				return err
			}

			return nil
		},
	}
}
