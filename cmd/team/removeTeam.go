package team

import (
	"github.com/edhollmon/dev-flow-cli/store"
	"github.com/spf13/cobra"
)

func newRemoveTeamCmd(s **store.Store) *cobra.Command {
	return &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a team.",
		Long:  `Remove a team and all of its associated projects from your flow configuration. If the removed team was set as the default, you will need to set a new default using flow team set-default.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := (*s).RemoveTeam(args[0]); err != nil {
				return err
			}
			return nil
		},
	}
}
