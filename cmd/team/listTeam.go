package team

import (
	"fmt"

	"github.com/edhollmon/dev-flow-cli/store"
	"github.com/spf13/cobra"
)

func newListTeamCmd(s **store.Store) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all teams.",
		Long:  `Display all teams currently tracked by flow. Shows each team name and indicates which is set as the default. Use flow team add to create a new team.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			teams := (*s).ListTeams()
			if len(teams) == 0 {
				fmt.Println("No teams found. Use 'flow team add <name>' to create one.")
				return nil
			}
			for _, t := range teams {
				if t.IsDefault {
					fmt.Printf("%s (default)\n", t.Name)
				} else {
					fmt.Println(t.Name)
				}
			}
			return nil
		},
	}
}
