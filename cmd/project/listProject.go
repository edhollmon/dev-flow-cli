package project

import (
	"fmt"

	"github.com/edhollmon/dev-flow-cli/store"
	"github.com/spf13/cobra"
)

func newListProjectCmd(s **store.Store) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all projects in a team.",
		Long:  `Display all projects in a team. Defaults to the default team if --team is not specified.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			teamName, _ := cmd.Flags().GetString("team")
			if teamName == "" {
				teamName = (*s).DefaultTeam()
			}
			if teamName == "" {
				return fmt.Errorf("no team specified and no default team set; use --team or 'flow team set-default'")
			}

			projects, err := (*s).ListProjects(teamName)
			if err != nil {
				return err
			}

			if len(projects) == 0 {
				fmt.Printf("No projects found in team %q. Use 'flow project add <name>' to create one.\n", teamName)
				return nil
			}

			for _, p := range projects {
				if p.Repo != "" {
					fmt.Printf("%s (%s)\n", p.Name, p.Repo)
				} else {
					fmt.Println(p.Name)
				}
			}
			return nil
		},
	}

	cmd.Flags().String("team", "", "Team to list projects for (defaults to default team)")
	return cmd
}
