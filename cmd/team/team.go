package team

import (
	"fmt"

	"github.com/spf13/cobra"
)

var TeamCmd = &cobra.Command{
	Use:   "team",
	Short: "Manage teams and their default context.",
	Long:  `Create and manage teams within flow. Each team acts as a namespace for organizing projects and repositories. You can add, remove, and list teams, as well as set a default team to use across commands.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("team called")
	},
}
