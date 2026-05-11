package team

import (
	"fmt"

	"github.com/spf13/cobra"
)

var setDefaultTeamCmd = &cobra.Command{
	Use:   "set-default",
	Short: "Set the default team.",
	Long:  `Set a team as the default context for flow commands. Once set, commands that operate on projects and repositories will use the default team unless a specific team is provided via the --team flag.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("setDefaultTeam called")
	},
}

func init() {
	TeamCmd.AddCommand(setDefaultTeamCmd)
}
