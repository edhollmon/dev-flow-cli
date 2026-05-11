package team

import (
	"fmt"

	"github.com/spf13/cobra"
)

var addTeamCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new team.",
	Long:  `Create a new team and add it to your flow configuration. Once added, the team can be used to organize projects and repositories. If no default team is set, the first team added will automatically become the default.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("addTeam called")
	},
}

func init() {
	TeamCmd.AddCommand(addTeamCmd)
}
