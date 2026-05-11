package team

import (
	"fmt"

	"github.com/spf13/cobra"
)

var removeTeamCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a team.",
	Long:  `Remove a team and all of its associated projects from your flow configuration. If the removed team was set as the default, you will need to set a new default using flow team set-default.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("removeTeam called")
	},
}

func init() {
	TeamCmd.AddCommand(removeTeamCmd)
}
