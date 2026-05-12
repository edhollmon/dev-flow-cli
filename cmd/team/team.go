package team

import (
	"github.com/edhollmon/dev-flow-cli/store"
	"github.com/spf13/cobra"
)

func NewTeamCmd(s **store.Store) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "team",
		Short: "Manage teams and their default context.",
		Long:  `Create and manage teams within flow. Each team acts as a namespace for organizing projects and repositories. You can add, remove, and list teams, as well as set a default team to use across commands.`,
	}

	cmd.AddCommand(newAddTeamCmd(s))
	cmd.AddCommand(newListTeamCmd(s))
	cmd.AddCommand(newRemoveTeamCmd(s))
	cmd.AddCommand(newSetDefaultTeamCmd(s))

	return cmd
}
