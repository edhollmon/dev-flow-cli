package team

import (
	"fmt"

	"github.com/spf13/cobra"
)

var listTeamCmd = &cobra.Command{
	Use:   "list",
	Short: "List all teams.",
	Long:  `Display all teams currently tracked by flow. Shows each team name and indicates which is set as the default. Use flow team add to create a new team.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("list team called")
	},
}

func init() {
	TeamCmd.AddCommand(listTeamCmd)
}
