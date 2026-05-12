package team

import (
	"fmt"

	"github.com/edhollmon/dev-flow-cli/store"
	"github.com/spf13/cobra"
)

func newSetDefaultTeamCmd(s **store.Store) *cobra.Command {
	return &cobra.Command{
		Use:   "set-default <name>",
		Short: "Set the default team.",
		Long:  `Set a team as the default context for flow commands. Once set, commands that operate on projects and repositories will use the default team unless a specific team is provided via the --team flag.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := (*s).SetDefaultTeam(args[0]); err != nil {
				return err
			}
			fmt.Printf("Default team set to %q.\n", args[0])
			return nil
		},
	}
}
